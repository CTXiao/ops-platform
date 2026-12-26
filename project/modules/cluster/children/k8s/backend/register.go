package kubectl

import capapi "ops-platform/platform/core/api/capabilities"

// Register registers the read-only Kubernetes inventory capability.
func Register(_ capapi.Deps, registry capapi.Registry) error {
	return registry.Register(CapabilityInventory, NewInventoryHandler(ExecRunner{}))
}
