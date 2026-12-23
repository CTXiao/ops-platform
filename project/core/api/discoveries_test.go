package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	capapi "ops-platform/platform/core/api/capabilities"
	capregistry "ops-platform/platform/core/internal/capabilities"
	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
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
	engine := runtime.NewEngine()
	caps := capregistry.New()
	if err := caps.Register("os.inventory", noopHandler{}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	engine.SetHandlers(caps)
	return NewRouter(engine, reg, t.TempDir(), AuthConfig{Bypass: true})
}

func TestCreateDiscoveryUsesDeclaredOrder(t *testing.T) {
	handler := discoveryRouter(t)
	body := bytes.NewBufferString(`{"scenario":"server-os","input":{"host":"10.0.0.1"}}`)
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
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/discoveries", bytes.NewBufferString(`{"scenario":"ghost"}`)))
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
