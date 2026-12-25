package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

type fakeHandler struct {
	result   capapi.Result
	err      error
	progress []int
	seen     capapi.Request
}

func (f *fakeHandler) Handle(_ context.Context, request capapi.Request) (capapi.Result, error) {
	f.seen = request
	if request.Progress != nil {
		request.Progress(20, "a")
		request.Progress(60, "b")
	}
	return f.result, f.err
}

type fakeAudit struct {
	records []AuditRecord
}

func (f *fakeAudit) RecordAudit(_ context.Context, record AuditRecord) error {
	f.records = append(f.records, record)
	return nil
}

type fakeLookup struct {
	handler capapi.Handler
	id      string
}

func (f fakeLookup) Lookup(capabilityID string) (capapi.Handler, bool) {
	if capabilityID != f.id {
		return nil, false
	}
	return f.handler, true
}

func newRunEngine(t *testing.T, handler capapi.Handler, capabilityID string) (*Engine, *Execution) {
	t.Helper()
	engine := NewEngine()
	engine.SetHandlers(fakeLookup{handler: handler, id: capabilityID})
	created, err := engine.CreateExecution(context.Background(), CreateOptions{Type: "inspection", Title: "demo"})
	if err != nil {
		t.Fatalf("CreateExecution: %v", err)
	}
	return engine, created
}

func onlyActionID(value *Execution) string {
	return value.Stages[0].Tasks[0].Actions[0].ID
}

func TestRunActionSuccessUpdatesFourLayers(t *testing.T) {
	handler := &fakeHandler{result: capapi.Result{Output: "x", Summary: "done", Artifacts: []string{"artifact-1"}}}
	engine, created := newRunEngine(t, handler, "server.bmc.inventory")
	audit := &fakeAudit{}
	engine.SetAudit(audit)
	events, cancel, err := engine.Subscribe(created.ID)
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	defer cancel()
	err = engine.RunAction(context.Background(), ActionRequest{
		ExecutionID:  created.ID,
		ActionID:     onlyActionID(created),
		ModuleID:     "server.bmc",
		Actor:        "alice",
		CapabilityID: "server.bmc.inventory",
		Input:        json.RawMessage(`{"host":"10.0.0.1"}`),
		Timeout:      2 * time.Second,
		Attempt:      1,
		MaxAttempts:  1,
	})
	if err != nil {
		t.Fatalf("RunAction: %v", err)
	}
	got, ok := engine.GetExecution(context.Background(), created.ID)
	if !ok {
		t.Fatal("execution missing")
	}
	if got.Status != StatusSuccess || got.Progress != 100 || got.OutputSummary != "done" {
		t.Fatalf("execution = %+v", got)
	}
	action := got.Stages[0].Tasks[0].Actions[0]
	if action.Status != StatusSuccess || action.Progress != 100 || action.OutputRef != "artifact-1" || action.FinishedAt == nil {
		t.Fatalf("action = %+v", action)
	}
	if handler.seen.ExecutionID != created.ID || handler.seen.CapabilityID != "server.bmc.inventory" || handler.seen.Attempt != 1 {
		t.Fatalf("handler request = %+v", handler.seen)
	}
	if handler.seen.ModuleID != "server.bmc" {
		t.Fatalf("module id = %q, want server.bmc", handler.seen.ModuleID)
	}
	if len(audit.records) != 2 || audit.records[0].Action != "capability.started" || audit.records[1].Action != "capability.succeeded" {
		t.Fatalf("audit = %+v", audit.records)
	}
	if audit.records[1].Actor != "alice" || audit.records[1].ExecutionID != created.ID {
		t.Fatalf("audit record = %+v", audit.records[1])
	}
	var progress []int
	for {
		select {
		case event := <-events:
			if event.Progress > 0 && event.Progress < 100 {
				progress = append(progress, event.Progress)
			}
			if event.Progress == 100 {
				if len(progress) != 2 || progress[0] != 20 || progress[1] != 60 {
					t.Fatalf("progress events = %v, want [20 60]", progress)
				}
				return
			}
		case <-time.After(time.Second):
			t.Fatalf("no terminal event, progress = %v", progress)
		}
	}
}

func TestRunActionFailureMarksAllLayers(t *testing.T) {
	handler := &fakeHandler{err: errors.New("ipmitool failed")}
	engine, created := newRunEngine(t, handler, "server.bmc.inventory")
	err := engine.RunAction(context.Background(), ActionRequest{
		ExecutionID: created.ID, ActionID: onlyActionID(created), CapabilityID: "server.bmc.inventory",
	})
	if err == nil {
		t.Fatal("expected failure")
	}
	got, _ := engine.GetExecution(context.Background(), created.ID)
	if got.Status != StatusFailed || got.ErrorMessage != "ipmitool failed" {
		t.Fatalf("execution = %+v", got)
	}
	action := got.Stages[0].Tasks[0].Actions[0]
	if action.Status != StatusFailed || action.ErrorMessage != "ipmitool failed" {
		t.Fatalf("action = %+v", action)
	}
}

func TestRunActionReportsUnknownCapabilityAndAction(t *testing.T) {
	engine, created := newRunEngine(t, &fakeHandler{}, "server.bmc.inventory")
	if err := engine.RunAction(context.Background(), ActionRequest{ExecutionID: created.ID, ActionID: onlyActionID(created), CapabilityID: "missing.cap"}); err == nil {
		t.Fatal("unknown capability must fail")
	}
	if err := engine.RunAction(context.Background(), ActionRequest{ExecutionID: created.ID, ActionID: "nope", CapabilityID: "server.bmc.inventory"}); err == nil {
		t.Fatal("unknown action must fail")
	}
}

func TestRunActionWithoutRegistryFails(t *testing.T) {
	engine := NewEngine()
	created, err := engine.CreateExecution(context.Background(), CreateOptions{Type: "inspection", Title: "demo"})
	if err != nil {
		t.Fatalf("CreateExecution: %v", err)
	}
	if err := engine.RunAction(context.Background(), ActionRequest{ExecutionID: created.ID, ActionID: onlyActionID(created), CapabilityID: "x.y"}); err == nil {
		t.Fatal("missing registry must fail")
	}
}
