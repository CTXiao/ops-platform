package backend

// Capability IDs owned by the virt module.
const (
	CapabilityInventory = "virt.inventory"
	CapabilityCollect   = "virt.collect"
)

// Top-level inventory status values.
const (
	StatusOK       = "ok"
	StatusPartial  = "partial"
	StatusDegraded = "degraded"
	StatusError    = "error"
)

// Per-capability and per-command status values.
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

// Normalized domain runtime states.
const (
	DomainRunning = "running"
	DomainPaused  = "paused"
	DomainShutoff = "shutoff"
	DomainCrashed = "crashed"
	DomainUnknown = "unknown"
)

// Input is the bounded runtime input of the read-only virt capabilities.
// ProjectID and HostID are caller assertions only: the authoritative values
// come from the project-bound read-only credential and must match. HostID is a
// platform-normalized opaque host identifier, never raw XML, a UUID, a MAC/IP,
// a storage path or a credential.
type Input struct {
	CredentialID string `json:"credential_id"`
	ProjectID    string `json:"project_id"`
	HostID       string `json:"host_id"`
}

// CapabilityState is the explicit outcome of one read-only query group.
type CapabilityState struct {
	Name       string `json:"name"`
	Status     string `json:"status"`
	Verb       string `json:"verb,omitempty"`
	Items      int    `json:"items,omitempty"`
	Detail     string `json:"detail,omitempty"`
	ObservedAt string `json:"observed_at"`
}

// Evidence is a safe collection record: capability, source, time, allowlisted
// read-only verb and counts only. It never contains raw command output.
type Evidence struct {
	ID         string `json:"id"`
	Capability string `json:"capability"`
	Source     string `json:"source"`
	ObservedAt string `json:"observed_at"`
	Status     string `json:"status"`
	Verb       string `json:"verb,omitempty"`
	Items      int    `json:"items,omitempty"`
	Detail     string `json:"detail,omitempty"`
}

// Object is one normalized virtualization object. Static configuration and
// runtime state live in separate fields.
type Object struct {
	Type          string   `json:"type"`
	ID            string   `json:"id"`
	Scope         string   `json:"scope,omitempty"`
	Status        string   `json:"status,omitempty"`
	ObservedAt    string   `json:"observed_at,omitempty"`
	Static        any      `json:"static,omitempty"`
	Dynamic       any      `json:"dynamic,omitempty"`
	MissingFields []string `json:"missing_fields,omitempty"`
}

// Relation is one normalized host-to-domain edge.
type Relation struct {
	Kind       string `json:"kind"`
	SourceType string `json:"source_type"`
	TargetType string `json:"target_type"`
	SourceID   string `json:"source_id"`
	TargetID   string `json:"target_id"`
	ObservedAt string `json:"observed_at,omitempty"`
}

// HostStatic is the static libvirt host metadata.
type HostStatic struct {
	HostRef           string   `json:"host_ref"`
	HypervisorType    string   `json:"hypervisor_type"`
	LibvirtVersion    string   `json:"libvirt_version"`
	ToolVersion       string   `json:"tool_version,omitempty"`
	APIVersion        string   `json:"api_version,omitempty"`
	HypervisorVersion string   `json:"hypervisor_version"`
	Status            string   `json:"status"`
	MissingFields     []string `json:"missing_fields,omitempty"`
}

// HostDynamic is the runtime domain count summary for the host.
type HostDynamic struct {
	HostRef       string   `json:"host_ref"`
	DomainsTotal  *int     `json:"domains_total,omitempty"`
	Running       *int     `json:"running,omitempty"`
	Paused        *int     `json:"paused,omitempty"`
	Shutoff       *int     `json:"shutoff,omitempty"`
	Crashed       *int     `json:"crashed,omitempty"`
	Unknown       *int     `json:"unknown,omitempty"`
	ObservedAt    string   `json:"observed_at"`
	MissingFields []string `json:"missing_fields,omitempty"`
}

// HostSummary combines static host metadata with runtime counts.
type HostSummary struct {
	Ref           string      `json:"ref"`
	Status        string      `json:"status"`
	Static        HostStatic  `json:"static"`
	Dynamic       HostDynamic `json:"dynamic"`
	MissingFields []string    `json:"missing_fields,omitempty"`
}

// DomainStatic is the static configuration summary of one guest domain.
type DomainStatic struct {
	Ref               string         `json:"ref"`
	HostRef           string         `json:"host_ref"`
	VCPUs             *int           `json:"vcpus,omitempty"`
	MaxMemoryMB       *int64         `json:"max_memory_mb,omitempty"`
	OSType            string         `json:"os_type,omitempty"`
	Persistent        *bool          `json:"persistent,omitempty"`
	Autostart         *bool          `json:"autostart,omitempty"`
	DiskCount         *int           `json:"disk_count,omitempty"`
	DiskCapacityBytes *int64         `json:"disk_capacity_bytes,omitempty"`
	InterfaceCount    *int           `json:"interface_count,omitempty"`
	InterfaceTypes    map[string]int `json:"interface_types,omitempty"`
	MissingFields     []string       `json:"missing_fields,omitempty"`
}

// DomainDynamic is the observed runtime state and resource usage summary.
type DomainDynamic struct {
	Ref           string   `json:"ref"`
	HostRef       string   `json:"host_ref"`
	State         string   `json:"state"`
	VCPUCurrent   *int     `json:"vcpu_current,omitempty"`
	MemoryUsedMB  *int64   `json:"memory_used_mb,omitempty"`
	CPUTimeNS     *int64   `json:"cpu_time_ns,omitempty"`
	ObservedAt    string   `json:"observed_at"`
	MissingFields []string `json:"missing_fields,omitempty"`
}

// DomainSummary combines static configuration and runtime state for one domain.
type DomainSummary struct {
	Ref           string        `json:"ref"`
	HostRef       string        `json:"host_ref"`
	Status        string        `json:"status"`
	Static        DomainStatic  `json:"static"`
	Dynamic       DomainDynamic `json:"dynamic"`
	MissingFields []string      `json:"missing_fields,omitempty"`
}

// StaticView separates static configuration from runtime observations.
type StaticView struct {
	ObservedAt string         `json:"observed_at"`
	Host       HostStatic     `json:"host"`
	Domains    []DomainStatic `json:"domains"`
}

// DynamicView separates runtime observations from static configuration.
type DynamicView struct {
	ObservedAt string          `json:"observed_at"`
	Host       HostDynamic     `json:"host"`
	Domains    []DomainDynamic `json:"domains"`
}

// Inventory is the normalized, redacted output of both virt capabilities.
type Inventory struct {
	ObservedAt   string            `json:"observed_at"`
	Mode         string            `json:"mode"`
	Status       string            `json:"status"`
	HostRef      string            `json:"host_ref"`
	Host         HostSummary       `json:"host"`
	Domains      []DomainSummary   `json:"domains"`
	Static       StaticView        `json:"static"`
	Dynamic      DynamicView       `json:"dynamic"`
	Objects      []Object          `json:"objects"`
	Relations    []Relation        `json:"relations"`
	Evidence     []Evidence        `json:"evidence"`
	Capabilities []CapabilityState `json:"capabilities"`
}
