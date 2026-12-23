package store

import (
	"context"
	"errors"
	"time"

	"ops-platform/platform/core/internal/runtime"
)

// ListPrunableArtifacts returns artifacts older than the cutoff whose execution
// finished without failure. Failed, timeout and unknown executions are kept.
func (m *MemoryStore) ListPrunableArtifacts(_ context.Context, before time.Time) ([]Artifact, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Artifact, 0)
	for _, artifact := range m.artifacts {
		if !artifact.CreatedAt.Before(before) {
			continue
		}
		execution, ok := m.executions[artifact.ExecutionID]
		if !ok || !prunableStatus(execution.Status) {
			continue
		}
		out = append(out, artifact)
	}
	return out, nil
}

func (m *MemoryStore) DeleteArtifact(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for index := range m.artifacts {
		if m.artifacts[index].ID == id {
			m.artifacts = append(m.artifacts[:index], m.artifacts[index+1:]...)
			return nil
		}
	}
	return ErrArtifactNotFound
}

func prunableStatus(status runtime.Status) bool {
	switch status {
	case runtime.StatusSuccess, runtime.StatusSkipped, runtime.StatusPartial:
		return true
	default:
		return false
	}
}

// ListPrunableArtifacts returns artifacts older than the cutoff whose execution
// finished without failure.
func (s *SQLiteStore) ListPrunableArtifacts(ctx context.Context, before time.Time) ([]Artifact, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT a.id, a.execution_id, COALESCE(a.node_id, ''), a.kind,
		COALESCE(a.name, ''), a.path, COALESCE(a.sha256, ''), a.bytes, a.created_at
		FROM artifact a
		JOIN execution_node e ON e.id = a.execution_id
		WHERE a.created_at < ? AND e.status IN ('success','skipped','partial')
		ORDER BY a.created_at, a.id`, before.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Artifact, 0)
	for rows.Next() {
		value, scanErr := scanArtifact(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		out = append(out, value)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *SQLiteStore) DeleteArtifact(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM artifact WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrArtifactNotFound
	}
	return nil
}

var _ = errors.Is
