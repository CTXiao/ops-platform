package api

import (
	"context"
	"testing"
	"time"

	"ops-platform/platform/core/api/storage"
	"ops-platform/platform/core/internal/store"
)

const testProjectID = "project-1"

// seedTestProject registers one project directly in a storage adapter.
func seedTestProject(t *testing.T, ctx context.Context, objectStore storage.Store) string {
	t.Helper()
	now := time.Now().UTC()
	if err := objectStore.UpsertObjectType(ctx, storage.ObjectType{Name: "project", DisplayName: "项目", CreatedAt: now}); err != nil {
		t.Fatalf("seed project type: %v", err)
	}
	if err := objectStore.UpsertAsset(ctx, storage.Asset{ID: testProjectID, ObjectType: "project", IdentityKey: "P-SEED", Name: "Seed Project", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("seed project: %v", err)
	}
	return testProjectID
}

func seedMemoryProject(t *testing.T, memory *store.MemoryStore) string {
	t.Helper()
	return seedTestProject(t, context.Background(), memory)
}
