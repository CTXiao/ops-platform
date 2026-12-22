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

const podList = `{"items":[
  {"metadata":{"name":"api-1","namespace":"prod"},"spec":{"containers":[{"name":"app","image":"repo/api:1.2.3"},{"name":"sidecar","image":"repo/proxy:0.9"}]},"status":{"phase":"Running","containerStatuses":[{"name":"app","image":"repo/api:1.2.3","ready":true,"restartCount":1}]}}
]}`

func TestContainerInfoParses(t *testing.T) {
	runner := &fakeRunner{output: podList}
	result, err := NewInfoHandler(runner).Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"namespace":"prod","cluster_id":"c1"}`)})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	rows, ok := result.Output.([]ContainerInfo)
	if !ok || len(rows) != 2 {
		t.Fatalf("rows = %+v", result.Output)
	}
	if rows[0].Pod != "api-1" || rows[0].Name != "app" || !rows[0].Ready || rows[0].Restarts != 1 || rows[0].ClusterID != "c1" {
		t.Fatalf("unexpected first row: %+v", rows[0])
	}
	if rows[1].Name != "sidecar" || rows[1].Ready {
		t.Fatalf("unexpected second row: %+v", rows[1])
	}
	if !strings.Contains(joined(runner.calls[0]), "-n prod") {
		t.Fatalf("args = %v", runner.calls[0])
	}
	if result.Summary != "containers=2" {
		t.Fatalf("summary = %q", result.Summary)
	}
}

func joined(call []string) string { return strings.Join(call, " ") }
