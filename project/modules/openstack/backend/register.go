package backend

import capapi "ops-platform/platform/core/api/capabilities"

// Register registers both read-only OpenStack capabilities. Both share the same
// stateless handler; registration errors are returned, never skipped.
func Register(_ capapi.Deps, registry capapi.Registry) error {
	handler := NewHandler()
	if err := registry.Register(CapabilityInventory, handler); err != nil {
		return err
	}
	return registry.Register(CapabilityCollect, handler)
}
