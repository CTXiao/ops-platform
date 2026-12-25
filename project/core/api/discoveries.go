package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"

	apierrors "ops-platform/platform/core/api/errors"
	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
)

type createDiscoveryRequest struct {
	ProjectID string          `json:"project_id"`
	Scenario  string          `json:"scenario"`
	Title     string          `json:"title"`
	Input     json.RawMessage `json:"input"`
}

// createDiscovery builds one execution with a stage per declared step and runs
// them in manifest order.
func (s *Server) createDiscovery(w http.ResponseWriter, r *http.Request) {
	var request createDiscoveryRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, apierrors.InvalidBody, "invalid JSON body")
		return
	}
	projectID, valid := s.validateProjectContext(w, r.Context(), request.ProjectID)
	if !valid {
		return
	}
	scenario := strings.TrimSpace(request.Scenario)
	if scenario == "" {
		writeError(w, apierrors.DiscoveryInvalid, "scenario is required")
		return
	}
	relations := make([]registry.RelationRef, 0)
	for _, node := range s.Registry.Nodes {
		for _, relation := range node.Relations {
			if relation.Scenario == scenario {
				relations = append(relations, relation)
			}
		}
	}
	if len(relations) == 0 {
		writeError(w, apierrors.DiscoveryUnknown, "scenario is not declared: "+scenario)
		return
	}
	sort.SliceStable(relations, func(i, j int) bool { return relations[i].Order < relations[j].Order })
	steps := make([]runtime.PlanStep, 0, len(relations))
	for _, relation := range relations {
		if strings.TrimSpace(relation.Capability) == "" {
			writeError(w, apierrors.DiscoveryInvalid, "scenario step has no capability: "+relation.Semantics)
			return
		}
		if !s.Engine.RegisteredCapability(relation.Capability) {
			writeError(w, apierrors.CapabilityDisabled, "capability not enabled: "+relation.Capability)
			return
		}
		steps = append(steps, runtime.PlanStep{
			Name:         fmt.Sprintf("%d %s -> %s", relation.Order, relation.SourceType, relation.TargetType),
			CapabilityID: relation.Capability,
		})
	}
	title := strings.TrimSpace(request.Title)
	if title == "" {
		title = "发现 " + scenario
	}
	request.Input = withProjectInput(request.Input, projectID)
	operator, _ := IdentityFromContext(r.Context())
	created, err := s.Engine.CreateExecutionPlan(r.Context(), runtime.CreateOptions{
		Type:      "discovery",
		Title:     title,
		Operator:  operator,
		ProjectID: projectID,
	}, steps)
	if err != nil {
		writeError(w, apierrors.Internal, err.Error())
		return
	}
	w.Header().Set("X-Execution-Id", created.ID)
	writeJSON(w, http.StatusCreated, created)
	go func() {
		var previous any
		for index, relation := range relations {
			if index >= len(created.Stages) {
				return
			}
			action := created.Stages[index].Tasks[0].Actions[0]
			stepInput := request.Input
			if index > 0 {
				stepInput = mergeDiscoveryInput(request.Input, previous)
			}
			result, err := s.Engine.RunActionWithResult(context.Background(), runtime.ActionRequest{
				ExecutionID:  created.ID,
				ActionID:     action.ID,
				CapabilityID: relation.Capability,
				Input:        stepInput,
				Attempt:      1,
				MaxAttempts:  1,
				Actor:        operator,
			})
			if err != nil {
				return
			}
			previous = result.Output
		}
	}()
}

// mergeDiscoveryInput keeps the original scenario input and adds the previous
// step output under "previous".
func mergeDiscoveryInput(base json.RawMessage, previous any) json.RawMessage {
	fields := map[string]any{}
	if len(bytes.TrimSpace(base)) > 0 {
		_ = json.Unmarshal(base, &fields)
	}
	fields["previous"] = previous
	merged, err := json.Marshal(fields)
	if err != nil {
		return base
	}
	return merged
}
