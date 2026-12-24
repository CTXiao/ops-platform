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

func TestRunLandingInitOrchestration(t *testing.T) {
	memory := store.NewMemoryStore()
	ctx := context.Background()
	for _, objectType := range []string{"project", "credential", "target"} {
		if err := memory.UpsertObjectType(ctx, storage.ObjectType{Name: objectType, DisplayName: objectType, CreatedAt: time.Now().UTC()}); err != nil {
			t.Fatalf("type %s: %v", objectType, err)
		}
	}
	functions := map[string]*registry.FunctionRef{}
	for _, id := range []string{"system.project.save", "system.credential.save", "system.target.add", "system.precheck"} {
		functions[id] = &registry.FunctionRef{ID: id, Title: id, ModuleID: "system", SideEffect: "write", Handler: registry.FunctionHandler{Type: "core", ID: id}}
	}
	reg := &registry.Registry{
		Nodes: map[string]*registry.Node{
			"modules/system": {ID: "system", Kind: "service", Title: "System"},
			"orchestrations/landing/children/init": {
				ID: "landing.init", Kind: "orchestration", Title: "Init",
				Workflow: &registry.Workflow{
					SchemaVersion: "1.0", ID: "landing.init", Title: "Init",
					Inputs: []registry.WorkflowInput{
						{Name: "project_name", Type: "string", Required: true},
						{Name: "project_code", Type: "string", Required: true},
						{Name: "credential_name", Type: "string", Required: true},
						{Name: "credential_kind", Type: "string", Required: true},
						{Name: "secret_ref", Type: "secret_ref", Required: true},
						{Name: "target", Type: "string", Required: true},
					},
					Steps: []registry.WorkflowStep{
						{ID: "project", Title: "Project", Function: "system.project.save", Inputs: map[string]string{"name": "${inputs.project_name}", "code": "${inputs.project_code}"}, Outputs: []string{"project_id"}},
						{ID: "credential", Title: "Credential", Function: "system.credential.save", DependsOn: []string{"project"}, Inputs: map[string]string{"project_id": "${steps.project.outputs.project_id}", "name": "${inputs.credential_name}", "kind": "${inputs.credential_kind}", "secret_ref": "${inputs.secret_ref}"}, Outputs: []string{"credential_id"}},
						{ID: "target", Title: "Target", Function: "system.target.add", DependsOn: []string{"project"}, Inputs: map[string]string{"project_id": "${steps.project.outputs.project_id}", "address": "${inputs.target}"}, Outputs: []string{"target_id"}},
						{ID: "precheck", Title: "Precheck", Function: "system.precheck", DependsOn: []string{"target"}, Inputs: map[string]string{"target": "${inputs.target}"}, Outputs: []string{"reachable"}},
					},
				},
			},
		},
		Capabilities: map[string]*registry.Feature{},
		Functions:    functions,
	}
	handler := NewRouter(runtime.NewEngine(), reg, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory))
	body := bytes.NewBufferString(`{"input":{"project_name":"Demo","project_code":"P-1","credential_name":"cred","credential_kind":"ssh","secret_ref":"env://DEMO_SECRET","target":"127.0.0.1","port":1}}`)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/orchestrations/landing.init/runs", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var response struct {
		Status string `json:"status"`
		Steps  []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"steps"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if response.Status != "success" || len(response.Steps) != 4 {
		t.Fatalf("response = %+v", response)
	}
	projects, err := memory.ListAssets(ctx, "project")
	if err != nil || len(projects) != 1 || projects[0].Name != "Demo" {
		t.Fatalf("projects = %+v err = %v", projects, err)
	}
}
