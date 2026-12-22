package store

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"
)

// AuditEntry is the single audit record shape (schema: audit_log in
// core/internal/store/schema/001_init.sql). Authorization code must not invent a second
// audit model.
type AuditEntry struct {
	Actor       string
	Action      string
	ObjectType  string
	ObjectID    string
	ExecutionID string
	Detail      string
	At          time.Time
}

// AuditSink records audit entries; implementations must be safe for concurrent use.
type AuditSink interface {
	RecordAudit(ctx context.Context, entry AuditEntry) error
}

var auditSeq atomic.Uint64

// Audits returns a copy of recorded entries, oldest first (MemoryStore only).
func (m *MemoryStore) Audits() []AuditEntry {
	m.mu.RLock()
	defer m.mu.RUnlock()
	entries := make([]AuditEntry, len(m.audits))
	copy(entries, m.audits)
	return entries
}

// RecordAudit appends to the in-memory log used by tests and the default dev mode.
func (m *MemoryStore) RecordAudit(_ context.Context, entry AuditEntry) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.audits = append(m.audits, entry)
	return nil
}

// RecordAudit persists one row into audit_log.
func (s *SQLiteStore) RecordAudit(ctx context.Context, entry AuditEntry) error {
	at := entry.At
	if at.IsZero() {
		at = time.Now().UTC()
	}
	id := fmt.Sprintf("audit-%d-%d", at.UTC().UnixNano(), auditSeq.Add(1))
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO audit_log (id, actor, action, object_type, object_id, execution_id, detail_json, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, id, entry.Actor, entry.Action, entry.ObjectType, entry.ObjectID, nullable(entry.ExecutionID), entry.Detail,
		at.UTC().Format(time.RFC3339Nano))
	return err
}
