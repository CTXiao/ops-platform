// Package landing defines project-landing evidence, candidates, matching and persistence contracts.
package landing

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sort"
	"strings"
	"time"
)

// ErrNotFound is returned when a candidate does not exist.
var ErrNotFound = errors.New("landing: not found")

// Candidate status values.
const (
	CandidateStatus = "candidate"
	UnmatchedStatus = "unmatched"
	ConfirmedStatus = "confirmed"
	RejectedStatus  = "rejected"
)

// Evidence is one observation recorded for a project. Signals are normalized tags
// produced by collection/analysis; Facts keep the raw structured observation.
type Evidence struct {
	ID         string         `json:"id"`
	ProjectID  string         `json:"project_id"`
	Address    string         `json:"address"`
	Source     string         `json:"source"`
	Signals    []string       `json:"signals"`
	Facts      map[string]any `json:"facts,omitempty"`
	ObservedAt time.Time      `json:"observed_at"`
	CreatedAt  time.Time      `json:"created_at"`
}

// Match is one declared object type matched by evidence signals.
type Match struct {
	ObjectType     string   `json:"object_type"`
	DisplayName    string   `json:"display_name"`
	ModuleID       string   `json:"module_id"`
	MatchedSignals []string `json:"matched_signals"`
	Score          int      `json:"score"`
}

// Candidate is the per-address landing candidate. Confirmation is sticky across rematches.
type Candidate struct {
	ID              string     `json:"id"`
	ProjectID       string     `json:"project_id"`
	Address         string     `json:"address"`
	Status          string     `json:"status"`
	ObjectType      string     `json:"object_type,omitempty"`
	Title           string     `json:"title,omitempty"`
	Matches         []Match    `json:"matches"`
	Signals         []string   `json:"signals"`
	EvidenceIDs     []string   `json:"evidence_ids"`
	EvidenceCount   int        `json:"evidence_count"`
	FirstObservedAt time.Time  `json:"first_observed_at"`
	LastObservedAt  time.Time  `json:"last_observed_at"`
	ConfirmedAt     *time.Time `json:"confirmed_at,omitempty"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// MatchDecl is the build-validated match declaration projected from one enabled object type.
type MatchDecl struct {
	ObjectType  string
	DisplayName string
	ModuleID    string
	Signals     []string
}

// Repository persists landing evidence and candidates. SQLiteStore and MemoryStore implement it.
type Repository interface {
	AddEvidence(ctx context.Context, value Evidence) error
	ListEvidence(ctx context.Context, projectID string) ([]Evidence, error)
	ListCandidates(ctx context.Context, projectID string) ([]Candidate, error)
	GetCandidate(ctx context.Context, id string) (*Candidate, error)
	UpsertCandidate(ctx context.Context, value Candidate) error
}

// NormalizeSignals trims, lowercases, removes blanks and de-duplicates while preserving order.
func NormalizeSignals(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		for _, part := range strings.FieldsFunc(strings.ToLower(strings.TrimSpace(value)), func(r rune) bool {
			return r == ',' || r == ';' || r == ' ' || r == '\t' || r == '\n'
		}) {
			part = strings.TrimSpace(part)
			if part == "" || seen[part] {
				continue
			}
			seen[part] = true
			out = append(out, part)
		}
	}
	return out
}

// CandidateID derives a stable id from project and normalized address.
func CandidateID(projectID, address string) string {
	sum := sha256.Sum256([]byte("landing|" + projectID + "|" + normalizeAddress(address)))
	return "cand-" + hex.EncodeToString(sum[:8])
}

func normalizeAddress(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

// Matches returns all declared object types sharing at least one signal with the evidence.
func Matches(signals []string, decls []MatchDecl) []Match {
	evidence := map[string]bool{}
	for _, signal := range NormalizeSignals(signals) {
		evidence[signal] = true
	}
	out := make([]Match, 0)
	for _, decl := range decls {
		if strings.TrimSpace(decl.ObjectType) == "" {
			continue
		}
		matched := make([]string, 0)
		for _, signal := range NormalizeSignals(decl.Signals) {
			if evidence[signal] {
				matched = append(matched, signal)
			}
		}
		if len(matched) == 0 {
			continue
		}
		sort.Strings(matched)
		out = append(out, Match{ObjectType: decl.ObjectType, DisplayName: decl.DisplayName, ModuleID: decl.ModuleID, MatchedSignals: matched, Score: len(matched)})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		if out[i].DisplayName != out[j].DisplayName {
			return out[i].DisplayName < out[j].DisplayName
		}
		return out[i].ObjectType < out[j].ObjectType
	})
	return out
}

// DesiredCandidate folds evidence for one address into an unconfirmed candidate.
// The candidate's signals reflect the newest observation snapshot; older evidence
// stays persisted as history and evidence_count, but cannot keep a drifted object
// matched forever. Evidence with the same newest timestamp is combined.
func DesiredCandidate(projectID, address string, evidence []Evidence, decls []MatchDecl, now time.Time) Candidate {
	address = normalizeAddress(address)
	ids := make([]string, 0, len(evidence))
	var first, last time.Time
	latestSignals := []string{}
	for _, item := range evidence {
		ids = append(ids, item.ID)
		observed := item.ObservedAt
		if observed.IsZero() {
			observed = item.CreatedAt
		}
		if first.IsZero() || observed.Before(first) {
			first = observed
		}
		switch {
		case last.IsZero() || observed.After(last):
			last = observed
			latestSignals = NormalizeSignals(item.Signals)
		case observed.Equal(last):
			latestSignals = NormalizeSignals(append(latestSignals, item.Signals...))
		}
	}
	sort.Strings(ids)
	sort.Strings(latestSignals)
	signals := latestSignals
	matches := Matches(signals, decls)
	status := UnmatchedStatus
	chosen := ""
	title := ""
	if len(matches) > 0 {
		status = CandidateStatus
		chosen = matches[0].ObjectType
		title = matches[0].DisplayName
	}
	return Candidate{
		ID: CandidateID(projectID, address), ProjectID: projectID, Address: address, Status: status,
		ObjectType: chosen, Title: title, Matches: matches, Signals: signals, EvidenceIDs: ids,
		EvidenceCount: len(evidence), FirstObservedAt: first, LastObservedAt: last, UpdatedAt: now.UTC(),
	}
}

// Reconcile merges a fresh match run with existing decisions. Confirmed/rejected
// decisions are never overwritten; other candidates refresh matches and evidence stats.
func Reconcile(existing, desired []Candidate, now time.Time) []Candidate {
	byID := map[string]Candidate{}
	for _, item := range existing {
		byID[item.ID] = item
	}
	out := make([]Candidate, 0, len(desired))
	for _, fresh := range desired {
		if previous, ok := byID[fresh.ID]; ok && (previous.Status == ConfirmedStatus || previous.Status == RejectedStatus) {
			fresh.Status = previous.Status
			fresh.ObjectType = previous.ObjectType
			fresh.Title = previous.Title
			fresh.ConfirmedAt = previous.ConfirmedAt
			if previous.Status == RejectedStatus {
				fresh.Matches = previous.Matches
			}
			fresh.UpdatedAt = now.UTC()
		}
		out = append(out, fresh)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Address < out[j].Address })
	return out
}
