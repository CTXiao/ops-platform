package backend

import capapi "ops-platform/platform/core/api/capabilities"

// Register registers the MySQL inventory capability.
func Register(_ capapi.Deps, registry capapi.Registry) error {
	return registry.Register(CapabilityInventory, NewInventoryHandler(ExecRunner{}))
}
