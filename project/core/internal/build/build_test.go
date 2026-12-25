package build

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func baseModule(id, typ string, parent any, children, capabilities []string) map[string]any {
	if children == nil {
		children = []string{}
	}
	if capabilities == nil {
		capabilities = []string{}
	}
	return map[string]any{
		"schema_version": "1.0",
		"id":             id,
		"type":           typ,
		"version":        "1.0.0",
		"display_name":   id,
		"parent":         parent,
		"depends_on": map[string]any{
			"modules":   []string{},
			"contracts": []string{},
			"platform":  ">=1.0.0",
		},
		"provides": map[string]any{"capabilities": capabilities},
		"compatibility": map[string]any{
			"object_types": []string{},
			"vendors":      []string{},
			"models":       []string{},
			"os_versions":  []string{},
		},
		"entries":  map[string]string{"docs": "docs"},
		"children": children,
	}
}

func writeModule(t *testing.T, root, rel string, doc map[string]any) string {
	t.Helper()
	return writeModuleOpt(t, root, rel, doc, true)
}

func writeModuleOpt(t *testing.T, root, rel string, doc map[string]any, materialize bool) string {
	t.Helper()
	dir := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "module.json"), raw, 0o644); err != nil {
		t.Fatalf("write module.json: %v", err)
	}
	// Modules with capabilities always carry fixtures next to module.json.
	if provides, ok := doc["provides"].(map[string]any); ok {
		if capabilities, ok := provides["capabilities"].([]string); ok && len(capabilities) > 0 {
			fixtures := map[string]any{"capabilities": map[string]any{}}
			for _, capability := range capabilities {
				fixtures["capabilities"].(map[string]any)[capability] = map[string]any{"input": map[string]any{}}
			}
			rawFixtures, marshalErr := json.MarshalIndent(fixtures, "", "  ")
			if marshalErr != nil {
				t.Fatalf("marshal fixtures: %v", marshalErr)
			}
			if writeErr := os.WriteFile(filepath.Join(dir, "fixtures.json"), rawFixtures, 0o644); writeErr != nil {
				t.Fatalf("write fixtures: %v", writeErr)
			}
		}
	}
	if materialize {
		if entries, ok := doc["entries"].(map[string]string); ok {
			for _, entry := range entries {
				ensureEntry(t, dir, entry)
			}
		}
	}
	return dir
}

func ensureEntry(t *testing.T, dir, rel string) {
	t.Helper()
	target := filepath.Join(dir, filepath.FromSlash(rel))
	if _, err := os.Stat(target); err == nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatalf("mkdir entry: %v", err)
	}
	if err := os.WriteFile(target, nil, 0o644); err != nil {
		t.Fatalf("write entry: %v", err)
	}
}

func scanError(t *testing.T, root, want string) {
	t.Helper()
	_, err := Scan(root)
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("err = %v, want %q", err, want)
	}
}

func writeOrchestration(t *testing.T, root, context, name string, mutate func(map[string]any)) {
	t.Helper()
	group := baseModule(context, TypeGroup, nil, []string{context + "." + name}, nil)
	writeModule(t, root, "orchestrations/"+context, group)
	child := baseModule(context+"."+name, TypeOrchestration, context, nil, nil)
	child["entries"] = map[string]string{"workflow": "workflow.yaml"}
	functionID := context + "." + name + ".health"
	child["provides"] = map[string]any{
		"capabilities": []string{},
		"functions": []map[string]any{{
			"id": functionID, "title": "Health",
			"handler":  map[string]any{"type": "core", "id": "system.api.list"},
			"category": "change", "category_title": "变更操作", "category_order": 30,
			"subject_types": []string{}, "audience": "reference",
			"side_effect": "read",
			"outputs":     []map[string]any{{"name": "ok", "type": "boolean"}},
		}},
	}
	if mutate != nil {
		mutate(child)
	}
	dir := writeModule(t, root, "orchestrations/"+context+"/children/"+name, child)
	workflow := fmt.Sprintf("schema_version: \"1.0\"\nid: %s.%s\ntitle: Test\ncategory: change\ncategory_title: 变更操作\ncategory_order: 30\nsubject_types: []\naction_scope: onboarding\ninputs: []\nsteps:\n  - id: health\n    title: Health\n    function: %s\n    outputs: [ok]\n", context, name, functionID)
	if err := os.WriteFile(filepath.Join(dir, "workflow.yaml"), []byte(workflow), 0o644); err != nil {
		t.Fatalf("write workflow: %v", err)
	}
}

func TestScanValidTree(t *testing.T) {
	root := t.TempDir()
	netDoc := baseModule("net", TypeGroup, nil, []string{"net.huawei"}, []string{"net.device.get_version"})
	writeModule(t, root, "modules/net", netDoc)
	childDoc := baseModule("net.huawei", TypeAdapter, "net", nil, []string{"net.device.get_version"})
	childDoc["depends_on"] = map[string]any{"modules": []string{"net"}, "contracts": []string{"net.device@1.x"}, "platform": ">=1.0.0"}
	childDoc["entries"] = map[string]string{"backend": "backend/register.go"}
	writeModule(t, root, "modules/net/children/huawei", childDoc)

	plan, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(plan.Modules) != 2 {
		t.Fatalf("modules = %d, want 2", len(plan.Modules))
	}
	if got := strings.Join(plan.Order, ","); got != "net,net.huawei" {
		t.Fatalf("order = %q", got)
	}
	if owners := plan.Capabilities["net.device.get_version"]; len(owners) != 2 {
		t.Fatalf("owners = %v, want 2", owners)
	}
}

func TestScanValidOrchestration(t *testing.T) {
	root := t.TempDir()
	writeOrchestration(t, root, "k8s", "cert", nil)
	plan, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(plan.Modules) != 2 {
		t.Fatalf("modules = %d, want 2", len(plan.Modules))
	}
	if got := strings.Join(plan.Order, ","); got != "k8s,k8s.cert" {
		t.Fatalf("order = %q", got)
	}
}

func TestScanTopLevelOrchestrationRejected(t *testing.T) {
	root := t.TempDir()
	doc := baseModule("cert", TypeOrchestration, nil, nil, nil)
	doc["entries"] = map[string]string{"workflow": "workflow.yaml"}
	writeModule(t, root, "orchestrations/cert", doc)
	scanError(t, root, "orchestration must be at orchestrations/")
}

func TestScanOrchestrationWrongNesting(t *testing.T) {
	root := t.TempDir()
	group := baseModule("k8s", TypeGroup, nil, []string{"k8s.cert"}, nil)
	writeModule(t, root, "orchestrations/k8s", group)
	child := baseModule("k8s.cert", TypeOrchestration, "k8s", nil, nil)
	child["entries"] = map[string]string{"workflow": "workflow.yaml"}
	writeModule(t, root, "orchestrations/k8s/cert", child)
	scanError(t, root, "orchestration must be at orchestrations/")
}

func TestScanOrchestrationMissingParent(t *testing.T) {
	root := t.TempDir()
	child := baseModule("k8s.cert", TypeOrchestration, "k8s", nil, nil)
	child["entries"] = map[string]string{"workflow": "workflow.yaml"}
	writeModule(t, root, "orchestrations/k8s/children/cert", child)
	scanError(t, root, "is not a loaded module")
}

func TestScanOrchestrationParentNotGroup(t *testing.T) {
	root := t.TempDir()
	parent := baseModule("k8s", TypeService, nil, []string{"k8s.cert"}, nil)
	writeModule(t, root, "orchestrations/k8s", parent)
	child := baseModule("k8s.cert", TypeOrchestration, "k8s", nil, nil)
	child["entries"] = map[string]string{"workflow": "workflow.yaml"}
	writeModule(t, root, "orchestrations/k8s/children/cert", child)
	scanError(t, root, "must be type group")
}

func TestScanOrchestrationNoCapabilities(t *testing.T) {
	root := t.TempDir()
	writeOrchestration(t, root, "k8s", "cert", func(child map[string]any) {
		child["provides"] = map[string]any{"capabilities": []string{"cert.replace"}}
	})
	scanError(t, root, "must not declare capabilities")
}

func TestScanMissingField(t *testing.T) {
	root := t.TempDir()
	doc := baseModule("net", TypeGroup, nil, nil, nil)
	delete(doc, "display_name")
	writeModule(t, root, "modules/net", doc)
	scanError(t, root, "display_name")
}

func TestScanInvalidType(t *testing.T) {
	root := t.TempDir()
	writeModule(t, root, "modules/net", baseModule("net", "plugin", nil, nil, nil))
	scanError(t, root, "type")
}

func TestScanIDPathMismatch(t *testing.T) {
	root := t.TempDir()
	writeModule(t, root, "modules/net", baseModule("other", TypeGroup, nil, nil, nil))
	scanError(t, root, "does not match")
}

func TestScanMissingEntry(t *testing.T) {
	root := t.TempDir()
	doc := baseModule("net", TypeGroup, nil, nil, nil)
	doc["entries"] = map[string]string{"backend": "backend/missing.go"}
	writeModuleOpt(t, root, "modules/net", doc, false)
	scanError(t, root, "does not exist")
}

func TestScanEntriesEmpty(t *testing.T) {
	root := t.TempDir()
	doc := baseModule("net", TypeGroup, nil, nil, nil)
	doc["entries"] = map[string]string{}
	writeModule(t, root, "modules/net", doc)
	scanError(t, root, "must not be empty")
}

func TestScanEntriesBadKey(t *testing.T) {
	root := t.TempDir()
	doc := baseModule("net", TypeGroup, nil, nil, nil)
	doc["entries"] = map[string]string{"parsers": "parsers"}
	writeModule(t, root, "modules/net", doc)
	scanError(t, root, "not an allowed entry")
}

func TestScanOrchestrationMissingWorkflow(t *testing.T) {
	root := t.TempDir()
	writeOrchestration(t, root, "k8s", "cert", func(child map[string]any) {
		child["entries"] = map[string]string{"docs": "docs"}
	})
	scanError(t, root, "entries.workflow")
}

func TestScanOrchestrationWorkflowExtension(t *testing.T) {
	root := t.TempDir()
	writeOrchestration(t, root, "k8s", "cert", func(child map[string]any) {
		child["entries"] = map[string]string{"workflow": "workflow.json"}
	})
	scanError(t, root, ".yaml")
}

func TestScanCompatibilityMissingKey(t *testing.T) {
	root := t.TempDir()
	doc := baseModule("net", TypeGroup, nil, nil, nil)
	compatibility := doc["compatibility"].(map[string]any)
	delete(compatibility, "models")
	writeModule(t, root, "modules/net", doc)
	scanError(t, root, "compatibility.models")
}

func TestScanCompatibilityEmptyItem(t *testing.T) {
	root := t.TempDir()
	doc := baseModule("net", TypeGroup, nil, nil, nil)
	compatibility := doc["compatibility"].(map[string]any)
	compatibility["vendors"] = []string{""}
	writeModule(t, root, "modules/net", doc)
	scanError(t, root, "empty string")
}

func TestScanInvalidCapabilityID(t *testing.T) {
	root := t.TempDir()
	writeModule(t, root, "modules/net", baseModule("net", TypeGroup, nil, nil, []string{"Bad"}))
	scanError(t, root, "invalid capability id")
}

func TestScanMissingParent(t *testing.T) {
	root := t.TempDir()
	writeModule(t, root, "modules/net/children/huawei", baseModule("net.huawei", TypeAdapter, "net", nil, nil))
	scanError(t, root, "parent")
}

func TestScanInvalidContract(t *testing.T) {
	root := t.TempDir()
	doc := baseModule("net", TypeGroup, nil, nil, nil)
	doc["depends_on"] = map[string]any{"modules": []string{}, "contracts": []string{"net.device@1"}, "platform": ">=1.0.0"}
	writeModule(t, root, "modules/net", doc)
	scanError(t, root, "invalid contract")
}

func TestScanAdapterOverlap(t *testing.T) {
	root := t.TempDir()
	first := baseModule("a", TypeAdapter, nil, nil, []string{"x.y"})
	first["compatibility"] = map[string]any{"object_types": []string{}, "vendors": []string{"huawei"}, "models": []string{}, "os_versions": []string{}}
	writeModule(t, root, "modules/a", first)
	second := baseModule("b", TypeAdapter, nil, nil, []string{"x.y"})
	second["compatibility"] = map[string]any{"object_types": []string{}, "vendors": []string{"huawei"}, "models": []string{}, "os_versions": []string{}}
	writeModule(t, root, "modules/b", second)
	scanError(t, root, "overlapping adapters")
}

func TestScanAdapterDisjoint(t *testing.T) {
	root := t.TempDir()
	first := baseModule("a", TypeAdapter, nil, nil, []string{"x.y"})
	first["compatibility"] = map[string]any{"object_types": []string{}, "vendors": []string{"huawei"}, "models": []string{}, "os_versions": []string{}}
	writeModule(t, root, "modules/a", first)
	second := baseModule("b", TypeAdapter, nil, nil, []string{"x.y"})
	second["compatibility"] = map[string]any{"object_types": []string{}, "vendors": []string{"h3c"}, "models": []string{}, "os_versions": []string{}}
	writeModule(t, root, "modules/b", second)
	if _, err := Scan(root); err != nil {
		t.Fatalf("Scan: %v", err)
	}
}

func TestScanChildrenMissingDirectory(t *testing.T) {
	root := t.TempDir()
	writeModule(t, root, "modules/net", baseModule("net", TypeGroup, nil, []string{"net.huawei"}, nil))
	scanError(t, root, "missing")
}

func TestScanChildrenNotListed(t *testing.T) {
	root := t.TempDir()
	writeModule(t, root, "modules/net", baseModule("net", TypeGroup, nil, nil, nil))
	writeModule(t, root, "modules/net/children/huawei", baseModule("net.huawei", TypeAdapter, "net", nil, nil))
	scanError(t, root, "not listed")
}

func TestScanDuplicateID(t *testing.T) {
	root := t.TempDir()
	writeModule(t, root, "modules/dup", baseModule("dup", TypeGroup, nil, nil, nil))
	writeModule(t, root, "packages/dup", baseModule("dup", TypeService, nil, nil, nil))
	scanError(t, root, "duplicate module id")
}

func TestScanDuplicateContract(t *testing.T) {
	root := t.TempDir()
	writeModule(t, root, "modules/a", baseModule("a", TypeGroup, nil, nil, []string{"x.y"}))
	writeModule(t, root, "modules/b", baseModule("b", TypeGroup, nil, nil, []string{"x.y"}))
	scanError(t, root, "declared as a contract")
}

func TestScanOrchestrationContextGroup(t *testing.T) {
	root := t.TempDir()
	group := baseModule("k8s", TypeGroup, nil, []string{"k8s.cert"}, nil)
	writeModule(t, root, "orchestrations/k8s", group)
	child := baseModule("k8s.cert", TypeOrchestration, "k8s", nil, nil)
	child["entries"] = map[string]string{"workflow": "workflow.yaml"}
	child["depends_on"] = map[string]any{"modules": []string{"k8s"}, "contracts": []string{}, "platform": ">=1.0.0"}
	child["provides"] = map[string]any{
		"capabilities": []string{},
		"functions": []map[string]any{{
			"id": "k8s.cert.health", "title": "Health",
			"handler":  map[string]any{"type": "core", "id": "system.api.list"},
			"category": "change", "category_title": "变更操作", "category_order": 30,
			"subject_types": []string{}, "audience": "reference",
			"side_effect": "read",
			"outputs":     []map[string]any{{"name": "ok", "type": "boolean"}},
		}},
	}
	dir := writeModule(t, root, "orchestrations/k8s/children/cert", child)
	if err := os.WriteFile(filepath.Join(dir, "workflow.yaml"), []byte("schema_version: \"1.0\"\nid: k8s.cert\ntitle: Test\ncategory: change\ncategory_title: 变更操作\ncategory_order: 30\nsubject_types: []\naction_scope: onboarding\ninputs: []\nsteps:\n  - id: health\n    title: Health\n    function: k8s.cert.health\n    outputs: [ok]\n"), 0o644); err != nil {
		t.Fatalf("write workflow: %v", err)
	}

	plan, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if got := strings.Join(plan.Order, ","); got != "k8s,k8s.cert" {
		t.Fatalf("order = %q", got)
	}
	if len(plan.Modules) != 2 {
		t.Fatalf("modules = %d, want 2", len(plan.Modules))
	}
}

func TestScanRejectsPathField(t *testing.T) {
	root := t.TempDir()
	doc := baseModule("net", TypeGroup, nil, nil, nil)
	doc["path"] = "modules/net"
	writeModule(t, root, "modules/net", doc)
	scanError(t, root, "path is derived")
}

func TestScanUnknownField(t *testing.T) {
	root := t.TempDir()
	doc := baseModule("net", TypeGroup, nil, nil, nil)
	doc["mystery"] = true
	writeModule(t, root, "modules/net", doc)
	scanError(t, root, "unknown field")
}
func TestScanAcceptsRootNamedDist(t *testing.T) {
	root := t.TempDir()
	dist := filepath.Join(root, "dist")
	group := baseModule("net", TypeGroup, nil, []string{}, []string{"net.device.get_version"})
	group["entries"] = map[string]string{"docs": "docs"}
	writeModule(t, dist, "modules/net", group)
	plan, err := Scan(dist)
	if err != nil {
		t.Fatalf("Scan(dist): %v", err)
	}
	if len(plan.Modules) != 1 {
		t.Fatalf("modules = %d, want 1", len(plan.Modules))
	}
}

func TestScanRejectsPackagedMarkerInSourceTree(t *testing.T) {
	root := t.TempDir()
	service := baseModule("bmc", TypeService, nil, []string{}, []string{"bmc.inventory"})
	service["entries"] = map[string]string{"backend": "backend/register.go", "docs": "docs"}
	service["packaged"] = true
	dir := writeModuleOpt(t, root, "modules/bmc", service, false)
	ensureEntry(t, dir, "docs")
	_, err := Scan(root)
	if err == nil || !strings.Contains(err.Error(), "packaged=true is only valid") {
		t.Fatalf("err = %v, want packaged rejection", err)
	}
}

func TestScanPackagedAcceptsCompiledEntries(t *testing.T) {
	root := t.TempDir()
	service := baseModule("bmc", TypeService, nil, []string{}, []string{"bmc.inventory"})
	service["entries"] = map[string]string{"backend": "backend/register.go", "docs": "docs"}
	service["packaged"] = true
	dir := writeModuleOpt(t, root, "modules/bmc", service, false)
	ensureEntry(t, dir, "docs")
	if _, err := ScanPackaged(root); err != nil {
		t.Fatalf("ScanPackaged: %v", err)
	}
}
func TestScanRejectsChildWithoutParentPrefix(t *testing.T) {
	root := t.TempDir()
	group := baseModule("server", TypeGroup, nil, []string{"bmc"}, []string{})
	writeModule(t, root, "modules/server", group)
	child := baseModule("bmc", TypeService, ptr("server"), []string{}, []string{"server.bmc.inventory"})
	writeModule(t, root, "modules/server/children/bmc", child)
	_, err := Scan(root)
	if err == nil || !strings.Contains(err.Error(), "must be prefixed") {
		t.Fatalf("err = %v, want prefix error", err)
	}
}

func ptr(value string) *string { return &value }
func TestSatisfies(t *testing.T) {
	cases := []struct {
		version    string
		constraint string
		want       bool
	}{
		{"1.2.3", ">=1.0.0", true},
		{"0.9.0", ">=1.0.0", false},
		{"1.0.0", ">1.0.0", false},
		{"1.0.0", "<=1.0.0", true},
		{"1.0.0", "=1.0.0", true},
		{"1.0.0", "1.0.0", true},
		{"1.0.0", "", true},
		{"bad", ">=1.0.0", false},
	}
	for _, testCase := range cases {
		if got := Satisfies(testCase.version, testCase.constraint); got != testCase.want {
			t.Fatalf("Satisfies(%q, %q) = %v, want %v", testCase.version, testCase.constraint, got, testCase.want)
		}
	}
}

func TestScanRejectsUnsatisfiedPlatform(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "platform.json"), []byte(`{"version":"0.5.0"}`), 0o644); err != nil {
		t.Fatalf("write platform: %v", err)
	}
	module := baseModule("svc", TypeService, nil, []string{}, []string{"svc.info"})
	writeModule(t, root, "modules/svc", module)
	_, err := Scan(root)
	if err == nil || !strings.Contains(err.Error(), "depends_on.platform") {
		t.Fatalf("err = %v, want platform mismatch", err)
	}
}
