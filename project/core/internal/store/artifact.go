package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Artifact is one produced file or evidence record.
type Artifact struct {
	ID          string
	ExecutionID string
	NodeID      string
	Kind        string
	Name        string
	Path        string
	SHA256      string
	Bytes       int64
	CreatedAt   time.Time
}

func (m *MemoryStore) SaveArtifact(_ context.Context, artifact Artifact) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for index := range m.artifacts {
		if m.artifacts[index].ID == artifact.ID {
			m.artifacts[index] = artifact
			return nil
		}
	}
	m.artifacts = append(m.artifacts, artifact)
	return nil
}

func (s *SQLiteStore) SaveArtifact(ctx context.Context, artifact Artifact) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO artifact (id, execution_id, node_id, kind, name, path, sha256, bytes, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			execution_id=excluded.execution_id, node_id=excluded.node_id, kind=excluded.kind,
			name=excluded.name, path=excluded.path, sha256=excluded.sha256, bytes=excluded.bytes,
			created_at=excluded.created_at
	`, artifact.ID, artifact.ExecutionID, nullable(artifact.NodeID), artifact.Kind, nullable(artifact.Name),
		artifact.Path, nullable(artifact.SHA256), artifact.Bytes, artifact.CreatedAt.UTC().Format(time.RFC3339Nano))
	return err
}

// GetArtifact returns one artifact record by id.
func (m *MemoryStore) GetArtifact(_ context.Context, id string) (*Artifact, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for index := range m.artifacts {
		if m.artifacts[index].ID == id {
			value := m.artifacts[index]
			return &value, nil
		}
	}
	return nil, ErrArtifactNotFound
}

// ListArtifactsByExecution returns artifacts of one execution, oldest first.
func (m *MemoryStore) ListArtifactsByExecution(_ context.Context, executionID string) ([]Artifact, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Artifact, 0)
	for _, artifact := range m.artifacts {
		if artifact.ExecutionID == executionID {
			out = append(out, artifact)
		}
	}
	return out, nil
}

// ErrArtifactNotFound is returned when an artifact id is unknown.
var ErrArtifactNotFound = errors.New("artifact: not found")

const artifactColumns = `id, execution_id, COALESCE(node_id, ''), kind, COALESCE(name, ''),
	path, COALESCE(sha256, ''), bytes, created_at`

func scanArtifact(scanner interface{ Scan(...any) error }) (Artifact, error) {
	var value Artifact
	var createdAt string
	if err := scanner.Scan(&value.ID, &value.ExecutionID, &value.NodeID, &value.Kind, &value.Name,
		&value.Path, &value.SHA256, &value.Bytes, &createdAt); err != nil {
		return Artifact{}, err
	}
	if parsed, parseErr := time.Parse(time.RFC3339Nano, createdAt); parseErr == nil {
		value.CreatedAt = parsed
	}
	return value, nil
}

// GetArtifact returns one artifact record by id.
func (s *SQLiteStore) GetArtifact(ctx context.Context, id string) (*Artifact, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+artifactColumns+` FROM artifact WHERE id = ?`, id)
	value, err := scanArtifact(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrArtifactNotFound
	}
	if err != nil {
		return nil, err
	}
	return &value, nil
}

// ListArtifactsByExecution returns artifacts of one execution, oldest first.
func (s *SQLiteStore) ListArtifactsByExecution(ctx context.Context, executionID string) ([]Artifact, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+artifactColumns+` FROM artifact WHERE execution_id = ? ORDER BY created_at, id`, executionID)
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

var _ = fmt.Sprintf

// Artifacts returns a copy of recorded artifacts, oldest first (MemoryStore only).
func (m *MemoryStore) Artifacts() []Artifact {
	m.mu.RLock()
	defer m.mu.RUnlock()
	artifacts := make([]Artifact, len(m.artifacts))
	copy(artifacts, m.artifacts)
	return artifacts
}
