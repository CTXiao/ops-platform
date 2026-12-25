package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	apierrors "ops-platform/platform/core/api/errors"
)

// ErrArtifactNotFound is returned when an artifact id is unknown.
var ErrArtifactNotFound = errors.New("artifact: not found")

// ArtifactInfo is the API view of one raw output file.
type ArtifactInfo struct {
	ID          string    `json:"id"`
	ExecutionID string    `json:"execution_id"`
	NodeID      string    `json:"node_id,omitempty"`
	Kind        string    `json:"kind"`
	Name        string    `json:"name,omitempty"`
	SHA256      string    `json:"sha256,omitempty"`
	Bytes       int64     `json:"bytes"`
	CreatedAt   time.Time `json:"created_at"`
	Path        string    `json:"-"`
}

// ArtifactReader is the read-only artifact surface the API needs.
type ArtifactReader interface {
	ListArtifactsByExecution(ctx context.Context, executionID string) ([]ArtifactInfo, error)
	GetArtifact(ctx context.Context, id string) (*ArtifactInfo, error)
}

// WithArtifacts enables artifact listing and download.
func WithArtifacts(reader ArtifactReader) Option {
	return func(s *Server) { s.Artifacts = reader }
}

func (s *Server) executionArtifacts(w http.ResponseWriter, r *http.Request) {
	projectID, valid := s.validateProjectContext(w, r.Context(), projectIDFromQuery(r))
	if !valid {
		return
	}
	if !s.executionBelongsToProject(r.Context(), r.PathValue("id"), projectID) {
		writeError(w, apierrors.ExecutionNotFound, "execution not found")
		return
	}
	if s.Artifacts == nil {
		writeError(w, apierrors.Internal, "artifact storage is not configured")
		return
	}
	items, err := s.Artifacts.ListArtifactsByExecution(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) downloadArtifact(w http.ResponseWriter, r *http.Request) {
	projectID, valid := s.validateProjectContext(w, r.Context(), projectIDFromQuery(r))
	if !valid {
		return
	}
	if s.Artifacts == nil {
		writeError(w, apierrors.Internal, "artifact storage is not configured")
		return
	}
	artifact, err := s.Artifacts.GetArtifact(r.Context(), r.PathValue("id"))
	if errors.Is(err, ErrArtifactNotFound) {
		writeError(w, apierrors.ArtifactNotFound, "artifact not found")
		return
	}
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	if !s.executionBelongsToProject(r.Context(), artifact.ExecutionID, projectID) {
		writeError(w, apierrors.ArtifactNotFound, "artifact not found")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\"artifact.log\"")
	http.ServeFile(w, r, artifact.Path)
}
