package api

import (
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
	if err := objectStore.UpsertObjectType(ctx, storage.ObjectType{Name: "server", DisplayName: "服务器", ModuleID: "server.bmc", Source: "module", CreatedAt: now}); err != nil {
		t.Fatalf("UpsertObjectType: %v", err)
	}
	if err := objectStore.UpsertAsset(ctx, storage.Asset{ObjectType: "server", Name: "r740", IdentityKey: "SN-1", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("UpsertAsset: %v", err)
	}
	assets, err := objectStore.ListAssets(ctx, "server")
	if err != nil || len(assets) != 1 {
		t.Fatalf("ListAssets = %d, %v", len(assets), err)
	}
	handler := newObjectRouter(t, objectStore)

	listRec := httptest.NewRecorder()
	handler.ServeHTTP(listRec, httptest.NewRequest(http.MethodGet, "/api/v1/objects?type=server&limit=10", nil))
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
	handler.ServeHTTP(getRec, httptest.NewRequest(http.MethodGet, "/api/v1/objects/"+assets[0].ID, nil))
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
	handler.ServeHTTP(missingRec, httptest.NewRequest(http.MethodGet, "/api/v1/objects/asset-missing", nil))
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
	handler.ServeHTTP(badRec, httptest.NewRequest(http.MethodGet, "/api/v1/objects?limit=0", nil))
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("bad limit status = %d", badRec.Code)
	}
}
