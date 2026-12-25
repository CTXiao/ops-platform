package build

import (
	"os"
	"path/filepath"
	"testing"
)

func functionDecl(id, handlerType, handlerID, sideEffect string, inputs, outputs []map[string]any) map[string]any {
	return map[string]any{
		"id": id, "title": id,
		"handler":  map[string]any{"type": handlerType, "id": handlerID},
		"category": "collection", "category_title": "采集", "category_order": 20,
		"subject_types": []string{}, "audience": "reference",
		"side_effect": sideEffect,
		"inputs":      inputs, "outputs": outputs,
	}
}

func TestScanValidFunction(t *testing.T) {
	root := t.TempDir()
	doc := baseModule("net", TypeGroup, nil, nil, []string{"net.device.get_version"})
	doc["provides"].(map[string]any)["functions"] = []map[string]any{
		functionDecl("net.device.collect", "capability", "net.device.get_version", "write",
			[]map[string]any{{"name": "target", "type": "string", "required": true}},
			[]map[string]any{{"name": "objects", "type": "object[]"}}),
	}
	writeModule(t, root, "modules/net", doc)
	plan, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if plan.Functions["net.device.collect"] != "net" {
		t.Fatalf("functions = %+v", plan.Functions)
	}
}

func TestScanRejectsDuplicateFunction(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"a", "b"} {
		doc := baseModule(name, "service", nil, nil, nil)
		doc["provides"].(map[string]any)["functions"] = []map[string]any{
			functionDecl("shared.function", "core", "system.api.list", "read", nil, nil),
		}
		writeModule(t, root, "modules/"+name, doc)
	}
	scanError(t, root, "duplicate function id")
}

func TestScanRejectsUnknownFunctionHandler(t *testing.T) {
	root := t.TempDir()
	doc := baseModule("net", "service", nil, nil, nil)
	doc["provides"].(map[string]any)["functions"] = []map[string]any{
		functionDecl("net.collect", "capability", "net.missing", "write", nil, nil),
	}
	writeModule(t, root, "modules/net", doc)
	scanError(t, root, "handler capability")
}

func TestScanRejectsUnknownFunctionFieldType(t *testing.T) {
	root := t.TempDir()
	doc := baseModule("net", "service", nil, nil, nil)
	doc["provides"].(map[string]any)["functions"] = []map[string]any{
		functionDecl("net.collect", "core", "system.api.list", "read",
			[]map[string]any{{"name": "target", "type": "ip_address"}}, nil),
	}
	writeModule(t, root, "modules/net", doc)
	scanError(t, root, "unknown type")
}

func TestScanRejectsBadWorkflowMapping(t *testing.T) {
	root := t.TempDir()
	group := baseModule("k8s", TypeGroup, nil, []string{"k8s.cert"}, nil)
	writeModule(t, root, "orchestrations/k8s", group)
	child := baseModule("k8s.cert", TypeOrchestration, "k8s", nil, nil)
	child["entries"] = map[string]string{"workflow": "workflow.yaml"}
	child["provides"] = map[string]any{"capabilities": []string{}, "functions": []map[string]any{
		functionDecl("k8s.cert.health", "core", "system.api.list", "read",
			[]map[string]any{{"name": "target", "type": "string"}},
			[]map[string]any{{"name": "ok", "type": "boolean"}}),
	}}
	dir := writeModule(t, root, "orchestrations/k8s/children/cert", child)
	workflow := "schema_version: \"1.0\"\nid: k8s.cert\ntitle: T\ncategory: change\ncategory_title: 变更操作\ncategory_order: 30\nsubject_types: []\naction_scope: onboarding\ninputs:\n  - {name: target, type: string}\nsteps:\n  - id: health\n    title: H\n    function: k8s.cert.health\n    inputs:\n      target: \"${steps.missing.outputs.ok}\"\n"
	if err := os.WriteFile(filepath.Join(dir, "workflow.yaml"), []byte(workflow), 0o644); err != nil {
		t.Fatalf("write workflow: %v", err)
	}
	scanError(t, root, "unknown step")
}

func TestScanRejectsDestructiveFunctionWithoutConfirm(t *testing.T) {
	root := t.TempDir()
	group := baseModule("k8s", TypeGroup, nil, []string{"k8s.cert"}, nil)
	writeModule(t, root, "orchestrations/k8s", group)
	child := baseModule("k8s.cert", TypeOrchestration, "k8s", nil, nil)
	child["entries"] = map[string]string{"workflow": "workflow.yaml"}
	child["provides"] = map[string]any{"capabilities": []string{}, "functions": []map[string]any{
		functionDecl("k8s.cert.wipe", "core", "system.baseline.confirm", "destructive", nil, nil),
	}}
	dir := writeModule(t, root, "orchestrations/k8s/children/cert", child)
	workflow := "schema_version: \"1.0\"\nid: k8s.cert\ntitle: T\ncategory: change\ncategory_title: 变更操作\ncategory_order: 30\nsubject_types: []\naction_scope: onboarding\ninputs: []\nsteps:\n  - id: wipe\n    title: Wipe\n    function: k8s.cert.wipe\n"
	if err := os.WriteFile(filepath.Join(dir, "workflow.yaml"), []byte(workflow), 0o644); err != nil {
		t.Fatalf("write workflow: %v", err)
	}
	scanError(t, root, "must set confirm")
}
