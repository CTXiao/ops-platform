package store

import (
	"context"
	"testing"
	"time"

	"ops-platform/platform/core/internal/runtime"
)

func TestListExecutionsNewestFirst(t *testing.T) {
	ctx := context.Background()
	memory := NewMemoryStore()
	old := time.Now().UTC().Add(-time.Hour)
	for _, execution := range []*runtime.Execution{
		{ID: "exec-old", NodeType: "execution", Status: runtime.StatusSuccess, CreatedAt: old},
		{ID: "exec-new", NodeType: "execution", Status: runtime.StatusSuccess, CreatedAt: time.Now().UTC()},
	} {
		if err := memory.SaveExecution(ctx, execution); err != nil {
			t.Fatalf("SaveExecution: %v", err)
		}
	}
	items, err := memory.ListExecutions(ctx, 1)
	if err != nil {
		t.Fatalf("ListExecutions: %v", err)
	}
	if len(items) != 1 || items[0].ID != "exec-new" {
		t.Fatalf("items = %+v", items)
	}
}
