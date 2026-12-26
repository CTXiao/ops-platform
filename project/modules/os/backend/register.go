package backend

import (
	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/api/recipe"
)

// Register registers the OS capabilities provided by this module. Inventory
// stays a declarative recipe; resource normalization is native and read-only.
func Register(deps capapi.Deps, registry capapi.Registry) error {
	handler, err := recipe.New(deps.Modules, "os", "commands/inventory.yaml", deps.Storage, recipe.WithArtifacts(deps.Artifacts))
	if err != nil {
		return err
	}
	if err := registry.Register(CapabilityInventory, handler); err != nil {
		return err
	}
	return registry.Register(CapabilityResources, NewResourcesHandler())
}

// CapabilityInventory is the OS inventory capability ID.
const CapabilityInventory = "os.inventory"
