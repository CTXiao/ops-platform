package runtime

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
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

// PlannedTask is one task to instantiate under a planned stage.
type PlannedTask struct {
	Name         string
	CapabilityID string
	TargetObject string
}

// PlannedStage is one stage with one or more concurrently runnable tasks.
type PlannedStage struct {
	Name  string
	Tasks []PlannedTask
}

func cloneAction(value *Action) *Action {
	if value == nil {
		return nil
	}
	copyValue := *value
	return &copyValue
}

func cloneExecution(value *Execution) *Execution {
	if value == nil {
		return nil
	}
	copyValue := *value
	copyValue.Stages = make([]*Stage, 0, len(value.Stages))
	for _, stage := range value.Stages {
		stageCopy := *stage
		stageCopy.Tasks = make([]*Task, 0, len(stage.Tasks))
		for _, task := range stage.Tasks {
			taskCopy := *task
			taskCopy.Actions = make([]*Action, 0, len(task.Actions))
			for _, action := range task.Actions {
				taskCopy.Actions = append(taskCopy.Actions, cloneAction(action))
			}
			stageCopy.Tasks = append(stageCopy.Tasks, &taskCopy)
		}
		copyValue.Stages = append(copyValue.Stages, &stageCopy)
	}
	return &copyValue
}

// Engine is the in-process execution registry and event fan-out.
type Engine struct {
	mu                      sync.RWMutex
	stateMu                 sync.Mutex
	executions              map[string]*Execution
	subs                    map[string]map[chan Event]struct{}
	repo                    Repository
	handlers                HandlerLookup
	audit                   AuditSink
	logger                  *logging.Logger
	secrets                 SecretRecorder
	credentials             CredentialResolver
	verification            VerificationRecorder
	verificationMu          sync.Mutex
	verificationInvocations map[string]VerificationInvocation
	runMu                   sync.Mutex
	cancels                 map[string]map[string]context.CancelFunc
}

func NewEngine(repo ...Repository) *Engine {
	engine := &Engine{executions: make(map[string]*Execution), subs: make(map[string]map[chan Event]struct{}), cancels: make(map[string]map[string]context.CancelFunc), verificationInvocations: make(map[string]VerificationInvocation)}
	if len(repo) > 0 {
		engine.repo = repo[0]
	}
	return engine
}

func (e *Engine) SetHandlers(handlers HandlerLookup) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.handlers = handlers
}

func (e *Engine) RegisteredCapability(capabilityID string) bool {
	if e.handlers == nil {
		return false
	}
	_, ok := e.handlers.Lookup(capabilityID)
	return ok
}

func (e *Engine) SetLogger(logger *logging.Logger) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.logger = logger
}
func (e *Engine) SetAudit(sink AuditSink) { e.mu.Lock(); defer e.mu.Unlock(); e.audit = sink }

// SecretRecorder is the trusted backend that stores runtime-discovered credentials.
type SecretRecorder interface {
	RecordDiscoveredSecret(ctx context.Context, projectID, moduleID, capabilityID string, value capapi.DiscoveredCredential) (string, error)
	SecretFieldNames(typeID string) []string
}

// SetSecretRecorder wires runtime-discovered credential persistence.
func (e *Engine) SetSecretRecorder(recorder SecretRecorder) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.secrets = recorder
}

// CredentialResolver decrypts target-side credentials only at execution time.
type CredentialResolver interface {
	ResolveCredential(ctx context.Context, projectID, credentialID string) (capapi.CredentialMaterial, error)
}

// SetCredentialResolver wires the project-bound credential read boundary.
func (e *Engine) SetCredentialResolver(resolver CredentialResolver) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.credentials = resolver
}

// VerificationRecorder is the trusted backend that persists stamped read-only verification outcomes.
type VerificationRecorder interface {
	RecordCredentialVerification(ctx context.Context, projectID, moduleID, capabilityID, executionID, actionID string, observedAt time.Time, outcome capapi.VerificationOutcome) error
}

// SetVerificationRecorder wires the runtime-stamped verification write boundary.
func (e *Engine) SetVerificationRecorder(recorder VerificationRecorder) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.verification = recorder
}

// VerificationInvocation is the runtime-owned invocation context used by the verification authorizer.
// It is never derived from capability-supplied strings.
type VerificationInvocation struct {
	ProjectID    string
	ModuleID     string
	CapabilityID string
	ExecutionID  string
	ActionID     string
	Status       Status
	StartedAt    time.Time
	FinishedAt   *time.Time
}

const verificationInvocationGrace = 5 * time.Second

func verificationInvocationKey(executionID, actionID string) string {
	return executionID + "\x00" + actionID
}

func (e *Engine) beginVerificationInvocation(executionID, actionID, projectID, moduleID, capabilityID string, startedAt time.Time) {
	e.verificationMu.Lock()
	defer e.verificationMu.Unlock()
	if e.verificationInvocations == nil {
		e.verificationInvocations = make(map[string]VerificationInvocation)
	}
	cutoff := startedAt.Add(-verificationInvocationGrace)
	for key, item := range e.verificationInvocations {
		if item.FinishedAt != nil && item.FinishedAt.Before(cutoff) {
			delete(e.verificationInvocations, key)
		}
	}
	e.verificationInvocations[verificationInvocationKey(executionID, actionID)] = VerificationInvocation{
		ProjectID: projectID, ModuleID: moduleID, CapabilityID: capabilityID, ExecutionID: executionID, ActionID: actionID,
		Status: StatusRunning, StartedAt: startedAt.UTC(),
	}
}

func (e *Engine) finishVerificationInvocation(executionID, actionID string, status Status, finishedAt time.Time) {
	e.verificationMu.Lock()
	defer e.verificationMu.Unlock()
	key := verificationInvocationKey(executionID, actionID)
	item, ok := e.verificationInvocations[key]
	if !ok {
		return
	}
	finished := finishedAt.UTC()
	item.Status = status
	item.FinishedAt = &finished
	e.verificationInvocations[key] = item
}

// GetVerificationInvocation returns a recent runtime-owned invocation context for verification authorization.
func (e *Engine) GetVerificationInvocation(executionID, actionID string) (VerificationInvocation, bool) {
	e.verificationMu.Lock()
	defer e.verificationMu.Unlock()
	key := verificationInvocationKey(executionID, actionID)
	item, ok := e.verificationInvocations[key]
	if !ok {
		return VerificationInvocation{}, false
	}
	if item.FinishedAt != nil && time.Now().UTC().After(item.FinishedAt.Add(verificationInvocationGrace)) {
		delete(e.verificationInvocations, key)
		return VerificationInvocation{}, false
	}
	if item.FinishedAt != nil {
		finished := *item.FinishedAt
		item.FinishedAt = &finished
	}
	return item, true
}

func (e *Engine) storeNewExecution(ctx context.Context, execution *Execution) (*Execution, error) {
	if e.repo != nil {
		if err := e.repo.SaveExecution(ctx, cloneExecution(execution)); err != nil {
			return nil, fmt.Errorf("persist execution: %w", err)
		}
	}
	e.mu.Lock()
	e.executions[execution.ID] = execution
	e.mu.Unlock()
	e.Publish(Event{ExecutionID: execution.ID, NodeType: "execution", Status: StatusPending, Progress: 0, Message: "execution created", At: execution.CreatedAt})
	return cloneExecution(execution), nil
}

// CreateExecution builds the default execution -> stage -> task -> action tree.
func (e *Engine) CreateExecution(ctx context.Context, opts CreateOptions) (*Execution, error) {
	now := time.Now().UTC()
	id := newExecutionID(now)
	stageID, taskID, actionID := id+":stage-1", id+":task-1", id+":action-1"
	execution := &Execution{ID: id, NodeType: "execution", Type: opts.Type, Title: opts.Title, Status: StatusPending, CreatedAt: now, ProjectID: opts.ProjectID, Operator: opts.Operator, TargetObject: opts.TargetObject}
	execution.Stages = []*Stage{{ID: stageID, ParentID: id, NodeType: "stage", Name: "执行", Status: StatusPending, Tasks: []*Task{{ID: taskID, ParentID: stageID, NodeType: "task", Name: "任务", Status: StatusPending, Actions: []*Action{{ID: actionID, ParentID: taskID, NodeType: "action", Name: "准备", Status: StatusPending}}}}}}
	return e.storeNewExecution(ctx, execution)
}

// CreateExecutionPlan builds one stage per declared discovery step.
func (e *Engine) CreateExecutionPlan(ctx context.Context, opts CreateOptions, steps []PlanStep) (*Execution, error) {
	if len(steps) == 0 {
		return nil, fmt.Errorf("execution plan needs at least one step")
	}
	stages := make([]PlannedStage, 0, len(steps))
	for _, step := range steps {
		stages = append(stages, PlannedStage{Name: step.Name, Tasks: []PlannedTask{{Name: step.Name, CapabilityID: step.CapabilityID}}})
	}
	return e.CreatePlannedExecution(ctx, opts, stages)
}

// CreatePlannedExecution builds a multi-stage tree whose tasks can run concurrently.
func (e *Engine) CreatePlannedExecution(ctx context.Context, opts CreateOptions, plans []PlannedStage) (*Execution, error) {
	if len(plans) == 0 {
		return nil, fmt.Errorf("execution plan needs at least one stage")
	}
	now := time.Now().UTC()
	id := newExecutionID(now)
	execution := &Execution{ID: id, NodeType: "execution", Type: opts.Type, Title: opts.Title, Status: StatusPending, CreatedAt: now, ProjectID: opts.ProjectID, Operator: opts.Operator, TargetObject: opts.TargetObject}
	for stageIndex, plan := range plans {
		if len(plan.Tasks) == 0 {
			return nil, fmt.Errorf("execution stage %q needs at least one task", plan.Name)
		}
		stageID := fmt.Sprintf("%s:stage-%d", id, stageIndex+1)
		stage := &Stage{ID: stageID, ParentID: id, NodeType: "stage", Name: plan.Name, Status: StatusPending}
		for taskIndex, taskPlan := range plan.Tasks {
			taskID := fmt.Sprintf("%s:task-%d", stageID, taskIndex+1)
			actionID := taskID + ":action-1"
			taskName := taskPlan.Name
			if taskName == "" {
				taskName = plan.Name
			}
			stage.Tasks = append(stage.Tasks, &Task{ID: taskID, ParentID: stageID, NodeType: "task", Name: taskName, CapabilityID: taskPlan.CapabilityID, TargetObject: taskPlan.TargetObject, Status: StatusPending, Actions: []*Action{{ID: actionID, ParentID: taskID, NodeType: "action", Name: taskName, TargetObject: taskPlan.TargetObject, Status: StatusPending}}})
		}
		execution.Stages = append(execution.Stages, stage)
	}
	return e.storeNewExecution(ctx, execution)
}

// CompleteExecution marks an execution and its nodes as finished and persists it.
func (e *Engine) CompleteExecution(ctx context.Context, id string, status Status, summary string) error {
	e.stateMu.Lock()
	defer e.stateMu.Unlock()
	execution, ok := e.rawExecution(ctx, id)
	if !ok {
		return fmt.Errorf("execution %s not found", id)
	}
	now := time.Now().UTC()
	if execution.StartedAt == nil {
		execution.StartedAt = &now
	}
	execution.Status, execution.Progress, execution.FinishedAt, execution.OutputSummary = status, 100, &now, summary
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
	if e.repo != nil {
		return e.repo.SaveExecution(ctx, cloneExecution(execution))
	}
	return nil
}

func (e *Engine) rawExecution(ctx context.Context, id string) (*Execution, bool) {
	e.mu.RLock()
	raw, ok := e.executions[id]
	e.mu.RUnlock()
	if ok {
		return raw, true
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

// GetExecution returns a snapshot from memory or the repository.
func (e *Engine) GetExecution(ctx context.Context, id string) (*Execution, bool) {
	execution, ok := e.rawExecution(ctx, id)
	if !ok {
		return nil, false
	}
	e.stateMu.Lock()
	defer e.stateMu.Unlock()
	return cloneExecution(execution), true
}

// All returns execution snapshots currently cached in memory.
func (e *Engine) All() []*Execution {
	e.mu.RLock()
	values := make([]*Execution, 0, len(e.executions))
	for _, execution := range e.executions {
		values = append(values, execution)
	}
	e.mu.RUnlock()
	e.stateMu.Lock()
	defer e.stateMu.Unlock()
	out := make([]*Execution, 0, len(values))
	for _, execution := range values {
		out = append(out, cloneExecution(execution))
	}
	return out
}

// Subscribe returns a read-only event channel and a cancel function.
func (e *Engine) Subscribe(executionID string) (<-chan Event, func(), error) {
	if _, ok := e.rawExecution(context.Background(), executionID); !ok {
		return nil, nil, fmt.Errorf("execution %s not found", executionID)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	ch := make(chan Event, 64)
	if e.subs[executionID] == nil {
		e.subs[executionID] = make(map[chan Event]struct{})
	}
	e.subs[executionID][ch] = struct{}{}
	cancel := func() {
		e.mu.Lock()
		if _, ok := e.subs[executionID][ch]; ok {
			delete(e.subs[executionID], ch)
			close(ch)
		}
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
