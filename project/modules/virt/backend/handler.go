package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

const (
	defaultVirtTimeout = 30 * time.Second
	defaultMaxDomains  = 512
	maxMaxDomains      = 4096
)

var (
	safeIdentRE     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,127}$`)
	versionRE       = regexp.MustCompile(`[0-9]+(?:\.[0-9]+)+`)
	ifaceTypeRE     = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)
	safeVirtTokenRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}$`)
)

// Option configures a virt Handler.
type Option func(*Handler)

// WithRunner injects the read-only command runner boundary.
func WithRunner(runner CommandRunner) Option { return func(h *Handler) { h.Runner = runner } }

// WithClock injects the observation clock.
func WithClock(now func() time.Time) Option { return func(h *Handler) { h.Now = now } }

// WithMaxDomains bounds the number of domains queried for one inventory.
func WithMaxDomains(n int) Option {
	return func(h *Handler) {
		if n > 0 {
			h.MaxDomains = n
		}
	}
}

// WithDefaultTimeout sets the fallback overall timeout when Request.Timeout is zero.
func WithDefaultTimeout(timeout time.Duration) Option {
	return func(h *Handler) { h.DefaultTimeout = timeout }
}

// Handler implements the read-only virt inventory and collect capabilities.
type Handler struct {
	Runner         CommandRunner
	Now            func() time.Time
	DefaultTimeout time.Duration
	MaxDomains     int
}

// NewHandler builds a strict handler with NO default command runner. A
// server-bound read-only CommandRunner must be injected explicitly (for
// example by a trusted integration constructing a target-bound runner);
// otherwise Handle fails closed with target_binding_required and never probes
// the platform host's local libvirt.
func NewHandler(options ...Option) *Handler {
	h := &Handler{
		Now:            func() time.Time { return time.Now().UTC() },
		DefaultTimeout: defaultVirtTimeout,
		MaxDomains:     defaultMaxDomains,
	}
	for _, option := range options {
		if option != nil {
			option(h)
		}
	}
	if h.Now == nil {
		h.Now = func() time.Time { return time.Now().UTC() }
	}
	if h.MaxDomains <= 0 {
		h.MaxDomains = defaultMaxDomains
	}
	if h.MaxDomains > maxMaxDomains {
		h.MaxDomains = maxMaxDomains
	}
	if h.DefaultTimeout <= 0 {
		h.DefaultTimeout = defaultVirtTimeout
	}
	return h
}

func decodeInput(raw json.RawMessage) (Input, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return Input{}, errors.New("virt: input is required")
	}
	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	decoder.DisallowUnknownFields()
	var input Input
	if err := decoder.Decode(&input); err != nil {
		return Input{}, errors.New("virt: invalid input")
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return Input{}, errors.New("virt: invalid input")
	}
	input.CredentialID = strings.TrimSpace(input.CredentialID)
	input.ProjectID = strings.TrimSpace(input.ProjectID)
	input.HostID = strings.TrimSpace(input.HostID)
	if input.CredentialID == "" || !safeIdentRE.MatchString(input.CredentialID) {
		return Input{}, errors.New("virt: credential_id is required")
	}
	if input.ProjectID == "" || !safeIdentRE.MatchString(input.ProjectID) {
		return Input{}, errors.New("virt: valid project_id is required")
	}
	if input.HostID == "" || !safeIdentRE.MatchString(input.HostID) {
		return Input{}, errors.New("virt: valid host_id is required")
	}
	return input, nil
}

type virtBinding struct {
	projectID string
	hostID    string
}

func virtContextFailure(err error) *VirtError {
	if errors.Is(err, context.DeadlineExceeded) {
		return &VirtError{Code: "timeout", cause: context.DeadlineExceeded}
	}
	return &VirtError{Code: "cancelled", cause: context.Canceled}
}

func virtErrorCode(err error) string {
	var virtErr *VirtError
	if errors.As(err, &virtErr) && virtErr.Code != "" {
		return virtErr.Code
	}
	return "collection_failed"
}

// resolveVirtBinding takes the authoritative project and host identity from
// the project-bound read-only credential resolved at the runtime boundary.
// Input project_id/host_id are assertions that must match exactly and never
// become trusted identity on their own.
func resolveVirtBinding(ctx context.Context, request capapi.Request, input Input) (virtBinding, error) {
	if err := ctx.Err(); err != nil {
		return virtBinding{}, virtContextFailure(err)
	}
	if request.Credentials == nil || strings.TrimSpace(input.CredentialID) == "" {
		return virtBinding{}, &VirtError{Code: "credential_binding_required", cause: ErrCredentialRequired}
	}
	material, err := request.Credentials.Resolve(ctx, input.CredentialID)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return virtBinding{}, virtContextFailure(ctxErr)
		}
		return virtBinding{}, &VirtError{Code: "credential_unavailable", cause: ErrCredentialRequired}
	}
	projectID := strings.TrimSpace(material.Fields["project_id"])
	hostID := strings.TrimSpace(material.Fields["host_id"])
	if projectID == "" || hostID == "" {
		return virtBinding{}, &VirtError{Code: "credential_incomplete", cause: ErrCredentialRequired}
	}
	if !safeIdentRE.MatchString(projectID) || !safeIdentRE.MatchString(hostID) {
		return virtBinding{}, &VirtError{Code: "credential_invalid", cause: ErrCredentialRequired}
	}
	if input.ProjectID != projectID || input.HostID != hostID {
		return virtBinding{}, &VirtError{Code: "credential_mismatch", cause: ErrCredentialMismatch}
	}
	return virtBinding{projectID: projectID, hostID: hostID}, nil
}

func virtBindingFailureInventory(observedAt, code string, status string) Inventory {
	state := CapabilityState{Name: "binding", Status: status, Detail: code, ObservedAt: observedAt}
	evidence := Evidence{
		ID:         "ev-virt-binding",
		Capability: "binding",
		Source:     "libvirt-readonly-query",
		ObservedAt: observedAt,
		Status:     status,
		Detail:     code,
	}
	return Inventory{
		ObservedAt:   observedAt,
		Mode:         "read_only",
		Status:       StatusError,
		Static:       StaticView{ObservedAt: observedAt, Host: HostStatic{HostRef: "", HypervisorType: CapUnknown, LibvirtVersion: CapUnknown, HypervisorVersion: CapUnknown, Status: status}},
		Dynamic:      DynamicView{ObservedAt: observedAt, Host: HostDynamic{ObservedAt: observedAt}},
		Objects:      []Object{},
		Relations:    []Relation{},
		Evidence:     []Evidence{evidence},
		Capabilities: []CapabilityState{state},
	}
}

// virtFatalError maps fatal engine-level outcomes to a non-nil classified
// error. Explicit soft degraded/partial outcomes (missing fields, malformed
// parse, bounded truncation) keep a nil error; auth/permission, timeout,
// cancellation, execution failures and all-failed collections are fatal.
func virtFatalError(inventory Inventory, ctx context.Context) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return virtContextFailure(err)
		}
	}
	for _, state := range inventory.Capabilities {
		if state.Status == CapTimeout {
			return &VirtError{Code: "timeout", cause: context.DeadlineExceeded}
		}
	}
	for _, state := range inventory.Capabilities {
		if state.Status == CapUnauthorized {
			return &VirtError{Code: "unauthorized", cause: ErrCredentialRequired}
		}
	}
	for _, state := range inventory.Capabilities {
		if state.Status == CapForbidden {
			return &VirtError{Code: "forbidden", cause: ErrForbidden}
		}
	}
	for _, state := range inventory.Capabilities {
		if state.Status == CapUnsupported {
			return &VirtError{Code: "unsupported", cause: ErrUnsupported}
		}
	}
	for _, state := range inventory.Capabilities {
		if state.Status == CapUnavailable {
			return &VirtError{Code: "unavailable", cause: ErrUnavailable}
		}
	}
	if inventory.Status == StatusError {
		return &VirtError{Code: "collection_failed"}
	}
	return nil
}

// Handle executes one read-only virt collection. Validation, missing
// server-bound runner, credential binding failures, permission errors,
// timeouts, cancellation, execution failures and all-failed collections return
// a non-nil classified error while retaining a redacted Output payload. Soft
// degraded/partial outcomes (missing fields, malformed parse, bounded
// truncation) return nil error. Raw command output is never kept or emitted.
func (h *Handler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	if h == nil {
		return capapi.Result{}, errors.New("virt: handler is nil")
	}
	request.Report(1, "virt: validating input")
	input, err := decodeInput(request.Input)
	if err != nil {
		result := capapi.Result{Summary: "virt inventory status=error reason=invalid_input", Artifacts: []string{}}
		return result, &VirtError{Code: "invalid_input"}
	}
	clock := h.Now
	if clock == nil {
		clock = func() time.Time { return time.Now().UTC() }
	}
	observedAt := clock().UTC().Format(time.RFC3339Nano)

	// A missing server-bound read-only runner is never replaced with the local
	// platform virsh. Fail closed before touching any credential or runner.
	if h.Runner == nil {
		inventory := virtBindingFailureInventory(observedAt, "target_binding_required", CapUnsupported)
		request.Report(100, "virt: target binding required")
		return capapi.Result{Output: inventory, Summary: summarizeVirt(inventory), Artifacts: []string{}}, &VirtError{Code: "target_binding_required", cause: ErrTargetBindingRequired}
	}

	timeout := request.Timeout
	if timeout <= 0 {
		timeout = h.DefaultTimeout
	}
	if timeout <= 0 {
		timeout = defaultVirtTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	request.Report(5, "virt: resolving project-bound read-only credential")
	binding, bindErr := resolveVirtBinding(ctx, request, input)
	if bindErr != nil {
		code := virtErrorCode(bindErr)
		status := CapUnauthorized
		switch code {
		case "credential_mismatch":
			status = CapForbidden
		case "credential_unavailable", "cancelled":
			status = CapUnavailable
		case "timeout":
			status = CapTimeout
		}
		inventory := virtBindingFailureInventory(observedAt, code, status)
		request.Report(100, "virt: credential binding failed")
		return capapi.Result{Output: inventory, Summary: summarizeVirt(inventory), Artifacts: []string{}}, bindErr
	}
	maxDomains := h.MaxDomains
	if maxDomains <= 0 {
		maxDomains = defaultMaxDomains
	}
	if maxDomains > maxMaxDomains {
		maxDomains = maxMaxDomains
	}
	r := &virtRun{
		runner:     h.Runner,
		observedAt: observedAt,
		objects:    []Object{},
		relations:  []Relation{},
		evidence:   []Evidence{},
	}
	inventory := r.collect(ctx, request, binding, maxDomains)
	request.Report(100, "virt: collection finished")
	result := capapi.Result{Output: inventory, Summary: summarizeVirt(inventory), Artifacts: []string{}}
	if fatal := virtFatalError(inventory, ctx); fatal != nil {
		return result, fatal
	}
	return result, nil
}

// refFor derives a deterministic, irreversible normalized reference. Raw
// identifiers, UUIDs and domain names never appear in the returned value.
func refFor(kind, value string) string {
	return refForHash(kind, value)
}

func summarizeVirt(inv Inventory) string {
	return fmt.Sprintf("virt inventory status=%s domains=%d objects=%d relations=%d evidence=%d", inv.Status, len(inv.Domains), len(inv.Objects), len(inv.Relations), len(inv.Evidence))
}

// --- run state and status aggregation ------------------------------------------

type commandResult struct {
	Status string
	Detail string
}

type virtRun struct {
	runner     CommandRunner
	observedAt string
	caps       []CapabilityState
	evidence   []Evidence
	objects    []Object
	relations  []Relation
	seq        int
}

func (r *virtRun) record(name, verb, status string, items int, detail string) {
	r.caps = append(r.caps, CapabilityState{Name: name, Status: status, Verb: verb, Items: items, Detail: detail, ObservedAt: r.observedAt})
	r.seq++
	r.evidence = append(r.evidence, Evidence{
		ID:         fmt.Sprintf("ev-virt-%03d", r.seq),
		Capability: name,
		Source:     "libvirt-readonly-query",
		ObservedAt: r.observedAt,
		Status:     status,
		Verb:       verb,
		Items:      items,
		Detail:     detail,
	})
}

func (r *virtRun) recordAggregate(name, verb string, results []commandResult) {
	status, detail := aggregateCommandResults(results)
	r.record(name, verb, status, len(results), detail)
}

// run enforces the read-only whitelist before calling the injected runner and
// maps every runner error to a fixed status/detail pair.
func (r *virtRun) run(ctx context.Context, args ...string) ([]byte, string, string) {
	if !IsReadOnlyCommand(args) {
		return nil, CapForbidden, "command_not_allowed"
	}
	if ctx != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, CapTimeout, "timeout"
		}
		if ctx.Err() != nil {
			return nil, CapUnavailable, "cancelled"
		}
	}
	output, err := r.runner.Run(ctx, args...)
	if err != nil {
		status, detail := classifyRunnerError(err)
		return nil, status, detail
	}
	return output, CapOK, ""
}

func classifyRunnerError(err error) (string, string) {
	switch {
	case err == nil:
		return CapOK, ""
	case errors.Is(err, ErrForbidden):
		return CapForbidden, "forbidden"
	case errors.Is(err, ErrTimeout), errors.Is(err, context.DeadlineExceeded):
		return CapTimeout, "timeout"
	case errors.Is(err, ErrUnsupported):
		return CapUnsupported, "unsupported"
	case errors.Is(err, ErrMalformed):
		return CapDegraded, "malformed"
	case errors.Is(err, ErrCommandNotAllowed):
		return CapForbidden, "command_not_allowed"
	case errors.Is(err, context.Canceled):
		return CapUnavailable, "cancelled"
	default:
		return CapUnavailable, "unavailable"
	}
}

var statusRank = map[string]int{
	CapOK:           0,
	CapUnknown:      1,
	CapPartial:      2,
	CapDegraded:     3,
	CapUnavailable:  4,
	CapTimeout:      5,
	CapUnsupported:  6,
	CapForbidden:    7,
	CapUnauthorized: 8,
}

func rankOf(status string) int {
	if rank, ok := statusRank[status]; ok {
		return rank
	}
	return 0
}

func worseStatus(left, right string) string {
	if rankOf(right) > rankOf(left) {
		return right
	}
	return left
}

func aggregateCommandResults(results []commandResult) (string, string) {
	status := CapOK
	detail := ""
	for _, result := range results {
		candidate := result.Status
		if candidate == "" {
			candidate = CapOK
		}
		if rankOf(candidate) > rankOf(status) {
			status = candidate
			detail = result.Detail
		} else if candidate == status && detail == "" && result.Detail != "" {
			detail = result.Detail
		}
	}
	return status, detail
}

func aggregateVirt(caps []CapabilityState) string {
	hard, soft, okCount := 0, 0, 0
	for _, c := range caps {
		switch c.Status {
		case CapOK:
			okCount++
		case CapPartial, CapDegraded, CapUnknown:
			soft++
		default:
			hard++
		}
	}
	switch {
	case hard > 0 && (okCount > 0 || soft > 0):
		return StatusPartial
	case hard > 0:
		return StatusError
	case soft > 0:
		return StatusDegraded
	default:
		return StatusOK
	}
}

func addMissingFields(list []string, names ...string) []string {
	for _, name := range names {
		if name == "" {
			continue
		}
		exists := false
		for _, existing := range list {
			if existing == name {
				exists = true
				break
			}
		}
		if !exists {
			list = append(list, name)
		}
	}
	return list
}

// --- parsers -------------------------------------------------------------------

type versionInfo struct {
	HypervisorType    string
	LibvirtVersion    string
	ToolVersion       string
	APIVersion        string
	HypervisorVersion string
	Missing           []string
}

func extractVersion(value string) string {
	match := versionRE.FindString(value)
	return match
}

func parseVersionOutput(raw []byte) versionInfo {
	info := versionInfo{HypervisorType: CapUnknown, LibvirtVersion: CapUnknown, HypervisorVersion: CapUnknown}
	values := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		index := strings.Index(line, ":")
		if index < 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(line[:index]))
		value := strings.TrimSpace(line[index+1:])
		if key == "" || value == "" {
			continue
		}
		if _, exists := values[key]; !exists {
			values[key] = value
		}
	}
	compiled := values["compiled against library"]
	usingLib := values["using library"]
	api := values["using api"]
	running := values["running hypervisor"]
	if v := extractVersion(compiled); v != "" {
		info.ToolVersion = v
	}
	if v := extractVersion(usingLib); v != "" {
		info.LibvirtVersion = v
	} else if info.ToolVersion != "" {
		info.LibvirtVersion = info.ToolVersion
	} else {
		info.Missing = append(info.Missing, "libvirt_version")
	}
	if v := extractVersion(api); v != "" {
		info.APIVersion = v
	}
	if running == "" {
		info.Missing = append(info.Missing, "hypervisor_type", "hypervisor_version")
	} else {
		fields := strings.Fields(strings.ToLower(running))
		name := ""
		if len(fields) > 0 {
			name = fields[0]
		}
		switch name {
		case "qemu":
			info.HypervisorType = "qemu"
		case "kvm":
			info.HypervisorType = "kvm"
		default:
			info.Missing = append(info.Missing, "hypervisor_type")
		}
		if v := extractVersion(running); v != "" {
			info.HypervisorVersion = v
		} else {
			info.Missing = append(info.Missing, "hypervisor_version")
		}
	}
	return info
}

type rawDomain struct {
	name       string
	state      string
	stateKnown bool
}

func normalizeDomainState(raw string) (string, bool) {
	value := strings.ToLower(strings.Join(strings.Fields(raw), " "))
	switch value {
	case "running":
		return DomainRunning, true
	case "paused":
		return DomainPaused, true
	case "shut off", "shutoff":
		return DomainShutoff, true
	case "crashed":
		return DomainCrashed, true
	default:
		return DomainUnknown, false
	}
}

func splitDomainState(rest string) (string, string, bool, bool) {
	phrases := []struct {
		phrase string
		norm   string
	}{
		{"in shutdown", DomainUnknown},
		{"pmsuspended", DomainUnknown},
		{"shut off", DomainShutoff},
		{"no state", DomainUnknown},
		{"crashed", DomainCrashed},
		{"running", DomainRunning},
		{"paused", DomainPaused},
		{"blocked", DomainUnknown},
		{"idle", DomainUnknown},
	}
	lowerRest := strings.ToLower(rest)
	for _, entry := range phrases {
		if strings.HasSuffix(lowerRest, " "+entry.phrase) || lowerRest == entry.phrase {
			name := strings.TrimSpace(rest[:len(rest)-len(entry.phrase)])
			if name == "" {
				return "", "", false, false
			}
			known := entry.norm == DomainRunning || entry.norm == DomainPaused || entry.norm == DomainShutoff || entry.norm == DomainCrashed
			return name, entry.norm, known, true
		}
	}
	index := strings.LastIndex(rest, " ")
	if index <= 0 {
		return "", "", false, false
	}
	name := strings.TrimSpace(rest[:index])
	if name == "" {
		return "", "", false, false
	}
	return name, DomainUnknown, false, true
}

// parseDomainList parses virsh list --all. It returns ok=false only when the
// expected header is absent; malformed individual rows are skipped with a
// non-empty detail so the caller can degrade explicitly.
func parseDomainList(raw []byte) ([]rawDomain, bool, string) {
	sawHeader := false
	domains := make([]rawDomain, 0)
	seen := map[string]bool{}
	problem := ""
	for _, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "---") || strings.HasPrefix(trimmed, "===") {
			continue
		}
		fields := strings.Fields(trimmed)
		lower := strings.ToLower(trimmed)
		if !sawHeader && len(fields) >= 3 && strings.EqualFold(fields[0], "id") && strings.Contains(lower, "name") && strings.Contains(lower, "state") {
			sawHeader = true
			continue
		}
		if !sawHeader {
			return nil, false, "malformed_domains"
		}
		if len(fields) < 3 {
			if problem == "" {
				problem = "malformed_row"
			}
			continue
		}
		idToken := fields[0]
		if idToken != "-" {
			if _, err := strconv.Atoi(idToken); err != nil {
				if problem == "" {
					problem = "malformed_row"
				}
				continue
			}
		}
		rest := strings.TrimSpace(strings.TrimPrefix(trimmed, idToken))
		name, state, known, valid := splitDomainState(rest)
		if !valid || !safeDomainArg(name) {
			if problem == "" {
				problem = "unsafe_domain_name"
			}
			continue
		}
		if seen[name] {
			if problem == "" {
				problem = "duplicate_domain"
			}
			continue
		}
		seen[name] = true
		domains = append(domains, rawDomain{name: name, state: state, stateKnown: known})
	}
	if !sawHeader {
		return nil, false, "malformed_domains"
	}
	return domains, true, problem
}

type domainInfo struct {
	State        string
	StateKnown   bool
	VCPUs        int
	VCPUsOK      bool
	MaxMemoryMB  int64
	MaxMemoryOK  bool
	UsedMemoryMB int64
	UsedMemoryOK bool
	OSType       string
	OSTypeOK     bool
	Persistent   bool
	PersistentOK bool
	Autostart    bool
	AutostartOK  bool
	Missing      []string
}

func parseYesNo(value string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "yes", "true", "on", "enable", "enabled":
		return true, true
	case "no", "false", "off", "disable", "disabled":
		return false, true
	default:
		return false, false
	}
}

func parseMemoryKiBToMB(value string) (int64, bool) {
	fields := strings.Fields(value)
	if len(fields) == 0 {
		return 0, false
	}
	number, err := strconv.ParseInt(fields[0], 10, 64)
	if err != nil || number < 0 {
		return 0, false
	}
	unit := "kib"
	if len(fields) > 1 {
		unit = strings.ToLower(fields[1])
	}
	switch unit {
	case "kib", "kb", "k":
		return number / 1024, true
	case "mib", "mb", "m":
		return number, true
	case "gib", "gb", "g":
		return number * 1024, true
	case "tib", "tb", "t":
		return number * 1024 * 1024, true
	case "bytes", "byte", "b":
		return number / (1024 * 1024), true
	default:
		return 0, false
	}
}

func parseDomainInfo(raw []byte) domainInfo {
	var info domainInfo
	values := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		index := strings.Index(line, ":")
		if index < 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(line[:index]))
		value := strings.TrimSpace(line[index+1:])
		if key == "" || value == "" {
			continue
		}
		if _, exists := values[key]; !exists {
			values[key] = value
		}
	}
	if stateRaw, ok := values["state"]; ok {
		if norm, known := normalizeDomainState(stateRaw); known {
			info.State = norm
			info.StateKnown = true
		}
	}
	if !info.StateKnown {
		info.Missing = append(info.Missing, "state")
	}
	if value, ok := values["cpu(s)"]; ok {
		fields := strings.Fields(value)
		if len(fields) > 0 {
			if n, err := strconv.Atoi(fields[0]); err == nil && n >= 0 {
				info.VCPUs = n
				info.VCPUsOK = true
			}
		}
	}
	if !info.VCPUsOK {
		info.Missing = append(info.Missing, "vcpus")
	}
	if value, ok := values["max memory"]; ok {
		if mb, ok := parseMemoryKiBToMB(value); ok {
			info.MaxMemoryMB = mb
			info.MaxMemoryOK = true
		}
	}
	if !info.MaxMemoryOK {
		info.Missing = append(info.Missing, "max_memory_mb")
	}
	if value, ok := values["used memory"]; ok {
		if mb, ok := parseMemoryKiBToMB(value); ok {
			info.UsedMemoryMB = mb
			info.UsedMemoryOK = true
		}
	}
	if value, ok := values["os type"]; ok && safeVirtTokenRE.MatchString(value) {
		info.OSType = strings.ToLower(value)
		info.OSTypeOK = true
	}
	if !info.OSTypeOK {
		info.Missing = append(info.Missing, "os_type")
	}
	if value, ok := values["persistent"]; ok {
		if parsed, ok := parseYesNo(value); ok {
			info.Persistent = parsed
			info.PersistentOK = true
		}
	}
	if !info.PersistentOK {
		info.Missing = append(info.Missing, "persistent")
	}
	if value, ok := values["autostart"]; ok {
		if parsed, ok := parseYesNo(value); ok {
			info.Autostart = parsed
			info.AutostartOK = true
		}
	}
	if !info.AutostartOK {
		info.Missing = append(info.Missing, "autostart")
	}
	return info
}

type domainStats struct {
	VCPUCurrent      int
	VCPUCurrentOK    bool
	CPUTimeNS        int64
	CPUTimeOK        bool
	BalloonCurrentMB int64
	BalloonCurrentOK bool
	Missing          []string
}

func parseDomainStats(raw []byte) domainStats {
	var stats domainStats
	values := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(strings.ToLower(trimmed), "domain:") {
			continue
		}
		index := strings.Index(trimmed, "=")
		if index <= 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(trimmed[:index]))
		value := strings.TrimSpace(trimmed[index+1:])
		if _, exists := values[key]; !exists {
			values[key] = value
		}
	}
	if value, ok := values["vcpu.current"]; ok {
		if n, err := strconv.Atoi(value); err == nil && n >= 0 {
			stats.VCPUCurrent = n
			stats.VCPUCurrentOK = true
		}
	}
	if !stats.VCPUCurrentOK {
		stats.Missing = append(stats.Missing, "vcpu.current")
	}
	if value, ok := values["cpu.time"]; ok {
		if n, err := strconv.ParseInt(value, 10, 64); err == nil && n >= 0 {
			stats.CPUTimeNS = n
			stats.CPUTimeOK = true
		}
	}
	if !stats.CPUTimeOK {
		stats.Missing = append(stats.Missing, "cpu.time")
	}
	if value, ok := values["balloon.current"]; ok {
		if n, err := strconv.ParseInt(value, 10, 64); err == nil && n >= 0 {
			stats.BalloonCurrentMB = n / 1024
			stats.BalloonCurrentOK = true
		}
	}
	return stats
}

type blkListInfo struct {
	diskCount int
	targets   []string
}

func parseDomBlkList(raw []byte) (blkListInfo, string) {
	var info blkListInfo
	sawHeader := false
	for _, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "---") || strings.HasPrefix(trimmed, "===") {
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) == 0 {
			continue
		}
		if !sawHeader && len(fields) >= 2 && strings.EqualFold(fields[0], "type") && strings.EqualFold(fields[1], "device") {
			sawHeader = true
			continue
		}
		if !sawHeader {
			return blkListInfo{}, "malformed_domblklist"
		}
		if len(fields) < 3 {
			return blkListInfo{}, "malformed_row"
		}
		typeName := strings.ToLower(fields[0])
		device := strings.ToLower(fields[1])
		target := fields[2]
		if !safeVirtTokenRE.MatchString(typeName) || !safeVirtTokenRE.MatchString(device) {
			return blkListInfo{}, "malformed_row"
		}
		if device == "disk" {
			if !safeDiskTarget(target) {
				return blkListInfo{}, "malformed_row"
			}
			info.diskCount++
			info.targets = append(info.targets, target)
		}
	}
	if !sawHeader {
		return blkListInfo{}, "malformed_domblklist"
	}
	return info, ""
}

func parseDomBlkInfo(raw []byte) (int64, bool) {
	for _, line := range strings.Split(string(raw), "\n") {
		index := strings.Index(line, ":")
		if index < 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(line[:index]))
		if key != "capacity" {
			continue
		}
		fields := strings.Fields(strings.TrimSpace(line[index+1:]))
		if len(fields) == 0 {
			return 0, false
		}
		number, err := strconv.ParseInt(fields[0], 10, 64)
		if err != nil || number < 0 {
			return 0, false
		}
		unit := "bytes"
		if len(fields) > 1 {
			unit = strings.ToLower(fields[1])
		}
		switch unit {
		case "bytes", "byte", "b":
			return number, true
		case "kib", "kb":
			return number * 1024, true
		case "mib", "mb":
			return number * 1024 * 1024, true
		case "gib", "gb":
			return number * 1024 * 1024 * 1024, true
		default:
			return 0, false
		}
	}
	return 0, false
}

func parseDomIfList(raw []byte) (int, map[string]int, string) {
	sawHeader := false
	count := 0
	types := map[string]int{}
	for _, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "---") || strings.HasPrefix(trimmed, "===") {
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) == 0 {
			continue
		}
		if !sawHeader {
			if len(fields) >= 2 && strings.EqualFold(fields[0], "interface") && strings.EqualFold(fields[1], "type") {
				sawHeader = true
				continue
			}
			return 0, nil, "malformed_domiflist"
		}
		if len(fields) < 2 {
			return 0, nil, "malformed_row"
		}
		typeName := strings.ToLower(fields[1])
		if !ifaceTypeRE.MatchString(typeName) {
			return 0, nil, "malformed_row"
		}
		types[typeName]++
		count++
	}
	if !sawHeader {
		return 0, nil, "malformed_domiflist"
	}
	return count, types, ""
}

// --- collection ----------------------------------------------------------------

func (r *virtRun) collect(ctx context.Context, request capapi.Request, binding virtBinding, maxDomains int) Inventory {
	hostRef := refFor("virt_host", binding.projectID+"\x00"+binding.hostID)

	hostStatic := HostStatic{
		HostRef:           hostRef,
		HypervisorType:    CapUnknown,
		LibvirtVersion:    CapUnknown,
		HypervisorVersion: CapUnknown,
	}
	request.Report(10, "virt: reading libvirt version")
	versionOut, verStatus, verDetail := r.run(ctx, "version")
	versionResult := commandResult{Status: verStatus, Detail: verDetail}
	if verStatus == CapOK {
		info := parseVersionOutput(versionOut)
		hostStatic.HypervisorType = info.HypervisorType
		hostStatic.LibvirtVersion = info.LibvirtVersion
		hostStatic.ToolVersion = info.ToolVersion
		hostStatic.APIVersion = info.APIVersion
		hostStatic.HypervisorVersion = info.HypervisorVersion
		hostStatic.MissingFields = append(hostStatic.MissingFields, info.Missing...)
		if len(info.Missing) > 0 {
			versionResult = commandResult{Status: CapDegraded, Detail: "missing_fields"}
		} else {
			versionResult = commandResult{Status: CapOK}
		}
	} else {
		hostStatic.MissingFields = addMissingFields(hostStatic.MissingFields, "libvirt_version", "hypervisor_type", "hypervisor_version")
	}
	hostStatic.Status = versionResult.Status

	request.Report(20, "virt: listing domains")
	listOut, listStatus, listDetail := r.run(ctx, "list", "--all")
	listResult := commandResult{Status: listStatus, Detail: listDetail}
	var rawDomains []rawDomain
	listObserved := false
	if listStatus == CapOK {
		parsed, ok, detail := parseDomainList(listOut)
		if !ok {
			listResult = commandResult{Status: CapDegraded, Detail: detail}
		} else {
			rawDomains = parsed
			listObserved = true
			if detail != "" {
				listResult = commandResult{Status: CapDegraded, Detail: detail}
			} else {
				listResult = commandResult{Status: CapOK}
			}
		}
	}
	listComplete := listObserved && listResult.Status == CapOK
	if listObserved && len(rawDomains) > maxDomains {
		rawDomains = rawDomains[:maxDomains]
		listComplete = false
		listResult = commandResult{Status: CapDegraded, Detail: "domain_limit_exceeded"}
	}

	var domains []DomainSummary
	var staticDomains []DomainStatic
	var dynamicDomains []DomainDynamic
	if listObserved {
		domains = make([]DomainSummary, 0, len(rawDomains))
		staticDomains = make([]DomainStatic, 0, len(rawDomains))
		dynamicDomains = make([]DomainDynamic, 0, len(rawDomains))
	}
	domainObjects := make([]Object, 0, len(rawDomains))
	infoResults := make([]commandResult, 0, len(rawDomains))
	statsResults := make([]commandResult, 0, len(rawDomains))
	blkResults := make([]commandResult, 0, len(rawDomains))
	blkinfoResults := make([]commandResult, 0)
	ifResults := make([]commandResult, 0, len(rawDomains))
	counts := map[string]int{DomainRunning: 0, DomainPaused: 0, DomainShutoff: 0, DomainCrashed: 0, DomainUnknown: 0}

	if len(rawDomains) > 0 {
		request.Report(30, "virt: reading domain metadata")
	}
	for _, raw := range rawDomains {
		domainRef := refFor("virt_domain", binding.projectID+"\x00"+binding.hostID+"\x00"+raw.name)
		domainStatic := DomainStatic{Ref: domainRef, HostRef: hostRef}
		domainDynamic := DomainDynamic{Ref: domainRef, HostRef: hostRef, State: DomainUnknown, ObservedAt: r.observedAt}
		var staticMissing []string
		var dynamicMissing []string
		stateKnown := false
		if raw.stateKnown {
			domainDynamic.State = raw.state
			stateKnown = true
		}

		// dominfo: static configuration and primary runtime state.
		infoOut, st, detail := r.run(ctx, "dominfo", raw.name)
		infoRes := commandResult{Status: st, Detail: detail}
		var infoUsedMemoryMB *int64
		if st == CapOK {
			info := parseDomainInfo(infoOut)
			if info.StateKnown {
				domainDynamic.State = info.State
				stateKnown = true
			}
			if info.VCPUsOK {
				domainStatic.VCPUs = intPtr(info.VCPUs)
			}
			if info.MaxMemoryOK {
				domainStatic.MaxMemoryMB = int64Ptr(info.MaxMemoryMB)
			}
			if info.OSTypeOK {
				domainStatic.OSType = info.OSType
			}
			if info.PersistentOK {
				domainStatic.Persistent = boolPtr(info.Persistent)
			}
			if info.AutostartOK {
				domainStatic.Autostart = boolPtr(info.Autostart)
			}
			if info.UsedMemoryOK {
				value := info.UsedMemoryMB
				infoUsedMemoryMB = &value
			}
			for _, key := range info.Missing {
				if key == "state" {
					dynamicMissing = addMissingFields(dynamicMissing, "dominfo.state")
				} else {
					staticMissing = addMissingFields(staticMissing, key)
				}
			}
			if len(info.Missing) > 0 {
				infoRes = commandResult{Status: CapDegraded, Detail: "missing_fields"}
			}
		} else {
			staticMissing = addMissingFields(staticMissing, "vcpus", "max_memory_mb", "os_type", "persistent", "autostart")
		}
		infoResults = append(infoResults, infoRes)

		// domstats: runtime resource usage summary.
		statsOut, st, detail := r.run(ctx, "domstats", raw.name)
		statsRes := commandResult{Status: st, Detail: detail}
		if st == CapOK {
			stats := parseDomainStats(statsOut)
			if stats.VCPUCurrentOK {
				domainDynamic.VCPUCurrent = intPtr(stats.VCPUCurrent)
			}
			if stats.CPUTimeOK {
				domainDynamic.CPUTimeNS = int64Ptr(stats.CPUTimeNS)
			}
			if infoUsedMemoryMB != nil {
				domainDynamic.MemoryUsedMB = infoUsedMemoryMB
			} else if stats.BalloonCurrentOK {
				value := stats.BalloonCurrentMB
				domainDynamic.MemoryUsedMB = int64Ptr(value)
			} else {
				dynamicMissing = addMissingFields(dynamicMissing, "memory_used_mb")
			}
			for _, key := range stats.Missing {
				switch key {
				case "vcpu.current":
					dynamicMissing = addMissingFields(dynamicMissing, "vcpu_current")
				case "cpu.time":
					dynamicMissing = addMissingFields(dynamicMissing, "cpu_time_ns")
				}
			}
			if len(stats.Missing) > 0 {
				statsRes = commandResult{Status: CapDegraded, Detail: "missing_fields"}
			}
		} else {
			dynamicMissing = addMissingFields(dynamicMissing, "vcpu_current", "cpu_time_ns")
			if infoUsedMemoryMB != nil {
				domainDynamic.MemoryUsedMB = infoUsedMemoryMB
			} else {
				dynamicMissing = addMissingFields(dynamicMissing, "memory_used_mb")
			}
		}
		statsResults = append(statsResults, statsRes)

		// domblklist + domblkinfo: disk count and capacity summary only.
		blkOut, st, detail := r.run(ctx, "domblklist", raw.name, "--details")
		blkRes := commandResult{Status: st, Detail: detail}
		var domainBlkinfo []commandResult
		if st == CapOK {
			info, parseDetail := parseDomBlkList(blkOut)
			if parseDetail != "" {
				blkRes = commandResult{Status: CapDegraded, Detail: parseDetail}
				staticMissing = addMissingFields(staticMissing, "disk_count", "disk_capacity_bytes")
			} else {
				diskCount := info.diskCount
				domainStatic.DiskCount = intPtr(diskCount)
				if len(info.targets) == 0 {
					zero := int64(0)
					domainStatic.DiskCapacityBytes = int64Ptr(zero)
					domainBlkinfo = append(domainBlkinfo, commandResult{Status: CapOK})
				} else {
					var total int64
					capacityOK := true
					for _, target := range info.targets {
						capOut, cst, cdetail := r.run(ctx, "domblkinfo", raw.name, target)
						ci := commandResult{Status: cst, Detail: cdetail}
						if cst == CapOK {
							if capacity, ok := parseDomBlkInfo(capOut); ok {
								total += capacity
							} else {
								capacityOK = false
								ci = commandResult{Status: CapDegraded, Detail: "malformed_capacity"}
							}
						} else {
							capacityOK = false
						}
						domainBlkinfo = append(domainBlkinfo, ci)
					}
					if capacityOK {
						domainStatic.DiskCapacityBytes = int64Ptr(total)
					} else {
						staticMissing = addMissingFields(staticMissing, "disk_capacity_bytes")
					}
				}
			}
		} else {
			staticMissing = addMissingFields(staticMissing, "disk_count", "disk_capacity_bytes")
		}
		blkResults = append(blkResults, blkRes)
		blkinfoResults = append(blkinfoResults, domainBlkinfo...)

		// domiflist: interface count and type summary only (no MAC/IP/source).
		ifOut, st, detail := r.run(ctx, "domiflist", raw.name)
		ifRes := commandResult{Status: st, Detail: detail}
		if st == CapOK {
			count, types, parseDetail := parseDomIfList(ifOut)
			if parseDetail != "" {
				ifRes = commandResult{Status: CapDegraded, Detail: parseDetail}
				staticMissing = addMissingFields(staticMissing, "interface_count", "interface_types")
			} else {
				domainStatic.InterfaceCount = intPtr(count)
				domainStatic.InterfaceTypes = types
			}
		} else {
			staticMissing = addMissingFields(staticMissing, "interface_count", "interface_types")
		}
		ifResults = append(ifResults, ifRes)

		if !stateKnown || domainDynamic.State == DomainUnknown {
			domainDynamic.State = DomainUnknown
			if !containsString(dynamicMissing, "dominfo.state") {
				dynamicMissing = addMissingFields(dynamicMissing, "state")
			}
		}
		counts[domainDynamic.State]++

		domainStatic.MissingFields = staticMissing
		domainDynamic.MissingFields = dynamicMissing
		domainResults := []commandResult{infoRes, statsRes, blkRes, ifRes}
		domainResults = append(domainResults, domainBlkinfo...)
		domainStatus, _ := aggregateCommandResults(domainResults)
		allMissing := append(append([]string{}, staticMissing...), dynamicMissing...)
		if len(allMissing) > 0 && rankOf(domainStatus) < rankOf(CapDegraded) {
			domainStatus = CapDegraded
		}
		domains = append(domains, DomainSummary{Ref: domainRef, HostRef: hostRef, Status: domainStatus, Static: domainStatic, Dynamic: domainDynamic, MissingFields: allMissing})
		staticDomains = append(staticDomains, domainStatic)
		dynamicDomains = append(dynamicDomains, domainDynamic)
		domainObjects = append(domainObjects, Object{Type: "virt_domain", ID: domainRef, Scope: "both", Status: domainStatus, ObservedAt: r.observedAt, Static: domainStatic, Dynamic: domainDynamic, MissingFields: allMissing})
		r.relations = append(r.relations, Relation{Kind: "virt_hosts", SourceType: "virt_host", TargetType: "virt_domain", SourceID: hostRef, TargetID: domainRef, ObservedAt: r.observedAt})
	}

	hostDynamic := HostDynamic{HostRef: hostRef, ObservedAt: r.observedAt}
	if listComplete {
		total := len(domains)
		hostDynamic.DomainsTotal = intPtr(total)
		hostDynamic.Running = intPtr(counts[DomainRunning])
		hostDynamic.Paused = intPtr(counts[DomainPaused])
		hostDynamic.Shutoff = intPtr(counts[DomainShutoff])
		hostDynamic.Crashed = intPtr(counts[DomainCrashed])
		hostDynamic.Unknown = intPtr(counts[DomainUnknown])
	} else {
		hostDynamic.MissingFields = addMissingFields(hostDynamic.MissingFields, "domain_counts")
	}
	hostStatus := worseStatus(versionResult.Status, listResult.Status)
	hostStatic.Status = versionResult.Status
	hostMissing := append([]string{}, hostStatic.MissingFields...)
	if !listObserved {
		hostMissing = addMissingFields(hostMissing, "domains")
	}
	hostMissing = addMissingFields(hostMissing, hostDynamic.MissingFields...)
	hostSummary := HostSummary{Ref: hostRef, Status: hostStatus, Static: hostStatic, Dynamic: hostDynamic, MissingFields: hostMissing}

	// Emit normalized objects: host first, then domains.
	r.objects = append(r.objects, Object{Type: "virt_host", ID: hostRef, Scope: "both", Status: hostStatus, ObservedAt: r.observedAt, Static: hostStatic, Dynamic: hostDynamic, MissingFields: hostMissing})
	r.objects = append(r.objects, domainObjects...)

	// Record capability states/evidence in deterministic order.
	r.record("host.version", "version", versionResult.Status, 1, versionResult.Detail)
	listItems := 0
	if listObserved {
		listItems = len(rawDomains)
	}
	r.record("domains.list", "list", listResult.Status, listItems, listResult.Detail)
	if len(rawDomains) > 0 {
		r.recordAggregate("domain.dominfo", "dominfo", infoResults)
		r.recordAggregate("domain.domstats", "domstats", statsResults)
		r.recordAggregate("domain.domblklist", "domblklist", blkResults)
		r.recordAggregate("domain.domblkinfo", "domblkinfo", blkinfoResults)
		r.recordAggregate("domain.domiflist", "domiflist", ifResults)
	}

	inventory := Inventory{
		ObservedAt:   r.observedAt,
		Mode:         "read_only",
		Status:       aggregateVirt(r.caps),
		HostRef:      hostRef,
		Host:         hostSummary,
		Domains:      domains,
		Static:       StaticView{ObservedAt: r.observedAt, Host: hostStatic, Domains: staticDomains},
		Dynamic:      DynamicView{ObservedAt: r.observedAt, Host: hostDynamic, Domains: dynamicDomains},
		Objects:      r.objects,
		Relations:    r.relations,
		Evidence:     r.evidence,
		Capabilities: r.caps,
	}
	return inventory
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}
