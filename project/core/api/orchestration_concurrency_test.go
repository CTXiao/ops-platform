package api

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
	"ops-platform/platform/core/internal/store"
)

func TestOrchestrationRunsConcurrentlyAcrossBranchesAndSubmissions(t *testing.T) {
	memory := store.NewMemoryStore()
	seedMemoryProject(t, memory)
	started := make(chan string, 8)
	release := make(chan struct{})
	engine := runtime.NewEngine(memory)
	engine.SetHandlers(testHandlerMap{
		"demo.a.cap": onboardingGateHandler{id: "a", started: started, release: release},
		"demo.b.cap": onboardingGateHandler{id: "b", started: started, release: release},
	})
	reg := &registry.Registry{
		Nodes: map[string]*registry.Node{
			"demo": {ID: "demo", Kind: "service", Title: "Demo"},
			"orchestrations/demo/children/dual": {ID: "demo.dual", Kind: "orchestration", Title: "Dual", Workflow: &registry.Workflow{
				SchemaVersion: "1.0", ID: "demo.dual", Title: "Dual", ActionScope: "onboarding", Inputs: []registry.WorkflowInput{},
				Steps: []registry.WorkflowStep{
					{ID: "a", Title: "A", Function: "demo.a"},
					{ID: "b", Title: "B", Function: "demo.b"},
				},
			}},
		},
		Capabilities: map[string]*registry.Feature{},
		Functions: map[string]*registry.FunctionRef{
			"demo.a": {ID: "demo.a", Title: "A", ModuleID: "demo", Handler: registry.FunctionHandler{Type: "capability", ID: "demo.a.cap"}},
			"demo.b": {ID: "demo.b", Title: "B", ModuleID: "demo", Handler: registry.FunctionHandler{Type: "capability", ID: "demo.b.cap"}},
		},
	}
	handler := NewRouter(engine, reg, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory))
	start := func() runtime.Execution {
		rec, _ := apiJSON(t, handler, http.MethodPost, "/api/v1/orchestrations/demo.dual/runs", `{"project_id":"project-1","input":{}}`)
		if rec.Code != http.StatusAccepted {
			t.Fatalf("start: %d %s", rec.Code, rec.Body.String())
		}
		var root runtime.Execution
		if err := json.Unmarshal(rec.Body.Bytes(), &root); err != nil {
			t.Fatal(err)
		}
		return root
	}
	first := start()
	for i := 0; i < 2; i++ {
		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatalf("branches did not overlap; got %d", i)
		}
	}
	second := start()
	for i := 0; i < 2; i++ {
		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatalf("submissions did not overlap; got %d", i)
		}
	}
	close(release)
	for _, id := range []string{first.ID, second.ID} {
		root := waitTerminalExecution(t, engine, id)
		if root.Status != runtime.StatusSuccess || len(root.Stages) != 2 {
			t.Fatalf("root = %+v", root)
		}
	}
	_ = context.Background()
	var _ capapi.Handler = onboardingGateHandler{}
}
