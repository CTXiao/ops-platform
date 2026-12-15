package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"ops-platform/platform/core-backend/internal/task"
)

func TestSQLiteRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	sqlStore, err := NewSQLite(path)
	if err != nil {
		t.Fatalf("NewSQLite: %v", err)
	}
	defer func() { _ = sqlStore.Close() }()
	if err := sqlStore.Migrate(context.Background(), "../../../core-db/schema/001_init.sql"); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	now := time.Now().UTC()
	value := &task.Task{
		ID:        "task-test",
		Type:      "inspection",
		Title:     "test",
		Status:    task.StatusPending,
		CreatedAt: now,
		Nodes: []*task.Node{
			{
				ID:     "default",
				Title:  "default",
				Status: task.StatusPending,
				Steps: []*task.Step{
					{ID: "prepare", Title: "prepare", Status: task.StatusPending},
				},
			},
		},
	}
	if err := sqlStore.SaveTask(context.Background(), value); err != nil {
		t.Fatalf("SaveTask: %v", err)
	}
	got, err := sqlStore.GetTask(context.Background(), value.ID)
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	if got.ID != value.ID || len(got.Nodes) != 1 || len(got.Nodes[0].Steps) != 1 {
		t.Fatalf("round trip mismatch: %+v", got)
	}
}
