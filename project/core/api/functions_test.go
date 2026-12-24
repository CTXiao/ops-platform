package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
)

func TestFunctionsAndOrchestrations(t *testing.T) {
	reg := &registry.Registry{
		Nodes: map[string]*registry.Node{
			"modules/net": {
				ID: "net", Kind: "service", Title: "Network",
				Functions: []registry.FunctionRef{{
					ID: "net.collect", Title: "Collect", ModuleID: "net",
					Handler:    registry.FunctionHandler{Type: "capability", ID: "net.collect"},
					SideEffect: "write", Mode: "async",
					Inputs:  []registry.FunctionField{{Name: "target", Type: "string", Required: true}},
					Outputs: []registry.FunctionField{{Name: "objects", Type: "object[]"}},
				}},
			},
			"orchestrations/landing/children/net": {
				ID: "landing.net", Kind: "orchestration", Title: "Net Landing",
				Workflow: &registry.Workflow{
					SchemaVersion: "1.0", ID: "landing.net", Title: "Net Landing",
					Inputs: []registry.WorkflowInput{{Name: "target", Type: "string", Required: true}},
					Steps:  []registry.WorkflowStep{{ID: "collect", Title: "Collect", Function: "net.collect", Group: "S2", Inputs: map[string]string{"target": "${inputs.target}"}, Outputs: []string{"objects"}}},
				},
			},
			"modules/disabled": {
				ID: "disabled", Kind: "service", Title: "Disabled",
				Functions: []registry.FunctionRef{{ID: "disabled.collect", Title: "Collect", ModuleID: "disabled"}},
			},
		},
		Capabilities: map[string]*registry.Feature{},
	}
	handler := NewRouter(runtime.NewEngine(), reg, t.TempDir(), AuthConfig{Bypass: true},
		WithEnabledModules(map[string]bool{"net": true, "landing.net": true}))
	for _, test := range []struct {
		path string
		want int
	}{
		{"/api/v1/functions", 1},
		{"/api/v1/orchestrations", 1},
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, test.path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, body = %s", test.path, rec.Code, rec.Body.String())
		}
		var body struct {
			Items []map[string]any `json:"items"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("%s decode: %v", test.path, err)
		}
		if len(body.Items) != test.want {
			t.Fatalf("%s items = %d, want %d: %+v", test.path, len(body.Items), test.want, body.Items)
		}
		if test.path == "/api/v1/functions" && body.Items[0]["id"] != "net.collect" {
			t.Fatalf("function = %+v", body.Items[0])
		}
		if test.path == "/api/v1/orchestrations" && body.Items[0]["id"] != "landing.net" {
			t.Fatalf("orchestration = %+v", body.Items[0])
		}
	}
}
