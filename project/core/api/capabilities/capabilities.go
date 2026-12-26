// Package capabilities is the public capability contract used by modules.
package capabilities

import (
	"context"
	"encoding/json"
	"time"

	"ops-platform/platform/core/api/storage"
)

// ProgressFunc reports coarse progress (0-100) with a short message.
type ProgressFunc func(percent int, message string)

// Request carries the execution coordinate and module input for one capability call.
type Request struct {
	ExecutionID  string          `json:"execution_id"`
	StageID      string          `json:"stage_id"`
	TaskID       string          `json:"task_id"`
	ActionID     string          `json:"action_id"`
	ModuleID     string          `json:"module_id"`
	CapabilityID string          `json:"capability_id"`
	Input        json.RawMessage `json:"input"`
	Timeout      time.Duration   `json:"timeout"`
	// Attempt is the 1-based attempt number for retries; MaxAttempts is the cap.
	Attempt     int `json:"attempt"`
	MaxAttempts int `json:"max_attempts"`
	// Progress is supplied by the runtime; handlers report stages, never nil-check it.
	Progress ProgressFunc `json:"-"`
	// Secrets is a write-only channel for target-side credentials discovered during collection.
	Secrets SecretSink `json:"-"`
	// Credentials resolves a project-bound target credential only at the execution boundary.
	Credentials CredentialResolver `json:"-"`
	// Verification is a write-only channel for safe read-only verification outcomes stamped by the runtime.
	Verification VerificationSink `json:"-"`
}

// CredentialMaterial is decrypted target credential material for one capability call.
type CredentialMaterial struct {
	ID               string            `json:"id"`
	TypeID           string            `json:"type_id"`
	Fields           map[string]string `json:"fields"`
	SecretFields     []string          `json:"-"`
	MaterialRevision int               `json:"material_revision"`
}

// CredentialResolver resolves a credential id inside the runtime-bound project.
type CredentialResolver interface {
	Resolve(ctx context.Context, credentialID string) (CredentialMaterial, error)
}

// DiscoveredCredential is the payload a capability may publish through SecretSink.
type DiscoveredCredential struct {
	Name      string            `json:"name"`
	TypeID    string            `json:"type_id"`
	Fields    map[string]string `json:"fields"`
	RangeIDs  []string          `json:"range_ids"`
	Reusable  bool              `json:"reusable"`
	Validated bool              `json:"validated"`
	ExpiresAt *time.Time        `json:"expires_at,omitempty"`
}

// SecretSink is the only capability-facing credential write boundary.
type SecretSink interface {
	RecordDiscovered(ctx context.Context, value DiscoveredCredential) (string, error)
}

// VerificationOutcome is the public, secret-free read-only verification result a capability may submit.
// Source, project, execution and action coordinates are deliberately absent and are stamped by the runtime.
type VerificationOutcome struct {
	CredentialID      string   `json:"credential_id"`
	MaterialRevision  int      `json:"material_revision"`
	Success           bool     `json:"success"`
	Limitations       []string `json:"limitations"`
	FailureCategory   string   `json:"failure_category"`
	AuthProtocol      string   `json:"auth_protocol"`
	TransportProtocol string   `json:"transport_protocol"`
	PermissionLevel   string   `json:"permission_level"`
	Applicability     []string `json:"applicability"`
}

// VerificationSink is the only capability-facing verification write boundary.
type VerificationSink interface {
	RecordVerification(ctx context.Context, outcome VerificationOutcome) error
}

// Report sends progress when a callback is wired; safe to call with nil.
func (r Request) Report(percent int, message string) {
	if r.Progress != nil {
		r.Progress(percent, message)
	}
}

// Result is the capability output returned to the execution runtime.
type Result struct {
	Output    any      `json:"output"`
	Summary   string   `json:"summary"`
	Artifacts []string `json:"artifacts"`
}

// Handler executes one capability.
type Handler interface {
	Handle(ctx context.Context, request Request) (Result, error)
}

// Registry is the minimal registration surface a module may use.
type Registry interface {
	Register(capabilityID string, handler Handler) error
}

// Deps are the platform services injected into module registrars.
type Deps struct {
	Storage   storage.Store
	Modules   ModuleResolver
	Artifacts ArtifactSink
}

// ArtifactRecord is one raw output file produced by an action.
type ArtifactRecord struct {
	ExecutionID  string
	ActionID     string
	ModuleID     string
	CapabilityID string
	Name         string
	Content      []byte
}

// ArtifactSink persists raw action output without exposing store internals.
type ArtifactSink interface {
	WriteArtifact(ctx context.Context, record ArtifactRecord) (string, error)
}

// ModuleResolver locates a module directory so recipes load from the tree
// instead of being compiled into the binary.
type ModuleResolver interface {
	Dir(moduleID string) (string, error)
}

// Registrar registers all capabilities provided by a module.
type Registrar interface {
	Register(deps Deps, registry Registry) error
}
