package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

// ArtifactWriter stores raw action output as files and registers each one in
// the artifact table. The database never holds the payload.
type ArtifactWriter struct {
	Root  string
	Store interface {
		SaveArtifact(ctx context.Context, artifact Artifact) error
	}
}

// WriteArtifact writes one file per step under <root>/<execution>/.
func (w *ArtifactWriter) WriteArtifact(ctx context.Context, record capapi.ArtifactRecord) (string, error) {
	if strings.TrimSpace(w.Root) == "" {
		return "", fmt.Errorf("artifact root is empty")
	}
	if w.Store == nil {
		return "", fmt.Errorf("artifact store is nil")
	}
	dir := filepath.Join(w.Root, sanitizeName(record.ExecutionID))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("artifact dir: %w", err)
	}
	name := sanitizeName(record.ActionID) + "-" + sanitizeName(record.Name) + ".log"
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, record.Content, 0o644); err != nil {
		return "", fmt.Errorf("artifact write: %w", err)
	}
	sum := sha256.Sum256(record.Content)
	id := "artifact-" + hex.EncodeToString(sum[:8])
	if err := w.Store.SaveArtifact(ctx, Artifact{
		ID:          id,
		ExecutionID: record.ExecutionID,
		NodeID:      record.ActionID,
		Kind:        "raw",
		Name:        record.Name,
		Path:        path,
		SHA256:      hex.EncodeToString(sum[:]),
		Bytes:       int64(len(record.Content)),
		CreatedAt:   time.Now().UTC(),
	}); err != nil {
		return "", fmt.Errorf("artifact record: %w", err)
	}
	return id, nil
}

func sanitizeName(value string) string {
	cleaned := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			return r
		default:
			return '-'
		}
	}, value)
	cleaned = strings.Trim(cleaned, "-.")
	if cleaned == "" {
		return "unknown"
	}
	return cleaned
}
