package api

import (
	"context"
	"fmt"
	"reflect"
	"time"

	accessapi "ops-platform/platform/core/api/access"
	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
)

type accessSecretRecorder struct {
	service *accessapi.Service
	server  *Server
}

// NewAccessSecretRecorder bridges runtime-discovered credentials to the encrypted store.
func NewAccessSecretRecorder(service *accessapi.Service, tree *registry.Registry) runtime.SecretRecorder {
	return &accessSecretRecorder{service: service, server: &Server{Registry: tree}}
}

func (r *accessSecretRecorder) SecretFieldNames(typeID string) []string {
	return declaredSecretFields(r.server.credentialTypes(), typeID)
}

func declaredSecretFields(types []accessapi.CredentialType, typeID string) []string {
	for _, declaration := range types {
		if declaration.ID != typeID {
			continue
		}
		out := make([]string, 0)
		for _, field := range declaration.Fields {
			if field.Secret {
				out = append(out, field.Name)
			}
		}
		return out
	}
	return nil
}

func (r *accessSecretRecorder) RecordDiscoveredSecret(ctx context.Context, projectID, moduleID, capabilityID string, value capapi.DiscoveredCredential) (string, error) {
	if r == nil || r.service == nil {
		return "", fmt.Errorf("access secret recorder is not configured")
	}
	if r.server == nil || r.server.Registry == nil {
		return "", fmt.Errorf("registry is not configured")
	}
	if r.server.nodeByID(moduleID) == nil {
		return "", fmt.Errorf("source module is not in the registry: %s", moduleID)
	}
	source := r.server.sourceForModule(moduleID, capabilityID, "")
	view, err := r.service.RecordDiscovered(ctx, projectID, accessapi.DiscoveredInput{
		Name: value.Name, TypeID: value.TypeID, Fields: value.Fields, RangeIDs: value.RangeIDs,
		Reusable: value.Reusable, Validated: value.Validated, ExpiresAt: value.ExpiresAt,
	}, source, r.server.credentialTypes())
	if err != nil {
		return "", err
	}
	return view.ID, nil
}

type accessCredentialResolver struct {
	service *accessapi.Service
	server  *Server
}

// NewAccessCredentialResolver returns the execution-only target credential reader.
func NewAccessCredentialResolver(service *accessapi.Service, tree *registry.Registry) runtime.CredentialResolver {
	return &accessCredentialResolver{service: service, server: &Server{Registry: tree}}
}

func (r *accessCredentialResolver) ResolveCredential(ctx context.Context, projectID, credentialID string) (capapi.CredentialMaterial, error) {
	if r == nil || r.service == nil {
		return capapi.CredentialMaterial{}, fmt.Errorf("access credential resolver is not configured")
	}
	resolved, err := r.service.ResolveCredential(ctx, projectID, credentialID, r.server.credentialTypes())
	if err != nil {
		return capapi.CredentialMaterial{}, err
	}
	return capapi.CredentialMaterial{ID: resolved.ID, TypeID: resolved.TypeID, Fields: resolved.Fields, SecretFields: declaredSecretFields(r.server.credentialTypes(), resolved.TypeID), MaterialRevision: resolved.MaterialRevision}, nil
}

type accessVerificationRecorder struct {
	service *accessapi.Service
	server  *Server
}

// NewAccessVerificationRecorder bridges runtime-stamped verification outcomes to the access service.
func NewAccessVerificationRecorder(service *accessapi.Service, tree *registry.Registry) runtime.VerificationRecorder {
	return &accessVerificationRecorder{service: service, server: &Server{Registry: tree}}
}

func (r *accessVerificationRecorder) RecordCredentialVerification(ctx context.Context, projectID, moduleID, capabilityID, executionID, actionID string, observedAt time.Time, outcome capapi.VerificationOutcome) error {
	if r == nil || r.service == nil {
		return fmt.Errorf("access verification recorder is not configured")
	}
	if r.server == nil || r.server.Registry == nil {
		return fmt.Errorf("registry is not configured")
	}
	node := r.server.nodeByID(moduleID)
	if node == nil || node.ID != moduleID {
		return fmt.Errorf("verification source module is not in the registry")
	}
	if !nodeDeclaresCapability(node, capabilityID) {
		return fmt.Errorf("verification capability is not declared by the module")
	}
	source := r.server.sourceForModule(moduleID, capabilityID, "")
	_, err := r.service.RecordVerification(ctx, accessapi.VerificationObservation{
		ProjectID: projectID, CredentialID: outcome.CredentialID, Source: source,
		ExecutionID: executionID, ActionID: actionID, ObservedAt: observedAt.UTC(),
		MaterialRevision: outcome.MaterialRevision, Success: outcome.Success, Limitations: outcome.Limitations,
		FailureCategory: outcome.FailureCategory, AuthProtocol: outcome.AuthProtocol,
		TransportProtocol: outcome.TransportProtocol, PermissionLevel: outcome.PermissionLevel, Applicability: outcome.Applicability,
	})
	return err
}

func nodeDeclaresCapability(node *registry.Node, capabilityID string) bool {
	if node == nil || capabilityID == "" {
		return false
	}
	for _, feature := range node.Features {
		if feature.ID == capabilityID {
			return true
		}
	}
	return false
}

const verificationAuthorizerGrace = 5 * time.Second

type accessVerificationAuthorizer struct {
	engine *runtime.Engine
	server *Server
	now    func() time.Time
}

// NewAccessVerificationAuthorizer builds the production fail-closed authorizer backed by runtime execution state and the registry.
func NewAccessVerificationAuthorizer(engine *runtime.Engine, tree *registry.Registry) accessapi.VerificationAuthorizer {
	return &accessVerificationAuthorizer{engine: engine, server: &Server{Registry: tree}, now: time.Now}
}

func (a *accessVerificationAuthorizer) AuthorizeVerification(ctx context.Context, observation accessapi.VerificationObservation) error {
	if a == nil || a.engine == nil || a.server == nil || a.server.Registry == nil {
		return fmt.Errorf("verification authorizer is not configured")
	}
	execution, ok := a.engine.GetExecution(ctx, observation.ExecutionID)
	if !ok || execution == nil {
		return fmt.Errorf("verification execution was not found")
	}
	if execution.ProjectID == "" || execution.ProjectID != observation.ProjectID {
		return fmt.Errorf("verification execution project does not match")
	}
	var action *runtime.Action
	var task *runtime.Task
	for _, stage := range execution.Stages {
		for _, candidate := range stage.Tasks {
			for _, item := range candidate.Actions {
				if item.ID == observation.ActionID {
					action, task = item, candidate
				}
			}
		}
	}
	if action == nil || task == nil {
		return fmt.Errorf("verification action does not belong to execution")
	}
	source := observation.Source
	node := a.server.nodeByID(source.ModuleID)
	if node == nil || node.ID != source.ModuleID || !nodeDeclaresCapability(node, source.CapabilityID) {
		return fmt.Errorf("verification module source is not registered for capability")
	}
	expected := a.server.sourceForModule(source.ModuleID, source.CapabilityID, "")
	if expected.ID != source.ID || expected.Title != source.Title || expected.ModuleID != source.ModuleID || expected.CapabilityID != source.CapabilityID || expected.FunctionID != source.FunctionID || expected.Version != source.Version || !reflect.DeepEqual(expected.ModulePath, source.ModulePath) {
		return fmt.Errorf("verification source does not match registry projection")
	}
	invocation, ok := a.engine.GetVerificationInvocation(observation.ExecutionID, observation.ActionID)
	if !ok {
		return fmt.Errorf("verification execution action has no trusted invocation context")
	}
	if invocation.ProjectID != observation.ProjectID || invocation.ModuleID != source.ModuleID || invocation.CapabilityID != source.CapabilityID {
		return fmt.Errorf("verification invocation context does not match")
	}
	if task.CapabilityID != "" && task.CapabilityID != source.CapabilityID {
		return fmt.Errorf("verification capability does not match the execution task")
	}
	if action.Status != invocation.Status {
		return fmt.Errorf("verification action status is inconsistent")
	}
	now := time.Now
	if a.now != nil {
		now = a.now
	}
	current := now().UTC()
	if observation.ObservedAt.Before(invocation.StartedAt) || observation.ObservedAt.After(current.Add(time.Second)) {
		return fmt.Errorf("verification observation time is outside the invocation")
	}
	switch action.Status {
	case runtime.StatusRunning:
		if invocation.FinishedAt != nil {
			return fmt.Errorf("verification invocation is not active")
		}
	case runtime.StatusSuccess, runtime.StatusFailed, runtime.StatusTimeout, runtime.StatusPartial:
		if invocation.FinishedAt == nil || current.After(invocation.FinishedAt.Add(verificationAuthorizerGrace)) {
			return fmt.Errorf("verification action is no longer in a verifiable context")
		}
	default:
		return fmt.Errorf("verification action is not in a verifiable context")
	}
	return nil
}
