package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/api/storage"
	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
	"ops-platform/platform/core/internal/store"
)

func waitTerminalExecution(t *testing.T, engine *runtime.Engine, id string) *runtime.Execution {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if execution, ok := engine.GetExecution(context.Background(), id); ok && execution.Status.Terminal() {
			return execution
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("execution %s did not finish", id)
	return nil
}

func TestRunLandingInitOrchestration(t *testing.T) {
	memory := store.NewMemoryStore()
	ctx := context.Background()
	now := time.Now().UTC()
	for _, objectType := range []string{"project", "credential", "target"} {
		if err := memory.UpsertObjectType(ctx, storage.ObjectType{Name: objectType, DisplayName: objectType, CreatedAt: now}); err != nil {
			t.Fatalf("type %s: %v", objectType, err)
		}
	}
	if err := memory.UpsertAsset(ctx, storage.Asset{ID: testProjectID, ObjectType: "project", IdentityKey: "P-1", Name: "Seed", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("seed project: %v", err)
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
					SchemaVersion: "1.0", ID: "landing.init", Title: "Init", ActionScope: "onboarding",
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
	engine := runtime.NewEngine()
	handler := NewRouter(engine, reg, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory))
	body := bytes.NewBufferString(`{"project_id":"project-1","input":{"project_name":"Demo","project_code":"P-1","credential_name":"cred","credential_kind":"ssh","secret_ref":"env://DEMO_SECRET","target":"127.0.0.1","port":1}}`)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/orchestrations/landing.init/runs", body))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var accepted runtime.Execution
	if err := json.Unmarshal(rec.Body.Bytes(), &accepted); err != nil {
		t.Fatalf("decode accepted: %v", err)
	}
	response := waitTerminalExecution(t, engine, accepted.ID)
	if response.Status != runtime.StatusSuccess || len(response.Stages) != 4 {
		t.Fatalf("execution = %+v", response)
	}
	projects, err := memory.ListAssets(ctx, "project")
	if err != nil || len(projects) != 1 || projects[0].Name != "Demo" {
		t.Fatalf("projects = %+v err = %v", projects, err)
	}
}
func TestRunProjectLegacyCapabilityActionKeepsProjectAttribution(t *testing.T) {
	memory := store.NewMemoryStore()
	seedMemoryProject(t, memory)
	now := time.Now().UTC()
	if err := memory.UpsertObjectType(context.Background(), storage.ObjectType{Name: "k8s_cluster", DisplayName: "Kubernetes 集群", CreatedAt: now}); err != nil {
		t.Fatalf("type: %v", err)
	}
	if err := memory.UpsertAsset(context.Background(), storage.Asset{ID: "cluster-1", ProjectID: testProjectID, ObjectType: "k8s_cluster", IdentityKey: "cluster-1", Name: "cluster-1", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("asset: %v", err)
	}
	engine := runtime.NewEngine(memory)
	engine.SetHandlers(fakeCapabilityLookup{id: "demo.cert.replace", handler: fakeCapability{result: capapi.Result{Summary: "rotated"}}})
	reg := &registry.Registry{
		Nodes: map[string]*registry.Node{
			"orchestrations/k8s/children/cert": {
				ID: "k8s.certreplace", Kind: "orchestration", Title: "Cert Replace",
				Workflow: &registry.Workflow{SchemaVersion: "1.0", ID: "k8s.certreplace", Title: "Cert Replace", ActionScope: "project", SubjectTypes: []string{"k8s_cluster"},
					Inputs: []registry.WorkflowInput{{Name: "namespace", Type: "string", Required: true}},
					Steps:  []registry.WorkflowStep{{ID: "replace", Title: "Replace", Capability: "demo.cert.replace", Confirm: true, Destructive: true, Inputs: map[string]string{"namespace": "${inputs.namespace}"}}},
				},
			},
		},
		Capabilities: map[string]*registry.Feature{"demo.cert.replace": {ID: "demo.cert.replace"}},
		Functions:    map[string]*registry.FunctionRef{},
	}
	handler := NewRouter(engine, reg, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/orchestrations/k8s.certreplace/runs", bytes.NewBufferString(`{"project_id":"project-1","confirm":true,"input":{"namespace":"default"}}`)))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("run project action: %d %s", rec.Code, rec.Body.String())
	}
	var accepted runtime.Execution
	if err := json.Unmarshal(rec.Body.Bytes(), &accepted); err != nil {
		t.Fatal(err)
	}
	if root := waitTerminalExecution(t, engine, accepted.ID); root.Status != runtime.StatusSuccess {
		t.Fatalf("root status = %+v", root)
	}
	found := false
	for _, execution := range engine.All() {
		if execution.Type == "project_action" && execution.ProjectID == testProjectID && execution.Title == "Replace" {
			found = true
		}
	}
	if !found {
		t.Fatalf("project action execution missing project attribution: %+v", engine.All())
	}
}
func TestRealCertReplaceWorkflowRunsWithProjectContext(t *testing.T) {
	memory := store.NewMemoryStore()
	seedMemoryProject(t, memory)
	now := time.Now().UTC()
	if err := memory.UpsertObjectType(context.Background(), storage.ObjectType{Name: "k8s_cluster", DisplayName: "Kubernetes 集群", CreatedAt: now}); err != nil {
		t.Fatalf("type: %v", err)
	}
	if err := memory.UpsertAsset(context.Background(), storage.Asset{ID: "cluster-real", ProjectID: testProjectID, ObjectType: "k8s_cluster", IdentityKey: "cluster-real", Name: "cluster-real", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("asset: %v", err)
	}
	tree, err := registry.Load("../..")
	if err != nil {
		t.Fatalf("load real registry: %v", err)
	}
	engine := runtime.NewEngine(memory)
	engine.SetHandlers(fakeCapabilityLookup{id: "cluster.k8s.cert.replace", handler: fakeCapability{result: capapi.Result{Summary: "certificate rotated"}}})
	handler := NewRouter(engine, tree, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory))
	body := bytes.NewBufferString(`{"project_id":"project-1","confirm":true,"input":{"namespace":"kube-system","name":"api-cert","new_secret":"ref://certs/api"}}`)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/orchestrations/k8s.certreplace/runs", body))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("real certreplace status = %d body=%s", rec.Code, rec.Body.String())
	}
	var accepted runtime.Execution
	if err := json.Unmarshal(rec.Body.Bytes(), &accepted); err != nil {
		t.Fatalf("decode accepted: %v", err)
	}
	if accepted.ID == "" || len(accepted.Stages) != 1 {
		t.Fatalf("unexpected accepted workflow: %+v", accepted)
	}
	response := waitTerminalExecution(t, engine, accepted.ID)
	if response.Status != runtime.StatusSuccess {
		t.Fatalf("unexpected final workflow: %+v", response)
	}
	responseID := response.ID
	actionRec, actionPayload := apiJSON(t, handler, http.MethodGet, "/api/v1/projects/project-1/actions", "")
	if actionRec.Code != http.StatusOK {
		t.Fatalf("project actions: %d %s", actionRec.Code, actionRec.Body.String())
	}
	onboarding := fmt.Sprint(actionPayload["onboarding_ids"])
	projectActions := fmt.Sprint(actionPayload["project_ids"])
	if !strings.Contains(onboarding, "landing.bmc") || !strings.Contains(onboarding, "landing.os") {
		t.Fatalf("onboarding actions not projected from declarations: %v", actionPayload["onboarding_ids"])
	}
	if !strings.Contains(projectActions, "k8s.certreplace") {
		t.Fatalf("applicable project action missing: %v", actionPayload["project_ids"])
	}
	root, ok := engine.GetExecution(context.Background(), responseID)
	if !ok || root.ProjectID != testProjectID || root.Type != "orchestration" {
		t.Fatalf("root execution missing project attribution: %+v", root)
	}
	foundChild := false
	for _, execution := range engine.All() {
		if execution.Type == "project_action" && execution.ProjectID == testProjectID {
			foundChild = true
		}
	}
	if !foundChild {
		t.Fatalf("capability child execution missing project attribution: %+v", engine.All())
	}
}
func TestProjectActionRejectedWithoutApplicableObject(t *testing.T) {
	memory := store.NewMemoryStore()
	seedMemoryProject(t, memory)
	tree, err := registry.Load("../..")
	if err != nil {
		t.Fatalf("load real registry: %v", err)
	}
	engine := runtime.NewEngine(memory)
	engine.SetHandlers(fakeCapabilityLookup{id: "cluster.k8s.cert.replace", handler: fakeCapability{result: capapi.Result{Summary: "should not run"}}})
	handler := NewRouter(engine, tree, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory))
	body := bytes.NewBufferString(`{"project_id":"project-1","confirm":true,"input":{"namespace":"kube-system","name":"api-cert","new_secret":"ref://certs/api"}}`)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/orchestrations/k8s.certreplace/runs", body))
	if rec.Code != http.StatusBadRequest || !bytes.Contains(rec.Body.Bytes(), []byte("action.not_applicable")) {
		t.Fatalf("inapplicable action was not rejected: %d %s", rec.Code, rec.Body.String())
	}
	if len(engine.All()) != 0 {
		t.Fatalf("inapplicable action created executions: %+v", engine.All())
	}
	actionRec, actionPayload := apiJSON(t, handler, http.MethodGet, "/api/v1/projects/project-1/actions", "")
	if actionRec.Code != http.StatusOK {
		t.Fatalf("project actions: %d %s", actionRec.Code, actionRec.Body.String())
	}
	if strings.Contains(fmt.Sprint(actionPayload["project_ids"]), "k8s.certreplace") {
		t.Fatalf("inapplicable project action was projected: %v", actionPayload["project_ids"])
	}
}
