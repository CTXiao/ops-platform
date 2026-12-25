package store

import (
	"context"
	"sort"

	"ops-platform/platform/core/internal/runtime"
)

// ListExecutions returns the most recent executions, newest first.
func (m *MemoryStore) ListExecutions(_ context.Context, limit int) ([]*runtime.Execution, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*runtime.Execution, 0, len(m.executions))
	for _, execution := range m.executions {
		out = append(out, execution)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// ListProjectExecutions returns recent executions owned by one project, newest first.
func (m *MemoryStore) ListProjectExecutions(_ context.Context, projectID string, limit int) ([]*runtime.Execution, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*runtime.Execution, 0, len(m.executions))
	for _, execution := range m.executions {
		if execution.ProjectID == projectID {
			out = append(out, execution)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// ListExecutions returns the most recent executions, newest first.
func (s *SQLiteStore) ListExecutions(ctx context.Context, limit int) ([]*runtime.Execution, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id FROM execution_node WHERE layer = 'execution'
		ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make([]string, 0, limit)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]*runtime.Execution, 0, len(ids))
	for _, id := range ids {
		execution, err := s.GetExecution(ctx, id)
		if err != nil {
			continue
		}
		out = append(out, execution)
	}
	return out, nil
}

// ListProjectExecutions lists executions attributed to one project directly in SQL.
func (s *SQLiteStore) ListProjectExecutions(ctx context.Context, projectID string, limit int) ([]*runtime.Execution, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM execution_node WHERE layer = 'execution' AND project_id = ? ORDER BY created_at DESC LIMIT ?`, projectID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make([]string, 0, limit)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]*runtime.Execution, 0, len(ids))
	for _, id := range ids {
		execution, err := s.GetExecution(ctx, id)
		if err == nil {
			out = append(out, execution)
		}
	}
	return out, nil
}
