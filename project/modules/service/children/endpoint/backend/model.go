package backend

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
)

// CapabilityInspect is the service endpoint read-only inspection capability ID.
const CapabilityInspect = "service.endpoint.inspect"

// Health categories are fixed by the endpoint binding rule.
const (
	HealthReachable     = "reachable"
	HealthAuthRequired  = "auth_required"
	HealthDegraded      = "degraded"
	HealthServiceDefect = "service_defect"
	HealthIncompatible  = "incompatible"
	HealthTimeout       = "timeout"
	HealthUnreachable   = "unreachable"
	HealthUnsupported   = "unsupported"
	HealthUnknown       = "unknown"
)

var (
	errTimeout           = errors.New("probe timeout")
	errUnreachable       = errors.New("probe unreachable")
	errMalformed         = errors.New("probe malformed response")
	errCertPinMismatch   = errors.New("probe certificate pin mismatch")
	errInvalidCA         = errors.New("probe invalid ca")
	errRunnerUnavailable = errors.New("probe runner unavailable")
)

// Object is the normalized service endpoint observation object.
type Object struct {
	ID          string            `json:"id"`
	Type        string            `json:"type"`
	Name        string            `json:"name"`
	IdentityKey string            `json:"identity_key"`
	Labels      map[string]string `json:"labels"`
	Attributes  map[string]any    `json:"attributes"`
}

// Relation is an optional backend source reference to the endpoint.
type Relation struct {
	ID           string   `json:"id"`
	SourceID     string   `json:"source_id"`
	TargetID     string   `json:"target_id"`
	Kind         string   `json:"kind"`
	EvidenceRefs []string `json:"evidence_refs,omitempty"`
}

// Evidence is the sanitized observation record. Raw bodies, header secrets,
// cookies, tokens, authentication headers and raw addresses never enter it.
type Evidence struct {
	ID         string         `json:"id"`
	Capability string         `json:"capability"`
	TargetRef  string         `json:"target_ref"`
	Command    string         `json:"command"`
	ObservedAt string         `json:"observed_at"`
	Fields     map[string]any `json:"fields"`
}

// CapabilityStatus reports the explicit outcome of the inspect capability.
type CapabilityStatus struct {
	Capability string   `json:"capability"`
	Status     string   `json:"status"` // ok | degraded | unavailable
	Reason     string   `json:"reason,omitempty"`
	Reasons    []string `json:"reasons,omitempty"`
}

// InspectOutput is the capability result for one service endpoint.
type InspectOutput struct {
	Mode             string           `json:"mode,omitempty"`
	ObservedAt       string           `json:"observed_at"`
	Objects          []Object         `json:"objects"`
	Relations        []Relation       `json:"relations"`
	Evidence         []Evidence       `json:"evidence"`
	CapabilityStatus CapabilityStatus `json:"capability_status"`
}

// Input is the capability input for service.endpoint.probe.
type Input struct {
	ProjectID     string `json:"project_id,omitempty"`
	Mode          string `json:"mode"`
	Target        string `json:"target,omitempty"`
	TargetID      string `json:"target_id,omitempty"`
	Scheme        string `json:"scheme,omitempty"`
	Method        string `json:"method,omitempty"`
	Path          string `json:"path,omitempty"`
	ObservedAt    string `json:"observed_at,omitempty"`
	SourceRef     string `json:"source_ref,omitempty"`
	CA_PEM        string `json:"ca_pem,omitempty"`
	CertPinSHA256 string `json:"cert_pin_sha256,omitempty"`
}

type probeOutcome struct {
	Mode            string
	Protocol        string
	Port            int
	TargetRef       string
	Health          string
	Reason          string
	Reachable       bool
	Fingerprint     map[string]any
	ExtraAttributes map[string]any
	DegradedReasons []string
}

func shortHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])[:16]
}

// HostRef is the irreversible reference for a target host.
func HostRef(host string) string {
	return "host-" + shortHash(strings.ToLower(strings.TrimSpace(host)))
}

func sanitizeOneLine(raw string, limit int) string {
	var builder strings.Builder
	for _, r := range strings.TrimSpace(raw) {
		if r < 0x20 || r == 0x7f {
			builder.WriteRune(' ')
			continue
		}
		builder.WriteRune(r)
		if builder.Len() >= limit {
			break
		}
	}
	return strings.TrimSpace(builder.String())
}

func sanitizeMediaType(raw string) string {
	if index := strings.Index(raw, ";"); index >= 0 {
		raw = raw[:index]
	}
	return strings.ToLower(sanitizeOneLine(raw, 80))
}

var sourceRefRE = regexp.MustCompile("^[A-Za-z0-9_.:-]{1,80}$")

func validSourceRef(raw string) bool { return sourceRefRE.MatchString(strings.TrimSpace(raw)) }

func appendUniqueReasons(base []string, additions ...string) []string {
	for _, addition := range additions {
		if addition == "" {
			continue
		}
		exists := false
		for _, current := range base {
			if current == addition {
				exists = true
				break
			}
		}
		if !exists {
			base = append(base, addition)
		}
	}
	return base
}
