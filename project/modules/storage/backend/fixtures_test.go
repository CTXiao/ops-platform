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
	syntheticProjectID  = "proj-synth-096"
	syntheticObservedAt = "2026-01-02T03:04:05Z"
)

func storageFixedNow() time.Time {
	return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
}

func okStorageObs(query, payload string) Observation {
	return Observation{Query: query, Status: StatusOK, Payload: json.RawMessage(payload), ObservedAt: syntheticObservedAt}
}

func storagePeerPayload() string {
	return `{
  "cluster_id": "synth-cluster-096",
  "version": "10.1",
  "release": "glusterfs-10.1-synth",
  "quorum": "quorate",
  "local": {"hostname": "canary-host-local.invalid", "ip": "192.0.2.10"},
  "peers": [
    {"uuid": "synth-peer-uuid-a", "state": "connected", "hostname": "canary-host-a.invalid", "ip": "192.0.2.11"},
    {"uuid": "synth-peer-uuid-b", "state": "connected", "hostname": "canary-host-b.invalid", "ip": "192.0.2.12"}
  ]
}`
}

func storageVolumePayload() string {
	return `{
  "cluster_id": "synth-cluster-096",
  "version": "10.1",
  "release": "glusterfs-10.1-synth",
  "password": "canary-secret-password",
  "config": "canary-raw-raw-config",
  "volumes": [
    {
      "uuid": "synth-volume-uuid-a",
      "name": "canary-business-volume-name",
      "type": "Replicate",
      "status": "Started",
      "replica_count": 2,
      "disperse_count": 0,
      "redundancy_count": 0,
      "bricks": [
        {"uuid": "synth-brick-uuid-a1", "path": "/srv/canary-business-path/brick-a1", "host": "canary-host-a.invalid", "ip": "192.0.2.11", "status": "up"},
        {"uuid": "synth-brick-uuid-a2", "path": "/srv/canary-business-path/brick-a2", "host": "canary-host-b.invalid", "ip": "192.0.2.12", "status": "up"}
      ]
    }
  ]
}`
}

func storageGaneshaPayload() string {
	return `{
  "version": "4.2",
  "release": "ganesha-4.2-synth",
  "raw_config": "canary-raw-ganesha-config",
  "clients": ["192.0.2.99"],
  "exports": [
    {"id": "synth-export-a", "path": "/srv/canary-nfs-export-a", "protocols": ["NFSv3", "NFSv4"], "access": ["192.0.2.0/24(rw)", "198.51.100.0/24(ro)"], "enabled": true},
    {"id": "synth-export-b", "path": "/srv/canary-nfs-export-b", "protocol": "NFSv3", "access": ["192.0.2.0/24(ro)"], "access_mode": "read_only", "enabled": false}
  ]
}`
}

func storageSambaPayload() string {
	return `{
  "version": "4.19",
  "release": "samba-4.19-synth",
  "raw_config": "canary-raw-samba-config",
  "shares": [
    {"name": "canary-samba-share-a", "kind": "filesystem", "protocol": "smb", "access": ["198.51.100.0/24(rw)"], "enabled": true, "machine": "canary-client-host.invalid"},
    {"name": "canary-samba-share-b", "kind": "print", "protocol": "cifs", "access_mode": "read_only", "enabled": true}
  ]
}`
}

func storageCTDBStatusPayload() string {
	return `{
  "cluster_id": "synth-ctdb-096",
  "version": "4.9",
  "release": "ctdb-4.9-synth",
  "quorate": true,
  "nodes": [
    {"uuid": "synth-ctdb-node-a", "pnn": 0, "role": "leader", "state": "ok", "hostname": "canary-host-a.invalid", "ip": "192.0.2.11"},
    {"uuid": "synth-ctdb-node-b", "pnn": 1, "role": "follower", "state": "ok", "hostname": "canary-host-b.invalid", "ip": "192.0.2.12"}
  ],
  "raw_status": "canary-raw-ctdb-status"
}`
}

func storageCTDBNodestatusPayload() string {
	return `{"cluster_id": "synth-ctdb-096", "nodes": [{"pnn": 0, "state": "ok"}, {"pnn": 1, "state": "ok"}]}`
}

func successStorageObservations() map[string]Observation {
	return map[string]Observation{
		QueryGlusterPeerList:   okStorageObs(QueryGlusterPeerList, storagePeerPayload()),
		QueryGlusterVolumeList: okStorageObs(QueryGlusterVolumeList, storageVolumePayload()),
		QueryCTDBStatus:        okStorageObs(QueryCTDBStatus, storageCTDBStatusPayload()),
		QueryCTDBNodestatus:    okStorageObs(QueryCTDBNodestatus, storageCTDBNodestatusPayload()),
		QueryGaneshaExportList: okStorageObs(QueryGaneshaExportList, storageGaneshaPayload()),
		QuerySambaShareList:    okStorageObs(QuerySambaShareList, storageSambaPayload()),
	}
}

type fakeStorageRunner struct {
	calls   []string
	results map[string]Observation
	errs    map[string]error
}

func (f *fakeStorageRunner) Run(_ context.Context, query string) (Observation, error) {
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

func newSuccessStorageRunner() *fakeStorageRunner {
	return &fakeStorageRunner{results: successStorageObservations()}
}

func runStorageInventory(t *testing.T, runner Runner) (Inventory, capapi.Result, error) {
	t.Helper()
	handler := NewInventoryHandler(runner)
	handler.Now = storageFixedNow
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

func inventoryJSON(t *testing.T, inventory Inventory) string {
	t.Helper()
	raw, err := json.Marshal(inventory)
	if err != nil {
		t.Fatalf("marshal inventory: %v", err)
	}
	return string(raw)
}

func objectsOfType(objects []Object, objectType string) []Object {
	out := make([]Object, 0)
	for _, object := range objects {
		if object.Type == objectType {
			out = append(out, object)
		}
	}
	return out
}

func queryResultFor(t *testing.T, inventory Inventory, query string) QueryResult {
	t.Helper()
	for _, result := range inventory.Queries {
		if result.Query == query {
			return result
		}
	}
	t.Fatalf("query result %q not found", query)
	return QueryResult{}
}

func assertQuery(t *testing.T, inventory Inventory, query, wantStatus, wantReason string) {
	t.Helper()
	result := queryResultFor(t, inventory, query)
	if result.Status != wantStatus || result.Reason != wantReason {
		t.Fatalf("query %s = %s/%s, want %s/%s", query, result.Status, result.Reason, wantStatus, wantReason)
	}
}

func assertNoCanaries(t *testing.T, text string, canaries []string) {
	t.Helper()
	for _, canary := range canaries {
		if strings.Contains(text, canary) {
			t.Fatalf("output leaked canary %q", canary)
		}
	}
}

var storageCanaries = []string{
	"canary-host", "192.0.2", "198.51.100", "canary-business", "/srv/", "canary-secret",
	"canary-raw", "synth-peer-uuid", "synth-volume-uuid", "synth-brick-uuid", "synth-export-a",
	"synth-export-b", "canary-samba", "synth-ctdb", "canary-client", "synth-cluster-096",
	"synth-profile", "canary-raw-ctdb-status", "synth-ctdb-node",
}

type captureStorageRegistry struct {
	ids      []string
	handlers map[string]capapi.Handler
}

func (c *captureStorageRegistry) Register(id string, handler capapi.Handler) error {
	c.ids = append(c.ids, id)
	if c.handlers == nil {
		c.handlers = map[string]capapi.Handler{}
	}
	c.handlers[id] = handler
	return nil
}
