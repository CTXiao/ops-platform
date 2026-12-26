package kubectl

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

const (
	defaultPageLimit  = 200
	maxPageLimit      = 500
	defaultMaxPages   = 10
	maxMaxPages       = 100
	defaultMaxBytes   = int64(8 << 20)
	hardMaxBytes      = int64(16 << 20)
	defaultTimeoutMS  = 15000
	hardTimeoutMS     = 60000
	maxContinueLength = 4096
)

var (
	envNameRE      = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_]*$")
	contextNameRE  = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._@:-]{0,252}$")
	clusterIDRE    = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._:-]{0,127}$")
	projectIDRE    = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._:-]{0,127}$")
	credentialIDRE = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._:-]{0,127}$")

	// readOnlyPaths is the complete allowlist of raw GET paths. It contains no
	// Secret, ConfigMap, log, exec, proxy, port-forward or watch endpoint.
	readOnlyPaths = map[string]bool{
		"/version":                               true,
		"/api/v1/nodes":                          true,
		"/api/v1/namespaces":                     true,
		"/api/v1/pods":                           true,
		"/api/v1/services":                       true,
		"/api/v1/persistentvolumes":              true,
		"/api/v1/persistentvolumeclaims":         true,
		"/apis/apps/v1/deployments":              true,
		"/apis/apps/v1/statefulsets":             true,
		"/apis/apps/v1/daemonsets":               true,
		"/apis/storage.k8s.io/v1/storageclasses": true,
	}
)

// InventoryHandler performs bounded read-only Kubernetes inventory collection.
// In the production (strict) mode, the kubeconfig reference is obtained only
// through request.Credentials.Resolve using the runtime's project-bound
// credential resolver; caller-supplied paths/environment names are rejected.
type InventoryHandler struct {
	Runner    Runner
	LookupEnv func(string) (string, bool)
	Now       func() time.Time
	// trustedKubeconfig/trustedContext are set only by the explicit direct-test
	// constructor; Register never sets them.
	trustedKubeconfig string
	trustedContext    string
}

// NewInventoryHandler builds a strict, server-bound handler around the shared
// module Runner. It requires a non-empty project_id and credential_id and
// resolves the kubeconfig reference only through request.Credentials.
func NewInventoryHandler(runner Runner) *InventoryHandler {
	return &InventoryHandler{
		Runner:    runner,
		LookupEnv: os.LookupEnv,
		Now:       func() time.Time { return time.Now().UTC() },
	}
}

// newTrustedInventoryHandler is the explicit direct-unit-test/injected-runner
// constructor. The trusted kubeconfig path is supplied by the test/deployment
// harness, never by request input; production Register does not use it.
func newTrustedInventoryHandler(runner Runner, kubeconfig, contextName string) *InventoryHandler {
	handler := NewInventoryHandler(runner)
	handler.trustedKubeconfig = kubeconfig
	handler.trustedContext = contextName
	return handler
}

// Handle collects a normalized read-only inventory.
// Complete collection returns status=ok. A degraded collection with at least
// one observed resource returns status=partial and a nil error, with reasons in
// Missing/Truncated. Fatal failures return status=error plus a classified
// *InventoryError. A timeout that already observed resources returns the partial
// result together with an error that matches context.DeadlineExceeded.
func (h *InventoryHandler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	now := time.Now().UTC()
	if h != nil && h.Now != nil {
		now = h.Now().UTC()
	}
	inv := emptyInventory()
	inv.CollectedAt = now.Format(time.RFC3339)
	fail := func(code string) (capapi.Result, error) {
		inv.Status = StatusError
		inv.Reason = code
		return capapi.Result{Output: inv, Summary: "k8s inventory status=error reason=" + code}, &InventoryError{Code: code}
	}
	failWithCause := func(code string, cause error) (capapi.Result, error) {
		inv.Status = StatusError
		inv.Reason = code
		return capapi.Result{Output: inv, Summary: "k8s inventory status=error reason=" + code}, &InventoryError{Code: code, cause: cause}
	}
	var input InventoryInput
	if raw := strings.TrimSpace(string(request.Input)); raw != "" {
		if err := json.Unmarshal(request.Input, &input); err != nil {
			return fail("invalid_input")
		}
	}
	projectID := strings.TrimSpace(input.ProjectID)
	if projectID == "" {
		return fail("project_id_required")
	}
	if !projectIDRE.MatchString(projectID) {
		return fail("invalid_project_id")
	}
	limits, code := applyInventoryLimits(input)
	inv.Limits = limits
	if code != "" {
		return fail(code)
	}
	// Caller-supplied kubeconfig paths or environment names are never trusted.
	if strings.TrimSpace(input.Kubeconfig) != "" || strings.TrimSpace(input.KubeconfigEnv) != "" {
		return fail("untrusted_credential_input")
	}
	if h == nil || h.Runner == nil {
		return fail("runner_missing")
	}
	var kubeconfig, contextName, clusterID string
	if strings.TrimSpace(h.trustedKubeconfig) != "" {
		// Explicit direct-test/injected-runner mode: the path came from the
		// trusted constructor, not from request input or the process environment.
		resolved, pathCode := validateKubeconfigFilePath(h.trustedKubeconfig)
		if pathCode != "" {
			return fail(pathCode)
		}
		kubeconfig = resolved
		contextName = strings.TrimSpace(input.Context)
		if contextName == "" {
			contextName = strings.TrimSpace(h.trustedContext)
		}
		if contextName != "" && !contextNameRE.MatchString(contextName) {
			return fail("invalid_context")
		}
		var idCode string
		clusterID, idCode = resolveInventoryClusterID(strings.TrimSpace(input.ClusterID), kubeconfig, contextName)
		if idCode != "" {
			return fail(idCode)
		}
	} else {
		credentialID := strings.TrimSpace(input.CredentialID)
		if credentialID == "" {
			return fail("credential_id_required")
		}
		if !credentialIDRE.MatchString(credentialID) {
			return fail("invalid_credential_id")
		}
		if request.Credentials == nil {
			return fail("credential_binding_required")
		}
		material, resolveErr := request.Credentials.Resolve(ctx, credentialID)
		if resolveErr != nil {
			if errors.Is(resolveErr, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return failWithCause("timeout", context.DeadlineExceeded)
			}
			if errors.Is(resolveErr, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
				return failWithCause("cancelled", context.Canceled)
			}
			return fail("credential_unavailable")
		}
		if material.TypeID != CredentialTypeKubeconfig {
			return fail("credential_type_unsupported")
		}
		boundPath, boundContext, boundClusterID, boundCode := h.resolveBoundCredential(material, input)
		if boundCode != "" {
			return fail(boundCode)
		}
		kubeconfig, contextName, clusterID = boundPath, boundContext, boundClusterID
	}
	inv.Static.Cluster.ClusterID = clusterID
	inv.Static.Cluster.ID = clusterObjectID(clusterID)
	inv.Static.Cluster.GitVersion = "unknown"
	inv.Static.Cluster.Platform = "unknown"
	request.Report(5, "k8s inventory: bounded read-only collection")

	hctx, cancel := context.WithTimeout(ctx, time.Duration(limits.TimeoutMS)*time.Millisecond)
	defer cancel()
	c := &collector{h: h, ctx: hctx, kubeconfig: kubeconfig, contextName: contextName, clusterID: clusterID, limits: limits}

	steps := inventorySteps()
	observed := 0
	fatalCode := ""
	fatalResource := ""
	var fatalCause error
	firstReason := ""
	for index, step := range steps {
		if fatalCode != "" {
			reason := "skipped_" + fatalCode
			inv.Missing = append(inv.Missing, MissingResource{Resource: step.resource, Reason: reason})
			inv.Evidence = append(inv.Evidence, InventoryEvidence{Capability: CapabilityInventory, Source: "kubectl-get", Resource: step.resource, ObservedAt: inv.CollectedAt, Outcome: reason})
			continue
		}
		out := step.run(c, &inv)
		if out.pages > 0 {
			observed++
		}
		switch {
		case out.failCode != "":
			inv.Missing = append(inv.Missing, MissingResource{Resource: step.resource, Reason: out.failCode, Observed: out.items})
			inv.Evidence = append(inv.Evidence, InventoryEvidence{Capability: CapabilityInventory, Source: "kubectl-get", Resource: step.resource, ObservedAt: inv.CollectedAt, Outcome: out.failCode, Items: out.items, Pages: out.pages})
			if firstReason == "" {
				firstReason = out.failCode
			}
			if isFatalInventoryCode(out.failCode) {
				fatalCode = out.failCode
				fatalCause = out.cause
				fatalResource = step.resource
			}
		case out.truncatedReason != "":
			inv.Truncated = true
			inv.Missing = append(inv.Missing, MissingResource{Resource: step.resource, Reason: out.truncatedReason, Observed: out.items})
			inv.Evidence = append(inv.Evidence, InventoryEvidence{Capability: CapabilityInventory, Source: "kubectl-get", Resource: step.resource, ObservedAt: inv.CollectedAt, Outcome: out.truncatedReason, Items: out.items, Pages: out.pages})
			if firstReason == "" {
				firstReason = out.truncatedReason
			}
		default:
			inv.Evidence = append(inv.Evidence, InventoryEvidence{Capability: CapabilityInventory, Source: "kubectl-get", Resource: step.resource, ObservedAt: inv.CollectedAt, Outcome: "ok", Items: out.items, Pages: out.pages})
		}
		request.Report(5+(index+1)*85/len(steps), "k8s inventory: "+step.resource)
	}
	finalizeInventory(&inv)

	if fatalCode != "" {
		if observed > 0 {
			inv.Status = StatusPartial
		} else {
			inv.Status = StatusError
		}
		inv.Reason = fatalCode
		return capapi.Result{Output: inv, Summary: "k8s inventory status=" + inv.Status + " reason=" + fatalCode}, &InventoryError{Code: fatalCode, Resource: fatalResource, cause: fatalCause}
	}
	if len(inv.Missing) > 0 {
		if observed == 0 {
			inv.Status = StatusError
			inv.Reason = firstReason
			return capapi.Result{Output: inv, Summary: "k8s inventory status=error reason=" + firstReason}, &InventoryError{Code: firstReason}
		}
		inv.Status = StatusPartial
		inv.Reason = firstReason
		return capapi.Result{Output: inv, Summary: "k8s inventory status=partial reason=" + firstReason}, nil
	}
	inv.Status = StatusOK
	return capapi.Result{Output: inv, Summary: "k8s inventory status=ok nodes=" + strconv.Itoa(inv.Summary.Nodes) + " pods=" + strconv.Itoa(inv.Summary.Pods)}, nil
}

// emptyInventory initializes non-nil slices and maps so JSON carries explicit
// empty collections only after a successful list observation.
func emptyInventory() InventoryResult {
	return InventoryResult{
		Static: StaticInventory{Nodes: []NodeStatic{}, PodSpecs: []PodStatic{}, StorageClasses: []StorageClassStatic{}},
		Dynamic: DynamicInventory{
			Nodes: []NodeDynamic{}, Namespaces: []NamespaceInventory{}, Deployments: []WorkloadReplicas{},
			StatefulSets: []WorkloadReplicas{}, DaemonSets: []DaemonSetReplicas{}, Pods: []PodDynamic{},
			Services: []ServiceInventory{}, PersistentVolumes: []PersistentVolumeInventory{},
			PersistentVolumeClaims: []PersistentVolumeClaimInventory{},
		},
		Summary:   InventorySummary{PodPhases: map[string]int{}, ServiceTypes: map[string]int{}},
		Relations: []InventoryRelation{},
		Evidence:  []InventoryEvidence{},
	}
}

func applyInventoryLimits(input InventoryInput) (InventoryLimits, string) {
	if input.PageLimit < 0 || input.MaxPages < 0 || input.MaxBytes < 0 || input.TimeoutMS < 0 {
		return InventoryLimits{}, "invalid_limits"
	}
	limits := InventoryLimits{PageLimit: defaultPageLimit, MaxPages: defaultMaxPages, MaxBytes: defaultMaxBytes, TimeoutMS: defaultTimeoutMS}
	if input.PageLimit > 0 {
		limits.PageLimit = input.PageLimit
		if limits.PageLimit > maxPageLimit {
			limits.PageLimit = maxPageLimit
		}
	}
	if input.MaxPages > 0 {
		limits.MaxPages = input.MaxPages
		if limits.MaxPages > maxMaxPages {
			limits.MaxPages = maxMaxPages
		}
	}
	if input.MaxBytes > 0 {
		limits.MaxBytes = input.MaxBytes
		if limits.MaxBytes > hardMaxBytes {
			limits.MaxBytes = hardMaxBytes
		}
	}
	if input.TimeoutMS > 0 {
		limits.TimeoutMS = input.TimeoutMS
		if limits.TimeoutMS > hardTimeoutMS {
			limits.TimeoutMS = hardTimeoutMS
		}
	}
	return limits, ""
}

// validateKubeconfigFilePath accepts only a kubeconfig file path and rejects
// inline YAML/token/certificate material and unsupported URI schemes.
func validateKubeconfigFilePath(raw string) (string, string) {
	path := strings.TrimSpace(raw)
	if len(path) == 0 || len(path) > 4096 {
		return "", "kubeconfig_invalid"
	}
	if strings.Contains(path, "://") {
		return "", "kubeconfig_invalid"
	}
	lower := strings.ToLower(path)
	for _, marker := range []string{"{", "}", "apiversion", "clusters:", "contexts:", "users:", "bearer", "token", "password", "client-key-data", "client-certificate-data", "-----begin"} {
		if strings.Contains(lower, marker) {
			return "", "inline_credential_rejected"
		}
	}
	for _, r := range path {
		if r < 0x20 || r == 0x7f {
			return "", "kubeconfig_invalid"
		}
	}
	return path, ""
}

func resolveInventoryClusterID(requested, kubeconfig, contextName string) (string, string) {
	clusterID := strings.TrimSpace(requested)
	if clusterID != "" {
		if !clusterIDRE.MatchString(clusterID) {
			return "", "invalid_cluster_id"
		}
		return clusterID, ""
	}
	sum := sha256.Sum256([]byte("k8s-inventory\x00" + kubeconfig + "\x00" + contextName))
	return "k8s-" + hex.EncodeToString(sum[:8]), ""
}

// resolveBoundCredential extracts a kubeconfig path/reference only from the
// runtime-bound credential material. kubeconfig_ref may carry a file path or
// a server-side env://NAME reference; kubeconfig_path is path-only. Inline
// YAML/tokens are rejected by validateKubeconfigFilePath.
func (h *InventoryHandler) resolveBoundCredential(material capapi.CredentialMaterial, input InventoryInput) (string, string, string, string) {
	fields := material.Fields
	ref := strings.TrimSpace(fields["kubeconfig_ref"])
	pathField := strings.TrimSpace(fields["kubeconfig_path"])
	if ref != "" && pathField != "" && ref != pathField {
		return "", "", "", "credential_invalid"
	}
	value, allowEnv := ref, true
	if value == "" {
		value, allowEnv = pathField, false
	}
	if value == "" {
		return "", "", "", "credential_invalid"
	}
	lookup := h.LookupEnv
	if lookup == nil {
		lookup = os.LookupEnv
	}
	if strings.HasPrefix(value, "env://") || strings.HasPrefix(value, "env:") {
		if !allowEnv {
			return "", "", "", "credential_invalid"
		}
		name := strings.TrimPrefix(strings.TrimPrefix(value, "env://"), "env:")
		if !envNameRE.MatchString(name) {
			return "", "", "", "invalid_kubeconfig_env"
		}
		envValue, ok := lookup(name)
		if !ok || strings.TrimSpace(envValue) == "" {
			return "", "", "", "kubeconfig_env_missing"
		}
		value = strings.TrimSpace(envValue)
	}
	path, code := validateKubeconfigFilePath(value)
	if code != "" {
		return "", "", "", code
	}
	contextName := strings.TrimSpace(fields["context"])
	if contextName == "" {
		contextName = strings.TrimSpace(fields["kubeconfig_context"])
	}
	if contextName == "" {
		contextName = strings.TrimSpace(input.Context)
	}
	if contextName != "" && !contextNameRE.MatchString(contextName) {
		return "", "", "", "invalid_context"
	}
	requestedClusterID := strings.TrimSpace(fields["cluster_id"])
	if requestedClusterID == "" {
		requestedClusterID = strings.TrimSpace(input.ClusterID)
	}
	clusterID, idCode := resolveInventoryClusterID(requestedClusterID, path, contextName)
	if idCode != "" {
		return "", "", "", idCode
	}
	return path, contextName, clusterID, ""
}

type collector struct {
	h           *InventoryHandler
	ctx         context.Context
	kubeconfig  string
	contextName string
	clusterID   string
	limits      InventoryLimits
	usedBytes   int64
}

func (c *collector) remaining() int64 { return c.limits.MaxBytes - c.usedBytes }

// validateInventoryArgs accepts only the module BaseArgs (--kubeconfig path,
// --context name) followed by `get --raw=<whitelisted read-only path>`.
func validateInventoryArgs(args []string) error {
	i := 0
	sawKubeconfig := false
	for i < len(args) && strings.HasPrefix(args[i], "--") {
		switch args[i] {
		case "--kubeconfig", "--context":
			if i+1 >= len(args) {
				return errors.New("k8s inventory: missing option value")
			}
			if args[i] == "--kubeconfig" {
				if strings.TrimSpace(args[i+1]) == "" {
					return errors.New("k8s inventory: kubeconfig path is empty")
				}
				sawKubeconfig = true
			}
			i += 2
		default:
			return errors.New("k8s inventory: option not allowed")
		}
	}
	if !sawKubeconfig {
		return errors.New("k8s inventory: explicit kubeconfig reference is required")
	}
	if i >= len(args) || args[i] != "get" || i+1 != len(args)-1 {
		return errors.New("k8s inventory: verb not allowed")
	}
	raw := args[i+1]
	if !strings.HasPrefix(raw, "--raw=") {
		return errors.New("k8s inventory: only --raw GET is allowed")
	}
	return validateReadOnlyRawPath(strings.TrimPrefix(raw, "--raw="))
}

// ValidateReadOnlyRawPath enforces the fixed read-only resource allowlist.
func ValidateReadOnlyRawPath(raw string) error { return validateReadOnlyRawPath(raw) }

func validateReadOnlyRawPath(raw string) error {
	if raw == "" || !strings.HasPrefix(raw, "/") || strings.ContainsAny(raw, " \t\r\n\\#") {
		return errors.New("k8s inventory: invalid read path")
	}
	path := raw
	query := ""
	if index := strings.IndexByte(raw, '?'); index >= 0 {
		path, query = raw[:index], raw[index+1:]
	}
	if strings.Contains(path, "%") || strings.Contains(path, "//") || strings.Contains(path, "..") || strings.HasSuffix(path, "/") {
		return errors.New("k8s inventory: invalid read path")
	}
	if !readOnlyPaths[path] {
		return errors.New("k8s inventory: read path not allowed")
	}
	if path == "/version" {
		if query != "" {
			return errors.New("k8s inventory: query not allowed")
		}
		return nil
	}
	if query == "" {
		return nil
	}
	values, err := url.ParseQuery(query)
	if err != nil {
		return errors.New("k8s inventory: invalid query")
	}
	for key, items := range values {
		if key != "limit" && key != "continue" {
			return errors.New("k8s inventory: query key not allowed")
		}
		if len(items) != 1 {
			return errors.New("k8s inventory: query value repeated")
		}
	}
	if items, ok := values["limit"]; ok {
		n, convErr := strconv.Atoi(items[0])
		if convErr != nil || n < 1 || n > maxPageLimit {
			return errors.New("k8s inventory: invalid limit")
		}
	}
	if items, ok := values["continue"]; ok {
		if items[0] == "" || len(items[0]) > maxContinueLength || strings.ContainsAny(items[0], "\r\n") {
			return errors.New("k8s inventory: invalid continue token")
		}
	}
	return nil
}

func buildListPath(basePath string, limit int, cont string) string {
	values := url.Values{}
	values.Set("limit", strconv.Itoa(limit))
	if cont != "" {
		values.Set("continue", cont)
	}
	return basePath + "?" + values.Encode()
}

func isFatalInventoryCode(code string) bool {
	switch code {
	case "timeout", "cancelled", "unauthorized", "unreachable", "tls_error", "kubeconfig_unreadable", "kubectl_missing", "runner_missing", "invalid_config":
		return true
	}
	return false
}

// classifyRunnerError maps runner failures to fixed reason codes without
// embedding or returning the raw error text.
func classifyRunnerError(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	if errors.Is(err, context.Canceled) {
		return "cancelled"
	}
	if errors.Is(err, exec.ErrNotFound) {
		return "kubectl_missing"
	}
	var invErr *InventoryError
	if errors.As(err, &invErr) && invErr.Code != "" {
		return invErr.Code
	}
	lower := strings.ToLower(err.Error())
	switch {
	case strings.Contains(lower, "deadline exceeded"), strings.Contains(lower, "timed out"), strings.Contains(lower, "timeout"):
		return "timeout"
	case strings.Contains(lower, "context canceled"):
		return "cancelled"
	case strings.Contains(lower, "executable file not found"), strings.Contains(lower, "exec: \"kubectl\""):
		return "kubectl_missing"
	case strings.Contains(lower, "no such file or directory"), strings.Contains(lower, "cannot load"), strings.Contains(lower, "invalid configuration"), strings.Contains(lower, "kubeconfig"), strings.Contains(lower, "no configuration has been provided"):
		return "kubeconfig_unreadable"
	case strings.Contains(lower, "forbidden"), strings.Contains(lower, "403"):
		return "forbidden"
	case strings.Contains(lower, "unauthorized"), strings.Contains(lower, "401"), strings.Contains(lower, "must be logged in"), strings.Contains(lower, "invalid bearer token"):
		return "unauthorized"
	case strings.Contains(lower, "x509"), strings.Contains(lower, "tls:"), strings.Contains(lower, "certificate"):
		return "tls_error"
	case strings.Contains(lower, "connection refused"), strings.Contains(lower, "dial tcp"), strings.Contains(lower, "no such host"), strings.Contains(lower, "connection reset"), strings.Contains(lower, "actively refused"), strings.Contains(lower, "unreachable"):
		return "unreachable"
	case strings.Contains(lower, "notfound"), strings.Contains(lower, "not found"), strings.Contains(lower, "404"):
		return "not_found"
	case strings.Contains(lower, "410"), strings.Contains(lower, "gone"), strings.Contains(lower, "continue token"), strings.Contains(lower, "expired"):
		return "page_expired"
	case strings.Contains(lower, "too large"), strings.Contains(lower, "entity too large"):
		return "too_large"
	}
	return "api_error"
}

func causeForCode(code string, ctx context.Context) error {
	switch code {
	case "timeout":
		return context.DeadlineExceeded
	case "cancelled":
		if ctx != nil && ctx.Err() != nil {
			return ctx.Err()
		}
		return context.Canceled
	}
	return nil
}

func contextFailure(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return "timeout", context.DeadlineExceeded
		}
		return "cancelled", context.Canceled
	}
	return "", nil
}
