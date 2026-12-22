package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"ops-platform/platform/core/internal/runtime"
)

func TestSaveExecutionKeepsEventsAndArtifacts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keep.db")
	sqlStore, err := NewSQLite(path)
	if err != nil {
		t.Fatalf("NewSQLite: %v", err)
	}
	defer func() { _ = sqlStore.Close() }()
	if err := sqlStore.Migrate(context.Background(), "schema/001_init.sql"); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	now := time.Now().UTC()
	value := &runtime.Execution{
		ID: "exec-keep", Type: "inspection", Title: "keep", Status: runtime.StatusRunning, CreatedAt: now,
		Stages: []*runtime.Stage{{
			ID: "stage-1", NodeType: "stage", Name: "执行", Status: runtime.StatusRunning,
			Tasks: []*runtime.Task{{
				ID: "task-1", NodeType: "task", Name: "任务", Status: runtime.StatusRunning,
				Actions: []*runtime.Action{{ID: "action-1", NodeType: "action", Name: "准备", Status: runtime.StatusRunning}},
			}},
		}},
	}
	if err := sqlStore.SaveExecution(context.Background(), value); err != nil {
		t.Fatalf("SaveExecution: %v", err)
	}
	if err := sqlStore.SaveEvent(context.Background(), runtime.Event{ExecutionID: value.ID, ActionID: "action-1", NodeType: "action", Status: runtime.StatusRunning, At: now}); err != nil {
		t.Fatalf("SaveEvent: %v", err)
	}
	if err := sqlStore.SaveArtifact(context.Background(), Artifact{ID: "artifact-1", ExecutionID: value.ID, NodeID: "action-1", Kind: "file", Path: "/tmp/a", CreatedAt: now}); err != nil {
		t.Fatalf("SaveArtifact: %v", err)
	}
	for index := 0; index < 2; index++ {
		if err := sqlStore.SaveExecution(context.Background(), value); err != nil {
			t.Fatalf("SaveExecution repeat %d: %v", index, err)
		}
	}
	var events, artifacts int
	if err := sqlStore.db.QueryRow(`SELECT COUNT(*) FROM execution_event WHERE execution_id = ?`, value.ID).Scan(&events); err != nil {
		t.Fatalf("count events: %v", err)
	}
	if err := sqlStore.db.QueryRow(`SELECT COUNT(*) FROM artifact WHERE execution_id = ?`, value.ID).Scan(&artifacts); err != nil {
		t.Fatalf("count artifacts: %v", err)
	}
	if events != 1 || artifacts != 1 {
		t.Fatalf("events=%d artifacts=%d, want 1/1", events, artifacts)
	}
	var nodeID sql.NullString
	if err := sqlStore.db.QueryRow(`SELECT node_id FROM artifact WHERE id = ?`, "artifact-1").Scan(&nodeID); err != nil {
		t.Fatalf("query node_id: %v", err)
	}
	if !nodeID.Valid || nodeID.String != "action-1" {
		t.Fatalf("artifact node_id = %v, want action-1", nodeID)
	}
	if _, err := sqlStore.GetExecution(context.Background(), value.ID); err != nil {
		t.Fatalf("GetExecution after repeats: %v", err)
	}

	value.Stages[0].Tasks[0].Actions = []*runtime.Action{}
	if err := sqlStore.SaveExecution(context.Background(), value); err != nil {
		t.Fatalf("SaveExecution after removing action: %v", err)
	}
	if err := sqlStore.db.QueryRow(`SELECT node_id FROM artifact WHERE id = ?`, "artifact-1").Scan(&nodeID); err != nil {
		t.Fatalf("query node_id after removal: %v", err)
	}
	if nodeID.Valid {
		t.Fatalf("artifact node_id = %q, want NULL after action removal", nodeID.String)
	}
}

func TestMigrateAddsExecutionIDToLegacyAudit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	sqlStore, err := NewSQLite(path)
	if err != nil {
		t.Fatalf("NewSQLite: %v", err)
	}
	defer func() { _ = sqlStore.Close() }()
	if _, err := sqlStore.db.Exec(`CREATE TABLE audit_log (
		id TEXT PRIMARY KEY, actor TEXT NOT NULL, action TEXT NOT NULL,
		object_type TEXT, object_id TEXT, task_id TEXT, detail_json TEXT, created_at TEXT NOT NULL)`); err != nil {
		t.Fatalf("legacy table: %v", err)
	}
	if err := sqlStore.Migrate(context.Background(), "schema/001_init.sql"); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	entry := AuditEntry{Actor: "alice", Action: "http.post", ObjectType: "route", ObjectID: "/api/v1/executions", ExecutionID: "exec-legacy", Detail: `{}`, At: time.Now().UTC()}
	if err := sqlStore.RecordAudit(context.Background(), entry); err != nil {
		t.Fatalf("RecordAudit: %v", err)
	}
	var executionID string
	if err := sqlStore.db.QueryRow(`SELECT execution_id FROM audit_log`).Scan(&executionID); err != nil {
		t.Fatalf("query: %v", err)
	}
	if executionID != "exec-legacy" {
		t.Fatalf("execution_id = %q", executionID)
	}
}

func TestSQLiteExecutionRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	sqlStore, err := NewSQLite(path)
	if err != nil {
		t.Fatalf("NewSQLite: %v", err)
	}
	defer func() { _ = sqlStore.Close() }()
	if err := sqlStore.Migrate(context.Background(), "schema/001_init.sql"); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	now := time.Now().UTC()
	started := now.Add(time.Second)
	heartbeat := now.Add(2 * time.Second)
	value := &runtime.Execution{
		ID: "exec-test", Type: "inspection", Title: "test", Status: runtime.StatusRunning,
		CreatedAt: now, StartedAt: &started, HeartbeatAt: &heartbeat, Progress: 60, Operator: "alice", TargetObject: "server-1",
		Stages: []*runtime.Stage{
			{
				ID: "stage-1", NodeType: "stage", Name: "执行", Status: runtime.StatusRunning, Progress: 40,
				HeartbeatAt: &heartbeat, Stuck: true, RetryCount: 1, Tasks: []*runtime.Task{
					{
						ID: "task-1", NodeType: "task", Name: "任务", Status: runtime.StatusRunning, Progress: 30,
						CapabilityID: "net.device.get_version", Mode: "async", RetryCount: 2, Operator: "bob", TargetObject: "server-2", Actions: []*runtime.Action{
							{
								ID: "action-1", NodeType: "action", Name: "准备", Status: runtime.StatusRunning, Progress: 20,
								HeartbeatAt: &heartbeat, Stuck: true,
								OutputSummary: "ok", OutputRef: "artifact-1", ErrorCode: "E1", ErrorMessage: "warn",
								RetryCount: 3, AuditID: "audit-1",
							},
						},
					},
				},
			},
		},
	}
	if err := sqlStore.SaveExecution(context.Background(), value); err != nil {
		t.Fatalf("SaveExecution: %v", err)
	}
	got, err := sqlStore.GetExecution(context.Background(), value.ID)
	if err != nil {
		t.Fatalf("GetExecution: %v", err)
	}
	if got.ID != value.ID || got.Type != "inspection" || got.Operator != "alice" || got.TargetObject != "server-1" || got.Progress != 60 {
		t.Fatalf("execution mismatch: %+v", got)
	}
	if got.HeartbeatAt == nil || !got.HeartbeatAt.Equal(heartbeat) {
		t.Fatalf("execution heartbeat mismatch: %+v", got.HeartbeatAt)
		t.Fatalf("execution mismatch: %+v", got)
	}
	if len(got.Stages) != 1 || len(got.Stages[0].Tasks) != 1 || len(got.Stages[0].Tasks[0].Actions) != 1 {
		t.Fatalf("layer mismatch: %+v", got)
	}
	action := got.Stages[0].Tasks[0].Actions[0]
	if action.OutputSummary != "ok" || action.AuditID != "audit-1" || action.RetryCount != 3 {
		t.Fatalf("action mismatch: %+v", action)
	}
	if got.Stages[0].Stuck != true || got.Stages[0].Tasks[0].CapabilityID != "net.device.get_version" || got.Stages[0].Tasks[0].Operator != "bob" {
		t.Fatalf("stage/task mismatch: %+v", got.Stages[0])
	}
	if got.Stages[0].HeartbeatAt == nil || action.HeartbeatAt == nil || !action.Stuck {
		t.Fatalf("heartbeat/stuck mismatch: %+v", action)
	}
	if err := sqlStore.SaveEvent(context.Background(), runtime.Event{
		ExecutionID: value.ID, StageID: "stage-1", TaskID: "task-1", ActionID: "action-1",
		NodeType: "action", Status: runtime.StatusRunning, Progress: 20, Message: "running",
		RetryCount: 3, AuditID: "audit-1", At: now,
	}); err != nil {
		t.Fatalf("SaveEvent: %v", err)
	}
	var events int
	if err := sqlStore.db.QueryRow(`SELECT COUNT(*) FROM execution_event WHERE execution_id = ?`, value.ID).Scan(&events); err != nil {
		t.Fatalf("count events: %v", err)
	}
	if events != 1 {
		t.Fatalf("events = %d, want 1", events)
	}
	if _, err := sqlStore.GetExecution(context.Background(), "missing"); err == nil {
		t.Fatal("missing execution must return an error")
	}
}
