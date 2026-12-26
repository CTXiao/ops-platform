package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"ops-platform/platform/core/internal/runtime"
)

// SQLiteStore is the production persistence adapter. The schema lives in
// core/internal/store/schema/001_init.sql; Migrate applies it on startup.
type SQLiteStore struct {
	db *sql.DB
}

func NewSQLite(path string) (*SQLiteStore, error) {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA foreign_keys=ON",
		"PRAGMA busy_timeout=5000",
	} {
		if _, err := db.Exec(pragma); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("%s: %w", pragma, err)
		}
	}
	return &SQLiteStore{db: db}, nil
}

func (s *SQLiteStore) Migrate(ctx context.Context, schemaPath string) error {
	schema, err := os.ReadFile(schemaPath)
	if err != nil {
		return err
	}
	// Legacy databases only get missing columns backfilled; SQLite cannot add
	// foreign keys via ALTER. FKs are guaranteed for newly created databases;
	// B28 rebuilds legacy databases.
	for _, item := range []struct{ table, column string }{
		{"audit_log", "execution_id"},
		{"artifact", "execution_id"},
		{"execution_node", "node_type"},
		{"asset", "identity_key"},
		{"asset", "last_execution_id"},
		{"asset", "last_seen_at"},
		{"log_entry", "object_type"},
		{"log_entry", "object_id"},
		{"artifact", "name"},
		{"asset", "project_id"},
		{"execution_node", "project_id"},
		{"access_credential", "material_revision"},
		{"access_credential", "auth_protocol"},
		{"access_credential", "transport_protocol"},
		{"access_credential", "permission_level"},
		{"access_credential", "applicability_json"},
		{"access_credential", "readonly_status"},
		{"access_credential", "last_verified_at"},
		{"access_credential", "failure_category"},
		{"access_credential", "verification_source_json"},
		{"access_credential", "limitations_json"},
	} {
		exists, existsErr := s.tableExists(ctx, item.table)
		if existsErr != nil {
			return existsErr
		}
		if !exists {
			continue
		}
		if err := s.ensureColumn(ctx, item.table, item.column); err != nil {
			return err
		}
	}
	_, err = s.db.ExecContext(ctx, string(schema))
	return err
}

func (s *SQLiteStore) tableExists(ctx context.Context, table string) (bool, error) {
	var name string
	err := s.db.QueryRowContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (s *SQLiteStore) ensureColumn(ctx context.Context, table, column string) error {
	rows, err := s.db.QueryContext(ctx, `PRAGMA table_info(`+table+`)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, dataType string
		var notNull, pk int
		var defaultValue any
		if err := rows.Scan(&cid, &name, &dataType, &notNull, &defaultValue, &pk); err != nil {
			return err
		}
		if name == column {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `ALTER TABLE `+table+` ADD COLUMN `+column+` TEXT`)
	return err
}

func ts(value *time.Time) any {
	if value == nil {
		return nil
	}
	return value.UTC().Format(time.RFC3339Nano)
}

func parseTime(value sql.NullString) *time.Time {
	if !value.Valid || value.String == "" {
		return nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, value.String)
	if err != nil {
		return nil
	}
	return &parsed
}

func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}

// nullableFormat stores zero timestamps as NULL instead of year one.
func nullableFormat(value time.Time) any {
	if value.IsZero() {
		return nil
	}
	return value.UTC().Format(time.RFC3339Nano)
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

type nodeInsert struct {
	id, parentID, layer, name      string
	executionType, nodeType        string
	status                         runtime.Status
	progress, retryCount           int
	capabilityID, mode, operator   string
	projectID                      string
	targetObject, outputSummary    string
	outputRef, errorCode, errorMsg string
	auditID                        string
	stuck                          bool
	createdAt, startedAt           *time.Time
	finishedAt, heartbeatAt        *time.Time
	position                       int
}

func insertNode(ctx context.Context, tx *sql.Tx, executionID string, row nodeInsert) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO execution_node (
			id, execution_id, parent_id, layer, name, type, node_type, status, progress,
			capability_id, mode, project_id, operator, target_object,
			output_summary, output_ref, error_code, error_message,
			retry_count, audit_id, stuck, created_at, started_at, finished_at, heartbeat_at, position
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			execution_id=excluded.execution_id, parent_id=excluded.parent_id, layer=excluded.layer,
			name=excluded.name, type=excluded.type, node_type=excluded.node_type, status=excluded.status,
			progress=excluded.progress, capability_id=excluded.capability_id, mode=excluded.mode,
			project_id=excluded.project_id, operator=excluded.operator, target_object=excluded.target_object,
			output_summary=excluded.output_summary, output_ref=excluded.output_ref,
			error_code=excluded.error_code, error_message=excluded.error_message,
			retry_count=excluded.retry_count, audit_id=excluded.audit_id, stuck=excluded.stuck,
			created_at=excluded.created_at, started_at=excluded.started_at, finished_at=excluded.finished_at,
			heartbeat_at=excluded.heartbeat_at, position=excluded.position
	`,
		row.id, executionID, nullable(row.parentID), row.layer, row.name, nullable(row.executionType), nullable(row.nodeType), string(row.status), row.progress,
		nullable(row.capabilityID), nullable(row.mode), nullable(row.projectID), nullable(row.operator), nullable(row.targetObject),
		nullable(row.outputSummary), nullable(row.outputRef), nullable(row.errorCode), nullable(row.errorMsg),
		row.retryCount, nullable(row.auditID), boolInt(row.stuck), ts(row.createdAt), ts(row.startedAt), ts(row.finishedAt), ts(row.heartbeatAt), row.position,
	)
	return err
}

func (s *SQLiteStore) SaveExecution(ctx context.Context, value *runtime.Execution) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	root := nodeInsert{
		id: value.ID, layer: "execution", name: value.Title, executionType: value.Type, nodeType: "execution",
		status: value.Status, progress: value.Progress, retryCount: value.RetryCount,
		projectID: value.ProjectID, operator: value.Operator, targetObject: value.TargetObject,
		outputSummary: value.OutputSummary, outputRef: value.OutputRef,
		errorCode: value.ErrorCode, errorMsg: value.ErrorMessage, auditID: value.AuditID, stuck: value.Stuck,
		createdAt: &value.CreatedAt, startedAt: value.StartedAt, finishedAt: value.FinishedAt, heartbeatAt: value.HeartbeatAt,
	}
	if err = insertNode(ctx, tx, value.ID, root); err != nil {
		return err
	}
	for stageIndex, stage := range value.Stages {
		stageRow := nodeInsert{
			id: stage.ID, parentID: value.ID, layer: "stage", name: stage.Name, nodeType: "stage",
			status: stage.Status, progress: stage.Progress, retryCount: stage.RetryCount,
			operator: stage.Operator, targetObject: stage.TargetObject,
			outputSummary: stage.OutputSummary, outputRef: stage.OutputRef,
			errorCode: stage.ErrorCode, errorMsg: stage.ErrorMessage, auditID: stage.AuditID, stuck: stage.Stuck,
			startedAt: stage.StartedAt, finishedAt: stage.FinishedAt, heartbeatAt: stage.HeartbeatAt, position: stageIndex,
		}
		if err = insertNode(ctx, tx, value.ID, stageRow); err != nil {
			return err
		}
		for taskIndex, task := range stage.Tasks {
			taskRow := nodeInsert{
				id: task.ID, parentID: stage.ID, layer: "task", name: task.Name, nodeType: "task",
				status: task.Status, progress: task.Progress, capabilityID: task.CapabilityID, mode: task.Mode,
				retryCount: task.RetryCount, operator: task.Operator, targetObject: task.TargetObject,
				outputSummary: task.OutputSummary, outputRef: task.OutputRef,
				errorCode: task.ErrorCode, errorMsg: task.ErrorMessage, auditID: task.AuditID, stuck: task.Stuck,
				startedAt: task.StartedAt, finishedAt: task.FinishedAt, heartbeatAt: task.HeartbeatAt, position: taskIndex,
			}
			if err = insertNode(ctx, tx, value.ID, taskRow); err != nil {
				return err
			}
			for actionIndex, action := range task.Actions {
				actionRow := nodeInsert{
					id: action.ID, parentID: task.ID, layer: "action", name: action.Name, nodeType: "action",
					status: action.Status, progress: action.Progress, retryCount: action.RetryCount,
					operator: action.Operator, targetObject: action.TargetObject,
					outputSummary: action.OutputSummary, outputRef: action.OutputRef,
					errorCode: action.ErrorCode, errorMsg: action.ErrorMessage, auditID: action.AuditID, stuck: action.Stuck,
					startedAt: action.StartedAt, finishedAt: action.FinishedAt, heartbeatAt: action.HeartbeatAt, position: actionIndex,
				}
				if err = insertNode(ctx, tx, value.ID, actionRow); err != nil {
					return err
				}
			}
		}
	}
	if err = deleteStaleChildren(ctx, tx, value); err != nil {
		return err
	}
	return tx.Commit()
}

func deleteStaleChildren(ctx context.Context, tx *sql.Tx, value *runtime.Execution) error {
	ids := make([]string, 0)
	for _, stage := range value.Stages {
		ids = append(ids, stage.ID)
		for _, task := range stage.Tasks {
			ids = append(ids, task.ID)
			for _, action := range task.Actions {
				ids = append(ids, action.ID)
			}
		}
	}
	query := `DELETE FROM execution_node WHERE execution_id = ? AND layer <> 'execution'`
	args := []any{value.ID}
	if len(ids) > 0 {
		placeholders := make([]string, len(ids))
		for index := range ids {
			placeholders[index] = "?"
		}
		query += ` AND id NOT IN (` + strings.Join(placeholders, ",") + `)`
		for _, id := range ids {
			args = append(args, id)
		}
	}
	_, err := tx.ExecContext(ctx, query, args...)
	return err
}

type nodeRecord struct {
	id, parentID, layer, name, executionType, nodeType string
	status                                             string
	progress, retryCount, stuck                        int
	capabilityID, mode, operator                       string
	targetObject, outputSummary                        string
	outputRef, errorCode, errorMessage                 string
	auditID                                            string
	projectID                                          string
	createdAt, startedAt, finishedAt, heartbeatAt      sql.NullString
}

func (s *SQLiteStore) GetExecution(ctx context.Context, id string) (*runtime.Execution, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, parent_id, layer, name, type, node_type, status, progress,
			capability_id, mode, project_id, operator, target_object,
			output_summary, output_ref, error_code, error_message,
			retry_count, audit_id, stuck, created_at, started_at, finished_at, heartbeat_at
		FROM execution_node WHERE execution_id = ?
		ORDER BY CASE layer WHEN 'execution' THEN 0 WHEN 'stage' THEN 1 WHEN 'task' THEN 2 ELSE 3 END, position, id
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	execution := &runtime.Execution{ID: id, Stages: []*runtime.Stage{}}
	stages := map[string]*runtime.Stage{}
	tasks := map[string]*runtime.Task{}
	actions := map[string]*runtime.Action{}
	var stageOrder, taskOrder, actionOrder []string
	stageParent := map[string]string{}
	taskParent := map[string]string{}
	actionParent := map[string]string{}
	found := false
	for rows.Next() {
		var record nodeRecord
		var parentID, executionType, nodeType, capabilityID, mode, projectID, operator, targetObject sql.NullString
		var outputSummary, outputRef, errorCode, errorMessage, auditID sql.NullString
		if err := rows.Scan(&record.id, &parentID, &record.layer, &record.name, &executionType, &nodeType, &record.status, &record.progress,
			&capabilityID, &mode, &projectID, &operator, &targetObject, &outputSummary, &outputRef, &errorCode, &errorMessage,
			&record.retryCount, &auditID, &record.stuck, &record.createdAt, &record.startedAt, &record.finishedAt, &record.heartbeatAt); err != nil {
			return nil, err
		}
		record.parentID = parentID.String
		record.executionType = executionType.String
		record.nodeType = nodeType.String
		record.capabilityID = capabilityID.String
		record.mode = mode.String
		record.projectID = projectID.String
		record.operator = operator.String
		record.targetObject = targetObject.String
		record.outputSummary = outputSummary.String
		record.outputRef = outputRef.String
		record.errorCode = errorCode.String
		record.errorMessage = errorMessage.String
		record.auditID = auditID.String
		switch record.layer {
		case "execution":
			found = true
			execution.ID = record.id
			execution.ParentID = record.parentID
			execution.NodeType = firstNonEmpty(record.nodeType, "execution")
			execution.Type = record.executionType
			execution.Title = record.name
			execution.Status = runtime.Status(record.status)
			execution.Progress = record.progress
			execution.ProjectID = record.projectID
			execution.Operator = record.operator
			execution.TargetObject = record.targetObject
			execution.RetryCount = record.retryCount
			execution.Stuck = record.stuck != 0
			execution.AuditID = record.auditID
			execution.OutputSummary = record.outputSummary
			execution.OutputRef = record.outputRef
			execution.ErrorCode = record.errorCode
			execution.ErrorMessage = record.errorMessage
			if parsed := parseTime(record.createdAt); parsed != nil {
				execution.CreatedAt = *parsed
			}
			execution.StartedAt = parseTime(record.startedAt)
			execution.FinishedAt = parseTime(record.finishedAt)
			execution.HeartbeatAt = parseTime(record.heartbeatAt)
		case "stage":
			stage := &runtime.Stage{
				ID: record.id, ParentID: record.parentID, NodeType: firstNonEmpty(record.nodeType, "stage"),
				Name: record.name, Status: runtime.Status(record.status), Progress: record.progress,
				RetryCount: record.retryCount, Operator: record.operator, TargetObject: record.targetObject,
				OutputSummary: record.outputSummary, OutputRef: record.outputRef,
				ErrorCode: record.errorCode, ErrorMessage: record.errorMessage, AuditID: record.auditID,
				Stuck: record.stuck != 0, StartedAt: parseTime(record.startedAt),
				FinishedAt: parseTime(record.finishedAt), HeartbeatAt: parseTime(record.heartbeatAt), Tasks: []*runtime.Task{},
			}
			stages[record.id] = stage
			stageOrder = append(stageOrder, record.id)
			stageParent[record.id] = record.parentID
		case "task":
			task := &runtime.Task{
				ID: record.id, ParentID: record.parentID, NodeType: firstNonEmpty(record.nodeType, "task"),
				Name: record.name, Status: runtime.Status(record.status), Progress: record.progress,
				CapabilityID: record.capabilityID, Mode: record.mode, RetryCount: record.retryCount,
				Operator: record.operator, TargetObject: record.targetObject,
				OutputSummary: record.outputSummary, OutputRef: record.outputRef,
				ErrorCode: record.errorCode, ErrorMessage: record.errorMessage, AuditID: record.auditID,
				Stuck: record.stuck != 0, StartedAt: parseTime(record.startedAt),
				FinishedAt: parseTime(record.finishedAt), HeartbeatAt: parseTime(record.heartbeatAt), Actions: []*runtime.Action{},
			}
			tasks[record.id] = task
			taskOrder = append(taskOrder, record.id)
			taskParent[record.id] = record.parentID
		case "action":
			actions[record.id] = &runtime.Action{
				ID: record.id, ParentID: record.parentID, NodeType: firstNonEmpty(record.nodeType, "action"),
				Name: record.name, Status: runtime.Status(record.status), Progress: record.progress,
				OutputSummary: record.outputSummary, OutputRef: record.outputRef,
				ErrorCode: record.errorCode, ErrorMessage: record.errorMessage,
				RetryCount: record.retryCount, AuditID: record.auditID, Operator: record.operator,
				TargetObject: record.targetObject, Stuck: record.stuck != 0,
				StartedAt: parseTime(record.startedAt), FinishedAt: parseTime(record.finishedAt),
				HeartbeatAt: parseTime(record.heartbeatAt),
			}
			actionOrder = append(actionOrder, record.id)
			actionParent[record.id] = record.parentID
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if !found {
		return nil, sql.ErrNoRows
	}
	for _, stageID := range stageOrder {
		execution.Stages = append(execution.Stages, stages[stageID])
	}
	for _, taskID := range taskOrder {
		if parent, ok := stages[taskParent[taskID]]; ok {
			parent.Tasks = append(parent.Tasks, tasks[taskID])
		}
	}
	for _, actionID := range actionOrder {
		if parent, ok := tasks[actionParent[actionID]]; ok {
			parent.Actions = append(parent.Actions, actions[actionID])
		}
	}
	return execution, nil
}

func firstNonEmpty(value, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}

func (s *SQLiteStore) SaveEvent(ctx context.Context, event runtime.Event) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO execution_event (execution_id, stage_id, task_id, action_id, node_type, status, progress, message, retry_count, audit_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		event.ExecutionID, nullable(event.StageID), nullable(event.TaskID), nullable(event.ActionID),
		event.NodeType, string(event.Status), event.Progress, nullable(event.Message),
		event.RetryCount, nullable(event.AuditID), event.At.UTC().Format(time.RFC3339Nano),
	)
	return err
}

func (s *SQLiteStore) Close() error { return s.db.Close() }
