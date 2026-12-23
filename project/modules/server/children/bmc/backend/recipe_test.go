package backend

import (
	"context"
	"strings"
	"testing"

	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/api/recipe"
)

const mcInfo = `Manufacturer Name          : Dell Inc.
Product Name               : iDRAC
Firmware Revision          : 6.10
Serial Number              : MC123
`

const fruPrint = `Board Manufacturer         : Dell
Board Product Name         : PowerEdge R740
Board Serial               : FRU123
`

const sdrList = `Inlet Temp         | 22 degrees C      | ok
CPU Temp           | 45 degrees C      | ok
`

// stubRunner returns recorded command output without touching hardware.
type stubRunner struct{ calls []string }

func (s *stubRunner) Run(_ context.Context, command string, _ map[string]string) ([]byte, error) {
	s.calls = append(s.calls, command)
	switch {
	case strings.Contains(command, "mc info"):
		return []byte(mcInfo), nil
	case strings.Contains(command, "fru print"):
		return []byte(fruPrint), nil
	case strings.Contains(command, "sdr list"):
		return []byte(sdrList), nil
	}
	return nil, nil
}

func TestRecipeInventoryOffline(t *testing.T) {
	objectStore := newFakeStore()
	runner := &stubRunner{}
	handler, err := recipe.New(testModules{dir: ".."}, "server.bmc", "commands/inventory.yaml", objectStore, recipe.WithRunner(runner))
	if err != nil {
		t.Fatalf("recipe.New: %v", err)
	}
	result, err := handler.Handle(context.Background(), capapi.Request{
		ExecutionID: "exec-1",
		Input:       []byte(`{"host":"10.0.0.1","username":"admin","interface":"lanplus"}`),
	})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if len(runner.calls) != 3 {
		t.Fatalf("commands = %d, want 3", len(runner.calls))
	}
	outputs, ok := result.Output.(map[string]any)
	if !ok {
		t.Fatalf("output type = %T", result.Output)
	}
	mc, ok := outputs["mc"].(map[string]any)
	if !ok {
		t.Fatalf("mc output = %T", outputs["mc"])
	}
	if mc["manufacturer_name"] != "Dell Inc." || mc["product_name"] != "iDRAC" || mc["serial_number"] != "MC123" {
		t.Fatalf("unexpected mc: %+v", mc)
	}
	sdr, ok := outputs["sdr"].(map[string]any)
	if !ok || sdr["count"] != 2 {
		t.Fatalf("unexpected sdr: %+v", outputs["sdr"])
	}
	if len(objectStore.upserted) != 1 {
		t.Fatalf("emitted assets = %d", len(objectStore.upserted))
	}
	asset := objectStore.upserted[0]
	if !strings.EqualFold(asset.IdentityKey, "mc123") || asset.Name != "iDRAC" || asset.Vendor != "Dell Inc." {
		t.Fatalf("unexpected asset: %+v", asset)
	}
	if asset.Labels["bmc_ip"] != "10.0.0.1" {
		t.Fatalf("labels = %+v", asset.Labels)
	}
}
