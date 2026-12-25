package runtime

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/internal/logging"
)

// AuditRecord is the runtime-side audit shape; the store adapts it to audit_log.
type AuditRecord struct {
	Actor       string
	Action      string
	ObjectType  string
	ObjectID    string
	ExecutionID string
	Detail      string
	At          time.Time
}

// AuditSink records capability execution for traceability.
type AuditSink interface {
	RecordAudit(ctx context.Context, record AuditRecord) error
}

// HandlerLookup resolves capability handlers registered by modules.
type HandlerLookup interface {
	Lookup(capabilityID string) (capapi.Handler, bool)
}

// ActionRequest binds one capability call to an existing execution tree node.
type ActionRequest struct {
	ExecutionID string
	// TraceID groups an API request and the execution it triggered; empty means execution id.
	TraceID string
	// ParentSpanID nests the execution under the entrance request span.
	ParentSpanID string
	ActionID     string
	ModuleID     string
	CapabilityID string
	Input        json.RawMessage
	Timeout      time.Duration
	Attempt      int
	MaxAttempts  int
	Actor        string
}

// findAction locates stage/task/action by action ID.
func (e *Engine) findAction(execution *Execution, actionID string) (*Stage, *Task, *Action, error) {
	for _, stage := range execution.Stages {
		for _, task := range stage.Tasks {
			for _, action := range task.Actions {
				if action.ID == actionID {
					return stage, task, action, nil
				}
			}
		}
	}
	return nil, nil, nil, fmt.Errorf("action %s not found", actionID)
}

// RunAction executes one capability and discards its structured output.
func (e *Engine) RunAction(ctx context.Context, request ActionRequest) error {
	_, err := e.runAction(ctx, request)
	return err
}

// RunActionWithResult executes one capability and returns its structured output.
func (e *Engine) RunActionWithResult(ctx context.Context, request ActionRequest) (capapi.Result, error) {
	return e.runAction(ctx, request)
}

func (e *Engine) runAction(ctx context.Context, request ActionRequest) (capapi.Result, error) {
	if e.handlers == nil {
		return capapi.Result{}, fmt.Errorf("no capability registry configured")
	}
	handler, ok := e.handlers.Lookup(request.CapabilityID)
	if !ok {
		return capapi.Result{}, fmt.Errorf("capability %s not found", request.CapabilityID)
	}
	execution, ok := e.GetExecution(ctx, request.ExecutionID)
	if !ok {
		return capapi.Result{}, fmt.Errorf("execution %s not found", request.ExecutionID)
	}
	stage, task, action, err := e.findAction(execution, request.ActionID)
	if err != nil {
		return capapi.Result{}, err
	}
	moduleID := request.ModuleID
	if moduleID == "" {
		moduleID = capabilityModule(request.CapabilityID)
	}
	now := time.Now().UTC()
	e.recordAudit(ctx, execution.ID, request, moduleID, "capability.started", "action started")
	stage.Status = StatusRunning
	task.Status = StatusRunning
	task.CapabilityID = request.CapabilityID
	action.Status = StatusRunning
	action.StartedAt = &now
	execution.Status = StatusRunning
	if execution.StartedAt == nil {
		execution.StartedAt = &now
	}
	e.persist(ctx, execution)
	e.publishAction(execution, stage, task, action, "action started")

	republish := func(percent int, message string) {
		action.Progress = percent
		stage.Progress = percent
		task.Progress = percent
		execution.Progress = percent
		heartbeat := time.Now().UTC()
		action.HeartbeatAt = &heartbeat
		task.HeartbeatAt = &heartbeat
		stage.HeartbeatAt = &heartbeat
		execution.HeartbeatAt = &heartbeat
		e.persist(ctx, execution)
		e.publishAction(execution, stage, task, action, message)
	}

	result, runErr := handler.Handle(ctx, capapi.Request{
		ExecutionID:  execution.ID,
		StageID:      stage.ID,
		TaskID:       task.ID,
		ActionID:     action.ID,
		ModuleID:     moduleID,
		CapabilityID: request.CapabilityID,
		Input:        request.Input,
		Timeout:      request.Timeout,
		Attempt:      request.Attempt,
		MaxAttempts:  request.MaxAttempts,
		Progress:     republish,
	})
	finished := time.Now().UTC()
	if runErr != nil {
		action.Status = StatusFailed
		action.ErrorMessage = runErr.Error()
		task.Status = StatusFailed
		task.ErrorMessage = runErr.Error()
		stage.Status = StatusFailed
		stage.ErrorMessage = runErr.Error()
		execution.Status = StatusFailed
		execution.ErrorMessage = runErr.Error()
	} else {
		action.Status = StatusSuccess
		action.Progress = 100
		action.OutputSummary = result.Summary
		action.OutputRef = firstArtifact(result.Artifacts)
		stage.Status = StatusSuccess
		stage.Progress = 100
		stage.OutputSummary = result.Summary
		task.Status = StatusSuccess
		task.Progress = 100
		task.OutputSummary = result.Summary
		execution.Status = StatusSuccess
		execution.Progress = 100
		execution.OutputSummary = result.Summary
	}
	action.FinishedAt = &finished
	task.FinishedAt = &finished
	stage.FinishedAt = &finished
	execution.FinishedAt = &finished
	e.persist(ctx, execution)
	e.publishAction(execution, stage, task, action, "action finished")
	auditAction := "capability.succeeded"
	if runErr != nil {
		auditAction = "capability.failed"
	}
	e.recordAudit(ctx, execution.ID, request, moduleID, auditAction, auditDetail(result, runErr))
	e.logExecution(ctx, execution, stage, task, action, moduleID, request, result, runErr, finished.Sub(action.StartedAtOrZero()))
	return result, runErr
}

// Action.StartedAtOrZero keeps duration math nil-safe.
func (a *Action) StartedAtOrZero() time.Time {
	if a == nil || a.StartedAt == nil {
		return time.Time{}
	}
	return *a.StartedAt
}

// logExecution writes one entry per layer so a trace always reconstructs as a tree.
func (e *Engine) logExecution(ctx context.Context, execution *Execution, stage *Stage, task *Task, action *Action, moduleID string, request ActionRequest, result capapi.Result, runErr error, duration time.Duration) {
	if e.logger == nil {
		return
	}
	level := logging.LevelInfo
	errorCode := ""
	errorMessage := ""
	if runErr != nil {
		level = logging.LevelError
		errorCode = "capability_failed"
		errorMessage = runErr.Error()
	}
	ms := duration.Milliseconds()
	actor := request.Actor
	if actor == "" {
		actor = "system"
	}
	traceID := request.TraceID
	if traceID == "" {
		traceID = execution.ID
	}
	common := logging.Envelope{
		Level: level, Kind: logging.KindExecution, TraceID: traceID,
		Module: moduleID, Capability: request.CapabilityID,
		ExecutionID: execution.ID, StageID: stage.ID, TaskID: task.ID, ActionID: action.ID,
		Actor: actor, ErrorCode: errorCode, ErrorMessage: errorMessage,
		Attrs: map[string]any{"status": string(action.Status), "attempt": request.Attempt},
	}
	root := common
	root.SpanID = execution.ID
	root.ParentSpanID = request.ParentSpanID
	root.Message = "execution"
	root.DurationMS = ms
	stageEntry := common
	stageEntry.SpanID = stage.ID
	stageEntry.ParentSpanID = execution.ID
	stageEntry.Message = "stage " + stage.Name
	stageEntry.DurationMS = ms
	taskEntry := common
	taskEntry.SpanID = task.ID
	taskEntry.ParentSpanID = stage.ID
	taskEntry.Message = "task " + task.Name
	taskEntry.DurationMS = ms
	actionEntry := common
	actionEntry.SpanID = action.ID
	actionEntry.ParentSpanID = task.ID
	actionEntry.Message = "action " + action.Name
	actionEntry.DurationMS = ms
	actionEntry.Attrs["summary"] = result.Summary
	for _, entry := range []logging.Envelope{root, stageEntry, taskEntry, actionEntry} {
		e.logger.Log(ctx, entry)
	}
}

// capabilityModule derives the owning module from an <module>.<capability> ID.
func capabilityModule(capabilityID string) string {
	if index := strings.LastIndex(capabilityID, "."); index > 0 {
		return capabilityID[:index]
	}
	return capabilityID
}

func auditDetail(result capapi.Result, runErr error) string {
	if runErr != nil {
		return runErr.Error()
	}
	return result.Summary
}

func (e *Engine) recordAudit(ctx context.Context, executionID string, request ActionRequest, moduleID, action, detail string) {
	if e.audit == nil {
		return
	}
	actor := request.Actor
	if actor == "" {
		actor = "system"
	}
	_ = e.audit.RecordAudit(ctx, AuditRecord{
		Actor:       actor,
		Action:      action,
		ObjectType:  "capability",
		ObjectID:    request.CapabilityID,
		ExecutionID: executionID,
		Detail:      fmt.Sprintf("module=%s action=%s %s", moduleID, request.ActionID, detail),
		At:          time.Now().UTC(),
	})
}

func firstArtifact(artifacts []string) string {
	if len(artifacts) == 0 {
		return ""
	}
	return artifacts[0]
}

func (e *Engine) persist(ctx context.Context, execution *Execution) {
	if e.repo == nil {
		return
	}
	_ = e.repo.SaveExecution(ctx, execution)
}

func (e *Engine) publishAction(execution *Execution, stage *Stage, task *Task, action *Action, message string) {
	e.Publish(Event{
		ExecutionID: execution.ID,
		StageID:     stage.ID,
		TaskID:      task.ID,
		ActionID:    action.ID,
		NodeType:    "action",
		Status:      action.Status,
		Progress:    action.Progress,
		Message:     message,
	})
}
