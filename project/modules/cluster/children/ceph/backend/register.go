package ceph

import capapi "ops-platform/platform/core/api/capabilities"

// Register registers the read-only Ceph inventory capability. Until a
// server-bound project/target runner is injected by the platform integration,
// the registered handler fails closed with target_binding_required and never
// executes local ceph or radosgw-admin binaries from the platform environment.
func Register(_ capapi.Deps, registry capapi.Registry) error {
	return registry.Register(CapabilityInventory, NewBoundInventoryHandler())
}
