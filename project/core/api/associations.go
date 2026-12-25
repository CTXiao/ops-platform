package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	apierrors "ops-platform/platform/core/api/errors"
	"ops-platform/platform/core/api/storage"
)

type createAssociationRequest struct {
	ProjectID string         `json:"project_id"`
	SourceID  string         `json:"source_id"`
	TargetID  string         `json:"target_id"`
	Kind      string         `json:"kind"`
	Evidence  map[string]any `json:"evidence"`
}

// createAssociation writes one declared relation between two existing objects.
func (s *Server) createAssociation(w http.ResponseWriter, r *http.Request) {
	if s.Storage == nil {
		writeError(w, apierrors.Internal, "storage is not configured")
		return
	}
	var request createAssociationRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, apierrors.InvalidBody, "invalid JSON body")
		return
	}
	source := strings.TrimSpace(request.SourceID)
	target := strings.TrimSpace(request.TargetID)
	kind := strings.TrimSpace(request.Kind)
	if source == "" || target == "" || kind == "" {
		writeError(w, apierrors.InvalidBody, "source_id, target_id and kind are required")
		return
	}
	projectID, ok := s.validateProjectContext(w, r.Context(), request.ProjectID)
	if !ok {
		return
	}
	for _, objectID := range []string{source, target} {
		asset, err := s.Storage.GetAsset(r.Context(), objectID)
		if err != nil || !s.assetBelongsToProject(r.Context(), asset, projectID) {
			writeError(w, apierrors.ObjectNotFound, "source or target object not found")
			return
		}
	}
	sum := sha256.Sum256([]byte(source + "|" + target + "|" + kind))
	association := storage.Association{
		ID:          "assoc-" + hex.EncodeToString(sum[:8]),
		SourceID:    source,
		TargetID:    target,
		Kind:        kind,
		Evidence:    request.Evidence,
		ExecutionID: "api-manual",
		CreatedAt:   time.Now().UTC(),
	}
	if err := s.Storage.UpsertAssociation(r.Context(), association); err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			writeError(w, apierrors.ObjectNotFound, "source or target object not found")
		case strings.Contains(err.Error(), "not declared"):
			writeError(w, apierrors.AssociationInvalid, err.Error())
		default:
			writeError(w, apierrors.Internal, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"association": association})
}
