package registry

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeManifest(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func TestLoadProjectTree(t *testing.T) {
	registry, err := Load("../../..")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	wantCapabilities := []string{
		"cluster.ceph.inventory",
		"cluster.k8s.cert.replace",
		"cluster.k8s.container.info",
		"cluster.k8s.image.summary",
		"cluster.k8s.inventory",
		"cluster.k8s.pod.status",
		"lb.inventory",
		"net.inventory",
		"openstack.collect",
		"openstack.inventory",
		"os.inventory",
		"os.resources",
		"server.bmc.associate",
		"server.bmc.inventory",
		"server.bmc.redfish.inventory",
		"service.endpoint.inspect",
		"service.mysql.inventory",
		"service.mysql.topology",
		"service.redis.topology",
		"storage.inventory",
		"virt.collect",
		"virt.inventory",
	}
	gotCapabilities := registry.CapabilityIDs()
	if len(gotCapabilities) != len(wantCapabilities) {
		t.Fatalf("capabilities = %v, want %v", gotCapabilities, wantCapabilities)
	}
	for index, want := range wantCapabilities {
		if gotCapabilities[index] != want {
			t.Fatalf("capabilities = %v, want %v", gotCapabilities, wantCapabilities)
		}
	}
	if _, ok := registry.Capabilities["cluster.k8s.cert.replace"]; !ok {
		t.Fatal("cert.replace capability not loaded")
	}
	if len(registry.Nodes) != 30 {
		t.Fatalf("nodes = %d, want 30", len(registry.Nodes))
	}
	if _, ok := registry.Nodes["modules/server/children/bmc"]; !ok {
		t.Fatal("modules/server/children/bmc node not loaded")
	}
	categories := map[string]struct {
		title string
		order int
	}{}
	claim := func(id, title string, order int, source string) {
		if id == "" || title == "" || order < 1 {
			t.Fatalf("%s missing classification: id=%q title=%q order=%d", source, id, title, order)
		}
		if previous, ok := categories[id]; ok {
			if previous.title != title || previous.order != order {
				t.Fatalf("category %q inconsistent: %+v vs %s (%q,%d)", id, previous, source, title, order)
			}
			return
		}
		categories[id] = struct {
			title string
			order int
		}{title, order}
	}
	for _, node := range registry.Nodes {
		for _, objectType := range node.ObjectTypes {
			claim(objectType.Category, objectType.CategoryTitle, objectType.CategoryOrder, "object type "+objectType.Name)
		}
		for _, function := range node.Functions {
			claim(function.Category, function.CategoryTitle, function.CategoryOrder, "function "+function.ID)
			if function.SubjectTypes == nil {
				t.Fatalf("function %q has no explicit subject_types", function.ID)
			}
			switch function.Audience {
			case "tool", "reference", "internal":
			default:
				t.Fatalf("function %q has invalid audience %q", function.ID, function.Audience)
			}
		}
		if node.Workflow != nil {
			workflow := node.Workflow
			claim(workflow.Category, workflow.CategoryTitle, workflow.CategoryOrder, "workflow "+workflow.ID)
			if workflow.Description == "" {
				t.Fatalf("workflow %q description is empty", workflow.ID)
			}
			if workflow.SubjectTypes == nil {
				t.Fatalf("workflow %q has no explicit subject_types", workflow.ID)
			}
		}
	}
}

func TestLoadModuleJSON(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, "modules/net/module.json", `{
		"schema_version": "1.0",
		"id": "net",
		"type": "group",
		"version": "1.0.0",
		"display_name": "Network",
		"parent": null,
		"depends_on": {"modules": [], "contracts": [], "platform": ">=1.0.0"},
		"provides": {"capabilities": ["net.device.get_version", "net.device.get_serial"]},
		"compatibility": {"object_types": ["network_device"], "vendors": [], "models": [], "os_versions": []},
		"entries": {"backend": "backend/register.go", "docs": "docs/"},
		"children": ["net.huawei"],
		"extension": {"owner_team": "network"}
	}`)
	writeManifest(t, root, "modules/net/children/huawei/module.json", `{
		"schema_version": "1.0",
		"id": "net.huawei",
		"type": "adapter",
		"version": "1.2.0",
		"display_name": "Huawei",
		"parent": "net",
		"provides": {"capabilities": ["net.device.get_vrf"]},
		"children": []
	}`)

	registry, err := Load(root)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(registry.Nodes) != 2 {
		t.Fatalf("nodes = %d, want 2", len(registry.Nodes))
	}
	if len(registry.Capabilities) != 3 {
		t.Fatalf("capabilities = %d, want 3", len(registry.Capabilities))
	}
	net := registry.Nodes["modules/net"]
	if net == nil {
		t.Fatal("net node missing")
	}
	if net.ID != "net" || net.Kind != "group" || net.Title != "Network" {
		t.Fatalf("net identity = %q/%q/%q", net.ID, net.Kind, net.Title)
	}
	if net.Version != "1.0.0" || net.Entries["backend"] != "backend/register.go" {
		t.Fatalf("net version/entries = %q/%v", net.Version, net.Entries)
	}
	if net.Extension["owner_team"] != "network" {
		t.Fatalf("net extension = %v", net.Extension)
	}
	if len(net.Children) != 1 || net.Children[0] != "net.huawei" {
		t.Fatalf("net children = %v", net.Children)
	}
	child := registry.Nodes["modules/net/children/huawei"]
	if child == nil || child.Parent == nil || *child.Parent != "modules/net" {
		t.Fatalf("child parent = %v, want modules/net", child)
	}
	for _, id := range []string{"net.device.get_version", "net.device.get_serial", "net.device.get_vrf"} {
		if _, ok := registry.LookupCapability(id); !ok {
			t.Fatalf("capability %q missing", id)
		}
	}
	feature, ok := registry.LookupCapability("net.device.get_version")
	if !ok {
		t.Fatal("net.device.get_version missing")
	}
	if feature.Mode != "async" || feature.Progress != "step" {
		t.Fatalf("feature mode/progress = %q/%q, want async/step", feature.Mode, feature.Progress)
	}
	impls := registry.Implementations["net.device.get_version"]
	if len(impls) != 1 || impls[0] != "modules/net" {
		t.Fatalf("implementations = %v, want [modules/net]", impls)
	}
	childImpls := registry.Implementations["net.device.get_vrf"]
	if len(childImpls) != 1 || childImpls[0] != "modules/net/children/huawei" {
		t.Fatalf("child implementations = %v", childImpls)
	}
}

func TestLoadRejectsLegacyManifest(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, "modules/old/00_manifest.json", `{
		"schema_version": "2.0",
		"id": "old",
		"path": "old",
		"kind": "module",
		"title": "Old"
	}`)

	if _, err := Load(root); err == nil {
		t.Fatal("legacy 00_manifest.json must be rejected")
	}
}

func TestLoadServiceContractReplacesAdapter(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, "modules/a/module.json", `{
		"schema_version": "1.0",
		"id": "a",
		"type": "adapter",
		"display_name": "A",
		"provides": {"capabilities": ["shared.capability"]}
	}`)
	writeManifest(t, root, "modules/b/module.json", `{
		"schema_version": "1.0",
		"id": "b",
		"type": "service",
		"display_name": "B",
		"provides": {"capabilities": ["shared.capability"]}
	}`)

	registry, err := Load(root)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(registry.Capabilities) != 1 {
		t.Fatalf("capabilities = %d, want 1", len(registry.Capabilities))
	}
	service := registry.Nodes["modules/b"]
	if registry.Capabilities["shared.capability"] != &service.Features[0] {
		t.Fatal("service contract should replace the adapter implementation")
	}
	impls := registry.Implementations["shared.capability"]
	if len(impls) != 2 || impls[0] != "modules/a" || impls[1] != "modules/b" {
		t.Fatalf("implementations = %v, want [modules/a modules/b]", impls)
	}
}

func TestLoadRejectsConflictingContractOwners(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, "modules/a-group/module.json", `{
		"schema_version": "1.0",
		"id": "group",
		"type": "group",
		"display_name": "Group",
		"provides": {"capabilities": ["shared.capability"]}
	}`)
	writeManifest(t, root, "modules/z-service/module.json", `{
		"schema_version": "1.0",
		"id": "service",
		"type": "service",
		"display_name": "Service",
		"provides": {"capabilities": ["shared.capability"]}
	}`)

	_, err := Load(root)
	if err == nil || !strings.Contains(err.Error(), "duplicate capability owner") {
		t.Fatalf("error = %v, want duplicate capability owner", err)
	}
}

func TestLoadGroupContractReplacesAdapter(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, "modules/a-adapter/module.json", `{
		"schema_version": "1.0",
		"id": "adapter",
		"type": "adapter",
		"display_name": "Adapter",
		"provides": {"capabilities": ["shared.capability"]}
	}`)
	writeManifest(t, root, "modules/z-group/module.json", `{
		"schema_version": "1.0",
		"id": "group",
		"type": "group",
		"display_name": "Group",
		"provides": {"capabilities": ["shared.capability"]}
	}`)

	registry, err := Load(root)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	group := registry.Nodes["modules/z-group"]
	if registry.Capabilities["shared.capability"] != &group.Features[0] {
		t.Fatal("group contract should replace adapter implementation")
	}
	impls := registry.Implementations["shared.capability"]
	if len(impls) != 2 || impls[0] != "modules/a-adapter" || impls[1] != "modules/z-group" {
		t.Fatalf("implementations = %v", impls)
	}
}

func TestLoadGroupContractStaysWhenLoadedFirst(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, "modules/a-group/module.json", `{
		"schema_version": "1.0",
		"id": "group",
		"type": "group",
		"display_name": "Group",
		"provides": {"capabilities": ["shared.capability"]}
	}`)
	writeManifest(t, root, "modules/z-adapter/module.json", `{
		"schema_version": "1.0",
		"id": "adapter",
		"type": "adapter",
		"display_name": "Adapter",
		"provides": {"capabilities": ["shared.capability"]}
	}`)

	registry, err := Load(root)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	group := registry.Nodes["modules/a-group"]
	if registry.Capabilities["shared.capability"] != &group.Features[0] {
		t.Fatal("loaded group contract should not be replaced by adapter")
	}
	impls := registry.Implementations["shared.capability"]
	if len(impls) != 2 || impls[0] != "modules/a-group" || impls[1] != "modules/z-adapter" {
		t.Fatalf("implementations = %v", impls)
	}
}

func TestLoadRejectsIntraModuleDuplicateCapability(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, "modules/dup/module.json", `{
		"schema_version": "1.0",
		"id": "dup",
		"type": "service",
		"display_name": "Dup",
		"provides": {"capabilities": ["dup.capability", "dup.capability"]}
	}`)

	_, err := Load(root)
	if err == nil || !strings.Contains(err.Error(), "duplicate feature id") {
		t.Fatalf("error = %v, want duplicate feature id", err)
	}
}

func TestLoadRejectsDuplicateModuleID(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, "modules/a/module.json", `{
		"schema_version": "1.0",
		"id": "same",
		"type": "group",
		"display_name": "A",
		"provides": {"capabilities": ["a.capability"]}
	}`)
	writeManifest(t, root, "modules/b/module.json", `{
		"schema_version": "1.0",
		"id": "same",
		"type": "service",
		"display_name": "B",
		"provides": {"capabilities": ["b.capability"]}
	}`)

	_, err := Load(root)
	if err == nil || !strings.Contains(err.Error(), "duplicate module id") {
		t.Fatalf("error = %v, want duplicate module id", err)
	}
}

func TestLoadRejectsModuleWithoutID(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, "modules/noid/module.json", `{
		"schema_version": "1.0",
		"type": "group",
		"display_name": "No ID"
	}`)

	_, err := Load(root)
	if err == nil || !strings.Contains(err.Error(), "id is empty") {
		t.Fatalf("error = %v, want id is empty", err)
	}
}
func TestLoadSkipsBuildAndCacheDirs(t *testing.T) {
	root := t.TempDir()
	writeManifest(t, root, "modules/net/module.json", `{
		"schema_version": "1.0",
		"id": "net",
		"type": "group",
		"display_name": "Network",
		"provides": {"capabilities": ["net.device.get_version"]}
	}`)
	for _, dir := range []string{"dist", "node_modules", "__pycache__", ".git", "bin"} {
		writeManifest(t, root, dir+"/modules/net/module.json", `{
			"schema_version": "1.0",
			"id": "net",
			"type": "group",
			"display_name": "Network copy",
			"provides": {"capabilities": ["net.device.get_version"]}
		}`)
	}

	registry, err := Load(root)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(registry.Nodes) != 1 {
		t.Fatalf("nodes = %d, want 1", len(registry.Nodes))
	}
	if _, ok := registry.Nodes["modules/net"]; !ok {
		t.Fatal("modules/net node missing")
	}
	if len(registry.Capabilities) != 1 {
		t.Fatalf("capabilities = %d, want 1", len(registry.Capabilities))
	}
}
func TestCapabilityOwner(t *testing.T) {
	registry, err := Load("../../..")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if owner := registry.CapabilityOwner("server.bmc.inventory"); owner != "server.bmc" {
		t.Fatalf("owner = %q, want server.bmc", owner)
	}
	if owner := registry.CapabilityOwner("server.bmc.associate"); owner != "server.bmc" {
		t.Fatalf("associate owner = %q, want server.bmc", owner)
	}
	if owner := registry.CapabilityOwner("missing.capability"); owner != "" {
		t.Fatalf("unknown owner = %q, want empty", owner)
	}
}
