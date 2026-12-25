package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

type lookupMap map[string]capapi.Handler

func (m lookupMap) Lookup(id string) (capapi.Handler, bool) { h, ok := m[id]; return h, ok }

type gateHandler struct {
	id      string
	started chan string
	release <-chan struct{}
	err     error
}

func (h gateHandler) Handle(_ context.Context, request capapi.Request) (capapi.Result, error) {
	request.Report(25, "waiting at gate")
	if h.started != nil {
		h.started <- h.id
	}
	if h.release != nil {
		<-h.release
	}
	if h.err != nil {
		return capapi.Result{}, h.err
	}
	return capapi.Result{Output: map[string]any{"id": h.id}, Summary: "ok " + h.id}, nil
}

func TestPlannedExecutionRunsTasksConcurrentlyAndKeepsUniqueIDs(t *testing.T) {
	engine := NewEngine()
	started := make(chan string, 2)
	release := make(chan struct{})
	engine.SetHandlers(lookupMap{"demo.a": gateHandler{id: "a", started: started, release: release}, "demo.b": gateHandler{id: "b", started: started, release: release}})
	created, err := engine.CreatePlannedExecution(context.Background(), CreateOptions{Type: "orchestration", Title: "parallel"}, []PlannedStage{
		{Name: "A", Tasks: []PlannedTask{{Name: "A", CapabilityID: "demo.a"}}},
		{Name: "B", Tasks: []PlannedTask{{Name: "B", CapabilityID: "demo.b"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	second, err := engine.CreateExecution(context.Background(), CreateOptions{Type: "inspection", Title: "second"})
	if err != nil {
		t.Fatal(err)
	}
	if created.Stages[0].ID == second.Stages[0].ID || created.Stages[0].ID == created.Stages[1].ID {
		t.Fatal("execution node ids are not unique")
	}
	var wg sync.WaitGroup
	for index, capabilityID := range []string{"demo.a", "demo.b"} {
		wg.Add(1)
		actionID := created.Stages[index].Tasks[0].Actions[0].ID
		go func(id, action string) {
			defer wg.Done()
			_ = engine.RunAction(context.Background(), ActionRequest{ExecutionID: created.ID, ActionID: action, CapabilityID: id, Input: json.RawMessage(`{}`)})
		}(capabilityID, actionID)
	}
	seen := map[string]bool{}
	for len(seen) < 2 {
		select {
		case id := <-started:
			seen[id] = true
		case <-time.After(time.Second):
			t.Fatalf("tasks not started concurrently: %v", seen)
		}
	}
	close(release)
	wg.Wait()
	root, _ := engine.GetExecution(context.Background(), created.ID)
	if root.Status != StatusSuccess || root.Progress != 100 || len(root.Stages) != 2 {
		t.Fatalf("root = %+v", root)
	}
	for _, stage := range root.Stages {
		if stage.Status != StatusSuccess {
			t.Fatalf("stage = %+v", stage)
		}
	}
}

func TestPlannedExecutionAggregatesPartialFailure(t *testing.T) {
	engine := NewEngine()
	engine.SetHandlers(lookupMap{
		"demo.ok":   gateHandler{id: "ok"},
		"demo.fail": gateHandler{id: "fail", err: errors.New("fixture failure")},
	})
	created, err := engine.CreatePlannedExecution(context.Background(), CreateOptions{Type: "orchestration", Title: "partial"}, []PlannedStage{
		{Name: "OK", Tasks: []PlannedTask{{Name: "OK", CapabilityID: "demo.ok"}}},
		{Name: "FAIL", Tasks: []PlannedTask{{Name: "FAIL", CapabilityID: "demo.fail"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for index, capabilityID := range []string{"demo.ok", "demo.fail"} {
		wg.Add(1)
		go func(id, action string) {
			defer wg.Done()
			_ = engine.RunAction(context.Background(), ActionRequest{ExecutionID: created.ID, ActionID: action, CapabilityID: id})
		}(capabilityID, created.Stages[index].Tasks[0].Actions[0].ID)
	}
	wg.Wait()
	root, _ := engine.GetExecution(context.Background(), created.ID)
	if root.Status != StatusPartial || root.ErrorMessage != "fixture failure" {
		t.Fatalf("root = %+v", root)
	}
	if root.Stages[0].Status != StatusSuccess || root.Stages[1].Status != StatusFailed {
		t.Fatalf("stages = %+v %+v", root.Stages[0], root.Stages[1])
	}
}
