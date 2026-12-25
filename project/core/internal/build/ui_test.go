package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeUI(t *testing.T, root, rel, content string) {
	t.Helper()
	dir := filepath.Join(root, filepath.FromSlash(rel), "frontend")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir ui dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ui.yaml"), []byte(content), 0o644); err != nil {
		t.Fatalf("write ui.yaml: %v", err)
	}
}

func writeUIComponent(t *testing.T, root, rel, name string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel), "frontend", name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir component: %v", err)
	}
	if err := os.WriteFile(path, []byte("<template><div /></template>"), 0o644); err != nil {
		t.Fatalf("write component: %v", err)
	}
}

func writeUIParentChild(t *testing.T, root string) {
	t.Helper()
	parent := baseModule("net", TypeGroup, nil, []string{"net.huawei"}, []string{"net.device.get_version"})
	parent["provides"] = map[string]any{
		"capabilities": []string{"net.device.get_version"},
		"object_types": []map[string]any{{"name": "network_device", "display_name": "Network Device", "identity": "serial", "category": "resource", "category_title": "资源", "category_order": 10}},
	}
	writeModule(t, root, "modules/net", parent)
	writeUI(t, root, "modules/net", `
schema_version: "1.0"
object_type: network_device
slots:
  object.card:
    visual: net-card
    fields: [vendor, model]
  object.inspector.sections:
    - id: base
      title: Base
      fields: [vendor]
  object.actions:
    - id: collect
      title: Collect
      capability: net.device.get_version
`)

	child := baseModule("net.huawei", TypeAdapter, "net", nil, nil)
	writeModule(t, root, "modules/net/children/huawei", child)
	writeUI(t, root, "modules/net/children/huawei", `
schema_version: "1.0"
extends: net
slots:
  object.card:
    add_fields: [serial]
  object.inspector.sections:
    - id: huawei
      title: Huawei
  object.actions:
    - id: collect-huawei
      title: Collect Huawei
      capability: net.device.get_version
components:
  - id: net.huawei.card
    file: HuaweiCard.vue
    slot: object.card
`)
	writeUIComponent(t, root, "modules/net/children/huawei", "HuaweiCard.vue")
}

func TestUIFragmentParentChildMerge(t *testing.T) {
	root := t.TempDir()
	writeUIParentChild(t, root)
	plan, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	child := plan.UIFragments["net.huawei"]
	if child == nil {
		t.Fatal("child fragment missing")
	}
	if child.Extends != "net" || child.ObjectType != "network_device" {
		t.Fatalf("child metadata = %+v", child)
	}
	card, ok := child.Slots["object.card"].(map[string]any)
	if !ok {
		t.Fatalf("card slot = %T", child.Slots["object.card"])
	}
	fields, _ := uiStrings(card["fields"])
	if strings.Join(fields, ",") != "vendor,model,serial" {
		t.Fatalf("fields = %v", fields)
	}
	sections, ok := child.Slots["object.inspector.sections"].([]any)
	if !ok || len(sections) != 2 {
		t.Fatalf("sections = %#v", child.Slots["object.inspector.sections"])
	}
	if len(child.Components) != 1 || child.Components[0].ID != "net.huawei.card" {
		t.Fatalf("components = %+v", child.Components)
	}
}

func TestUIFragmentsRespectEnabledAncestors(t *testing.T) {
	root := t.TempDir()
	writeUIParentChild(t, root)
	plan, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	manifest, err := NewStartManifestFor(plan, "1.0.0", []string{"net", "net.huawei"})
	if err != nil {
		t.Fatalf("manifest: %v", err)
	}
	if len(manifest.FrontendFragments) != 2 {
		t.Fatalf("fragments = %d, want 2", len(manifest.FrontendFragments))
	}
	childOnly, err := NewStartManifestFor(plan, "1.0.0", []string{"net.huawei"})
	if err != nil {
		t.Fatalf("manifest child only: %v", err)
	}
	if len(childOnly.FrontendFragments) != 0 {
		t.Fatalf("child fragment must not load without parent: %+v", childOnly.FrontendFragments)
	}
}

func TestUIFragmentRejectsUnknownSlot(t *testing.T) {
	root := t.TempDir()
	writeModule(t, root, "modules/net", baseModule("net", TypeGroup, nil, nil, nil))
	writeUI(t, root, "modules/net", `
schema_version: "1.0"
slots:
  object.unknown:
    visual: x
`)
	scanError(t, root, "unknown slot")
}

func TestUIFragmentRejectsChildFieldReplacement(t *testing.T) {
	root := t.TempDir()
	writeUIParentChild(t, root)
	writeUI(t, root, "modules/net/children/huawei", `
schema_version: "1.0"
extends: net
slots:
  object.card:
    fields: [serial]
`)
	scanError(t, root, "must use add_fields")
}

func TestUIFragmentRejectsEscapingComponent(t *testing.T) {
	root := t.TempDir()
	writeModule(t, root, "modules/net", baseModule("net", TypeGroup, nil, nil, nil))
	writeUI(t, root, "modules/net", `
schema_version: "1.0"
components:
  - id: net.card
    file: ../escape.vue
    slot: object.card
`)
	scanError(t, root, "escapes module frontend directory")
}

func TestUIFragmentRejectsNonParentExtends(t *testing.T) {
	root := t.TempDir()
	writeModule(t, root, "modules/net", baseModule("net", TypeGroup, nil, []string{"net.huawei"}, nil))
	writeModule(t, root, "modules/other", baseModule("other", TypeGroup, nil, nil, nil))
	writeModule(t, root, "modules/net/children/huawei", baseModule("net.huawei", TypeAdapter, "net", nil, nil))
	writeUI(t, root, "modules/net/children/huawei", `
schema_version: "1.0"
extends: other
slots:
  object.card:
    add_fields: [serial]
`)
	scanError(t, root, "must be the direct parent")
}

func TestUIFragmentRejectsDuplicateSectionAcrossParentChild(t *testing.T) {
	root := t.TempDir()
	writeUIParentChild(t, root)
	writeUI(t, root, "modules/net/children/huawei", `
schema_version: "1.0"
extends: net
slots:
  object.inspector.sections:
    - id: base
      title: Duplicated
`)
	scanError(t, root, "duplicate id")
}

func TestUIFragmentRejectsDestructiveWithoutConfirm(t *testing.T) {
	root := t.TempDir()
	writeModule(t, root, "modules/net", baseModule("net", TypeGroup, nil, nil, []string{"net.device.wipe"}))
	writeUI(t, root, "modules/net", `
schema_version: "1.0"
slots:
  object.actions:
    - id: wipe
      title: Wipe
      capability: net.device.wipe
      destructive: true
`)
	scanError(t, root, "must set confirm")
}

func TestUIFragmentRejectsChildWeakeningAction(t *testing.T) {
	root := t.TempDir()
	parent := baseModule("net", TypeGroup, nil, []string{"net.huawei"}, []string{"net.device.wipe"})
	writeModule(t, root, "modules/net", parent)
	writeUI(t, root, "modules/net", `
schema_version: "1.0"
slots:
  object.actions:
    - id: wipe
      title: Wipe
      capability: net.device.wipe
      confirm: true
      destructive: true
`)
	writeModule(t, root, "modules/net/children/huawei", baseModule("net.huawei", TypeAdapter, "net", nil, nil))
	writeUI(t, root, "modules/net/children/huawei", `
schema_version: "1.0"
extends: net
slots:
  object.actions:
    - id: wipe-soft
      title: Wipe soft
      capability: net.device.wipe
      confirm: false
      destructive: false
`)
	scanError(t, root, "cannot weaken confirm")
}

func TestUIFragmentRejectsLegacyIndexWithUIActive(t *testing.T) {
	root := t.TempDir()
	writeModule(t, root, "modules/net", baseModule("net", TypeGroup, nil, nil, nil))
	writeUI(t, root, "modules/net", `
schema_version: "1.0"
slots:
  object.card:
    fields: [vendor]
`)
	index := filepath.Join(root, "modules/net/frontend/index.md")
	if err := os.WriteFile(index, []byte("# legacy"), 0o644); err != nil {
		t.Fatalf("write index.md: %v", err)
	}
	scanError(t, root, "retired")
}

func TestStartManifestRoundTripWithFragments(t *testing.T) {
	path := filepath.Join(t.TempDir(), "start.json")
	manifest := StartManifest{
		SchemaVersion:   "1.0",
		PlatformVersion: "1.0.0",
		Modules:         []string{"net"},
		FrontendFragments: []*UIFragment{{
			Module: "net",
			Slots: map[string]any{
				"object.card": map[string]any{"fields": []string{"vendor"}},
			},
		}},
	}
	if err := WriteStartManifest(path, manifest); err != nil {
		t.Fatalf("write: %v", err)
	}
	got, err := ReadStartManifest(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(got.FrontendFragments) != 1 || got.FrontendFragments[0].Module != "net" {
		t.Fatalf("fragments = %+v", got.FrontendFragments)
	}
}
