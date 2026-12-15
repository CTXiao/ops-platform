package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"ops-platform/platform/core/runtime"
)

func TestSQLiteRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	sqlStore, err := NewSQLite(path)
	if err != nil {
		t.Fatalf("NewSQLite: %v", err)
	}
	defer func() { _ = sqlStore.Close() }()
	if err := sqlStore.Migrate(context.Background(), "schema/001_init.sql"); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	now := time.Now().UTC()
	value := &runtime.Task{
		ID:        "task-test",
		Type:      "inspection",
		Title:     "test",
		Status:    runtime.StatusPending,
		CreatedAt: now,
		Nodes: []*runtime.Node{
			{
				ID:     "default",
				Title:  "default",
				Status: runtime.StatusPending,
				Steps: []*runtime.Step{
					{ID: "prepare", Title: "prepare", Status: runtime.StatusPending},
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
