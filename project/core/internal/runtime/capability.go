package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/internal/logging"
)

// AuditRecord is the runtime-side audit shape; the store adapts it to audit_log.
type AuditRecord struct {
	Actor, Action, ObjectType, ObjectID, ExecutionID, Detail string
	At                                                       time.Time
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
	ExecutionID  string
	TraceID      string
	ParentSpanID string
	ActionID     string
	ModuleID     string
	CapabilityID string
	Input        json.RawMessage
	Timeout      time.Duration
	Attempt      int
	MaxAttempts  int
	Actor        string
	// Handler optionally supplies a direct handler (for core functions); otherwise HandlerLookup is used.
	Handler capapi.Handler
}

func findAction(execution *Execution, actionID string) (*Stage, *Task, *Action, error) {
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

func combineStatuses(values []Status) Status {
	if len(values) == 0 {
		return StatusPending
	}
	active, success, failed, timeout, cancelled, partials, skipped := false, 0, 0, 0, 0, 0, 0
	for _, value := range values {
		switch value {
		case StatusRunning, StatusRetrying, StatusWaitingConfirmation:
			active = true
		case StatusSuccess:
			success++
		case StatusSkipped:
			skipped++
		case StatusPartial:
			partials++
		case StatusTimeout:
			timeout++
		case StatusCancelled:
			cancelled++
		case StatusFailed:
			failed++
		default:
			active = true
		}
	}
	if active {
		for _, value := range values {
			if value == StatusRunning || value == StatusRetrying {
				return StatusRunning
			}
		}
		return StatusPending
	}
	total := len(values)
	if success == total {
		return StatusSuccess
	}
	if partials > 0 || success > 0 {
		return StatusPartial
	}
	if failed > 0 {
		return StatusFailed
	}
	if cancelled > 0 {
		return StatusCancelled
	}
	if timeout > 0 {
		return StatusTimeout
	}
	if skipped > 0 {
		return StatusSkipped
	}
	return StatusFailed
}

func sumProgress(actions []*Action) int {
	if len(actions) == 0 {
		return 0
	}
	total := 0
	for _, action := range actions {
		if action.Status.Terminal() {
			total += 100
		} else {
			total += action.Progress
		}
	}
	return total / len(actions)
}

func summarizeTask(task *Task, now time.Time) bool {
	if len(task.Actions) == 0 {
		return false
	}
	statuses := make([]Status, 0, len(task.Actions))
	for _, action := range task.Actions {
		statuses = append(statuses, action.Status)
	}
	task.Status = combineStatuses(statuses)
	task.Progress = sumProgress(task.Actions)
	if task.Status.Terminal() {
		task.Progress = 100
		task.FinishedAt = &now
		if task.StartedAt == nil {
			task.StartedAt = &now
		}
	} else {
		task.FinishedAt = nil
	}
	if len(task.Actions) == 1 {
		one := task.Actions[0]
		task.OutputSummary, task.OutputRef, task.ErrorCode, task.ErrorMessage = one.OutputSummary, one.OutputRef, one.ErrorCode, one.ErrorMessage
		return task.Status.Terminal()
	}
	for _, action := range task.Actions {
		if task.OutputRef == "" && action.OutputRef != "" {
			task.OutputRef = action.OutputRef
		}
		if task.ErrorMessage == "" && action.ErrorMessage != "" {
			task.ErrorMessage = action.ErrorMessage
			task.ErrorCode = action.ErrorCode
		}
	}
	if task.Status == StatusSuccess {
		task.OutputSummary = "全部动作成功"
	} else if task.Status.Terminal() {
		task.OutputSummary = fmt.Sprintf("部分或全部动作未成功: %s", task.Status)
	}
	return task.Status.Terminal()
}

func summarizeStage(stage *Stage, now time.Time) bool {
	if len(stage.Tasks) == 0 {
		return false
	}
	statuses := make([]Status, 0, len(stage.Tasks))
	progress := 0
	for _, task := range stage.Tasks {
		summarizeTask(task, now)
		statuses = append(statuses, task.Status)
		progress += task.Progress
	}
	stage.Status = combineStatuses(statuses)
	stage.Progress = progress / len(stage.Tasks)
	if stage.Status.Terminal() {
		stage.Progress = 100
		stage.FinishedAt = &now
		if stage.StartedAt == nil {
			stage.StartedAt = &now
		}
	} else {
		stage.FinishedAt = nil
	}
	if len(stage.Tasks) == 1 {
		one := stage.Tasks[0]
		stage.OutputSummary, stage.OutputRef, stage.ErrorCode, stage.ErrorMessage = one.OutputSummary, one.OutputRef, one.ErrorCode, one.ErrorMessage
		return stage.Status.Terminal()
	}
	for _, task := range stage.Tasks {
		if stage.OutputRef == "" && task.OutputRef != "" {
			stage.OutputRef = task.OutputRef
		}
		if stage.ErrorMessage == "" && task.ErrorMessage != "" {
			stage.ErrorMessage = task.ErrorMessage
			stage.ErrorCode = task.ErrorCode
		}
	}
	if stage.Status == StatusSuccess {
		stage.OutputSummary = "全部任务成功"
	} else if stage.Status.Terminal() {
		stage.OutputSummary = fmt.Sprintf("部分或全部任务未成功: %s", stage.Status)
	}
	return stage.Status.Terminal()
}

func aggregateExecution(execution *Execution, now time.Time) {
	if execution.Status == StatusCancelled {
		return
	}
	allActions := make([]*Action, 0)
	stageStatuses := make([]Status, 0, len(execution.Stages))
	progress := 0
	for _, stage := range execution.Stages {
		summarizeStage(stage, now)
		stageStatuses = append(stageStatuses, stage.Status)
		progress += stage.Progress
		for _, task := range stage.Tasks {
			allActions = append(allActions, task.Actions...)
		}
	}
	execution.Status = combineStatuses(stageStatuses)
	if len(execution.Stages) > 0 {
		execution.Progress = progress / len(execution.Stages)
	}
	if len(allActions) == 0 {
		return
	}
	if execution.Status.Terminal() {
		execution.Progress = 100
		execution.FinishedAt = &now
		if execution.StartedAt == nil {
			execution.StartedAt = &now
		}
	} else {
		execution.FinishedAt = nil
	}
	successes := 0
	firstError, firstRef, firstSummary := "", "", ""
	for _, action := range allActions {
		if action.Status == StatusSuccess {
			successes++
		}
		if firstError == "" && action.ErrorMessage != "" {
			firstError = action.ErrorMessage
			execution.ErrorCode = action.ErrorCode
		}
		if firstRef == "" {
			firstRef = action.OutputRef
		}
		if firstSummary == "" {
			firstSummary = action.OutputSummary
		}
	}
	execution.ErrorMessage = firstError
	execution.OutputRef = firstRef
	if len(allActions) == 1 {
		execution.OutputSummary = firstSummary
	} else {
		execution.OutputSummary = fmt.Sprintf("%d/%d actions succeeded", successes, len(allActions))
	}
}

func (e *Engine) persistExecution(ctx context.Context, execution *Execution) {
	if e.repo == nil {
		return
	}
	_ = e.repo.SaveExecution(ctx, cloneExecution(execution))
}

func (e *Engine) runAction(ctx context.Context, request ActionRequest) (capapi.Result, error) {
	handler := request.Handler
	if handler == nil {
		e.mu.RLock()
		lookup := e.handlers
		e.mu.RUnlock()
		if lookup == nil {
			return capapi.Result{}, fmt.Errorf("no capability registry configured")
		}
		found, ok := lookup.Lookup(request.CapabilityID)
		if !ok {
			return capapi.Result{}, fmt.Errorf("capability %s not found", request.CapabilityID)
		}
		handler = found
	}
	moduleID := request.ModuleID
	if moduleID == "" {
		moduleID = capabilityModule(request.CapabilityID)
	}
	now := time.Now().UTC()
	e.stateMu.Lock()
	execution, ok := e.rawExecution(ctx, request.ExecutionID)
	if !ok {
		e.stateMu.Unlock()
		return capapi.Result{}, fmt.Errorf("execution %s not found", request.ExecutionID)
	}
	projectID := execution.ProjectID
	stage, task, action, err := findAction(execution, request.ActionID)
	if err != nil {
		e.stateMu.Unlock()
		return capapi.Result{}, err
	}
	if action.Status.Terminal() {
		e.stateMu.Unlock()
		return capapi.Result{}, fmt.Errorf("action %s is already finished", request.ActionID)
	}
	actionCtx, actionCancel := context.WithCancel(ctx)
	e.runMu.Lock()
	if e.cancels == nil {
		e.cancels = map[string]map[string]context.CancelFunc{}
	}
	if e.cancels[execution.ID] == nil {
		e.cancels[execution.ID] = map[string]context.CancelFunc{}
	}
	e.cancels[execution.ID][action.ID] = actionCancel
	e.runMu.Unlock()
	defer e.unregisterCancel(execution.ID, action.ID)
	defer actionCancel()
	if stage.StartedAt == nil {
		stage.StartedAt = &now
	}
	if task.StartedAt == nil {
		task.StartedAt = &now
	}
	action.Status, action.StartedAt = StatusRunning, &now
	if execution.StartedAt == nil {
		execution.StartedAt = &now
	}
	task.Status, stage.Status, execution.Status = StatusRunning, StatusRunning, StatusRunning
	action.HeartbeatAt, task.HeartbeatAt, stage.HeartbeatAt, execution.HeartbeatAt = &now, &now, &now, &now
	e.persistExecution(ctx, execution)
	e.stateMu.Unlock()
	if projectID != "" {
		e.beginVerificationInvocation(execution.ID, action.ID, projectID, moduleID, request.CapabilityID, now)
	}
	e.recordAudit(ctx, execution.ID, request, moduleID, "capability.started", "action started")
	e.publishAction(execution.ID, stage.ID, task.ID, action.ID, StatusRunning, action.Progress, "action started")

	tracker := &secretTracker{}
	completed := make(chan struct{})
	republish := func(percent int, message string) {
		select {
		case <-completed:
			return
		default:
		}
		message = tracker.redact(message)
		heartbeat := time.Now().UTC()
		e.stateMu.Lock()
		s, t, a, findErr := findAction(execution, request.ActionID)
		if findErr == nil && !a.Status.Terminal() {
			a.Progress = percent
			a.HeartbeatAt, t.HeartbeatAt, s.HeartbeatAt, execution.HeartbeatAt = &heartbeat, &heartbeat, &heartbeat, &heartbeat
			aggregateExecution(execution, heartbeat)
			e.persistExecution(ctx, execution)
		}
		e.stateMu.Unlock()
		if findErr == nil {
			select {
			case <-completed:
				return
			default:
			}
			e.publishAction(execution.ID, s.ID, t.ID, a.ID, a.Status, percent, message)
		}
	}

	e.mu.RLock()
	recorder := e.secrets
	credentialResolver := e.credentials
	verificationRecorder := e.verification
	e.mu.RUnlock()
	var secretSink capapi.SecretSink
	if recorder != nil && projectID != "" {
		secretSink = runtimeSecretSink{recorder: recorder, projectID: projectID, moduleID: moduleID, capabilityID: request.CapabilityID, tracker: tracker}
	}
	var credentials capapi.CredentialResolver
	if credentialResolver != nil && projectID != "" {
		credentials = runtimeCredentialResolver{resolver: credentialResolver, projectID: projectID, tracker: tracker}
	}
	var verification capapi.VerificationSink
	if verificationRecorder != nil && projectID != "" {
		verification = runtimeVerificationSink{recorder: verificationRecorder, projectID: projectID, moduleID: moduleID, capabilityID: request.CapabilityID, executionID: execution.ID, actionID: action.ID}
	}
	handlerCtx := actionCtx
	var timeoutCancel context.CancelFunc
	if request.Timeout > 0 {
		handlerCtx, timeoutCancel = context.WithTimeout(actionCtx, request.Timeout)
		defer timeoutCancel()
	}
	type handlerOutcome struct {
		result capapi.Result
		err    error
	}
	outcomes := make(chan handlerOutcome, 1)
	go func() {
		result, err := handler.Handle(handlerCtx, capapi.Request{
			ExecutionID: execution.ID, StageID: stage.ID, TaskID: task.ID, ActionID: action.ID,
			ModuleID: moduleID, CapabilityID: request.CapabilityID, Input: request.Input, Timeout: request.Timeout,
			Attempt: request.Attempt, MaxAttempts: request.MaxAttempts, Progress: republish, Secrets: secretSink, Credentials: credentials, Verification: verification,
		})
		select {
		case outcomes <- handlerOutcome{result: result, err: err}:
		case <-completed:
		}
	}()
	var result capapi.Result
	var runErr error
	select {
	case outcome := <-outcomes:
		result, runErr = outcome.result, outcome.err
	case <-handlerCtx.Done():
		runErr = handlerCtx.Err()
	}
	close(completed)
	if handlerCtx.Err() != nil {
		runErr = handlerCtx.Err()
	}
	if runErr != nil {
		redacted := tracker.redact(runErr.Error())
		if redacted != runErr.Error() {
			runErr = &redactedError{message: redacted, cause: runErr}
		}
	}
	result.Summary = tracker.redact(result.Summary)
	result.Output = tracker.redactValue(result.Output)
	finished := time.Now().UTC()
	e.stateMu.Lock()
	s, t, a, findErr := findAction(execution, request.ActionID)
	cancelled := findErr == nil && a.Status == StatusCancelled
	if findErr == nil && !cancelled {
		a.FinishedAt, a.HeartbeatAt = &finished, &finished
		t.HeartbeatAt, s.HeartbeatAt, execution.HeartbeatAt = &finished, &finished, &finished
		if runErr != nil {
			status := StatusFailed
			if errors.Is(runErr, context.DeadlineExceeded) {
				status = StatusTimeout
			} else if errors.Is(runErr, context.Canceled) {
				status = StatusCancelled
			}
			a.Status, a.Progress, a.ErrorMessage = status, 100, runErr.Error()
			t.ErrorMessage, s.ErrorMessage = runErr.Error(), runErr.Error()
		} else {
			a.Status, a.Progress, a.OutputSummary, a.OutputRef = StatusSuccess, 100, result.Summary, firstArtifact(result.Artifacts)
		}
		aggregateExecution(execution, finished)
		e.persistExecution(ctx, execution)
	}
	verificationStatus := StatusFailed
	if findErr == nil {
		verificationStatus = a.Status
	}
	var snapshot *Execution
	if findErr == nil {
		snapshot = cloneExecution(execution)
	}
	e.stateMu.Unlock()
	if projectID != "" {
		e.finishVerificationInvocation(execution.ID, request.ActionID, verificationStatus, finished)
	}
	if findErr == nil && !cancelled {
		e.publishAction(execution.ID, s.ID, t.ID, a.ID, a.Status, a.Progress, "action finished")
	}
	auditAction := "capability.succeeded"
	if cancelled {
		auditAction = "capability.cancelled"
	} else if runErr != nil {
		auditAction = "capability.failed"
	}
	e.recordAudit(ctx, execution.ID, request, moduleID, auditAction, auditDetail(result, runErr))
	if snapshot != nil {
		logStage, logTask, logAction, logErr := findAction(snapshot, request.ActionID)
		if logErr == nil {
			e.logExecution(ctx, snapshot, logStage, logTask, logAction, moduleID, request, result, runErr, finished.Sub(logAction.StartedAtOrZero()))
		}
	}
	return result, runErr
}

func (e *Engine) registerCancel(executionID, actionID string, cancel context.CancelFunc) {
	e.runMu.Lock()
	defer e.runMu.Unlock()
	if e.cancels == nil {
		e.cancels = make(map[string]map[string]context.CancelFunc)
	}
	if e.cancels[executionID] == nil {
		e.cancels[executionID] = make(map[string]context.CancelFunc)
	}
	e.cancels[executionID][actionID] = cancel
}

func (e *Engine) unregisterCancel(executionID, actionID string) {
	e.runMu.Lock()
	defer e.runMu.Unlock()
	if actions := e.cancels[executionID]; actions != nil {
		delete(actions, actionID)
		if len(actions) == 0 {
			delete(e.cancels, executionID)
		}
	}
}

// CancelExecution cancels active handlers and settles pending/running actions.
func (e *Engine) CancelExecution(ctx context.Context, executionID string) (*Execution, error) {
	e.stateMu.Lock()
	execution, ok := e.rawExecution(ctx, executionID)
	if !ok {
		e.stateMu.Unlock()
		return nil, fmt.Errorf("execution %s not found", executionID)
	}
	if execution.Status.Terminal() {
		snapshot := cloneExecution(execution)
		e.stateMu.Unlock()
		return snapshot, nil
	}
	now := time.Now().UTC()
	for _, stage := range execution.Stages {
		for _, task := range stage.Tasks {
			for _, action := range task.Actions {
				if action.Status.Terminal() {
					continue
				}
				action.Status, action.Progress, action.ErrorMessage = StatusCancelled, 100, "execution cancelled"
				action.FinishedAt, action.HeartbeatAt = &now, &now
				task.ErrorMessage = action.ErrorMessage
			}
		}
	}
	aggregateExecution(execution, now)
	execution.Status, execution.Progress = StatusCancelled, 100
	execution.ErrorMessage = "execution cancelled"
	execution.FinishedAt, execution.HeartbeatAt = &now, &now
	e.persistExecution(ctx, execution)
	snapshot := cloneExecution(execution)
	e.stateMu.Unlock()

	e.runMu.Lock()
	for _, cancel := range e.cancels[executionID] {
		cancel()
	}
	delete(e.cancels, executionID)
	e.runMu.Unlock()
	e.Publish(Event{ExecutionID: executionID, NodeType: "execution", Status: StatusCancelled, Progress: 100, Message: "execution cancelled", At: now})
	return snapshot, nil
}

type runtimeSecretSink struct {
	recorder                          SecretRecorder
	projectID, moduleID, capabilityID string
	tracker                           *secretTracker
}

type runtimeCredentialResolver struct {
	resolver  CredentialResolver
	projectID string
	tracker   *secretTracker
}

type runtimeVerificationSink struct {
	recorder                          VerificationRecorder
	projectID, moduleID, capabilityID string
	executionID, actionID             string
}

func (s runtimeVerificationSink) RecordVerification(ctx context.Context, outcome capapi.VerificationOutcome) error {
	if s.recorder == nil {
		return errors.New("verification recorder is not configured")
	}
	return s.recorder.RecordCredentialVerification(ctx, s.projectID, s.moduleID, s.capabilityID, s.executionID, s.actionID, time.Now().UTC(), outcome)
}

func (r runtimeCredentialResolver) Resolve(ctx context.Context, credentialID string) (capapi.CredentialMaterial, error) {
	material, err := r.resolver.ResolveCredential(ctx, r.projectID, credentialID)
	if r.tracker != nil {
		r.tracker.addFields(material.Fields, material.SecretFields)
	}
	return material, err
}

func (s runtimeSecretSink) RecordDiscovered(ctx context.Context, value capapi.DiscoveredCredential) (string, error) {
	if s.tracker != nil {
		s.tracker.addFields(value.Fields, s.recorder.SecretFieldNames(value.TypeID))
	}
	return s.recorder.RecordDiscoveredSecret(ctx, s.projectID, s.moduleID, s.capabilityID, value)
}

type secretTracker struct {
	mu     sync.Mutex
	values []string
}

type redactedError struct {
	message string
	cause   error
}

func (e *redactedError) Error() string { return e.message }
func (e *redactedError) Unwrap() error { return e.cause }

func sensitiveFieldName(name string) bool {
	name = strings.ToLower(name)
	for _, marker := range []string{"password", "passwd", "secret", "token", "private_key", "access_key", "api_key", "credential", "authorization", "cookie"} {
		if strings.Contains(name, marker) {
			return true
		}
	}
	return false
}

func (t *secretTracker) add(value string) {
	if value == "" {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, existing := range t.values {
		if existing == value {
			return
		}
	}
	t.values = append(t.values, value)
}

func (t *secretTracker) addFields(fields map[string]string, declared []string) {
	for _, name := range declared {
		if value, ok := fields[name]; ok {
			t.add(value)
		}
	}
	for name, value := range fields {
		if sensitiveFieldName(name) {
			t.add(value)
		}
	}
}

func (t *secretTracker) redactValue(value any) any {
	if t == nil {
		return value
	}
	switch typed := value.(type) {
	case string:
		return t.redact(typed)
	case json.RawMessage:
		return json.RawMessage(t.redact(string(typed)))
	case []byte:
		return []byte(t.redact(string(typed)))
	case map[string]any:
		out := make(map[string]any, len(typed))
		for key, item := range typed {
			out[key] = t.redactValue(item)
		}
		return out
	case map[string]string:
		out := make(map[string]string, len(typed))
		for key, item := range typed {
			out[key] = t.redact(item)
		}
		return out
	case []any:
		out := make([]any, len(typed))
		for index, item := range typed {
			out[index] = t.redactValue(item)
		}
		return out
	case []string:
		out := make([]string, len(typed))
		for index, item := range typed {
			out[index] = t.redact(item)
		}
		return out
	case nil, bool, int, int64, float64, json.Number:
		return value
	default:
		raw, err := json.Marshal(value)
		if err != nil {
			return value
		}
		var decoded any
		if json.Unmarshal(raw, &decoded) != nil {
			return value
		}
		return t.redactValue(decoded)
	}
}

func (t *secretTracker) redact(message string) string {
	if t == nil {
		return message
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, value := range t.values {
		message = strings.ReplaceAll(message, value, "[redacted]")
	}
	return message
}

func (a *Action) StartedAtOrZero() time.Time {
	if a == nil || a.StartedAt == nil {
		return time.Time{}
	}
	return *a.StartedAt
}

func (e *Engine) logExecution(ctx context.Context, execution *Execution, stage *Stage, task *Task, action *Action, moduleID string, request ActionRequest, result capapi.Result, runErr error, duration time.Duration) {
	e.mu.RLock()
	logger := e.logger
	e.mu.RUnlock()
	if logger == nil {
		return
	}
	level, errorCode, errorMessage := logging.LevelInfo, "", ""
	if runErr != nil {
		level, errorCode, errorMessage = logging.LevelError, "capability_failed", runErr.Error()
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
	common := logging.Envelope{Level: level, Kind: logging.KindExecution, TraceID: traceID, Module: moduleID, Capability: request.CapabilityID, ExecutionID: execution.ID, StageID: stage.ID, TaskID: task.ID, ActionID: action.ID, Actor: actor, ErrorCode: errorCode, ErrorMessage: errorMessage, Attrs: map[string]any{"status": string(action.Status), "attempt": request.Attempt}}
	root := common
	root.SpanID, root.ParentSpanID, root.Message, root.DurationMS = execution.ID, request.ParentSpanID, "execution", ms
	stageEntry := common
	stageEntry.SpanID, stageEntry.ParentSpanID, stageEntry.Message, stageEntry.DurationMS = stage.ID, execution.ID, "stage "+stage.Name, ms
	taskEntry := common
	taskEntry.SpanID, taskEntry.ParentSpanID, taskEntry.Message, taskEntry.DurationMS = task.ID, stage.ID, "task "+task.Name, ms
	actionEntry := common
	actionEntry.SpanID, actionEntry.ParentSpanID, actionEntry.Message, actionEntry.DurationMS = action.ID, task.ID, "action "+action.Name, ms
	actionEntry.Attrs["summary"] = result.Summary
	for _, entry := range []logging.Envelope{root, stageEntry, taskEntry, actionEntry} {
		logger.Log(ctx, entry)
	}
}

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
	e.mu.RLock()
	sink := e.audit
	e.mu.RUnlock()
	if sink == nil {
		return
	}
	actor := request.Actor
	if actor == "" {
		actor = "system"
	}
	_ = sink.RecordAudit(ctx, AuditRecord{Actor: actor, Action: action, ObjectType: "capability", ObjectID: request.CapabilityID, ExecutionID: executionID, Detail: fmt.Sprintf("module=%s action=%s %s", moduleID, request.ActionID, detail), At: time.Now().UTC()})
}

func firstArtifact(artifacts []string) string {
	if len(artifacts) == 0 {
		return ""
	}
	return artifacts[0]
}

func (e *Engine) publishAction(executionID, stageID, taskID, actionID string, status Status, progress int, message string) {
	e.Publish(Event{ExecutionID: executionID, StageID: stageID, TaskID: taskID, ActionID: actionID, NodeType: "action", Status: status, Progress: progress, Message: message})
}

// SettleAction marks an action that never started (for example a dependent of a
// failed step) as a terminal skipped/failed item and re-aggregates the root.
func (e *Engine) SettleAction(ctx context.Context, executionID, actionID string, status Status, message string) error {
	e.stateMu.Lock()
	execution, ok := e.rawExecution(ctx, executionID)
	if !ok {
		e.stateMu.Unlock()
		return fmt.Errorf("execution %s not found", executionID)
	}
	_, task, action, err := findAction(execution, actionID)
	if err != nil {
		e.stateMu.Unlock()
		return err
	}
	if action.Status.Terminal() {
		e.stateMu.Unlock()
		return nil
	}
	now := time.Now().UTC()
	action.Status, action.Progress, action.ErrorMessage, action.FinishedAt, action.HeartbeatAt = status, 100, message, &now, &now
	task.ErrorMessage = message
	aggregateExecution(execution, now)
	e.persistExecution(ctx, execution)
	e.stateMu.Unlock()
	e.Publish(Event{ExecutionID: executionID, TaskID: task.ID, ActionID: action.ID, NodeType: "action", Status: status, Progress: 100, Message: message})
	return nil
}
