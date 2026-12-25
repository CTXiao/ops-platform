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
