package build

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ops-platform/platform/core/api/recipe"
)

// validateRecipes enforces that every declared commands file is a valid recipe
// belonging to a capability of this module, and that declared recipe
// capabilities actually have a file.
func validateRecipes(module *Module) error {
	entry, ok := module.Entries["commands"]
	if !ok {
		return nil
	}
	dir := filepath.Join(module.dir, entry)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("%s: entries.commands: %w", module.Path, err)
	}
	declared := map[string]bool{}
	for _, capability := range module.Provides.Capabilities {
		declared[capability] = true
	}
	seen := map[string]string{}
	for _, file := range entries {
		if file.IsDir() {
			continue
		}
		name := strings.ToLower(file.Name())
		if !strings.HasSuffix(name, ".yaml") && !strings.HasSuffix(name, ".yml") {
			continue
		}
		path := filepath.Join(dir, file.Name())
		value, loadErr := recipe.LoadFile(path)
		if loadErr != nil {
			return loadErr
		}
		if !declared[value.ID] {
			return fmt.Errorf("%s: recipe id %q is not declared in provides.capabilities", path, value.ID)
		}
		if previous, exists := seen[value.ID]; exists {
			return fmt.Errorf("%s: recipe id %q already used by %s", path, value.ID, previous)
		}
		seen[value.ID] = path
	}
	required, requiredErr := extensionStrings(module, "recipe_capabilities")
	if requiredErr != nil {
		return requiredErr
	}
	for _, capability := range required {
		if !declared[capability] {
			return fmt.Errorf("%s: recipe_capabilities lists undeclared capability %q", module.Path, capability)
		}
		if _, exists := seen[capability]; !exists {
			return fmt.Errorf("%s: recipe capability %q has no commands file", module.Path, capability)
		}
	}
	return nil
}

func extensionStrings(module *Module, key string) ([]string, error) {
	raw, ok := module.Extension[key]
	if !ok {
		return nil, nil
	}
	var values []string
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, fmt.Errorf("%s: extension.%s must be an array of strings", module.Path, key)
	}
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			return nil, fmt.Errorf("%s: extension.%s contains an empty string", module.Path, key)
		}
	}
	return values, nil
}
