package backend

// Object is one normalized Redis topology object. Labels carry static identity
// and observed coordinates; Attributes carry dynamic observation summaries.
type Object struct {
	ID          string            `json:"id"`
	Type        string            `json:"type"`
	Name        string            `json:"name"`
	IdentityKey string            `json:"identity_key"`
	Labels      map[string]string `json:"labels"`
	Attributes  map[string]any    `json:"attributes"`
}

// Relation is a directed edge derived only from the current read-only replies.
type Relation struct {
	ID           string   `json:"id"`
	SourceID     string   `json:"source_id"`
	TargetID     string   `json:"target_id"`
	Kind         string   `json:"kind"`
	EvidenceRefs []string `json:"evidence_refs,omitempty"`
}

// Evidence is the sanitized observation evidence for one read-only command.
// Raw replies, credentials and raw addresses never enter Fields.
type Evidence struct {
	ID         string         `json:"id"`
	Capability string         `json:"capability"`
	TargetRef  string         `json:"target_ref"`
	Command    string         `json:"command"`
	ObservedAt string         `json:"observed_at"`
	Fields     map[string]any `json:"fields"`
}

// CapabilityStatus reports the explicit outcome of the collection capability.
type CapabilityStatus struct {
	Capability string   `json:"capability"`
	Status     string   `json:"status"` // ok | degraded | unavailable
	Reason     string   `json:"reason,omitempty"`
	Reasons    []string `json:"reasons,omitempty"`
}

// TopologyOutput is the capability result for Redis topology collection.
type TopologyOutput struct {
	Mode             string           `json:"mode,omitempty"`
	ObservedAt       string           `json:"observed_at"`
	Objects          []Object         `json:"objects"`
	Relations        []Relation       `json:"relations"`
	Evidence         []Evidence       `json:"evidence"`
	CapabilityStatus CapabilityStatus `json:"capability_status"`
}

// Input is the capability input accepted by the Redis topology handler.
type Input struct {
	ProjectID    string            `json:"project_id,omitempty"`
	Mode         string            `json:"mode"`
	Target       string            `json:"target,omitempty"`
	TargetID     string            `json:"target_id,omitempty"`
	MasterName   string            `json:"master_name,omitempty"`
	ObservedAt   string            `json:"observed_at,omitempty"`
	CredentialID string            `json:"credential_id,omitempty"`
	Responses    map[string]string `json:"responses,omitempty"`
	Endpoints    []EndpointInput   `json:"endpoints,omitempty"`
}

// EndpointInput describes one explicitly bound target, optionally carrying
// synthetic read-only responses for sentinel and cache roles.
type EndpointInput struct {
	Target            string            `json:"target,omitempty"`
	TargetID          string            `json:"target_id,omitempty"`
	SentinelPort      int               `json:"sentinel_port,omitempty"`
	CachePort         int               `json:"cache_port,omitempty"`
	SentinelResponses map[string]string `json:"sentinel_responses,omitempty"`
	CacheResponses    map[string]string `json:"cache_responses,omitempty"`
}
