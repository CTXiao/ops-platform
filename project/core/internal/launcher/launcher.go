// Package launcher validates a start manifest against the scanned module tree.
package launcher

import (
	"fmt"

	"ops-platform/platform/core/internal/build"
)

// Result is a validated start manifest and its enabled module set.
type Result struct {
	Manifest *build.StartManifest
	Enabled  map[string]bool
}

func stringSet(values []string, label string) (map[string]bool, error) {
	set := make(map[string]bool, len(values))
	for _, value := range values {
		if set[value] {
			return nil, fmt.Errorf("launcher: duplicate %s %q", label, value)
		}
		set[value] = true
	}
	return set, nil
}

func equalSet(expected, actual map[string]bool, label string) error {
	for value := range expected {
		if !actual[value] {
			return fmt.Errorf("launcher: %s missing %q", label, value)
		}
	}
	for value := range actual {
		if !expected[value] {
			return fmt.Errorf("launcher: %s has unexpected %q", label, value)
		}
	}
	return nil
}

// Load reads the start manifest and verifies schema, modules, order and enabled set.
func Load(startPath, treeRoot string) (*Result, error) {
	return load(startPath, treeRoot, false)
}

// LoadPackaged validates a start manifest against a packaged tree.
func LoadPackaged(startPath, treeRoot string) (*Result, error) {
	return load(startPath, treeRoot, true)
}

func load(startPath, treeRoot string, packaged bool) (*Result, error) {
	manifest, err := build.ReadStartManifest(startPath)
	if err != nil {
		return nil, err
	}
	plan := (*build.Plan)(nil)
	if packaged {
		plan, err = build.ScanPackaged(treeRoot)
	} else {
		plan, err = build.Scan(treeRoot)
	}
	if err != nil {
		return nil, fmt.Errorf("launcher: scan tree: %w", err)
	}
	enabled := make(map[string]bool, len(manifest.Modules))
	for _, id := range manifest.Modules {
		if enabled[id] {
			return nil, fmt.Errorf("launcher: duplicate module %q", id)
		}
		if _, ok := plan.Modules[id]; !ok {
			return nil, fmt.Errorf("launcher: module %q is not present in the tree", id)
		}
		enabled[id] = true
	}

	for id := range enabled {
		module := plan.Modules[id]
		for parent := module.Parent; parent != nil && *parent != ""; {
			if !enabled[*parent] {
				return nil, fmt.Errorf("launcher: module %q requires parent %q to be enabled", id, *parent)
			}
			next, ok := plan.Modules[*parent]
			if !ok {
				break
			}
			parent = next.Parent
		}
	}

	expectedOrder := make([]string, 0, len(plan.Order))
	for _, id := range plan.Order {
		if enabled[id] {
			expectedOrder = append(expectedOrder, id)
		}
	}
	if len(manifest.RegistrationOrder) != len(expectedOrder) {
		return nil, fmt.Errorf("launcher: registration_order has %d entries, want %d", len(manifest.RegistrationOrder), len(expectedOrder))
	}
	for index, id := range expectedOrder {
		if manifest.RegistrationOrder[index] != id {
			return nil, fmt.Errorf("launcher: registration_order[%d] = %q, want %q", index, manifest.RegistrationOrder[index], id)
		}
	}

	for id := range enabled {
		for _, dependency := range plan.Modules[id].DependsOn.Modules {
			if !enabled[dependency] {
				return nil, fmt.Errorf("launcher: module %q depends on disabled module %q", id, dependency)
			}
		}
	}

	expectedFrontend := map[string]bool{}
	expectedMigrations := map[string]bool{}
	expectedCapabilities := map[string]bool{}
	for id := range enabled {
		module := plan.Modules[id]
		if module.Entries["frontend"] != "" {
			expectedFrontend[id] = true
		}
		if module.Entries["db"] != "" {
			expectedMigrations[id] = true
		}
		for _, capability := range module.Provides.Capabilities {
			expectedCapabilities[capability] = true
		}
	}
	actualFrontend, err := stringSet(manifest.Frontend, "frontend entry")
	if err != nil {
		return nil, err
	}
	if err := equalSet(expectedFrontend, actualFrontend, "frontend"); err != nil {
		return nil, err
	}
	actualMigrations, err := stringSet(manifest.Migrations, "migration entry")
	if err != nil {
		return nil, err
	}
	if err := equalSet(expectedMigrations, actualMigrations, "migrations"); err != nil {
		return nil, err
	}
	actualCapabilities, err := stringSet(manifest.Capabilities, "capability")
	if err != nil {
		return nil, err
	}
	if err := equalSet(expectedCapabilities, actualCapabilities, "capabilities"); err != nil {
		return nil, err
	}

	return &Result{Manifest: manifest, Enabled: enabled}, nil
}
