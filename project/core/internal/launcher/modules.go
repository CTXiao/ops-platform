package launcher

import (
	"fmt"

	capapi "ops-platform/platform/core/api/capabilities"

	blockstoragebackend "ops-platform/platform/modules/cloud/children/blockstorage/backend"
	certbackend "ops-platform/platform/modules/cluster/children/k8s/children/cert/backend"
	containerbackend "ops-platform/platform/modules/cluster/children/k8s/children/container/backend"
	imagebackend "ops-platform/platform/modules/cluster/children/k8s/children/image/backend"
	podbackend "ops-platform/platform/modules/cluster/children/k8s/children/pod/backend"
	osbackend "ops-platform/platform/modules/os/backend"
	bmcbackend "ops-platform/platform/modules/server/children/bmc/backend"
	mysqlbackend "ops-platform/platform/modules/service/children/mysql/backend"
)

// Module is one compiled-in module backend. Go has no dynamic loading, so the
// builder-generated start manifest decides which of these are registered at
// runtime; the list itself is the only place modules are imported.
type Module struct {
	ID       string
	Register func(capapi.Deps, capapi.Registry) error
}

// Modules is the compiled-in module set. Add a module here when it gains a Go
// backend; builder/launcher still decide whether it is enabled.
var Modules = []Module{
	{ID: "os", Register: osbackend.Register},
	{ID: "server.bmc", Register: bmcbackend.Register},
	{ID: "cluster.k8s.cert", Register: certbackend.Register},
	{ID: "cluster.k8s.container", Register: containerbackend.Register},
	{ID: "cluster.k8s.image", Register: imagebackend.Register},
	{ID: "cluster.k8s.pod", Register: podbackend.Register},
	{ID: "service.mysql", Register: mysqlbackend.Register},
	{ID: "cloud.blockstorage", Register: blockstoragebackend.Register},
}

// RegisterEnabled registers backends for enabled modules only.
func RegisterEnabled(deps capapi.Deps, enabled map[string]bool, registry capapi.Registry) error {
	for _, module := range Modules {
		if !enabled[module.ID] {
			continue
		}
		if err := module.Register(deps, registry); err != nil {
			return fmt.Errorf("launcher: register %s: %w", module.ID, err)
		}
	}
	return nil
}
