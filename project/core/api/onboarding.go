package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	accessapi "ops-platform/platform/core/api/access"
	apierrors "ops-platform/platform/core/api/errors"
	"ops-platform/platform/core/internal/runtime"
)

type OnboardingTask struct {
	Key                  string `json:"key"`
	CollectorID          string `json:"collector_id"`
	CollectorTitle       string `json:"collector_title"`
	FunctionID           string `json:"function_id"`
	CapabilityID         string `json:"capability_id"`
	ModuleID             string `json:"module_id"`
	RangeID              string `json:"range_id"`
	RangeCategory        string `json:"range_category"`
	Target               string `json:"target"`
	CredentialID         string `json:"credential_id"`
	CredentialName       string `json:"credential_name"`
	CredentialTypeID     string `json:"credential_type_id"`
	LockTarget           bool   `json:"lock_target"`
	RequiresConfirmation bool   `json:"requires_confirmation"`
}

type OnboardingPlan struct {
	ProjectID   string           `json:"project_id"`
	GeneratedAt time.Time        `json:"generated_at"`
	Tasks       []OnboardingTask `json:"tasks"`
	Warnings    []string         `json:"warnings"`
}

func (s *Server) buildOnboardingPlan(ctx context.Context, projectID string) (OnboardingPlan, error) {
	if s.Access == nil {
		return OnboardingPlan{}, errors.New("access configuration is not configured")
	}
	config, err := s.loadAccessConfig(ctx, projectID)
	if err != nil {
		return OnboardingPlan{}, err
	}
	plan := OnboardingPlan{ProjectID: projectID, GeneratedAt: time.Now().UTC(), Tasks: []OnboardingTask{}, Warnings: []string{}}
	warned := map[string]bool{}
	warn := func(message string) {
		if !warned[message] {
			warned[message] = true
			plan.Warnings = append(plan.Warnings, message)
		}
	}
	for _, collector := range config.Collectors {
		if !collector.Automatic {
			continue
		}
		if len(collector.RangeTypes) == 0 {
			warn("采集器 " + collector.ID + " 未声明适用网段")
			continue
		}
		function, ok := s.Registry.Functions[collector.FunctionID]
		if !ok || !s.moduleAvailable(function.ModuleID) || function.Handler.Type != "capability" {
			warn("采集器 " + collector.ID + " 的能力未启用")
			continue
		}
		rangeTypes := stringSet(collector.RangeTypes)
		credentialTypes := stringSet(collector.CredentialTypes)
		for _, networkRange := range config.Ranges {
			if !rangeTypes[networkRange.Category] {
				continue
			}
			matched := make([]accessapi.CredentialView, 0)
			for _, credential := range config.Credentials {
				if !credential.Reusable || !credential.Validated {
					continue
				}
				if len(credentialTypes) > 0 && !credentialTypes[credential.TypeID] {
					continue
				}
				if containsString(credential.RangeIDs, networkRange.ID) {
					matched = append(matched, credential)
				}
			}
			if len(matched) == 0 {
				warn(fmt.Sprintf("范围 %s（%s）没有可用于 %s 的凭据", networkRange.CIDR, networkRange.Category, collector.Title))
				continue
			}
			sort.Slice(matched, func(i, j int) bool { return matched[i].Name < matched[j].Name })
			for _, credential := range matched {
				key := fmt.Sprintf("%s|%s|%s|%d", collector.ID, networkRange.ID, credential.ID, credential.MaterialRevision)
				plan.Tasks = append(plan.Tasks, OnboardingTask{
					Key: key, CollectorID: collector.ID, CollectorTitle: collector.Title, FunctionID: collector.FunctionID, CapabilityID: function.Handler.ID, ModuleID: function.ModuleID,
					RangeID: networkRange.ID, RangeCategory: networkRange.Category, Target: networkRange.CIDR,
					CredentialID: credential.ID, CredentialName: credential.Name, CredentialTypeID: credential.TypeID,
					LockTarget:           function.SideEffect == "write" || collector.Exclusive,
					RequiresConfirmation: function.SideEffect == "write" || function.SideEffect == "destructive" || collector.Confirm || collector.Exclusive,
				})
			}
		}
	}
	return plan, nil
}

func stringSet(values []string) map[string]bool {
	out := make(map[string]bool, len(values))
	for _, value := range values {
		out[value] = true
	}
	return out
}

func containsString(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func planNeedsConfirmation(plan OnboardingPlan) bool {
	for _, task := range plan.Tasks {
		if task.RequiresConfirmation {
			return true
		}
	}
	return false
}

func (s *Server) getOnboardingPlan(w http.ResponseWriter, r *http.Request) {
	projectID, ok := s.validateProjectContext(w, r.Context(), r.PathValue("id"))
	if !ok {
		return
	}
	plan, err := s.buildOnboardingPlan(r.Context(), projectID)
	if err != nil {
		s.writeAccessError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, plan)
}

type startOnboardingRunRequest struct {
	PreviousExecutionID string `json:"previous_execution_id"`
	Confirm             bool   `json:"confirm"`
}

func (s *Server) startOnboardingRun(w http.ResponseWriter, r *http.Request) {
	projectID, ok := s.validateProjectContext(w, r.Context(), r.PathValue("id"))
	if !ok {
		return
	}
	var request startOnboardingRunRequest
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil && !errors.Is(err, io.EOF) {
			writeError(w, apierrors.InvalidBody, "invalid JSON body")
			return
		}
	}
	plan, err := s.buildOnboardingPlan(r.Context(), projectID)
	if err != nil {
		s.writeAccessError(w, err)
		return
	}
	if previousID := strings.TrimSpace(request.PreviousExecutionID); previousID != "" {
		plan, err = s.filterCompletedTasks(r.Context(), projectID, previousID, plan)
		if err != nil {
			s.writeAccessError(w, err)
			return
		}
	}
	if len(plan.Tasks) == 0 {
		writeError(w, apierrors.InvalidBody, "no automatic onboarding tasks matched the configured ranges and credentials")
		return
	}
	if planNeedsConfirmation(plan) && !request.Confirm {
		writeError(w, apierrors.InvalidBody, "onboarding plan contains exclusive/high-risk tasks; confirm is required")
		return
	}
	operator, _ := IdentityFromContext(r.Context())
	root, _, err := s.launchOnboardingPlan(r.Context(), projectID, plan, operator, traceIDFromContext(r.Context()), spanIDFromContext(r.Context()))
	if err != nil {
		s.writeAccessError(w, err)
		return
	}
	w.Header().Set("X-Execution-Id", root.ID)
	writeJSON(w, http.StatusAccepted, root)
}

func (s *Server) retryOnboardingRun(w http.ResponseWriter, r *http.Request) {
	projectID, ok := s.validateProjectContext(w, r.Context(), r.PathValue("id"))
	if !ok {
		return
	}
	if s.Access == nil {
		writeError(w, apierrors.Internal, "access configuration is not configured")
		return
	}
	runID := strings.TrimSpace(r.PathValue("run_id"))
	var request startOnboardingRunRequest
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil && !errors.Is(err, io.EOF) {
			writeError(w, apierrors.InvalidBody, "invalid JSON body")
			return
		}
	}
	previous, found := s.Engine.GetExecution(r.Context(), runID)
	if !found || previous.ProjectID != projectID || previous.Type != "onboarding" {
		writeError(w, apierrors.ExecutionNotFound, "onboarding run not found")
		return
	}
	payload, err := s.Access.GetOnboardingPlan(r.Context(), runID, projectID)
	if err != nil {
		s.writeAccessError(w, err)
		return
	}
	var previousPlan OnboardingPlan
	if err := json.Unmarshal(payload, &previousPlan); err != nil {
		writeError(w, apierrors.Internal, "stored onboarding plan is malformed")
		return
	}
	remaining, err := tasksNotSucceeded(previousPlan, previous)
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	if len(remaining) == 0 {
		writeError(w, apierrors.InvalidBody, "no failed onboarding tasks to retry")
		return
	}
	next := OnboardingPlan{ProjectID: projectID, GeneratedAt: time.Now().UTC(), Tasks: remaining, Warnings: []string{}}
	if planNeedsConfirmation(next) && !request.Confirm {
		writeError(w, apierrors.InvalidBody, "onboarding retry contains exclusive/high-risk tasks; confirm is required")
		return
	}
	operator, _ := IdentityFromContext(r.Context())
	root, _, err := s.launchOnboardingPlan(r.Context(), projectID, next, operator, traceIDFromContext(r.Context()), spanIDFromContext(r.Context()))
	if err != nil {
		s.writeAccessError(w, err)
		return
	}
	w.Header().Set("X-Execution-Id", root.ID)
	writeJSON(w, http.StatusAccepted, root)
}

func (s *Server) filterCompletedTasks(ctx context.Context, projectID, previousID string, plan OnboardingPlan) (OnboardingPlan, error) {
	previous, found := s.Engine.GetExecution(ctx, previousID)
	if !found || previous.ProjectID != projectID || previous.Type != "onboarding" {
		return OnboardingPlan{}, errors.New("previous onboarding run not found")
	}
	payload, err := s.Access.GetOnboardingPlan(ctx, previousID, projectID)
	if err != nil {
		return OnboardingPlan{}, err
	}
	var previousPlan OnboardingPlan
	if err := json.Unmarshal(payload, &previousPlan); err != nil {
		return OnboardingPlan{}, errors.New("stored onboarding plan is malformed")
	}
	completed, err := succeededTaskKeys(previousPlan, previous)
	if err != nil {
		return OnboardingPlan{}, err
	}
	plan.Tasks = filterTasks(plan.Tasks, func(task OnboardingTask) bool { return !completed[task.Key] })
	return plan, nil
}

func (s *Server) launchOnboardingPlan(ctx context.Context, projectID string, plan OnboardingPlan, operator, traceID, parentSpanID string) (*runtime.Execution, []onboardingRunItem, error) {
	groups, order := groupOnboardingTasks(plan.Tasks)
	stages := make([]runtime.PlannedStage, 0, len(order))
	for _, collectorID := range order {
		tasks := groups[collectorID]
		stage := runtime.PlannedStage{Name: tasks[0].CollectorTitle}
		for _, task := range tasks {
			stage.Tasks = append(stage.Tasks, runtime.PlannedTask{Name: task.CollectorTitle + " · " + task.Target, CapabilityID: task.CapabilityID, TargetObject: task.Target})
		}
		stages = append(stages, stage)
	}
	root, err := s.Engine.CreatePlannedExecution(ctx, runtime.CreateOptions{Type: "onboarding", Title: "项目接入运行", Operator: operator, ProjectID: projectID}, stages)
	if err != nil {
		return nil, nil, err
	}
	items := make([]onboardingRunItem, 0, len(plan.Tasks))
	flatIndex := 0
	for stageIndex, collectorID := range order {
		for taskIndex, task := range groups[collectorID] {
			action := root.Stages[stageIndex].Tasks[taskIndex].Actions[0]
			items = append(items, onboardingRunItem{Task: task, ActionID: action.ID})
			flatIndex++
		}
	}
	if flatIndex != len(plan.Tasks) {
		return nil, nil, errors.New("onboarding plan expansion mismatch")
	}
	payload, err := json.Marshal(plan)
	if err != nil {
		return nil, nil, err
	}
	if err := s.Access.SaveOnboardingPlan(ctx, root.ID, projectID, payload); err != nil {
		for _, item := range items {
			_ = s.Engine.SettleAction(context.Background(), root.ID, item.ActionID, runtime.StatusFailed, "无法保存接入计划")
		}
		return nil, nil, err
	}
	go s.executeOnboardingRun(context.Background(), root.ID, projectID, items, operator, traceID, parentSpanID)
	return root, items, nil
}

type onboardingRunItem struct {
	Task     OnboardingTask
	ActionID string
}

func groupOnboardingTasks(tasks []OnboardingTask) (map[string][]OnboardingTask, []string) {
	groups := map[string][]OnboardingTask{}
	order := []string{}
	for _, task := range tasks {
		if _, ok := groups[task.CollectorID]; !ok {
			order = append(order, task.CollectorID)
		}
		groups[task.CollectorID] = append(groups[task.CollectorID], task)
	}
	return groups, order
}

func (s *Server) executeOnboardingRun(ctx context.Context, rootID, projectID string, items []onboardingRunItem, operator, traceID, parentSpanID string) {
	var wg sync.WaitGroup
	for _, item := range items {
		item := item
		wg.Add(1)
		go func() {
			defer wg.Done()
			release, slotErr := s.acquireRunSlot(ctx)
			if slotErr != nil {
				_ = s.Engine.SettleAction(context.Background(), rootID, item.ActionID, runtime.StatusCancelled, "run cancelled while queued")
				return
			}
			defer release()
			if item.Task.LockTarget {
				unlock := s.lockTarget(projectID, item.Task.Target)
				defer unlock()
			}
			input, _ := json.Marshal(map[string]any{
				"project_id": projectID, "target": item.Task.Target, "target_category": item.Task.RangeCategory,
				"range_id": item.Task.RangeID, "credential_id": item.Task.CredentialID, "collector_id": item.Task.CollectorID,
			})
			_ = s.Engine.RunAction(ctx, runtime.ActionRequest{
				ExecutionID: rootID, ActionID: item.ActionID, TraceID: traceID, ParentSpanID: parentSpanID,
				ModuleID: item.Task.ModuleID, CapabilityID: item.Task.CapabilityID, Input: input, Attempt: 1, MaxAttempts: 1, Actor: operator,
			})
		}()
	}
	wg.Wait()
}

func (s *Server) acquireRunSlot(ctx context.Context) (func(), error) {
	if s.runSlots == nil {
		return func() {}, nil
	}
	select {
	case s.runSlots <- struct{}{}:
		return func() { <-s.runSlots }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func executionTarget(input map[string]any, fallback string) string {
	for _, key := range []string{"target", "host", "address", "ip", "target_object", "cluster_id", "k8s_cluster"} {
		if value, ok := input[key].(string); ok && strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return fallback
}

func inputTarget(raw json.RawMessage, fallback string) string {
	fields := map[string]any{}
	if len(strings.TrimSpace(string(raw))) > 0 {
		_ = json.Unmarshal(raw, &fields)
	}
	return executionTarget(fields, fallback)
}

func (s *Server) lockTarget(projectID, target string) func() {
	key := projectID + "|" + target
	value, _ := s.targetLocks.LoadOrStore(key, &sync.Mutex{})
	mutex := value.(*sync.Mutex)
	mutex.Lock()
	return mutex.Unlock
}

func succeededTaskKeys(plan OnboardingPlan, execution *runtime.Execution) (map[string]bool, error) {
	actions := flattenExecutionActions(execution)
	if len(actions) != len(plan.Tasks) {
		return nil, fmt.Errorf("onboarding plan has %d tasks but execution has %d", len(plan.Tasks), len(actions))
	}
	out := map[string]bool{}
	for index, action := range actions {
		if action.Status == runtime.StatusSuccess || action.Status == runtime.StatusSkipped {
			out[plan.Tasks[index].Key] = true
		}
	}
	return out, nil
}

func tasksNotSucceeded(plan OnboardingPlan, execution *runtime.Execution) ([]OnboardingTask, error) {
	actions := flattenExecutionActions(execution)
	if len(actions) != len(plan.Tasks) {
		return nil, fmt.Errorf("onboarding plan has %d tasks but execution has %d", len(plan.Tasks), len(actions))
	}
	out := make([]OnboardingTask, 0)
	for index, action := range actions {
		if action.Status != runtime.StatusSuccess && action.Status != runtime.StatusSkipped {
			out = append(out, plan.Tasks[index])
		}
	}
	return out, nil
}

func flattenExecutionActions(execution *runtime.Execution) []*runtime.Action {
	out := make([]*runtime.Action, 0)
	for _, stage := range execution.Stages {
		for _, task := range stage.Tasks {
			out = append(out, task.Actions...)
		}
	}
	return out
}

func filterTasks(tasks []OnboardingTask, keep func(OnboardingTask) bool) []OnboardingTask {
	out := make([]OnboardingTask, 0, len(tasks))
	for _, task := range tasks {
		if keep(task) {
			out = append(out, task)
		}
	}
	return out
}
