package launcher

import (
	"fmt"

	capapi "ops-platform/platform/core/api/capabilities"

	cephbackend "ops-platform/platform/modules/cluster/children/ceph/backend"
	k8sbackend "ops-platform/platform/modules/cluster/children/k8s/backend"
	certbackend "ops-platform/platform/modules/cluster/children/k8s/children/cert/backend"
	containerbackend "ops-platform/platform/modules/cluster/children/k8s/children/container/backend"
	imagebackend "ops-platform/platform/modules/cluster/children/k8s/children/image/backend"
	podbackend "ops-platform/platform/modules/cluster/children/k8s/children/pod/backend"
	lbbackend "ops-platform/platform/modules/lb/backend"
	netbackend "ops-platform/platform/modules/net/backend"
	openstackbackend "ops-platform/platform/modules/openstack/backend"
	osbackend "ops-platform/platform/modules/os/backend"
	bmcbackend "ops-platform/platform/modules/server/children/bmc/backend"
	endpointbackend "ops-platform/platform/modules/service/children/endpoint/backend"
	mysqlbackend "ops-platform/platform/modules/service/children/mysql/backend"
	redisbackend "ops-platform/platform/modules/service/children/redis/backend"
	storagebackend "ops-platform/platform/modules/storage/backend"
	virtbackend "ops-platform/platform/modules/virt/backend"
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
	{ID: "net", Register: netbackend.Register},
	{ID: "lb", Register: lbbackend.Register},
	{ID: "openstack", Register: openstackbackend.Register},
	{ID: "virt", Register: virtbackend.Register},
	{ID: "storage", Register: storagebackend.Register},
	{ID: "cluster.ceph", Register: cephbackend.Register},
	{ID: "cluster.k8s", Register: k8sbackend.Register},
	{ID: "cluster.k8s.cert", Register: certbackend.Register},
	{ID: "cluster.k8s.container", Register: containerbackend.Register},
	{ID: "cluster.k8s.image", Register: imagebackend.Register},
	{ID: "cluster.k8s.pod", Register: podbackend.Register},
	{ID: "service.redis", Register: redisbackend.Register},
	{ID: "service.endpoint", Register: endpointbackend.Register},
	{ID: "service.mysql", Register: mysqlbackend.Register},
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
