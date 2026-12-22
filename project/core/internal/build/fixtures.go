package build

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type fixtureDocument struct {
	Capabilities map[string]struct {
		Input map[string]any `json:"input"`
	} `json:"capabilities"`
}

// validateFixtures requires every capability to have a fixture next to module.json.
func validateFixtures(module *Module) error {
	if len(module.Provides.Capabilities) == 0 {
		return nil
	}
	path := filepath.Join(module.dir, "fixtures.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("fixtures.json is required for modules with capabilities")
	}
	var document fixtureDocument
	if err := json.Unmarshal(raw, &document); err != nil {
		return fmt.Errorf("fixtures.json: %w", err)
	}
	for _, capability := range module.Provides.Capabilities {
		if _, ok := document.Capabilities[capability]; !ok {
			return fmt.Errorf("fixtures.json lacks capability %q", capability)
		}
	}
	return nil
}
