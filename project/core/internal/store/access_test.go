package store

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"
	"time"

	accessapi "ops-platform/platform/core/api/access"
	"ops-platform/platform/core/internal/runtime"
)

func TestSQLiteAccessConfigPersistsCiphertextRangesAndPlans(t *testing.T) {
	path := filepath.Join(t.TempDir(), "access.db")
	sqlStore, err := NewSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sqlStore.Close() }()
	if err := sqlStore.Migrate(context.Background(), "schema/001_init.sql"); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	now := time.Now().UTC()
	rangeID := accessapi.RangeID("p1", "physical_os", "10.0.0.1/32")
	ranges := []accessapi.Range{{ID: rangeID, ProjectID: "p1", Category: "physical_os", CIDR: "10.0.0.1/32", PrefixLen: 32, AddressCount: 1, Source: accessapi.SourceRef{ID: "system.access.config", ModuleID: "system", ModulePath: []string{"system"}}, CreatedAt: now, UpdatedAt: now}}
	if err := sqlStore.ReplaceRanges(ctx, "p1", ranges); err != nil {
		t.Fatal(err)
	}
	gotRanges, err := sqlStore.ListRanges(ctx, "p1")
	if err != nil || len(gotRanges) != 1 || gotRanges[0].CIDR != "10.0.0.1/32" {
		t.Fatalf("ranges = %+v err=%v", gotRanges, err)
	}
	ciphertext := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32}
	cred := accessapi.Credential{ID: "cred-sqlite", ProjectID: "p1", Name: "os-a", TypeID: "os", PublicFields: map[string]string{"username": "ops"}, Ciphertext: ciphertext, RangeIDs: []string{rangeID}, Source: accessapi.SourceRef{ID: "system.access.config", ModuleID: "system", ModulePath: []string{"system"}}, Origin: accessapi.OriginManual, Reusable: true, Validated: true, CreatedAt: now, UpdatedAt: now}
	if err := sqlStore.UpsertCredential(ctx, cred); err != nil {
		t.Fatal(err)
	}
	got, err := sqlStore.GetCredential(ctx, "p1", "cred-sqlite")
	if err != nil || !bytes.Equal(got.Ciphertext, ciphertext) || got.PublicFields["username"] != "ops" {
		t.Fatalf("credential = %+v err=%v", got, err)
	}
	if _, err := sqlStore.GetCredential(ctx, "p2", "cred-sqlite"); err != accessapi.ErrNotFound {
		t.Fatalf("cross-project get err = %v", err)
	}
	if err := sqlStore.SaveOnboardingPlan(ctx, "run-1", "p1", []byte("{\"tasks\":[]}")); err != nil {
		t.Fatal(err)
	}
	payload, err := sqlStore.GetOnboardingPlan(ctx, "run-1", "p1")
	if err != nil || string(payload) != "{\"tasks\":[]}" {
		t.Fatalf("plan=%q err=%v", payload, err)
	}
	if _, err := sqlStore.GetOnboardingPlan(ctx, "run-1", "p2"); err != accessapi.ErrNotFound {
		t.Fatalf("cross-project plan err = %v", err)
	}
	rows, err := sqlStore.db.Query("SELECT ciphertext FROM access_credential WHERE id = 'cred-sqlite'")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(raw, ciphertext) {
			t.Fatalf("stored ciphertext differs")
		}
	}
}

func TestSQLiteKeepsConcurrentExecutionNodesDistinct(t *testing.T) {
	path := filepath.Join(t.TempDir(), "exec.db")
	sqlStore, err := NewSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sqlStore.Close() }()
	if err := sqlStore.Migrate(context.Background(), "schema/001_init.sql"); err != nil {
		t.Fatal(err)
	}
	engine := runtime.NewEngine(sqlStore)
	first, err := engine.CreateExecution(context.Background(), runtime.CreateOptions{Type: "orchestration", Title: "first"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := engine.CreateExecution(context.Background(), runtime.CreateOptions{Type: "orchestration", Title: "second"})
	if err != nil {
		t.Fatal(err)
	}
	storedFirst, err := sqlStore.GetExecution(context.Background(), first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(storedFirst.Stages) != 1 || storedFirst.Stages[0].ID == second.Stages[0].ID {
		t.Fatalf("first execution stages corrupted: %+v", storedFirst)
	}
	var count int
	if err := sqlStore.db.QueryRow("SELECT COUNT(*) FROM execution_node WHERE layer = 'stage'").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("stage rows = %d, want 2", count)
	}
}
