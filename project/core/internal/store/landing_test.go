package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"ops-platform/platform/core/api/landing"
)

func TestSQLiteLandingEvidenceAndCandidateRoundTrip(t *testing.T) {
	ctx := context.Background()
	store, err := NewSQLite(filepath.Join(t.TempDir(), "landing.db"))
	if err != nil {
		t.Fatalf("new sqlite: %v", err)
	}
	defer store.Close()
	if err := store.Migrate(ctx, filepath.Join("schema", "001_init.sql")); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	evidence := landing.Evidence{ID: "ev-1", ProjectID: "p1", Address: "10.0.0.1", Source: "seed", Signals: []string{"bmc"}, Facts: map[string]any{"port": float64(443)}, ObservedAt: now, CreatedAt: now}
	if err := store.AddEvidence(ctx, evidence); err != nil {
		t.Fatalf("add evidence: %v", err)
	}
	items, err := store.ListEvidence(ctx, "p1")
	if err != nil || len(items) != 1 || items[0].Address != "10.0.0.1" || len(items[0].Signals) != 1 || items[0].Facts["port"] != float64(443) {
		t.Fatalf("evidence round trip = %+v, %v", items, err)
	}
	confirmedAt := now.Add(time.Minute)
	candidate := landing.Candidate{ID: "cand-1", ProjectID: "p1", Address: "10.0.0.1", Status: landing.ConfirmedStatus, ObjectType: "server", Title: "服务器",
		Matches: []landing.Match{{ObjectType: "server", DisplayName: "服务器", MatchedSignals: []string{"bmc"}, Score: 1}}, Signals: []string{"bmc"}, EvidenceIDs: []string{"ev-1"}, EvidenceCount: 1,
		FirstObservedAt: now, LastObservedAt: now, ConfirmedAt: &confirmedAt, UpdatedAt: now}
	if err := store.UpsertCandidate(ctx, candidate); err != nil {
		t.Fatalf("upsert candidate: %v", err)
	}
	list, err := store.ListCandidates(ctx, "p1")
	if err != nil || len(list) != 1 {
		t.Fatalf("list candidates = %+v, %v", list, err)
	}
	got := list[0]
	if got.Status != landing.ConfirmedStatus || got.ObjectType != "server" || got.ConfirmedAt == nil || len(got.Matches) != 1 || len(got.EvidenceIDs) != 1 {
		t.Fatalf("candidate round trip = %+v", got)
	}
	// Upsert must update in place and never duplicate the (project,address) candidate.
	candidate.Status = landing.RejectedStatus
	if err := store.UpsertCandidate(ctx, candidate); err != nil {
		t.Fatalf("update candidate: %v", err)
	}
	if _, err := store.GetCandidate(ctx, "cand-1"); err != nil {
		t.Fatalf("get candidate: %v", err)
	}
	list, _ = store.ListCandidates(ctx, "p1")
	if len(list) != 1 || list[0].Status != landing.RejectedStatus {
		t.Fatalf("candidate not updated: %+v", list)
	}
}
