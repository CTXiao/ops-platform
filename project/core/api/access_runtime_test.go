package api

import (
	"context"
	"crypto/rand"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	accessapi "ops-platform/platform/core/api/access"
	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
	"ops-platform/platform/core/internal/secretbox"
	"ops-platform/platform/core/internal/store"
)

func accessRuntimeTestRegistry() *registry.Registry {
	parent := "synthetic"
	return &registry.Registry{
		Nodes: map[string]*registry.Node{
			"system": {ID: "system", Kind: "service", Title: "System", Version: "1.0.0", Extension: map[string]any{"access": map[string]any{"credential_types": []any{
				map[string]any{"id": "os", "title": "Synthetic OS", "fields": []any{
					map[string]any{"name": "username", "required": true},
					map[string]any{"name": "password", "secret": true, "required": true},
				}},
			}}}},
			"synthetic": {ID: "synthetic", Kind: "group", Title: "Synthetic", Version: "1.0.0"},
			"synthetic.verify": {ID: "synthetic.verify", Kind: "service", Title: "Synthetic Readonly Verifier", Version: "1.0.0", Parent: &parent,
				Features: []registry.Feature{{ID: "synthetic.verify.readonly", Title: "Synthetic Readonly Verification"}}},
		},
		Capabilities: map[string]*registry.Feature{"synthetic.verify.readonly": {ID: "synthetic.verify.readonly"}},
		Functions:    map[string]*registry.FunctionRef{},
	}
}

type runtimeVerificationLookup struct {
	id      string
	handler capapi.Handler
}

func (l runtimeVerificationLookup) Lookup(capabilityID string) (capapi.Handler, bool) {
	if capabilityID == l.id {
		return l.handler, true
	}
	return nil, false
}

type runtimeVerificationHandler struct {
	credentialID string
	seenRevision int
	sinkResult   error
}

func (h *runtimeVerificationHandler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	if request.Credentials == nil || request.Verification == nil {
		return capapi.Result{}, errors.New("synthetic runtime boundary is not wired")
	}
	material, err := request.Credentials.Resolve(ctx, h.credentialID)
	if err != nil {
		return capapi.Result{}, err
	}
	h.seenRevision = material.MaterialRevision
	h.sinkResult = request.Verification.RecordVerification(ctx, capapi.VerificationOutcome{
		CredentialID: material.ID, MaterialRevision: material.MaterialRevision, Success: true,
		AuthProtocol: "password", TransportProtocol: "ssh", PermissionLevel: "readonly",
		Applicability: []string{"module:synthetic.verify", "protocol:ssh"},
	})
	if h.sinkResult != nil {
		return capapi.Result{}, h.sinkResult
	}
	return capapi.Result{Summary: "synthetic verification recorded"}, nil
}

type accessRuntimeFixture struct {
	service    *accessapi.Service
	memory     *store.MemoryStore
	engine     *runtime.Engine
	reg        *registry.Registry
	credential accessapi.CredentialView
	types      []accessapi.CredentialType
}

func newAccessRuntimeFixture(t *testing.T) *accessRuntimeFixture {
	t.Helper()
	ctx := context.Background()
	memory := store.NewMemoryStore()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	box, err := secretbox.New(key)
	if err != nil {
		t.Fatal(err)
	}
	reg := accessRuntimeTestRegistry()
	service := accessapi.NewService(memory, box)
	engine := runtime.NewEngine(memory)
	service.VerificationAuthorizer = NewAccessVerificationAuthorizer(engine, reg)
	engine.SetCredentialResolver(NewAccessCredentialResolver(service, reg))
	engine.SetVerificationRecorder(NewAccessVerificationRecorder(service, reg))
	configSource := accessapi.SourceRef{ID: "system.access.config", ModuleID: "system", ModulePath: []string{"system"}}
	types := []accessapi.CredentialType{{ID: "os", Title: "Synthetic OS", Fields: []accessapi.FieldDecl{{Name: "username", Required: true}, {Name: "password", Secret: true, Required: true}}}}
	ranges, err := service.ReplaceRanges(ctx, "project-synthetic-runtime", []accessapi.RangeInput{{Category: "physical_os", Input: "192.0.2.20"}}, configSource)
	if err != nil || len(ranges) != 1 {
		t.Fatalf("ranges = %+v err=%v", ranges, err)
	}
	created, err := service.UpsertCredential(ctx, "project-synthetic-runtime", "", accessapi.CredentialInput{
		Name: "fixture-runtime-os", TypeID: "os", Fields: map[string]string{"username": "fixture-user", "password": "fixture-runtime-password"}, RangeIDs: []string{ranges[0].ID},
	}, types, configSource)
	if err != nil {
		t.Fatalf("UpsertCredential: %v", err)
	}
	return &accessRuntimeFixture{service: service, memory: memory, engine: engine, reg: reg, credential: created, types: types}
}

func (f *accessRuntimeFixture) run(t *testing.T, handler capapi.Handler) (*runtime.Execution, string, error) {
	t.Helper()
	f.engine.SetHandlers(runtimeVerificationLookup{id: "synthetic.verify.readonly", handler: handler})
	created, err := f.engine.CreateExecution(context.Background(), runtime.CreateOptions{Type: "collection", Title: "synthetic runtime verification", ProjectID: "project-synthetic-runtime"})
	if err != nil {
		t.Fatal(err)
	}
	actionID := created.Stages[0].Tasks[0].Actions[0].ID
	_, err = f.engine.RunActionWithResult(context.Background(), runtime.ActionRequest{ExecutionID: created.ID, ActionID: actionID, ModuleID: "synthetic.verify", CapabilityID: "synthetic.verify.readonly"})
	return created, actionID, err
}

func validRuntimeObservation(executionID, actionID string, observedAt time.Time, revision int) accessapi.VerificationObservation {
	return accessapi.VerificationObservation{
		ProjectID: "project-synthetic-runtime", CredentialID: "unused-in-authorizer-only",
		Source:      accessapi.SourceRef{ID: "synthetic.verify:synthetic.verify.readonly", Title: "Synthetic Readonly Verifier", ModuleID: "synthetic.verify", ModulePath: []string{"synthetic", "synthetic.verify"}, CapabilityID: "synthetic.verify.readonly", Version: "1.0.0"},
		ExecutionID: executionID, ActionID: actionID, ObservedAt: observedAt, MaterialRevision: revision, Success: true,
		AuthProtocol: "password", TransportProtocol: "ssh", PermissionLevel: "readonly", Applicability: []string{"module:synthetic.verify", "protocol:ssh"},
	}
}

func TestRuntimeVerificationSinkRecordsThroughAccessServiceAndResolverTracksRevision(t *testing.T) {
	ctx := context.Background()
	f := newAccessRuntimeFixture(t)
	handler := &runtimeVerificationHandler{credentialID: f.credential.ID}
	_, _, err := f.run(t, handler)
	if err != nil {
		t.Fatalf("RunAction: %v", err)
	}
	if handler.seenRevision != 1 || handler.sinkResult != nil {
		t.Fatalf("resolved material revision=%d sinkResult=%v", handler.seenRevision, handler.sinkResult)
	}
	stored, err := f.memory.GetCredential(ctx, "project-synthetic-runtime", f.credential.ID)
	if err != nil || stored.ReadonlyStatus != accessapi.ReadonlyStatusUsable || stored.TransportProtocol != accessapi.TransportProtocolSSH || stored.AuthProtocol != accessapi.AuthProtocolPassword || stored.PermissionLevel != accessapi.PermissionLevelReadonly || stored.LastVerifiedAt == nil || stored.VerificationSource.ID != "synthetic.verify:synthetic.verify.readonly" || stored.VerificationSource.Title != "Synthetic Readonly Verifier" || stored.VerificationSource.Version != "1.0.0" || !reflect.DeepEqual(stored.VerificationSource.ModulePath, []string{"synthetic", "synthetic.verify"}) || stored.FailureCategory != "" || stored.MaterialRevision != 1 {
		t.Fatalf("stored runtime verification = %+v err=%v", stored, err)
	}
	// Rotate material; a new execution resolves the new revision and can mark the new material usable.
	updated, err := f.service.UpsertCredential(ctx, "project-synthetic-runtime", f.credential.ID, accessapi.CredentialInput{
		Name: f.credential.Name, TypeID: "os", Fields: map[string]string{"username": "fixture-user", "password": "fixture-runtime-rotated-password"}, RangeIDs: f.credential.RangeIDs,
	}, f.types, accessapi.SourceRef{ID: "system.access.config", ModuleID: "system", ModulePath: []string{"system"}})
	if err != nil || updated.MaterialRevision != 2 || updated.ReadonlyStatus != accessapi.ReadonlyStatusUnverified {
		t.Fatalf("manual reset = %+v err=%v", updated, err)
	}
	if _, _, err := f.run(t, handler); err != nil {
		t.Fatalf("RunAction after reset: %v", err)
	}
	if handler.seenRevision != 2 {
		t.Fatalf("resolver revision after reset = %d, want 2", handler.seenRevision)
	}
	stored, err = f.memory.GetCredential(ctx, "project-synthetic-runtime", f.credential.ID)
	if err != nil || stored.ReadonlyStatus != accessapi.ReadonlyStatusUsable || stored.MaterialRevision != 2 {
		t.Fatalf("fresh runtime verification = %+v err=%v", stored, err)
	}
}

func TestAccessVerificationAuthorizerRejectsForgedOrInactiveContexts(t *testing.T) {
	ctx := context.Background()
	f := newAccessRuntimeFixture(t)
	handler := &runtimeVerificationHandler{credentialID: f.credential.ID}
	created, actionID, err := f.run(t, handler)
	if err != nil {
		t.Fatalf("RunAction: %v", err)
	}
	authorizer := NewAccessVerificationAuthorizer(f.engine, f.reg)
	now := time.Now().UTC()
	valid := validRuntimeObservation(created.ID, actionID, now, 1)
	if err := authorizer.AuthorizeVerification(ctx, valid); err != nil {
		t.Fatalf("just-completed real invocation should be verifiable: %v", err)
	}
	// Directly calling the exported service method with fabricated coordinates must fail closed and leave the credential untouched.
	forged := valid
	forged.ExecutionID = "exec-forged"
	forged.ActionID = "action-forged"
	forged.CredentialID = f.credential.ID
	if _, err := f.service.RecordVerification(ctx, forged); err == nil {
		t.Fatal("forged execution/action verification was accepted")
	}
	variants := []struct {
		name   string
		mutate func(*accessapi.VerificationObservation)
	}{
		{"wrong project", func(o *accessapi.VerificationObservation) { o.ProjectID = "project-other" }},
		{"unknown execution", func(o *accessapi.VerificationObservation) { o.ExecutionID = "exec-other" }},
		{"action from nowhere", func(o *accessapi.VerificationObservation) { o.ActionID = "action-other" }},
		{"unregistered module", func(o *accessapi.VerificationObservation) {
			o.Source.ModuleID = "forged.module"
			o.Source.ID = "forged.module:synthetic.verify.readonly"
			o.Source.ModulePath = []string{"forged.module"}
		}},
		{"capability not declared by module", func(o *accessapi.VerificationObservation) {
			o.Source.CapabilityID = "synthetic.verify.write"
			o.Source.ID = "synthetic.verify:synthetic.verify.write"
		}},
		{"forged source title", func(o *accessapi.VerificationObservation) { o.Source.Title = "Forged" }},
		{"forged source version", func(o *accessapi.VerificationObservation) { o.Source.Version = "9.9.9" }},
		{"forged module path", func(o *accessapi.VerificationObservation) { o.Source.ModulePath = []string{"synthetic.verify"} }},
		{"observation before invocation", func(o *accessapi.VerificationObservation) { o.ObservedAt = now.Add(-time.Hour) }},
	}
	for _, variant := range variants {
		candidate := valid
		variant.mutate(&candidate)
		if err := authorizer.AuthorizeVerification(ctx, candidate); err == nil {
			t.Fatalf("%s: authorizer accepted forged context", variant.name)
		}
	}
	// A pending action that never ran has no trusted invocation context.
	pending, err := f.engine.CreateExecution(ctx, runtime.CreateOptions{Type: "collection", Title: "pending", ProjectID: "project-synthetic-runtime"})
	if err != nil {
		t.Fatal(err)
	}
	pendingObservation := valid
	pendingObservation.ExecutionID = pending.ID
	pendingObservation.ActionID = pending.Stages[0].Tasks[0].Actions[0].ID
	if err := authorizer.AuthorizeVerification(ctx, pendingObservation); err == nil {
		t.Fatal("authorizer accepted a pending action with no invocation context")
	}
	stored, err := f.memory.GetCredential(ctx, "project-synthetic-runtime", f.credential.ID)
	if err != nil || stored.ReadonlyStatus != accessapi.ReadonlyStatusUsable || stored.MaterialRevision != 1 || stored.FailureCategory != "" {
		t.Fatalf("forged attempts changed credential: %+v err=%v", stored, err)
	}
	// The completed window is bounded; after the grace period the same context is rejected.
	authorizerImpl, ok := authorizer.(*accessVerificationAuthorizer)
	if !ok {
		t.Fatal("unexpected authorizer implementation")
	}
	originalNow := authorizerImpl.now
	authorizerImpl.now = func() time.Time { return time.Now().UTC().Add(2 * verificationAuthorizerGrace) }
	defer func() { authorizerImpl.now = originalNow }()
	if err := authorizer.AuthorizeVerification(ctx, valid); err == nil || !strings.Contains(err.Error(), "no longer in a verifiable context") {
		t.Fatalf("expired completed context err = %v", err)
	}
}
