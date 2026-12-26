// Package backend implements the storage inventory capability.
//
// The capability is strictly read-only: it only normalizes controlled
// observation snapshots returned by read-only query runners. Raw payloads are
// parsed in memory, never echoed, persisted, or turned into artifacts.
package backend

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// CapabilityInventory is the read-only storage inventory capability ID.
const CapabilityInventory = "storage.inventory"

// FunctionCollect is the manifest function implemented by the capability.
const FunctionCollect = "storage.collect"

// Storage object types owned by this module.
const (
	ObjectTypeGlusterCluster = "storage_gluster_cluster"
	ObjectTypeGlusterPeer    = "storage_gluster_peer"
	ObjectTypeGlusterVolume  = "storage_gluster_volume"
	ObjectTypeGlusterBrick   = "storage_gluster_brick"
	ObjectTypeGaneshaExport  = "storage_ganesha_export"
	ObjectTypeSambaShare     = "storage_samba_share"
	ObjectTypeCTDBCluster    = "storage_ctdb_cluster"
	ObjectTypeCTDBNode       = "storage_ctdb_node"
)

// Relation kind emitted by the storage inventory.
const RelationContains = "contains"

// Explicit capability and observation statuses. Timeout is represented as
// unavailable with reason "timeout"; invalid or missing fields are partial or
// unknown, never healthy.
const (
	StatusOK          = "ok"
	StatusPartial     = "partial"
	StatusUnknown     = "unknown"
	StatusForbidden   = "forbidden"
	StatusUnsupported = "unsupported"
	StatusUnavailable = "unavailable"
)

// Inventory is the normalized output of storage.inventory.
type Inventory struct {
	ProjectID  string        `json:"project_id"`
	Capability string        `json:"capability"`
	Status     string        `json:"status"`
	ObservedAt string        `json:"observed_at"`
	Queries    []QueryResult `json:"queries"`
	Objects    []Object      `json:"objects"`
	Relations  []Relation    `json:"relations"`
	Evidence   []Evidence    `json:"evidence"`
	Summary    Summary       `json:"summary"`
}

// QueryResult is the explicit outcome of one whitelisted read-only query.
type QueryResult struct {
	Query     string `json:"query"`
	Component string `json:"component"`
	Status    string `json:"status"`
	Reason    string `json:"reason,omitempty"`
}

// Evidence is an opaque, non-reversible record that one read-only observation
// happened. It never carries the raw answer, addresses, paths, or credentials.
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

// Object is one normalized storage-domain object with separated static
// configuration identity and dynamic observed state. Static and Dynamic hold
// one of the typed structs declared below; no raw payload field is stored.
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

// Observation is the controlled result of one whitelisted read-only query.
// Payload is consumed in memory only and is never included in output.
type Observation struct {
	Query      string          `json:"query"`
	Status     string          `json:"status,omitempty"`
	Reason     string          `json:"reason,omitempty"`
	Payload    json.RawMessage `json:"payload,omitempty"`
	ObservedAt string          `json:"observed_at,omitempty"`
}

// InventoryInput is the module input of storage.inventory.
type InventoryInput struct {
	ProjectID    string        `json:"project_id"`
	ObservedAt   string        `json:"observed_at,omitempty"`
	Observations []Observation `json:"observations,omitempty"`
}

// ClusterStatic is static Gluster cluster identity and component version.
type ClusterStatic struct {
	Component       string `json:"component"`
	PlatformVersion string `json:"platform_version"`
	ReleaseVersion  string `json:"release_version"`
}

// PeerSummary summarizes observed Gluster peer connectivity, not cluster health.
type PeerSummary struct {
	Total        int `json:"total"`
	Connected    int `json:"connected"`
	Disconnected int `json:"disconnected"`
	Unknown      int `json:"unknown"`
}

// ClusterDynamic is the observed quorum and coverage-derived Gluster state.
type ClusterDynamic struct {
	Quorum string       `json:"quorum"`
	Health string       `json:"health"`
	Peers  *PeerSummary `json:"peers,omitempty"`
}

// PeerStatic is the static component metadata of a Gluster peer.
type PeerStatic struct {
	Component       string `json:"component"`
	PlatformVersion string `json:"platform_version"`
}

// PeerDynamic is the observed connectivity state of one peer.
type PeerDynamic struct {
	State string `json:"state"`
}

// VolumeStatic is the static volume layout summary.
type VolumeStatic struct {
	Component       string `json:"component"`
	PlatformVersion string `json:"platform_version"`
	ReleaseVersion  string `json:"release_version"`
	VolumeType      string `json:"volume_type"`
	ReplicaCount    *int   `json:"replica_count"`
	DisperseCount   *int   `json:"disperse_count"`
	RedundancyCount *int   `json:"redundancy_count"`
	BrickCount      *int   `json:"brick_count"`
}

// BrickSummary is the observed brick state count for one volume.
type BrickSummary struct {
	Total   int `json:"total"`
	Up      int `json:"up"`
	Down    int `json:"down"`
	Unknown int `json:"unknown"`
}

// VolumeDynamic is the observed runtime state of one volume.
type VolumeDynamic struct {
	State  string        `json:"state"`
	Health string        `json:"health"`
	Bricks *BrickSummary `json:"bricks,omitempty"`
}

// BrickStatic is the static component metadata of one brick. The brick
// identity is an opaque reference; no host or business path is retained.
type BrickStatic struct {
	Component       string `json:"component"`
	PlatformVersion string `json:"platform_version"`
}

// BrickDynamic is the observed brick state.
type BrickDynamic struct {
	State string `json:"state"`
}

// ExportStatic is the static, redacted summary of one NFS-Ganesha export.
type ExportStatic struct {
	Component       string   `json:"component"`
	PlatformVersion string   `json:"platform_version"`
	ReleaseVersion  string   `json:"release_version"`
	Protocols       []string `json:"protocols"`
	AccessMode      string   `json:"access_mode"`
	AccessRuleCount *int     `json:"access_rule_count"`
}

// ShareDynamic records observed export/share presence without health guessing.
type ShareDynamic struct {
	Present bool   `json:"present"`
	State   string `json:"state"`
}

// SambaShareStatic is the static, redacted summary of one Samba share.
type SambaShareStatic struct {
	Component       string `json:"component"`
	PlatformVersion string `json:"platform_version"`
	ReleaseVersion  string `json:"release_version"`
	ShareKind       string `json:"share_kind"`
	Protocol        string `json:"protocol"`
	AccessMode      string `json:"access_mode"`
	AccessRuleCount *int   `json:"access_rule_count"`
}

// CTDBClusterStatic is static CTDB component metadata.
type CTDBClusterStatic struct {
	Component       string `json:"component"`
	PlatformVersion string `json:"platform_version"`
	ReleaseVersion  string `json:"release_version"`
}

// CTDBNodeSummary summarizes observed CTDB node state.
type CTDBNodeSummary struct {
	Total     int `json:"total"`
	OK        int `json:"ok"`
	Unhealthy int `json:"unhealthy"`
	Unknown   int `json:"unknown"`
}

// CTDBClusterDynamic is the observed CTDB quorum, aggregate health, and nodes.
type CTDBClusterDynamic struct {
	Quorum string           `json:"quorum"`
	Health string           `json:"health"`
	Nodes  *CTDBNodeSummary `json:"nodes,omitempty"`
}

// CTDBNodeStatic is static CTDB node component metadata.
type CTDBNodeStatic struct {
	Component       string `json:"component"`
	PlatformVersion string `json:"platform_version"`
}

// CTDBNodeDynamic is the observed CTDB role and state.
type CTDBNodeDynamic struct {
	Role  string `json:"role"`
	State string `json:"state"`
}

// opaqueRef deterministically maps raw identity material to a non-reversible
// opaque reference. Raw identifiers never appear in output.
func opaqueRef(prefix, value string) string {
	sum := sha256.Sum256([]byte("storage|" + prefix + "|" + value))
	return prefix + "-" + hex.EncodeToString(sum[:8])
}

func objectID(objectType, ref string) string {
	return objectType + ":" + ref
}

func intPtr(value int) *int {
	copy := value
	return &copy
}
