package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"ops-platform/platform/core/api/storage"
	"ops-platform/platform/core/internal/logging"
	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
	"ops-platform/platform/core/internal/store"
)

func newObjectRouter(t *testing.T, objectStore storage.Store) http.Handler {
	t.Helper()
	engine := runtime.NewEngine()
	reg := &registry.Registry{Nodes: map[string]*registry.Node{}, Capabilities: map[string]*registry.Feature{}}
	return NewRouter(engine, reg, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(objectStore))
}

func TestObjectEndpoints(t *testing.T) {
	ctx := context.Background()
	objectStore := store.NewMemoryStore()
	now := time.Now().UTC()
	seedTestProject(t, ctx, objectStore)
	if err := objectStore.UpsertObjectType(ctx, storage.ObjectType{Name: "server", DisplayName: "服务器", ModuleID: "server.bmc", Source: "module", CreatedAt: now}); err != nil {
		t.Fatalf("UpsertObjectType: %v", err)
	}
	if err := objectStore.UpsertAsset(ctx, storage.Asset{ProjectID: testProjectID, ObjectType: "server", Name: "r740", IdentityKey: "SN-1", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("UpsertAsset: %v", err)
	}
	assets, err := objectStore.ListAssets(ctx, "server")
	if err != nil || len(assets) != 1 {
		t.Fatalf("ListAssets = %d, %v", len(assets), err)
	}
	handler := newObjectRouter(t, objectStore)

	listRec := httptest.NewRecorder()
	handler.ServeHTTP(listRec, httptest.NewRequest(http.MethodGet, "/api/v1/objects?project_id=project-1&type=server&limit=10", nil))
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", listRec.Code, listRec.Body.String())
	}
	var listBody struct {
		Items []storage.Asset `json:"items"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listBody); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(listBody.Items) != 1 || listBody.Items[0].IdentityKey != "sn-1" {
		t.Fatalf("unexpected list: %+v", listBody.Items)
	}

	getRec := httptest.NewRecorder()
	handler.ServeHTTP(getRec, httptest.NewRequest(http.MethodGet, "/api/v1/objects/"+assets[0].ID+"?project_id=project-1", nil))
	if getRec.Code != http.StatusOK {
		t.Fatalf("get status = %d, body = %s", getRec.Code, getRec.Body.String())
	}
	var detail struct {
		Asset        storage.Asset         `json:"asset"`
		Associations []storage.Association `json:"associations"`
	}
	if err := json.Unmarshal(getRec.Body.Bytes(), &detail); err != nil {
		t.Fatalf("decode detail: %v", err)
	}
	if detail.Asset.ID != assets[0].ID || detail.Associations == nil {
		t.Fatalf("unexpected detail: %+v", detail)
	}

	missingRec := httptest.NewRecorder()
	handler.ServeHTTP(missingRec, httptest.NewRequest(http.MethodGet, "/api/v1/objects/asset-missing?project_id=project-1", nil))
	if missingRec.Code != http.StatusNotFound {
		t.Fatalf("missing status = %d", missingRec.Code)
	}
	var missingBody struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(missingRec.Body.Bytes(), &missingBody); err != nil {
		t.Fatalf("decode missing: %v", err)
	}
	if missingBody.Code != "object.not_found" {
		t.Fatalf("missing code = %q", missingBody.Code)
	}

	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, httptest.NewRequest(http.MethodGet, "/api/v1/objects?project_id=project-1&limit=0", nil))
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("bad limit status = %d", badRec.Code)
	}
}

func TestRegistryEndpoints(t *testing.T) {
	reg := &registry.Registry{
		Nodes: map[string]*registry.Node{
			"modules/server": {
				ID: "server",
				ObjectTypes: []registry.ObjectTypeRef{
					{Name: "server", DisplayName: "服务器", Identity: "serial", Category: "resource", CategoryTitle: "资源", CategoryOrder: 10, ModuleID: "server"},
				},
				Relations: []registry.RelationRef{
					{SourceType: "server", TargetType: "os", Semantics: "runs", Cardinality: "one_to_one", Scenario: "server-bmc", Order: 1, ModuleID: "server"},
				},
			},
		},
		Capabilities: map[string]*registry.Feature{},
	}
	handler := NewRouter(runtime.NewEngine(), reg, t.TempDir(), AuthConfig{Bypass: true})

	typesRec := httptest.NewRecorder()
	handler.ServeHTTP(typesRec, httptest.NewRequest(http.MethodGet, "/api/v1/object-types", nil))
	if typesRec.Code != http.StatusOK {
		t.Fatalf("object-types status = %d", typesRec.Code)
	}
	var typesBody struct {
		Items []registry.ObjectTypeRef `json:"items"`
	}
	if err := json.Unmarshal(typesRec.Body.Bytes(), &typesBody); err != nil {
		t.Fatalf("decode object-types: %v", err)
	}
	if len(typesBody.Items) != 1 || typesBody.Items[0].Identity != "serial" {
		t.Fatalf("unexpected object types: %+v", typesBody.Items)
	}
	if got := typesBody.Items[0]; got.Category != "resource" || got.CategoryTitle != "资源" || got.CategoryOrder != 10 {
		t.Fatalf("object type classification not returned: %+v", got)
	}

	relationsRec := httptest.NewRecorder()
	handler.ServeHTTP(relationsRec, httptest.NewRequest(http.MethodGet, "/api/v1/relations", nil))
	if relationsRec.Code != http.StatusOK {
		t.Fatalf("relations status = %d", relationsRec.Code)
	}
	var relationsBody struct {
		Items []registry.RelationRef `json:"items"`
	}
	if err := json.Unmarshal(relationsRec.Body.Bytes(), &relationsBody); err != nil {
		t.Fatalf("decode relations: %v", err)
	}
	if len(relationsBody.Items) != 1 || relationsBody.Items[0].Order != 1 {
		t.Fatalf("unexpected relations: %+v", relationsBody.Items)
	}
}

func TestObjectTimelineEndpoint(t *testing.T) {
	ctx := context.Background()
	memory := store.NewMemoryStore()
	timeline := store.NewTimeline(memory, memory)
	now := time.Now().UTC()
	seedTestProject(t, ctx, timeline)
	if err := timeline.UpsertObjectType(ctx, storage.ObjectType{Name: "server", DisplayName: "服务器", CreatedAt: now}); err != nil {
		t.Fatalf("UpsertObjectType: %v", err)
	}
	if err := timeline.UpsertAsset(ctx, storage.Asset{ProjectID: testProjectID, ObjectType: "server", Name: "r740", IdentityKey: "sn-1", LastExecutionID: "exec-1", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("UpsertAsset: %v", err)
	}
	assets, err := memory.ListAssets(ctx, "server")
	if err != nil || len(assets) != 1 {
		t.Fatalf("assets = %d, %v", len(assets), err)
	}
	reg := &registry.Registry{Nodes: map[string]*registry.Node{}, Capabilities: map[string]*registry.Feature{}}
	handler := NewRouter(runtime.NewEngine(), reg, t.TempDir(), AuthConfig{Bypass: true},
		WithStorage(memory), WithLogging(logging.New(io.Discard, memory), memory))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/objects/"+assets[0].ID+"/timeline?project_id=project-1", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("timeline status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Items []logging.Envelope `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode timeline: %v", err)
	}
	if len(body.Items) != 1 || body.Items[0].Attrs["change"] != "created" {
		t.Fatalf("unexpected timeline: %+v", body.Items)
	}

	missing := httptest.NewRecorder()
	handler.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/api/v1/objects/missing/timeline?project_id=project-1", nil))
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing timeline status = %d", missing.Code)
	}
}

func TestCreateObjectIsIdempotent(t *testing.T) {
	ctx := context.Background()
	memory := store.NewMemoryStore()
	seedMemoryProject(t, memory)
	if err := memory.UpsertObjectType(ctx, storage.ObjectType{Name: "server", DisplayName: "服务器", CreatedAt: time.Now().UTC()}); err != nil {
		t.Fatalf("UpsertObjectType: %v", err)
	}
	reg := &registry.Registry{
		Nodes: map[string]*registry.Node{
			"modules/server": {ID: "server", ObjectTypes: []registry.ObjectTypeRef{{Name: "server"}}},
		},
		Capabilities: map[string]*registry.Feature{},
	}
	handler := NewRouter(runtime.NewEngine(), reg, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory))

	post := func(body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/objects", bytes.NewBufferString(body)))
		return rec
	}
	first := post(`{"project_id":"project-1","object_type":"server","identity_key":"SN-9","name":"r740"}`)
	if first.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", first.Code, first.Body.String())
	}
	var firstBody struct {
		Asset storage.Asset `json:"asset"`
	}
	if err := json.Unmarshal(first.Body.Bytes(), &firstBody); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if firstBody.Asset.ID == "" || firstBody.Asset.IdentityKey != "sn-9" {
		t.Fatalf("unexpected asset: %+v", firstBody.Asset)
	}
	second := post(`{"project_id":"project-1","object_type":"server","identity_key":"SN-9","name":"r740-renamed"}`)
	var secondBody struct {
		Asset storage.Asset `json:"asset"`
	}
	if err := json.Unmarshal(second.Body.Bytes(), &secondBody); err != nil {
		t.Fatalf("decode second: %v", err)
	}
	if secondBody.Asset.ID != firstBody.Asset.ID {
		t.Fatalf("id changed: %q vs %q", firstBody.Asset.ID, secondBody.Asset.ID)
	}
	if secondBody.Asset.Name != "r740-renamed" {
		t.Fatalf("name not updated: %+v", secondBody.Asset)
	}

	unknown := post(`{"object_type":"ghost","identity_key":"x"}`)
	if unknown.Code != http.StatusBadRequest {
		t.Fatalf("unknown type status = %d", unknown.Code)
	}
	var unknownBody struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(unknown.Body.Bytes(), &unknownBody); err != nil {
		t.Fatalf("decode unknown: %v", err)
	}
	if unknownBody.Code != "object.type_unknown" {
		t.Fatalf("unknown code = %q", unknownBody.Code)
	}

	empty := post(`{"object_type":"server"}`)
	if empty.Code != http.StatusBadRequest {
		t.Fatalf("empty identity status = %d", empty.Code)
	}
}
