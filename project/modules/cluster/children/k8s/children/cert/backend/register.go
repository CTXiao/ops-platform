package backend

import (
	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/modules/cluster/children/k8s/backend"
)

// Register registers the certificate replace capability (high risk).
func Register(_ capapi.Deps, registry capapi.Registry) error {
	return registry.Register(CapabilityReplace, NewReplaceHandler(kubectl.ExecRunner{}))
}
