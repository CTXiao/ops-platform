package backend

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/modules/cluster/children/k8s/backend"
)

// CapabilityReplace is the high-risk TLS certificate rotation capability.
const CapabilityReplace = "cluster.k8s.cert.replace"

// secretRefRE accepts references only; raw credential material is rejected.
var secretRefRE = regexp.MustCompile(`^(vault|env|secret|ref)://[A-Za-z0-9._/-]+$`)

// Input is the rotation request. NewSecret must be a reference, never a value.
type Input struct {
	Kubeconfig string `json:"kubeconfig"`
	Context    string `json:"context"`
	Namespace  string `json:"namespace"`
	Name       string `json:"name"`
	NewSecret  string `json:"new_secret"`
	Workload   string `json:"workload"`
}

// Plan is the returned rotation summary.
type Plan struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	SecretRef string `json:"secret_ref"`
	Workload  string `json:"workload,omitempty"`
	Patched   bool   `json:"patched"`
	RolledOut bool   `json:"rolled_out"`
	RotatedAt string `json:"rotated_at"`
}

// ReplaceHandler patches the secret annotation and restarts the workload.
type ReplaceHandler struct {
	Runner kubectl.Runner
	Now    func() time.Time
}

func NewReplaceHandler(runner kubectl.Runner) *ReplaceHandler {
	return &ReplaceHandler{Runner: runner, Now: func() time.Time { return time.Now().UTC() }}
}

func (h *ReplaceHandler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	if h.Runner == nil {
		return capapi.Result{}, fmt.Errorf("k8s cert replace: runner is nil")
	}
	var input Input
	if len(strings.TrimSpace(string(request.Input))) == 0 {
		return capapi.Result{}, fmt.Errorf("k8s cert replace: input is required")
	}
	if err := json.Unmarshal(request.Input, &input); err != nil {
		return capapi.Result{}, fmt.Errorf("k8s cert replace: invalid input: %w", err)
	}
	input.Namespace = strings.TrimSpace(input.Namespace)
	input.Name = strings.TrimSpace(input.Name)
	input.NewSecret = strings.TrimSpace(input.NewSecret)
	input.Workload = strings.TrimSpace(input.Workload)
	if input.Namespace == "" || input.Name == "" || input.NewSecret == "" {
		return capapi.Result{}, fmt.Errorf("k8s cert replace: namespace, name and new_secret are required")
	}
	if !secretRefRE.MatchString(input.NewSecret) {
		return capapi.Result{}, fmt.Errorf("k8s cert replace: new_secret must be a reference (vault://, env://, secret://, ref://)")
	}
	now := h.Now()
	masked := maskRef(input.NewSecret)
	args := kubectl.BaseArgs(input.Kubeconfig, input.Context)
	request.Report(10, "validating secret")
	if _, err := h.Runner.Run(ctx, append(args, "get", "secret", input.Name, "-n", input.Namespace, "-o", "json")...); err != nil {
		return capapi.Result{}, fmt.Errorf("k8s cert replace: secret %s/%s not readable: %w", input.Namespace, input.Name, err)
	}
	patch := map[string]any{
		"metadata": map[string]any{
			"annotations": map[string]string{
				"ops-platform/secret-ref": masked,
				"ops-platform/rotated-at": now.Format(time.RFC3339),
			},
		},
	}
	patchJSON, err := json.Marshal(patch)
	if err != nil {
		return capapi.Result{}, fmt.Errorf("k8s cert replace: build patch: %w", err)
	}
	request.Report(40, "patching secret")
	if _, err := h.Runner.Run(ctx, append(args, "patch", "secret", input.Name, "-n", input.Namespace, "--type", "merge", "-p", string(patchJSON))...); err != nil {
		return capapi.Result{}, fmt.Errorf("k8s cert replace: patch failed: %w", err)
	}
	plan := Plan{Namespace: input.Namespace, Name: input.Name, SecretRef: masked, Workload: input.Workload, Patched: true, RotatedAt: now.Format(time.RFC3339)}
	if input.Workload != "" {
		request.Report(70, "restarting workload")
		if _, err := h.Runner.Run(ctx, append(args, "rollout", "restart", "deployment/"+input.Workload, "-n", input.Namespace)...); err != nil {
			return capapi.Result{}, fmt.Errorf("k8s cert replace: rollout failed: %w", err)
		}
		plan.RolledOut = true
	}
	request.Report(100, "cert rotation done")
	return capapi.Result{
		Output:  plan,
		Summary: fmt.Sprintf("rotated %s/%s ref=%s rollout=%t", input.Namespace, input.Name, masked, plan.RolledOut),
	}, nil
}

func maskRef(ref string) string {
	index := strings.Index(ref, "://")
	if index < 0 {
		return "***"
	}
	rest := ref[index+3:]
	if len(rest) <= 4 {
		return ref[:index+3] + "***"
	}
	return ref[:index+3] + "***" + rest[len(rest)-4:]
}
