package build

import "testing"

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

func TestScanRejectsReusedCategoryTitle(t *testing.T) {
	root := t.TempDir()
	first := objectTypeDecl("server", "serial")
	second := objectTypeDecl("rack", "rack_code")
	second["category"] = "rack_resource"
	writeModule(t, root, "modules/a", registryModule("a", []any{first}, nil))
	writeModule(t, root, "modules/b", registryModule("b", []any{second}, nil))
	scanError(t, root, "already used by category")
}
