// Package backend implements the OS inventory capability for the local host.
package backend

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/api/storage"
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
	Runner  Runner
	Storage storage.Store
}

func NewInventoryHandler(runner Runner, objectStore ...storage.Store) *InventoryHandler {
	handler := &InventoryHandler{Runner: runner}
	if len(objectStore) > 0 {
		handler.Storage = objectStore[0]
	}
	return handler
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
	summary := fmt.Sprintf("OS %s %s kernel=%s arch=%s", inventory.Distro, inventory.Version, inventory.Kernel, inventory.Arch)
	persisted, err := h.persist(ctx, request, inventory)
	if err != nil {
		return capapi.Result{}, fmt.Errorf("os inventory persist: %w", err)
	}
	if !persisted {
		summary += " (not persisted: missing hostname)"
	}
	request.Report(100, "os inventory done")
	return capapi.Result{Output: inventory, Summary: summary}, nil
}

// persist writes the OS object keyed by hostname.
func (h *InventoryHandler) persist(ctx context.Context, request capapi.Request, inventory Inventory) (bool, error) {
	if h.Storage == nil {
		return false, nil
	}
	hostname := strings.ToLower(strings.TrimSpace(inventory.Hostname))
	if hostname == "" {
		return false, nil
	}
	now := time.Now().UTC()
	if err := h.Storage.UpsertObjectType(ctx, storage.ObjectType{
		Name:        "os",
		DisplayName: "操作系统",
		ModuleID:    "os",
		Source:      "module",
		CreatedAt:   now,
	}); err != nil {
		return false, err
	}
	version := strings.TrimSpace(strings.Join([]string{inventory.Distro, inventory.Version}, " "))
	asset := storage.Asset{
		ObjectType:      "os",
		Name:            hostname,
		IdentityKey:     hostname,
		OS:              strings.TrimSpace(inventory.Distro),
		Version:         version,
		Labels:          map[string]string{"kernel": inventory.Kernel, "arch": inventory.Arch, "source": "os"},
		LastExecutionID: request.ExecutionID,
		LastSeenAt:      now,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	return true, h.Storage.UpsertAsset(ctx, asset)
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
