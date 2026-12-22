package store

import (
	"context"
	"time"
)

// Artifact is one produced file or evidence record.
type Artifact struct {
	ID          string
	ExecutionID string
	NodeID      string
	Kind        string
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
		INSERT INTO artifact (id, execution_id, node_id, kind, path, sha256, bytes, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			execution_id=excluded.execution_id, node_id=excluded.node_id, kind=excluded.kind,
			path=excluded.path, sha256=excluded.sha256, bytes=excluded.bytes, created_at=excluded.created_at
	`, artifact.ID, artifact.ExecutionID, nullable(artifact.NodeID), artifact.Kind, artifact.Path,
		nullable(artifact.SHA256), artifact.Bytes, artifact.CreatedAt.UTC().Format(time.RFC3339Nano))
	return err
}

// Artifacts returns a copy of recorded artifacts, oldest first (MemoryStore only).
func (m *MemoryStore) Artifacts() []Artifact {
	m.mu.RLock()
	defer m.mu.RUnlock()
	artifacts := make([]Artifact, len(m.artifacts))
	copy(artifacts, m.artifacts)
	return artifacts
}
