package recipe

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/api/storage"
	"ops-platform/platform/core/internal/store"
)

type stubRunner struct{ output string }

func (s stubRunner) Run(context.Context, string, map[string]string) ([]byte, error) {
	return []byte(s.output), nil
}

type resolver struct{ dir string }

func (r resolver) Dir(string) (string, error) { return r.dir, nil }

func writeRecipe(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "commands"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "commands", "inventory.yaml"), []byte(body), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	return dir
}

const base = `spec: recipe/v1
id: server.bmc.inventory
version: 1
inputs:
  host:
    required: true
  project_id:
steps:
  - id: mc
    run: echo
    parse: kv
    strip:
      lines_matching: ["^WARNING"]
emit:
  object_type: server
  display_name: 服务器
  module_id: server.bmc
  identity:
    - "{{ steps.mc.serial_number }}"
  fields:
    name: "{{ steps.mc.product_name }}"
    labels.bmc_ip: "{{ input.host }}"
  summary: "serial={{ steps.mc.serial_number }}"
`

func TestLoadRejectsUnknownEnvelopeKey(t *testing.T) {
	dir := writeRecipe(t, base+"surprise: true\n")
	if _, err := New(resolver{dir: dir}, "server.bmc", "commands/inventory.yaml", nil); err == nil {
		t.Fatal("unknown envelope key must fail")
	}
}

func TestRunStripsNoiseAndParsesKV(t *testing.T) {
	dir := writeRecipe(t, base)
	runner := stubRunner{output: "WARNING: broken: line\nSerial Number : SN1\nProduct Name : R740\n"}
	handler, err := New(resolver{dir: dir}, "server.bmc", "commands/inventory.yaml", nil, WithRunner(runner))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	result, err := handler.Handle(context.Background(), capapi.Request{Input: []byte(`{"host":"10.0.0.1"}`)})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	outputs, ok := result.Output.(map[string]any)
	if !ok {
		t.Fatalf("output type = %T", result.Output)
	}
	mc, ok := outputs["mc"].(map[string]any)
	if !ok {
		t.Fatalf("mc output = %T", outputs["mc"])
	}
	if mc["serial_number"] != "SN1" || mc["product_name"] != "R740" {
		t.Fatalf("unexpected mc: %+v", mc)
	}
	if _, exists := mc["warning"]; exists {
		t.Fatalf("noise line was not stripped: %+v", mc)
	}
	if result.Summary != "serial=SN1" {
		t.Fatalf("summary = %q", result.Summary)
	}
}

func TestRunRequiresDeclaredInput(t *testing.T) {
	dir := writeRecipe(t, base)
	handler, err := New(resolver{dir: dir}, "server.bmc", "commands/inventory.yaml", nil, WithRunner(stubRunner{}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := handler.Handle(context.Background(), capapi.Request{}); err == nil {
		t.Fatal("missing required input must fail")
	}
}

type fakeSink struct{ records []capapi.ArtifactRecord }

func (f *fakeSink) WriteArtifact(_ context.Context, record capapi.ArtifactRecord) (string, error) {
	f.records = append(f.records, record)
	return "artifact-x", nil
}

func TestRunWritesRawArtifacts(t *testing.T) {
	dir := writeRecipe(t, base)
	sink := &fakeSink{}
	handler, err := New(resolver{dir: dir}, "server.bmc", "commands/inventory.yaml", nil,
		WithRunner(stubRunner{output: "Serial Number : SN1\nProduct Name : R740\n"}),
		WithArtifacts(sink))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := handler.Handle(context.Background(), capapi.Request{
		ExecutionID: "exec-1",
		ActionID:    "action-1",
		Input:       []byte(`{"host":"10.0.0.1"}`),
	}); err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if len(sink.records) != 1 {
		t.Fatalf("artifacts = %d", len(sink.records))
	}
	record := sink.records[0]
	if record.Name != "mc" || record.ExecutionID != "exec-1" || record.ActionID != "action-1" {
		t.Fatalf("unexpected record: %+v", record)
	}
	if string(record.Content) != "Serial Number : SN1\nProduct Name : R740\n" {
		t.Fatalf("content = %q", record.Content)
	}
}
func TestRunAttributesEmittedAssetToProject(t *testing.T) {
	dir := writeRecipe(t, base)
	memory := store.NewMemoryStore()
	now := time.Now().UTC()
	if err := memory.UpsertObjectType(context.Background(), storage.ObjectType{Name: "server", DisplayName: "服务器", CreatedAt: now}); err != nil {
		t.Fatalf("type: %v", err)
	}
	handler, err := New(resolver{dir: dir}, "server.bmc", "commands/inventory.yaml", memory, WithRunner(stubRunner{output: "Serial Number : SN1\nProduct Name : R740\n"}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := handler.Handle(context.Background(), capapi.Request{Input: []byte(`{"host":"10.0.0.1","project_id":"project-1"}`)}); err != nil {
		t.Fatalf("Handle: %v", err)
	}
	assets, err := memory.ListAssets(context.Background(), "server")
	if err != nil || len(assets) != 1 {
		t.Fatalf("assets = %+v, %v", assets, err)
	}
	if assets[0].ProjectID != "project-1" || assets[0].Labels["project_id"] != "project-1" {
		t.Fatalf("emitted asset is not project-owned: %+v", assets[0])
	}
}
