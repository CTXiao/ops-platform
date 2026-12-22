package backend

import capapi "ops-platform/platform/core/api/capabilities"

// Register registers the block storage order capability.
func Register(_ capapi.Deps, registry capapi.Registry) error {
	return registry.Register(CapabilityOrder, NewOrderHandler(HTTPClient{}))
}
