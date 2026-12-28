package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	accessapi "ops-platform/platform/core/api/access"
	apierrors "ops-platform/platform/core/api/errors"
	"ops-platform/platform/core/api/landing"
	"ops-platform/platform/core/api/storage"
	"ops-platform/platform/core/internal/logging"
	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
)

type Server struct {
	Engine         *runtime.Engine
	Registry       *registry.Registry
	Storage        storage.Store
	Artifacts      ArtifactReader
	Executions     ExecutionReader
	Landing        landing.Repository
	Access         *accessapi.Service
	Transfer       transferStore
	WebDir         string
	Logger         *logging.Logger
	Logs           LogReader
	Version        string
	EnabledModules map[string]bool
	UIFragments    []UIFragment
	runSlots       chan struct{}
	targetLocks    sync.Map
}

// WithAccess enables project-scoped target-side access configuration.
func WithAccess(service *accessapi.Service) Option {
	return func(s *Server) { s.Access = service }
}

// WithTransfer enables backend-owned project configuration export/import.
func WithTransfer(store transferStore) Option {
	return func(s *Server) { s.Transfer = store }
}

// WithStorage enables the read-only object endpoints.
func WithStorage(objectStore storage.Store) Option {
	return func(s *Server) { s.Storage = objectStore }
}

// WithVersion exposes the platform version on /healthz.
func WithVersion(version string) Option {
	return func(s *Server) { s.Version = version }
}

// WithEnabledModules limits registry views to the modules enabled by the start
// manifest. An empty set means all loaded modules are enabled.
func WithEnabledModules(enabled map[string]bool) Option {
	return func(s *Server) { s.EnabledModules = enabled }
}

// Option configures optional server collaborators.
type Option func(*Server)

// LogReader is the only storage capability the API needs; implementations live outside.
type LogReader interface {
	ListLogsByTrace(ctx context.Context, traceID string) ([]logging.Envelope, error)
	ListLogsByObject(ctx context.Context, objectType, objectID string) ([]logging.Envelope, error)
}

// WithLogging enables access logs and the trace endpoint.
func WithLogging(logger *logging.Logger, logs LogReader) Option {
	return func(s *Server) {
		s.Logger = logger
		s.Logs = logs
	}
}

func NewRouter(engine *runtime.Engine, registry *registry.Registry, webDir string, auth AuthConfig, options ...Option) http.Handler {
	server := &Server{Engine: engine, Registry: registry, WebDir: webDir, runSlots: make(chan struct{}, 8)}
	for _, option := range options {
		option(server)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", server.health)
	mux.HandleFunc("GET /api/v1/projects", server.listProjects)
	mux.HandleFunc("POST /api/v1/projects", server.createProject)
	mux.HandleFunc("POST /api/v1/projects/imports", server.importProjectTransfer)
	mux.HandleFunc("POST /api/v1/projects/{id}/exports", server.exportProjectTransfer)
	mux.HandleFunc("GET /api/v1/projects/{id}", server.getLanding)
	mux.HandleFunc("GET /api/v1/projects/{id}/landing", server.getLanding)
	mux.HandleFunc("GET /api/v1/projects/{id}/evidence", server.listEvidence)
	mux.HandleFunc("POST /api/v1/projects/{id}/evidence", server.createEvidence)
	mux.HandleFunc("GET /api/v1/projects/{id}/candidates", server.listCandidates)
	mux.HandleFunc("GET /api/v1/projects/{id}/actions", server.projectActions)
	mux.HandleFunc("POST /api/v1/projects/{id}/refreshes", server.refreshLanding)
	mux.HandleFunc("GET /api/v1/access/catalog", server.accessCatalogHandler)
	mux.HandleFunc("GET /api/v1/projects/{id}/access", server.getAccessConfig)
	mux.HandleFunc("PUT /api/v1/projects/{id}/access/ranges", server.replaceAccessRanges)
	mux.HandleFunc("POST /api/v1/projects/{id}/access/credentials", server.createAccessCredential)
	mux.HandleFunc("PUT /api/v1/projects/{id}/access/credentials/{credential_id}", server.updateAccessCredential)
	mux.HandleFunc("DELETE /api/v1/projects/{id}/access/credentials/{credential_id}", server.deleteAccessCredential)
	mux.HandleFunc("GET /api/v1/projects/{id}/onboarding/plan", server.getOnboardingPlan)
	mux.HandleFunc("POST /api/v1/projects/{id}/onboarding/runs", server.startOnboardingRun)
	mux.HandleFunc("POST /api/v1/projects/{id}/onboarding/runs/{run_id}/retry", server.retryOnboardingRun)
	mux.HandleFunc("PATCH /api/v1/candidates/{id}", server.updateCandidate)
	mux.HandleFunc("GET /api/v1/capabilities", server.capabilities)
	mux.HandleFunc("GET /api/v1/modules", server.modules)
	mux.HandleFunc("GET /api/v1/workflows", server.workflows)
	mux.HandleFunc("GET /api/v1/functions", server.functions)
	mux.HandleFunc("POST /api/v1/functions/{id}/runs", server.runFunction)
	mux.HandleFunc("GET /api/v1/orchestrations", server.orchestrations)
	mux.HandleFunc("POST /api/v1/orchestrations/{id}/runs", server.runOrchestration)
	mux.HandleFunc("GET /api/v1/ui/fragments", server.uiFragments)
	mux.HandleFunc("GET /api/v1/objects", server.listObjects)
	mux.HandleFunc("POST /api/v1/objects", server.createObject)
	mux.HandleFunc("GET /api/v1/objects/{id}", server.getObject)
	mux.HandleFunc("GET /api/v1/objects/{id}/timeline", server.objectTimeline)
	mux.HandleFunc("GET /api/v1/executions/{id}/artifacts", server.executionArtifacts)
	mux.HandleFunc("GET /api/v1/artifacts/{id}", server.downloadArtifact)
	mux.HandleFunc("POST /api/v1/associations", server.createAssociation)
	mux.HandleFunc("GET /api/v1/object-types", server.objectTypes)
	mux.HandleFunc("GET /api/v1/relations", server.relations)
	mux.HandleFunc("POST /api/v1/executions", server.createExecution)
	mux.HandleFunc("GET /api/v1/executions", server.listExecutions)
	mux.HandleFunc("POST /api/v1/discoveries", server.createDiscovery)
	mux.HandleFunc("GET /api/v1/executions/{id}", server.getExecution)
	mux.HandleFunc("POST /api/v1/executions/{id}/cancel", server.cancelExecution)
	mux.HandleFunc("GET /api/v1/executions/{id}/events", server.executionEvents)
	mux.HandleFunc("GET /api/v1/traces/{id}", server.getTrace)
	mux.Handle("/", http.FileServer(http.Dir(webDir)))
	return server.accessLog(auth.Wrap(mux))
}

func (s *Server) enabledCapabilityIDs() []string {
	ids := make([]string, 0, len(s.Registry.Capabilities))
	for _, id := range s.Registry.CapabilityIDs() {
		if s.Engine.RegisteredCapability(id) {
			ids = append(ids, id)
		}
	}
	return ids
}

func (s *Server) moduleEnabled(id string) bool {
	if len(s.EnabledModules) == 0 {
		return true
	}
	return s.EnabledModules[id]
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":       "ok",
		"version":      s.Version,
		"capabilities": len(s.enabledCapabilityIDs()),
		"nodes":        len(s.Registry.Nodes),
	})
}

func (s *Server) capabilities(w http.ResponseWriter, _ *http.Request) {
	ids := s.enabledCapabilityIDs()
	items := make([]map[string]any, 0, len(ids))
	for _, id := range ids {
		capability := s.Registry.Capabilities[id]
		items = append(items, map[string]any{
			"id":       capability.ID,
			"title":    capability.Title,
			"mode":     capability.Mode,
			"progress": capability.Progress,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

type createExecutionRequest struct {
	ProjectID    string          `json:"project_id"`
	Type         string          `json:"type"`
	Title        string          `json:"title"`
	TargetObject string          `json:"target_object"`
	CapabilityID string          `json:"capability_id"`
	Input        json.RawMessage `json:"input"`
	TimeoutMS    int             `json:"timeout_ms"`
}

func (s *Server) createExecution(w http.ResponseWriter, r *http.Request) {
	var request createExecutionRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, apierrors.InvalidBody, "invalid JSON body")
		return
	}
	projectID, ok := s.validateProjectContext(w, r.Context(), request.ProjectID)
	if !ok {
		return
	}
	if request.Type == "" {
		request.Type = "inspection"
	}
	if request.Title == "" {
		request.Title = "新建执行"
	}
	operator, _ := IdentityFromContext(r.Context())
	capabilityID := strings.TrimSpace(request.CapabilityID)
	if capabilityID != "" {
		if !s.Engine.RegisteredCapability(capabilityID) {
			writeError(w, apierrors.CapabilityDisabled, "capability not enabled: "+capabilityID)
			return
		}
	}
	created, err := s.Engine.CreateExecution(r.Context(), runtime.CreateOptions{
		Type:         request.Type,
		Title:        request.Title,
		Operator:     operator,
		ProjectID:    projectID,
		TargetObject: request.TargetObject,
	})
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	w.Header().Set("X-Execution-Id", created.ID)
	if capabilityID != "" {
		action := created.Stages[0].Tasks[0].Actions[0]
		action.Name = capabilityID
		traceID := traceIDFromContext(r.Context())
		timeout := time.Duration(request.TimeoutMS) * time.Millisecond
		// Run asynchronously: the POST returns the execution id immediately.
		inputPayload := withProjectInput(request.Input, projectID)
		sideEffect := s.capabilitySideEffect(capabilityID)
		go func() {
			release, slotErr := s.acquireRunSlot(context.Background())
			if slotErr != nil {
				return
			}
			defer release()
			if sideEffect == "write" {
				unlock := s.lockTarget(projectID, inputTarget(inputPayload, request.TargetObject))
				defer unlock()
			}
			_ = s.Engine.RunAction(context.Background(), runtime.ActionRequest{
				ExecutionID:  created.ID,
				TraceID:      traceID,
				ParentSpanID: spanIDFromContext(r.Context()),
				ActionID:     action.ID,
				ModuleID:     s.Registry.CapabilityOwner(capabilityID),
				CapabilityID: capabilityID,
				Input:        inputPayload,
				Timeout:      timeout,
				Attempt:      1,
				MaxAttempts:  1,
				Actor:        operator,
			})
		}()
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) capabilitySideEffect(capabilityID string) string {
	for _, function := range s.Registry.Functions {
		if function.Handler.Type == "capability" && function.Handler.ID == capabilityID {
			return function.SideEffect
		}
	}
	return ""
}

func (s *Server) getExecution(w http.ResponseWriter, r *http.Request) {
	projectID, valid := s.validateProjectContext(w, r.Context(), projectIDFromQuery(r))
	if !valid {
		return
	}
	found, ok := s.Engine.GetExecution(r.Context(), r.PathValue("id"))
	if ok && found.ProjectID != projectID {
		writeError(w, apierrors.ExecutionNotFound, "execution not found")
		return
	}
	if !ok {
		writeError(w, apierrors.ExecutionNotFound, "execution not found")
		return
	}
	writeJSON(w, http.StatusOK, found)
}

func (s *Server) executionEvents(w http.ResponseWriter, r *http.Request) {
	projectID, valid := s.validateProjectContext(w, r.Context(), projectIDFromQuery(r))
	if !valid {
		return
	}
	if !s.executionBelongsToProject(r.Context(), r.PathValue("id"), projectID) {
		writeError(w, apierrors.ExecutionNotFound, "execution not found")
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, apierrors.StreamUnsupported, "streaming unsupported")
		return
	}
	events, cancel, err := s.Engine.Subscribe(r.PathValue("id"))
	if err != nil {
		writeError(w, apierrors.ExecutionNotFound, err.Error())
		return
	}
	defer cancel()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()

	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case event, open := <-events:
			if !open {
				return
			}
			payload, marshalErr := json.Marshal(event)
			if marshalErr != nil {
				continue
			}
			fmt.Fprintf(w, "event: execution\ndata: %s\n\n", payload)
			flusher.Flush()
		case <-heartbeat.C:
			fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, code apierrors.Code, message string) {
	writeJSON(w, apierrors.Status(code), apierrors.Response{Error: message, Code: code})
}

// accessLog assigns a trace id, records one access entry and exposes the id.
func (s *Server) accessLog(next http.Handler) http.Handler {
	if s.Logger == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		traceID := strings.TrimSpace(r.Header.Get("X-Trace-Id"))
		if traceID == "" {
			traceID = logging.NewTraceID()
		}
		w.Header().Set("X-Trace-Id", traceID)
		spanID := logging.NewSpanID()
		ctx := context.WithValue(r.Context(), traceIDKey{}, traceID)
		r = r.WithContext(context.WithValue(ctx, spanIDKey{}, spanID))
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		started := time.Now()
		next.ServeHTTP(recorder, r)
		actor, _ := IdentityFromContext(r.Context())
		executionID := recorder.Header().Get("X-Execution-Id")
		entry := logging.Envelope{
			ExecutionID: executionID,
			SpanID:      spanID,
			Level:       logging.LevelInfo,
			Kind:        logging.KindAccess,
			TraceID:     traceID,
			Module:      "core.api",
			Actor:       actor,
			Message:     r.Method + " " + r.URL.Path,
			DurationMS:  time.Since(started).Milliseconds(),
			RemoteIP:    clientIP(r),
			UserAgent:   r.UserAgent(),
			Attrs: map[string]any{
				"method": r.Method,
				"path":   r.URL.Path,
				"status": recorder.status,
			},
		}
		if recorder.status >= http.StatusInternalServerError {
			entry.Level = logging.LevelError
		}
		s.Logger.Log(r.Context(), entry)
	})
}

type traceIDKey struct{}

type spanIDKey struct{}

// traceIDFromContext returns the middleware-assigned trace id.
func traceIDFromContext(ctx context.Context) string {
	if value, ok := ctx.Value(traceIDKey{}).(string); ok {
		return value
	}
	return ""
}

// spanIDFromContext returns the entrance span id, which parents downstream work.
func spanIDFromContext(ctx context.Context) string {
	if value, ok := ctx.Value(spanIDKey{}).(string); ok {
		return value
	}
	return ""
}

// clientIP prefers the proxy header so logs stay useful behind a reverse proxy.
func clientIP(r *http.Request) string {
	if forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); forwarded != "" {
		if index := strings.IndexByte(forwarded, ','); index >= 0 {
			return strings.TrimSpace(forwarded[:index])
		}
		return forwarded
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (s *Server) getTrace(w http.ResponseWriter, r *http.Request) {
	if s.Logs == nil {
		writeError(w, apierrors.TraceDisabled, "trace log not enabled")
		return
	}
	entries, err := s.Logs.ListLogsByTrace(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	if len(entries) == 0 {
		writeError(w, apierrors.TraceNotFound, "trace not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"trace_id": r.PathValue("id"),
		"tree":     logging.BuildTree(entries),
	})
}
