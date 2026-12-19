package runtime

import (
	"context"
	"testing"
	"time"
)

func TestCreateGetAndPublish(t *testing.T) {
	engine := NewEngine()
	created, err := engine.Create(context.Background(), "inspection", "demo")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID == "" || created.Status != StatusPending {
		t.Fatalf("unexpected task: %+v", created)
	}
	if got, ok := engine.Get(context.Background(), created.ID); !ok || got.ID != created.ID {
		t.Fatalf("Get(%q) = %+v, %v", created.ID, got, ok)
	}

	events, cancel, err := engine.Subscribe(created.ID)
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	defer cancel()

	engine.Publish(Event{TaskID: created.ID, Status: StatusRunning, Message: "started", At: time.Now().UTC()})
	select {
	case event := <-events:
		if event.Status != StatusRunning {
			t.Fatalf("event status = %s", event.Status)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for event")
	}
}
