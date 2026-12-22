package build

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// StartManifest is the build output consumed by the launcher.
type StartManifest struct {
	SchemaVersion     string    `json:"schema_version"`
	PlatformVersion   string    `json:"platform_version"`
	GeneratedAt       time.Time `json:"generated_at"`
	Modules           []string  `json:"modules"`
	RegistrationOrder []string  `json:"registration_order"`
	Frontend          []string  `json:"frontend"`
	Migrations        []string  `json:"migrations"`
	Capabilities      []string  `json:"capabilities"`
}

// NewStartManifest derives a full start manifest from a scan plan.
func NewStartManifest(plan *Plan, platformVersion string) (StartManifest, error) {
	return NewStartManifestFor(plan, platformVersion, nil)
}

// NewStartManifestFor derives a start manifest for the enabled module set.
// An empty enabled list means all modules.
func NewStartManifestFor(plan *Plan, platformVersion string, enabled []string) (StartManifest, error) {
	if plan == nil {
		return StartManifest{}, fmt.Errorf("start manifest: nil plan")
	}
	platformVersion = strings.TrimSpace(platformVersion)
	if platformVersion == "" {
		return StartManifest{}, fmt.Errorf("start manifest: platform version is empty")
	}
	enabledSet := map[string]bool{}
	for _, id := range enabled {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if enabledSet[id] {
			return StartManifest{}, fmt.Errorf("start manifest: duplicate enabled module %q", id)
		}
		if _, ok := plan.Modules[id]; !ok {
			return StartManifest{}, fmt.Errorf("start manifest: enabled module %q is not in the tree", id)
		}
		enabledSet[id] = true
	}
	include := func(id string) bool {
		return len(enabledSet) == 0 || enabledSet[id]
	}
	modules := make([]string, 0, len(plan.Modules))
	frontend := make([]string, 0)
	migrations := make([]string, 0)
	capabilitySet := map[string]bool{}
	for id, module := range plan.Modules {
		if !include(id) {
			continue
		}
		modules = append(modules, id)
		if module.Entries["frontend"] != "" {
			frontend = append(frontend, id)
		}
		if module.Entries["db"] != "" {
			migrations = append(migrations, id)
		}
		for _, capability := range module.Provides.Capabilities {
			capabilitySet[capability] = true
		}
	}
	sort.Strings(modules)
	sort.Strings(frontend)
	sort.Strings(migrations)
	capabilities := make([]string, 0, len(capabilitySet))
	for capability := range capabilitySet {
		capabilities = append(capabilities, capability)
	}
	sort.Strings(capabilities)
	order := make([]string, 0, len(plan.Order))
	for _, id := range plan.Order {
		if include(id) {
			order = append(order, id)
		}
	}
	return StartManifest{
		SchemaVersion:     "1.0",
		PlatformVersion:   platformVersion,
		GeneratedAt:       time.Now().UTC(),
		Modules:           modules,
		RegistrationOrder: order,
		Frontend:          frontend,
		Migrations:        migrations,
		Capabilities:      capabilities,
	}, nil
}

// WriteStartManifest writes the manifest as indented JSON.
func WriteStartManifest(path string, manifest StartManifest) error {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	raw, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}

// ReadStartManifest reads and validates the manifest schema and platform version.
func ReadStartManifest(path string) (*StartManifest, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var manifest StartManifest
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&manifest); err != nil {
		return nil, fmt.Errorf("start manifest: %w", err)
	}
	if manifest.SchemaVersion != "1.0" {
		return nil, fmt.Errorf("start manifest: unsupported schema_version %q", manifest.SchemaVersion)
	}
	if strings.TrimSpace(manifest.PlatformVersion) == "" {
		return nil, fmt.Errorf("start manifest: platform_version is empty")
	}
	return &manifest, nil
}
