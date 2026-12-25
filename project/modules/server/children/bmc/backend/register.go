package backend

import (
	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/api/recipe"
)

// CapabilityInventory is the BMC inventory capability ID.
const CapabilityInventory = "server.bmc.inventory"

// Register registers the BMC capabilities provided by this module. Inventory
// is a declarative recipe executed by the kernel; associate stays native.
func Register(deps capapi.Deps, registry capapi.Registry) error {
	handler, err := recipe.New(deps.Modules, "server.bmc", "commands/inventory.yaml", deps.Storage, recipe.WithArtifacts(deps.Artifacts))
	if err != nil {
		return err
	}
	if err := registry.Register(CapabilityInventory, handler); err != nil {
		return err
	}
	return registry.Register(CapabilityAssociate, NewAssociateHandler(deps.Storage))
}
