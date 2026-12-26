package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
)

// Role values emitted for a MySQL instance. They are derived only from observed
// evidence; unknown is the neutral result when evidence is missing or degraded.
const (
	RolePrimary      = "primary"
	RoleReplica      = "replica"
	RoleRelay        = "relay"
	RoleStandalone   = "standalone"
	RoleGroupReplica = "group_replica"
	RoleUnknown      = "unknown"
)

// RelationKindReplication is the source-to-replica relation kind.
const RelationKindReplication = "replicates_to"

// ResultSet is a tabular synthesis of one whitelisted read-only query. Cells
// are strings; snapshot JSON may also supply numbers or booleans as scalars.
type ResultSet struct {
	Columns []string   `json:"columns"`
	Rows    [][]string `json:"rows"`
}

// Observation is one synthetic observation snapshot entry. Status may be ok,
// forbidden, unsupported, degraded, unknown, timeout or cancelled. Error is
// accepted only as local classification input and is never emitted in output.
type Observation struct {
	Status  string     `json:"status,omitempty"`
	Columns []string   `json:"columns,omitempty"`
	Rows    [][]string `json:"rows,omitempty"`
	Error   string     `json:"error,omitempty"`

	reason string
}

// UnmarshalJSON accepts scalar cells (string, number, boolean or null) so
// synthetic fixtures stay readable. Object/array cells are rejected as
// malformed observations.
func (o *Observation) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*o = Observation{}
		return nil
	}
	var raw struct {
		Status  string              `json:"status"`
		Columns []string            `json:"columns"`
		Rows    [][]json.RawMessage `json:"rows"`
		Error   string              `json:"error"`
	}
	if err := json.Unmarshal(trimmed, &raw); err != nil {
		return errors.New("mysql topology: malformed observation")
	}
	rows := make([][]string, 0, len(raw.Rows))
	for _, rawRow := range raw.Rows {
		row := make([]string, 0, len(rawRow))
		for _, rawCell := range rawRow {
			cell, err := decodeObservationCell(rawCell)
			if err != nil {
				return err
			}
			row = append(row, cell)
		}
		rows = append(rows, row)
	}
	o.Status = raw.Status
	o.Columns = raw.Columns
	o.Rows = rows
	o.Error = raw.Error
	o.reason = ""
	return nil
}

func decodeObservationCell(raw json.RawMessage) (string, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return "", nil
	}
	switch trimmed[0] {
	case '"':
		var value string
		if err := json.Unmarshal(trimmed, &value); err != nil {
			return "", errors.New("mysql topology: malformed observation cell")
		}
		return value, nil
	case '{', '[':
		return "", errors.New("mysql topology: observation cells must be scalar")
	default:
		return string(trimmed), nil
	}
}

// Snapshot maps a query ID to its synthetic observation. Unknown keys are
// ignored and never executed.
type Snapshot map[string]Observation

// TopologyInput is the capability input. Snapshot mode accepts one observation
// snapshot; instances mode accepts synthetic snapshots for several instances so
// replication edges can be matched across observed endpoints.
type TopologyInput struct {
	ProjectID    string          `json:"project_id,omitempty"`
	Host         string          `json:"host,omitempty"`
	Port         int             `json:"port,omitempty"`
	User         string          `json:"user,omitempty"`
	CredentialID string          `json:"credential_id,omitempty"`
	Snapshot     Snapshot        `json:"snapshot,omitempty"`
	Instances    []InstanceInput `json:"instances,omitempty"`
}

// InstanceInput is one synthetic instance snapshot in batch/offline mode.
type InstanceInput struct {
	Host     string   `json:"host,omitempty"`
	Port     int      `json:"port,omitempty"`
	Snapshot Snapshot `json:"snapshot,omitempty"`
}

// QueryExecutor executes exactly one whitelisted read-only query template.
// Implementations must be read-only and must not retain raw rows or secrets.
type QueryExecutor interface {
	Query(ctx context.Context, query Query) (ResultSet, error)
}

// Degradation is an explicit, sanitized status for one observation or field.
type Degradation struct {
	Scope  string `json:"scope"`
	Status string `json:"status"`
	Reason string `json:"reason"`
}

// StaticFields are stable instance attributes. Dynamic state never leaks here.
type StaticFields struct {
	Version              string  `json:"version,omitempty"`
	Flavor               string  `json:"flavor,omitempty"`
	Port                 int     `json:"port,omitempty"`
	CharacterSet         string  `json:"character_set_server,omitempty"`
	Collation            string  `json:"collation_server,omitempty"`
	DefaultStorageEngine string  `json:"default_storage_engine,omitempty"`
	ServerUUID           string  `json:"server_uuid,omitempty"`
	ServerID             *uint32 `json:"server_id,omitempty"`
}

// DynamicFields are observed runtime attributes, role and normalized replication.
type DynamicFields struct {
	Role                   string                 `json:"role"`
	RoleBasis              []string               `json:"role_basis,omitempty"`
	ReadOnly               *bool                  `json:"read_only,omitempty"`
	SuperReadOnly          *bool                  `json:"super_read_only,omitempty"`
	LogBin                 *bool                  `json:"log_bin,omitempty"`
	BinlogFormat           string                 `json:"binlog_format,omitempty"`
	GTIDMode               string                 `json:"gtid_mode,omitempty"`
	EnforceGTIDConsistency *bool                  `json:"enforce_gtid_consistency,omitempty"`
	LogReplicaUpdates      *bool                  `json:"log_replica_updates,omitempty"`
	Replication            *ReplicationState      `json:"replication,omitempty"`
	GroupReplication       *GroupReplicationState `json:"group_replication,omitempty"`
	Galera                 *GaleraState           `json:"galera,omitempty"`
	SchemaStats            *SchemaStats           `json:"schema_stats,omitempty"`
}

// ReplicationState summarizes configured replication channels observed through
// SHOW REPLICA STATUS / SHOW SLAVE STATUS. Configured is true only when at
// least one row carries concrete channel evidence.
type ReplicationState struct {
	Configured bool                 `json:"configured"`
	Channels   []ReplicationChannel `json:"channels"`
}

// ReplicationChannel is one normalized replication channel. Only approved
// structural metadata is retained; users, hosts, passwords, raw error text and
// other raw columns are never copied.
type ReplicationChannel struct {
	Name                string  `json:"name,omitempty"`
	SourceUUID          string  `json:"source_uuid,omitempty"`
	SourceServerID      *uint32 `json:"source_server_id,omitempty"`
	IOThread            string  `json:"io_thread,omitempty"`
	SQLThread           string  `json:"sql_thread,omitempty"`
	SecondsBehindSource *int64  `json:"seconds_behind_source,omitempty"`
	AutoPosition        *bool   `json:"auto_position,omitempty"`
	SourceLogFile       string  `json:"source_log_file,omitempty"`
	ReadSourceLogPos    *uint64 `json:"read_source_log_pos,omitempty"`
	ExecSourceLogPos    *uint64 `json:"exec_source_log_pos,omitempty"`
	RelayLogFile        string  `json:"relay_log_file,omitempty"`
	RelayLogPos         *uint64 `json:"relay_log_pos,omitempty"`
	RelayLogSpace       *uint64 `json:"relay_log_space,omitempty"`
	GTIDRetrievedSet    string  `json:"retrieved_gtid_set,omitempty"`
	GTIDExecutedSet     string  `json:"executed_gtid_set,omitempty"`
	EdgeReady           bool    `json:"edge_ready"`
}

// GroupReplicationState is evidence from the MGR member-count observation.
type GroupReplicationState struct {
	MemberCount int  `json:"member_count"`
	Present     bool `json:"present"`
}

// GaleraState is evidence from the fixed wsrep status observation. Present is
// true only when a positive wsrep cluster size was observed.
type GaleraState struct {
	Present       bool   `json:"present"`
	ClusterSize   int    `json:"cluster_size"`
	Ready         string `json:"ready,omitempty"`
	ClusterStatus string `json:"cluster_status,omitempty"`
}

// SchemaStats carries only structural counts from information_schema.
type SchemaStats struct {
	SchemaCount int64 `json:"schema_count"`
	TableCount  int64 `json:"table_count"`
}

// InstanceObject is one normalized MySQL instance with static/dynamic separation.
type InstanceObject struct {
	ObjectType       string        `json:"object_type"`
	Identity         string        `json:"identity"`
	IdentityResolved bool          `json:"identity_resolved"`
	Name             string        `json:"name,omitempty"`
	Static           StaticFields  `json:"static"`
	Dynamic          DynamicFields `json:"dynamic"`
	Degradations     []Degradation `json:"degradations,omitempty"`
}

// EvidenceItem is sanitized, structured proof for normalized facts. It never
// contains raw rows, credentials, connection strings or raw error text.
type EvidenceItem struct {
	ID       string         `json:"id"`
	Subject  string         `json:"subject"`
	Category string         `json:"category"`
	Status   string         `json:"status"`
	Facts    map[string]any `json:"facts,omitempty"`
}

// Relation is an evidenced source-to-replica endpoint edge.
type Relation struct {
	Kind           string   `json:"kind"`
	Source         string   `json:"source"`
	Target         string   `json:"target"`
	Channel        string   `json:"channel,omitempty"`
	SourceUUID     string   `json:"source_uuid,omitempty"`
	SourceServerID *uint32  `json:"source_server_id,omitempty"`
	SourceResolved bool     `json:"source_resolved"`
	EvidenceIDs    []string `json:"evidence_ids"`
}

// TopologyOutput is the capability output: normalized objects, evidenced
// relations, sanitized evidence items and observed capability tokens.
type TopologyOutput struct {
	Objects      []InstanceObject `json:"objects"`
	Relations    []Relation       `json:"relations"`
	Evidence     []EvidenceItem   `json:"evidence"`
	Capabilities []string         `json:"capabilities"`
}

// executionTarget is the live connection coordinate. Password is held only in
// memory for the execution boundary and is never serialized or logged.
type executionTarget struct {
	host     string
	port     int
	user     string
	password string
}

type executorFactory func(ctx context.Context, target executionTarget) (QueryExecutor, error)

type instanceAnalysis struct {
	index                   int
	object                  InstanceObject
	evidence                []EvidenceItem
	capabilities            []string
	edges                   []edgeCandidate
	replicaEvidenceID       string
	roleEvidenceID          string
	mgrPresent              bool
	galeraPresent           bool
	groupExcluded           bool
	downstreamOwnPositive   bool
	downstreamNoneConfirmed bool
	downstreamOwnCount      int
	crossDownstreamCount    int
}

type edgeCandidate struct {
	target         string
	channel        string
	sourceUUID     string
	sourceServerID *uint32
}
