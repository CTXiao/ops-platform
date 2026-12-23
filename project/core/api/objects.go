package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	apierrors "ops-platform/platform/core/api/errors"
	"ops-platform/platform/core/api/storage"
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
