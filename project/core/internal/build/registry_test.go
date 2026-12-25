package build

import (
	"testing"
)

func objectTypeDecl(name, identity string) map[string]any {
	return map[string]any{"name": name, "display_name": name, "identity": identity, "category": "resource", "category_title": "资源", "category_order": 10}
}

func relationDecl(source, target, semantics, cardinality string, order int) map[string]any {
	value := map[string]any{
		"source_type": source,
		"target_type": target,
		"semantics":   semantics,
		"cardinality": cardinality,
	}
	if order > 0 {
		value["discovery"] = map[string]any{"scenario": "server-bmc", "order": order, "capability": "a.step"}
	}
	return value
}

func registryModule(id string, types []any, relations []any) map[string]any {
	doc := baseModule(id, TypeService, nil, nil, nil)
	provides := doc["provides"].(map[string]any)
	provides["object_types"] = types
	provides["capabilities"] = []string{id + ".step"}
	doc["relations"] = relations
	return doc
}

func TestScanRejectsDuplicateObjectType(t *testing.T) {
	root := t.TempDir()
	writeModule(t, root, "modules/a", registryModule("a", []any{objectTypeDecl("server", "serial")}, nil))
	writeModule(t, root, "modules/b", registryModule("b", []any{objectTypeDecl("server", "serial")}, nil))
	scanError(t, root, "declared by both")
}

func TestScanRejectsRelationWithUnknownTarget(t *testing.T) {
	root := t.TempDir()
	doc := registryModule("a", []any{objectTypeDecl("server", "serial")}, []any{
		relationDecl("server", "rack", "located_in", "many_to_one", 0),
	})
	writeModule(t, root, "modules/a", doc)
	scanError(t, root, "target type")
}

func TestScanRejectsDuplicateRelation(t *testing.T) {
	root := t.TempDir()
	relation := relationDecl("server", "os", "runs", "one_to_one", 0)
	writeModule(t, root, "modules/a", registryModule("a", []any{objectTypeDecl("server", "serial"), objectTypeDecl("os", "hostname")}, []any{relation}))
	writeModule(t, root, "modules/b", registryModule("b", nil, []any{relation}))
	scanError(t, root, "already declared")
}

func TestScanRejectsDiscoveryOrderGap(t *testing.T) {
	root := t.TempDir()
	doc := registryModule("a",
		[]any{objectTypeDecl("server", "serial"), objectTypeDecl("os", "hostname"), objectTypeDecl("mysql", "host_port")},
		[]any{
			relationDecl("server", "os", "runs", "one_to_one", 1),
			relationDecl("server", "mysql", "runs", "one_to_many", 3),
		})
	writeModule(t, root, "modules/a", doc)
	scanError(t, root, "contiguous")
}
