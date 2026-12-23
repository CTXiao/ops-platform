package store

import (
	"context"
	"testing"
	"time"

	"ops-platform/platform/core/api/storage"
)

func TestTimelineRecordsAssetAndAssociation(t *testing.T) {
	ctx := context.Background()
	memory := NewMemoryStore()
	timeline := NewTimeline(memory, memory)
	now := time.Now().UTC()
	if err := timeline.UpsertObjectType(ctx, storage.ObjectType{Name: "server", DisplayName: "服务器", CreatedAt: now}); err != nil {
		t.Fatalf("UpsertObjectType: %v", err)
	}
	asset := storage.Asset{ObjectType: "server", Name: "r740", IdentityKey: "sn-1", LastExecutionID: "exec-1", CreatedAt: now, UpdatedAt: now}
	if err := timeline.UpsertAsset(ctx, asset); err != nil {
		t.Fatalf("first UpsertAsset: %v", err)
	}
	asset.Name = "r740-renamed"
	asset.LastExecutionID = "exec-2"
	if err := timeline.UpsertAsset(ctx, asset); err != nil {
		t.Fatalf("second UpsertAsset: %v", err)
	}
	assets, err := memory.ListAssets(ctx, "server")
	if err != nil || len(assets) != 1 {
		t.Fatalf("assets = %d, %v", len(assets), err)
	}
	entries, err := memory.ListLogsByObject(ctx, "server", assets[0].ID)
	if err != nil {
		t.Fatalf("ListLogsByObject: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("timeline entries = %d, want 2", len(entries))
	}
	if entries[0].Attrs["change"] != "created" || entries[1].Attrs["change"] != "updated" {
		t.Fatalf("changes = %v, %v", entries[0].Attrs["change"], entries[1].Attrs["change"])
	}
	if entries[1].Attrs["before"] == nil || entries[1].Attrs["after"] == nil {
		t.Fatalf("update snapshot missing: %+v", entries[1].Attrs)
	}

	second := storage.Asset{ObjectType: "server", Name: "r750", IdentityKey: "sn-2", CreatedAt: now, UpdatedAt: now}
	if err := timeline.UpsertAsset(ctx, second); err != nil {
		t.Fatalf("third UpsertAsset: %v", err)
	}
	assets, _ = memory.ListAssets(ctx, "server")
	sourceID, targetID := "", ""
	for _, item := range assets {
		if item.IdentityKey == "sn-1" {
			sourceID = item.ID
		}
		if item.IdentityKey == "sn-2" {
			targetID = item.ID
		}
	}
	if err := timeline.UpsertAssociation(ctx, storage.Association{
		ID: "assoc-1", SourceID: sourceID, TargetID: targetID, Kind: "manages",
		ExecutionID: "exec-3", CreatedAt: now,
	}); err != nil {
		t.Fatalf("UpsertAssociation: %v", err)
	}
	entries, err = memory.ListLogsByObject(ctx, "association", targetID)
	if err != nil || len(entries) != 1 {
		for _, entry := range entries {
			t.Logf("entry object=%q id=%q msg=%q", entry.ObjectID, entry.ID, entry.Message)
		}
		t.Fatalf("association timeline = %d, %v", len(entries), err)
	}
	if entries[0].Message != "association added" {
		t.Fatalf("message = %q", entries[0].Message)
	}
}
