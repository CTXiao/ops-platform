package backend

import (
	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/api/recipe"
)

// CapabilityInventory is the BMC inventory capability ID.
const CapabilityInventory = "server.bmc.inventory"

// Register registers the BMC capabilities provided by this module. The IPMI
// inventory is a declarative recipe executed by the kernel; associate and the
// Redfish GET-only inventory are native.
func Register(deps capapi.Deps, registry capapi.Registry) error {
	handler, err := recipe.New(deps.Modules, "server.bmc", "commands/inventory.yaml", deps.Storage, recipe.WithArtifacts(deps.Artifacts))
	if err != nil {
		return err
	}
	if err := registry.Register(CapabilityInventory, handler); err != nil {
		return err
	}
	if err := registry.Register(CapabilityAssociate, NewAssociateHandler(deps.Storage)); err != nil {
		return err
	}
	// Native read-only Redfish inventory. It writes no business objects or raw
	// responses; its only output is a normalized, sanitized Result.
	return registry.Register(CapabilityRedfishInventory, NewRedfishHandler())
}
