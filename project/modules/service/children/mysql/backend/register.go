package backend

import (
	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/api/recipe"
)

// Register registers the MySQL inventory capability from its recipe.
func Register(deps capapi.Deps, registry capapi.Registry) error {
	handler, err := recipe.New(deps.Modules, "service.mysql", "commands/inventory.yaml", deps.Storage, recipe.WithArtifacts(deps.Artifacts))
	if err != nil {
		return err
	}
	return registry.Register(CapabilityInventory, handler)
}

// CapabilityInventory is the MySQL inventory capability ID.
const CapabilityInventory = "service.mysql.inventory"
