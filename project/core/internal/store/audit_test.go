package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestMemoryStoreKeepsAudits(t *testing.T) {
	memory := NewMemoryStore()
	entry := AuditEntry{Actor: "alice", Action: "http.post", ObjectType: "route", ObjectID: "/api/v1/executions", ExecutionID: "exec-1", Detail: `{"status":403}`, At: time.Now().UTC()}
	if err := memory.RecordAudit(context.Background(), entry); err != nil {
		t.Fatalf("record audit: %v", err)
	}
	entries := memory.Audits()
	if len(entries) != 1 || entries[0].Actor != "alice" || entries[0].ExecutionID != "exec-1" {
		t.Fatalf("unexpected audits: %+v", entries)
	}
}

func TestSQLiteAuditPersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.db")
	sqlStore, err := NewSQLite(path)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer func() { _ = sqlStore.Close() }()
	if err := sqlStore.Migrate(context.Background(), "schema/001_init.sql"); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	entry := AuditEntry{Actor: "bob", Action: "http.post", ObjectType: "route", ObjectID: "/api/v1/executions", ExecutionID: "exec-2", Detail: `{"status":403,"reason":"insufficient group"}`, At: time.Now().UTC()}
	if err := sqlStore.RecordAudit(context.Background(), entry); err != nil {
		t.Fatalf("record audit: %v", err)
	}
	var actor, action, objectID, executionID string
	if err := sqlStore.db.QueryRow(`SELECT actor, action, object_id, execution_id FROM audit_log`).Scan(&actor, &action, &objectID, &executionID); err != nil {
		t.Fatalf("query audit_log: %v", err)
	}
	if actor != "bob" || action != "http.post" || objectID != "/api/v1/executions" || executionID != "exec-2" {
		t.Fatalf("unexpected row: %s %s %s %s", actor, action, objectID, executionID)
	}
}
