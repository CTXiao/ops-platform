package backend

import (
	"context"
	"strings"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

type fakeRunner struct {
	outputs map[string]string
	calls   []string
}

func (f *fakeRunner) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	call := strings.Join(append([]string{name}, args...), " ")
	f.calls = append(f.calls, call)
	if output, ok := f.outputs[call]; ok {
		return []byte(output), nil
	}
	return []byte(""), nil
}

const osRelease = `NAME="Ubuntu"
VERSION="22.04.3 LTS (Jammy Jellyfish)"
ID=ubuntu
ID_LIKE=debian
VERSION_ID="22.04"
`

func TestInventoryReadsLocalHost(t *testing.T) {
	runner := &fakeRunner{outputs: map[string]string{
		"hostname":            "web-01\n",
		"cat /etc/os-release": osRelease,
		"uname -r":            "5.15.0-91-generic\n",
		"uname -m":            "x86_64\n",
	}}
	handler := NewInventoryHandler(runner)
	var progress []int
	result, err := handler.Handle(context.Background(), capapi.Request{
		Timeout:  2 * time.Second,
		Progress: func(percent int, _ string) { progress = append(progress, percent) },
	})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	inventory, ok := result.Output.(Inventory)
	if !ok {
		t.Fatalf("output type = %T", result.Output)
	}
	if inventory.Hostname != "web-01" || inventory.Distro != "Ubuntu" || inventory.Version != "22.04" {
		t.Fatalf("inventory = %+v", inventory)
	}
	if inventory.Kernel != "5.15.0-91-generic" || inventory.Arch != "x86_64" || inventory.IDLike != "debian" {
		t.Fatalf("inventory = %+v", inventory)
	}
	if len(runner.calls) != 4 {
		t.Fatalf("calls = %v", runner.calls)
	}
	if len(progress) == 0 || progress[len(progress)-1] != 100 {
		t.Fatalf("progress = %v", progress)
	}
}

func TestInventoryRequiresRunner(t *testing.T) {
	handler := NewInventoryHandler(nil)
	if _, err := handler.Handle(context.Background(), capapi.Request{}); err == nil {
		t.Fatal("nil runner must fail")
	}
}

func TestRegisterAddsInventory(t *testing.T) {
	registry := &recordingRegistry{}
	if err := Register(capapi.Deps{}, registry); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if len(registry.ids) != 1 || registry.ids[0] != CapabilityInventory {
		t.Fatalf("ids = %v", registry.ids)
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
