package backend

// Capability IDs owned by the openstack module.
const (
	CapabilityInventory = "openstack.inventory"
	CapabilityCollect   = "openstack.collect"
)

// Top-level inventory status values.
const (
	StatusOK       = "ok"
	StatusPartial  = "partial"
	StatusDegraded = "degraded"
	StatusError    = "error"
)

// Per-capability and per-item status values.
const (
	CapOK           = "ok"
	CapPartial      = "partial"
	CapDegraded     = "degraded"
	CapUnauthorized = "unauthorized"
	CapForbidden    = "forbidden"
	CapUnavailable  = "unavailable"
	CapTimeout      = "timeout"
	CapUnsupported  = "unsupported"
	CapUnknown      = "unknown"
)

// Scopes used on normalized objects.
const (
	ScopeStatic  = "static"
	ScopeDynamic = "dynamic"
)

// Input is the bounded runtime input of the read-only inventory capability.
// Endpoint, token and the authoritative project identity are never accepted
// from input: they are resolved at the execution boundary from the project
// bound read-only credential referenced by CredentialID. ProjectID is an
// optional redundant assertion that must equal the bound credential project.
type Input struct {
	CredentialID string `json:"credential_id"`
	ProjectID    string `json:"project_id,omitempty"`
	Region       string `json:"region,omitempty"`
}

// CapabilityState is the explicit outcome of one read-only collection step.
type CapabilityState struct {
	Name       string `json:"name"`
	Status     string `json:"status"`
	Items      int    `json:"items,omitempty"`
	HTTPStatus int    `json:"http_status,omitempty"`
	Detail     string `json:"detail,omitempty"`
	ObservedAt string `json:"observed_at"`
}

// Evidence is a safe collection record: capability, source, time and counts
// only. It never contains URLs, headers, tokens or response bodies.
type Evidence struct {
	ID         string `json:"id"`
	Capability string `json:"capability"`
	Source     string `json:"source"`
	ObservedAt string `json:"observed_at"`
	Status     string `json:"status"`
	Method     string `json:"method,omitempty"`
	HTTPStatus int    `json:"http_status,omitempty"`
	Items      int    `json:"items,omitempty"`
	Detail     string `json:"detail,omitempty"`
}

// Object is one normalized OpenStack object with opaque normalized ID.
type Object struct {
	Type          string   `json:"type"`
	ID            string   `json:"id"`
	Scope         string   `json:"scope"`
	Status        string   `json:"status,omitempty"`
	ObservedAt    string   `json:"observed_at,omitempty"`
	Static        any      `json:"static,omitempty"`
	Dynamic       any      `json:"dynamic,omitempty"`
	MissingFields []string `json:"missing_fields,omitempty"`
}

// Relation is one normalized edge between emitted objects.
type Relation struct {
	Kind       string `json:"kind"`
	SourceType string `json:"source_type"`
	TargetType string `json:"target_type"`
	SourceID   string `json:"source_id"`
	TargetID   string `json:"target_id"`
	ObservedAt string `json:"observed_at,omitempty"`
}

// VersionSummary is static API version discovery evidence.
type VersionSummary struct {
	ServiceType string `json:"service_type"`
	Version     string `json:"version"`
	Status      string `json:"status"`
	Detail      string `json:"detail,omitempty"`
}

// ServiceSummary is a static service catalog entry without endpoint URLs.
type ServiceSummary struct {
	Ref            string   `json:"ref"`
	ServiceType    string   `json:"service_type"`
	ServiceName    string   `json:"service_name,omitempty"`
	Regions        []string `json:"regions"`
	Interfaces     []string `json:"interfaces"`
	EndpointCount  int      `json:"endpoint_count"`
	APIVersion     string   `json:"api_version"`
	VersionStatus  string   `json:"version_status"`
	SelectedRegion string   `json:"selected_region,omitempty"`
	Status         string   `json:"status"`
}

// StaticModel groups static OpenStack metadata separated from runtime state.
type StaticModel struct {
	ObservedAt string           `json:"observed_at"`
	CloudRef   string           `json:"cloud_ref"`
	AuthScope  string           `json:"auth_scope"`
	ProjectRef string           `json:"project_ref"`
	Regions    []string         `json:"regions"`
	Services   []ServiceSummary `json:"services"`
	Versions   []VersionSummary `json:"versions"`
}

// HypervisorSummary is a normalized compute hypervisor summary.
type HypervisorSummary struct {
	Ref            string   `json:"ref"`
	State          string   `json:"state"`
	AdminState     string   `json:"admin_state,omitempty"`
	HypervisorType string   `json:"hypervisor_type,omitempty"`
	VCPUs          *int     `json:"vcpus,omitempty"`
	VCPUsUsed      *int     `json:"vcpus_used,omitempty"`
	MemoryMB       *int     `json:"memory_mb,omitempty"`
	MemoryMBUsed   *int     `json:"memory_mb_used,omitempty"`
	LocalGB        *int     `json:"local_gb,omitempty"`
	LocalGBUsed    *int     `json:"local_gb_used,omitempty"`
	RunningVMs     *int     `json:"running_vms,omitempty"`
	FieldsStatus   string   `json:"fields_status"`
	MissingFields  []string `json:"missing_fields,omitempty"`
}

// InstanceSummary intentionally excludes names, addresses, user data, metadata
// and keys; only normalized identity and resource/flavor summary remain.
type InstanceSummary struct {
	Ref              string   `json:"ref"`
	HostRef          string   `json:"host_ref,omitempty"`
	Status           string   `json:"status"`
	AvailabilityZone string   `json:"availability_zone,omitempty"`
	VCPUs            *int     `json:"vcpus,omitempty"`
	RAMMB            *int     `json:"ram_mb,omitempty"`
	DiskGB           *int     `json:"disk_gb,omitempty"`
	FieldsStatus     string   `json:"fields_status"`
	MissingFields    []string `json:"missing_fields,omitempty"`
}

// NetworkAgentSummary is a normalized Neutron agent summary.
type NetworkAgentSummary struct {
	Ref           string   `json:"ref"`
	AgentType     string   `json:"agent_type,omitempty"`
	HostRef       string   `json:"host_ref,omitempty"`
	Alive         *bool    `json:"alive,omitempty"`
	AdminStateUp  *bool    `json:"admin_state_up,omitempty"`
	FieldsStatus  string   `json:"fields_status"`
	MissingFields []string `json:"missing_fields,omitempty"`
}

// NetworkSummary is a normalized Neutron network summary without names,
// provider identifiers or subnet IDs.
type NetworkSummary struct {
	Ref           string   `json:"ref"`
	Status        string   `json:"status"`
	AdminStateUp  *bool    `json:"admin_state_up,omitempty"`
	Shared        *bool    `json:"shared,omitempty"`
	External      *bool    `json:"external,omitempty"`
	MTU           *int     `json:"mtu,omitempty"`
	SubnetCount   *int     `json:"subnet_count,omitempty"`
	FieldsStatus  string   `json:"fields_status"`
	MissingFields []string `json:"missing_fields,omitempty"`
}

// PortSummary is a normalized Neutron port summary without MAC or IP values.
type PortSummary struct {
	Ref                string   `json:"ref"`
	NetworkRef         string   `json:"network_ref,omitempty"`
	Status             string   `json:"status"`
	AdminStateUp       *bool    `json:"admin_state_up,omitempty"`
	FixedIPCount       *int     `json:"fixed_ip_count,omitempty"`
	HasMAC             *bool    `json:"has_mac,omitempty"`
	SecurityGroupCount *int     `json:"security_group_count,omitempty"`
	FieldsStatus       string   `json:"fields_status"`
	MissingFields      []string `json:"missing_fields,omitempty"`
}

// PortCounts is the bounded aggregate port count summary.
type PortCounts struct {
	Total     int            `json:"total"`
	ByStatus  map[string]int `json:"by_status"`
	ByNetwork map[string]int `json:"by_network"`
	AdminUp   int            `json:"admin_up"`
	AdminDown int            `json:"admin_down"`
}

// LoadBalancerSummary is a normalized Octavia load balancer summary without
// VIP addresses, port IDs or listener/pool identifiers.
type LoadBalancerSummary struct {
	Ref                string   `json:"ref"`
	ProvisioningStatus string   `json:"provisioning_status"`
	OperatingStatus    string   `json:"operating_status"`
	AdminStateUp       *bool    `json:"admin_state_up,omitempty"`
	ListenerCount      *int     `json:"listener_count,omitempty"`
	PoolCount          *int     `json:"pool_count,omitempty"`
	FieldsStatus       string   `json:"fields_status"`
	MissingFields      []string `json:"missing_fields,omitempty"`
}

// HAHostSummary is a normalized Masakari host summary.
type HAHostSummary struct {
	Ref           string   `json:"ref"`
	HostType      string   `json:"host_type"`
	Status        string   `json:"status"`
	OnMaintenance *bool    `json:"on_maintenance,omitempty"`
	Reserved      *bool    `json:"reserved,omitempty"`
	SegmentRef    string   `json:"segment_ref,omitempty"`
	FieldsStatus  string   `json:"fields_status"`
	MissingFields []string `json:"missing_fields,omitempty"`
}

// HAAlertSummary is a normalized Masakari notification/alert summary.
type HAAlertSummary struct {
	Ref           string   `json:"ref"`
	AlertType     string   `json:"alert_type"`
	State         string   `json:"state"`
	HostRef       string   `json:"host_ref,omitempty"`
	ClusterRef    string   `json:"cluster_ref,omitempty"`
	Progress      *int     `json:"progress,omitempty"`
	OccurredAt    string   `json:"occurred_at,omitempty"`
	FieldsStatus  string   `json:"fields_status"`
	MissingFields []string `json:"missing_fields,omitempty"`
}

// DynamicModel groups runtime summaries. Nil slices mean the capability could
// not be observed; empty non-nil slices mean an observed empty collection.
type DynamicModel struct {
	ObservedAt    string                `json:"observed_at"`
	Hypervisors   []HypervisorSummary   `json:"hypervisors"`
	Instances     []InstanceSummary     `json:"instances"`
	NetworkAgents []NetworkAgentSummary `json:"network_agents"`
	Networks      []NetworkSummary      `json:"networks"`
	Ports         []PortSummary         `json:"ports"`
	PortCounts    *PortCounts           `json:"port_counts,omitempty"`
	LoadBalancers []LoadBalancerSummary `json:"load_balancers"`
	HAHosts       []HAHostSummary       `json:"ha_hosts"`
	HAAlerts      []HAAlertSummary      `json:"ha_alerts"`
}

// Inventory is the normalized, redacted output of both capabilities.
type Inventory struct {
	ObservedAt   string            `json:"observed_at"`
	Mode         string            `json:"mode"`
	Status       string            `json:"status"`
	ProjectRef   string            `json:"project_ref"`
	Static       StaticModel       `json:"static"`
	Dynamic      DynamicModel      `json:"dynamic"`
	Objects      []Object          `json:"objects"`
	Relations    []Relation        `json:"relations"`
	Evidence     []Evidence        `json:"evidence"`
	Capabilities []CapabilityState `json:"capabilities"`
}
