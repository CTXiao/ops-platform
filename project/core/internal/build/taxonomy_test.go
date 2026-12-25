package build

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanRejectsObjectTypeMissingCategory(t *testing.T) {
	root := t.TempDir()
	doc := registryModule("a", []any{map[string]any{"name": "server", "display_name": "Server", "identity": "serial"}}, nil)
	writeModule(t, root, "modules/a", doc)
	scanError(t, root, "category must match")
}

func TestScanRejectsObjectCategoryTitleConflict(t *testing.T) {
	root := t.TempDir()
	first := objectTypeDecl("server", "serial")
	second := objectTypeDecl("rack", "rack_code")
	second["category_title"] = "资源类"
	writeModule(t, root, "modules/a", registryModule("a", []any{first}, nil))
	writeModule(t, root, "modules/b", registryModule("b", []any{second}, nil))
	scanError(t, root, "title \"资源类\" conflicts")
}

func TestScanRejectsObjectCategoryOrderConflict(t *testing.T) {
	root := t.TempDir()
	first := objectTypeDecl("server", "serial")
	second := objectTypeDecl("rack", "rack_code")
	second["category_order"] = 20
	writeModule(t, root, "modules/a", registryModule("a", []any{first}, nil))
	writeModule(t, root, "modules/b", registryModule("b", []any{second}, nil))
	scanError(t, root, "order 20 conflicts")
}

func TestScanRejectsPaddedCategory(t *testing.T) {
	root := t.TempDir()
	decl := objectTypeDecl("server", "serial")
	decl["category"] = " resource "
	writeModule(t, root, "modules/a", registryModule("a", []any{decl}, nil))
	scanError(t, root, "category must not have surrounding whitespace")
}

func TestScanRejectsBlankObjectCategoryTitle(t *testing.T) {
	root := t.TempDir()
	decl := objectTypeDecl("server", "serial")
	decl["category_title"] = "   "
	writeModule(t, root, "modules/a", registryModule("a", []any{decl}, nil))
	scanError(t, root, "category_title is empty")
}

func TestScanRejectsInvalidObjectCategoryOrder(t *testing.T) {
	root := t.TempDir()
	decl := objectTypeDecl("server", "serial")
	decl["category_order"] = 0
	writeModule(t, root, "modules/a", registryModule("a", []any{decl}, nil))
	scanError(t, root, "category_order must be >= 1")
}

func TestScanRejectsReusedCategoryTitle(t *testing.T) {
	root := t.TempDir()
	first := objectTypeDecl("server", "serial")
	second := objectTypeDecl("rack", "rack_code")
	second["category"] = "rack_resource"
	writeModule(t, root, "modules/a", registryModule("a", []any{first}, nil))
	writeModule(t, root, "modules/b", registryModule("b", []any{second}, nil))
	scanError(t, root, "already used by category")
}

func TestScanRejectsFunctionCategoryTitleConflict(t *testing.T) {
	root := t.TempDir()
	first := baseModule("a", TypeService, nil, nil, nil)
	first["provides"].(map[string]any)["functions"] = []map[string]any{functionDecl("a.collect", "core", "system.api.list", "write", nil, nil)}
	secondFn := functionDecl("b.collect", "core", "system.api.list", "write", nil, nil)
	secondFn["category_title"] = "收集"
	second := baseModule("b", TypeService, nil, nil, nil)
	second["provides"].(map[string]any)["functions"] = []map[string]any{secondFn}
	writeModule(t, root, "modules/a", first)
	writeModule(t, root, "modules/b", second)
	scanError(t, root, "title \"收集\" conflicts")
}

func TestScanRejectsFunctionCategoryOrderConflict(t *testing.T) {
	root := t.TempDir()
	first := baseModule("a", TypeService, nil, nil, nil)
	first["provides"].(map[string]any)["functions"] = []map[string]any{functionDecl("a.collect", "core", "system.api.list", "write", nil, nil)}
	secondFn := functionDecl("b.collect", "core", "system.api.list", "write", nil, nil)
	secondFn["category_order"] = 30
	second := baseModule("b", TypeService, nil, nil, nil)
	second["provides"].(map[string]any)["functions"] = []map[string]any{secondFn}
	writeModule(t, root, "modules/a", first)
	writeModule(t, root, "modules/b", second)
	scanError(t, root, "order 30 conflicts")
}

func TestScanRejectsUnknownFunctionSubjectType(t *testing.T) {
	root := t.TempDir()
	doc := baseModule("a", TypeService, nil, nil, nil)
	fn := functionDecl("a.collect", "core", "system.api.list", "write", nil, nil)
	fn["subject_types"] = []string{"missing_type"}
	doc["provides"].(map[string]any)["functions"] = []map[string]any{fn}
	writeModule(t, root, "modules/a", doc)
	scanError(t, root, "subject type \"missing_type\" is not declared")
}

func TestScanRejectsUnknownFunctionAudience(t *testing.T) {
	root := t.TempDir()
	doc := baseModule("a", TypeService, nil, nil, nil)
	fn := functionDecl("a.collect", "core", "system.api.list", "write", nil, nil)
	fn["audience"] = "admin"
	doc["provides"].(map[string]any)["functions"] = []map[string]any{fn}
	writeModule(t, root, "modules/a", doc)
	scanError(t, root, "audience must be tool, reference, or internal")
}

func TestScanRejectsWorkflowCategoryConflictWithFunction(t *testing.T) {
	root := t.TempDir()
	writeOrchestration(t, root, "k8s", "cert", nil)
	path := filepath.Join(root, "orchestrations", "k8s", "children", "cert", "workflow.yaml")
	raw := "schema_version: \"1.0\"\nid: k8s.cert\ntitle: Test\ncategory: change\ncategory_title: 变更\ncategory_order: 30\nsubject_types: []\naction_scope: onboarding\ninputs: []\nsteps:\n  - id: health\n    title: Health\n    function: k8s.cert.health\n    outputs: [ok]\n"
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatalf("write workflow: %v", err)
	}
	scanError(t, root, "title \"变更\" conflicts")
}

func TestScanRejectsWorkflowUnknownSubjectType(t *testing.T) {
	root := t.TempDir()
	writeOrchestration(t, root, "k8s", "cert", nil)
	path := filepath.Join(root, "orchestrations", "k8s", "children", "cert", "workflow.yaml")
	raw := "schema_version: \"1.0\"\nid: k8s.cert\ntitle: Test\ncategory: change\ncategory_title: 变更操作\ncategory_order: 30\nsubject_types: [missing_type]\naction_scope: onboarding\ninputs: []\nsteps:\n  - id: health\n    title: Health\n    function: k8s.cert.health\n    outputs: [ok]\n"
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatalf("write workflow: %v", err)
	}
	scanError(t, root, "workflow.subject_types: subject type \"missing_type\" is not declared")
}

func TestScanRejectsMissingFunctionSubjectTypes(t *testing.T) {
	root := t.TempDir()
	doc := baseModule("a", TypeService, nil, nil, nil)
	fn := functionDecl("a.collect", "core", "system.api.list", "write", nil, nil)
	delete(fn, "subject_types")
	doc["provides"].(map[string]any)["functions"] = []map[string]any{fn}
	writeModule(t, root, "modules/a", doc)
	scanError(t, root, "subject_types is required")
}

func TestScanRejectsMissingWorkflowSubjectTypes(t *testing.T) {
	root := t.TempDir()
	writeOrchestration(t, root, "k8s", "cert", nil)
	path := filepath.Join(root, "orchestrations", "k8s", "children", "cert", "workflow.yaml")
	raw := "schema_version: \"1.0\"\nid: k8s.cert\ntitle: Test\ncategory: change\ncategory_title: 变更操作\ncategory_order: 30\ninputs: []\nsteps:\n  - id: health\n    title: Health\n    function: k8s.cert.health\n    outputs: [ok]\n"
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatalf("write workflow: %v", err)
	}
	scanError(t, root, "workflow: subject_types is required")
}
