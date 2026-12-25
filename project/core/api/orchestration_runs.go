package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"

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

type orchestrationStepResult struct {
	ID      string         `json:"id"`
	Title   string         `json:"title"`
	Status  string         `json:"status"`
	Outputs map[string]any `json:"outputs,omitempty"`
	Error   string         `json:"error,omitempty"`
}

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
	operator, _ := IdentityFromContext(r.Context())
	root, err := s.Engine.CreateExecution(r.Context(), runtime.CreateOptions{
		Type: "orchestration", Title: node.Workflow.Title, Operator: operator, ProjectID: projectID,
	})
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	w.Header().Set("X-Execution-Id", root.ID)
	finish := func(payload map[string]any, status runtime.Status, summary string) {
		payload["execution_id"] = root.ID
		_ = s.Engine.CompleteExecution(context.WithoutCancel(r.Context()), root.ID, status, summary)
		writeJSON(w, http.StatusOK, payload)
	}
	outputs := map[string]map[string]any{}
	results := make([]orchestrationStepResult, 0, len(steps))
	for _, step := range steps {
		result := orchestrationStepResult{ID: step.ID, Title: step.Title, Status: "running", Outputs: map[string]any{}}
		if step.Confirm && !request.Confirm {
			result.Status = "failed"
			result.Error = "step requires confirmation"
			results = append(results, result)
			finish(map[string]any{"id": id, "status": "failed", "steps": results, "error": "step requires confirmation"}, runtime.StatusFailed, root.Title+": 需要人工确认")
			return
		}
		input, resolveErr := resolveStepInputs(step, request.Input, outputs)
		if resolveErr == nil {
			input["project_id"] = projectID
		}
		if resolveErr != nil {
			result.Status = "failed"
			result.Error = resolveErr.Error()
			results = append(results, result)
			finish(map[string]any{"id": id, "status": "failed", "steps": results, "error": resolveErr.Error()}, runtime.StatusFailed, resolveErr.Error())
			return
		}
		stepOutput, runErr := s.runWorkflowStep(r.Context(), step, input, projectID)
		if runErr != nil {
			result.Status = "failed"
			result.Error = runErr.Error()
			results = append(results, result)
			finish(map[string]any{"id": id, "status": "failed", "steps": results, "error": runErr.Error()}, runtime.StatusFailed, runErr.Error())
			return
		}
		result.Status = "success"
		result.Outputs = stepOutput
		outputs[step.ID] = stepOutput
		results = append(results, result)
	}
	finish(map[string]any{"id": id, "status": "success", "steps": results}, runtime.StatusSuccess, fmt.Sprintf("完成 %d 个步骤", len(results)))
}

// workflowAppliesToProject enforces the declared action scope at the server boundary.
// Onboarding actions build the project foundation; project actions require at least
// one already-landed object of their declared subject types.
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

func (s *Server) runWorkflowStep(ctx context.Context, step registry.WorkflowStep, input map[string]any, projectID string) (map[string]any, error) {
	if step.Function == "" {
		return s.runLegacyCapabilityStep(ctx, step, input, projectID)
	}
	function, ok := s.Registry.Functions[step.Function]
	if !ok || !s.moduleAvailable(function.ModuleID) {
		return nil, fmt.Errorf("function not found: %s", step.Function)
	}
	if function.Handler.Type == "core" {
		return s.runCoreFunction(ctx, function.Handler.ID, input)
	}
	if function.Handler.Type != "capability" {
		return nil, fmt.Errorf("unsupported handler for function %s", step.Function)
	}
	payload, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}
	operator, _ := IdentityFromContext(ctx)
	created, err := s.Engine.CreateExecution(ctx, runtime.CreateOptions{Type: "orchestration", Title: step.Title, Operator: operator, ProjectID: projectID})
	if err != nil {
		return nil, err
	}
	action := created.Stages[0].Tasks[0].Actions[0]
	action.Name = function.Handler.ID
	result, err := s.Engine.RunActionWithResult(ctx, runtime.ActionRequest{
		ExecutionID: created.ID, ActionID: action.ID,
		ModuleID:     s.Registry.CapabilityOwner(function.Handler.ID),
		CapabilityID: function.Handler.ID, Input: payload,
		Attempt: 1, MaxAttempts: 1, Actor: operator,
	})
	if err != nil {
		return nil, err
	}
	if mapped, ok := result.Output.(map[string]any); ok {
		return mapped, nil
	}
	return map[string]any{"result": result.Output}, nil
}

// runLegacyCapabilityStep keeps the legacy capability binding runnable while the
// workflow migrates to functions. Every child execution still carries project_id.
func (s *Server) runLegacyCapabilityStep(ctx context.Context, step registry.WorkflowStep, input map[string]any, projectID string) (map[string]any, error) {
	capabilityID := strings.TrimSpace(step.Capability)
	if capabilityID == "" {
		return nil, fmt.Errorf("step has no function or capability: %s", step.ID)
	}
	if !s.Engine.RegisteredCapability(capabilityID) {
		return nil, fmt.Errorf("capability not enabled: %s", capabilityID)
	}
	payload, err := json.Marshal(input)
	if err != nil {
		return nil, err
	}
	operator, _ := IdentityFromContext(ctx)
	created, err := s.Engine.CreateExecution(ctx, runtime.CreateOptions{Type: "project_action", Title: step.Title, Operator: operator, ProjectID: projectID})
	if err != nil {
		return nil, err
	}
	action := created.Stages[0].Tasks[0].Actions[0]
	action.Name = capabilityID
	result, err := s.Engine.RunActionWithResult(ctx, runtime.ActionRequest{
		ExecutionID: created.ID, ActionID: action.ID,
		ModuleID: s.Registry.CapabilityOwner(capabilityID), CapabilityID: capabilityID, Input: payload,
		Attempt: 1, MaxAttempts: 1, Actor: operator,
	})
	if err != nil {
		return nil, err
	}
	if mapped, ok := result.Output.(map[string]any); ok {
		return mapped, nil
	}
	return map[string]any{"result": result.Output}, nil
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
				// Optional inputs may be omitted; the function validates required values.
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
