package launcher

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/internal/build"
	"ops-platform/platform/core/internal/store"
)

const netModule = `{
  "schema_version": "1.0", "id": "net", "type": "group", "version": "1.0.0", "display_name": "Net",
  "parent": null, "depends_on": {"modules": [], "contracts": [], "platform": ">=1.0.0"},
  "provides": {"capabilities": ["net.device.get_version"]},
  "compatibility": {"object_types": ["network_device"], "vendors": [], "models": [], "os_versions": []},
  "entries": {"backend": "backend/register.go"}, "children": []
}`

const osModule = `{
  "schema_version": "1.0", "id": "os", "type": "group", "version": "1.0.0", "display_name": "OS",
  "parent": null, "depends_on": {"modules": [], "contracts": [], "platform": ">=1.0.0"},
  "provides": {"capabilities": ["os.info"]},
  "compatibility": {"object_types": ["os"], "vendors": [], "models": [], "os_versions": []},
  "entries": {"backend": "backend/register.go", "frontend": "frontend/index.ts", "db": "db/001.sql"}, "children": []
}`

const appModule = `{
  "schema_version": "1.0", "id": "app", "type": "service", "version": "1.0.0", "display_name": "App",
  "parent": null, "depends_on": {"modules": ["net"], "contracts": [], "platform": ">=1.0.0"},
  "provides": {"capabilities": ["app.run"]},
  "compatibility": {"object_types": [], "vendors": [], "models": [], "os_versions": []},
  "entries": {"backend": "backend/register.go"}, "children": []
}`

func writeModule(t *testing.T, root, name, body string, files []string) {
	t.Helper()
	dir := filepath.Join(root, "modules", name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", name, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "module.json"), []byte(body), 0o644); err != nil {
		t.Fatalf("write module %s: %v", name, err)
	}
	var document struct {
		Provides struct {
			Capabilities []string `json:"capabilities"`
		} `json:"provides"`
	}
	if err := json.Unmarshal([]byte(body), &document); err != nil {
		t.Fatalf("decode module %s: %v", name, err)
	}
	if len(document.Provides.Capabilities) > 0 {
		fixtures := map[string]any{"capabilities": map[string]any{}}
		for _, capability := range document.Provides.Capabilities {
			fixtures["capabilities"].(map[string]any)[capability] = map[string]any{"input": map[string]any{}}
		}
		raw, marshalErr := json.MarshalIndent(fixtures, "", "  ")
		if marshalErr != nil {
			t.Fatalf("marshal fixtures %s: %v", name, marshalErr)
		}
		if writeErr := os.WriteFile(filepath.Join(dir, "fixtures.json"), raw, 0o644); writeErr != nil {
			t.Fatalf("write fixtures %s: %v", name, writeErr)
		}
	}
	for _, file := range files {
		path := filepath.Join(dir, filepath.FromSlash(file))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir entry %s: %v", file, err)
		}
		if err := os.WriteFile(path, []byte("package stub\n"), 0o644); err != nil {
			t.Fatalf("write entry %s: %v", file, err)
		}
	}
}

func writeTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeModule(t, root, "net", netModule, []string{"backend/register.go"})
	writeModule(t, root, "os", osModule, []string{"backend/register.go", "frontend/index.ts", "db/001.sql"})
	writeModule(t, root, "app", appModule, []string{"backend/register.go"})
	return root
}

func buildManifest(t *testing.T, root string, enabled ...string) build.StartManifest {
	t.Helper()
	plan, err := build.Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	manifest, err := build.NewStartManifestFor(plan, "1.0.0", enabled)
	if err != nil {
		t.Fatalf("NewStartManifestFor: %v", err)
	}
	return manifest
}

func writeManifest(t *testing.T, manifest build.StartManifest) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "start.json")
	if err := build.WriteStartManifest(path, manifest); err != nil {
		t.Fatalf("WriteStartManifest: %v", err)
	}
	return path
}

func TestLauncherValidatesManifest(t *testing.T) {
	root := writeTree(t)
	manifest := buildManifest(t, root)
	if len(manifest.Modules) != 3 || len(manifest.Frontend) != 1 || manifest.Frontend[0] != "os" {
		t.Fatalf("unexpected manifest: %+v", manifest)
	}
	path := writeManifest(t, manifest)
	result, err := Load(path, root)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(result.Enabled) != 3 || !result.Enabled["app"] {
		t.Fatalf("unexpected enabled: %+v", result.Enabled)
	}
}

func TestLauncherRejectsWrongOrder(t *testing.T) {
	root := writeTree(t)
	for _, mutate := range []func([]string) []string{
		func(order []string) []string { order[0], order[1] = order[1], order[0]; return order },
		func(order []string) []string {
			for left, right := 0, len(order)-1; left < right; left, right = left+1, right-1 {
				order[left], order[right] = order[right], order[left]
			}
			return order
		},
	} {
		manifest := buildManifest(t, root)
		manifest.RegistrationOrder = mutate(append([]string(nil), manifest.RegistrationOrder...))
		if _, err := Load(writeManifest(t, manifest), root); err == nil {
			t.Fatal("wrong registration order must fail")
		}
	}
}

func TestLauncherRejectsFrontendMismatch(t *testing.T) {
	root := writeTree(t)
	missing := buildManifest(t, root)
	missing.Frontend = nil
	if _, err := Load(writeManifest(t, missing), root); err == nil {
		t.Fatal("missing frontend entry must fail")
	}
	extra := buildManifest(t, root)
	extra.Frontend = append(extra.Frontend, "ghost")
	if _, err := Load(writeManifest(t, extra), root); err == nil {
		t.Fatal("extra frontend entry must fail")
	}
}

func TestLauncherRejectsCapabilityMismatch(t *testing.T) {
	root := writeTree(t)
	missing := buildManifest(t, root)
	missing.Capabilities = nil
	if _, err := Load(writeManifest(t, missing), root); err == nil {
		t.Fatal("missing capability must fail")
	}
	extra := buildManifest(t, root)
	extra.Capabilities = append(extra.Capabilities, "ghost.cap")
	if _, err := Load(writeManifest(t, extra), root); err == nil {
		t.Fatal("extra capability must fail")
	}
}

func TestLauncherRejectsDisabledDependency(t *testing.T) {
	root := writeTree(t)
	manifest := buildManifest(t, root, "app")
	if _, err := Load(writeManifest(t, manifest), root); err == nil {
		t.Fatal("enabled module with disabled dependency must fail")
	}
}

func TestLauncherAcceptsSubset(t *testing.T) {
	root := writeTree(t)
	manifest := buildManifest(t, root, "net")
	path := writeManifest(t, manifest)
	if _, err := Load(path, root); err != nil {
		t.Fatalf("valid subset: %v", err)
	}
}

func TestLauncherRejectsMissingModule(t *testing.T) {
	root := writeTree(t)
	manifest := buildManifest(t, root)
	manifest.Modules = append(manifest.Modules, "ghost")
	if _, err := Load(writeManifest(t, manifest), root); err == nil {
		t.Fatal("missing module must fail")
	}
}

func TestLauncherRejectsIncompleteOrder(t *testing.T) {
	root := writeTree(t)
	manifest := buildManifest(t, root)
	manifest.RegistrationOrder = nil
	if _, err := Load(writeManifest(t, manifest), root); err == nil {
		t.Fatal("incomplete registration order must fail")
	}
}

type recordingRegistry struct {
	ids      []string
	handlers map[string]capapi.Handler
}

type testModules struct{ dir string }

func (m testModules) Dir(string) (string, error) { return m.dir, nil }

func (r *recordingRegistry) Register(id string, handler capapi.Handler) error {
	if r.handlers == nil {
		r.handlers = map[string]capapi.Handler{}
	}
	r.ids = append(r.ids, id)
	r.handlers[id] = handler
	return nil
}

func TestRegisterEnabledUsesDepsAndSkipsDisabled(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "commands"), 0o755); err != nil {
		t.Fatalf("mkdir commands: %v", err)
	}
	value := "spec: recipe/v1\nid: server.bmc.inventory\nversion: 1\nsteps:\n  - id: mc\n    run: \"true\"\n    parse: kv\n"
	if err := os.WriteFile(filepath.Join(dir, "commands", "inventory.yaml"), []byte(value), 0o644); err != nil {
		t.Fatalf("write recipe: %v", err)
	}
	deps := capapi.Deps{Storage: store.NewMemoryStore(), Modules: testModules{dir: dir}}
	registry := &recordingRegistry{}
	if err := RegisterEnabled(deps, map[string]bool{"server.bmc": true}, registry); err != nil {
		t.Fatalf("RegisterEnabled: %v", err)
	}
	want := map[string]bool{"server.bmc.inventory": true, "server.bmc.associate": true, "server.bmc.redfish.inventory": true}
	if len(registry.ids) != len(want) {
		t.Fatalf("ids = %v", registry.ids)
	}
	for _, id := range registry.ids {
		if !want[id] {
			t.Fatalf("unexpected capability %q", id)
		}
	}
	disabled := &recordingRegistry{}
	if err := RegisterEnabled(deps, map[string]bool{"server.bmc": false}, disabled); err != nil {
		t.Fatalf("RegisterEnabled disabled: %v", err)
	}
	if len(disabled.ids) != 0 {
		t.Fatalf("disabled module registered %v", disabled.ids)
	}
}

func TestLauncherRejectsMissingVersion(t *testing.T) {
	root := writeTree(t)
	path := writeManifest(t, build.StartManifest{SchemaVersion: "1.0"})
	if _, err := Load(path, root); err == nil {
		t.Fatal("missing platform version must fail")
	}
}
func TestLoadPackagedAcceptsCompiledEntries(t *testing.T) {
	root := t.TempDir()
	packagedModule := `{
  "schema_version": "1.0", "id": "bmc", "type": "service", "version": "1.0.0", "display_name": "BMC",
  "parent": null, "depends_on": {"modules": [], "contracts": [], "platform": ">=1.0.0"},
  "provides": {"capabilities": ["bmc.inventory"]},
  "compatibility": {"object_types": ["server"], "vendors": [], "models": [], "os_versions": []},
  "entries": {"backend": "backend/register.go", "docs": "docs"}, "children": [], "packaged": true
}`
	writeModule(t, root, "bmc", packagedModule, []string{"docs/index.md"})
	manifest, err := build.NewStartManifestFor(mustScanPackaged(t, root), "1.0.0", nil)
	if err != nil {
		t.Fatalf("NewStartManifestFor: %v", err)
	}
	path := writeManifest(t, manifest)
	if _, err := LoadPackaged(path, root); err != nil {
		t.Fatalf("LoadPackaged: %v", err)
	}
	if _, err := Load(path, root); err == nil {
		t.Fatal("Load must reject a packaged tree")
	}
}

func mustScanPackaged(t *testing.T, root string) *build.Plan {
	t.Helper()
	plan, err := build.ScanPackaged(root)
	if err != nil {
		t.Fatalf("ScanPackaged: %v", err)
	}
	return plan
}
func TestLauncherRejectsChildWithoutParentEnabled(t *testing.T) {
	root := t.TempDir()
	group := `{
  "schema_version": "1.0", "id": "grp", "type": "group", "version": "1.0.0", "display_name": "Grp",
  "parent": null, "depends_on": {"modules": [], "contracts": [], "platform": ">=1.0.0"},
  "provides": {"capabilities": []},
  "compatibility": {"object_types": [], "vendors": [], "models": [], "os_versions": []},
  "entries": {"docs": "docs"}, "children": ["grp.leaf"]
}`
	writeModule(t, root, "grp", group, []string{"docs/index.md"})
	leaf := `{
  "schema_version": "1.0", "id": "grp.leaf", "type": "service", "version": "1.0.0", "display_name": "Leaf",
  "parent": "grp", "depends_on": {"modules": [], "contracts": [], "platform": ">=1.0.0"},
  "provides": {"capabilities": ["grp.leaf.info"]},
  "compatibility": {"object_types": [], "vendors": [], "models": [], "os_versions": []},
  "entries": {"docs": "docs"}, "children": []
}`
	writeModule(t, root, "grp/children/leaf", leaf, []string{"docs/index.md"})
	manifest := buildManifest(t, root)
	manifest.Modules = []string{"grp.leaf"}
	manifest.RegistrationOrder = []string{"grp.leaf"}
	manifest.Capabilities = []string{"grp.leaf.info"}
	path := writeManifest(t, manifest)
	if _, err := Load(path, root); err == nil || !strings.Contains(err.Error(), "requires parent") {
		t.Fatalf("err = %v, want parent requirement", err)
	}
}
