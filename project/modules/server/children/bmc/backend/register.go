package backend

import capapi "ops-platform/platform/core/api/capabilities"

// Register registers the BMC capabilities provided by this module.
func Register(deps capapi.Deps, registry capapi.Registry) error {
	if err := registry.Register(CapabilityInventory, NewInventoryHandler(ExecRunner{}, deps.Storage)); err != nil {
		return err
	}
	return registry.Register(CapabilityAssociate, NewAssociateHandler(deps.Storage))
}
