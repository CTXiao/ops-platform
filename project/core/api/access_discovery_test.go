package api

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	accessapi "ops-platform/platform/core/api/access"
	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/api/storage"
	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
	"ops-platform/platform/core/internal/secretbox"
	"ops-platform/platform/core/internal/store"
)

type discoveryFixtureHandler struct {
	rangeID          string
	transientSeconds int
	omitExpiry       bool
	name             string
}

func (h discoveryFixtureHandler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	if request.Secrets == nil {
		return capapi.Result{}, context.Canceled
	}
	_, err := request.Secrets.RecordDiscovered(ctx, capapi.DiscoveredCredential{
		Name: h.name + "-reusable", TypeID: "os", Fields: map[string]string{"username": "svc", "password": "fixture-derived-secret"},
		RangeIDs: []string{h.rangeID}, Reusable: true, Validated: true,
	})
	if err != nil {
		return capapi.Result{}, err
	}
	var expires *time.Time
	if !h.omitExpiry {
		value := time.Now().UTC().Add(time.Duration(h.transientSeconds) * time.Second)
		expires = &value
	}
	_, err = request.Secrets.RecordDiscovered(ctx, capapi.DiscoveredCredential{
		Name: h.name + "-transient", TypeID: "service", Fields: map[string]string{"username": "session", "password": "fixture-session-secret"},
		RangeIDs: []string{h.rangeID}, Reusable: false, Validated: true, ExpiresAt: expires,
	})
	if err != nil {
		return capapi.Result{}, err
	}
	request.Report(50, "recorded fixture-session-secret")
	return capapi.Result{Summary: "discovered fixture-derived-secret metadata", Output: map[string]any{"ok": true}}, nil
}

func TestRuntimeCredentialDiscoveryIsEncryptedModuleSourcedAndExpires(t *testing.T) {
	memory := store.NewMemoryStore()
	seedTestProject(t, context.Background(), memory)
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	box, err := secretbox.New(key)
	if err != nil {
		t.Fatal(err)
	}
	service := accessapi.NewService(memory, box)
	ranges, err := service.ReplaceRanges(context.Background(), testProjectID, []accessapi.RangeInput{{Category: "virtual_os", Input: "10.0.0.8"}}, accessapi.SourceRef{ID: "system.access.config", ModuleID: "system", ModulePath: []string{"system"}})
	if err != nil || len(ranges) != 1 {
		t.Fatalf("ranges = %+v err=%v", ranges, err)
	}
	root := "cloud"
	mid := "cloud.openstack"
	leaf := "cloud.openstack.identity"
	reg := &registry.Registry{Nodes: map[string]*registry.Node{
		root: {ID: root, Kind: "group", Title: "Cloud", Version: "1.0.0"},
		mid:  {ID: mid, Kind: "service", Title: "OpenStack", Version: "2.0.0", Parent: &root},
		leaf: {ID: leaf, Kind: "service", Title: "Identity", Version: "3.1.0", Parent: &mid, Extension: map[string]any{"access": map[string]any{"credential_types": []any{
			map[string]any{"id": "os", "title": "操作系统", "fields": []any{map[string]any{"name": "username", "required": true}, map[string]any{"name": "password", "secret": true, "required": true}}},
			map[string]any{"id": "service", "title": "服务", "fields": []any{map[string]any{"name": "username", "required": true}, map[string]any{"name": "password", "secret": true, "required": true}}},
		}}}},
	}, Capabilities: map[string]*registry.Feature{}, Functions: map[string]*registry.FunctionRef{}}
	engine := runtime.NewEngine(memory)
	handler := discoveryFixtureHandler{rangeID: ranges[0].ID, transientSeconds: 1, name: "openstack"}
	engine.SetHandlers(fakeCapabilityLookup{id: "cloud.openstack.identity.discover", handler: handler})
	engine.SetSecretRecorder(NewAccessSecretRecorder(service, reg))
	rootExec, err := engine.CreateExecution(context.Background(), runtime.CreateOptions{Type: "collection", Title: "discover", ProjectID: testProjectID})
	if err != nil {
		t.Fatal(err)
	}
	actionID := rootExec.Stages[0].Tasks[0].Actions[0].ID
	if err := engine.RunAction(context.Background(), runtime.ActionRequest{ExecutionID: rootExec.ID, ActionID: actionID, ModuleID: leaf, CapabilityID: "cloud.openstack.identity.discover", Input: json.RawMessage(`{}`)}); err != nil {
		t.Fatalf("run discovery: %v", err)
	}
	stored, err := memory.ListCredentials(context.Background(), testProjectID)
	if err != nil || len(stored) != 2 {
		t.Fatalf("stored = %+v err=%v", stored, err)
	}
	for _, item := range stored {
		if strings.Contains(string(item.Ciphertext), "fixture-derived-secret") || strings.Contains(string(item.Ciphertext), "fixture-session-secret") {
			t.Fatalf("plaintext persisted: %+v", item)
		}
		if item.Source.ModuleID != leaf || item.Source.CapabilityID != "cloud.openstack.identity.discover" || item.Source.Version != "3.1.0" {
			t.Fatalf("source = %+v", item.Source)
		}
		if strings.Join(item.Source.ModulePath, ">") != "cloud>cloud.openstack>cloud.openstack.identity" {
			t.Fatalf("module path = %v", item.Source.ModulePath)
		}
		if item.Origin != accessapi.OriginDiscovered {
			t.Fatalf("origin = %s", item.Origin)
		}
	}
	// The API and execution snapshots must not expose secret values or ciphertext.
	apiHandler := NewRouter(engine, reg, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory), WithAccess(service))
	rec, payload := apiJSON(t, apiHandler, http.MethodGet, "/api/v1/projects/"+testProjectID+"/access", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("access GET: %d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "fixture-derived-secret") || strings.Contains(rec.Body.String(), "fixture-session-secret") || strings.Contains(rec.Body.String(), "ciphertext") {
		t.Fatalf("API leaked secret: %s", rec.Body.String())
	}
	if len(payload["credentials"].([]any)) != 2 {
		t.Fatalf("credentials = %v", payload["credentials"])
	}
	rootSnapshot, _ := engine.GetExecution(context.Background(), rootExec.ID)
	rawRoot, _ := json.Marshal(rootSnapshot)
	if strings.Contains(string(rawRoot), "fixture-derived-secret") || strings.Contains(string(rawRoot), "fixture-session-secret") {
		t.Fatalf("execution leaked secret: %s", rawRoot)
	}
	for _, event := range memory.Events() {
		if strings.Contains(event.Message, "fixture-session-secret") || strings.Contains(event.Message, "fixture-derived-secret") {
			t.Fatalf("event leaked secret: %+v", event)
		}
	}
	// Validate the reusable credential through the trusted decrypt boundary.
	types := accessTestRegistryCredentialTypes()
	types = append(types, accessapi.CredentialType{ID: "service", Title: "服务", Fields: []accessapi.FieldDecl{{Name: "username", Required: true}, {Name: "password", Secret: true, Required: true}}})
	views, _ := service.ListCredentials(context.Background(), testProjectID, types)
	var reusableID, transientID string
	for _, view := range views {
		if view.Reusable {
			reusableID = view.ID
		} else {
			transientID = view.ID
		}
	}
	fields, err := service.DecryptFields(context.Background(), testProjectID, reusableID, accessTestRegistryCredentialTypes())
	if err != nil || fields["password"] != "fixture-derived-secret" {
		t.Fatalf("decrypt reusable = %v %v", fields, err)
	}
	service.Now = func() time.Time { return time.Now().UTC().Add(5 * time.Second) }
	views, _ = service.ListCredentials(context.Background(), testProjectID, types)
	if len(views) != 1 || views[0].ID != reusableID {
		t.Fatalf("expired transient still listed: %+v", views)
	}
	if _, err := service.DecryptFields(context.Background(), testProjectID, transientID, types); err == nil {
		t.Fatal("expired transient credential decrypted")
	}
	if _, err := service.UpsertCredential(context.Background(), testProjectID, reusableID, accessapi.CredentialInput{Name: "openstack-reusable", TypeID: "os", Fields: map[string]string{"username": "svc", "password": "fixture-derived-secret"}, RangeIDs: []string{ranges[0].ID}}, types, serviceSourceForTest()); err == nil || !strings.Contains(err.Error(), "cannot be edited") {
		t.Fatalf("discovered credential manual update was not rejected: %v", err)
	}
	// A malformed non-reusable record without expiry is rejected and stays out of storage.
	err = memory.UpsertObjectType(context.Background(), storage.ObjectType{Name: "unused", DisplayName: "unused", CreatedAt: time.Now().UTC()})
	_ = err
	service.Now = time.Now
	_, err = service.RecordDiscovered(context.Background(), testProjectID, accessapi.DiscoveredInput{Name: "bad", TypeID: "os", Fields: map[string]string{"username": "u", "password": "p"}, Reusable: false}, accessapi.SourceRef{ID: "x", ModuleID: "system", ModulePath: []string{"system"}}, accessTestRegistryCredentialTypes())
	if err == nil {
		t.Fatal("non-reusable record without expiry accepted")
	}
}
