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
	projectID, ok := s.validateProjectContext(w, r.Context(), projectIDFromQuery(r))
	if !ok {
		return
	}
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
	var items []runtime.Execution
	var err error
	if scoped, supported := s.Executions.(interface {
		ListProjectExecutions(context.Context, string, int) ([]runtime.Execution, error)
	}); supported {
		items, err = scoped.ListProjectExecutions(r.Context(), projectID, limit)
	} else {
		var all []runtime.Execution
		all, err = s.Executions.ListExecutions(r.Context(), 100)
		items = make([]runtime.Execution, 0, len(all))
		for _, item := range all {
			if item.ProjectID == projectID {
				items = append(items, item)
			}
		}
		if len(items) > limit {
			items = items[:limit]
		}
	}
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	if items == nil {
		items = []runtime.Execution{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": ""})
}

func (s *Server) cancelExecution(w http.ResponseWriter, r *http.Request) {
	projectID, ok := s.validateProjectContext(w, r.Context(), projectIDFromQuery(r))
	if !ok {
		return
	}
	execution, found := s.Engine.GetExecution(r.Context(), r.PathValue("id"))
	if !found || execution.ProjectID != projectID {
		writeError(w, apierrors.ExecutionNotFound, "execution not found")
		return
	}
	updated, err := s.Engine.CancelExecution(r.Context(), execution.ID)
	if err != nil {
		writeError(w, apierrors.ExecutionNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}
