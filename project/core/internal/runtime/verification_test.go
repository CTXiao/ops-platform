package runtime

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

type verificationLookup struct {
	id      string
	handler capapi.Handler
}

func (l verificationLookup) Lookup(capabilityID string) (capapi.Handler, bool) {
	if capabilityID == l.id {
		return l.handler, true
	}
	return nil, false
}

type capturedVerification struct {
	projectID, moduleID, capabilityID, executionID, actionID string
	observedAt                                               time.Time
	outcome                                                  capapi.VerificationOutcome
}

type fakeVerificationRecorder struct {
	calls []capturedVerification
	err   error
}

func (r *fakeVerificationRecorder) RecordCredentialVerification(_ context.Context, projectID, moduleID, capabilityID, executionID, actionID string, observedAt time.Time, outcome capapi.VerificationOutcome) error {
	r.calls = append(r.calls, capturedVerification{projectID: projectID, moduleID: moduleID, capabilityID: capabilityID, executionID: executionID, actionID: actionID, observedAt: observedAt, outcome: outcome})
	return r.err
}

type verificationSinkHandler struct {
	engine       *Engine
	seen         capapi.Request
	outcome      capapi.VerificationOutcome
	submit       bool
	invocation   VerificationInvocation
	invocationOK bool
}

func (h *verificationSinkHandler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	h.seen = request
	if h.engine != nil {
		h.invocation, h.invocationOK = h.engine.GetVerificationInvocation(request.ExecutionID, request.ActionID)
	}
	if request.Verification == nil {
		return capapi.Result{Summary: "no verification sink"}, nil
	}
	if h.submit {
		if err := request.Verification.RecordVerification(ctx, h.outcome); err != nil {
			return capapi.Result{}, err
		}
	}
	return capapi.Result{Summary: "verification sink tested"}, nil
}

func newVerificationRuntime(t *testing.T, projectID string, recorder VerificationRecorder, handler capapi.Handler) (*Engine, *Execution, string) {
	t.Helper()
	engine := NewEngine()
	engine.SetHandlers(verificationLookup{id: "synthetic.verify.readonly", handler: handler})
	if recorder != nil {
		engine.SetVerificationRecorder(recorder)
	}
	created, err := engine.CreateExecution(context.Background(), CreateOptions{Type: "inspection", Title: "synthetic verification", ProjectID: projectID})
	if err != nil {
		t.Fatalf("CreateExecution: %v", err)
	}
	return engine, created, created.Stages[0].Tasks[0].Actions[0].ID
}

func TestRunActionInjectsRuntimeStampedVerificationSink(t *testing.T) {
	ctx := context.Background()
	projectID := "project-synthetic-runtime"
	outcome := capapi.VerificationOutcome{
		CredentialID: "cred-synthetic-runtime", MaterialRevision: 7, Success: true,
		Limitations: []string{"read_only_subset"}, AuthProtocol: "password", TransportProtocol: "ssh",
		PermissionLevel: "readonly", Applicability: []string{"module:synthetic.verify", "protocol:ssh"},
	}
	recorder := &fakeVerificationRecorder{}
	handler := &verificationSinkHandler{submit: true, outcome: outcome}
	engine, created, actionID := newVerificationRuntime(t, projectID, recorder, handler)
	handler.engine = engine
	before := time.Now().UTC()
	if err := engine.RunAction(ctx, ActionRequest{ExecutionID: created.ID, ActionID: actionID, ModuleID: "synthetic.verify", CapabilityID: "synthetic.verify.readonly", Input: []byte(`{}`)}); err != nil {
		t.Fatalf("RunAction: %v", err)
	}
	after := time.Now().UTC()
	if handler.seen.Verification == nil {
		t.Fatal("runtime did not inject a verification sink")
	}
	if handler.seen.ModuleID != "synthetic.verify" || handler.seen.CapabilityID != "synthetic.verify.readonly" || handler.seen.ExecutionID != created.ID || handler.seen.ActionID != actionID {
		t.Fatalf("handler request coordinates = %+v", handler.seen)
	}
	if len(recorder.calls) != 1 {
		t.Fatalf("recorder calls = %d, want 1", len(recorder.calls))
	}
	call := recorder.calls[0]
	if call.projectID != projectID || call.moduleID != "synthetic.verify" || call.capabilityID != "synthetic.verify.readonly" || call.executionID != created.ID || call.actionID != actionID {
		t.Fatalf("recorder was not stamped with runtime coordinates: %+v", call)
	}
	if call.observedAt.IsZero() || call.observedAt.Before(before.Add(-time.Millisecond)) || call.observedAt.After(after.Add(time.Millisecond)) {
		t.Fatalf("observedAt = %v outside [%v, %v]", call.observedAt, before, after)
	}
	if !reflect.DeepEqual(call.outcome, outcome) {
		t.Fatalf("outcome = %+v, want %+v", call.outcome, outcome)
	}
	if !handler.invocationOK || handler.invocation.ProjectID != projectID || handler.invocation.ModuleID != "synthetic.verify" || handler.invocation.CapabilityID != "synthetic.verify.readonly" || handler.invocation.ExecutionID != created.ID || handler.invocation.ActionID != actionID || handler.invocation.Status != StatusRunning || handler.invocation.StartedAt.IsZero() || handler.invocation.FinishedAt != nil {
		t.Fatalf("running invocation context = %+v ok=%v", handler.invocation, handler.invocationOK)
	}
	finishedInvocation, ok := engine.GetVerificationInvocation(created.ID, actionID)
	if !ok || finishedInvocation.Status != StatusSuccess || finishedInvocation.FinishedAt == nil || finishedInvocation.ProjectID != projectID || finishedInvocation.ModuleID != "synthetic.verify" || finishedInvocation.CapabilityID != "synthetic.verify.readonly" {
		t.Fatalf("finished invocation context = %+v ok=%v", finishedInvocation, ok)
	}
}

func TestRunActionOmitsVerificationSinkWhenUnwiredOrProjectEmpty(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name       string
		projectID  string
		withRecord bool
	}{
		{"recorder nil", "project-synthetic", false},
		{"project empty", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var recorder *fakeVerificationRecorder
			if tc.withRecord {
				recorder = &fakeVerificationRecorder{}
			}
			handler := &verificationSinkHandler{}
			var engineArg VerificationRecorder
			if recorder != nil {
				engineArg = recorder
			}
			engine, created, actionID := newVerificationRuntime(t, tc.projectID, engineArg, handler)
			if err := engine.RunAction(ctx, ActionRequest{ExecutionID: created.ID, ActionID: actionID, ModuleID: "synthetic.verify", CapabilityID: "synthetic.verify.readonly"}); err != nil {
				t.Fatalf("RunAction: %v", err)
			}
			if handler.seen.Verification != nil {
				t.Fatalf("verification sink injected for %s", tc.name)
			}
			if recorder != nil && len(recorder.calls) != 0 {
				t.Fatalf("recorder unexpectedly called: %+v", recorder.calls)
			}
			if _, ok := engine.GetVerificationInvocation(created.ID, actionID); ok && tc.projectID == "" {
				t.Fatal("empty-project action should not have a verifiable invocation context")
			}
		})
	}
}

func TestRunActionPropagatesVerificationSinkFailureWithoutRawOutcome(t *testing.T) {
	ctx := context.Background()
	recorder := &fakeVerificationRecorder{err: errors.New("synthetic recorder rejected outcome")}
	marker := "SYNTHETIC_RAW_ERROR_MARKER"
	outcome := capapi.VerificationOutcome{CredentialID: "cred-synthetic", MaterialRevision: 1, Limitations: []string{marker}}
	handler := &verificationSinkHandler{submit: true, outcome: outcome}
	engine, created, actionID := newVerificationRuntime(t, "project-synthetic", recorder, handler)
	err := engine.RunAction(ctx, ActionRequest{ExecutionID: created.ID, ActionID: actionID, ModuleID: "synthetic.verify", CapabilityID: "synthetic.verify.readonly"})
	if err == nil || err.Error() != "synthetic recorder rejected outcome" {
		t.Fatalf("RunAction error = %v", err)
	}
	if strings.Contains(err.Error(), marker) || strings.Contains(err.Error(), "cred-synthetic") {
		t.Fatalf("sink failure exposed outcome data: %v", err)
	}
	if len(recorder.calls) != 1 || recorder.calls[0].outcome.Limitations[0] != marker {
		t.Fatalf("recorder should receive the opaque outcome untouched and fail once: %+v", recorder.calls)
	}
	finishedInvocation, ok := engine.GetVerificationInvocation(created.ID, actionID)
	if !ok || finishedInvocation.Status != StatusFailed || finishedInvocation.FinishedAt == nil {
		t.Fatalf("failed invocation context = %+v ok=%v", finishedInvocation, ok)
	}
}
