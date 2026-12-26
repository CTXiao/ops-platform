package backend

import capapi "ops-platform/platform/core/api/capabilities"

// Register registers the service endpoint read-only inspection capability.
func Register(_ capapi.Deps, registry capapi.Registry) error {
	if registry == nil {
		return nil
	}
	return registry.Register(CapabilityInspect, NewHandler())
}
