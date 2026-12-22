package build

import (
	"path/filepath"
	"testing"
)

func TestStartManifestRoundTrip(t *testing.T) {
	plan := &Plan{
		Modules: map[string]*Module{
			"net": {ID: "net", Entries: map[string]string{"frontend": "frontend/index.ts", "db": "db/migrations"}},
		},
		Capabilities: map[string][]string{"net.device.get_version": {"net"}},
		Order:        []string{"net"},
	}
	manifest, err := NewStartManifest(plan, "1.0.0")
	if err != nil {
		t.Fatalf("NewStartManifest: %v", err)
	}
	if len(manifest.Modules) != 1 || manifest.Modules[0] != "net" || len(manifest.Frontend) != 1 || len(manifest.Migrations) != 1 {
		t.Fatalf("unexpected manifest: %+v", manifest)
	}
	path := filepath.Join(t.TempDir(), "start.json")
	if err := WriteStartManifest(path, manifest); err != nil {
		t.Fatalf("WriteStartManifest: %v", err)
	}
	read, err := ReadStartManifest(path)
	if err != nil {
		t.Fatalf("ReadStartManifest: %v", err)
	}
	if read.SchemaVersion != "1.0" || read.PlatformVersion != "1.0.0" || len(read.RegistrationOrder) != 1 {
		t.Fatalf("unexpected round trip: %+v", read)
	}
}

func TestStartManifestEnableSubset(t *testing.T) {
	plan := &Plan{
		Modules: map[string]*Module{
			"net": {ID: "net", Provides: Provides{Capabilities: []string{"net.device.get_version"}}},
			"app": {ID: "app", Provides: Provides{Capabilities: []string{"app.run"}}, Entries: map[string]string{"frontend": "frontend/index.ts"}},
		},
		Capabilities: map[string][]string{"net.device.get_version": {"net"}, "app.run": {"app"}},
		Order:        []string{"net", "app"},
	}
	manifest, err := NewStartManifestFor(plan, "1.0.0", []string{"app"})
	if err != nil {
		t.Fatalf("NewStartManifestFor: %v", err)
	}
	if len(manifest.Modules) != 1 || manifest.Modules[0] != "app" {
		t.Fatalf("modules = %+v", manifest.Modules)
	}
	if len(manifest.RegistrationOrder) != 1 || manifest.RegistrationOrder[0] != "app" {
		t.Fatalf("order = %+v", manifest.RegistrationOrder)
	}
	if len(manifest.Capabilities) != 1 || manifest.Capabilities[0] != "app.run" || len(manifest.Frontend) != 1 {
		t.Fatalf("capabilities/frontend = %+v / %+v", manifest.Capabilities, manifest.Frontend)
	}
	if _, err := NewStartManifestFor(plan, "1.0.0", []string{"ghost"}); err == nil {
		t.Fatal("unknown enabled module must fail")
	}
	if _, err := NewStartManifestFor(plan, "1.0.0", []string{"app", "app"}); err == nil {
		t.Fatal("duplicate enabled module must fail")
	}
}

func TestStartManifestEmptyTree(t *testing.T) {
	manifest, err := NewStartManifest(&Plan{Modules: map[string]*Module{}, Capabilities: map[string][]string{}}, "1.0.0")
	if err != nil {
		t.Fatalf("NewStartManifest: %v", err)
	}
	if manifest.Modules == nil || manifest.Capabilities == nil || len(manifest.Modules) != 0 {
		t.Fatalf("empty tree must produce empty slices: %+v", manifest)
	}
}

func TestStartManifestRequiresPlatformVersion(t *testing.T) {
	if _, err := NewStartManifest(&Plan{Modules: map[string]*Module{}}, ""); err == nil {
		t.Fatal("empty platform version must fail")
	}
	path := filepath.Join(t.TempDir(), "start.json")
	if err := WriteStartManifest(path, StartManifest{SchemaVersion: "1.0"}); err != nil {
		t.Fatalf("WriteStartManifest: %v", err)
	}
	if _, err := ReadStartManifest(path); err == nil {
		t.Fatal("missing platform version must fail on read")
	}
}

func TestStartManifestRequiresSchemaVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "start.json")
	if err := WriteStartManifest(path, StartManifest{PlatformVersion: "1.0.0"}); err != nil {
		t.Fatalf("WriteStartManifest: %v", err)
	}
	if _, err := ReadStartManifest(path); err == nil {
		t.Fatal("missing schema version must fail on read")
	}
}
