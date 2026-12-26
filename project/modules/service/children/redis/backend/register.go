package backend

import capapi "ops-platform/platform/core/api/capabilities"

// Register registers the Redis read-only topology capability.
func Register(_ capapi.Deps, registry capapi.Registry) error {
	if registry == nil {
		return nil
	}
	return registry.Register(CapabilityTopology, NewHandler())
}
