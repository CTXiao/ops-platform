package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"

	capapi "ops-platform/platform/core/api/capabilities"
	apierrors "ops-platform/platform/core/api/errors"
	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
)

var orchestrationRefRE = regexp.MustCompile(`\$\{(inputs|steps)\.([A-Za-z0-9_]+)(?:\.outputs\.([A-Za-z0-9_]+))?\}`)

type orchestrationRunRequest struct {
	ProjectID string         `json:"project_id"`
	Input     map[string]any `json:"input"`
	Confirm   bool           `json:"confirm"`
}

type workflowRun struct {
	server       *Server
	node         *registry.Node
	rootID       string
	projectID    string
	operator     string
	traceID      string
	parentSpanID string
	inputs       map[string]any
	steps        []registry.WorkflowStep
	actionIDs    map[string]string
	outputs      map[string]map[string]any
}

// workflowAppliesToProject enforces the declared action scope at the server boundary.
func (s *Server) workflowAppliesToProject(ctx context.Context, node *registry.Node, projectID string) (bool, string, error) {
	if node == nil || node.Workflow == nil {
		return false, "", fmt.Errorf("workflow is not loaded")
	}
	switch node.Workflow.ActionScope {
	case "onboarding":
		return true, "", nil
	case "project":
		if len(node.Workflow.SubjectTypes) == 0 {
			return true, "", nil
		}
		assets, err := s.projectAssets(ctx, projectID)
		if err != nil {
			return false, "", err
		}
		for _, asset := range assets {
			for _, subject := range node.Workflow.SubjectTypes {
				if asset.ObjectType == subject {
					return true, "", nil
				}
			}
		}
		return false, "project has no applicable object for this action: " + strings.Join(node.Workflow.SubjectTypes, ", "), nil
	default:
		return false, "workflow action_scope is not declared", nil
	}
}

func (s *Server) workflowByID(id string) *registry.Node {
	for _, node := range s.Registry.Nodes {
		if node.Workflow != nil && node.Workflow.ID == id {
			return node
		}
	}
	return nil
}

// runOrchestration accepts a run, creates one root execution, and returns 202.
// The scheduler then runs independent DAG branches concurrently.
func (s *Server) runOrchestration(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	node := s.workflowByID(id)
	if node == nil || node.Workflow == nil || !s.moduleAvailable(node.ID) {
		writeError(w, apierrors.FunctionNotFound, "orchestration not found: "+id)
		return
	}
	var request orchestrationRunRequest
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			writeError(w, apierrors.InvalidBody, "invalid JSON body")
			return
		}
	}
	projectID, valid := s.validateProjectContext(w, r.Context(), request.ProjectID)
	if !valid {
		return
	}
	applies, reason, err := s.workflowAppliesToProject(r.Context(), node, projectID)
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	if !applies {
		writeError(w, apierrors.ActionNotApplicable, reason)
		return
	}
	if request.Input == nil {
		request.Input = map[string]any{}
	}
	request.Input["project_id"] = projectID
	steps, err := topology(node.Workflow.Steps)
	if err != nil {
		writeError(w, apierrors.InvalidBody, err.Error())
		return
	}
	for _, step := range steps {
		if step.Confirm && !request.Confirm {
			writeError(w, apierrors.InvalidBody, "step requires confirmation: "+step.ID)
			return
		}
		if _, err := s.workflowFunction(step); err != nil {
			writeError(w, apierrors.InvalidBody, err.Error())
			return
		}
	}
	operator, _ := IdentityFromContext(r.Context())
	plans := make([]runtime.PlannedStage, 0, len(steps))
	for _, step := range steps {
		name := step.Title
		if name == "" {
			name = step.ID
		}
		plans = append(plans, runtime.PlannedStage{Name: name, Tasks: []runtime.PlannedTask{{Name: name, CapabilityID: s.workflowStepCapability(step)}}})
	}
	root, err := s.Engine.CreatePlannedExecution(r.Context(), runtime.CreateOptions{Type: "orchestration", Title: node.Workflow.Title, Operator: operator, ProjectID: projectID}, plans)
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	actionIDs := map[string]string{}
	for index, step := range steps {
		actionIDs[step.ID] = root.Stages[index].Tasks[0].Actions[0].ID
	}
	run := &workflowRun{
		server: s, node: node, rootID: root.ID, projectID: projectID, operator: operator,
		traceID: traceIDFromContext(r.Context()), parentSpanID: spanIDFromContext(r.Context()),
		inputs: copyInputMap(request.Input), steps: steps, actionIDs: actionIDs, outputs: map[string]map[string]any{},
	}
	w.Header().Set("X-Execution-Id", root.ID)
	writeJSON(w, http.StatusAccepted, root)
	go run.execute(context.Background())
}

func copyInputMap(input map[string]any) map[string]any {
	out := make(map[string]any, len(input))
	for key, value := range input {
		out[key] = value
	}
	return out
}

func (s *Server) workflowFunction(step registry.WorkflowStep) (*registry.FunctionRef, error) {
	if step.Function == "" {
		if strings.TrimSpace(step.Capability) == "" {
			return nil, fmt.Errorf("step %s has no function or capability", step.ID)
		}
		return &registry.FunctionRef{ID: step.Capability, Title: step.Title, Handler: registry.FunctionHandler{Type: "capability", ID: step.Capability}}, nil
	}
	function, ok := s.Registry.Functions[step.Function]
	if !ok || !s.moduleAvailable(function.ModuleID) {
		return nil, fmt.Errorf("function not found: %s", step.Function)
	}
	return function, nil
}

func (s *Server) workflowStepCapability(step registry.WorkflowStep) string {
	function, err := s.workflowFunction(step)
	if err != nil {
		return step.Function
	}
	return function.Handler.ID
}

type workflowStepResult struct {
	id     string
	output map[string]any
	err    error
}

func (run *workflowRun) execute(ctx context.Context) {
	dependents := map[string][]string{}
	indegree := map[string]int{}
	byID := map[string]registry.WorkflowStep{}
	failedDependency := map[string]string{}
	for _, step := range run.steps {
		byID[step.ID] = step
		indegree[step.ID] = len(step.DependsOn)
	}
	for _, step := range run.steps {
		for _, dependency := range step.DependsOn {
			dependents[dependency] = append(dependents[dependency], step.ID)
		}
	}
	results := make(chan workflowStepResult, len(run.steps))
	active := 0
	var launch func(registry.WorkflowStep)
	launch = func(step registry.WorkflowStep) {
		input, err := resolveStepInputs(step, run.inputs, run.outputs)
		if err == nil {
			input["project_id"] = run.projectID
		}
		if err != nil {
			_ = run.server.Engine.SettleAction(ctx, run.rootID, run.actionIDs[step.ID], runtime.StatusFailed, err.Error())
			run.finishStep(step.ID, nil, err, dependents, indegree, failedDependency, launch)
			return
		}
		active++
		go func() {
			output, runErr := run.runStep(ctx, step, input)
			results <- workflowStepResult{id: step.ID, output: output, err: runErr}
		}()
	}
	for _, step := range run.steps {
		if indegree[step.ID] == 0 {
			launch(step)
		}
	}
	for active > 0 {
		result := <-results
		active--
		run.finishStep(result.id, result.output, result.err, dependents, indegree, failedDependency, launch)
	}
}

func (run *workflowRun) finishStep(id string, output map[string]any, err error, dependents map[string][]string, indegree map[string]int, failedDependency map[string]string, launch func(registry.WorkflowStep)) {
	if err == nil && output != nil {
		run.outputs[id] = output
	}
	for _, next := range dependents[id] {
		indegree[next]--
		if err != nil {
			failedDependency[next] = id
		}
		if indegree[next] != 0 {
			continue
		}
		if failed := failedDependency[next]; failed != "" {
			message := "dependency " + failed + " did not succeed"
			_ = run.server.Engine.SettleAction(context.Background(), run.rootID, run.actionIDs[next], runtime.StatusSkipped, message)
			run.finishStep(next, nil, fmt.Errorf("%s", message), dependents, indegree, failedDependency, launch)
			continue
		}
		step, ok := workflowStepByID(run.steps, next)
		if !ok {
			continue
		}
		launch(step)
	}
}

func workflowStepByID(steps []registry.WorkflowStep, id string) (registry.WorkflowStep, bool) {
	for _, step := range steps {
		if step.ID == id {
			return step, true
		}
	}
	return registry.WorkflowStep{}, false
}

func (run *workflowRun) runStep(ctx context.Context, step registry.WorkflowStep, input map[string]any) (map[string]any, error) {
	function, err := run.server.workflowFunction(step)
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}
	result, err := run.server.Engine.RunActionWithResult(ctx, runtime.ActionRequest{
		ExecutionID: run.rootID, ActionID: run.actionIDs[step.ID],
		TraceID: run.traceID, ParentSpanID: run.parentSpanID,
		ModuleID: function.ModuleID, CapabilityID: function.Handler.ID,
		Input: payload, Attempt: 1, MaxAttempts: 1, Actor: run.operator,
		Handler: workflowFunctionHandler{run: run, step: step, function: function},
	})
	if err != nil {
		return nil, err
	}
	if mapped, ok := result.Output.(map[string]any); ok {
		return mapped, nil
	}
	return map[string]any{"result": result.Output}, nil
}

type workflowFunctionHandler struct {
	run      *workflowRun
	step     registry.WorkflowStep
	function *registry.FunctionRef
}

func (h workflowFunctionHandler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	input := map[string]any{}
	if err := json.Unmarshal(request.Input, &input); err != nil {
		return capapi.Result{}, fmt.Errorf("invalid step input: %w", err)
	}
	if h.function.Handler.Type == "core" {
		output, err := h.run.server.runCoreFunction(ctx, h.function.Handler.ID, input)
		if err != nil {
			return capapi.Result{}, err
		}
		return capapi.Result{Output: output, Summary: h.function.Title}, nil
	}
	if h.function.Handler.Type != "capability" {
		return capapi.Result{}, fmt.Errorf("unsupported handler for function %s", h.function.ID)
	}
	return h.run.runCapability(ctx, h.step, h.function, request, input)
}

func (run *workflowRun) runCapability(ctx context.Context, step registry.WorkflowStep, function *registry.FunctionRef, request capapi.Request, input map[string]any) (capapi.Result, error) {
	if !run.server.Engine.RegisteredCapability(function.Handler.ID) {
		return capapi.Result{}, fmt.Errorf("capability not enabled: %s", function.Handler.ID)
	}
	release, err := run.server.acquireRunSlot(ctx)
	if err != nil {
		return capapi.Result{}, err
	}
	defer release()
	if function.SideEffect == "write" || step.Capability != "" {
		unlock := run.server.lockTarget(run.projectID, executionTarget(input, run.projectID))
		defer unlock()
	}
	payload, err := json.Marshal(input)
	if err != nil {
		return capapi.Result{}, err
	}
	executionType := "orchestration"
	if step.Capability != "" && step.Function == "" {
		executionType = "project_action"
	}
	created, err := run.server.Engine.CreateExecution(ctx, runtime.CreateOptions{Type: executionType, Title: step.Title, Operator: run.operator, ProjectID: run.projectID})
	if err != nil {
		return capapi.Result{}, err
	}
	actionID := created.Stages[0].Tasks[0].Actions[0].ID
	request.Report(10, "已创建子执行")
	result, err := run.server.Engine.RunActionWithResult(ctx, runtime.ActionRequest{
		ExecutionID: created.ID, ActionID: actionID, TraceID: run.traceID, ParentSpanID: request.ActionID,
		ModuleID: run.server.Registry.CapabilityOwner(function.Handler.ID), CapabilityID: function.Handler.ID,
		Input: payload, Attempt: request.Attempt, MaxAttempts: request.MaxAttempts, Actor: run.operator,
	})
	if err != nil {
		return capapi.Result{}, err
	}
	request.Report(100, "子执行完成")
	return result, nil
}

func resolveStepInputs(step registry.WorkflowStep, workflowInputs map[string]any, outputs map[string]map[string]any) (map[string]any, error) {
	input := map[string]any{}
	for key, raw := range step.Inputs {
		value, err := resolveRef(raw, workflowInputs, outputs)
		if err != nil {
			return nil, err
		}
		input[key] = value
	}
	return input, nil
}

func resolveRef(raw string, inputs map[string]any, outputs map[string]map[string]any) (any, error) {
	matches := orchestrationRefRE.FindAllStringSubmatch(raw, -1)
	if len(matches) == 0 {
		return raw, nil
	}
	if len(matches) == 1 && matches[0][0] == raw {
		match := matches[0]
		if match[1] == "inputs" {
			value, ok := inputs[match[2]]
			if !ok {
				return nil, nil
			}
			return value, nil
		}
		stepOutput, ok := outputs[match[2]]
		if !ok {
			return nil, fmt.Errorf("step %q has no output yet", match[2])
		}
		value, ok := stepOutput[match[3]]
		if !ok {
			return nil, fmt.Errorf("step %q has no output %q", match[2], match[3])
		}
		return value, nil
	}
	rendered := raw
	for _, match := range matches {
		var value any
		if match[1] == "inputs" {
			value = inputs[match[2]]
		} else if stepOutput, ok := outputs[match[2]]; ok {
			value = stepOutput[match[3]]
		}
		rendered = strings.Replace(rendered, match[0], fmt.Sprint(value), 1)
	}
	return rendered, nil
}

func topology(steps []registry.WorkflowStep) ([]registry.WorkflowStep, error) {
	byID := map[string]registry.WorkflowStep{}
	indegree := map[string]int{}
	edges := map[string][]string{}
	for _, step := range steps {
		byID[step.ID] = step
		indegree[step.ID] = 0
	}
	for _, step := range steps {
		for _, dependency := range step.DependsOn {
			if _, ok := byID[dependency]; !ok {
				return nil, fmt.Errorf("unknown dependency %q", dependency)
			}
			edges[dependency] = append(edges[dependency], step.ID)
			indegree[step.ID]++
		}
	}
	ready := make([]string, 0, len(steps))
	for id, degree := range indegree {
		if degree == 0 {
			ready = append(ready, id)
		}
	}
	sort.Strings(ready)
	out := make([]registry.WorkflowStep, 0, len(steps))
	for len(ready) > 0 {
		id := ready[0]
		ready = ready[1:]
		out = append(out, byID[id])
		for _, next := range edges[id] {
			indegree[next]--
			if indegree[next] == 0 {
				ready = append(ready, next)
			}
		}
	}
	if len(out) != len(steps) {
		return nil, fmt.Errorf("orchestration dependency cycle")
	}
	return out, nil
}
