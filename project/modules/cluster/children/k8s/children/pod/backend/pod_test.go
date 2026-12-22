package backend

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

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

func joined(call []string) string { return strings.Join(call, " ") }

const podList = `{"items":[
  {"metadata":{"name":"api-1","namespace":"prod"},"spec":{"nodeName":"n1","containers":[{"name":"app","image":"repo/api:1.2.3"}]},"status":{"phase":"Running","podIP":"10.1.0.5","containerStatuses":[{"name":"app","ready":true,"restartCount":2}]}},
  {"metadata":{"name":"job-1","namespace":"batch"},"spec":{"nodeName":"n2","containers":[{"name":"worker","image":"repo/worker:2.0"}]},"status":{"phase":"Failed","containerStatuses":[{"name":"worker","ready":false,"restartCount":0}]}}
]}`

func TestPodStatusParsesAndSelectsNamespace(t *testing.T) {
	runner := &fakeRunner{output: podList}
	result, err := NewStatusHandler(runner).Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"namespace":"prod","cluster_id":"c1"}`)})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	rows, ok := result.Output.([]PodStatus)
	if !ok || len(rows) != 2 {
		t.Fatalf("rows = %+v", result.Output)
	}
	if rows[0].Name != "api-1" || rows[0].Phase != "Running" || rows[0].Ready != 1 || rows[0].Restarts != 2 || rows[0].ClusterID != "c1" {
		t.Fatalf("unexpected row: %+v", rows[0])
	}
	if !strings.Contains(joined(runner.calls[0]), "-n prod") || !strings.Contains(joined(runner.calls[0]), "-o json") {
		t.Fatalf("unexpected args: %v", runner.calls[0])
	}
	if !strings.Contains(result.Summary, "not_running=1") {
		t.Fatalf("summary = %q", result.Summary)
	}
}

func TestPodStatusAllNamespaces(t *testing.T) {
	runner := &fakeRunner{output: podList}
	if _, err := NewStatusHandler(runner).Handle(context.Background(), capapi.Request{}); err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if !strings.Contains(joined(runner.calls[0]), "--all-namespaces") {
		t.Fatalf("args = %v", runner.calls[0])
	}
}
