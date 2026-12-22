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
  {"metadata":{"name":"api-1","namespace":"prod"},"spec":{"containers":[{"name":"app","image":"repo/api:1.2.3"}]}},
  {"metadata":{"name":"api-2","namespace":"prod"},"spec":{"containers":[{"name":"app","image":"repo/api:1.2.3"},{"name":"job","image":"repo/job:9"}]}}
]}`

func TestImageSummaryAggregates(t *testing.T) {
	runner := &fakeRunner{output: podList}
	result, err := NewSummaryHandler(runner).Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{}`)})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	rows, ok := result.Output.([]ImageSummary)
	if !ok || len(rows) != 2 {
		t.Fatalf("rows = %+v", result.Output)
	}
	if rows[0].Image != "repo/api:1.2.3" || rows[0].Count != 2 || len(rows[0].Pods) != 2 {
		t.Fatalf("unexpected top image: %+v", rows[0])
	}
	if rows[1].Image != "repo/job:9" || rows[1].Count != 1 {
		t.Fatalf("unexpected second image: %+v", rows[1])
	}
	if !strings.Contains(joined(runner.calls[0]), "--all-namespaces") {
		t.Fatalf("args = %v", runner.calls[0])
	}
	if result.Summary != "images=2 pods=2" {
		t.Fatalf("summary = %q", result.Summary)
	}
}

func joined(call []string) string { return strings.Join(call, " ") }
