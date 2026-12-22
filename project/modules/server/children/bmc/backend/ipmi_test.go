package backend

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

type fakeRunner struct {
	outputs map[string]string
	calls   [][]string
}

func (f *fakeRunner) Run(_ context.Context, args ...string) ([]byte, error) {
	call := append([]string(nil), args...)
	f.calls = append(f.calls, call)
	joined := strings.Join(args, " ")
	for command, output := range f.outputs {
		if strings.HasSuffix(joined, command) {
			return []byte(output), nil
		}
	}
	return []byte(""), nil
}

const mcInfo = `Manufacturer Name          : Dell Inc.
Product Name               : iDRAC
Firmware Revision          : 6.10
Serial Number              : MC123
`

const fruPrint = `Board Manufacturer         : Dell
Board Product Name         : PowerEdge R740
Board Serial               : FRU123
Product Manufacturer       : Dell Inc.
Product Name               : PowerEdge
`

const sdrList = `Inlet Temp         | 22 degrees C      | ok
CPU Temp           | 45 degrees C      | ok
`

func TestInventoryHandleUsesRunnerAndParses(t *testing.T) {
	t.Setenv("IPMI_PASSWORD", "secret")
	runner := &fakeRunner{outputs: map[string]string{
		"mc info":   mcInfo,
		"fru print": fruPrint,
		"sdr list":  sdrList,
	}}
	handler := NewInventoryHandler(runner)
	var progress []int
	request := capapi.Request{
		Input:    json.RawMessage(`{"host":"10.0.0.1","username":"admin","interface":"lanplus"}`),
		Timeout:  5 * time.Second,
		Attempt:  1,
		Progress: func(percent int, _ string) { progress = append(progress, percent) },
	}
	result, err := handler.Handle(context.Background(), request)
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	inventory, ok := result.Output.(Inventory)
	if !ok {
		t.Fatalf("output type = %T", result.Output)
	}
	if inventory.Manufacturer != "Dell Inc." || inventory.Product != "iDRAC" || inventory.Serial != "MC123" || inventory.Firmware != "6.10" {
		t.Fatalf("unexpected inventory: %+v", inventory)
	}
	if inventory.FRU["board serial"] != "FRU123" || len(inventory.Sensors) != 2 || inventory.Sensors[1].Name != "CPU Temp" {
		t.Fatalf("unexpected fru/sensors: %+v / %+v", inventory.FRU, inventory.Sensors)
	}
	wantProgress := []int{5, 35, 70, 100}
	if len(progress) != len(wantProgress) {
		t.Fatalf("progress = %v, want %v", progress, wantProgress)
	}
	for index, want := range wantProgress {
		if progress[index] != want {
			t.Fatalf("progress = %v, want %v", progress, wantProgress)
		}
	}
	if len(runner.calls) != 3 {
		t.Fatalf("calls = %d, want 3", len(runner.calls))
	}
	for _, call := range runner.calls {
		joined := strings.Join(call, " ")
		if !strings.Contains(joined, "-E") {
			t.Fatalf("call missing -E: %v", call)
		}
		if strings.Contains(joined, "secret") {
			t.Fatalf("password leaked into args: %v", call)
		}
		if !strings.Contains(joined, "-H 10.0.0.1") || !strings.Contains(joined, "-I lanplus") {
			t.Fatalf("call missing host/interface: %v", call)
		}
	}
}

func TestInventoryRequiresPasswordEnv(t *testing.T) {
	t.Setenv("IPMI_PASSWORD", "")
	handler := NewInventoryHandler(&fakeRunner{})
	_, err := handler.Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"host":"10.0.0.1"}`)})
	if err == nil || !strings.Contains(err.Error(), "IPMI_PASSWORD") {
		t.Fatalf("want IPMI_PASSWORD error, got %v", err)
	}
}

type recordingRegistry struct {
	ids      []string
	handlers map[string]capapi.Handler
}

func (r *recordingRegistry) Register(id string, handler capapi.Handler) error {
	if r.handlers == nil {
		r.handlers = map[string]capapi.Handler{}
	}
	r.ids = append(r.ids, id)
	r.handlers[id] = handler
	return nil
}
