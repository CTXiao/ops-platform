package backend

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

type fakeRunner struct {
	calls  [][]string
	output string
}

func (f *fakeRunner) Run(_ context.Context, args ...string) ([]byte, error) {
	f.calls = append(f.calls, append([]string(nil), args...))
	return []byte(f.output), nil
}

func fixedHandler(runner *fakeRunner) *ReplaceHandler {
	handler := NewReplaceHandler(runner)
	handler.Now = func() time.Time { return time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC) }
	return handler
}

func TestReplacePatchesAndRollsOut(t *testing.T) {
	runner := &fakeRunner{output: `{"metadata":{"name":"tls"}}`}
	result, err := fixedHandler(runner).Handle(context.Background(), capapi.Request{
		Input: json.RawMessage(`{"namespace":"prod","name":"tls","new_secret":"vault://kv/prod/tls-2026","workload":"api"}`),
	})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	plan, ok := result.Output.(Plan)
	if !ok || !plan.Patched || !plan.RolledOut {
		t.Fatalf("plan = %+v", result.Output)
	}
	if plan.SecretRef == "vault://kv/prod/tls-2026" {
		t.Fatalf("secret reference must be masked: %q", plan.SecretRef)
	}
	if len(runner.calls) != 3 {
		t.Fatalf("calls = %d", len(runner.calls))
	}
	if !strings.Contains(joined(runner.calls[0]), "get secret tls -n prod") {
		t.Fatalf("get args = %v", runner.calls[0])
	}
	if !strings.Contains(joined(runner.calls[1]), "patch secret tls -n prod") {
		t.Fatalf("patch args = %v", runner.calls[1])
	}
	if !strings.Contains(joined(runner.calls[2]), "rollout restart deployment/api -n prod") {
		t.Fatalf("rollout args = %v", runner.calls[2])
	}
	for _, call := range runner.calls {
		if strings.Contains(joined(call), "tls-2026") {
			t.Fatalf("raw secret leaked into args: %v", call)
		}
	}
}

func TestReplaceRejectsRawSecret(t *testing.T) {
	runner := &fakeRunner{}
	_, err := fixedHandler(runner).Handle(context.Background(), capapi.Request{
		Input: json.RawMessage(`{"namespace":"prod","name":"tls","new_secret":"-----BEGIN CERTIFICATE-----"}`),
	})
	if err == nil || !strings.Contains(err.Error(), "must be a reference") {
		t.Fatalf("want reference error, got %v", err)
	}
	if len(runner.calls) != 0 {
		t.Fatalf("no kubectl call expected, got %v", runner.calls)
	}
}

func TestReplaceRequiresFields(t *testing.T) {
	runner := &fakeRunner{}
	_, err := fixedHandler(runner).Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"namespace":"prod"}`)})
	if err == nil || !strings.Contains(err.Error(), "required") {
		t.Fatalf("want required error, got %v", err)
	}
}

func joined(call []string) string { return strings.Join(call, " ") }
