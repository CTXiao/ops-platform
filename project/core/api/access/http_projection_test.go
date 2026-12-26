package access_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	coreapi "ops-platform/platform/core/api"
	accessapi "ops-platform/platform/core/api/access"
	"ops-platform/platform/core/api/storage"
	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
)

func TestAccessHTTPProjectionExposesOnlySafeReadinessMetadataAndHasNoVerificationWriteRoute(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2032, 1, 2, 3, 4, 5, 0, time.UTC)
	f := newTestAccessFixture(t, base)
	now := base
	if err := f.memory.UpsertObjectType(ctx, storage.ObjectType{Name: "project", DisplayName: "Synthetic Project", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := f.memory.UpsertAsset(ctx, storage.Asset{ID: fixtureProjectID, ObjectType: "project", IdentityKey: "P-SYNTHETIC-A", Name: "Synthetic A", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	reg := &registry.Registry{
		Nodes: map[string]*registry.Node{
			"system": {ID: "system", Kind: "service", Title: "System", Version: "1.0.0", Extension: map[string]any{"access": map[string]any{"credential_types": []any{
				map[string]any{"id": "os", "title": "Synthetic OS", "fields": []any{
					map[string]any{"name": "username", "required": true},
					map[string]any{"name": "password", "secret": true, "required": true},
				}},
			}}}},
		},
		Capabilities: map[string]*registry.Feature{},
		Functions:    map[string]*registry.FunctionRef{},
	}
	engine := runtime.NewEngine(f.memory)
	handler := coreapi.NewRouter(engine, reg, t.TempDir(), coreapi.AuthConfig{Bypass: true}, coreapi.WithStorage(f.memory), coreapi.WithLanding(f.memory), coreapi.WithAccess(f.service))
	created := f.createCredential(t, fixtureProjectID, "fixture-http-projection", fixturePassword, []string{f.rangeID})
	if _, err := f.service.RecordVerification(ctx, fixtureObservation(fixtureProjectID, created.ID, base)); err != nil {
		t.Fatalf("record usable: %v", err)
	}
	getAccess := func() (int, string, map[string]any) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+fixtureProjectID+"/access", nil))
		payload := map[string]any{}
		_ = json.Unmarshal(rec.Body.Bytes(), &payload)
		return rec.Code, rec.Body.String(), payload
	}
	findCredential := func(payload map[string]any) map[string]any {
		items, _ := payload["credentials"].([]any)
		for _, raw := range items {
			item, _ := raw.(map[string]any)
			if item["id"] == created.ID {
				return item
			}
		}
		return nil
	}
	code, body, payload := getAccess()
	if code != http.StatusOK {
		t.Fatalf("access GET status=%d body=%s", code, body)
	}
	credential := findCredential(payload)
	if credential == nil {
		t.Fatalf("credential missing from API: %s", body)
	}
	if credential["readonly_status"] != accessapi.ReadonlyStatusUsable || credential["expiry_status"] != accessapi.ExpiryStatusNotApplicable || credential["auto_retry_allowed"] != false || credential["remediation"] != "" || credential["permission_level"] != accessapi.PermissionLevelReadonly || credential["auth_protocol"] != accessapi.AuthProtocolPassword || credential["transport_protocol"] != accessapi.TransportProtocolSSH {
		t.Fatalf("projected readiness fields = %v", credential)
	}
	if credential["has_secret"] != true || credential["last_verified_at"] == nil || credential["failure_category"] != "" {
		t.Fatalf("projected secret/verification metadata = %v", credential)
	}
	if source, ok := credential["verification_source"].(map[string]any); !ok || source["module_id"] != "synthetic.verify" || source["capability_id"] != "synthetic.verify.readonly" {
		t.Fatalf("verification source projection = %v", credential["verification_source"])
	}
	if applicability, ok := credential["applicability"].([]any); !ok || len(applicability) != 3 {
		t.Fatalf("applicability projection = %v", credential["applicability"])
	}
	if limitations, ok := credential["limitations"].([]any); !ok || len(limitations) != 0 {
		t.Fatalf("limitations projection = %v", credential["limitations"])
	}
	for _, forbidden := range []string{fixturePassword, "ciphertext", fixtureRawMarker, "Authorization", "Bearer "} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("access API leaked %q: %s", forbidden, body)
		}
	}
	// Record a classified failure; only the fixed enum and remediation hint may be exposed, never an error message.
	failure := fixtureObservation(fixtureProjectID, created.ID, base)
	failure.Success = false
	failure.FailureCategory = accessapi.FailureCategoryAuthFailed
	failure.Limitations = nil
	if _, err := f.service.RecordVerification(ctx, failure); err != nil {
		t.Fatalf("record failure: %v", err)
	}
	code, body, payload = getAccess()
	if code != http.StatusOK {
		t.Fatalf("access GET after failure status=%d body=%s", code, body)
	}
	credential = findCredential(payload)
	if credential == nil || credential["readonly_status"] != accessapi.ReadonlyStatusUnavailable || credential["failure_category"] != accessapi.FailureCategoryAuthFailed || credential["auto_retry_allowed"] != false || credential["remediation"] != accessapi.RemediationFor(accessapi.FailureCategoryAuthFailed) {
		t.Fatalf("failure projection = %v body=%s", credential, body)
	}
	for _, forbidden := range []string{fixturePassword, "ciphertext", fixtureRawMarker, "Authorization", "Bearer "} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("failure API leaked %q: %s", forbidden, body)
		}
	}
	// No public HTTP write route may accept forged verification results.
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch} {
		forged := map[string]any{"project_id": fixtureProjectID, "credential_id": created.ID, "success": true, "readonly_status": "readonly_usable", "failure_category": "", "source": map[string]any{"module_id": "forged"}}
		raw, _ := json.Marshal(forged)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(method, "/api/v1/projects/"+fixtureProjectID+"/access/credentials/"+created.ID+"/verification", bytes.NewReader(raw)))
		if rec.Code >= 200 && rec.Code < 300 {
			t.Fatalf("%s verification route unexpectedly accepted write: %d %s", method, rec.Code, rec.Body.String())
		}
	}
	code, body, payload = getAccess()
	if code != http.StatusOK {
		t.Fatalf("access GET after forged HTTP attempt status=%d body=%s", code, body)
	}
	credential = findCredential(payload)
	if credential == nil || credential["readonly_status"] != accessapi.ReadonlyStatusUnavailable || credential["failure_category"] != accessapi.FailureCategoryAuthFailed {
		t.Fatalf("HTTP attempt forged verification state: %v", credential)
	}
}
