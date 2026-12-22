package runtime

import (
	"context"
	"testing"
	"time"
)

func TestCreateExecutionBuildsFourLayers(t *testing.T) {
	engine := NewEngine()
	created, err := engine.CreateExecution(context.Background(), CreateOptions{
		Type: "inspection", Title: "demo", Operator: "alice", TargetObject: "server-1",
	})
	if err != nil {
		t.Fatalf("CreateExecution: %v", err)
	}
	if created.ID == "" || created.Status != StatusPending {
		t.Fatalf("unexpected execution: %+v", created)
	}
	if len(created.Stages) != 1 || len(created.Stages[0].Tasks) != 1 || len(created.Stages[0].Tasks[0].Actions) != 1 {
		t.Fatalf("want execution/stage/task/action, got %+v", created)
	}
	if got, ok := engine.GetExecution(context.Background(), created.ID); !ok || got.ID != created.ID {
		t.Fatalf("GetExecution(%q) = %+v, %v", created.ID, got, ok)
	}
}

func TestSubscribePublishesExecutionEvent(t *testing.T) {
	engine := NewEngine()
	created, err := engine.CreateExecution(context.Background(), CreateOptions{Type: "inspection", Title: "demo"})
	if err != nil {
		t.Fatalf("CreateExecution: %v", err)
	}
	events, cancel, err := engine.Subscribe(created.ID)
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	defer cancel()

	event := Event{
		ExecutionID: created.ID, StageID: "stage-1", TaskID: "task-1", ActionID: "action-1",
		NodeType: "action", Status: StatusRunning, Progress: 50, Message: "running",
		RetryCount: 1, AuditID: "audit-1", At: time.Now().UTC(),
	}
	engine.Publish(event)
	select {
	case got := <-events:
		if got.ExecutionID != created.ID || got.ActionID != "action-1" || got.Status != StatusRunning || got.Progress != 50 {
			t.Fatalf("unexpected event: %+v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for event")
	}
}

func TestStatusTerminal(t *testing.T) {
	for _, status := range []Status{StatusSuccess, StatusFailed, StatusTimeout, StatusSkipped, StatusPartial, StatusCancelled} {
		if !status.Terminal() {
			t.Fatalf("%s should be terminal", status)
		}
	}
	for _, status := range []Status{StatusPending, StatusRunning, StatusRetrying, StatusWaitingConfirmation} {
		if status.Terminal() {
			t.Fatalf("%s should not be terminal", status)
		}
	}
}
