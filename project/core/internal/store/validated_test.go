package store

import (
	"context"
	"strings"
	"testing"
	"time"

	"ops-platform/platform/core/api/storage"
)

func TestValidatedStoreRejectsUndeclaredAssociation(t *testing.T) {
	ctx := context.Background()
	memory := NewMemoryStore()
	now := time.Now().UTC()
	if err := memory.UpsertObjectType(ctx, storage.ObjectType{Name: "server", DisplayName: "服务器", CreatedAt: now}); err != nil {
		t.Fatalf("UpsertObjectType: %v", err)
	}
	seed := func(id string) {
		if err := memory.UpsertAsset(ctx, storage.Asset{ID: id, ObjectType: "server", Name: id, CreatedAt: now, UpdatedAt: now}); err != nil {
			t.Fatalf("UpsertAsset %s: %v", id, err)
		}
	}
	seed("a")
	seed("b")
	wrapped := NewValidated(memory, []Edge{{SourceType: "server", TargetType: "server", Semantics: "runs_on", Scenario: "server-os", Order: 1}})

	err := wrapped.UpsertAssociation(ctx, storage.Association{ID: "r1", SourceID: "a", TargetID: "b", Kind: "manages", ExecutionID: "exec-1", CreatedAt: now})
	if err == nil || !strings.Contains(err.Error(), "not declared") {
		t.Fatalf("undeclared association err = %v", err)
	}

	if err := wrapped.UpsertAssociation(ctx, storage.Association{ID: "r2", SourceID: "a", TargetID: "b", Kind: "runs_on", ExecutionID: "exec-1", CreatedAt: now}); err != nil {
		t.Fatalf("declared association: %v", err)
	}
	stored, err := memory.GetAssociation(ctx, "r2")
	if err != nil {
		t.Fatalf("GetAssociation: %v", err)
	}
	if stored.Evidence["scenario"] != "server-os" || stored.Evidence["order"] != 1 {
		t.Fatalf("evidence = %+v", stored.Evidence)
	}
}
