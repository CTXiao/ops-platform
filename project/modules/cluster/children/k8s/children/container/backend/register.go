package backend

import (
	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/modules/cluster/children/k8s/backend"
)

// Register registers the container info capability.
func Register(_ capapi.Deps, registry capapi.Registry) error {
	return registry.Register(CapabilityInfo, NewInfoHandler(kubectl.ExecRunner{}))
}
