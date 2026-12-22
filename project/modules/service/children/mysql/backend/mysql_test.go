package backend

import (
	"context"
	"encoding/json"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

type fakeRunner struct {
	calls   []fakeCall
	outputs map[string]string
	err     error
}

type fakeCall struct {
	binary string
	args   []string
}

func (f *fakeRunner) Run(_ context.Context, binary string, args ...string) ([]byte, error) {
	f.calls = append(f.calls, fakeCall{binary: binary, args: append([]string(nil), args...)})
	if f.err != nil {
		return nil, f.err
	}
	joined := strings.Join(args, " ")
	for marker, output := range f.outputs {
		if strings.Contains(joined, marker) {
			return []byte(output), nil
		}
	}
	return []byte(""), nil
}

const versionOutput = "8.0.36\t3307\tdb1\n"
const statusOutput = "Uptime: 100  Threads: 7  Questions: 1000  Slow queries: 0\n"
const variablesOutput = "max_connections\t151\nversion_comment\tMySQL Community Server\nwait_timeout\t28800\n"

func TestInventoryParsesAndKeepsPasswordOutOfArgs(t *testing.T) {
	t.Setenv("MYSQL_PWD", "s3cr3t")
	t.Setenv("MYSQL_PASSWORD", "")
	runner := &fakeRunner{outputs: map[string]string{
		"SELECT VERSION()":      versionOutput,
		"status":                statusOutput,
		"SHOW GLOBAL VARIABLES": variablesOutput,
	}}
	handler := NewInventoryHandler(runner)
	var progress []int
	request := capapi.Request{
		Input:    json.RawMessage(`{"host":"db1","port":3307,"user":"admin"}`),
		Timeout:  5 * time.Second,
		Progress: func(percent int, _ string) { progress = append(progress, percent) },
	}
	result, err := handler.Handle(context.Background(), request)
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	inventory, ok := result.Output.(Inventory)
	if !ok || len(inventory.Instances) != 1 {
		t.Fatalf("output = %#v", result.Output)
	}
	instance := inventory.Instances[0]
	if instance.Version != "8.0.36" || instance.Port != 3307 || instance.Connections != 7 || instance.MaxConnections != 151 {
		t.Fatalf("instance = %+v", instance)
	}
	if instance.Variables["version_comment"] != "MySQL Community Server" {
		t.Fatalf("variables = %+v", instance.Variables)
	}
	if len(progress) != 4 || progress[0] != 5 || progress[3] != 100 {
		t.Fatalf("progress = %v", progress)
	}
	if len(runner.calls) != 3 || runner.calls[0].binary != "mysql" || runner.calls[1].binary != "mysqladmin" {
		t.Fatalf("calls = %+v", runner.calls)
	}
	for _, call := range runner.calls {
		joined := strings.Join(call.args, " ")
		if strings.Contains(joined, "s3cr3t") {
			t.Fatalf("password leaked into args: %v", call.args)
		}
		if strings.Contains(joined, "--password") {
			t.Fatalf("password flag used: %v", call.args)
		}
		if !strings.Contains(joined, "--host=db1") || !strings.Contains(joined, "--port=3307") || !strings.Contains(joined, "--user=admin") {
			t.Fatalf("missing connection args: %v", call.args)
		}
	}
}

func TestInventoryRequiresCredential(t *testing.T) {
	t.Setenv("MYSQL_PWD", "")
	t.Setenv("MYSQL_PASSWORD", "")
	_, err := NewInventoryHandler(&fakeRunner{}).Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"host":"db1"}`)})
	if err == nil || !strings.Contains(err.Error(), "MYSQL_PWD") {
		t.Fatalf("want credential error, got %v", err)
	}
}

func TestInventoryRejectsMissingHost(t *testing.T) {
	t.Setenv("MYSQL_PWD", "x")
	_, err := NewInventoryHandler(&fakeRunner{}).Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{}`)})
	if err == nil || !strings.Contains(err.Error(), "host is required") {
		t.Fatalf("want host error, got %v", err)
	}
}

func TestWriteDefaultsFileIsPrivateAndRedacted(t *testing.T) {
	path, err := writeDefaultsFile(`s3cr3t"x`)
	if err != nil {
		t.Fatalf("writeDefaultsFile: %v", err)
	}
	defer os.Remove(path)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %o, want 600", info.Mode().Perm())
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !strings.Contains(string(content), "[client]") || !strings.Contains(string(content), `password="s3cr3t\"x"`) {
		t.Fatalf("content = %q", content)
	}
}

type recordingRegistry struct{ ids []string }

func (r *recordingRegistry) Register(id string, _ capapi.Handler) error {
	r.ids = append(r.ids, id)
	return nil
}

func TestRegisterMySQLInventory(t *testing.T) {
	registry := &recordingRegistry{}
	if err := Register(capapi.Deps{}, registry); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if len(registry.ids) != 1 || registry.ids[0] != "service.mysql.inventory" {
		t.Fatalf("ids = %v", registry.ids)
	}
}
