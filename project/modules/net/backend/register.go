package backend

import (
	"errors"

	capapi "ops-platform/platform/core/api/capabilities"
)

// Register registers the read-only net inventory capability. The handler
// consumes observation snapshots only; it never opens a network connection,
// resolves credentials, writes storage or writes raw artifacts.
func Register(_ capapi.Deps, registry capapi.Registry) error {
	if registry == nil {
		return errors.New("net inventory: registry is nil")
	}
	return registry.Register(CapabilityInventory, NewHandler())
}
