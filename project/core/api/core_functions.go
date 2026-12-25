package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	apierrors "ops-platform/platform/core/api/errors"
	"ops-platform/platform/core/api/storage"
	"ops-platform/platform/core/internal/runtime"
)

type runFunctionRequest struct {
	ProjectID    string          `json:"project_id"`
	Input        json.RawMessage `json:"input"`
	TargetObject string          `json:"target_object"`
	Title        string          `json:"title"`
}

// runFunction is the single function invocation entry. Capability-backed
// functions reuse the existing execution runtime; core functions run
// synchronously and return their structured output.
func (s *Server) runFunction(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	function, ok := s.Registry.Functions[id]
	if !ok || !s.moduleAvailable(function.ModuleID) {
		writeError(w, apierrors.FunctionNotFound, "function not found: "+id)
		return
	}
	var request runFunctionRequest
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			writeError(w, apierrors.InvalidBody, "invalid JSON body")
			return
		}
	}
	projectID := strings.TrimSpace(request.ProjectID)
	bootstrap := function.Handler.Type == "core" && function.Handler.ID == "system.project.save"
	if !bootstrap {
		var ok bool
		projectID, ok = s.validateProjectContext(w, r.Context(), projectID)
		if !ok {
			return
		}
	}
	if function.Handler.Type == "core" {
		input := map[string]any{}
		if len(strings.TrimSpace(string(request.Input))) > 0 {
			if err := json.Unmarshal(request.Input, &input); err != nil {
				writeError(w, apierrors.InvalidBody, "input must be a JSON object")
				return
			}
		}
		if projectID != "" {
			input["project_id"] = projectID
		}
		output, err := s.runCoreFunction(r.Context(), function.Handler.ID, input)
		if err != nil {
			writeError(w, apierrors.InvalidBody, err.Error())
			return
		}
		response := map[string]any{"id": function.ID, "status": "success", "output": output}
		activityProject := projectID
		if bootstrap {
			if createdID, _ := output["project_id"].(string); createdID != "" {
				activityProject = createdID
			}
		}
		if activityProject != "" {
			if execution, recordErr := s.recordLandingActivity(r.Context(), activityProject, "function", function.Title, "平台功能同步执行成功"); recordErr == nil {
				response["execution_id"] = execution.ID
			}
		}
		writeJSON(w, http.StatusOK, response)
		return
	}
	if function.Handler.Type != "capability" {
		writeError(w, apierrors.InvalidBody, "unsupported function handler")
		return
	}
	if !s.Engine.RegisteredCapability(function.Handler.ID) {
		writeError(w, apierrors.CapabilityDisabled, "capability not enabled: "+function.Handler.ID)
		return
	}
	operator, _ := IdentityFromContext(r.Context())
	title := strings.TrimSpace(request.Title)
	if title == "" {
		title = function.Title
	}
	created, err := s.Engine.CreateExecution(r.Context(), runtime.CreateOptions{
		Type: "function", Title: title, Operator: operator, ProjectID: projectID, TargetObject: request.TargetObject,
	})
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	action := created.Stages[0].Tasks[0].Actions[0]
	action.Name = function.Handler.ID
	inputPayload := withProjectInput(request.Input, projectID)
	go func() {
		release, slotErr := s.acquireRunSlot(context.Background())
		if slotErr != nil {
			return
		}
		defer release()
		if function.SideEffect == "write" {
			unlock := s.lockTarget(projectID, inputTarget(inputPayload, request.TargetObject))
			defer unlock()
		}
		_ = s.Engine.RunAction(context.Background(), runtime.ActionRequest{
			ExecutionID: created.ID, ActionID: action.ID,
			ModuleID:     s.Registry.CapabilityOwner(function.Handler.ID),
			CapabilityID: function.Handler.ID, Input: inputPayload,
			Attempt: 1, MaxAttempts: 1, Actor: operator,
		})
	}()
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) runCoreFunction(ctx context.Context, handler string, input map[string]any) (map[string]any, error) {
	if s.Storage == nil {
		return nil, fmt.Errorf("storage is not configured")
	}
	switch handler {
	case "system.project.save":
		return s.coreProjectSave(ctx, input)
	case "system.credential.save":
		return s.coreCredentialSave(ctx, input)
	case "system.credential.test":
		return s.coreCredentialTest(ctx, input)
	case "system.target.add":
		return s.coreTargetAdd(ctx, input)
	case "system.precheck":
		return s.corePrecheck(ctx, input)
	case "system.baseline.evaluate":
		return coreBaselineEvaluate(input)
	case "system.baseline.confirm":
		return s.coreBaselineConfirm(ctx, input)
	case "system.baseline.list":
		return s.coreBaselineList(ctx, input)
	case "system.object.query":
		return s.coreObjectQuery(ctx, input)
	case "system.api.list":
		return s.coreAPIList(), nil
	case "system.rule.list":
		return s.coreRuleList(), nil
	case "system.event.list":
		return s.coreEventList(ctx, input)
	default:
		return nil, fmt.Errorf("core handler %q is not implemented", handler)
	}
}

// withProjectInput guarantees capability inputs carry the authoritative project context.
func withProjectInput(raw json.RawMessage, projectID string) json.RawMessage {
	fields := map[string]any{}
	if len(strings.TrimSpace(string(raw))) > 0 {
		if err := json.Unmarshal(raw, &fields); err != nil {
			return raw
		}
	}
	fields["project_id"] = projectID
	merged, err := json.Marshal(fields)
	if err != nil {
		return raw
	}
	return merged
}

func stringValue(input map[string]any, key string) string {
	value, _ := input[key].(string)
	return strings.TrimSpace(value)
}

func (s *Server) upsertAndFind(ctx context.Context, asset storage.Asset) (*storage.Asset, error) {
	now := time.Now().UTC()
	if asset.CreatedAt.IsZero() {
		asset.CreatedAt = now
	}
	asset.UpdatedAt = now
	if asset.Labels == nil {
		asset.Labels = map[string]string{}
	}
	if err := s.Storage.UpsertAsset(ctx, asset); err != nil {
		return nil, err
	}
	items, err := s.Storage.ListAssets(ctx, asset.ObjectType)
	if err != nil {
		return nil, err
	}
	for index := range items {
		if !strings.EqualFold(items[index].IdentityKey, asset.IdentityKey) {
			continue
		}
		if asset.ObjectType != "project" && items[index].ProjectID != asset.ProjectID {
			continue
		}
		return &items[index], nil
	}
	return nil, fmt.Errorf("upserted asset not found")
}

func (s *Server) coreProjectSave(ctx context.Context, input map[string]any) (map[string]any, error) {
	name := stringValue(input, "name")
	code := stringValue(input, "code")
	if name == "" || code == "" {
		return nil, fmt.Errorf("name and code are required")
	}
	if requestProjectID := stringValue(input, "project_id"); requestProjectID != "" {
		current, err := s.Storage.GetAsset(ctx, requestProjectID)
		if err != nil || current.ObjectType != "project" {
			return nil, fmt.Errorf("project not found: %s", requestProjectID)
		}
		if !strings.EqualFold(current.IdentityKey, code) {
			return nil, fmt.Errorf("project creation must use POST /projects; existing project context cannot create another project")
		}
	}
	asset, err := s.upsertAndFind(ctx, storage.Asset{
		ObjectType: "project", IdentityKey: code, Name: name,
		Labels: map[string]string{"owner": stringValue(input, "owner"), "customer": stringValue(input, "customer")},
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"project_id": asset.ID, "object_id": asset.ID, "code": code}, nil
}

func validSecretRef(ref string) bool {
	for _, prefix := range []string{"env://", "vault://", "secret://", "ref://"} {
		if strings.HasPrefix(ref, prefix) {
			return true
		}
	}
	return false
}

func (s *Server) coreCredentialSave(ctx context.Context, input map[string]any) (map[string]any, error) {
	projectID := stringValue(input, "project_id")
	name := stringValue(input, "name")
	kind := stringValue(input, "kind")
	secretRef := stringValue(input, "secret_ref")
	if projectID == "" || name == "" || kind == "" || secretRef == "" {
		return nil, fmt.Errorf("project_id, name, kind and secret_ref are required")
	}
	if !validSecretRef(secretRef) {
		return nil, fmt.Errorf("secret_ref must start with env://, vault://, secret:// or ref://")
	}
	asset, err := s.upsertAndFind(ctx, storage.Asset{
		ProjectID: projectID, ObjectType: "credential", IdentityKey: projectID + ":" + name, Name: name,
		Labels: map[string]string{"project_id": projectID, "kind": kind, "secret_ref": secretRef, "scope": stringValue(input, "scope")},
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"credential_id": asset.ID, "object_id": asset.ID}, nil
}

func (s *Server) coreCredentialTest(ctx context.Context, input map[string]any) (map[string]any, error) {
	id := stringValue(input, "credential_id")
	projectID := stringValue(input, "project_id")
	if id == "" || projectID == "" {
		return nil, fmt.Errorf("credential_id and project_id are required")
	}
	asset, err := s.Storage.GetAsset(ctx, id)
	if err != nil || asset.ObjectType != "credential" {
		return nil, fmt.Errorf("credential not found: %s", id)
	}
	if owner := s.canonicalProjectID(ctx, asset); owner != projectID {
		return nil, fmt.Errorf("credential does not belong to project %s", projectID)
	}
	ref := asset.Labels["secret_ref"]
	return map[string]any{"credential_id": id, "reference_valid": validSecretRef(ref), "message": "secret reference accepted; value is resolved only by the execution runtime"}, nil
}

func (s *Server) coreTargetAdd(ctx context.Context, input map[string]any) (map[string]any, error) {
	projectID := stringValue(input, "project_id")
	address := stringValue(input, "address")
	if projectID == "" || address == "" {
		return nil, fmt.Errorf("project_id and address are required")
	}
	asset, err := s.upsertAndFind(ctx, storage.Asset{
		ProjectID: projectID, ObjectType: "target", IdentityKey: projectID + ":" + address, Name: address,
		Labels: map[string]string{"project_id": projectID, "kind": stringValue(input, "kind")},
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"target_id": asset.ID, "object_id": asset.ID}, nil
}

func (s *Server) corePrecheck(_ context.Context, input map[string]any) (map[string]any, error) {
	target := stringValue(input, "target")
	if target == "" {
		return nil, fmt.Errorf("target is required")
	}
	address := target
	if !strings.Contains(address, ":") {
		port := 22
		if value, ok := input["port"].(float64); ok && value > 0 {
			port = int(value)
		}
		address = fmt.Sprintf("%s:%d", address, port)
	}
	start := time.Now()
	conn, err := net.DialTimeout("tcp", address, 2*time.Second)
	result := map[string]any{"target": target, "address": address, "latency_ms": time.Since(start).Milliseconds()}
	if err != nil {
		result["reachable"] = false
		result["error"] = err.Error()
		return result, nil
	}
	_ = conn.Close()
	result["reachable"] = true
	return result, nil
}

func coreBaselineEvaluate(input map[string]any) (map[string]any, error) {
	objectID := stringValue(input, "object_id")
	anchor := stringValue(input, "identity_anchor")
	if objectID == "" {
		return nil, fmt.Errorf("object_id is required")
	}
	observed, _ := input["observed"].(map[string]any)
	expected, _ := input["expected"].(map[string]any)
	conflicts := []string{}
	matched := []string{}
	missing := []string{}
	for key, obs := range observed {
		exp, hasExpected := expected[key]
		if hasExpected {
			if fmt.Sprint(exp) == fmt.Sprint(obs) {
				matched = append(matched, key)
			} else {
				conflicts = append(conflicts, key)
			}
		}
	}
	for key := range expected {
		if _, ok := observed[key]; !ok {
			missing = append(missing, key)
		}
	}
	sort.Strings(matched)
	sort.Strings(missing)
	sort.Strings(conflicts)
	status := "partial"
	if len(conflicts) > 0 {
		status = "conflict"
	} else if anchor != "" && len(observed) >= 2 && len(missing) == 0 {
		status = "corroborated"
	}
	assessment := map[string]any{
		"object_id": objectID, "status": status, "matched": matched, "missing": missing,
		"conflicts": conflicts, "observed_count": len(observed),
	}
	return map[string]any{
		"object_id": objectID, "status": status, "matched": matched, "missing": missing,
		"conflicts": conflicts, "observed_count": len(observed), "assessment": assessment,
	}, nil
}

func (s *Server) coreBaselineConfirm(ctx context.Context, input map[string]any) (map[string]any, error) {
	objectID := stringValue(input, "object_id")
	assessment, _ := input["assessment"].(map[string]any)
	if objectID == "" || assessment == nil {
		return nil, fmt.Errorf("object_id and assessment are required")
	}
	if assessment["status"] != "corroborated" {
		return nil, fmt.Errorf("baseline can only be confirmed when assessment status is corroborated")
	}
	payload, _ := json.Marshal(assessment)
	requestProjectID := stringValue(input, "project_id")
	if requestProjectID == "" {
		return nil, fmt.Errorf("project_id is required")
	}
	owner, ownerErr := s.Storage.GetAsset(ctx, objectID)
	if ownerErr != nil {
		return nil, fmt.Errorf("baseline object not found: %s", objectID)
	}
	projectID := s.canonicalProjectID(ctx, owner)
	if projectID == "" || projectID != requestProjectID {
		return nil, fmt.Errorf("baseline object does not belong to project %s", requestProjectID)
	}
	asset, err := s.upsertAndFind(ctx, storage.Asset{
		ProjectID: projectID, ObjectType: "baseline", IdentityKey: objectID, Name: "baseline-" + objectID,
		Labels: map[string]string{"object_id": objectID, "status": "corroborated", "assessment": string(payload), "confirmed_at": time.Now().UTC().Format(time.RFC3339)},
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"baseline_id": asset.ID, "object_id": objectID, "status": "corroborated"}, nil
}

func (s *Server) coreBaselineList(ctx context.Context, input map[string]any) (map[string]any, error) {
	projectID := stringValue(input, "project_id")
	if projectID == "" {
		return nil, fmt.Errorf("project_id is required")
	}
	items, err := s.Storage.ListAssets(ctx, "baseline")
	if err != nil {
		return nil, err
	}
	objectID := stringValue(input, "object_id")
	filtered := make([]storage.Asset, 0)
	for _, item := range items {
		if !s.assetBelongsToProject(ctx, &item, projectID) {
			continue
		}
		if objectID != "" && item.IdentityKey != objectID && item.Labels["object_id"] != objectID {
			continue
		}
		filtered = append(filtered, item)
	}
	return map[string]any{"items": filtered}, nil
}

func (s *Server) coreObjectQuery(ctx context.Context, input map[string]any) (map[string]any, error) {
	projectID := stringValue(input, "project_id")
	if projectID == "" {
		return nil, fmt.Errorf("project_id is required")
	}
	objectType := stringValue(input, "object_type")
	query := strings.ToLower(stringValue(input, "q"))
	assets, err := s.Storage.ListAssets(ctx, objectType)
	if err != nil {
		return nil, err
	}
	items := make([]storage.Asset, 0)
	for _, item := range assets {
		if !s.assetBelongsToProject(ctx, &item, projectID) {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(item.Name), query) && !strings.Contains(strings.ToLower(item.IdentityKey), query) {
			continue
		}
		items = append(items, item)
	}
	if len(items) > 200 {
		items = items[:200]
	}
	return map[string]any{"items": items}, nil
}

func (s *Server) coreAPIList() map[string]any {
	items := make([]map[string]any, 0, len(s.Registry.Functions))
	for _, function := range s.Registry.Functions {
		if !s.moduleAvailable(function.ModuleID) {
			continue
		}
		items = append(items, map[string]any{"id": function.ID, "title": function.Title, "handler": function.Handler, "side_effect": function.SideEffect})
	}
	sort.Slice(items, func(i, j int) bool { return items[i]["id"].(string) < items[j]["id"].(string) })
	return map[string]any{"items": items, "endpoints": []string{"/api/v1/functions", "/api/v1/orchestrations", "/api/v1/objects", "/api/v1/executions", "/api/v1/modules", "/api/v1/workflows"}}
}

func (s *Server) coreRuleList() map[string]any {
	items := make([]string, 0)
	root := filepath.Join(s.Registry.Root, "AGENTS.d", "rules", "workspace")
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}
		relative, relErr := filepath.Rel(s.Registry.Root, path)
		if relErr == nil {
			items = append(items, filepath.ToSlash(relative))
		}
		return nil
	})
	sort.Strings(items)
	return map[string]any{"items": items}
}

func (s *Server) coreEventList(ctx context.Context, input map[string]any) (map[string]any, error) {
	if s.Executions == nil {
		return map[string]any{"items": []any{}}, nil
	}
	projectID := stringValue(input, "project_id")
	if projectID == "" {
		return nil, fmt.Errorf("project_id is required")
	}
	var items []runtime.Execution
	var err error
	if scoped, supported := s.Executions.(interface {
		ListProjectExecutions(context.Context, string, int) ([]runtime.Execution, error)
	}); supported {
		items, err = scoped.ListProjectExecutions(ctx, projectID, 100)
	} else {
		items, err = s.Executions.ListExecutions(ctx, 100)
	}
	if err != nil {
		return nil, err
	}
	status := stringValue(input, "status")
	filtered := make([]runtime.Execution, 0, len(items))
	for _, item := range items {
		if item.ProjectID != projectID {
			continue
		}
		if status != "" && string(item.Status) != status {
			continue
		}
		filtered = append(filtered, item)
	}
	return map[string]any{"items": filtered}, nil
}
