package backend

import (
	capapi "ops-platform/platform/core/api/capabilities"
)

// Register registers the read-only storage inventory capability.
//
// Requirement 096 has not sampled live gluster/ctdb/ganesha/samba read-only
// management endpoints yet. The default runner therefore degrades every live
// query to explicit unsupported instead of guessing commands. Controlled
// read-only snapshots supplied in the input are still normalized, and a
// verified read-only adapter can be injected into InventoryHandler.
func Register(_ capapi.Deps, registry capapi.Registry) error {
	return registry.Register(CapabilityInventory, NewInventoryHandler(UnsupportedRunner{Reason: "live_adapter_not_sampled"}))
}
