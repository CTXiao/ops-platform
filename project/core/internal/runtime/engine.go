package runtime

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"ops-platform/platform/core/internal/logging"
)

var executionSequence atomic.Uint64

func newExecutionID(now time.Time) string {
	return fmt.Sprintf("exec-%d-%d", now.UnixNano(), executionSequence.Add(1))
}

// CreateOptions is the input for a new execution.
type CreateOptions struct {
	Type         string
	Title        string
	Operator     string
	ProjectID    string
	TargetObject string
}

// PlanStep is one ordered step of a discovery execution.
type PlanStep struct {
	Name         string
	CapabilityID string
}

// Engine is the in-process execution registry and event fan-out.
type Engine struct {
	mu         sync.RWMutex
	executions map[string]*Execution
	subs       map[string]map[chan Event]struct{}
	repo       Repository
	handlers   HandlerLookup
	audit      AuditSink
	logger     *logging.Logger
}

func NewEngine(repo ...Repository) *Engine {
	engine := &Engine{
		executions: make(map[string]*Execution),
		subs:       make(map[string]map[chan Event]struct{}),
	}
	if len(repo) > 0 {
		engine.repo = repo[0]
	}
	return engine
}

// SetHandlers wires the capability registry used by RunAction.
func (e *Engine) SetHandlers(handlers HandlerLookup) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.handlers = handlers
}

// RegisteredCapability reports whether a handler is currently registered, which
// is how the API hides capabilities of disabled modules.
func (e *Engine) RegisteredCapability(capabilityID string) bool {
	if e.handlers == nil {
		return false
	}
	_, ok := e.handlers.Lookup(capabilityID)
	return ok
}

// SetLogger wires the unified log sink used by capability execution.
func (e *Engine) SetLogger(logger *logging.Logger) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.logger = logger
}

// SetAudit wires the audit sink used by capability execution.
func (e *Engine) SetAudit(sink AuditSink) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.audit = sink
}

// CreateExecution builds the default execution -> stage -> task -> action tree.
func (e *Engine) CreateExecution(ctx context.Context, opts CreateOptions) (*Execution, error) {
	now := time.Now().UTC()
	execution := &Execution{
		ID:           newExecutionID(now),
		NodeType:     "execution",
		Type:         opts.Type,
		Title:        opts.Title,
		Status:       StatusPending,
		CreatedAt:    now,
		ProjectID:    opts.ProjectID,
		Operator:     opts.Operator,
		TargetObject: opts.TargetObject,
		Stages: []*Stage{
			{
				ID:       "stage-1",
				NodeType: "stage",
				Name:     "执行",
				Status:   StatusPending,
				Progress: 0,
				Tasks: []*Task{
					{
						ID:       "task-1",
						ParentID: "stage-1",
						NodeType: "task",
						Name:     "任务",
						Status:   StatusPending,
						Progress: 0,
						Actions: []*Action{
							{
								ID:       "action-1",
								ParentID: "task-1",
								NodeType: "action",
								Name:     "准备",
								Status:   StatusPending,
								Progress: 0,
							},
						},
					},
				},
			},
		},
	}
	execution.Stages[0].ParentID = execution.ID
	if e.repo != nil {
		if err := e.repo.SaveExecution(ctx, execution); err != nil {
			return nil, fmt.Errorf("persist execution: %w", err)
		}
	}
	e.mu.Lock()
	e.executions[execution.ID] = execution
	e.mu.Unlock()
	e.Publish(Event{
		ExecutionID: execution.ID,
		NodeType:    "execution",
		Status:      StatusPending,
		Progress:    0,
		Message:     "execution created",
		At:          now,
	})
	return execution, nil
}

// CreateExecutionPlan builds one stage per declared discovery step, preserving
// the order of the manifest.
func (e *Engine) CreateExecutionPlan(ctx context.Context, opts CreateOptions, steps []PlanStep) (*Execution, error) {
	if len(steps) == 0 {
		return nil, fmt.Errorf("execution plan needs at least one step")
	}
	now := time.Now().UTC()
	execution := &Execution{
		ID:           newExecutionID(now),
		NodeType:     "execution",
		Type:         opts.Type,
		Title:        opts.Title,
		Status:       StatusPending,
		CreatedAt:    now,
		ProjectID:    opts.ProjectID,
		Operator:     opts.Operator,
		TargetObject: opts.TargetObject,
		Stages:       make([]*Stage, 0, len(steps)),
	}
	for index, step := range steps {
		stageID := fmt.Sprintf("stage-%d", index+1)
		taskID := fmt.Sprintf("task-%d", index+1)
		actionID := fmt.Sprintf("action-%d", index+1)
		execution.Stages = append(execution.Stages, &Stage{
			ID:       stageID,
			ParentID: execution.ID,
			NodeType: "stage",
			Name:     step.Name,
			Status:   StatusPending,
			Tasks: []*Task{{
				ID:           taskID,
				ParentID:     stageID,
				NodeType:     "task",
				Name:         step.Name,
				CapabilityID: step.CapabilityID,
				Status:       StatusPending,
				Actions: []*Action{{
					ID:       actionID,
					ParentID: taskID,
					NodeType: "action",
					Name:     step.Name,
					Status:   StatusPending,
				}},
			}},
		})
	}
	if e.repo != nil {
		if err := e.repo.SaveExecution(ctx, execution); err != nil {
			return nil, fmt.Errorf("persist execution: %w", err)
		}
	}
	e.mu.Lock()
	e.executions[execution.ID] = execution
	e.mu.Unlock()
	e.Publish(Event{ExecutionID: execution.ID, NodeType: "execution", Status: StatusPending, Progress: 0, Message: "execution created", At: now})
	return execution, nil
}

// CompleteExecution marks an execution and its default tree as finished and persists it.
func (e *Engine) CompleteExecution(ctx context.Context, id string, status Status, summary string) error {
	e.mu.Lock()
	execution, ok := e.executions[id]
	if !ok {
		e.mu.Unlock()
		return fmt.Errorf("execution %s not found", id)
	}
	now := time.Now().UTC()
	if execution.StartedAt == nil {
		execution.StartedAt = &now
	}
	execution.Status = status
	execution.Progress = 100
	execution.FinishedAt = &now
	execution.OutputSummary = summary
	for _, stage := range execution.Stages {
		if stage.StartedAt == nil {
			stage.StartedAt = execution.StartedAt
		}
		stage.Status, stage.Progress, stage.FinishedAt = status, 100, &now
		for _, task := range stage.Tasks {
			task.Status, task.Progress = status, 100
			for _, action := range task.Actions {
				action.Status, action.Progress = status, 100
			}
		}
	}
	e.mu.Unlock()
	if e.repo != nil {
		return e.repo.SaveExecution(ctx, execution)
	}
	return nil
}

// GetExecution returns an execution from memory or the repository.
func (e *Engine) GetExecution(ctx context.Context, id string) (*Execution, bool) {
	e.mu.RLock()
	found, ok := e.executions[id]
	e.mu.RUnlock()
	if ok {
		return found, true
	}
	if e.repo == nil {
		return nil, false
	}
	execution, err := e.repo.GetExecution(ctx, id)
	if err != nil {
		return nil, false
	}
	e.mu.Lock()
	e.executions[id] = execution
	e.mu.Unlock()
	return execution, true
}

// All returns executions currently cached in memory.
func (e *Engine) All() []*Execution {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]*Execution, 0, len(e.executions))
	for _, execution := range e.executions {
		out = append(out, execution)
	}
	return out
}

// Subscribe returns a read-only event channel and a cancel function.
func (e *Engine) Subscribe(executionID string) (<-chan Event, func(), error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, ok := e.executions[executionID]; !ok {
		if e.repo == nil {
			return nil, nil, fmt.Errorf("execution %s not found", executionID)
		}
		execution, err := e.repo.GetExecution(context.Background(), executionID)
		if err != nil {
			return nil, nil, fmt.Errorf("execution %s not found", executionID)
		}
		e.executions[executionID] = execution
	}
	ch := make(chan Event, 32)
	if e.subs[executionID] == nil {
		e.subs[executionID] = make(map[chan Event]struct{})
	}
	e.subs[executionID][ch] = struct{}{}
	cancel := func() {
		e.mu.Lock()
		delete(e.subs[executionID], ch)
		close(ch)
		e.mu.Unlock()
	}
	return ch, cancel, nil
}

// Publish persists the event when possible and fans it out without blocking.
func (e *Engine) Publish(event Event) {
	if event.At.IsZero() {
		event.At = time.Now().UTC()
	}
	if e.repo != nil {
		_ = e.repo.SaveEvent(context.Background(), event)
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	for ch := range e.subs[event.ExecutionID] {
		select {
		case ch <- event:
		default:
		}
	}
}
