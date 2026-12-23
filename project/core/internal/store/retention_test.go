package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"ops-platform/platform/core/internal/runtime"
)

func TestPrunableArtifactsKeepFailures(t *testing.T) {
	ctx := context.Background()
	sqlStore, err := NewSQLite(filepath.Join(t.TempDir(), "retention.db"))
	if err != nil {
		t.Fatalf("NewSQLite: %v", err)
	}
	defer func() { _ = sqlStore.Close() }()
	if err := sqlStore.Migrate(ctx, "schema/001_init.sql"); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	old := time.Now().UTC().Add(-48 * time.Hour)
	for _, execution := range []*runtime.Execution{
		{ID: "exec-ok", NodeType: "execution", Status: runtime.StatusSuccess, CreatedAt: old},
		{ID: "exec-bad", NodeType: "execution", Status: runtime.StatusFailed, CreatedAt: old},
	} {
		if err := sqlStore.SaveExecution(ctx, execution); err != nil {
			t.Fatalf("SaveExecution %s: %v", execution.ID, err)
		}
	}
	for id, executionID := range map[string]string{"a-ok": "exec-ok", "a-bad": "exec-bad"} {
		if err := sqlStore.SaveArtifact(ctx, Artifact{ID: id, ExecutionID: executionID, Kind: "raw", Path: "/tmp/" + id, CreatedAt: old}); err != nil {
			t.Fatalf("SaveArtifact %s: %v", id, err)
		}
	}
	prunable, err := sqlStore.ListPrunableArtifacts(ctx, time.Now().UTC().Add(-24*time.Hour))
	if err != nil {
		t.Fatalf("ListPrunableArtifacts: %v", err)
	}
	if len(prunable) != 1 || prunable[0].ID != "a-ok" {
		t.Fatalf("prunable = %+v", prunable)
	}
	if err := sqlStore.DeleteArtifact(ctx, "a-ok"); err != nil {
		t.Fatalf("DeleteArtifact: %v", err)
	}
	if _, err := sqlStore.GetArtifact(ctx, "a-ok"); err == nil {
		t.Fatal("deleted artifact still present")
	}
	if _, err := sqlStore.GetArtifact(ctx, "a-bad"); err != nil {
		t.Fatalf("failed artifact must stay: %v", err)
	}
}
