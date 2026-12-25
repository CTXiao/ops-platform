package runtime

import (
	"context"
	"errors"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

type waitCancelHandler struct{ started chan struct{} }

func (h waitCancelHandler) Handle(ctx context.Context, _ capapi.Request) (capapi.Result, error) {
	if h.started != nil {
		close(h.started)
	}
	<-ctx.Done()
	return capapi.Result{}, ctx.Err()
}

func TestCancelExecutionStopsActiveHandlerAndSettlesRoot(t *testing.T) {
	engine := NewEngine()
	started := make(chan struct{})
	engine.SetHandlers(lookupMap{"demo.wait": waitCancelHandler{started: started}})
	created, err := engine.CreateExecution(context.Background(), CreateOptions{Type: "orchestration", Title: "cancel"})
	if err != nil {
		t.Fatal(err)
	}
	actionID := created.Stages[0].Tasks[0].Actions[0].ID
	done := make(chan error, 1)
	go func() {
		done <- engine.RunAction(context.Background(), ActionRequest{ExecutionID: created.ID, ActionID: actionID, CapabilityID: "demo.wait"})
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("handler did not start")
	}
	cancelled, err := engine.CancelExecution(context.Background(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cancelled.Status != StatusCancelled {
		t.Fatalf("cancel snapshot = %+v", cancelled)
	}
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("run error = %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("handler was not cancelled")
	}
	root, _ := engine.GetExecution(context.Background(), created.ID)
	if root.Status != StatusCancelled || root.Stages[0].Tasks[0].Actions[0].Status != StatusCancelled {
		t.Fatalf("root = %+v", root)
	}
}

func TestActionTimeoutMapsToTimeoutStatus(t *testing.T) {
	engine := NewEngine()
	engine.SetHandlers(lookupMap{"demo.wait": waitCancelHandler{}})
	created, err := engine.CreateExecution(context.Background(), CreateOptions{Type: "orchestration", Title: "timeout"})
	if err != nil {
		t.Fatal(err)
	}
	actionID := created.Stages[0].Tasks[0].Actions[0].ID
	err = engine.RunAction(context.Background(), ActionRequest{ExecutionID: created.ID, ActionID: actionID, CapabilityID: "demo.wait", Timeout: 30 * time.Millisecond})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("run error = %v", err)
	}
	root, _ := engine.GetExecution(context.Background(), created.ID)
	if root.Status != StatusTimeout || root.Stages[0].Tasks[0].Actions[0].Status != StatusTimeout {
		t.Fatalf("root = %+v", root)
	}
}

func TestDependencyFailureAndSkippedActionAggregatesFailed(t *testing.T) {
	engine := NewEngine()
	engine.SetHandlers(lookupMap{"demo.fail": gateHandler{id: "fail", err: errors.New("upstream failed")}})
	created, err := engine.CreatePlannedExecution(context.Background(), CreateOptions{Type: "orchestration", Title: "chain"}, []PlannedStage{
		{Name: "A", Tasks: []PlannedTask{{Name: "A", CapabilityID: "demo.fail"}}},
		{Name: "B", Tasks: []PlannedTask{{Name: "B", CapabilityID: "demo.fail"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	firstAction := created.Stages[0].Tasks[0].Actions[0].ID
	if err := engine.RunAction(context.Background(), ActionRequest{ExecutionID: created.ID, ActionID: firstAction, CapabilityID: "demo.fail"}); err == nil {
		t.Fatal("expected upstream failure")
	}
	if err := engine.SettleAction(context.Background(), created.ID, created.Stages[1].Tasks[0].Actions[0].ID, StatusSkipped, "dependency A failed"); err != nil {
		t.Fatal(err)
	}
	root, _ := engine.GetExecution(context.Background(), created.ID)
	if root.Status != StatusFailed || root.OutputSummary != "0/2 actions succeeded" {
		t.Fatalf("dependency failure aggregate = %+v", root)
	}
}
