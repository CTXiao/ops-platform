package backend

import capapi "ops-platform/platform/core/api/capabilities"

// Register registers both read-only virt capabilities. Registration errors are
// returned to the launcher and never silently skipped.
func Register(_ capapi.Deps, registry capapi.Registry) error {
	handler := NewHandler()
	if err := registry.Register(CapabilityInventory, handler); err != nil {
		return err
	}
	return registry.Register(CapabilityCollect, handler)
}
