package api

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	accessapi "ops-platform/platform/core/api/access"
	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
	"ops-platform/platform/core/internal/secretbox"
	"ops-platform/platform/core/internal/store"
)

type credentialOutputHandler struct{ credentialID, field string }

type redactionStructOutput struct {
	Password string `json:"password"`
}

func (h credentialOutputHandler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	material, err := request.Credentials.Resolve(ctx, h.credentialID)
	if err != nil {
		return capapi.Result{}, err
	}
	secret := material.Fields[h.field]
	return capapi.Result{Summary: "output " + secret, Output: []any{map[string]string{"password": secret}, []string{secret}, redactionStructOutput{Password: secret}}}, nil
}

type credentialLeakHandler struct{ credentialID, secret string }

func (h credentialLeakHandler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	if request.Credentials == nil {
		return capapi.Result{}, fmt.Errorf("no credential resolver")
	}
	material, err := request.Credentials.Resolve(ctx, h.credentialID)
	if err != nil {
		return capapi.Result{}, err
	}
	request.Report(50, "using "+material.Fields["password"])
	return capapi.Result{}, fmt.Errorf("login failed password=%s", material.Fields["password"])
}

func TestRuntimeRedactsResolvedManualCredentialValues(t *testing.T) {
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
	ranges, err := service.ReplaceRanges(context.Background(), testProjectID, []accessapi.RangeInput{{Category: "physical_os", Input: "10.6.0.1"}}, serviceSourceForTest())
	if err != nil {
		t.Fatal(err)
	}
	types := accessTestRegistryCredentialTypes()
	secret := "a&b\"c\\d"
	view, err := service.UpsertCredential(context.Background(), testProjectID, "", accessapi.CredentialInput{Name: "leak-fixture", TypeID: "os", Fields: map[string]string{"username": "ops", "password": secret}, RangeIDs: []string{ranges[0].ID}}, types, serviceSourceForTest())
	if err != nil {
		t.Fatal(err)
	}
	customTypes := []accessapi.CredentialType{{ID: "custom", Title: "Custom", Fields: []accessapi.FieldDecl{{Name: "pin", Secret: true, Required: true}}}}
	reg := &registry.Registry{Nodes: map[string]*registry.Node{
		"system": {ID: "system", Kind: "service", Title: "System", Version: "1.0.0", Extension: map[string]any{"access": map[string]any{"credential_types": []any{
			map[string]any{"id": "os", "title": "OS", "fields": []any{map[string]any{"name": "username", "required": true}, map[string]any{"name": "password", "secret": true, "required": true}}},
			map[string]any{"id": "custom", "title": "Custom", "fields": []any{map[string]any{"name": "pin", "secret": true, "required": true}}},
		}}}},
	}, Capabilities: map[string]*registry.Feature{}, Functions: map[string]*registry.FunctionRef{}}
	engine := runtime.NewEngine(memory)
	engine.SetHandlers(testHandlerMap{"demo.leak": credentialLeakHandler{credentialID: view.ID}})
	engine.SetCredentialResolver(NewAccessCredentialResolver(service, reg))
	created, err := engine.CreateExecution(context.Background(), runtime.CreateOptions{Type: "collection", Title: "leak", ProjectID: testProjectID})
	if err != nil {
		t.Fatal(err)
	}
	actionID := created.Stages[0].Tasks[0].Actions[0].ID
	runErr := engine.RunAction(context.Background(), runtime.ActionRequest{ExecutionID: created.ID, ActionID: actionID, ModuleID: "system", CapabilityID: "demo.leak", Input: json.RawMessage("{}")})
	if runErr == nil || strings.Contains(runErr.Error(), secret) || !strings.Contains(runErr.Error(), "[redacted]") {
		t.Fatalf("run error not redacted: %v", runErr)
	}
	root, _ := engine.GetExecution(context.Background(), created.ID)
	raw, _ := json.Marshal(root)
	if strings.Contains(string(raw), secret) || !strings.Contains(string(raw), "[redacted]") {
		t.Fatalf("execution leaked: %s", raw)
	}
	for _, event := range memory.Events() {
		if strings.Contains(event.Message, secret) {
			t.Fatalf("event leaked: %+v", event)
		}
	}
	outputExecution, err := engine.CreateExecution(context.Background(), runtime.CreateOptions{Type: "collection", Title: "output", ProjectID: testProjectID})
	if err != nil {
		t.Fatal(err)
	}
	engine.SetHandlers(testHandlerMap{"demo.output": credentialOutputHandler{credentialID: view.ID, field: "password"}})
	outputAction := outputExecution.Stages[0].Tasks[0].Actions[0].ID
	outputResult, err := engine.RunActionWithResult(context.Background(), runtime.ActionRequest{ExecutionID: outputExecution.ID, ActionID: outputAction, ModuleID: "system", CapabilityID: "demo.output", Input: json.RawMessage("{}")})
	if err != nil {
		t.Fatal(err)
	}
	outputRaw, _ := json.Marshal(outputResult.Output)
	if strings.Contains(string(outputRaw), secret) || !strings.Contains(string(outputRaw), "[redacted]") {
		t.Fatalf("result output leaked: %s", outputRaw)
	}
	outputRoot, _ := engine.GetExecution(context.Background(), outputExecution.ID)
	outputRootRaw, _ := json.Marshal(outputRoot)
	if strings.Contains(string(outputRootRaw), secret) {
		t.Fatalf("output execution leaked: %s", outputRootRaw)
	}
	// A module-declared secret field whose name carries no password/token hint must still be redacted.
	customView, err := service.UpsertCredential(context.Background(), testProjectID, "", accessapi.CredentialInput{Name: "custom-pin", TypeID: "custom", Fields: map[string]string{"pin": "xyz"}, RangeIDs: []string{ranges[0].ID}}, customTypes, serviceSourceForTest())
	if err != nil {
		t.Fatal(err)
	}
	customExecution, err := engine.CreateExecution(context.Background(), runtime.CreateOptions{Type: "collection", Title: "custom-output", ProjectID: testProjectID})
	if err != nil {
		t.Fatal(err)
	}
	engine.SetHandlers(testHandlerMap{"demo.custom": credentialOutputHandler{credentialID: customView.ID, field: "pin"}})
	customAction := customExecution.Stages[0].Tasks[0].Actions[0].ID
	customResult, err := engine.RunActionWithResult(context.Background(), runtime.ActionRequest{ExecutionID: customExecution.ID, ActionID: customAction, ModuleID: "system", CapabilityID: "demo.custom", Input: json.RawMessage("{}")})
	if err != nil {
		t.Fatal(err)
	}
	customRaw, _ := json.Marshal(customResult.Output)
	if strings.Contains(string(customRaw), "xyz") || !strings.Contains(string(customRaw), "[redacted]") {
		t.Fatalf("declared custom secret leaked: %s", customRaw)
	}
}
