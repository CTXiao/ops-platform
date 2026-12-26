// Package backend implements the lb inventory capability.
//
// The capability is strictly read-only: it normalizes controlled observation
// snapshots returned by read-only DPVS/ESLB queries. Raw payloads, addresses,
// ports mappings, sessions, connections, private keys, and credentials are
// never emitted, persisted, or turned into artifacts.
package backend

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// CapabilityInventory is the read-only LB inventory capability ID.
const CapabilityInventory = "lb.inventory"

// FunctionCollect is the manifest function implemented by the capability.
const FunctionCollect = "lb.collect"

// LB object types owned by this module.
const (
	ObjectTypeInstance       = "lb_instance"
	ObjectTypeVirtualService = "lb_virtual_service"
	ObjectTypeRealServer     = "lb_real_server"
	ObjectTypeHealthMonitor  = "lb_health_monitor"
	ObjectTypeListener       = "lb_listener"
)

// Supported explicitly declared LB products.
const (
	ProductDPVS = "dpvs"
	ProductESLB = "eslb"
)

// Relation kinds emitted by the LB inventory.
const (
	RelationContains = "contains"
	RelationExposes  = "exposes"
	RelationUses     = "uses"
	RelationMonitors = "monitors"
)

// Explicit capability and observation statuses. Timeout is represented as
// unavailable with reason "timeout"; missing/unsupported fields degrade
// explicitly and never imply healthy VS/RS.
const (
	StatusOK          = "ok"
	StatusPartial     = "partial"
	StatusUnknown     = "unknown"
	StatusForbidden   = "forbidden"
	StatusUnsupported = "unsupported"
	StatusUnavailable = "unavailable"
)

// Inventory is the normalized output of lb.inventory.
type Inventory struct {
	ProjectID       string                `json:"project_id"`
	Capability      string                `json:"capability"`
	Status          string                `json:"status"`
	ObservedAt      string                `json:"observed_at"`
	Queries         []QueryResult         `json:"queries"`
	Objects         []Object              `json:"objects"`
	Relations       []Relation            `json:"relations"`
	Evidence        []Evidence            `json:"evidence"`
	HealthSummaries []SourceHealthSummary `json:"health_summaries"`
	Summary         Summary               `json:"summary"`
}

// QueryResult is the explicit outcome of one whitelisted read-only query.
type QueryResult struct {
	Query     string `json:"query"`
	Component string `json:"component"`
	Status    string `json:"status"`
	Reason    string `json:"reason,omitempty"`
}

// Evidence is an opaque record that one read-only observation happened. It
// never carries raw answers, addresses, port mappings, sessions, keys, or credentials.
type Evidence struct {
	ID         string `json:"id"`
	Query      string `json:"query"`
	Component  string `json:"component"`
	Status     string `json:"status"`
	Reason     string `json:"reason,omitempty"`
	ObservedAt string `json:"observed_at"`
	Digest     string `json:"digest,omitempty"`
	Objects    int    `json:"objects"`
	Relations  int    `json:"relations"`
}

// Object is one normalized LB-domain object with separated static
// configuration identity and dynamic observed runtime/health state. Static and
// Dynamic hold one of the typed structs declared below; no raw payload field
// is stored and no real address is emitted.
type Object struct {
	Type        string   `json:"type"`
	ID          string   `json:"id"`
	Identity    string   `json:"identity"`
	ProjectID   string   `json:"project_id"`
	Source      string   `json:"source"`
	EvidenceIDs []string `json:"evidence_ids"`
	ObservedAt  string   `json:"observed_at"`
	Static      any      `json:"static"`
	Dynamic     any      `json:"dynamic"`
}

// Relation is one normalized, opaque-reference relation between two objects.
type Relation struct {
	ID          string   `json:"id"`
	SourceID    string   `json:"source_id"`
	TargetID    string   `json:"target_id"`
	Kind        string   `json:"kind"`
	EvidenceIDs []string `json:"evidence_ids"`
}

// Summary contains aggregate counts only.
type Summary struct {
	Objects              int `json:"objects"`
	Relations            int `json:"relations"`
	Evidence             int `json:"evidence"`
	QueriesOK            int `json:"queries_ok"`
	QueriesDegraded      int `json:"queries_degraded"`
	UnresolvedReferences int `json:"unresolved_references,omitempty"`
}

// SourceHealthSummary is aggregate health statistics for one observed source.
type SourceHealthSummary struct {
	Product    string `json:"product"`
	Healthy    *int   `json:"healthy"`
	Unhealthy  *int   `json:"unhealthy"`
	Unknown    *int   `json:"unknown"`
	ObservedAt string `json:"observed_at"`
}

// Observation is the controlled result of one whitelisted read-only query.
// Payload is consumed in memory only and is never included in output.
type Observation struct {
	Query      string          `json:"query"`
	Status     string          `json:"status,omitempty"`
	Reason     string          `json:"reason,omitempty"`
	Payload    json.RawMessage `json:"payload,omitempty"`
	ObservedAt string          `json:"observed_at,omitempty"`
}

// InventoryInput is the module input of lb.inventory.
type InventoryInput struct {
	ProjectID    string        `json:"project_id"`
	ObservedAt   string        `json:"observed_at,omitempty"`
	Observations []Observation `json:"observations,omitempty"`
}

// InstanceStatic is static component identity/capability metadata of one LB instance.
type InstanceStatic struct {
	Product            string   `json:"product"`
	Version            string   `json:"version"`
	Capabilities       []string `json:"capabilities"`
	CapabilitiesStatus string   `json:"capabilities_status"`
}

// InstanceDynamic is the observed runtime state of one LB instance.
type InstanceDynamic struct {
	State string `json:"state"`
}

// VirtualServiceStatic is the static summary of one virtual service.
type VirtualServiceStatic struct {
	Product       string `json:"product"`
	AddressFamily string `json:"address_family"`
	Protocol      string `json:"protocol"`
	Port          *int   `json:"port"`
	Scheduler     string `json:"scheduler"`
}

// VirtualServiceDynamic is the observed runtime and health state of one virtual service.
type VirtualServiceDynamic struct {
	State  string `json:"state"`
	Health string `json:"health"`
}

// RealServerStatic is the static summary of one real server / pool member.
type RealServerStatic struct {
	Product    string `json:"product"`
	Weight     *int   `json:"weight"`
	AdminState string `json:"admin_state"`
}

// RealServerDynamic is the observed runtime/health summary of one real server.
type RealServerDynamic struct {
	State             string `json:"state"`
	Health            string `json:"health"`
	HealthCheckResult string `json:"health_check_result"`
}

// HealthMonitorStatic is the static health check type/configuration summary.
type HealthMonitorStatic struct {
	Product     string `json:"product"`
	MonitorType string `json:"monitor_type"`
	IntervalMS  *int   `json:"interval_ms"`
	TimeoutMS   *int   `json:"timeout_ms"`
	Retries     *int   `json:"retries"`
}

// HealthMonitorDynamic is the observed monitor state.
type HealthMonitorDynamic struct {
	State string `json:"state"`
}

// ListenerStatic is the static protocol/port summary of one listener.
type ListenerStatic struct {
	Product  string `json:"product"`
	Protocol string `json:"protocol"`
	Port     *int   `json:"port"`
}

// ListenerDynamic is the observed listener state.
type ListenerDynamic struct {
	State string `json:"state"`
}

// opaqueRef deterministically maps raw identity material to a non-reversible
// opaque reference. Raw identifiers never appear in output.
func opaqueRef(prefix, value string) string {
	sum := sha256.Sum256([]byte("lb|" + prefix + "|" + value))
	return prefix + "-" + hex.EncodeToString(sum[:8])
}

func objectID(objectType, ref string) string {
	return objectType + ":" + ref
}

func intPtr(value int) *int {
	copy := value
	return &copy
}
