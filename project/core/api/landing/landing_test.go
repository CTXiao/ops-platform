package landing

import (
	"testing"
	"time"
)

func TestDesiredCandidateMatchesDeclaredSignalsOnly(t *testing.T) {
	decls := []MatchDecl{
		{ObjectType: "server", DisplayName: "服务器", ModuleID: "server.bmc", Signals: []string{"bmc", "ipmi"}},
		{ObjectType: "os", DisplayName: "操作系统", ModuleID: "os", Signals: []string{"os", "ssh", "linux"}},
	}
	now := time.Now().UTC()
	evidence := []Evidence{{ID: "ev-1", ProjectID: "p", Address: "10.0.0.1", Signals: []string{"SSH", "linux"}, ObservedAt: now}}
	candidate := DesiredCandidate("p", "10.0.0.1", evidence, decls, now)
	if candidate.Status != CandidateStatus || candidate.ObjectType != "os" || len(candidate.Matches) != 1 || candidate.Matches[0].Score != 2 {
		t.Fatalf("unexpected candidate: %+v", candidate)
	}
	unknown := DesiredCandidate("p", "10.0.0.2", []Evidence{{ID: "ev-2", Address: "10.0.0.2", Signals: []string{"mystery-port-9999"}, ObservedAt: now}}, decls, now)
	if unknown.Status != UnmatchedStatus || len(unknown.Matches) != 0 || unknown.ObjectType != "" {
		t.Fatalf("unknown evidence must stay unmatched: %+v", unknown)
	}
	seed := DesiredCandidate("p", "10.0.0.3", []Evidence{{ID: "ev-3", Address: "10.0.0.3", ObservedAt: now}}, decls, now)
	if seed.Status != UnmatchedStatus {
		t.Fatalf("ip-only seed must be stored as unmatched evidence, got %+v", seed)
	}
}

func TestReconcileKeepsConfirmationAndExpandsWithNewDeclaration(t *testing.T) {
	now := time.Now().UTC()
	base := time.Now().Add(-time.Hour).UTC()
	evidence := map[string][]Evidence{
		"10.0.0.1": {{ID: "ev-1", ProjectID: "p", Address: "10.0.0.1", Signals: []string{"bmc"}, ObservedAt: base}},
		"10.0.0.2": {{ID: "ev-2", ProjectID: "p", Address: "10.0.0.2", Signals: []string{"kafka-9092"}, ObservedAt: base}},
	}
	initialDecls := []MatchDecl{{ObjectType: "server", DisplayName: "服务器", ModuleID: "server.bmc", Signals: []string{"bmc"}}}
	first := []Candidate{
		DesiredCandidate("p", "10.0.0.1", evidence["10.0.0.1"], initialDecls, base),
		DesiredCandidate("p", "10.0.0.2", evidence["10.0.0.2"], initialDecls, base),
	}
	confirmedAt := base.Add(time.Minute)
	first[0].Status = ConfirmedStatus
	first[0].ConfirmedAt = &confirmedAt
	expandedDecls := append(initialDecls, MatchDecl{ObjectType: "kafka", DisplayName: "Kafka 集群", ModuleID: "service.kafka", Signals: []string{"kafka-9092"}})
	// Even if a future rule would score another type higher, a confirmed choice is sticky.
	secondDesired := []Candidate{
		DesiredCandidate("p", "10.0.0.1", append(evidence["10.0.0.1"], Evidence{ID: "ev-3", Address: "10.0.0.1", Signals: []string{"kafka-9092"}, ObservedAt: base}), expandedDecls, now),
		DesiredCandidate("p", "10.0.0.2", evidence["10.0.0.2"], expandedDecls, now),
	}
	merged := Reconcile(first, secondDesired, now)
	if len(merged) != 2 {
		t.Fatalf("merged = %+v", merged)
	}
	if merged[0].Status != ConfirmedStatus || merged[0].ObjectType != "server" || merged[0].ConfirmedAt == nil {
		t.Fatalf("confirmation was overwritten: %+v", merged[0])
	}
	if merged[1].Status != CandidateStatus || merged[1].ObjectType != "kafka" {
		t.Fatalf("new declared type was not matched: %+v", merged[1])
	}
}
