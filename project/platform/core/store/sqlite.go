package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"ops-platform/platform/core/runtime"
)

// SQLiteStore is the production persistence adapter. The schema lives in
// core/store/schema/001_init.sql; Migrate applies it on startup.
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
	_, err = s.db.ExecContext(ctx, string(schema))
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

func (s *SQLiteStore) SaveTask(ctx context.Context, value *runtime.Task) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO task (id, type, title, status, created_at, started_at, finished_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			type=excluded.type, title=excluded.title, status=excluded.status,
			started_at=excluded.started_at, finished_at=excluded.finished_at
	`,
		value.ID, value.Type, value.Title, string(value.Status),
		value.CreatedAt.UTC().Format(time.RFC3339Nano), ts(value.StartedAt), ts(value.FinishedAt),
	)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM task_node WHERE task_id = ?`, value.ID); err != nil {
		return err
	}
	for _, node := range value.Nodes {
		if _, err = tx.ExecContext(ctx, `
			INSERT INTO task_node (id, task_id, path, title, status, started_at, finished_at, heartbeat_at, stuck, message)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, node.ID, value.ID, node.ID, node.Title, string(node.Status), nil, nil, nil, 0, ""); err != nil {
			return err
		}
		for _, step := range node.Steps {
			if _, err = tx.ExecContext(ctx, `
				INSERT INTO task_step (id, task_id, node_id, title, status, started_at, finished_at, message)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			`, step.ID, value.ID, node.ID, step.Title, string(step.Status), ts(step.StartedAt), ts(step.FinishedAt), step.Message); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func (s *SQLiteStore) GetTask(ctx context.Context, id string) (*runtime.Task, error) {
	var (
		value      runtime.Task
		status     string
		createdAt  string
		startedAt  sql.NullString
		finishedAt sql.NullString
	)
	err := s.db.QueryRowContext(ctx, `SELECT id, type, title, status, created_at, started_at, finished_at FROM task WHERE id = ?`, id).
		Scan(&value.ID, &value.Type, &value.Title, &status, &createdAt, &startedAt, &finishedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	value.Status = runtime.Status(status)
	if parsed, parseErr := time.Parse(time.RFC3339Nano, createdAt); parseErr == nil {
		value.CreatedAt = parsed
	}
	value.StartedAt = parseTime(startedAt)
	value.FinishedAt = parseTime(finishedAt)

	rows, err := s.db.QueryContext(ctx, `SELECT id, path, title, status FROM task_node WHERE task_id = ? ORDER BY id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		node := &runtime.Node{}
		var nodeStatus string
		if err := rows.Scan(&node.ID, new(string), &node.Title, &nodeStatus); err != nil {
			return nil, err
		}
		node.Status = runtime.Status(nodeStatus)
		value.Nodes = append(value.Nodes, node)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, node := range value.Nodes {
		stepRows, err := s.db.QueryContext(ctx, `SELECT id, title, status, message, started_at, finished_at FROM task_step WHERE node_id = ? ORDER BY id`, node.ID)
		if err != nil {
			return nil, err
		}
		for stepRows.Next() {
			step := &runtime.Step{}
			var stepStatus string
			var message sql.NullString
			var stepStarted, stepFinished sql.NullString
			if err := stepRows.Scan(&step.ID, &step.Title, &stepStatus, &message, &stepStarted, &stepFinished); err != nil {
				stepRows.Close()
				return nil, err
			}
			step.Status = runtime.Status(stepStatus)
			step.Message = message.String
			step.StartedAt = parseTime(stepStarted)
			step.FinishedAt = parseTime(stepFinished)
			node.Steps = append(node.Steps, step)
		}
		if err := stepRows.Err(); err != nil {
			stepRows.Close()
			return nil, err
		}
		stepRows.Close()
	}
	if value.Nodes == nil {
		value.Nodes = []*runtime.Node{}
	}
	return &value, nil
}

func (s *SQLiteStore) Close() error { return s.db.Close() }
