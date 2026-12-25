package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	accessapi "ops-platform/platform/core/api/access"
	apierrors "ops-platform/platform/core/api/errors"
)

type accessConfigResponse struct {
	RangeTypes      []accessapi.RangeType      `json:"range_types"`
	CredentialTypes []accessapi.CredentialType `json:"credential_types"`
	Sources         []accessapi.SourceRef      `json:"sources"`
	Collectors      []accessapi.CollectorDecl  `json:"collectors"`
	Credentials     []accessapi.CredentialView `json:"credentials"`
	Ranges          []accessapi.Range          `json:"ranges"`
}

func (s *Server) accessCatalogHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.accessCatalog())
}

func (s *Server) writeAccessError(w http.ResponseWriter, err error) {
	if errors.Is(err, accessapi.ErrNotFound) {
		writeError(w, apierrors.AccessNotFound, "access record not found")
		return
	}
	if errors.Is(err, context.Canceled) {
		return
	}
	writeError(w, apierrors.InvalidBody, err.Error())
}

func (s *Server) loadAccessConfig(ctx context.Context, projectID string) (accessConfigResponse, error) {
	if s.Access == nil {
		return accessConfigResponse{}, errors.New("access configuration is not configured")
	}
	catalog := s.accessCatalog()
	types := catalog.CredentialTypes
	credentials, err := s.Access.ListCredentials(ctx, projectID, types)
	if err != nil {
		return accessConfigResponse{}, err
	}
	ranges, err := s.Access.ListRanges(ctx, projectID)
	if err != nil {
		return accessConfigResponse{}, err
	}
	return accessConfigResponse{RangeTypes: catalog.RangeTypes, CredentialTypes: types, Sources: catalog.Sources, Collectors: catalog.Collectors, Credentials: credentials, Ranges: ranges}, nil
}

func (s *Server) writeAccessConfig(w http.ResponseWriter, ctx context.Context, projectID string) {
	config, err := s.loadAccessConfig(ctx, projectID)
	if err != nil {
		s.writeAccessError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, config)
}

func (s *Server) getAccessConfig(w http.ResponseWriter, r *http.Request) {
	projectID, ok := s.validateProjectContext(w, r.Context(), r.PathValue("id"))
	if !ok {
		return
	}
	s.writeAccessConfig(w, r.Context(), projectID)
}

func (s *Server) replaceAccessRanges(w http.ResponseWriter, r *http.Request) {
	projectID, ok := s.validateProjectContext(w, r.Context(), r.PathValue("id"))
	if !ok {
		return
	}
	if s.Access == nil {
		writeError(w, apierrors.Internal, "access configuration is not configured")
		return
	}
	var request struct {
		Ranges []accessapi.RangeInput `json:"ranges"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, apierrors.InvalidBody, "invalid JSON body")
		return
	}
	if _, err := s.Access.ReplaceRanges(r.Context(), projectID, request.Ranges, s.configSource()); err != nil {
		s.writeAccessError(w, err)
		return
	}
	s.writeAccessConfig(w, r.Context(), projectID)
}

func (s *Server) createAccessCredential(w http.ResponseWriter, r *http.Request) {
	projectID, ok := s.validateProjectContext(w, r.Context(), r.PathValue("id"))
	if !ok {
		return
	}
	if s.Access == nil {
		writeError(w, apierrors.Internal, "access configuration is not configured")
		return
	}
	var input accessapi.CredentialInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, apierrors.InvalidBody, "invalid JSON body")
		return
	}
	view, err := s.Access.UpsertCredential(r.Context(), projectID, "", input, s.credentialTypes(), s.configSource())
	if err != nil {
		s.writeAccessError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"credential": view})
}

func (s *Server) updateAccessCredential(w http.ResponseWriter, r *http.Request) {
	projectID, ok := s.validateProjectContext(w, r.Context(), r.PathValue("id"))
	if !ok {
		return
	}
	if s.Access == nil {
		writeError(w, apierrors.Internal, "access configuration is not configured")
		return
	}
	var input accessapi.CredentialInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, apierrors.InvalidBody, "invalid JSON body")
		return
	}
	id := strings.TrimSpace(r.PathValue("credential_id"))
	view, err := s.Access.UpsertCredential(r.Context(), projectID, id, input, s.credentialTypes(), s.configSource())
	if err != nil {
		s.writeAccessError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"credential": view})
}

func (s *Server) deleteAccessCredential(w http.ResponseWriter, r *http.Request) {
	projectID, ok := s.validateProjectContext(w, r.Context(), r.PathValue("id"))
	if !ok {
		return
	}
	if s.Access == nil {
		writeError(w, apierrors.Internal, "access configuration is not configured")
		return
	}
	if err := s.Access.DeleteCredential(r.Context(), projectID, strings.TrimSpace(r.PathValue("credential_id"))); err != nil {
		s.writeAccessError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
