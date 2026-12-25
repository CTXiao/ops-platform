package build

import (
	"os"
	"path/filepath"
	"testing"
)

const validRecipe = `spec: recipe/v1
id: net.device.inventory
version: 1
steps:
  - id: mc
    run: echo
    parse: kv
`

func recipeModule(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	doc := baseModule("net", TypeService, nil, nil, []string{"net.device.inventory"})
	doc["entries"] = map[string]string{"commands": "commands"}
	doc["extension"] = map[string]any{"recipe_capabilities": []string{"net.device.inventory"}}
	writeModuleOpt(t, root, "modules/net", doc, false)
	if err := os.MkdirAll(filepath.Join(root, "modules", "net", "commands"), 0o755); err != nil {
		t.Fatalf("mkdir commands: %v", err)
	}
	return root
}

func writeRecipeFile(t *testing.T, root, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, "modules", "net", "commands", name), []byte(body), 0o644); err != nil {
		t.Fatalf("write recipe: %v", err)
	}
}

func TestScanAcceptsRecipe(t *testing.T) {
	root := recipeModule(t)
	writeRecipeFile(t, root, "inventory.yaml", validRecipe)
	plan, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if plan.Modules["net"] == nil {
		t.Fatal("net module missing from plan")
	}
}

func TestScanRejectsMissingRecipeFile(t *testing.T) {
	root := recipeModule(t)
	scanError(t, root, "has no commands file")
}

func TestScanRejectsRecipeForUndeclaredCapability(t *testing.T) {
	root := recipeModule(t)
	writeRecipeFile(t, root, "inventory.yaml", `spec: recipe/v1
id: net.device.other
version: 1
steps:
  - id: mc
    run: echo
`)
	scanError(t, root, "not declared")
}

func TestScanRejectsUnknownRecipeKey(t *testing.T) {
	root := recipeModule(t)
	writeRecipeFile(t, root, "inventory.yaml", validRecipe+"surprise: true\n")
	scanError(t, root, "surprise")
}
