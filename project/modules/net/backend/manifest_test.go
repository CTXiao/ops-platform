package backend

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func loadJSONMap(t *testing.T, path string) (map[string]any, string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var document map[string]any
	if err := decoder.Decode(&document); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return document, string(raw)
}

func asMap(t *testing.T, value any, label string) map[string]any {
	t.Helper()
	result, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("%s is %T, want object", label, value)
	}
	return result
}

func asSlice(t *testing.T, value any, label string) []any {
	t.Helper()
	result, ok := value.([]any)
	if !ok {
		t.Fatalf("%s is %T, want array", label, value)
	}
	return result
}

func asStrings(t *testing.T, value any, label string) []string {
	t.Helper()
	items := asSlice(t, value, label)
	result := make([]string, 0, len(items))
	for _, item := range items {
		text, ok := item.(string)
		if !ok {
			t.Fatalf("%s contains %T, want string", label, item)
		}
		result = append(result, text)
	}
	return result
}

func jsonNumber(t *testing.T, value any, label string) int {
	t.Helper()
	number, ok := value.(json.Number)
	if !ok {
		t.Fatalf("%s is %T, want number", label, value)
	}
	parsed, err := number.Int64()
	if err != nil {
		t.Fatalf("%s = %v: %v", label, number, err)
	}
	return int(parsed)
}

func TestModuleManifestDeclaresReadOnlyNetCollectContract(t *testing.T) {
	doc, raw := loadJSONMap(t, "../module.json")
	if doc["schema_version"] != "1.0" || doc["id"] != "net" || doc["type"] != "service" || doc["version"] != "1.0.0" {
		t.Errorf("module header = %v/%v/%v/%v", doc["schema_version"], doc["id"], doc["type"], doc["version"])
	}
	if parent, exists := doc["parent"]; !exists || parent != nil {
		t.Errorf("parent = %v (present=%v), want null", parent, exists)
	}
	if display, _ := doc["display_name"].(string); strings.TrimSpace(display) == "" {
		t.Errorf("display_name is empty")
	}
	depends := asMap(t, doc["depends_on"], "depends_on")
	if got := asStrings(t, depends["modules"], "depends_on.modules"); len(got) != 0 {
		t.Errorf("depends_on.modules = %v, want none", got)
	}
	if got := asStrings(t, depends["contracts"], "depends_on.contracts"); len(got) != 0 {
		t.Errorf("depends_on.contracts = %v, want none", got)
	}
	if depends["platform"] != ">=1.0.0" {
		t.Errorf("depends_on.platform = %v", depends["platform"])
	}
	if got := asStrings(t, doc["children"], "children"); len(got) != 0 {
		t.Errorf("children = %v, want none", got)
	}

	provides := asMap(t, doc["provides"], "provides")
	if got := asStrings(t, provides["capabilities"], "provides.capabilities"); !reflect.DeepEqual(got, []string{"net.inventory"}) {
		t.Errorf("capabilities = %v, want [net.inventory]", got)
	}
	functions := asSlice(t, provides["functions"], "provides.functions")
	if len(functions) != 1 {
		t.Fatalf("functions = %d, want 1", len(functions))
	}
	function := asMap(t, functions[0], "net.collect")
	for key, want := range map[string]string{
		"id": "net.collect", "title": "", "category": "collection", "category_title": "采集",
		"audience": "tool", "side_effect": "read", "mode": "async",
	} {
		got, _ := function[key].(string)
		if want == "" {
			if strings.TrimSpace(got) == "" {
				t.Errorf("function.%s is empty", key)
			}
			continue
		}
		if got != want {
			t.Errorf("function.%s = %q, want %q", key, got, want)
		}
	}
	if got := asStrings(t, function["subject_types"], "subject_types"); !reflect.DeepEqual(got, []string{"net_device"}) {
		t.Errorf("subject_types = %v, want [net_device]", got)
	}
	if got := jsonNumber(t, function["category_order"], "category_order"); got != 20 {
		t.Errorf("function category_order = %d, want 20", got)
	}
	handler := asMap(t, function["handler"], "handler")
	if handler["type"] != "capability" || handler["id"] != "net.inventory" {
		t.Errorf("handler = %v", handler)
	}

	inputs := map[string]map[string]any{}
	for _, item := range asSlice(t, function["inputs"], "function.inputs") {
		field := asMap(t, item, "function.inputs[]")
		name, _ := field["name"].(string)
		inputs[name] = field
	}
	for _, name := range []string{"project_id", "credential_id", "target", "observed", "observed_at", "source"} {
		if _, ok := inputs[name]; !ok {
			t.Errorf("function.inputs lacks %q", name)
		}
	}
	if inputs["project_id"]["type"] != "project_id" || inputs["project_id"]["required"] != true {
		t.Errorf("project_id input = %v", inputs["project_id"])
	}
	if inputs["credential_id"]["type"] != "credential_id" {
		t.Errorf("credential_id input type = %v", inputs["credential_id"]["type"])
	}
	if required, _ := inputs["credential_id"]["required"].(bool); required {
		t.Errorf("credential_id must be optional")
	}
	if inputs["target"]["type"] != "string" {
		t.Errorf("target input type = %v", inputs["target"]["type"])
	}
	if inputs["observed"]["type"] != "object" || inputs["observed"]["required"] != true {
		t.Errorf("observed input = %v", inputs["observed"])
	}
	sourceEnum := asStrings(t, inputs["source"]["enum"], "source.enum")
	if !reflect.DeepEqual(sourceEnum, []string{"observed", "synthetic"}) {
		t.Errorf("source enum = %v", sourceEnum)
	}

	outputs := map[string]map[string]any{}
	for _, item := range asSlice(t, function["outputs"], "function.outputs") {
		field := asMap(t, item, "function.outputs[]")
		name, _ := field["name"].(string)
		outputs[name] = field
	}
	for name, wantType := range map[string]string{
		"status": "enum", "observed_at": "string", "objects": "object[]",
		"relations": "relation[]", "evidence": "evidence_id[]", "capabilities": "array",
	} {
		field, ok := outputs[name]
		if !ok {
			t.Errorf("function.outputs lacks %q", name)
			continue
		}
		if field["type"] != wantType {
			t.Errorf("output %s type = %v, want %s", name, field["type"], wantType)
		}
	}
	statusEnum := asStrings(t, outputs["status"]["enum"], "status.enum")
	wantStatuses := []string{StatusAvailable, StatusUnsupported, StatusForbidden, StatusTimeout, StatusMalformed, StatusUnknown}
	if !reflect.DeepEqual(statusEnum, wantStatuses) {
		t.Errorf("status enum = %v, want %v", statusEnum, wantStatuses)
	}

	wantTypes := []string{
		"net_device", "net_chassis", "net_board", "net_interface", "net_aggregate",
		"net_vlan", "net_route", "net_neighbor", "net_alarm", "net_resource",
	}
	objectTypes := asSlice(t, provides["object_types"], "provides.object_types")
	declaredTypes := make([]string, 0, len(objectTypes))
	for _, item := range objectTypes {
		objectType := asMap(t, item, "object_types[]")
		name, _ := objectType["name"].(string)
		declaredTypes = append(declaredTypes, name)
		if !strings.HasPrefix(name, "net_") {
			t.Errorf("object type %q does not use net_ prefix", name)
		}
		for _, key := range []string{"display_name", "identity"} {
			if value, _ := objectType[key].(string); strings.TrimSpace(value) == "" {
				t.Errorf("object type %s lacks %s", name, key)
			}
		}
		if objectType["category"] != "resource" || objectType["category_title"] != "资源" ||
			jsonNumber(t, objectType["category_order"], "category_order") != 10 {
			t.Errorf("object type %s category = %v/%v/%v, want resource/资源/10", name, objectType["category"], objectType["category_title"], objectType["category_order"])
		}
	}
	sortedDeclared := append([]string(nil), declaredTypes...)
	sortedWant := append([]string(nil), wantTypes...)
	sort.Strings(sortedDeclared)
	sort.Strings(sortedWant)
	if !reflect.DeepEqual(sortedDeclared, sortedWant) {
		t.Errorf("object types = %v, want %v", declaredTypes, wantTypes)
	}
	declaredSet := map[string]bool{}
	for _, name := range declaredTypes {
		declaredSet[name] = true
	}

	validCardinalities := map[string]bool{"one_to_one": true, "one_to_many": true, "many_to_one": true, "many_to_many": true}
	declaredRelations := map[string]bool{}
	for _, item := range asSlice(t, doc["relations"], "relations") {
		relation := asMap(t, item, "relations[]")
		source, _ := relation["source_type"].(string)
		target, _ := relation["target_type"].(string)
		semantics, _ := relation["semantics"].(string)
		cardinality, _ := relation["cardinality"].(string)
		if !declaredSet[source] || !declaredSet[target] {
			t.Errorf("relation %s->%s uses undeclared object type", source, target)
		}
		if strings.TrimSpace(semantics) == "" || !validCardinalities[cardinality] {
			t.Errorf("relation %s->%s has invalid semantics/cardinality %q/%q", source, target, semantics, cardinality)
		}
		declaredRelations[source+"|"+target+"|"+semantics] = true
	}
	for _, expected := range []string{
		"net_device|net_chassis|contains", "net_chassis|net_board|contains", "net_device|net_board|owns",
		"net_device|net_interface|owns", "net_device|net_aggregate|owns", "net_aggregate|net_interface|aggregates",
		"net_device|net_vlan|owns", "net_interface|net_vlan|terminates_on", "net_device|net_route|has_route_summary",
		"net_device|net_neighbor|has_neighbor", "net_device|net_alarm|has_alarm", "net_device|net_resource|has_resource",
	} {
		if !declaredRelations[expected] {
			t.Errorf("manifest lacks relation %s", expected)
		}
	}

	compatibility := asMap(t, doc["compatibility"], "compatibility")
	if got := asStrings(t, compatibility["vendors"], "compatibility.vendors"); !reflect.DeepEqual(got, []string{"huawei", "h3c", "zte", "ruijie", "dptech"}) {
		t.Errorf("compatibility.vendors = %v", got)
	}
	if got := asStrings(t, compatibility["object_types"], "compatibility.object_types"); !reflect.DeepEqual(got, wantTypes) {
		t.Errorf("compatibility.object_types = %v", got)
	}
	for _, key := range []string{"models", "os_versions"} {
		if got := asStrings(t, compatibility[key], "compatibility."+key); len(got) != 0 {
			t.Errorf("compatibility.%s = %v, want empty", key, got)
		}
	}

	entries := asMap(t, doc["entries"], "entries")
	if entries["backend"] != "backend/register.go" || entries["commands"] != "commands" {
		t.Errorf("entries = %v", entries)
	}
	for _, path := range []string{"../backend/register.go", "../commands/queries.json", "../commands/catalog.go"} {
		if info, err := os.Stat(path); err != nil || info.IsDir() {
			t.Errorf("entry file %s missing: %v", path, err)
		}
	}

	extension := asMap(t, doc["extension"], "extension")
	if extension["readonly"] != true {
		t.Errorf("extension.readonly = %v, want true", extension["readonly"])
	}
	for _, key := range []string{"credential_types", "password", "token", "secret", "private_key"} {
		if strings.Contains(raw, `"`+key+`"`) {
			t.Errorf("module.json must not declare credential material or a second credential type: %s", key)
		}
	}
}

func TestModuleFixtureCoversNetInventoryCapability(t *testing.T) {
	doc, _ := loadJSONMap(t, "../fixtures.json")
	capabilities := asMap(t, doc["capabilities"], "fixtures.capabilities")
	fixture, ok := capabilities["net.inventory"]
	if !ok {
		t.Fatalf("fixtures.json lacks net.inventory")
	}
	fixtureMap := asMap(t, fixture, "fixture")
	input := asMap(t, fixtureMap["input"], "fixture.input")
	if input["project_id"] != "project-synthetic-0001" || input["source"] != "synthetic" {
		t.Errorf("fixture input = %v", input)
	}
	if _, ok := input["observed"].(map[string]any); !ok {
		t.Errorf("fixture observed must be an object, got %T", input["observed"])
	}
}
