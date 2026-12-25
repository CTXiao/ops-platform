package api

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	accessapi "ops-platform/platform/core/api/access"
	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
	"ops-platform/platform/core/internal/secretbox"
	"ops-platform/platform/core/internal/store"
)

func onboardingTestRegistry() *registry.Registry {
	types := []any{
		map[string]any{"id": "os", "title": "OS", "fields": []any{map[string]any{"name": "username", "required": true}, map[string]any{"name": "password", "secret": true, "required": true}}},
		map[string]any{"id": "service", "title": "服务", "fields": []any{map[string]any{"name": "username", "required": true}, map[string]any{"name": "password", "secret": true, "required": true}}},
	}
	collectors := []any{
		map[string]any{"id": "os.inventory.auto", "title": "OS 自动采集", "function": "os.collect", "range_types": []any{"physical_os"}, "credential_types": []any{"os"}, "automatic": true},
		map[string]any{"id": "service.inventory.auto", "title": "服务自动采集", "function": "service.mysql.collect", "range_types": []any{"physical_os"}, "credential_types": []any{"service"}, "automatic": true},
	}
	return &registry.Registry{
		Nodes: map[string]*registry.Node{
			"demo":   {ID: "demo", Kind: "service", Title: "Demo", Version: "1.2.3", Extension: map[string]any{"access": map[string]any{"credential_types": types, "collectors": collectors}}},
			"system": {ID: "system", Kind: "service", Title: "System", Version: "1.0.0"},
		},
		Capabilities: map[string]*registry.Feature{},
		Functions: map[string]*registry.FunctionRef{
			"os.collect":            {ID: "os.collect", Title: "OS 采集", ModuleID: "demo", SideEffect: "read", Handler: registry.FunctionHandler{Type: "capability", ID: "demo.os.collect"}},
			"service.mysql.collect": {ID: "service.mysql.collect", Title: "服务采集", ModuleID: "demo", SideEffect: "read", Handler: registry.FunctionHandler{Type: "capability", ID: "demo.service.collect"}},
		},
	}
}

type onboardingGateHandler struct {
	id      string
	started chan string
	release <-chan struct{}
}

func (h onboardingGateHandler) Handle(_ context.Context, request capapi.Request) (capapi.Result, error) {
	request.Report(10, "started")
	if h.started != nil {
		h.started <- h.id
	}
	if h.release != nil {
		<-h.release
	}
	return capapi.Result{Summary: "ok " + h.id, Output: map[string]any{"ok": true}}, nil
}

type onboardingFaultHandler struct {
	id       string
	mu       *sync.Mutex
	attempts map[string]int
}

func (h onboardingFaultHandler) Handle(_ context.Context, request capapi.Request) (capapi.Result, error) {
	var input map[string]any
	_ = json.Unmarshal(request.Input, &input)
	target, _ := input["target"].(string)
	h.mu.Lock()
	key := h.id + "|" + target
	h.attempts[key]++
	attempt := h.attempts[key]
	h.mu.Unlock()
	if target == "10.0.0.2/32" && attempt == 1 {
		return capapi.Result{}, errors.New("fixture failure")
	}
	return capapi.Result{Summary: "ok " + target, Output: map[string]any{"ok": true}}, nil
}

func onboardingTestServer(t *testing.T, handlers map[string]capapi.Handler) (http.Handler, *store.MemoryStore, *runtime.Engine, []accessapi.Range) {
	t.Helper()
	return onboardingTestServerWithRegistry(t, onboardingTestRegistry(), handlers)
}

func onboardingTestServerWithRegistry(t *testing.T, reg *registry.Registry, handlers map[string]capapi.Handler) (http.Handler, *store.MemoryStore, *runtime.Engine, []accessapi.Range) {
	t.Helper()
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
	ranges, err := service.ReplaceRanges(context.Background(), testProjectID, []accessapi.RangeInput{{Category: "physical_os", Input: "10.0.0.1 10.0.0.2"}}, serviceSourceForTest())
	if err != nil || len(ranges) != 2 {
		t.Fatalf("ranges = %+v err=%v", ranges, err)
	}
	engine := runtime.NewEngine(memory)
	engine.SetHandlers(testHandlerMap(handlers))
	handler := NewRouter(engine, reg, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory), WithLanding(memory), WithAccess(service))
	ids := []string{ranges[0].ID, ranges[1].ID}
	for _, item := range []struct{ name, typeID string }{{"os-fixture", "os"}, {"service-fixture", "service"}} {
		rec, payload := accessRequest(t, handler, http.MethodPost, "/api/v1/projects/"+testProjectID+"/access/credentials", map[string]any{
			"name": item.name, "type_id": item.typeID, "fields": map[string]any{"username": "fixture", "password": "fixture-secret-" + item.typeID}, "range_ids": ids,
		})
		if rec.Code != http.StatusCreated {
			t.Fatalf("seed credential %s: %d %s %v", item.name, rec.Code, rec.Body.String(), payload)
		}
	}
	return handler, memory, engine, ranges
}

func serviceSourceForTest() accessapi.SourceRef {
	return accessapi.SourceRef{ID: "system.access.config", Title: "项目接入配置", ModuleID: "system", ModulePath: []string{"system"}}
}

type testHandlerMap map[string]capapi.Handler

func (m testHandlerMap) Lookup(id string) (capapi.Handler, bool) { h, ok := m[id]; return h, ok }

func TestOnboardingPlanLaunchIsSingleRootAndTrulyConcurrent(t *testing.T) {
	started := make(chan string, 16)
	release := make(chan struct{})
	handlers := map[string]capapi.Handler{
		"demo.os.collect":      onboardingGateHandler{id: "os", started: started, release: release},
		"demo.service.collect": onboardingGateHandler{id: "service", started: started, release: release},
	}
	handler, _, engine, _ := onboardingTestServer(t, handlers)
	rec, payload := apiJSON(t, handler, http.MethodGet, "/api/v1/projects/"+testProjectID+"/onboarding/plan", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("plan: %d %s", rec.Code, rec.Body.String())
	}
	if len(payload["tasks"].([]any)) != 4 {
		t.Fatalf("plan tasks = %v", payload["tasks"])
	}
	if bytes.Contains(rec.Body.Bytes(), []byte("fixture-secret")) {
		t.Fatal("plan leaked password")
	}
	start := func() runtime.Execution {
		r, p := apiJSON(t, handler, http.MethodPost, "/api/v1/projects/"+testProjectID+"/onboarding/runs", "")
		if r.Code != http.StatusAccepted {
			t.Fatalf("start: %d %s %v", r.Code, r.Body.String(), p)
		}
		raw, _ := json.Marshal(p)
		var root runtime.Execution
		if err := json.Unmarshal(raw, &root); err != nil {
			t.Fatal(err)
		}
		return root
	}
	first := start()
	for i := 0; i < 4; i++ {
		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatalf("within-run tasks did not run concurrently; got %d", i)
		}
	}
	second := start()
	for i := 0; i < 4; i++ {
		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatalf("second run did not overlap the first; got %d extra", i)
		}
	}
	if first.ID == second.ID {
		t.Fatal("two submissions shared one root execution")
	}
	close(release)
	rootOne := waitTerminalExecution(t, engine, first.ID)
	rootTwo := waitTerminalExecution(t, engine, second.ID)
	if rootOne.Status != runtime.StatusSuccess || rootTwo.Status != runtime.StatusSuccess {
		t.Fatalf("roots = %+v / %+v", rootOne, rootTwo)
	}
	if len(rootOne.Stages) != 2 || len(rootOne.Stages[0].Tasks) != 2 || len(rootOne.Stages[1].Tasks) != 2 {
		t.Fatalf("root not expanded into collector x target tasks: %+v", rootOne)
	}
	var onboardingRoots int
	for _, execution := range engine.All() {
		if execution.Type == "onboarding" {
			onboardingRoots++
		}
	}
	if onboardingRoots != 2 {
		t.Fatalf("onboarding roots = %d, want 2", onboardingRoots)
	}
}

func TestOnboardingPartialFailureAndRetryOnlyFailedTasks(t *testing.T) {
	mu := &sync.Mutex{}
	attempts := map[string]int{}
	handlers := map[string]capapi.Handler{
		"demo.os.collect":      onboardingFaultHandler{id: "os", mu: mu, attempts: attempts},
		"demo.service.collect": onboardingFaultHandler{id: "service", mu: mu, attempts: attempts},
	}
	handler, _, engine, _ := onboardingTestServer(t, handlers)
	rec, _ := apiJSON(t, handler, http.MethodPost, "/api/v1/projects/"+testProjectID+"/onboarding/runs", "")
	if rec.Code != http.StatusAccepted {
		t.Fatalf("start: %d %s", rec.Code, rec.Body.String())
	}
	var accepted runtime.Execution
	if err := json.Unmarshal(rec.Body.Bytes(), &accepted); err != nil {
		t.Fatal(err)
	}
	first := waitTerminalExecution(t, engine, accepted.ID)
	if first.Status != runtime.StatusPartial {
		t.Fatalf("first root = %+v", first)
	}
	failed := 0
	for _, action := range flattenExecutionActions(first) {
		if action.Status == runtime.StatusFailed {
			failed++
		}
	}
	if failed != 2 {
		t.Fatalf("failed actions = %d, want 2", failed)
	}
	rec, _ = apiJSON(t, handler, http.MethodPost, "/api/v1/projects/"+testProjectID+"/onboarding/runs/"+first.ID+"/retry", "")
	if rec.Code != http.StatusAccepted {
		t.Fatalf("retry: %d %s", rec.Code, rec.Body.String())
	}
	var retry runtime.Execution
	if err := json.Unmarshal(rec.Body.Bytes(), &retry); err != nil {
		t.Fatal(err)
	}
	if retry.ID == first.ID {
		t.Fatal("retry reused old root")
	}
	second := waitTerminalExecution(t, engine, retry.ID)
	if second.Status != runtime.StatusSuccess {
		t.Fatalf("retry root = %+v", second)
	}
	if len(flattenExecutionActions(second)) != 2 {
		t.Fatalf("retry actions = %d, want only 2 failed", len(flattenExecutionActions(second)))
	}
	mu.Lock()
	defer mu.Unlock()
	for target, count := range attempts {
		if target == "os|10.0.0.1/32" || target == "service|10.0.0.1/32" {
			if count != 1 {
				t.Fatalf("completed task %s re-ran: %d", target, count)
			}
		}
		if target == "os|10.0.0.2/32" || target == "service|10.0.0.2/32" {
			if count != 2 {
				t.Fatalf("failed task %s attempts = %d, want 2", target, count)
			}
		}
	}
	rec, _ = apiJSON(t, handler, http.MethodPost, "/api/v1/projects/"+testProjectID+"/onboarding/runs/"+second.ID+"/retry", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("retry with no failures = %d %s", rec.Code, rec.Body.String())
	}
}
func TestOnboardingExclusiveCollectorRequiresConfirmation(t *testing.T) {
	reg := onboardingTestRegistry()
	// A write-side-effect automatic collector must require confirmation even when
	// the collector itself did not redundantly repeat confirm: true.
	reg.Functions["os.collect"].SideEffect = "write"
	handler, _, engine, _ := onboardingTestServerWithRegistry(t, reg, map[string]capapi.Handler{
		"demo.os.collect":      onboardingGateHandler{id: "os"},
		"demo.service.collect": onboardingGateHandler{id: "service"},
	})
	planRec, planPayload := apiJSON(t, handler, http.MethodGet, "/api/v1/projects/"+testProjectID+"/onboarding/plan", "")
	if planRec.Code != http.StatusOK {
		t.Fatalf("plan: %d %s", planRec.Code, planRec.Body.String())
	}
	requires := false
	for _, raw := range planPayload["tasks"].([]any) {
		if raw.(map[string]any)["requires_confirmation"] == true {
			requires = true
		}
	}
	if !requires {
		t.Fatalf("plan does not mark exclusive collector confirmation: %v", planPayload["tasks"])
	}
	rec, _ := apiJSON(t, handler, http.MethodPost, "/api/v1/projects/"+testProjectID+"/onboarding/runs", "{}")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unconfirmed run status = %d %s", rec.Code, rec.Body.String())
	}
	rec, payload := apiJSON(t, handler, http.MethodPost, "/api/v1/projects/"+testProjectID+"/onboarding/runs", "{\"confirm\":true}")
	if rec.Code != http.StatusAccepted {
		t.Fatalf("confirmed run: %d %s %v", rec.Code, rec.Body.String(), payload)
	}
	var root runtime.Execution
	if err := json.Unmarshal(rec.Body.Bytes(), &root); err != nil {
		t.Fatal(err)
	}
	if final := waitTerminalExecution(t, engine, root.ID); final.Status != runtime.StatusSuccess {
		t.Fatalf("confirmed run = %+v", final)
	}
}
