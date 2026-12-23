// Package backend implements the BMC inventory capability in Go.
package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/api/storage"
)

// CapabilityInventory is the BMC inventory capability ID.
const CapabilityInventory = "server.bmc.inventory"

// Runner executes one ipmitool invocation.
type Runner interface {
	Run(ctx context.Context, args ...string) ([]byte, error)
}

// ExecRunner runs the real ipmitool binary.
type ExecRunner struct{}

func (ExecRunner) Run(ctx context.Context, args ...string) ([]byte, error) {
	command := exec.CommandContext(ctx, "ipmitool", args...)
	output, err := command.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return nil, fmt.Errorf("ipmitool %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, fmt.Errorf("ipmitool %s: %w", strings.Join(args, " "), err)
	}
	return output, nil
}

// Input is the module input for an inventory run.
type Input struct {
	Host      string `json:"host"`
	Username  string `json:"username"`
	Interface string `json:"interface"`
}

// Sensor is one SDR reading.
type Sensor struct {
	Name    string `json:"name"`
	Reading string `json:"reading"`
	Status  string `json:"status"`
}

// Inventory is the normalized BMC inventory output.
type Inventory struct {
	Host         string            `json:"host"`
	Manufacturer string            `json:"manufacturer"`
	Product      string            `json:"product"`
	Serial       string            `json:"serial"`
	Firmware     string            `json:"firmware"`
	FRU          map[string]string `json:"fru"`
	Sensors      []Sensor          `json:"sensors"`
}

// InventoryHandler runs ipmitool mc info, fru print and sdr list.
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
		return capapi.Result{}, fmt.Errorf("bmc inventory: runner is nil")
	}
	if strings.TrimSpace(os.Getenv("IPMI_PASSWORD")) == "" {
		return capapi.Result{}, fmt.Errorf("bmc inventory: IPMI_PASSWORD is required")
	}
	var input Input
	if len(bytes.TrimSpace(request.Input)) == 0 {
		return capapi.Result{}, fmt.Errorf("bmc inventory: input is required")
	}
	if err := json.Unmarshal(request.Input, &input); err != nil {
		return capapi.Result{}, fmt.Errorf("bmc inventory: invalid input: %w", err)
	}
	if strings.TrimSpace(input.Host) == "" {
		return capapi.Result{}, fmt.Errorf("bmc inventory: host is required")
	}
	if request.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, request.Timeout)
		defer cancel()
	}
	request.Report(5, "bmc inventory start")
	base := ipmiBaseArgs(input)
	mcOutput, err := h.Runner.Run(ctx, append(append([]string{}, base...), "mc", "info")...)
	if err != nil {
		return capapi.Result{}, fmt.Errorf("bmc inventory mc info: %w", err)
	}
	request.Report(35, "mc info collected")
	fruOutput, err := h.Runner.Run(ctx, append(append([]string{}, base...), "fru", "print")...)
	if err != nil {
		return capapi.Result{}, fmt.Errorf("bmc inventory fru print: %w", err)
	}
	request.Report(70, "fru collected")
	sdrOutput, err := h.Runner.Run(ctx, append(append([]string{}, base...), "sdr", "list")...)
	if err != nil {
		return capapi.Result{}, fmt.Errorf("bmc inventory sdr list: %w", err)
	}
	inventory := ParseInventory(input.Host, string(mcOutput), string(fruOutput), string(sdrOutput))
	summary := fmt.Sprintf("BMC %s %s serial=%s sensors=%d", inventory.Manufacturer, inventory.Product, inventory.Serial, len(inventory.Sensors))
	persisted, err := h.persist(ctx, request, input, inventory)
	if err != nil {
		return capapi.Result{}, fmt.Errorf("bmc inventory persist: %w", err)
	}
	if !persisted {
		summary += " (not persisted: missing serial)"
	}
	request.Report(100, "bmc inventory done")
	return capapi.Result{Output: inventory, Summary: summary, Artifacts: []string{}}, nil
}

// persist writes the server object keyed by its serial so re-collection is
// idempotent. An empty serial is not an identity, so nothing is written.
func (h *InventoryHandler) persist(ctx context.Context, request capapi.Request, input Input, inventory Inventory) (bool, error) {
	if h.Storage == nil {
		return false, nil
	}
	serial := strings.ToLower(strings.TrimSpace(inventory.Serial))
	if serial == "" {
		return false, nil
	}
	now := time.Now().UTC()
	if err := h.Storage.UpsertObjectType(ctx, storage.ObjectType{
		Name:        "server",
		DisplayName: "服务器",
		ModuleID:    "server.bmc",
		Source:      "module",
		CreatedAt:   now,
	}); err != nil {
		return false, err
	}
	name := strings.TrimSpace(inventory.Product)
	if name == "" {
		name = "server"
	}
	asset := storage.Asset{
		ObjectType:      "server",
		Name:            name,
		IdentityKey:     serial,
		Vendor:          strings.ToLower(strings.TrimSpace(inventory.Manufacturer)),
		Version:         strings.TrimSpace(inventory.Firmware),
		Labels:          map[string]string{"bmc_ip": input.Host, "source": "bmc"},
		LastExecutionID: request.ExecutionID,
		LastSeenAt:      now,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	return true, h.Storage.UpsertAsset(ctx, asset)
}

func ipmiBaseArgs(input Input) []string {
	args := make([]string, 0, 8)
	if strings.TrimSpace(input.Interface) != "" {
		args = append(args, "-I", input.Interface)
	}
	args = append(args, "-H", input.Host)
	if strings.TrimSpace(input.Username) != "" {
		args = append(args, "-U", input.Username)
	}
	return append(args, "-E")
}

func parseKeyValues(output string) map[string]string {
	values := map[string]string{}
	for _, line := range strings.Split(output, "\n") {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(parts[0]))
		value := strings.TrimSpace(parts[1])
		if key != "" && value != "" {
			values[key] = value
		}
	}
	return values
}

// ParseInventory normalizes mc info, fru print and sdr list output.
func ParseInventory(host, mcOutput, fruOutput, sdrOutput string) Inventory {
	mc := parseKeyValues(mcOutput)
	fru := parseKeyValues(fruOutput)
	inventory := Inventory{
		Host:         host,
		Manufacturer: firstValue(mc, "manufacturer name", "manufacturer"),
		Product:      firstValue(mc, "product name"),
		Serial:       firstValue(mc, "serial number", "product serial"),
		Firmware:     firstValue(mc, "firmware revision"),
		FRU:          fru,
		Sensors:      []Sensor{},
	}
	if inventory.Manufacturer == "" {
		inventory.Manufacturer = firstValue(fru, "board manufacturer", "product manufacturer")
	}
	if inventory.Product == "" {
		inventory.Product = firstValue(fru, "board product name", "product name")
	}
	if inventory.Serial == "" {
		inventory.Serial = firstValue(fru, "board serial", "product serial")
	}
	for _, line := range strings.Split(sdrOutput, "\n") {
		parts := strings.Split(line, "|")
		if len(parts) < 2 {
			continue
		}
		name := strings.TrimSpace(parts[0])
		reading := strings.TrimSpace(parts[1])
		if name == "" || reading == "" {
			continue
		}
		status := ""
		if len(parts) >= 3 {
			status = strings.TrimSpace(parts[2])
		}
		inventory.Sensors = append(inventory.Sensors, Sensor{Name: name, Reading: reading, Status: status})
	}
	return inventory
}

func firstValue(values map[string]string, keys ...string) string {
	for _, key := range keys {
		if value := values[key]; value != "" {
			return value
		}
	}
	return ""
}
