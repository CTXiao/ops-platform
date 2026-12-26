package backend

// CapabilityInventory is the only capability declared by the net module.
const CapabilityInventory = "net.inventory"

// Capability result statuses; the envelope uses the same vocabulary.
const (
	StatusAvailable   = "available"
	StatusUnsupported = "unsupported"
	StatusForbidden   = "forbidden"
	StatusTimeout     = "timeout"
	StatusMalformed   = "malformed"
	StatusUnknown     = "unknown"
)

// Capability family names, fixed by the net domain rule.
const (
	FamilyVersion   = "version"
	FamilyDevice    = "device"
	FamilyBoard     = "board"
	FamilyInterface = "interface"
	FamilyAggregate = "aggregate"
	FamilyLLDP      = "lldp"
	FamilyRoute     = "route"
	FamilyAlarm     = "alarm"
	FamilyResources = "resources"
)

// Managed object type names declared in module.json.
const (
	TypeDevice    = "net_device"
	TypeChassis   = "net_chassis"
	TypeBoard     = "net_board"
	TypeInterface = "net_interface"
	TypeAggregate = "net_aggregate"
	TypeVLAN      = "net_vlan"
	TypeRoute     = "net_route"
	TypeNeighbor  = "net_neighbor"
	TypeAlarm     = "net_alarm"
	TypeResource  = "net_resource"
)

// Relation semantics declared in module.json.
const (
	SemanticsContains        = "contains"
	SemanticsOwns            = "owns"
	SemanticsAggregates      = "aggregates"
	SemanticsTerminatesOn    = "terminates_on"
	SemanticsHasRouteSummary = "has_route_summary"
	SemanticsHasNeighbor     = "has_neighbor"
	SemanticsHasAlarm        = "has_alarm"
	SemanticsHasResource     = "has_resource"
)

// Input is the decoded capability input. ProjectID, CredentialID and Target
// are execution-boundary references only: they never identify a device and
// never appear in Output. Observed maps read-only command labels to raw
// synthetic/observed CLI output held only in memory during Parse.
type Input struct {
	ProjectID    string            `json:"project_id"`
	CredentialID string            `json:"credential_id"`
	Target       string            `json:"target"`
	ObservedAt   string            `json:"observed_at"`
	Source       string            `json:"source"`
	Observed     map[string]string `json:"observed"`
}

// Output is the fixed envelope: status, observed_at, objects, relations,
// evidence, capabilities. It never contains raw CLI output, addresses,
// hostnames, serials, credentials or input labels.
type Output struct {
	Status       string            `json:"status"`
	ObservedAt   string            `json:"observed_at"`
	Objects      []Object          `json:"objects"`
	Relations    []Relation        `json:"relations"`
	Evidence     []Evidence        `json:"evidence"`
	Capabilities []CapabilityState `json:"capabilities"`
}

// Object is one normalized managed object.
type Object struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Name       string         `json:"name"`
	Attributes map[string]any `json:"attributes,omitempty"`
}

// Relation is one normalized edge between two object IDs.
type Relation struct {
	SourceID  string `json:"source_id"`
	TargetID  string `json:"target_id"`
	Semantics string `json:"semantics"`
}

// Evidence holds only the capability name, safe source label, observation
// time and a SHA-256 digest of the consumed observations.
type Evidence struct {
	Capability string `json:"capability"`
	Source     string `json:"source"`
	ObservedAt string `json:"observed_at"`
	Digest     string `json:"digest"`
}

// CapabilityState is one capability family result.
type CapabilityState struct {
	Name    string           `json:"name"`
	Status  string           `json:"status"`
	Message string           `json:"message,omitempty"`
	Parts   []CapabilityPart `json:"parts,omitempty"`
}

// CapabilityPart is one static query command result inside a family.
type CapabilityPart struct {
	Command string `json:"command"`
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

type identity struct {
	Vendor          string
	ProductFamily   string
	Model           string
	SoftwareVersion string
	Patch           string
	Role            string
	SerialDigest    string
}
