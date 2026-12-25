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

type fakeExecutionReader struct{ items []runtime.Execution }

func (f fakeExecutionReader) ListExecutions(context.Context, int) ([]runtime.Execution, error) {
	return f.items, nil
}

func TestExecutionListEndpoint(t *testing.T) {
	memory := store.NewMemoryStore()
	seedMemoryProject(t, memory)
	reg := &registry.Registry{Nodes: map[string]*registry.Node{}, Capabilities: map[string]*registry.Feature{}}
	reader := fakeExecutionReader{items: []runtime.Execution{{ID: "exec-1", ProjectID: testProjectID, Title: "demo", Status: runtime.StatusSuccess, NodeType: "execution"}}}
	handler := NewRouter(runtime.NewEngine(), reg, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory), WithExecutions(reader))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/executions?project_id=project-1&limit=10", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Items []runtime.Execution `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Items) != 1 || body.Items[0].ID != "exec-1" {
		t.Fatalf("items = %+v", body.Items)
	}
}

func TestCreateAssociationValidatesRegistry(t *testing.T) {
	ctx := context.Background()
	memory := store.NewMemoryStore()
	now := time.Now().UTC()
	seedTestProject(t, ctx, memory)
	if err := memory.UpsertObjectType(ctx, storage.ObjectType{Name: "server", DisplayName: "服务器", CreatedAt: now}); err != nil {
		t.Fatalf("UpsertObjectType: %v", err)
	}
	for _, id := range []string{"a", "b"} {
		if err := memory.UpsertAsset(ctx, storage.Asset{ID: id, ProjectID: testProjectID, ObjectType: "server", Name: id, CreatedAt: now, UpdatedAt: now}); err != nil {
			t.Fatalf("UpsertAsset: %v", err)
		}
	}
	validated := store.NewValidated(memory, []store.Edge{{SourceType: "server", TargetType: "server", Semantics: "runs"}})
	reg := &registry.Registry{Nodes: map[string]*registry.Node{}, Capabilities: map[string]*registry.Feature{}}
	handler := NewRouter(runtime.NewEngine(), reg, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(validated))

	post := func(body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/associations", bytes.NewBufferString(body)))
		return rec
	}
	ok := post(`{"project_id":"project-1","source_id":"a","target_id":"b","kind":"runs"}`)
	if ok.Code != http.StatusCreated {
		t.Fatalf("declared status = %d, body = %s", ok.Code, ok.Body.String())
	}
	bad := post(`{"project_id":"project-1","source_id":"a","target_id":"b","kind":"ghost"}`)
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("undeclared status = %d", bad.Code)
	}
	var badBody struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(bad.Body.Bytes(), &badBody); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if badBody.Code != "association.invalid" {
		t.Fatalf("code = %q", badBody.Code)
	}
}
