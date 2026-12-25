package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
)

func TestModulesAndWorkflowsRespectEnabled(t *testing.T) {
	parent := "modules/net"
	reg := &registry.Registry{
		Nodes: map[string]*registry.Node{
			"modules/net": {
				ID:       "net",
				Kind:     "group",
				Title:    "Network",
				Children: []string{"net.huawei"},
			},
			"modules/net/children/huawei": {
				ID:     "net.huawei",
				Kind:   "adapter",
				Title:  "Huawei",
				Parent: &parent,
			},
			"orchestrations/k8s/children/cert": {
				ID:    "k8s.cert",
				Kind:  "orchestration",
				Title: "Cert",
				Workflow: &registry.Workflow{
					SchemaVersion: "1.0",
					ID:            "k8s.cert",
					Title:         "Cert",
					Steps: []registry.WorkflowStep{
						{ID: "precheck", Title: "Precheck", Capability: "k8s.cert.replace"},
					},
				},
			},
		},
		Capabilities: map[string]*registry.Feature{},
	}
	handler := NewRouter(runtime.NewEngine(), reg, t.TempDir(), AuthConfig{Bypass: true},
		WithEnabledModules(map[string]bool{"net": true, "net.huawei": true, "k8s.cert": true}))

	moduleRec := httptest.NewRecorder()
	handler.ServeHTTP(moduleRec, httptest.NewRequest(http.MethodGet, "/api/v1/modules", nil))
	if moduleRec.Code != http.StatusOK {
		t.Fatalf("modules status = %d, body = %s", moduleRec.Code, moduleRec.Body.String())
	}
	var modules struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(moduleRec.Body.Bytes(), &modules); err != nil {
		t.Fatalf("decode modules: %v", err)
	}
	if len(modules.Items) != 3 {
		t.Fatalf("modules = %d, want 3: %+v", len(modules.Items), modules.Items)
	}
	childFound := false
	for _, item := range modules.Items {
		if item["id"] == "net.huawei" {
			childFound = true
			if item["parent"] != "net" {
				t.Fatalf("child parent = %v, want net", item["parent"])
			}
		}
	}
	if !childFound {
		t.Fatal("net.huawei missing from modules")
	}

	workflowRec := httptest.NewRecorder()
	handler.ServeHTTP(workflowRec, httptest.NewRequest(http.MethodGet, "/api/v1/workflows", nil))
	if workflowRec.Code != http.StatusOK {
		t.Fatalf("workflows status = %d, body = %s", workflowRec.Code, workflowRec.Body.String())
	}
	var workflows struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(workflowRec.Body.Bytes(), &workflows); err != nil {
		t.Fatalf("decode workflows: %v", err)
	}
	if len(workflows.Items) != 1 || workflows.Items[0]["id"] != "k8s.cert" {
		t.Fatalf("workflows = %+v", workflows.Items)
	}
}

func TestWorkflowsHiddenWhenModuleDisabled(t *testing.T) {
	reg := &registry.Registry{
		Nodes: map[string]*registry.Node{
			"orchestrations/k8s/children/cert": {
				ID:    "k8s.cert",
				Kind:  "orchestration",
				Title: "Cert",
				Workflow: &registry.Workflow{
					SchemaVersion: "1.0",
					ID:            "k8s.cert",
					Title:         "Cert",
					Steps:         []registry.WorkflowStep{{ID: "precheck", Title: "Precheck", Capability: "k8s.cert.replace"}},
				},
			},
		},
		Capabilities: map[string]*registry.Feature{},
	}
	handler := NewRouter(runtime.NewEngine(), reg, t.TempDir(), AuthConfig{Bypass: true},
		WithEnabledModules(map[string]bool{"net": true}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/workflows", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var body struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Items) != 0 {
		t.Fatalf("disabled workflow leaked: %+v", body.Items)
	}
}

func TestModulesFilterDisabledChildren(t *testing.T) {
	reg := &registry.Registry{
		Nodes: map[string]*registry.Node{
			"modules/net": {
				ID:       "net",
				Kind:     "group",
				Title:    "Network",
				Children: []string{"net.huawei"},
			},
			"modules/net/children/huawei": {
				ID:     "net.huawei",
				Kind:   "adapter",
				Title:  "Huawei",
				Parent: func() *string { value := "modules/net"; return &value }(),
			},
		},
		Capabilities: map[string]*registry.Feature{},
	}
	handler := NewRouter(runtime.NewEngine(), reg, t.TempDir(), AuthConfig{Bypass: true},
		WithEnabledModules(map[string]bool{"net": true}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/modules", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Items) != 1 || body.Items[0]["id"] != "net" {
		t.Fatalf("items = %+v", body.Items)
	}
	children, _ := body.Items[0]["children"].([]any)
	if len(children) != 0 {
		t.Fatalf("disabled child leaked: %+v", body.Items[0]["children"])
	}
}

func TestModulesPagination(t *testing.T) {
	reg := &registry.Registry{
		Nodes: map[string]*registry.Node{
			"modules/a": {ID: "a", Kind: "group", Title: "A"},
			"modules/b": {ID: "b", Kind: "group", Title: "B"},
			"modules/c": {ID: "c", Kind: "group", Title: "C"},
		},
		Capabilities: map[string]*registry.Feature{},
	}
	handler := NewRouter(runtime.NewEngine(), reg, t.TempDir(), AuthConfig{Bypass: true})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/modules?limit=2", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var body struct {
		Items      []map[string]any `json:"items"`
		NextCursor string           `json:"next_cursor"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Items) != 2 || body.Items[0]["id"] != "a" || body.NextCursor != "b" {
		t.Fatalf("page = %+v next = %q", body.Items, body.NextCursor)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/modules?limit=2&cursor=b", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("second status = %d", rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode second: %v", err)
	}
	if len(body.Items) != 1 || body.Items[0]["id"] != "c" || body.NextCursor != "" {
		t.Fatalf("second page = %+v next = %q", body.Items, body.NextCursor)
	}
}

func TestUIFragmentsRespectEnabled(t *testing.T) {
	parent := "modules/net"
	reg := &registry.Registry{
		Nodes: map[string]*registry.Node{
			"modules/net": {ID: "net", Kind: "group", Title: "Network", Children: []string{"net.huawei"}},
			"modules/net/children/huawei": {
				ID:     "net.huawei",
				Kind:   "adapter",
				Title:  "Huawei",
				Parent: &parent,
			},
		},
		Capabilities: map[string]*registry.Feature{},
	}
	handler := NewRouter(runtime.NewEngine(), reg, t.TempDir(), AuthConfig{Bypass: true},
		WithEnabledModules(map[string]bool{"net": true}),
		WithUIFragments([]UIFragment{
			{Module: "net", ObjectType: "network_device", Slots: map[string]any{"object.card": map[string]any{"fields": []string{"vendor"}}}},
			{Module: "net.huawei", Extends: "net", ObjectType: "network_device", Slots: map[string]any{}},
		}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/ui/fragments", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Items) != 1 || body.Items[0]["module"] != "net" {
		t.Fatalf("fragments = %+v", body.Items)
	}
}
