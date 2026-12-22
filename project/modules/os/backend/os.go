// Package backend implements the OS inventory capability for the local host.
package backend

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	capapi "ops-platform/platform/core/api/capabilities"
)

// CapabilityInventory is the OS inventory capability ID.
const CapabilityInventory = "os.inventory"

// Runner executes one local command; tests replace it.
type Runner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
}

// ExecRunner runs real commands on the local host.
type ExecRunner struct{}

func (ExecRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	output, err := exec.CommandContext(ctx, name, args...).Output()
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return output, nil
}

// Inventory is the normalized OS inventory output.
type Inventory struct {
	Hostname string            `json:"hostname"`
	Distro   string            `json:"distro"`
	Version  string            `json:"version"`
	IDLike   string            `json:"id_like"`
	Kernel   string            `json:"kernel"`
	Arch     string            `json:"arch"`
	Fields   map[string]string `json:"fields"`
}

// InventoryHandler collects hostname, os-release, kernel and arch.
type InventoryHandler struct {
	Runner Runner
}

func NewInventoryHandler(runner Runner) *InventoryHandler {
	return &InventoryHandler{Runner: runner}
}

func (h *InventoryHandler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	if h.Runner == nil {
		return capapi.Result{}, fmt.Errorf("os inventory: runner is nil")
	}
	if request.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, request.Timeout)
		defer cancel()
	}
	request.Report(10, "reading hostname")
	hostname, err := h.Runner.Run(ctx, "hostname")
	if err != nil {
		return capapi.Result{}, fmt.Errorf("os inventory hostname: %w", err)
	}
	request.Report(40, "reading os-release")
	release, err := h.Runner.Run(ctx, "cat", "/etc/os-release")
	if err != nil {
		return capapi.Result{}, fmt.Errorf("os inventory os-release: %w", err)
	}
	request.Report(70, "reading kernel")
	kernel, err := h.Runner.Run(ctx, "uname", "-r")
	if err != nil {
		return capapi.Result{}, fmt.Errorf("os inventory kernel: %w", err)
	}
	arch, err := h.Runner.Run(ctx, "uname", "-m")
	if err != nil {
		return capapi.Result{}, fmt.Errorf("os inventory arch: %w", err)
	}
	inventory := ParseInventory(string(hostname), string(release), string(kernel), string(arch))
	request.Report(100, "os inventory done")
	summary := fmt.Sprintf("OS %s %s kernel=%s arch=%s", inventory.Distro, inventory.Version, inventory.Kernel, inventory.Arch)
	return capapi.Result{Output: inventory, Summary: summary}, nil
}

// ParseInventory normalizes hostname, /etc/os-release, kernel and arch.
func ParseInventory(hostname, release, kernel, arch string) Inventory {
	fields := parseOSRelease(release)
	return Inventory{
		Hostname: strings.TrimSpace(hostname),
		Distro:   firstNonEmpty(fields["name"], fields["pretty_name"], fields["id"]),
		Version:  firstNonEmpty(fields["version_id"], fields["version"]),
		IDLike:   fields["id_like"],
		Kernel:   strings.TrimSpace(kernel),
		Arch:     strings.TrimSpace(arch),
		Fields:   fields,
	}
}

func parseOSRelease(content string) map[string]string {
	fields := map[string]string{}
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		key, value, ok := strings.Cut(trimmed, "=")
		if !ok {
			continue
		}
		cleaned := strings.TrimSpace(value)
		cleaned = strings.Trim(cleaned, "\\\"")
		fields[strings.ToLower(strings.TrimSpace(key))] = cleaned
	}
	return fields
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
