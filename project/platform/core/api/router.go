package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"ops-platform/platform/core/registry"
	"ops-platform/platform/core/runtime"
)

type Server struct {
	Engine   *runtime.Engine
	Registry *registry.Registry
	WebDir   string
}

func NewRouter(engine *runtime.Engine, registry *registry.Registry, webDir string, auth AuthConfig) http.Handler {
	server := &Server{Engine: engine, Registry: registry, WebDir: webDir}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", server.health)
	mux.HandleFunc("GET /api/v1/capabilities", server.capabilities)
	mux.HandleFunc("POST /api/v1/tasks", server.createTask)
	mux.HandleFunc("GET /api/v1/tasks/{id}", server.getTask)
	mux.HandleFunc("GET /api/v1/tasks/{id}/events", server.taskEvents)
	mux.Handle("/", http.FileServer(http.Dir(webDir)))
	return auth.Wrap(mux)
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":       "ok",
		"capabilities": len(s.Registry.Capabilities),
		"nodes":        len(s.Registry.Nodes),
	})
}

func (s *Server) capabilities(w http.ResponseWriter, _ *http.Request) {
	items := make([]map[string]any, 0, len(s.Registry.Capabilities))
	for _, id := range s.Registry.CapabilityIDs() {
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

type createTaskRequest struct {
	Type  string `json:"type"`
	Title string `json:"title"`
}

func (s *Server) createTask(w http.ResponseWriter, r *http.Request) {
	var request createTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if request.Type == "" {
		request.Type = "inspection"
	}
	if request.Title == "" {
		request.Title = "新建任务"
	}
	created, err := s.Engine.Create(r.Context(), request.Type, request.Title)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) getTask(w http.ResponseWriter, r *http.Request) {
	found, ok := s.Engine.Get(r.Context(), r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	writeJSON(w, http.StatusOK, found)
}

func (s *Server) taskEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	events, cancel, err := s.Engine.Subscribe(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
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
			fmt.Fprintf(w, "event: task\ndata: %s\n\n", payload)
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

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
