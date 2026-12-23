package store

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"ops-platform/platform/core/internal/logging"
)

// LogSink stores unified log entries; SQLite keeps the durable copy.
type LogSink interface {
	SaveLog(ctx context.Context, entry logging.Envelope) error
	ListLogsByTrace(ctx context.Context, traceID string) ([]logging.Envelope, error)
	ListLogsByObject(ctx context.Context, objectType, objectID string) ([]logging.Envelope, error)
}

func (m *MemoryStore) SaveLog(_ context.Context, entry logging.Envelope) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.logs = append(m.logs, entry)
	return nil
}

func (m *MemoryStore) ListLogsByTrace(_ context.Context, traceID string) ([]logging.Envelope, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]logging.Envelope, 0, len(m.logs))
	for _, entry := range m.logs {
		if entry.TraceID == traceID {
			out = append(out, entry)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Time.Before(out[j].Time) })
	return out, nil
}

func (s *SQLiteStore) SaveLog(ctx context.Context, entry logging.Envelope) error {
	attrs, err := json.Marshal(entry.Attrs)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO log_entry (id, trace_id, span_id, parent_span_id, kind, level, module, capability,
			execution_id, object_type, object_id, stage_id, task_id, action_id, actor, remote_ip, user_agent, message, attrs_json,
			duration_ms, error_code, error_message, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, entry.ID, entry.TraceID, entry.SpanID, nullable(entry.ParentSpanID), entry.Kind, entry.Level,
		nullable(entry.Module), nullable(entry.Capability), nullable(entry.ExecutionID),
		nullable(entry.ObjectType), nullable(entry.ObjectID),
		nullable(entry.StageID), nullable(entry.TaskID), nullable(entry.ActionID), nullable(entry.Actor),
		nullable(entry.RemoteIP), nullable(entry.UserAgent),
		nullable(entry.Message), nullable(string(attrs)), entry.DurationMS, nullable(entry.ErrorCode),
		nullable(entry.ErrorMessage), entry.Time.UTC().Format(time.RFC3339Nano))
	return err
}

func (s *SQLiteStore) ListLogsByTrace(ctx context.Context, traceID string) ([]logging.Envelope, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, trace_id, span_id, COALESCE(parent_span_id, ''), kind, level,
			COALESCE(module, ''), COALESCE(capability, ''), COALESCE(execution_id, ''),
			COALESCE(object_type, ''), COALESCE(object_id, ''),
			COALESCE(stage_id, ''), COALESCE(task_id, ''), COALESCE(action_id, ''),
			COALESCE(actor, ''), COALESCE(remote_ip, ''), COALESCE(user_agent, ''),
			COALESCE(message, ''), COALESCE(attrs_json, ''), duration_ms,
			COALESCE(error_code, ''), COALESCE(error_message, ''), created_at
		FROM log_entry WHERE trace_id = ? ORDER BY created_at, id
	`, traceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]logging.Envelope, 0)
	for rows.Next() {
		var entry logging.Envelope
		var attrs, createdAt string
		if err := rows.Scan(&entry.ID, &entry.TraceID, &entry.SpanID, &entry.ParentSpanID, &entry.Kind,
			&entry.Level, &entry.Module, &entry.Capability, &entry.ExecutionID, &entry.StageID,
			&entry.ObjectType, &entry.ObjectID,
			&entry.TaskID, &entry.ActionID, &entry.Actor, &entry.RemoteIP, &entry.UserAgent,
			&entry.Message, &attrs, &entry.DurationMS,
			&entry.ErrorCode, &entry.ErrorMessage, &createdAt); err != nil {
			return nil, err
		}
		if attrs != "" {
			_ = json.Unmarshal([]byte(attrs), &entry.Attrs)
		}
		if parsed, parseErr := time.Parse(time.RFC3339Nano, createdAt); parseErr == nil {
			entry.Time = parsed
		}
		out = append(out, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

var _ = fmt.Sprintf

// ListLogsByObject returns the lifecycle events of one object, oldest first.
func (m *MemoryStore) ListLogsByObject(_ context.Context, objectType, objectID string) ([]logging.Envelope, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]logging.Envelope, 0)
	for _, entry := range m.logs {
		if entry.ObjectID != objectID {
			continue
		}
		if objectType != "" && entry.ObjectType != objectType {
			continue
		}
		out = append(out, entry)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Time.Before(out[j].Time) })
	return out, nil
}

func (s *SQLiteStore) ListLogsByObject(ctx context.Context, objectType, objectID string) ([]logging.Envelope, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, trace_id, span_id, COALESCE(parent_span_id, ''), kind, level,
			COALESCE(module, ''), COALESCE(capability, ''), COALESCE(execution_id, ''),
			COALESCE(object_type, ''), COALESCE(object_id, ''),
			COALESCE(stage_id, ''), COALESCE(task_id, ''), COALESCE(action_id, ''),
			COALESCE(actor, ''), COALESCE(remote_ip, ''), COALESCE(user_agent, ''),
			COALESCE(message, ''), COALESCE(attrs_json, ''), duration_ms,
			COALESCE(error_code, ''), COALESCE(error_message, ''), created_at
		FROM log_entry WHERE object_id = ? AND (? = '' OR object_type = ?)
		ORDER BY created_at, id
	`, objectID, objectType, objectType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]logging.Envelope, 0)
	for rows.Next() {
		var entry logging.Envelope
		var attrs, createdAt string
		if err := rows.Scan(&entry.ID, &entry.TraceID, &entry.SpanID, &entry.ParentSpanID, &entry.Kind,
			&entry.Level, &entry.Module, &entry.Capability, &entry.ExecutionID,
			&entry.ObjectType, &entry.ObjectID,
			&entry.StageID, &entry.TaskID, &entry.ActionID, &entry.Actor, &entry.RemoteIP, &entry.UserAgent,
			&entry.Message, &attrs, &entry.DurationMS,
			&entry.ErrorCode, &entry.ErrorMessage, &createdAt); err != nil {
			return nil, err
		}
		if attrs != "" {
			_ = json.Unmarshal([]byte(attrs), &entry.Attrs)
		}
		if parsed, parseErr := time.Parse(time.RFC3339Nano, createdAt); parseErr == nil {
			entry.Time = parsed
		}
		out = append(out, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
