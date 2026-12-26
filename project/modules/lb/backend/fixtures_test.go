package backend

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

const (
	syntheticProjectID  = "proj-synth-097"
	syntheticObservedAt = "2026-01-02T03:04:05Z"
)

func lbFixedNow() time.Time {
	return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
}

func okLBObs(query, payload string) Observation {
	return Observation{Query: query, Status: StatusOK, Payload: json.RawMessage(payload), ObservedAt: syntheticObservedAt}
}

func lbDPVSInstancePayload() string {
	return `{
  "product": "dpvs",
  "instance_id": "synth-dpvs-instance-a",
  "version": "1.9.0-synth",
  "state": "running",
  "capabilities": ["vs.list", "rs.list", "health.summary"],
  "processes": ["canary-process-dpvs"],
  "credentials": "canary-secret-dpvs"
}`
}

func lbDPVSVSPayload() string {
	return `{
  "product": "dpvs",
  "instance_id": "synth-dpvs-instance-a",
  "raw_reply": "canary-raw-reply-dpvs",
  "connections": [{"client": "198.51.100.77", "session": "canary-session-dpvs-conn"}],
  "virtual_services": [
    {
      "id": "synth-dpvs-vs-a",
      "address_family": "ipv4",
      "protocol": "tcp",
      "port": 18080,
      "scheduler": "wrr",
      "state": "up",
      "health": "healthy",
      "address": "198.51.100.10",
      "listeners": [
        {"id": "synth-dpvs-listener-a", "protocol": "tcp", "port": 18080, "state": "up", "address": "198.51.100.10", "session_id": "canary-session-dpvs-listener"}
      ]
    }
  ]
}`
}

func lbDPVSRSPayload() string {
	return `{
  "product": "dpvs",
  "instance_id": "synth-dpvs-instance-a",
  "session_table": [{"client": "198.51.100.77", "session_id": "canary-session-dpvs-table"}],
  "real_servers": [
    {"id": "synth-dpvs-rs-a1", "vs_id": "synth-dpvs-vs-a", "address": "198.51.100.21", "port": 28081, "weight": 100, "admin_state": "enabled", "state": "up", "health": "healthy", "health_check_result": "pass", "monitor_id": "synth-dpvs-monitor-a"},
    {"id": "synth-dpvs-rs-a2", "vs_id": "synth-dpvs-vs-a", "address": "198.51.100.22", "port": 28082, "weight": 50, "admin_state": "enabled", "state": "down", "health": "unhealthy", "health_check_result": "fail", "monitor_id": "synth-dpvs-monitor-a"}
  ]
}`
}

func lbDPVSHealthPayload() string {
	return `{
  "product": "dpvs",
  "instance_id": "synth-dpvs-instance-a",
  "health_checks": [
    {"id": "synth-dpvs-monitor-a", "vs_id": "synth-dpvs-vs-a", "type": "http", "interval_ms": 5000, "timeout_ms": 2000, "retries": 3, "state": "up", "private_key": "canary-private-key-dpvs"}
  ],
  "summary": {"healthy": 1, "unhealthy": 1, "unknown": 0},
  "sessions": [{"session_id": "canary-session-dpvs-health"}]
}`
}

func lbESLBInstancePayload() string {
	return `{
  "product": "eslb",
  "instance_id": "synth-eslb-instance-a",
  "version": "2.4.1-synth",
  "state": "degraded",
  "capabilities": ["vs.list", "rs.list", "health.summary"],
  "credentials": "canary-secret-eslb"
}`
}

func lbESLBVSPayload() string {
	return `{
  "product": "eslb",
  "instance_id": "synth-eslb-instance-a",
  "virtual_services": [
    {
      "id": "synth-eslb-vs-a",
      "address_family": "ipv6",
      "protocol": "udp",
      "port": 15353,
      "scheduler": "rr",
      "state": "up",
      "health": "healthy",
      "address": "203.0.113.10",
      "listeners": [
        {"id": "synth-eslb-listener-a", "protocol": "udp", "port": 15353, "state": "up", "address": "203.0.113.10"}
      ]
    }
  ]
}`
}

func lbESLBRSListPayload() string {
	return `{
  "product": "eslb",
  "instance_id": "synth-eslb-instance-a",
  "connection_table": [{"client": "203.0.113.77", "session_id": "canary-session-eslb"}],
  "real_servers": [
    {"id": "synth-eslb-rs-a1", "vs_id": "synth-eslb-vs-a", "address": "203.0.113.21", "port": 29091, "weight": 10, "admin_state": "enabled", "state": "up", "health": "healthy", "health_check": {"type": "tcp", "result": "pass"}, "monitor_id": "synth-eslb-monitor-a"},
    {"id": "synth-eslb-rs-a2", "vs_id": "synth-eslb-vs-a", "address": "203.0.113.22", "port": 29092, "weight": 0, "admin_state": "disabled", "state": "down", "health": "unhealthy", "health_check_result": "fail", "monitor_id": "synth-eslb-monitor-a"}
  ]
}`
}

func lbESLBHealthPayload() string {
	return `{
  "product": "eslb",
  "instance_id": "synth-eslb-instance-a",
  "health_checks": [
    {"id": "synth-eslb-monitor-a", "vs_id": "synth-eslb-vs-a", "type": "tcp", "interval_ms": 3000, "timeout_ms": 1000, "retries": 2, "state": "up", "private_key": "canary-private-key-eslb"}
  ],
  "summary": {"healthy": 1, "unhealthy": 1, "unknown": 0}
}`
}

func successLBObservations() map[string]Observation {
	return map[string]Observation{
		QueryDPVSInstanceStatus: okLBObs(QueryDPVSInstanceStatus, lbDPVSInstancePayload()),
		QueryDPVSVSList:         okLBObs(QueryDPVSVSList, lbDPVSVSPayload()),
		QueryDPVSRSList:         okLBObs(QueryDPVSRSList, lbDPVSRSPayload()),
		QueryDPVSHealthSummary:  okLBObs(QueryDPVSHealthSummary, lbDPVSHealthPayload()),
		QueryESLBInstanceStatus: okLBObs(QueryESLBInstanceStatus, lbESLBInstancePayload()),
		QueryESLBVSList:         okLBObs(QueryESLBVSList, lbESLBVSPayload()),
		QueryESLBRSList:         okLBObs(QueryESLBRSList, lbESLBRSListPayload()),
		QueryESLBHealthSummary:  okLBObs(QueryESLBHealthSummary, lbESLBHealthPayload()),
	}
}

type fakeLBRunner struct {
	calls   []string
	results map[string]Observation
	errs    map[string]error
}

func (f *fakeLBRunner) Run(_ context.Context, query string) (Observation, error) {
	f.calls = append(f.calls, query)
	if f.errs != nil {
		if err, ok := f.errs[query]; ok {
			return Observation{}, err
		}
	}
	if f.results != nil {
		if obs, ok := f.results[query]; ok {
			if obs.Query == "" {
				obs.Query = query
			}
			if obs.ObservedAt == "" {
				obs.ObservedAt = syntheticObservedAt
			}
			return obs, nil
		}
	}
	return Observation{Query: query, Status: StatusUnavailable, Reason: "not_observed"}, nil
}

func newSuccessLBRunner() *fakeLBRunner {
	return &fakeLBRunner{results: successLBObservations()}
}

func runLBInventory(t *testing.T, runner Runner) (Inventory, capapi.Result, error) {
	t.Helper()
	handler := NewInventoryHandler(runner)
	handler.Now = lbFixedNow
	input, err := json.Marshal(InventoryInput{ProjectID: syntheticProjectID})
	if err != nil {
		t.Fatalf("marshal input: %v", err)
	}
	result, err := handler.Handle(context.Background(), capapi.Request{Input: input})
	if err != nil {
		return Inventory{}, result, err
	}
	inventory, ok := result.Output.(Inventory)
	if !ok {
		t.Fatalf("output type = %T, want Inventory", result.Output)
	}
	return inventory, result, nil
}

func lbInventoryJSON(t *testing.T, inventory Inventory) string {
	t.Helper()
	raw, err := json.Marshal(inventory)
	if err != nil {
		t.Fatalf("marshal inventory: %v", err)
	}
	return string(raw)
}

func lbObjectsOfType(objects []Object, objectType string) []Object {
	out := make([]Object, 0)
	for _, object := range objects {
		if object.Type == objectType {
			out = append(out, object)
		}
	}
	return out
}

func lbQueryResult(t *testing.T, inventory Inventory, query string) QueryResult {
	t.Helper()
	for _, result := range inventory.Queries {
		if result.Query == query {
			return result
		}
	}
	t.Fatalf("query result %q not found", query)
	return QueryResult{}
}

func assertLBQuery(t *testing.T, inventory Inventory, query, wantStatus, wantReason string) {
	t.Helper()
	result := lbQueryResult(t, inventory, query)
	if result.Status != wantStatus || result.Reason != wantReason {
		t.Fatalf("query %s = %s/%s, want %s/%s", query, result.Status, result.Reason, wantStatus, wantReason)
	}
}

func assertLBNoCanaries(t *testing.T, text string) {
	t.Helper()
	for _, canary := range lbCanaries {
		if strings.Contains(text, canary) {
			t.Fatalf("output leaked canary %q", canary)
		}
	}
}

var lbCanaries = []string{
	"canary", "198.51.100", "203.0.113", "synth-dpvs", "synth-eslb",
	"28081", "28082", "29091", "29092", "session_table", "connection_table",
	"private_key", "canary-session", "canary-private-key", "canary-secret",
	"canary-raw", "canary-process", "synth-eslb-rs", "synth-dpvs-rs",
}

type captureLBRegistry struct {
	ids      []string
	handlers map[string]capapi.Handler
}

func (c *captureLBRegistry) Register(id string, handler capapi.Handler) error {
	c.ids = append(c.ids, id)
	if c.handlers == nil {
		c.handlers = map[string]capapi.Handler{}
	}
	c.handlers[id] = handler
	return nil
}
