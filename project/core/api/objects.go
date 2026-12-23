package api

import (
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"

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
	assets, err := s.Storage.ListAssets(r.Context(), objectType)
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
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

// getObject returns one object with its registered associations.
func (s *Server) getObject(w http.ResponseWriter, r *http.Request) {
	if s.Storage == nil {
		writeError(w, apierrors.Internal, "storage is not configured")
		return
	}
	id := r.PathValue("id")
	asset, err := s.Storage.GetAsset(r.Context(), id)
	if errors.Is(err, storage.ErrNotFound) {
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
	writeJSON(w, http.StatusOK, map[string]any{"asset": asset, "associations": associations})
}

// objectTimeline returns the lifecycle events recorded for one object.
func (s *Server) objectTimeline(w http.ResponseWriter, r *http.Request) {
	if s.Storage == nil || s.Logs == nil {
		writeError(w, apierrors.Internal, "timeline is not configured")
		return
	}
	id := r.PathValue("id")
	asset, err := s.Storage.GetAsset(r.Context(), id)
	if errors.Is(err, storage.ErrNotFound) {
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
