package api

import (
	"context"
	"errors"
	"net/http"
	"strings"

	apierrors "ops-platform/platform/core/api/errors"
	"ops-platform/platform/core/api/storage"
)

var errProjectNotFound = errors.New("project not found")

// projectIDFromQuery extracts the explicit project context required by scoped reads.
func projectIDFromQuery(r *http.Request) string {
	return strings.TrimSpace(r.URL.Query().Get("project_id"))
}

// requireProject validates that id refers to a declared project asset.
func (s *Server) requireProject(ctx context.Context, id string) (*storage.Asset, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errProjectNotFound
	}
	if s.Storage == nil {
		return nil, errors.New("storage is not configured")
	}
	asset, err := s.Storage.GetAsset(ctx, id)
	if err != nil || asset == nil || asset.ObjectType != "project" {
		return nil, errProjectNotFound
	}
	return asset, nil
}

// validateProjectContext checks a body/path/query project id and emits the stable error.
func (s *Server) validateProjectContext(w http.ResponseWriter, ctx context.Context, id string) (string, bool) {
	id = strings.TrimSpace(id)
	if id == "" {
		writeError(w, apierrors.ProjectScopeRequired, "project_id is required")
		return "", false
	}
	if s.Storage == nil {
		writeError(w, apierrors.Internal, "storage is not configured")
		return "", false
	}
	if _, err := s.requireProject(ctx, id); err != nil {
		if errors.Is(err, errProjectNotFound) {
			writeError(w, apierrors.ProjectNotFound, "project not found")
			return "", false
		}
		writeError(w, apierrors.Internal, err.Error())
		return "", false
	}
	return id, true
}

// canonicalProjectID returns the explicit or legacy owner for one asset.
func (s *Server) canonicalProjectID(ctx context.Context, asset *storage.Asset) string {
	if asset == nil {
		return ""
	}
	if asset.ObjectType == "project" {
		return asset.ID
	}
	if asset.ProjectID != "" {
		return asset.ProjectID
	}
	if owner := strings.TrimSpace(asset.Labels["project_id"]); owner != "" {
		return owner
	}
	if asset.ObjectType == "baseline" {
		if ownerID := strings.TrimSpace(asset.Labels["object_id"]); ownerID != "" {
			if owner, err := s.Storage.GetAsset(ctx, ownerID); err == nil {
				return s.canonicalProjectID(ctx, owner)
			}
		}
	}
	return ""
}

// assetBelongsToProject handles explicit project_id plus legacy ownership labels.
func (s *Server) assetBelongsToProject(ctx context.Context, asset *storage.Asset, projectID string) bool {
	if asset == nil || projectID == "" {
		return false
	}
	if asset.ObjectType == "project" {
		return asset.ID == projectID
	}
	if asset.ProjectID != "" {
		return asset.ProjectID == projectID
	}
	if owner := strings.TrimSpace(asset.Labels["project_id"]); owner != "" {
		return owner == projectID
	}
	if asset.ObjectType == "baseline" {
		ownerID := strings.TrimSpace(asset.Labels["object_id"])
		if ownerID != "" {
			owner, err := s.Storage.GetAsset(ctx, ownerID)
			if err == nil && s.assetBelongsToProject(ctx, owner, projectID) {
				return true
			}
		}
	}
	return false
}

func (s *Server) projectAssets(ctx context.Context, projectID string) ([]storage.Asset, error) {
	assets, err := s.Storage.ListAssets(ctx, "")
	if err != nil {
		return nil, err
	}
	out := make([]storage.Asset, 0)
	for index := range assets {
		if s.assetBelongsToProject(ctx, &assets[index], projectID) {
			out = append(out, assets[index])
		}
	}
	return out, nil
}

// executionBelongsToProject enforces project ownership for execution reads and events.
func (s *Server) executionBelongsToProject(ctx context.Context, executionID, projectID string) bool {
	if projectID == "" {
		return false
	}
	execution, ok := s.Engine.GetExecution(ctx, executionID)
	return ok && execution != nil && execution.ProjectID == projectID
}
