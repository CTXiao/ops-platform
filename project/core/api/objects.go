package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	apierrors "ops-platform/platform/core/api/errors"
	"ops-platform/platform/core/api/storage"
	"ops-platform/platform/core/internal/registry"
)

const (
	objectListDefaultLimit = 100
	objectListMaxLimit     = 500
)

// listObjects is the read-only object collection. Filtering and paging stay
// here; the store only knows how to list by type.
func (s *Server) listObjects(w http.ResponseWriter, r *http.Request) {
	if s.Storage == nil {
		writeError(w, apierrors.Internal, "storage is not configured")
		return
	}
	projectID, ok := s.validateProjectContext(w, r.Context(), projectIDFromQuery(r))
	if !ok {
		return
	}
	limit := objectListDefaultLimit
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			writeError(w, apierrors.InvalidBody, "limit must be a positive integer")
			return
		}
		if parsed > objectListMaxLimit {
			parsed = objectListMaxLimit
		}
		limit = parsed
	}
	objectType := strings.TrimSpace(r.URL.Query().Get("type"))
	allAssets, err := s.projectAssets(r.Context(), projectID)
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	assets := make([]storage.Asset, 0, len(allAssets))
	for _, asset := range allAssets {
		// The project container is boundary context, not an inventory asset.
		if asset.ObjectType == "project" {
			continue
		}
		if objectType == "" || asset.ObjectType == objectType {
			assets = append(assets, asset)
		}
	}
	start := 0
	if cursor := strings.TrimSpace(r.URL.Query().Get("cursor")); cursor != "" {
		for start < len(assets) && assets[start].ID <= cursor {
			start++
		}
	}
	if start > len(assets) {
		start = len(assets)
	}
	end := start + limit
	if end > len(assets) {
		end = len(assets)
	}
	nextCursor := ""
	if end < len(assets) {
		nextCursor = assets[end-1].ID
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": assets[start:end], "next_cursor": nextCursor})
}

type createObjectRequest struct {
	ProjectID   string            `json:"project_id"`
	ObjectType  string            `json:"object_type"`
	IdentityKey string            `json:"identity_key"`
	Name        string            `json:"name"`
	IP          string            `json:"ip"`
	Vendor      string            `json:"vendor"`
	OS          string            `json:"os"`
	Version     string            `json:"version"`
	Labels      map[string]string `json:"labels"`
}

// createObject is the single write entry for managed objects. The type must
// already be declared by a manifest, and identity_key drives idempotency.
func (s *Server) createObject(w http.ResponseWriter, r *http.Request) {
	if s.Storage == nil {
		writeError(w, apierrors.Internal, "storage is not configured")
		return
	}
	var request createObjectRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, apierrors.InvalidBody, "invalid JSON body")
		return
	}
	objectType := strings.TrimSpace(request.ObjectType)
	if objectType == "" {
		writeError(w, apierrors.InvalidBody, "object_type is required")
		return
	}
	if !s.declaredObjectType(objectType) {
		writeError(w, apierrors.ObjectTypeUnknown, "object type is not declared: "+objectType)
		return
	}
	identity := strings.TrimSpace(request.IdentityKey)
	if identity == "" {
		writeError(w, apierrors.InvalidBody, "identity_key is required")
		return
	}
	projectID := strings.TrimSpace(request.ProjectID)
	if objectType != "project" {
		var ok bool
		projectID, ok = s.validateProjectContext(w, r.Context(), projectID)
		if !ok {
			return
		}
	}
	now := time.Now().UTC()
	name := strings.TrimSpace(request.Name)
	if name == "" {
		name = identity
	}
	labels := request.Labels
	if labels == nil {
		labels = map[string]string{}
	}
	if objectType != "project" {
		labels["project_id"] = projectID
	}
	asset := storage.Asset{
		ProjectID:   projectID,
		ObjectType:  objectType,
		IdentityKey: identity,
		Name:        name,
		IP:          strings.TrimSpace(request.IP),
		Vendor:      strings.TrimSpace(request.Vendor),
		OS:          strings.TrimSpace(request.OS),
		Version:     strings.TrimSpace(request.Version),
		Labels:      labels,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.Storage.UpsertAsset(r.Context(), asset); err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	stored := asset
	assets, err := s.Storage.ListAssets(r.Context(), objectType)
	if err == nil {
		for _, item := range assets {
			if strings.EqualFold(item.IdentityKey, identity) {
				stored = item
				break
			}
		}
	}
	writeJSON(w, http.StatusCreated, map[string]any{"asset": stored})
}

func (s *Server) declaredObjectType(name string) bool {
	for _, node := range s.Registry.Nodes {
		for _, objectType := range node.ObjectTypes {
			if objectType.Name == name {
				return true
			}
		}
	}
	return false
}

// getObject returns one object with its registered associations.
func (s *Server) getObject(w http.ResponseWriter, r *http.Request) {
	if s.Storage == nil {
		writeError(w, apierrors.Internal, "storage is not configured")
		return
	}
	projectID, ok := s.validateProjectContext(w, r.Context(), projectIDFromQuery(r))
	if !ok {
		return
	}
	id := r.PathValue("id")
	asset, err := s.Storage.GetAsset(r.Context(), id)
	if errors.Is(err, storage.ErrNotFound) || (err == nil && !s.assetBelongsToProject(r.Context(), asset, projectID)) {
		writeError(w, apierrors.ObjectNotFound, "object not found")
		return
	}
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	associations, err := s.Storage.ListAssociations(r.Context(), id)
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	scoped := make([]storage.Association, 0, len(associations))
	for _, association := range associations {
		otherID := association.TargetID
		if otherID == id {
			otherID = association.SourceID
		}
		other, otherErr := s.Storage.GetAsset(r.Context(), otherID)
		if otherErr == nil && s.assetBelongsToProject(r.Context(), other, projectID) {
			scoped = append(scoped, association)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"asset": asset, "associations": scoped})
}

// objectTimeline returns the lifecycle events recorded for one object.
func (s *Server) objectTimeline(w http.ResponseWriter, r *http.Request) {
	if s.Storage == nil || s.Logs == nil {
		writeError(w, apierrors.Internal, "timeline is not configured")
		return
	}
	projectID, ok := s.validateProjectContext(w, r.Context(), projectIDFromQuery(r))
	if !ok {
		return
	}
	id := r.PathValue("id")
	asset, err := s.Storage.GetAsset(r.Context(), id)
	if errors.Is(err, storage.ErrNotFound) || (err == nil && !s.assetBelongsToProject(r.Context(), asset, projectID)) {
		writeError(w, apierrors.ObjectNotFound, "object not found")
		return
	}
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	entries, err := s.Logs.ListLogsByObject(r.Context(), asset.ObjectType, id)
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": entries})
}

// objectTypes lists the declarations loaded from module manifests.
func (s *Server) objectTypes(w http.ResponseWriter, _ *http.Request) {
	items := []registry.ObjectTypeRef{}
	for _, node := range s.Registry.Nodes {
		items = append(items, node.ObjectTypes...)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// relations lists the declared edges, including their discovery placement.
func (s *Server) relations(w http.ResponseWriter, _ *http.Request) {
	items := []registry.RelationRef{}
	for _, node := range s.Registry.Nodes {
		items = append(items, node.Relations...)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].SourceType != items[j].SourceType {
			return items[i].SourceType < items[j].SourceType
		}
		if items[i].TargetType != items[j].TargetType {
			return items[i].TargetType < items[j].TargetType
		}
		return items[i].Semantics < items[j].Semantics
	})
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
