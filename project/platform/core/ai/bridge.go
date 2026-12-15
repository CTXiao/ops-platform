package ai

import "context"

// Context is the only payload allowed to leave the platform for external analysis.
// Add fields deliberately; never add raw credentials or full command output.
type Context struct {
	TaskID       string   `json:"task_id"`
	NodeID       string   `json:"node_id,omitempty"`
	StepID       string   `json:"step_id,omitempty"`
	Status       string   `json:"status"`
	Summary      string   `json:"summary"`
	Capabilities []string `json:"capabilities,omitempty"`
	Artifacts    []string `json:"artifacts,omitempty"`
}

// Provider is intentionally read-only. It must never execute a capability or runtime.
type Provider interface {
	Analyze(ctx context.Context, input Context) (suggestion string, err error)
}

// ReadOnlyBridge is the default no-op adapter. A browser-side or external adapter
// can implement Provider behind the platform's consent and audit gate.
type ReadOnlyBridge struct{}

func (ReadOnlyBridge) Analyze(context.Context, Context) (string, error) {
	return "", nil
}
