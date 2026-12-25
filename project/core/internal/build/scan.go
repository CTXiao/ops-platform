package build

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Scan walks a source tree. A module.json carrying "packaged": true is rejected:
// compiled entries must only be accepted by ScanPackaged.
func Scan(root string) (*Plan, error) {
	return scan(root, false)
}

// ScanPackaged walks a single-directory product. Modules marked "packaged": true
// may omit backend/api entries because those are compiled into the binary.
func ScanPackaged(root string) (*Plan, error) {
	return scan(root, true)
}

func scan(root string, packaged bool) (*Plan, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("build: resolve root: %w", err)
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		return nil, fmt.Errorf("build: stat root: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("build: root %s is not a directory", absRoot)
	}

	plan := &Plan{
		Root:         absRoot,
		Modules:      map[string]*Module{},
		Capabilities: map[string][]string{},
	}

	var errs []error
	var files []string
	walkErr := filepath.WalkDir(absRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			// The root itself is always scanned; only nested dirs are skipped, so a
			// packaged tree named "dist" can still be built or served.
			if path != absRoot && skipDirs[entry.Name()] {
				return fs.SkipDir
			}
			return nil
		}
		if entry.Name() == "module.json" {
			files = append(files, path)
		}
		return nil
	})
	if walkErr != nil {
		return nil, fmt.Errorf("build: walk root: %w", walkErr)
	}
	sort.Strings(files)

	for _, file := range files {
		module, decodeErr := decodeModule(absRoot, file, packaged)
		if decodeErr != nil {
			errs = append(errs, fmt.Errorf("%s: %w", relative(absRoot, filepath.Dir(file)), decodeErr))
			continue
		}
		if existing, ok := plan.Modules[module.ID]; ok {
			errs = append(errs, fmt.Errorf("%s: duplicate module id %q (already defined at %s)", module.Path, module.ID, existing.Path))
			continue
		}
		plan.Modules[module.ID] = module
		for _, capability := range module.Provides.Capabilities {
			plan.Capabilities[capability] = append(plan.Capabilities[capability], module.ID)
		}
	}

	platformVersion, versionErr := PlatformVersion(absRoot)
	if versionErr == nil {
		for _, id := range sortedModuleIDs(plan) {
			module := plan.Modules[id]
			if !Satisfies(platformVersion, module.DependsOn.Platform) {
				errs = append(errs, fmt.Errorf("%s: depends_on.platform %q is not satisfied by platform %s", module.Path, module.DependsOn.Platform, platformVersion))
			}
		}
	}
	errs = append(errs, validateRelations(plan)...)
	errs = append(errs, validateRegistry(plan)...)
	errs = append(errs, validateTaxonomy(plan)...)
	errs = append(errs, validateFunctions(plan)...)
	errs = append(errs, validateOrchestrations(plan)...)
	errs = append(errs, loadUIFragments(plan)...)

	for capability, owners := range plan.Capabilities {
		sort.Strings(owners)
		plan.Capabilities[capability] = owners
		contracts := 0
		for _, owner := range owners {
			if plan.Modules[owner].Type != TypeAdapter {
				contracts++
			}
		}
		if contracts > 1 {
			errs = append(errs, fmt.Errorf("capability %q is declared as a contract by multiple modules: %s", capability, strings.Join(owners, ", ")))
		}
		var adapters []*Module
		for _, owner := range owners {
			if plan.Modules[owner].Type == TypeAdapter {
				adapters = append(adapters, plan.Modules[owner])
			}
		}
		for i := 0; i < len(adapters); i++ {
			for j := i + 1; j < len(adapters); j++ {
				if compatibilityOverlap(adapters[i].Compatibility, adapters[j].Compatibility) {
					errs = append(errs, fmt.Errorf("capability %q has overlapping adapters %s and %s", capability, adapters[i].ID, adapters[j].ID))
				}
			}
		}
	}

	order, orderErr := registrationOrder(plan)
	if orderErr != nil {
		errs = append(errs, orderErr)
	}
	plan.Order = order

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return plan, nil
}

func decodeModule(root, file string, packaged bool) (*Module, error) {
	raw, readErr := os.ReadFile(file)
	if readErr != nil {
		return nil, fmt.Errorf("read: %w", readErr)
	}
	var fields map[string]json.RawMessage
	if unmarshalErr := json.Unmarshal(raw, &fields); unmarshalErr != nil {
		return nil, fmt.Errorf("json: %w", unmarshalErr)
	}
	var missing []string
	for _, key := range requiredKeys {
		if _, ok := fields[key]; !ok {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required field(s): %s", strings.Join(missing, ", "))
	}
	if _, ok := fields["path"]; ok {
		return nil, fmt.Errorf("unknown field \"path\": path is derived from the directory")
	}

	var module Module
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decodeErr := decoder.Decode(&module); decodeErr != nil {
		return nil, fmt.Errorf("decode: %w", decodeErr)
	}
	if compatibilityErr := validateCompatibility(fields["compatibility"]); compatibilityErr != nil {
		return nil, compatibilityErr
	}

	dir := filepath.Dir(file)
	module.dir = dir
	module.Path = relative(root, dir)
	rootName, segments, pathErr := modulePath(root, dir)
	if pathErr != nil {
		return nil, pathErr
	}
	module.rootName = rootName
	module.segments = segments
	parts := partsFromSegments(segments)
	expectedID := strings.Join(parts, ".")
	if module.SchemaVersion != "1.0" {
		return nil, fmt.Errorf("schema_version must be 1.0, got %q", module.SchemaVersion)
	}
	if module.ID != expectedID {
		return nil, fmt.Errorf("id %q does not match path-derived id %q", module.ID, expectedID)
	}
	if !moduleTypes[module.Type] {
		return nil, fmt.Errorf("unknown type %q", module.Type)
	}
	if module.Type == TypeOrchestration {
		if rootName != "orchestrations" || len(segments) != 3 || segments[1] != "children" {
			return nil, fmt.Errorf("orchestration must be at orchestrations/<context>/children/<name>/module.json")
		}
		if len(module.Provides.Capabilities) > 0 {
			return nil, fmt.Errorf("orchestration must not declare capabilities")
		}
	}
	if !semverRE.MatchString(module.Version) {
		return nil, fmt.Errorf("version %q is not semver", module.Version)
	}
	if strings.TrimSpace(module.DisplayName) == "" {
		return nil, fmt.Errorf("display_name is empty")
	}
	if strings.TrimSpace(module.DependsOn.Platform) == "" {
		return nil, fmt.Errorf("depends_on.platform is empty")
	}
	for _, contract := range module.DependsOn.Contracts {
		if !contractRE.MatchString(contract) {
			return nil, fmt.Errorf("invalid contract %q; want <ns>@<major>.x", contract)
		}
	}
	wantParent := ""
	if len(parts) > 1 {
		wantParent = strings.Join(parts[:len(parts)-1], ".")
	}
	if wantParent == "" {
		if module.Parent != nil && strings.TrimSpace(*module.Parent) != "" {
			return nil, fmt.Errorf("parent must be null for top-level module, got %q", *module.Parent)
		}
	} else if module.Parent == nil || *module.Parent != wantParent {
		return nil, fmt.Errorf("parent %v does not match path-derived parent %q", parentValue(module.Parent), wantParent)
	}

	if module.Packaged && !packaged {
		return nil, fmt.Errorf("packaged=true is only valid in a packaged tree; use ScanPackaged")
	}
	if entriesErr := validateEntries(dir, module.Type, module.Entries, module.Packaged && packaged); entriesErr != nil {
		return nil, entriesErr
	}
	if fixtureErr := validateFixtures(&module); fixtureErr != nil {
		return nil, fixtureErr
	}
	if recipeErr := validateRecipes(&module); recipeErr != nil {
		return nil, recipeErr
	}
	if registryErr := validateModuleRegistry(&module); registryErr != nil {
		return nil, registryErr
	}
	seen := map[string]bool{}
	for _, child := range module.Children {
		if strings.TrimSpace(child) == "" {
			return nil, fmt.Errorf("children contains an empty id")
		}
		if seen[child] {
			return nil, fmt.Errorf("children lists %q twice", child)
		}
		seen[child] = true
	}
	provides := map[string]bool{}
	for _, capability := range module.Provides.Capabilities {
		if strings.TrimSpace(capability) == "" {
			return nil, fmt.Errorf("provides.capabilities contains an empty id")
		}
		if provides[capability] {
			return nil, fmt.Errorf("provides.capabilities lists %q twice", capability)
		}
		if !capabilityRE.MatchString(capability) {
			return nil, fmt.Errorf("invalid capability id %q", capability)
		}
		provides[capability] = true
	}
	return &module, nil
}
