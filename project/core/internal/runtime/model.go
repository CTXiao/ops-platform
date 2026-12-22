package runtime

import (
	"context"
	"time"
)

// Status is shared by Task, Node and Step so the UI can render one progress model.
// Repository is the persistence boundary implemented by store.SQLiteStore.
type Repository interface {
	SaveTask(ctx context.Context, value *Task) error
	GetTask(ctx context.Context, id string) (*Task, error)
}

type Status string

const (
	StatusPending   Status = "pending"
	StatusRunning   Status = "running"
	StatusSuccess   Status = "success"
	StatusFailed    Status = "failed"
	StatusTimeout   Status = "timeout"
	StatusBlocked   Status = "blocked"
	StatusSkipped   Status = "skipped"
	StatusCancelled Status = "cancelled"
)

// Terminal reports whether the status is final.
func (s Status) Terminal() bool {
	switch s {
	case StatusSuccess, StatusFailed, StatusTimeout, StatusSkipped, StatusCancelled:
		return true
	default:
		return false
	}
}

type Step struct {
	ID         string     `json:"id"`
	Title      string     `json:"title"`
	Status     Status     `json:"status"`
	Message    string     `json:"message,omitempty"`
	StartedAt  *time.Time `json:"started_at,omitempty"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	Artifacts  []string   `json:"artifacts,omitempty"`
}

type Node struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Status Status  `json:"status"`
	Steps  []*Step `json:"steps"`
}

type Task struct {
	ID         string     `json:"id"`
	Type       string     `json:"type"`
	Title      string     `json:"title"`
	Status     Status     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	StartedAt  *time.Time `json:"started_at,omitempty"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	Nodes      []*Node    `json:"nodes"`
}

// Event is the SSE payload. It always carries the full task/node/step coordinates.
type Event struct {
	TaskID  string    `json:"task_id"`
	NodeID  string    `json:"node_id,omitempty"`
	StepID  string    `json:"step_id,omitempty"`
	Status  Status    `json:"status"`
	Message string    `json:"message,omitempty"`
	At      time.Time `json:"at"`
}
