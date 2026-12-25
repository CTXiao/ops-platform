package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"ops-platform/platform/core/api/storage"
)

func seedObject(t *testing.T, ctx context.Context, objectStore storage.Store) {
	t.Helper()
	now := time.Now().UTC()
	if err := objectStore.UpsertObjectType(ctx, storage.ObjectType{Name: "network_device", DisplayName: "网络设备", ModuleID: "net", Source: "builtin", CreatedAt: now}); err != nil {
		t.Fatalf("UpsertObjectType: %v", err)
	}
	if err := objectStore.UpsertAsset(ctx, storage.Asset{ID: "a1", ObjectType: "network_device", Name: "sw1", IP: "10.0.0.1", Labels: map[string]string{"site": "a"}, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("UpsertAsset a1: %v", err)
	}
	if err := objectStore.UpsertAsset(ctx, storage.Asset{ID: "a2", ObjectType: "network_device", Name: "sw2", IP: "10.0.0.2", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("UpsertAsset a2: %v", err)
	}
	if err := objectStore.UpsertAssociation(ctx, storage.Association{ID: "r1", SourceID: "a1", TargetID: "a2", Kind: "connects_to", Evidence: map[string]any{"port": 22}, ExecutionID: "exec-1", CreatedAt: now}); err != nil {
		t.Fatalf("UpsertAssociation: %v", err)
	}
}

func TestMemoryObjectModel(t *testing.T) {
	ctx := context.Background()
	memory := NewMemoryStore()
	seedObject(t, ctx, memory)
	asset, err := memory.GetAsset(ctx, "a1")
	if err != nil {
		t.Fatalf("GetAsset: %v", err)
	}
	if asset.Labels["site"] != "a" || asset.ObjectType != "network_device" {
		t.Fatalf("unexpected asset: %+v", asset)
	}
	assets, err := memory.ListAssets(ctx, "network_device")
	if err != nil || len(assets) != 2 {
		t.Fatalf("ListAssets = %d, %v", len(assets), err)
	}
	associations, err := memory.ListAssociations(ctx, "a1")
	if err != nil || len(associations) != 1 {
		t.Fatalf("ListAssociations = %d, %v", len(associations), err)
	}
	if err := memory.UpsertAssociation(ctx, storage.Association{ID: "r2", SourceID: "a1", TargetID: "a2", Kind: "connects_to", ExecutionID: "exec-1"}); err == nil {
		t.Fatal("duplicate association must fail")
	}
	if err := memory.UpsertAssociation(ctx, storage.Association{ID: "r3", SourceID: "a1", TargetID: "a2", Kind: "no_audit"}); err == nil {
		t.Fatal("association without execution_id/audit_id must fail")
	}
	if err := memory.UpsertAssociation(ctx, storage.Association{ID: "r4", SourceID: "a1", TargetID: "a2", Kind: "audit_only", AuditID: "audit-1"}); err != nil {
		t.Fatalf("audit-only association: %v", err)
	}
	if err := memory.DeleteAsset(ctx, "a1"); err != nil {
		t.Fatalf("DeleteAsset: %v", err)
	}
	if associations, err := memory.ListAssociations(ctx, ""); err != nil || len(associations) != 0 {
		t.Fatalf("associations after delete = %d, %v", len(associations), err)
	}
	if err := memory.DeleteObjectType(ctx, "network_device"); err == nil {
		t.Fatal("object type in use must fail")
	}
	if err := memory.DeleteAsset(ctx, "a2"); err != nil {
		t.Fatalf("DeleteAsset a2: %v", err)
	}
	if err := memory.DeleteObjectType(ctx, "network_device"); err != nil {
		t.Fatalf("DeleteObjectType: %v", err)
	}
	if _, err := memory.GetObjectType(ctx, "network_device"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestSQLiteObjectModel(t *testing.T) {
	ctx := context.Background()
	sqlStore, err := NewSQLite(filepath.Join(t.TempDir(), "objects.db"))
	if err != nil {
		t.Fatalf("NewSQLite: %v", err)
	}
	defer func() { _ = sqlStore.Close() }()
	if err := sqlStore.Migrate(ctx, "schema/001_init.sql"); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	seedObject(t, ctx, sqlStore)
	asset, err := sqlStore.GetAsset(ctx, "a1")
	if err != nil {
		t.Fatalf("GetAsset: %v", err)
	}
	if asset.Labels["site"] != "a" || asset.IP != "10.0.0.1" {
		t.Fatalf("unexpected asset: %+v", asset)
	}
	associations, err := sqlStore.ListAssociations(ctx, "a1")
	if err != nil || len(associations) != 1 {
		t.Fatalf("ListAssociations = %d, %v", len(associations), err)
	}
	if associations[0].Evidence["port"].(float64) != 22 {
		t.Fatalf("evidence not round-tripped: %+v", associations[0].Evidence)
	}
	if err := sqlStore.UpsertAssociation(ctx, storage.Association{ID: "r2", SourceID: "a1", TargetID: "a2", Kind: "connects_to", ExecutionID: "exec-1"}); err == nil {
		t.Fatal("duplicate association must fail")
	}
	if err := sqlStore.UpsertAssociation(ctx, storage.Association{ID: "r3", SourceID: "a1", TargetID: "a2", Kind: "no_audit"}); err == nil {
		t.Fatal("association without execution_id/audit_id must fail")
	}
	if err := sqlStore.UpsertAssociation(ctx, storage.Association{ID: "r4", SourceID: "a1", TargetID: "a2", Kind: "audit_only", AuditID: "audit-1"}); err != nil {
		t.Fatalf("audit-only association: %v", err)
	}
	if _, err := sqlStore.db.Exec(`INSERT INTO association (id, source_id, target_id, kind, created_at) VALUES (?, ?, ?, ?, ?)`, "r-bad", "a1", "a2", "bad", time.Now().UTC().Format(time.RFC3339Nano)); err == nil {
		t.Fatal("schema must reject association without audit anchor")
	}
	if err := sqlStore.UpsertAsset(ctx, storage.Asset{ID: "bad", ObjectType: "missing", Name: "bad", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}); err == nil {
		t.Fatal("unknown object type must fail FK")
	}
	if err := sqlStore.DeleteAsset(ctx, "a1"); err != nil {
		t.Fatalf("DeleteAsset: %v", err)
	}
	if associations, err := sqlStore.ListAssociations(ctx, ""); err != nil || len(associations) != 0 {
		t.Fatalf("associations after delete = %d, %v", len(associations), err)
	}
	if err := sqlStore.DeleteObjectType(ctx, "network_device"); err == nil {
		t.Fatal("object type in use must fail")
	}
	if err := sqlStore.DeleteAsset(ctx, "a2"); err != nil {
		t.Fatalf("DeleteAsset a2: %v", err)
	}
	if err := sqlStore.DeleteObjectType(ctx, "network_device"); err != nil {
		t.Fatalf("DeleteObjectType: %v", err)
	}
	if _, err := sqlStore.GetAsset(ctx, "a1"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestUpsertAssetIdentityIsIdempotent(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name string
		open func(t *testing.T) storage.Store
	}{
		{"memory", func(t *testing.T) storage.Store { return NewMemoryStore() }},
		{"sqlite", func(t *testing.T) storage.Store {
			sqlStore, err := NewSQLite(filepath.Join(t.TempDir(), "identity.db"))
			if err != nil {
				t.Fatalf("NewSQLite: %v", err)
			}
			t.Cleanup(func() { _ = sqlStore.Close() })
			if err := sqlStore.Migrate(ctx, "schema/001_init.sql"); err != nil {
				t.Fatalf("Migrate: %v", err)
			}
			return sqlStore
		}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			objectStore := testCase.open(t)
			now := time.Now().UTC()
			if err := objectStore.UpsertObjectType(ctx, storage.ObjectType{Name: "server", DisplayName: "服务器", ModuleID: "server.bmc", Source: "module", CreatedAt: now}); err != nil {
				t.Fatalf("UpsertObjectType: %v", err)
			}
			first := storage.Asset{
				ObjectType: "server", Name: "r740", IdentityKey: "SN-1",
				LastExecutionID: "exec-1", LastSeenAt: now, CreatedAt: now, UpdatedAt: now,
			}
			if err := objectStore.UpsertAsset(ctx, first); err != nil {
				t.Fatalf("first upsert: %v", err)
			}
			assets, err := objectStore.ListAssets(ctx, "server")
			if err != nil || len(assets) != 1 {
				t.Fatalf("ListAssets = %d, %v", len(assets), err)
			}
			firstID := assets[0].ID
			if firstID == "" {
				t.Fatal("store did not derive an id from identity")
			}
			second := first
			second.Name = "r740-renamed"
			second.LastExecutionID = "exec-2"
			second.UpdatedAt = now.Add(time.Minute)
			if err := objectStore.UpsertAsset(ctx, second); err != nil {
				t.Fatalf("second upsert: %v", err)
			}
			assets, err = objectStore.ListAssets(ctx, "server")
			if err != nil || len(assets) != 1 {
				t.Fatalf("after second upsert = %d, %v", len(assets), err)
			}
			if assets[0].ID != firstID || assets[0].Name != "r740-renamed" || assets[0].LastExecutionID != "exec-2" {
				t.Fatalf("identity upsert did not update in place: %+v", assets[0])
			}
			if err := objectStore.UpsertAsset(ctx, storage.Asset{ObjectType: "server", Name: "no-identity"}); err == nil {
				t.Fatal("asset without id or identity must be rejected")
			}
		})
	}
}
func TestUpsertAssetIdentityScopedByProject(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name string
		open func(t *testing.T) storage.Store
	}{
		{"memory", func(t *testing.T) storage.Store { return NewMemoryStore() }},
		{"sqlite", func(t *testing.T) storage.Store {
			sqlStore, err := NewSQLite(filepath.Join(t.TempDir(), "project-identity.db"))
			if err != nil {
				t.Fatalf("NewSQLite: %v", err)
			}
			t.Cleanup(func() { _ = sqlStore.Close() })
			if err := sqlStore.Migrate(ctx, "schema/001_init.sql"); err != nil {
				t.Fatalf("Migrate: %v", err)
			}
			return sqlStore
		}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			objectStore := testCase.open(t)
			now := time.Now().UTC()
			if err := objectStore.UpsertObjectType(ctx, storage.ObjectType{Name: "server", DisplayName: "服务器", CreatedAt: now}); err != nil {
				t.Fatalf("type: %v", err)
			}
			for _, projectID := range []string{"project-a", "project-b"} {
				if err := objectStore.UpsertAsset(ctx, storage.Asset{ProjectID: projectID, ObjectType: "server", IdentityKey: "SN-1", Name: "server-" + projectID, CreatedAt: now, UpdatedAt: now}); err != nil {
					t.Fatalf("upsert %s: %v", projectID, err)
				}
			}
			assets, err := objectStore.ListAssets(ctx, "server")
			if err != nil || len(assets) != 2 {
				t.Fatalf("assets = %+v, %v", assets, err)
			}
			byProject := map[string]storage.Asset{}
			for _, asset := range assets {
				byProject[asset.ProjectID] = asset
			}
			if byProject["project-a"].ID == "" || byProject["project-b"].ID == "" || byProject["project-a"].ID == byProject["project-b"].ID {
				t.Fatalf("identity collided across projects: %+v", assets)
			}
			if err := objectStore.UpsertAsset(ctx, storage.Asset{ProjectID: "project-b", ObjectType: "server", IdentityKey: "SN-1", Name: "updated-b", CreatedAt: now, UpdatedAt: now}); err != nil {
				t.Fatalf("update b: %v", err)
			}
			assets, _ = objectStore.ListAssets(ctx, "server")
			if len(assets) != 2 {
				t.Fatalf("update cross-project identity duplicated rows: %+v", assets)
			}
			for _, asset := range assets {
				if asset.ProjectID == "project-a" && asset.Name != "server-project-a" {
					t.Fatalf("project A was overwritten: %+v", asset)
				}
				if asset.ProjectID == "project-b" && asset.Name != "updated-b" {
					t.Fatalf("project B was not updated: %+v", asset)
				}
			}
		})
	}
}
