package backend

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/api/storage"
)

// fakeStore is a minimal in-memory storage.Store; modules must not import core/internal.
type fakeStore struct {
	assets       map[string]storage.Asset
	associations map[string]storage.Association
	upserted     []storage.Asset
}

func newFakeStore() *fakeStore {
	return &fakeStore{assets: map[string]storage.Asset{}, associations: map[string]storage.Association{}}
}

func (f *fakeStore) UpsertObjectType(context.Context, storage.ObjectType) error { return nil }
func (f *fakeStore) GetObjectType(context.Context, string) (*storage.ObjectType, error) {
	return nil, storage.ErrNotFound
}
func (f *fakeStore) ListObjectTypes(context.Context) ([]storage.ObjectType, error) { return nil, nil }
func (f *fakeStore) DeleteObjectType(context.Context, string) error                { return nil }
func (f *fakeStore) UpsertAsset(_ context.Context, value storage.Asset) error {
	if value.IdentityKey != "" && value.ID == "" {
		value.ID = "asset-" + value.IdentityKey
	}
	f.upserted = append(f.upserted, value)
	f.assets[value.ID] = value
	return nil
}
func (f *fakeStore) GetAsset(_ context.Context, id string) (*storage.Asset, error) {
	value, ok := f.assets[id]
	if !ok {
		return nil, storage.ErrNotFound
	}
	return &value, nil
}
func (f *fakeStore) ListAssets(context.Context, string) ([]storage.Asset, error) { return nil, nil }
func (f *fakeStore) DeleteAsset(context.Context, string) error                   { return nil }
func (f *fakeStore) UpsertAssociation(_ context.Context, value storage.Association) error {
	if value.ExecutionID == "" && value.AuditID == "" {
		return storage.ErrNotFound
	}
	f.associations[value.ID] = value
	return nil
}
func (f *fakeStore) GetAssociation(_ context.Context, id string) (*storage.Association, error) {
	value, ok := f.associations[id]
	if !ok {
		return nil, storage.ErrNotFound
	}
	return &value, nil
}
func (f *fakeStore) ListAssociations(_ context.Context, assetID string) ([]storage.Association, error) {
	out := make([]storage.Association, 0, len(f.associations))
	for _, value := range f.associations {
		if value.SourceID == assetID || value.TargetID == assetID {
			out = append(out, value)
		}
	}
	return out, nil
}
func (f *fakeStore) DeleteAssociation(context.Context, string) error { return nil }

func seedAssets(t *testing.T) *fakeStore {
	t.Helper()
	now := time.Now().UTC()
	memory := newFakeStore()
	for _, asset := range []storage.Asset{
		{ID: "bmc-1", ObjectType: "server", Name: "bmc1", IP: "10.0.0.10", CreatedAt: now, UpdatedAt: now},
		{ID: "host-1", ObjectType: "server", Name: "host1", IP: "10.0.0.11", CreatedAt: now, UpdatedAt: now},
	} {
		if err := memory.UpsertAsset(context.Background(), asset); err != nil {
			t.Fatalf("UpsertAsset %s: %v", asset.ID, err)
		}
	}
	return memory
}

func associateInput(t *testing.T, source, target, kind string) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(map[string]any{
		"source_asset_id": source,
		"target_asset_id": target,
		"kind":            kind,
		"evidence":        map[string]any{"serial": "FRU123"},
	})
	if err != nil {
		t.Fatalf("marshal input: %v", err)
	}
	return raw
}

func TestAssociateWritesAssociation(t *testing.T) {
	memory := seedAssets(t)
	handler := NewAssociateHandler(memory)
	result, err := handler.Handle(context.Background(), capapi.Request{
		ExecutionID: "exec-1", ActionID: "action-1",
		Input: associateInput(t, "bmc-1", "host-1", "manages"),
	})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	association, ok := result.Output.(storage.Association)
	if !ok {
		t.Fatalf("output type = %T", result.Output)
	}
	if association.SourceID != "bmc-1" || association.TargetID != "host-1" || association.ExecutionID != "exec-1" || association.ActionID != "action-1" {
		t.Fatalf("unexpected association: %+v", association)
	}
	stored, err := memory.ListAssociations(context.Background(), "bmc-1")
	if err != nil || len(stored) != 1 {
		t.Fatalf("stored = %d, %v", len(stored), err)
	}
	if stored[0].Evidence["serial"] != "FRU123" {
		t.Fatalf("evidence = %+v", stored[0].Evidence)
	}
}

func TestAssociateRejectsMissingAsset(t *testing.T) {
	memory := seedAssets(t)
	handler := NewAssociateHandler(memory)
	_, err := handler.Handle(context.Background(), capapi.Request{
		ExecutionID: "exec-1",
		Input:       associateInput(t, "ghost", "host-1", "manages"),
	})
	if err == nil || !strings.Contains(err.Error(), "source asset \"ghost\" not found") {
		t.Fatalf("want missing source error, got %v", err)
	}
}

func TestAssociateRequiresAuditAnchor(t *testing.T) {
	memory := seedAssets(t)
	handler := NewAssociateHandler(memory)
	_, err := handler.Handle(context.Background(), capapi.Request{
		Input: associateInput(t, "bmc-1", "host-1", "manages"),
	})
	if err == nil || !strings.Contains(err.Error(), "execution_id is required") {
		t.Fatalf("want audit error, got %v", err)
	}
}

func TestAssociateSameTripleIsIdempotent(t *testing.T) {
	memory := seedAssets(t)
	handler := NewAssociateHandler(memory)
	request := capapi.Request{
		ExecutionID: "exec-1", ActionID: "action-1",
		Input: associateInput(t, "bmc-1", "host-1", "manages"),
	}
	first, err := handler.Handle(context.Background(), request)
	if err != nil {
		t.Fatalf("first Handle: %v", err)
	}
	request.ExecutionID = "exec-2"
	second, err := handler.Handle(context.Background(), request)
	if err != nil {
		t.Fatalf("second Handle: %v", err)
	}
	firstAssociation := first.Output.(storage.Association)
	secondAssociation := second.Output.(storage.Association)
	if firstAssociation.ID != secondAssociation.ID {
		t.Fatalf("association id changed: %q vs %q", firstAssociation.ID, secondAssociation.ID)
	}
	stored, err := memory.ListAssociations(context.Background(), "bmc-1")
	if err != nil || len(stored) != 1 {
		t.Fatalf("stored = %d, %v", len(stored), err)
	}
	if stored[0].ExecutionID != "exec-2" {
		t.Fatalf("execution id = %q, want latest exec-2", stored[0].ExecutionID)
	}
}

func TestRegisterAddsAllModuleCapabilities(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "commands"), 0o755); err != nil {
		t.Fatalf("mkdir commands: %v", err)
	}
	value := "spec: recipe/v1\nid: server.bmc.inventory\nversion: 1\nsteps:\n  - id: mc\n    run: \"true\"\n    parse: kv\n"
	if err := os.WriteFile(filepath.Join(dir, "commands", "inventory.yaml"), []byte(value), 0o644); err != nil {
		t.Fatalf("write recipe: %v", err)
	}
	deps := capapi.Deps{Storage: seedAssets(t), Modules: testModules{dir: dir}}
	registry := &recordingRegistry{}
	if err := Register(deps, registry); err != nil {
		t.Fatalf("Register: %v", err)
	}
	want := map[string]bool{CapabilityInventory: true, CapabilityAssociate: true, CapabilityRedfishInventory: true}
	if len(registry.ids) != len(want) {
		t.Fatalf("ids = %v", registry.ids)
	}
	for _, id := range registry.ids {
		if !want[id] {
			t.Fatalf("unexpected capability %q", id)
		}
	}
	if _, ok := registry.handlers[CapabilityAssociate]; !ok {
		t.Fatal("associate handler not registered")
	}
	if _, ok := registry.handlers[CapabilityRedfishInventory]; !ok {
		t.Fatal("redfish inventory handler not registered")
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

type testModules struct{ dir string }

func (m testModules) Dir(string) (string, error) { return m.dir, nil }
