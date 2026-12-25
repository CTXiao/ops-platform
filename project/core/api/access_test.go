package api

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	accessapi "ops-platform/platform/core/api/access"
	"ops-platform/platform/core/api/storage"
	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
	"ops-platform/platform/core/internal/secretbox"
	"ops-platform/platform/core/internal/store"
)

func accessTestRegistry() *registry.Registry {
	accessMap := func(types ...map[string]any) map[string]any {
		items := make([]any, 0, len(types))
		for _, item := range types {
			items = append(items, item)
		}
		return map[string]any{"credential_types": items}
	}
	parents := map[string]*string{"service.mysql": strPtr("service")}
	return &registry.Registry{
		Nodes: map[string]*registry.Node{
			"system": {ID: "system", Kind: "service", Title: "System", Version: "1.0.0", Extension: map[string]any{"access": accessMap(map[string]any{
				"id": "network_device", "title": "网络设备", "fields": []any{map[string]any{"name": "username", "label": "用户名", "required": true}, map[string]any{"name": "password", "label": "密码", "secret": true, "required": true}},
			})}},
			"service": {ID: "service", Kind: "group", Title: "基础服务", Version: "1.0.0"},
			"service.mysql": {ID: "service.mysql", Kind: "service", Title: "MySQL", Version: "2.0.0", Parent: parents["service.mysql"], Extension: map[string]any{"access": accessMap(map[string]any{
				"id": "os", "title": "操作系统", "fields": []any{map[string]any{"name": "username", "label": "用户名", "required": true}, map[string]any{"name": "password", "label": "密码", "secret": true, "required": true}, map[string]any{"name": "port", "label": "端口"}},
			})}},
		},
		Capabilities: map[string]*registry.Feature{}, Functions: map[string]*registry.FunctionRef{},
	}
}

func strPtr(value string) *string { return &value }

func accessTestServer(t *testing.T) (http.Handler, *store.MemoryStore, *accessapi.Service, *secretbox.Box) {
	t.Helper()
	memory := store.NewMemoryStore()
	seedTestProject(t, context.Background(), memory)
	seed := storage.Asset{ID: "project-2", ObjectType: "project", IdentityKey: "P-2", Name: "Second", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	if err := memory.UpsertAsset(context.Background(), seed); err != nil {
		t.Fatal(err)
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	box, err := secretbox.New(key)
	if err != nil {
		t.Fatal(err)
	}
	service := accessapi.NewService(memory, box)
	engine := runtime.NewEngine(memory)
	handler := NewRouter(engine, accessTestRegistry(), t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory), WithLanding(memory), WithAccess(service))
	return handler, memory, service, box
}

func accessRequest(t *testing.T, handler http.Handler, method, path string, body any) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(method, path, bytes.NewBuffer(raw)))
	payload := map[string]any{}
	_ = json.Unmarshal(rec.Body.Bytes(), &payload)
	return rec, payload
}

func TestAccessCatalogProjectsModuleTypesAndForgeResistance(t *testing.T) {
	handler, _, _, _ := accessTestServer(t)
	rec, payload := accessRequest(t, handler, http.MethodGet, "/api/v1/projects/"+testProjectID+"/access", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("config: %d %s", rec.Code, rec.Body.String())
	}
	types, _ := payload["credential_types"].([]any)
	if len(types) != 2 {
		t.Fatalf("types = %v", payload["credential_types"])
	}
	sawOS := false
	for _, raw := range types {
		item := raw.(map[string]any)
		if item["id"] == "os" {
			sawOS = true
			path, _ := json.Marshal(item["module_path"])
			if string(path) != `["service","service.mysql"]` || item["version"] != "2.0.0" {
				t.Fatalf("os module projection = %v", item)
			}
		}
	}
	if !sawOS {
		t.Fatal("os type not projected")
	}
	ranges := []map[string]any{{"category": "ipmi", "input": "10.0.0.1 10.0.0.2,10.0.0.0/24，10.0.0.2、10.0.0.3|10.0.0.2/24"}}
	rec, payload = accessRequest(t, handler, http.MethodPut, "/api/v1/projects/"+testProjectID+"/access/ranges", map[string]any{"ranges": ranges})
	if rec.Code != http.StatusOK {
		t.Fatalf("ranges: %d %s", rec.Code, rec.Body.String())
	}
	rangeItems, _ := payload["ranges"].([]any)
	if len(rangeItems) != 4 {
		t.Fatalf("normalized ranges = %v", rangeItems)
	}
	seen := map[string]bool{}
	var firstID string
	for _, raw := range rangeItems {
		item := raw.(map[string]any)
		seen[item["cidr"].(string)] = true
		if firstID == "" {
			firstID = item["id"].(string)
		}
		if item["source"].(map[string]any)["module_id"] != "system" {
			t.Fatalf("range source not backend: %v", item)
		}
	}
	for _, want := range []string{"10.0.0.1/32", "10.0.0.2/32", "10.0.0.3/32", "10.0.0.0/24"} {
		if !seen[want] {
			t.Fatalf("missing %s in %v", want, seen)
		}
	}
	rec, payload = accessRequest(t, handler, http.MethodPut, "/api/v1/projects/"+testProjectID+"/access/ranges", map[string]any{"ranges": []map[string]any{{"category": "ipmi", "input": "10.0.0.1 10.0.0.2/24"}, {"category": "physical_os", "input": "10.0.0.1"}}})
	if rec.Code != http.StatusOK {
		t.Fatalf("overlap ranges: %d %s", rec.Code, rec.Body.String())
	}
	if len(payload["ranges"].([]any)) != 3 {
		t.Fatalf("cross-type overlap lost: %v", payload["ranges"])
	}
	for _, bad := range []string{"10.0.0.1-10.0.0.3", "2001:db8::1", "not-an-ip"} {
		rec, _ = accessRequest(t, handler, http.MethodPut, "/api/v1/projects/"+testProjectID+"/access/ranges", map[string]any{"ranges": []map[string]any{{"category": "ipmi", "input": "10.0.0.9 " + bad}}})
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), bad) {
			t.Fatalf("bad token %q accepted: %d %s", bad, rec.Code, rec.Body.String())
		}
	}
	_ = firstID
}

func TestAccessCredentialEncryptionBindingAndIsolation(t *testing.T) {
	handler, memory, service, box := accessTestServer(t)
	rec, payload := accessRequest(t, handler, http.MethodPut, "/api/v1/projects/"+testProjectID+"/access/ranges", map[string]any{"ranges": []map[string]any{{"category": "physical_os", "input": "10.0.0.1 10.0.0.2"}}})
	if rec.Code != http.StatusOK {
		t.Fatalf("ranges: %d %s", rec.Code, rec.Body.String())
	}
	ranges := payload["ranges"].([]any)
	ids := make([]string, 0, len(ranges))
	for _, raw := range ranges {
		ids = append(ids, raw.(map[string]any)["id"].(string))
	}
	secret := "fixture-password-value"
	credBody := map[string]any{"name": "prod-os-a", "type_id": "os", "fields": map[string]any{"username": "ops", "password": secret}, "range_ids": ids[:1], "source": map[string]any{"module_id": "forged"}}
	rec, payload = accessRequest(t, handler, http.MethodPost, "/api/v1/projects/"+testProjectID+"/access/credentials", credBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create credential: %d %s", rec.Code, rec.Body.String())
	}
	credential := payload["credential"].(map[string]any)
	id := credential["id"].(string)
	if credential["has_secret"] != true || credential["public_fields"].(map[string]any)["username"] != "ops" {
		t.Fatalf("view = %v", credential)
	}
	if credential["source"].(map[string]any)["module_id"] != "system" {
		t.Fatalf("manual source was not backend-issued: %v", credential["source"])
	}
	if strings.Contains(rec.Body.String(), secret) {
		t.Fatal("API leaked secret value")
	}
	stored, err := memory.GetCredential(context.Background(), testProjectID, id)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(stored.Ciphertext, []byte(secret)) || string(stored.Ciphertext) == secret {
		t.Fatal("stored credential is plaintext")
	}
	plain, err := box.Decrypt(stored.Ciphertext)
	if err != nil || !strings.Contains(string(plain), secret) {
		t.Fatalf("encrypted payload did not roundtrip: %q %v", plain, err)
	}
	fields, err := service.DecryptFields(context.Background(), testProjectID, id, accessTestRegistryCredentialTypes())
	if err != nil || fields["password"] != secret {
		t.Fatalf("decrypt boundary = %v, %v", fields, err)
	}
	// Update without password preserves the encrypted field.
	rec, payload = accessRequest(t, handler, http.MethodPut, "/api/v1/projects/"+testProjectID+"/access/credentials/"+id, map[string]any{"name": "prod-os-a", "type_id": "os", "fields": map[string]any{"username": "ops2"}, "range_ids": ids[:1]})
	if rec.Code != http.StatusOK {
		t.Fatalf("update: %d %s", rec.Code, rec.Body.String())
	}
	fields, _ = service.DecryptFields(context.Background(), testProjectID, id, accessTestRegistryCredentialTypes())
	if fields["username"] != "ops2" || fields["password"] != secret {
		t.Fatalf("update lost fields: %v", fields)
	}
	// Same type allows multiple accounts.
	credBody["name"] = "prod-os-b"
	credBody["range_ids"] = ids[1:]
	rec, payload = accessRequest(t, handler, http.MethodPost, "/api/v1/projects/"+testProjectID+"/access/credentials", credBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("second credential: %d %s", rec.Code, rec.Body.String())
	}
	if _, err := service.DecryptFields(context.Background(), "project-2", id, accessTestRegistryCredentialTypes()); err == nil {
		t.Fatal("cross-project decrypt allowed")
	}
	rec, _ = accessRequest(t, handler, http.MethodGet, "/api/v1/projects/project-2/access", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("second config: %d", rec.Code)
	}
	rec, _ = accessRequest(t, handler, http.MethodDelete, "/api/v1/projects/project-2/access/credentials/"+id, nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("cross-project delete status = %d", rec.Code)
	}
	// Bound range cannot be removed until unbound.
	rec, _ = accessRequest(t, handler, http.MethodPut, "/api/v1/projects/"+testProjectID+"/access/ranges", map[string]any{"ranges": []map[string]any{{"category": "physical_os", "input": "10.0.0.1"}}})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bound range removal status = %d %s", rec.Code, rec.Body.String())
	}
	// Unknown types, unknown fields, missing required fields are rejected.
	for _, bad := range []map[string]any{
		{"name": "x", "type_id": "unknown", "fields": map[string]any{"username": "u", "password": "p"}},
		{"name": "x", "type_id": "os", "fields": map[string]any{"username": "u", "password": "p", "extra": "v"}},
		{"name": "x", "type_id": "os", "fields": map[string]any{"username": "u"}},
	} {
		rec, _ = accessRequest(t, handler, http.MethodPost, "/api/v1/projects/"+testProjectID+"/access/credentials", bad)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("invalid credential accepted: %v -> %d %s", bad, rec.Code, rec.Body.String())
		}
	}
	// Removing a credential then unbinding range works.
	rec, _ = accessRequest(t, handler, http.MethodDelete, "/api/v1/projects/"+testProjectID+"/access/credentials/"+id, nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete = %d %s", rec.Code, rec.Body.String())
	}
	list, _ := memory.ListCredentials(context.Background(), testProjectID)
	if len(list) != 1 {
		t.Fatalf("remaining credentials = %v", list)
	}
}

func accessTestRegistryCredentialTypes() []accessapi.CredentialType {
	return []accessapi.CredentialType{{ID: "os", Title: "操作系统", Fields: []accessapi.FieldDecl{{Name: "username", Required: true}, {Name: "password", Secret: true, Required: true}, {Name: "port"}}}}
}
func TestCredentialMaterialRevisionIgnoresBindingOnlyChanges(t *testing.T) {
	_, _, service, _ := accessTestServer(t)
	ranges, err := service.ReplaceRanges(context.Background(), testProjectID, []accessapi.RangeInput{{Category: "physical_os", Input: "10.0.0.1 10.0.0.2"}}, serviceSourceForTest())
	if err != nil || len(ranges) != 2 {
		t.Fatalf("ranges = %+v err=%v", ranges, err)
	}
	types := accessTestRegistryCredentialTypes()
	fields := map[string]string{"username": "ops", "password": "revision-secret"}
	created, err := service.UpsertCredential(context.Background(), testProjectID, "", accessapi.CredentialInput{Name: "revision-os", TypeID: "os", Fields: fields, RangeIDs: []string{ranges[0].ID}}, types, serviceSourceForTest())
	if err != nil || created.MaterialRevision != 1 {
		t.Fatalf("created = %+v err=%v", created, err)
	}
	bound, err := service.UpsertCredential(context.Background(), testProjectID, created.ID, accessapi.CredentialInput{Name: created.Name, TypeID: "os", Fields: fields, RangeIDs: []string{ranges[0].ID, ranges[1].ID}}, types, serviceSourceForTest())
	if err != nil {
		t.Fatal(err)
	}
	if bound.MaterialRevision != 1 {
		t.Fatalf("binding-only update bumped revision: %+v", bound)
	}
	changedFields := map[string]string{"username": "ops", "password": "revision-secret-2"}
	changed, err := service.UpsertCredential(context.Background(), testProjectID, created.ID, accessapi.CredentialInput{Name: created.Name, TypeID: "os", Fields: changedFields, RangeIDs: []string{ranges[0].ID, ranges[1].ID}}, types, serviceSourceForTest())
	if err != nil {
		t.Fatal(err)
	}
	if changed.MaterialRevision != 2 {
		t.Fatalf("secret update revision = %+v", changed)
	}
}
