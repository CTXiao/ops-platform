package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
	"ops-platform/platform/core/internal/store"
)

func newExecutionRouter(t *testing.T) http.Handler {
	t.Helper()
	memory := store.NewMemoryStore()
	seedMemoryProject(t, memory)
	engine := runtime.NewEngine(memory)
	reg := &registry.Registry{Nodes: map[string]*registry.Node{}, Capabilities: map[string]*registry.Feature{}}
	return NewRouter(engine, reg, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory))
}

func TestCreateAndGetExecution(t *testing.T) {
	handler := newExecutionRouter(t)
	body := bytes.NewBufferString(`{"project_id":"project-1","type":"inspection","title":"demo","target_object":"server-1"}`)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/executions", body))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var created runtime.Execution
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if created.ID == "" || created.Status != runtime.StatusPending || len(created.Stages) != 1 {
		t.Fatalf("unexpected execution: %+v", created)
	}
	if len(created.Stages[0].Tasks) != 1 || len(created.Stages[0].Tasks[0].Actions) != 1 {
		t.Fatalf("four layers missing: %+v", created)
	}

	getRec := httptest.NewRecorder()
	handler.ServeHTTP(getRec, httptest.NewRequest(http.MethodGet, "/api/v1/executions/"+created.ID+"?project_id=project-1", nil))
	if getRec.Code != http.StatusOK {
		t.Fatalf("get status = %d", getRec.Code)
	}
	var got runtime.Execution
	if err := json.Unmarshal(getRec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode get: %v", err)
	}
	if got.ID != created.ID || got.Operator != "" || got.TargetObject != "server-1" {
		t.Fatalf("get mismatch: %+v", got)
	}
}

func TestExecutionEventsSSE(t *testing.T) {
	memory := store.NewMemoryStore()
	seedMemoryProject(t, memory)
	engine := runtime.NewEngine(memory)
	reg := &registry.Registry{Nodes: map[string]*registry.Node{}, Capabilities: map[string]*registry.Feature{}}
	server := httptest.NewServer(NewRouter(engine, reg, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory)))
	defer server.Close()
	created, err := engine.CreateExecution(context.Background(), runtime.CreateOptions{Type: "inspection", Title: "demo", ProjectID: testProjectID})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/v1/executions/"+created.ID+"/events?project_id=project-1", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	defer response.Body.Close()
	engine.Publish(runtime.Event{
		ExecutionID: created.ID, StageID: "stage-1", TaskID: "task-1", ActionID: "action-1",
		NodeType: "action", Status: runtime.StatusRunning, Progress: 50, Message: "running", At: time.Now().UTC(),
	})
	reader := bufio.NewReader(response.Body)
	for {
		line, readErr := reader.ReadString('\n')
		if readErr != nil {
			t.Fatalf("read sse: %v", readErr)
		}
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var event runtime.Event
		if err := json.Unmarshal([]byte(strings.TrimSpace(strings.TrimPrefix(line, "data: "))), &event); err != nil {
			t.Fatalf("decode event: %v", err)
		}
		if event.ExecutionID != created.ID || event.ActionID != "action-1" || event.Progress != 50 {
			t.Fatalf("unexpected event: %+v", event)
		}
		return
	}
}

func TestCreateExecutionUsesProxyIdentity(t *testing.T) {
	memory := store.NewMemoryStore()
	seedMemoryProject(t, memory)
	engine := runtime.NewEngine(memory)
	reg := &registry.Registry{Nodes: map[string]*registry.Node{}, Capabilities: map[string]*registry.Feature{}}
	handler := NewRouter(engine, reg, t.TempDir(), AuthConfig{WriteGroups: []string{"ops-write"}}, WithStorage(memory))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/executions", bytes.NewBufferString(`{"project_id":"project-1","type":"inspection","title":"demo","operator":"mallory"}`))
	req.Header.Set("X-Forwarded-User", "alice")
	req.Header.Set("X-Forwarded-Groups", "ops-write")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var created runtime.Execution
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if created.Operator != "alice" {
		t.Fatalf("operator = %q, want proxy identity", created.Operator)
	}
}

type fakeCapability struct {
	result capapi.Result
}

func (f fakeCapability) Handle(context.Context, capapi.Request) (capapi.Result, error) {
	return f.result, nil
}

type fakeCapabilityLookup struct {
	id      string
	handler capapi.Handler
}

func (f fakeCapabilityLookup) Lookup(id string) (capapi.Handler, bool) {
	if id != f.id {
		return nil, false
	}
	return f.handler, true
}

func TestCreateExecutionRunsCapability(t *testing.T) {
	memory := store.NewMemoryStore()
	seedMemoryProject(t, memory)
	engine := runtime.NewEngine(memory)
	engine.SetHandlers(fakeCapabilityLookup{id: "server.bmc.inventory", handler: fakeCapability{result: capapi.Result{Summary: "bmc ok"}}})
	reg := &registry.Registry{
		Nodes:        map[string]*registry.Node{},
		Capabilities: map[string]*registry.Feature{},
	}
	reg.Capabilities["server.bmc.inventory"] = &registry.Feature{ID: "server.bmc.inventory"}
	handler := NewRouter(engine, reg, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory))
	body := bytes.NewBufferString(`{"project_id":"project-1","type":"inspection","title":"bmc","capability_id":"server.bmc.inventory","input":{"host":"10.0.0.1"},"timeout_ms":5000}`)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/executions", body))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var created runtime.Execution
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		got, ok := engine.GetExecution(context.Background(), created.ID)
		if ok && got.Status == runtime.StatusSuccess {
			if got.Stages[0].Tasks[0].Actions[0].OutputSummary != "bmc ok" {
				t.Fatalf("action summary = %q", got.Stages[0].Tasks[0].Actions[0].OutputSummary)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("capability did not finish in time")
}

func TestCreateExecutionRejectsUnknownCapability(t *testing.T) {
	handler := newExecutionRouter(t)
	body := bytes.NewBufferString(`{"project_id":"project-1","type":"inspection","title":"x","capability_id":"missing.cap"}`)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/executions", body))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestCreateExecutionRejectsUnknownCapabilityWithoutExecution(t *testing.T) {
	memory := store.NewMemoryStore()
	seedMemoryProject(t, memory)
	engine := runtime.NewEngine(memory)
	reg := &registry.Registry{Nodes: map[string]*registry.Node{}, Capabilities: map[string]*registry.Feature{}}
	handler := NewRouter(engine, reg, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory))
	body := bytes.NewBufferString(`{"project_id":"project-1","type":"inspection","title":"x","capability_id":"missing.cap"}`)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/executions", body))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rec.Code)
	}
	if len(engine.All()) != 0 {
		t.Fatalf("unknown capability must not create executions: %d", len(engine.All()))
	}
}

func TestGetMissingExecution(t *testing.T) {
	handler := newExecutionRouter(t)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/executions/missing?project_id=project-1", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", rec.Code)
	}
}
func TestCapabilitiesAndCreateRespectEnabledSet(t *testing.T) {
	memory := store.NewMemoryStore()
	seedMemoryProject(t, memory)
	engine := runtime.NewEngine(memory)
	engine.SetHandlers(fakeCapabilityLookup{id: "server.bmc.inventory", handler: fakeCapability{result: capapi.Result{Summary: "ok"}}})
	reg := &registry.Registry{
		Nodes:        map[string]*registry.Node{},
		Capabilities: map[string]*registry.Feature{},
	}
	reg.Capabilities["server.bmc.inventory"] = &registry.Feature{ID: "server.bmc.inventory"}
	reg.Capabilities["cluster.k8s.pod.status"] = &registry.Feature{ID: "cluster.k8s.pod.status"}
	handler := NewRouter(engine, reg, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/capabilities", nil))
	if !strings.Contains(rec.Body.String(), "server.bmc.inventory") || strings.Contains(rec.Body.String(), "cluster.k8s.pod.status") {
		t.Fatalf("capabilities must list enabled only: %s", rec.Body.String())
	}

	healthRec := httptest.NewRecorder()
	handler.ServeHTTP(healthRec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if !strings.Contains(healthRec.Body.String(), "\"capabilities\":1") {
		t.Fatalf("health must count enabled only: %s", healthRec.Body.String())
	}

	body := bytes.NewBufferString(`{"project_id":"project-1","type":"inspection","title":"pod","capability_id":"cluster.k8s.pod.status"}`)
	createRec := httptest.NewRecorder()
	handler.ServeHTTP(createRec, httptest.NewRequest(http.MethodPost, "/api/v1/executions", body))
	if createRec.Code != http.StatusBadRequest {
		t.Fatalf("disabled capability status = %d, body = %s", createRec.Code, createRec.Body.String())
	}
	if len(engine.All()) != 0 {
		t.Fatalf("disabled capability must not create executions: %d", len(engine.All()))
	}
}
func TestErrorResponsesCarryStableCodes(t *testing.T) {
	handler := newExecutionRouter(t)
	cases := []struct {
		name   string
		method string
		path   string
		body   string
		code   string
	}{
		{"invalid body", http.MethodPost, "/api/v1/executions", "{", "api.invalid_body"},
		{"unknown execution", http.MethodGet, "/api/v1/executions/missing?project_id=project-1", "", "execution.not_found"},
	}
	for _, testCase := range cases {
		rec := httptest.NewRecorder()
		request := httptest.NewRequest(testCase.method, testCase.path, bytes.NewBufferString(testCase.body))
		handler.ServeHTTP(rec, request)
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("%s: decode: %v", testCase.name, err)
		}
		if body["code"] != testCase.code {
			t.Fatalf("%s: code = %v, want %s", testCase.name, body["code"], testCase.code)
		}
		if body["error"] == "" {
			t.Fatalf("%s: missing error message", testCase.name)
		}
	}
}
func TestSuccessfulWriteIsAudited(t *testing.T) {
	engine := runtime.NewEngine()
	reg := &registry.Registry{Nodes: map[string]*registry.Node{}, Capabilities: map[string]*registry.Feature{}}
	memory := store.NewMemoryStore()
	seedMemoryProject(t, memory)
	handler := NewRouter(engine, reg, t.TempDir(), AuthConfig{WriteGroups: []string{"ops-write"}, Audit: memory}, WithStorage(memory))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/executions", bytes.NewBufferString(`{"project_id":"project-1","type":"inspection","title":"demo"}`))
	req.Header.Set("X-Forwarded-User", "alice")
	req.Header.Set("X-Forwarded-Groups", "ops-write")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	audits := memory.Audits()
	if len(audits) != 1 {
		t.Fatalf("audits = %d, want 1", len(audits))
	}
	if audits[0].Actor != "alice" || audits[0].Action != "http.post" || audits[0].ExecutionID == "" {
		t.Fatalf("audit = %+v", audits[0])
	}
}
