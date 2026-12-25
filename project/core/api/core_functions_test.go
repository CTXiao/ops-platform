package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"ops-platform/platform/core/api/storage"
	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
	"ops-platform/platform/core/internal/store"
)

func coreFunctionRouter(t *testing.T, handler string) (http.Handler, storage.Store) {
	t.Helper()
	memory := store.NewMemoryStore()
	seedMemoryProject(t, memory)
	reg := &registry.Registry{
		Nodes: map[string]*registry.Node{
			"modules/system": {ID: "system", Kind: "service", Title: "System"},
		},
		Capabilities: map[string]*registry.Feature{},
		Functions: map[string]*registry.FunctionRef{
			handler: {ID: handler, Title: handler, ModuleID: "system", SideEffect: "read", Handler: registry.FunctionHandler{Type: "core", ID: handler}},
		},
	}
	return NewRouter(runtime.NewEngine(), reg, t.TempDir(), AuthConfig{Bypass: true},
		WithStorage(memory), WithEnabledModules(map[string]bool{"system": true})), memory
}

func TestCoreFunctionBaselineEvaluate(t *testing.T) {
	router, _ := coreFunctionRouter(t, "system.baseline.evaluate")
	body := bytes.NewBufferString(`{"project_id":"project-1","input":{"object_id":"obj-1","identity_anchor":"SN-1","observed":{"port":"3306"},"expected":{}}}`)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/functions/system.baseline.evaluate/runs", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var response struct {
		Output map[string]any `json:"output"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if response.Output["status"] != "partial" {
		t.Fatalf("port-only status = %v, want partial", response.Output["status"])
	}

	body = bytes.NewBufferString(`{"project_id":"project-1","input":{"object_id":"obj-2","identity_anchor":"SN-2","observed":{"port":"3306","version":"8.0.36"},"expected":{}}}`)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/functions/system.baseline.evaluate/runs", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if response.Output["status"] != "corroborated" {
		t.Fatalf("multi-feature status = %v, want corroborated", response.Output["status"])
	}
}

func TestCoreFunctionObjectQuery(t *testing.T) {
	router, memory := coreFunctionRouter(t, "system.object.query")
	ctx := context.Background()
	if err := memory.UpsertObjectType(ctx, storage.ObjectType{Name: "server", DisplayName: "Server", CreatedAt: time.Now().UTC()}); err != nil {
		t.Fatalf("type: %v", err)
	}
	if err := memory.UpsertAsset(ctx, storage.Asset{ID: "server-1", ObjectType: "server", IdentityKey: "SN-1", Name: "server-01", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}); err != nil {
		t.Fatalf("asset: %v", err)
	}
	body := bytes.NewBufferString(`{"project_id":"project-1","input":{"object_type":"server","q":"server-01"}}`)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/functions/system.object.query/runs", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestFunctionRunNotFound(t *testing.T) {
	router, _ := coreFunctionRouter(t, "system.object.query")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/functions/missing/runs", bytes.NewBufferString(`{"input":{}}`)))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}
