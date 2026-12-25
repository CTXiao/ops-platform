package build

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// sourceEntries are compiled into the binary and absent from a packaged tree.
var sourceEntries = map[string]bool{"backend": true, "api": true}

func validateEntries(dir, moduleType string, entries map[string]string, packaged bool) error {
	if len(entries) == 0 {
		return fmt.Errorf("entries must not be empty")
	}
	keys := make([]string, 0, len(entries))
	for key := range entries {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if !entryKeys[key] {
			return fmt.Errorf("entries.%s is not an allowed entry", key)
		}
		if packaged && sourceEntries[key] {
			continue
		}
		value := strings.TrimSpace(entries[key])
		if value == "" {
			return fmt.Errorf("entries.%s is empty", key)
		}
		if filepath.IsAbs(value) {
			return fmt.Errorf("entries.%s must be relative, got %q", key, value)
		}
		target := filepath.Join(dir, filepath.FromSlash(value))
		rel, relErr := filepath.Rel(dir, target)
		if relErr != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return fmt.Errorf("entries.%s escapes the module directory: %q", key, value)
		}
		if _, statErr := os.Stat(target); statErr != nil {
			return fmt.Errorf("entries.%s does not exist: %q", key, value)
		}
		if key == "commands" {
			if info, statErr := os.Stat(target); statErr != nil || !info.IsDir() {
				return fmt.Errorf("entries.commands must be a directory: %q", value)
			}
		}
	}
	if moduleType == TypeOrchestration {
		workflow, ok := entries["workflow"]
		if !ok {
			return fmt.Errorf("orchestration must declare entries.workflow")
		}
		ext := strings.ToLower(filepath.Ext(workflow))
		if ext != ".yaml" && ext != ".yml" {
			return fmt.Errorf("entries.workflow must be .yaml or .yml, got %q", workflow)
		}
	}
	return nil
}

func validateCompatibility(raw json.RawMessage) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return fmt.Errorf("compatibility must be an object: %w", err)
	}
	for _, key := range []string{"object_types", "vendors", "models", "os_versions"} {
		value, ok := fields[key]
		if !ok {
			return fmt.Errorf("compatibility.%s is required", key)
		}
		if string(value) == "null" {
			return fmt.Errorf("compatibility.%s must be an array", key)
		}
		var items []string
		if err := json.Unmarshal(value, &items); err != nil {
			return fmt.Errorf("compatibility.%s must be an array of strings", key)
		}
		for _, item := range items {
			if strings.TrimSpace(item) == "" {
				return fmt.Errorf("compatibility.%s contains an empty string", key)
			}
		}
	}
	return nil
}

func compatibilityOverlap(left, right Compatibility) bool {
	return overlapStrings(left.ObjectTypes, right.ObjectTypes) &&
		overlapStrings(left.Vendors, right.Vendors) &&
		overlapStrings(left.Models, right.Models) &&
		overlapStrings(left.OSVersions, right.OSVersions)
}

func overlapStrings(left, right []string) bool {
	if len(left) == 0 || len(right) == 0 {
		return true
	}
	seen := make(map[string]bool, len(left))
	for _, item := range left {
		seen[item] = true
	}
	for _, item := range right {
		if seen[item] {
			return true
		}
	}
	return false
}

func validateRelations(plan *Plan) []error {
	var errs []error
	ids := make([]string, 0, len(plan.Modules))
	for id := range plan.Modules {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	for _, id := range ids {
		module := plan.Modules[id]
		if module.Parent != nil && strings.TrimSpace(*module.Parent) != "" {
			parent, ok := plan.Modules[*module.Parent]
			if !ok {
				errs = append(errs, fmt.Errorf("%s: parent %q is not a loaded module", module.Path, *module.Parent))
			} else if module.Type == TypeOrchestration {
				if parent.Type != TypeGroup {
					errs = append(errs, fmt.Errorf("%s: parent %q must be type group, got %q", module.Path, *module.Parent, parent.Type))
				}
				if parent.rootName != "orchestrations" || len(parent.segments) != 1 {
					errs = append(errs, fmt.Errorf("%s: parent %q must be at orchestrations/<context>", module.Path, *module.Parent))
				}
			}
		}
		for _, dependency := range module.DependsOn.Modules {
			if dependency == module.ID {
				errs = append(errs, fmt.Errorf("%s: depends_on.modules must not reference itself", module.Path))
				continue
			}
			if _, ok := plan.Modules[dependency]; !ok {
				errs = append(errs, fmt.Errorf("%s: unknown module dependency %q", module.Path, dependency))
			}
		}
		childrenDir := filepath.Join(module.dir, "children")
		for _, childID := range module.Children {
			if !strings.HasPrefix(childID, module.ID+".") {
				errs = append(errs, fmt.Errorf("%s: child %q must be prefixed with %q", module.Path, childID, module.ID+"."))
				continue
			}
			name := strings.TrimPrefix(childID, module.ID+".")
			if name == "" || strings.Contains(name, ".") {
				errs = append(errs, fmt.Errorf("%s: child %q is not a direct child of %q", module.Path, childID, module.ID))
				continue
			}
			childFile := filepath.Join(childrenDir, name, "module.json")
			if _, statErr := os.Stat(childFile); statErr != nil {
				errs = append(errs, fmt.Errorf("%s: child %q directory is missing", module.Path, childID))
				continue
			}
			child, ok := plan.Modules[childID]
			if !ok {
				errs = append(errs, fmt.Errorf("%s: child %q was not loaded", module.Path, childID))
				continue
			}
			if child.Parent == nil || *child.Parent != module.ID {
				errs = append(errs, fmt.Errorf("%s: child %q parent does not match", module.Path, childID))
			}
		}
		entries, readErr := os.ReadDir(childrenDir)
		if readErr != nil {
			if !errors.Is(readErr, os.ErrNotExist) {
				errs = append(errs, fmt.Errorf("%s: read children: %v", module.Path, readErr))
			}
			continue
		}
		listed := map[string]bool{}
		for _, childID := range module.Children {
			listed[childID] = true
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			if _, statErr := os.Stat(filepath.Join(childrenDir, entry.Name(), "module.json")); statErr != nil {
				continue
			}
			childID := module.ID + "." + entry.Name()
			if !listed[childID] {
				errs = append(errs, fmt.Errorf("%s: child directory %q is not listed in children", module.Path, childID))
			}
		}
	}
	return errs
}

func sortedModuleIDs(plan *Plan) []string {
	ids := make([]string, 0, len(plan.Modules))
	for id := range plan.Modules {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func registrationOrder(plan *Plan) ([]string, error) {
	indegree := map[string]int{}
	edges := map[string][]string{}
	for id := range plan.Modules {
		indegree[id] = 0
	}
	addEdge := func(from, to string) {
		edges[from] = append(edges[from], to)
		indegree[to]++
	}
	for _, module := range plan.Modules {
		for _, dependency := range module.DependsOn.Modules {
			if _, ok := plan.Modules[dependency]; ok {
				addEdge(dependency, module.ID)
			}
		}
		for _, child := range module.Children {
			if _, ok := plan.Modules[child]; ok {
				addEdge(module.ID, child)
			}
		}
	}
	var ready []string
	for id, degree := range indegree {
		if degree == 0 {
			ready = append(ready, id)
		}
	}
	sort.Strings(ready)
	order := make([]string, 0, len(plan.Modules))
	for len(ready) > 0 {
		id := ready[0]
		ready = ready[1:]
		order = append(order, id)
		next := append([]string(nil), edges[id]...)
		sort.Strings(next)
		for _, child := range next {
			indegree[child]--
			if indegree[child] == 0 {
				ready = append(ready, child)
				sort.Strings(ready)
			}
		}
	}
	if len(order) != len(plan.Modules) {
		return order, fmt.Errorf("module dependency cycle detected")
	}
	return order, nil
}

func modulePath(root, dir string) (string, []string, error) {
	rel, err := filepath.Rel(root, dir)
	if err != nil {
		return "", nil, fmt.Errorf("relative path: %w", err)
	}
	segments := strings.Split(filepath.ToSlash(rel), "/")
	rootName := ""
	start := -1
	if moduleRoots[segments[0]] {
		rootName = segments[0]
		start = 1
	} else if moduleRoots[filepath.Base(root)] {
		rootName = filepath.Base(root)
		start = 0
	}
	if start < 0 {
		return "", nil, fmt.Errorf("module.json is not under modules/, orchestrations/, or packages/")
	}
	var path []string
	for _, segment := range segments[start:] {
		if segment == "" || segment == "." {
			continue
		}
		if segment == "children" {
			path = append(path, segment)
			continue
		}
		if !segmentRE.MatchString(segment) {
			return "", nil, fmt.Errorf("invalid module directory %q", segment)
		}
		path = append(path, segment)
	}
	if len(path) == 0 {
		return "", nil, fmt.Errorf("module.json must be inside a named module directory")
	}
	return rootName, path, nil
}

func partsFromSegments(segments []string) []string {
	parts := make([]string, 0, len(segments))
	for _, segment := range segments {
		if segment != "children" {
			parts = append(parts, segment)
		}
	}
	return parts
}

func relative(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(rel)
}

func parentValue(parent *string) string {
	if parent == nil {
		return "null"
	}
	return *parent
}
