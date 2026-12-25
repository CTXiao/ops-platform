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

type serialTargetHandler struct {
	id      string
	started chan string
	release <-chan struct{}
}

func (h serialTargetHandler) Handle(_ context.Context, _ capapi.Request) (capapi.Result, error) {
	h.started <- h.id
	<-h.release
	return capapi.Result{Summary: "ok " + h.id}, nil
}

func TestWorkflowWriteStepsOnSameTargetAreSerialized(t *testing.T) {
	memory := store.NewMemoryStore()
	seedMemoryProject(t, memory)
	started := make(chan string, 2)
	release := make(chan struct{}, 2)
	engine := runtime.NewEngine(memory)
	engine.SetHandlers(testHandlerMap{
		"demo.a.cap": serialTargetHandler{id: "a", started: started, release: release},
		"demo.b.cap": serialTargetHandler{id: "b", started: started, release: release},
	})
	reg := &registry.Registry{
		Nodes: map[string]*registry.Node{
			"demo": {ID: "demo", Kind: "service", Title: "Demo"},
			"orchestrations/demo/children/write": {ID: "demo.write", Kind: "orchestration", Title: "Write", Workflow: &registry.Workflow{
				SchemaVersion: "1.0", ID: "demo.write", Title: "Write", ActionScope: "onboarding",
				Steps: []registry.WorkflowStep{
					{ID: "a", Title: "A", Function: "demo.a", Inputs: map[string]string{"target": "10.0.0.1"}},
					{ID: "b", Title: "B", Function: "demo.b", Inputs: map[string]string{"target": "10.0.0.1"}},
				},
			}},
		},
		Capabilities: map[string]*registry.Feature{},
		Functions: map[string]*registry.FunctionRef{
			"demo.a": {ID: "demo.a", Title: "A", ModuleID: "demo", SideEffect: "write", Handler: registry.FunctionHandler{Type: "capability", ID: "demo.a.cap"}},
			"demo.b": {ID: "demo.b", Title: "B", ModuleID: "demo", SideEffect: "write", Handler: registry.FunctionHandler{Type: "capability", ID: "demo.b.cap"}},
		},
	}
	handler := NewRouter(engine, reg, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory))
	rec, _ := apiJSON(t, handler, http.MethodPost, "/api/v1/orchestrations/demo.write/runs", "{\"project_id\":\"project-1\",\"input\":{}}")
	if rec.Code != http.StatusAccepted {
		t.Fatalf("start: %d %s", rec.Code, rec.Body.String())
	}
	var root runtime.Execution
	if err := json.Unmarshal(rec.Body.Bytes(), &root); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("first write did not start")
	}
	select {
	case second := <-started:
		t.Fatalf("second write on same target overlapped first: %s", second)
	case <-time.After(120 * time.Millisecond):
	}
	release <- struct{}{}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("second write did not start after first completed")
	}
	release <- struct{}{}
	final := waitTerminalExecution(t, engine, root.ID)
	if final.Status != runtime.StatusSuccess {
		t.Fatalf("root = %+v", final)
	}
}
