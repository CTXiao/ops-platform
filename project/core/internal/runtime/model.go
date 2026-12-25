package runtime

import (
	"context"
	"time"
)

// Repository is the persistence boundary implemented by store.SQLiteStore.
type Repository interface {
	SaveExecution(ctx context.Context, value *Execution) error
	GetExecution(ctx context.Context, id string) (*Execution, error)
	SaveEvent(ctx context.Context, event Event) error
}

// Status is shared by Execution, Stage, Task and Action.
type Status string

const (
	StatusPending             Status = "pending"
	StatusRunning             Status = "running"
	StatusSuccess             Status = "success"
	StatusFailed              Status = "failed"
	StatusTimeout             Status = "timeout"
	StatusSkipped             Status = "skipped"
	StatusRetrying            Status = "retrying"
	StatusPartial             Status = "partial"
	StatusWaitingConfirmation Status = "waiting_confirmation"
	StatusCancelled           Status = "cancelled"
)

// Terminal reports whether the status is final.
func (s Status) Terminal() bool {
	switch s {
	case StatusSuccess, StatusFailed, StatusTimeout, StatusSkipped, StatusPartial, StatusCancelled:
		return true
	default:
		return false
	}
}

type Action struct {
	ID            string     `json:"id"`
	ParentID      string     `json:"parent_id"`
	NodeType      string     `json:"node_type"`
	Name          string     `json:"name"`
	Status        Status     `json:"status"`
	Progress      int        `json:"progress"`
	OutputSummary string     `json:"output_summary"`
	OutputRef     string     `json:"output_ref"`
	ErrorCode     string     `json:"error_code"`
	ErrorMessage  string     `json:"error_message"`
	RetryCount    int        `json:"retry_count"`
	AuditID       string     `json:"audit_id"`
	StartedAt     *time.Time `json:"started_at"`
	FinishedAt    *time.Time `json:"finished_at"`
	HeartbeatAt   *time.Time `json:"heartbeat_at"`
	Stuck         bool       `json:"stuck"`
	Operator      string     `json:"operator"`
	TargetObject  string     `json:"target_object"`
}

type Task struct {
	ID            string     `json:"id"`
	ParentID      string     `json:"parent_id"`
	NodeType      string     `json:"node_type"`
	Name          string     `json:"name"`
	Status        Status     `json:"status"`
	Progress      int        `json:"progress"`
	CapabilityID  string     `json:"capability_id"`
	Mode          string     `json:"mode"`
	OutputSummary string     `json:"output_summary"`
	OutputRef     string     `json:"output_ref"`
	ErrorCode     string     `json:"error_code"`
	ErrorMessage  string     `json:"error_message"`
	RetryCount    int        `json:"retry_count"`
	AuditID       string     `json:"audit_id"`
	StartedAt     *time.Time `json:"started_at"`
	FinishedAt    *time.Time `json:"finished_at"`
	HeartbeatAt   *time.Time `json:"heartbeat_at"`
	Stuck         bool       `json:"stuck"`
	Operator      string     `json:"operator"`
	TargetObject  string     `json:"target_object"`
	Actions       []*Action  `json:"actions"`
}

type Stage struct {
	ID            string     `json:"id"`
	ParentID      string     `json:"parent_id"`
	NodeType      string     `json:"node_type"`
	Name          string     `json:"name"`
	Status        Status     `json:"status"`
	Progress      int        `json:"progress"`
	OutputSummary string     `json:"output_summary"`
	OutputRef     string     `json:"output_ref"`
	ErrorCode     string     `json:"error_code"`
	ErrorMessage  string     `json:"error_message"`
	RetryCount    int        `json:"retry_count"`
	AuditID       string     `json:"audit_id"`
	StartedAt     *time.Time `json:"started_at"`
	FinishedAt    *time.Time `json:"finished_at"`
	HeartbeatAt   *time.Time `json:"heartbeat_at"`
	Stuck         bool       `json:"stuck"`
	Operator      string     `json:"operator"`
	TargetObject  string     `json:"target_object"`
	Tasks         []*Task    `json:"tasks"`
}

type Execution struct {
	ID            string     `json:"id"`
	ParentID      string     `json:"parent_id"`
	NodeType      string     `json:"node_type"`
	Type          string     `json:"type"`
	Title         string     `json:"title"`
	Status        Status     `json:"status"`
	Progress      int        `json:"progress"`
	CreatedAt     time.Time  `json:"created_at"`
	StartedAt     *time.Time `json:"started_at"`
	FinishedAt    *time.Time `json:"finished_at"`
	HeartbeatAt   *time.Time `json:"heartbeat_at"`
	Stuck         bool       `json:"stuck"`
	RetryCount    int        `json:"retry_count"`
	ProjectID     string     `json:"project_id,omitempty"`
	Operator      string     `json:"operator"`
	TargetObject  string     `json:"target_object"`
	AuditID       string     `json:"audit_id"`
	OutputSummary string     `json:"output_summary"`
	OutputRef     string     `json:"output_ref"`
	ErrorCode     string     `json:"error_code"`
	ErrorMessage  string     `json:"error_message"`
	Stages        []*Stage   `json:"stages"`
}

// Event is the SSE payload. It always carries a complete execution coordinate.
type Event struct {
	ExecutionID string    `json:"execution_id"`
	StageID     string    `json:"stage_id"`
	TaskID      string    `json:"task_id"`
	ActionID    string    `json:"action_id"`
	NodeType    string    `json:"node_type"`
	Status      Status    `json:"status"`
	Progress    int       `json:"progress"`
	Message     string    `json:"message"`
	RetryCount  int       `json:"retry_count"`
	AuditID     string    `json:"audit_id"`
	At          time.Time `json:"at"`
}
