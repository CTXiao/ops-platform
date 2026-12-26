package ceph

import "encoding/json"

// CapabilityInventory is the read-only Ceph inventory capability.
const CapabilityInventory = "cluster.ceph.inventory"

const (
	StatusOK      = "ok"
	StatusPartial = "partial"
	StatusError   = "error"
)

// Observed carries a dynamic field that may be unknown. Unknown fields marshal
// as the string "unknown" instead of a guessed zero or empty list.
type Observed[T any] struct {
	Known bool
	Value T
}

// KnownValue marks an observed value.
func KnownValue[T any](value T) Observed[T] { return Observed[T]{Known: true, Value: value} }

// UnknownValue marks a missing value.
func UnknownValue[T any]() Observed[T] { return Observed[T]{} }

// MarshalJSON emits the observed value or the literal string unknown.
func (o Observed[T]) MarshalJSON() ([]byte, error) {
	if !o.Known {
		return []byte(`"unknown"`), nil
	}
	return json.Marshal(o.Value)
}

// CollectInput selects safe source labelling and bounded collection limits.
type CollectInput struct {
	ProjectID string `json:"project_id"`
	Source    string `json:"source"`
	TimeoutMS int    `json:"timeout_ms"`
	MaxBytes  int64  `json:"max_bytes"`
}

// CollectLimits are the effective bounded limits applied to one collection.
type CollectLimits struct {
	TimeoutMS int   `json:"timeout_ms"`
	MaxBytes  int64 `json:"max_bytes"`
}

// MissingObservation records a command that failed or was not observed.
type MissingObservation struct {
	Command string `json:"command"`
	Reason  string `json:"reason"`
}

// MissingField records an explicit unknown field with its source command.
type MissingField struct {
	Command string `json:"command"`
	Field   string `json:"field"`
	Reason  string `json:"reason"`
}

// InventoryEvidence is a safe observation summary; it never contains stdout,
// stderr, raw fsid, hostnames, addresses, credentials or business pool details.
type InventoryEvidence struct {
	Capability string `json:"capability"`
	Source     string `json:"source"`
	Command    string `json:"command"`
	ObservedAt string `json:"observed_at"`
	Outcome    string `json:"outcome"`
	Bytes      int    `json:"bytes"`
}

// VersionCount is one normalized daemon version and its count.
type VersionCount struct {
	Version string `json:"version"`
	Count   int64  `json:"count"`
}

// VersionMatrix holds per-role normalized daemon versions.
type VersionMatrix struct {
	Mon Observed[[]VersionCount] `json:"mon"`
	Mgr Observed[[]VersionCount] `json:"mgr"`
	OSD Observed[[]VersionCount] `json:"osd"`
	RGW Observed[[]VersionCount] `json:"rgw"`
}

// Mon is one normalized monitor object.
type Mon struct {
	ID         string         `json:"id"`
	ClusterID  string         `json:"cluster_id"`
	ObjectType string         `json:"object_type"`
	Alias      string         `json:"alias"`
	Rank       int            `json:"rank"`
	RankKnown  bool           `json:"rank_known"`
	InQuorum   Observed[bool] `json:"in_quorum"`
}

// Quorum is the monitor quorum summary.
type Quorum struct {
	Available Observed[bool]  `json:"available"`
	Voters    Observed[int]   `json:"voters"`
	MonCount  Observed[int64] `json:"mon_count"`
}

// Mgr is the manager availability summary.
type Mgr struct {
	Available    Observed[bool]  `json:"available"`
	Active       string          `json:"active,omitempty"`
	StandbyCount Observed[int64] `json:"standby_count"`
}

// OSD is one normalized OSD leaf with its observed host alias and device class.
type OSD struct {
	ID          string            `json:"id"`
	ClusterID   string            `json:"cluster_id"`
	ObjectType  string            `json:"object_type"`
	OSDID       int64             `json:"osd_id"`
	Name        string            `json:"name"`
	Host        string            `json:"host"`
	HostKnown   bool              `json:"host_known"`
	HostID      string            `json:"host_id,omitempty"`
	DeviceClass string            `json:"device_class"`
	Status      string            `json:"status"`
	Version     string            `json:"version"`
	CrushWeight Observed[float64] `json:"crush_weight"`
	Reweight    Observed[float64] `json:"reweight"`
}

// TreeBucket is one non-OSD node of the observed CRUSH tree.
type TreeBucket struct {
	ID         string  `json:"id"`
	ClusterID  string  `json:"cluster_id"`
	ObjectType string  `json:"object_type"`
	TreeID     int64   `json:"tree_id"`
	Type       string  `json:"type"`
	Alias      string  `json:"alias"`
	Children   []int64 `json:"children"`
}

// OSDCounts are aggregate OSD counts; each missing field stays unknown.
type OSDCounts struct {
	Total Observed[int64] `json:"total"`
	Up    Observed[int64] `json:"up"`
	In    Observed[int64] `json:"in"`
	Down  Observed[int64] `json:"down"`
	Out   Observed[int64] `json:"out"`
}

// PGSummary is the PG count and state summary.
type PGSummary struct {
	Count   Observed[int64]            `json:"count"`
	ByState Observed[map[string]int64] `json:"by_state"`
	Objects Observed[int64]            `json:"objects"`
}

// Capacity is the aggregate cluster capacity summary without pool details.
type Capacity struct {
	TotalBytes Observed[int64]   `json:"total_bytes"`
	UsedBytes  Observed[int64]   `json:"used_bytes"`
	AvailBytes Observed[int64]   `json:"avail_bytes"`
	UsedRatio  Observed[float64] `json:"used_ratio"`
}

// RGW is the object gateway observation summary.
type RGW struct {
	BinaryVersion  string                   `json:"binary_version"`
	DaemonVersions Observed[[]VersionCount] `json:"daemon_versions"`
}

// CephStatic holds static identity, observation time and versions.
type CephStatic struct {
	FSIDDigest      string           `json:"fsid_digest"`
	ObservedAt      string           `json:"observed_at"`
	Versions        VersionMatrix    `json:"versions"`
	RGWAdminVersion Observed[string] `json:"rgw_admin_version"`
}

// CephDynamic holds runtime health, topology, PG and capacity summaries.
type CephDynamic struct {
	Health     string                     `json:"health"`
	Mon        Observed[[]Mon]            `json:"mon"`
	Quorum     Observed[Quorum]           `json:"quorum"`
	Mgr        Observed[Mgr]              `json:"mgr"`
	OSDs       Observed[[]OSD]            `json:"osds"`
	OSDTree    Observed[[]TreeBucket]     `json:"osd_tree"`
	TreeCounts Observed[map[string]int64] `json:"tree_counts"`
	OSDCounts  Observed[OSDCounts]        `json:"osd_counts"`
	PG         Observed[PGSummary]        `json:"pg"`
	Capacity   Observed[Capacity]         `json:"capacity"`
	RGW        Observed[RGW]              `json:"rgw"`
}

// CephSummary contains derived warnings and safe aggregate counts.
type CephSummary struct {
	Warnings        []string                   `json:"warnings"`
	DeviceClasses   Observed[map[string]int64] `json:"device_classes"`
	OSDVersionMixed bool                       `json:"osd_version_mixed"`
}

// InventoryRelation is one normalized Ceph object edge.
type InventoryRelation struct {
	SourceType string `json:"source_type"`
	SourceID   string `json:"source_id"`
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
	Semantics  string `json:"semantics"`
}

// ClusterInventory is one fsid-scoped normalized Ceph cluster.
type ClusterInventory struct {
	ID         string              `json:"id"`
	ObjectType string              `json:"object_type"`
	Status     string              `json:"status"`
	Reason     string              `json:"reason,omitempty"`
	Static     CephStatic          `json:"static"`
	Dynamic    CephDynamic         `json:"dynamic"`
	Summary    CephSummary         `json:"summary"`
	Relations  []InventoryRelation `json:"relations"`
	Missing    []MissingField      `json:"missing,omitempty"`
	Conflicts  []string            `json:"conflicts,omitempty"`
}

// CollectResult is the normalized result of one handler call or snapshot merge.
type CollectResult struct {
	Status      string               `json:"status"`
	Reason      string               `json:"reason,omitempty"`
	CollectedAt string               `json:"collected_at"`
	Clusters    []ClusterInventory   `json:"clusters"`
	Missing     []MissingObservation `json:"missing,omitempty"`
	Evidence    []InventoryEvidence  `json:"evidence"`
	Limits      CollectLimits        `json:"limits"`
}

// CollectError is a classified, sanitized failure with no raw stderr/stdout.
type CollectError struct {
	Code    string
	Command string
	cause   error
}

func (e *CollectError) Error() string {
	if e.Command != "" {
		return "ceph inventory: " + e.Code + " (" + e.Command + ")"
	}
	return "ceph inventory: " + e.Code
}

// Unwrap exposes only context sentinel causes for errors.Is.
func (e *CollectError) Unwrap() error { return e.cause }
