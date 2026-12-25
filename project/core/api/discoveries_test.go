package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
	capregistry "ops-platform/platform/core/internal/capabilities"
	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
	"ops-platform/platform/core/internal/store"
)

type noopHandler struct{}

func (noopHandler) Handle(context.Context, capapi.Request) (capapi.Result, error) {
	return capapi.Result{Summary: "ok"}, nil
}

func discoveryRouter(t *testing.T) http.Handler {
	t.Helper()
	reg := &registry.Registry{
		Nodes: map[string]*registry.Node{
			"modules/os": {
				ID: "os",
				Relations: []registry.RelationRef{
					{Scenario: "server-os", Order: 1, SourceType: "os", TargetType: "server", Capability: "os.inventory", Semantics: "runs_on"},
				},
			},
		},
		Capabilities: map[string]*registry.Feature{},
	}
	memory := store.NewMemoryStore()
	seedMemoryProject(t, memory)
	engine := runtime.NewEngine(memory)
	caps := capregistry.New()
	if err := caps.Register("os.inventory", noopHandler{}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	engine.SetHandlers(caps)
	return NewRouter(engine, reg, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory))
}

func TestCreateDiscoveryUsesDeclaredOrder(t *testing.T) {
	handler := discoveryRouter(t)
	body := bytes.NewBufferString(`{"project_id":"project-1","scenario":"server-os","input":{"host":"10.0.0.1"}}`)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/discoveries", body))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var created runtime.Execution
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(created.Stages) != 1 || created.Stages[0].Tasks[0].CapabilityID != "os.inventory" {
		t.Fatalf("unexpected plan: %+v", created.Stages)
	}
}

func TestCreateDiscoveryRejectsUnknownScenario(t *testing.T) {
	handler := discoveryRouter(t)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/discoveries", bytes.NewBufferString(`{"project_id":"project-1","scenario":"ghost"}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Code != "discovery.unknown_scenario" {
		t.Fatalf("code = %q", body.Code)
	}
}

type recorder struct {
	mu     sync.Mutex
	inputs [][]byte
	output any
}

func (r *recorder) Handle(_ context.Context, request capapi.Request) (capapi.Result, error) {
	r.mu.Lock()
	r.inputs = append(r.inputs, append([]byte(nil), request.Input...))
	r.mu.Unlock()
	return capapi.Result{Output: r.output, Summary: "ok"}, nil
}

func (r *recorder) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.inputs)
}

func (r *recorder) last() []byte {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.inputs) == 0 {
		return nil
	}
	return r.inputs[len(r.inputs)-1]
}

func TestDiscoveryPassesPreviousOutput(t *testing.T) {
	reg := &registry.Registry{
		Nodes: map[string]*registry.Node{
			"modules/os": {
				ID: "os",
				Relations: []registry.RelationRef{
					{Scenario: "chain", Order: 1, SourceType: "os", TargetType: "server", Capability: "a.step"},
					{Scenario: "chain", Order: 2, SourceType: "server", TargetType: "os", Capability: "b.step"},
				},
			},
		},
		Capabilities: map[string]*registry.Feature{},
	}
	memory := store.NewMemoryStore()
	seedMemoryProject(t, memory)
	engine := runtime.NewEngine(memory)
	caps := capregistry.New()
	first := &recorder{output: map[string]any{"from": "a"}}
	second := &recorder{}
	if err := caps.Register("a.step", first); err != nil {
		t.Fatalf("Register first: %v", err)
	}
	if err := caps.Register("b.step", second); err != nil {
		t.Fatalf("Register second: %v", err)
	}
	engine.SetHandlers(caps)
	handler := NewRouter(engine, reg, t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/discoveries", bytes.NewBufferString(`{"project_id":"project-1","scenario":"chain","input":{"host":"10.0.0.1"}}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	deadline := time.Now().Add(3 * time.Second)
	for second.count() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if second.count() == 0 {
		t.Fatal("second step never ran")
	}
	var input map[string]any
	if err := json.Unmarshal(second.last(), &input); err != nil {
		t.Fatalf("decode second input: %v", err)
	}
	if input["host"] != "10.0.0.1" {
		t.Fatalf("original input lost: %+v", input)
	}
	previous, ok := input["previous"].(map[string]any)
	if !ok || previous["from"] != "a" {
		t.Fatalf("previous = %+v", input["previous"])
	}
	if first.count() != 1 {
		t.Fatalf("first ran %d times", first.count())
	}
}
