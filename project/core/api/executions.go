package api

import (
	"context"
	"net/http"
	"strconv"

	apierrors "ops-platform/platform/core/api/errors"
	"ops-platform/platform/core/internal/runtime"
)

// ExecutionReader lists recent executions from durable storage.
type ExecutionReader interface {
	ListExecutions(ctx context.Context, limit int) ([]runtime.Execution, error)
}

// WithExecutions enables the execution history listing.
func WithExecutions(reader ExecutionReader) Option {
	return func(s *Server) { s.Executions = reader }
}

func (s *Server) listExecutions(w http.ResponseWriter, r *http.Request) {
	if s.Executions == nil {
		writeError(w, apierrors.Internal, "execution storage is not configured")
		return
	}
	limit := 50
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			writeError(w, apierrors.InvalidBody, "limit must be a positive integer")
			return
		}
		if parsed > 100 {
			parsed = 100
		}
		limit = parsed
	}
	items, err := s.Executions.ListExecutions(r.Context(), limit)
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": ""})
}
