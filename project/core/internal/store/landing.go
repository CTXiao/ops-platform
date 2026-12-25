package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sort"
	"time"

	"ops-platform/platform/core/api/landing"
)

var _ landing.Repository = (*MemoryStore)(nil)
var _ landing.Repository = (*SQLiteStore)(nil)

func (m *MemoryStore) AddEvidence(_ context.Context, value landing.Evidence) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.evidence = append(m.evidence, value)
	return nil
}

func (m *MemoryStore) ListEvidence(_ context.Context, projectID string) ([]landing.Evidence, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]landing.Evidence, 0)
	for _, item := range m.evidence {
		if item.ProjectID == projectID {
			out = append(out, item)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ObservedAt.Before(out[j].ObservedAt) })
	return out, nil
}

func (m *MemoryStore) ListCandidates(_ context.Context, projectID string) ([]landing.Candidate, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]landing.Candidate, 0)
	for _, item := range m.candidates {
		if item.ProjectID == projectID {
			out = append(out, item)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Address < out[j].Address })
	return out, nil
}

func (m *MemoryStore) GetCandidate(_ context.Context, id string) (*landing.Candidate, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.candidates[id]
	if !ok {
		return nil, landing.ErrNotFound
	}
	return &value, nil
}

func (m *MemoryStore) UpsertCandidate(_ context.Context, value landing.Candidate) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.candidates == nil {
		m.candidates = map[string]landing.Candidate{}
	}
	m.candidates[value.ID] = value
	return nil
}

func (s *SQLiteStore) AddEvidence(ctx context.Context, value landing.Evidence) error {
	signals, err := json.Marshal(value.Signals)
	if err != nil {
		return err
	}
	facts := "{}"
	if value.Facts != nil {
		raw, marshalErr := json.Marshal(value.Facts)
		if marshalErr != nil {
			return marshalErr
		}
		facts = string(raw)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO landing_evidence (id, project_id, address, source, signals_json, facts_json, observed_at, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		value.ID, value.ProjectID, value.Address, value.Source, string(signals), facts, value.ObservedAt.UTC().Format(time.RFC3339Nano), value.CreatedAt.UTC().Format(time.RFC3339Nano))
	return err
}

func (s *SQLiteStore) ListEvidence(ctx context.Context, projectID string) ([]landing.Evidence, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, project_id, address, source, signals_json, COALESCE(facts_json, '{}'), observed_at, created_at FROM landing_evidence WHERE project_id = ? ORDER BY observed_at, id`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]landing.Evidence, 0)
	for rows.Next() {
		var item landing.Evidence
		var signalsJSON, factsJSON, observedAt, createdAt string
		if err := rows.Scan(&item.ID, &item.ProjectID, &item.Address, &item.Source, &signalsJSON, &factsJSON, &observedAt, &createdAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(signalsJSON), &item.Signals)
		_ = json.Unmarshal([]byte(factsJSON), &item.Facts)
		item.ObservedAt, _ = time.Parse(time.RFC3339Nano, observedAt)
		item.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdAt)
		out = append(out, item)
	}
	return out, rows.Err()
}

const candidateColumns = `id, project_id, address, status, object_type, title, matches_json, signals_json, evidence_ids_json, evidence_count, first_observed_at, last_observed_at, confirmed_at, updated_at`

func scanCandidate(scanner interface{ Scan(...any) error }) (*landing.Candidate, error) {
	var value landing.Candidate
	var matchesJSON, signalsJSON, idsJSON, updatedAt string
	var firstObserved, lastObserved, confirmedAt sql.NullString
	var objectType, title sql.NullString
	if err := scanner.Scan(&value.ID, &value.ProjectID, &value.Address, &value.Status, &objectType, &title, &matchesJSON, &signalsJSON, &idsJSON, &value.EvidenceCount, &firstObserved, &lastObserved, &confirmedAt, &updatedAt); err != nil {
		return nil, err
	}
	value.ObjectType, value.Title = objectType.String, title.String
	_ = json.Unmarshal([]byte(matchesJSON), &value.Matches)
	_ = json.Unmarshal([]byte(signalsJSON), &value.Signals)
	_ = json.Unmarshal([]byte(idsJSON), &value.EvidenceIDs)
	if value.Matches == nil {
		value.Matches = []landing.Match{}
	}
	if value.Signals == nil {
		value.Signals = []string{}
	}
	if value.EvidenceIDs == nil {
		value.EvidenceIDs = []string{}
	}
	if parsed, err := time.Parse(time.RFC3339Nano, firstObserved.String); err == nil {
		value.FirstObservedAt = parsed
	}
	if parsed, err := time.Parse(time.RFC3339Nano, lastObserved.String); err == nil {
		value.LastObservedAt = parsed
	}
	if parsed, err := time.Parse(time.RFC3339Nano, confirmedAt.String); err == nil {
		value.ConfirmedAt = &parsed
	}
	if parsed, err := time.Parse(time.RFC3339Nano, updatedAt); err == nil {
		value.UpdatedAt = parsed
	}
	return &value, nil
}

func (s *SQLiteStore) ListCandidates(ctx context.Context, projectID string) ([]landing.Candidate, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+candidateColumns+` FROM landing_candidate WHERE project_id = ? ORDER BY address`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]landing.Candidate, 0)
	for rows.Next() {
		value, err := scanCandidate(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *value)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) GetCandidate(ctx context.Context, id string) (*landing.Candidate, error) {
	value, err := scanCandidate(s.db.QueryRowContext(ctx, `SELECT `+candidateColumns+` FROM landing_candidate WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, landing.ErrNotFound
	}
	return value, err
}

func (s *SQLiteStore) UpsertCandidate(ctx context.Context, value landing.Candidate) error {
	matches, err := json.Marshal(value.Matches)
	if err != nil {
		return err
	}
	signals, err := json.Marshal(value.Signals)
	if err != nil {
		return err
	}
	ids, err := json.Marshal(value.EvidenceIDs)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO landing_candidate (`+candidateColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET status=excluded.status, object_type=excluded.object_type, title=excluded.title,
		matches_json=excluded.matches_json, signals_json=excluded.signals_json, evidence_ids_json=excluded.evidence_ids_json,
		evidence_count=excluded.evidence_count, first_observed_at=excluded.first_observed_at, last_observed_at=excluded.last_observed_at,
		confirmed_at=excluded.confirmed_at, updated_at=excluded.updated_at`,
		value.ID, value.ProjectID, value.Address, value.Status, nullable(value.ObjectType), nullable(value.Title), string(matches), string(signals), string(ids), value.EvidenceCount,
		nullableFormat(value.FirstObservedAt), nullableFormat(value.LastObservedAt), nullableFormatPtr(value.ConfirmedAt), value.UpdatedAt.UTC().Format(time.RFC3339Nano))
	return err
}

func nullableFormatPtr(value *time.Time) any {
	if value == nil || value.IsZero() {
		return nil
	}
	return value.UTC().Format(time.RFC3339Nano)
}
