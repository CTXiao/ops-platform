package backend

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

const (
	testProject      = "synth-project-094"
	testToken        = "synthetic-token-094-not-real"
	testRegion       = "synth-region-a"
	testCredentialID = "synth-cred-094"
)

func fixedSyntheticClock() time.Time {
	return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
}

type recordedRequest struct {
	Method            string
	Path              string
	RawQuery          string
	Token             string
	ProjectHeader     string
	AllProjectsHeader string
	ContentLength     int64
}

type syntheticOpenStack struct {
	t        *testing.T
	server   *httptest.Server
	mu       sync.Mutex
	requests []recordedRequest
	routes   map[string]http.HandlerFunc
}

func (s *syntheticOpenStack) override(path string, handler http.HandlerFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.routes[path] = handler
}

func (s *syntheticOpenStack) requestSnapshot() []recordedRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]recordedRequest(nil), s.requests...)
}

func (s *syntheticOpenStack) requestCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.requests)
}

func writeSyntheticJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

func statusOnly(code int) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(code)
	}
}

func pagedHandler(field string, items []map[string]any, idKey string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		limit := 200
		if raw := query.Get("limit"); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil && n > 0 {
				limit = n
			}
		}
		start := 0
		if marker := query.Get("marker"); marker != "" {
			start = len(items)
			for index, item := range items {
				if idValue, ok := item[idKey].(string); ok && idValue == marker {
					start = index + 1
					break
				}
			}
		}
		end := start + limit
		if end > len(items) {
			end = len(items)
		}
		page := items[start:end]
		if page == nil {
			page = []map[string]any{}
		}
		writeSyntheticJSON(w, map[string]any{field: page})
	}
}

func (s *syntheticOpenStack) catalogDocument(omitTypes ...string) map[string]any {
	skip := map[string]bool{}
	for _, value := range omitTypes {
		skip[value] = true
	}
	services := []map[string]any{
		{"id": "synth-service-identity", "type": "identity", "name": "keystone", "endpoints": []any{map[string]any{"id": "synth-ep-identity", "interface": "public", "region": testRegion, "url": s.server.URL + "/identity"}}},
		{"id": "synth-service-compute", "type": "compute", "name": "nova", "endpoints": []any{map[string]any{"id": "synth-ep-compute", "interface": "public", "region": testRegion, "url": s.server.URL + "/compute"}}},
		{"id": "synth-service-network", "type": "network", "name": "neutron", "endpoints": []any{map[string]any{"id": "synth-ep-network", "interface": "public", "region": testRegion, "url": s.server.URL + "/network"}}},
		{"id": "synth-service-lb", "type": "load-balancer", "name": "octavia", "endpoints": []any{map[string]any{"id": "synth-ep-lb", "interface": "public", "region": testRegion, "url": s.server.URL + "/lb"}}},
		{"id": "synth-service-masakari", "type": "masakari", "name": "masakari", "endpoints": []any{map[string]any{"id": "synth-ep-masakari", "interface": "public", "region": testRegion, "url": s.server.URL + "/masakari"}}},
	}
	catalog := make([]any, 0, len(services))
	for _, service := range services {
		if skip[service["type"].(string)] {
			continue
		}
		catalog = append(catalog, service)
	}
	return map[string]any{"catalog": catalog}
}

func (s *syntheticOpenStack) setupDefaultRoutes() {
	s.routes["/v3/auth/catalog"] = func(w http.ResponseWriter, _ *http.Request) {
		writeSyntheticJSON(w, s.catalogDocument())
	}
	s.routes["/v3"] = func(w http.ResponseWriter, _ *http.Request) {
		writeSyntheticJSON(w, map[string]any{"version": map[string]any{"id": "v3.14", "status": "stable", "version": "3.14"}})
	}
	s.routes["/compute/"] = func(w http.ResponseWriter, _ *http.Request) {
		writeSyntheticJSON(w, map[string]any{"versions": []any{map[string]any{"id": "v2.1", "status": "CURRENT", "version": "2.1"}}})
	}
	s.routes["/network/"] = func(w http.ResponseWriter, _ *http.Request) {
		writeSyntheticJSON(w, map[string]any{"versions": []any{map[string]any{"id": "v2.0", "status": "CURRENT", "version": "2.0"}}})
	}
	s.routes["/lb/"] = func(w http.ResponseWriter, _ *http.Request) {
		writeSyntheticJSON(w, map[string]any{"versions": []any{map[string]any{"id": "v2.0", "status": "CURRENT", "version": "2.0"}}})
	}
	s.routes["/masakari/"] = func(w http.ResponseWriter, _ *http.Request) {
		writeSyntheticJSON(w, map[string]any{"versions": []any{map[string]any{"id": "v1.0", "status": "CURRENT", "version": "1.0"}}})
	}
	s.routes["/compute/v2.1/os-hypervisors/detail"] = func(w http.ResponseWriter, _ *http.Request) {
		writeSyntheticJSON(w, map[string]any{"hypervisors": hypervisorFixtures()})
	}
	s.routes["/compute/v2.1/servers/detail"] = pagedHandler("servers", instanceFixtures(), "id")
	s.routes["/network/v2.0/agents"] = pagedHandler("agents", agentFixtures(), "id")
	s.routes["/network/v2.0/networks"] = pagedHandler("networks", networkFixtures(), "id")
	s.routes["/network/v2.0/ports"] = pagedHandler("ports", portFixtures(), "id")
	s.routes["/lb/v2.0/lbaas/loadbalancers"] = pagedHandler("loadbalancers", loadBalancerFixtures(), "id")
	s.routes["/masakari/v1/"+testProject+"/hosts"] = pagedHandler("hosts", haHostFixtures(), "uuid")
	s.routes["/masakari/v1/"+testProject+"/notifications"] = pagedHandler("notifications", haAlertFixtures(), "id")
}

func newSyntheticOpenStack(t *testing.T, customize func(*syntheticOpenStack)) *syntheticOpenStack {
	t.Helper()
	s := &syntheticOpenStack{t: t, routes: map[string]http.HandlerFunc{}}
	s.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.requests = append(s.requests, recordedRequest{
			Method:            r.Method,
			Path:              r.URL.Path,
			RawQuery:          r.URL.RawQuery,
			Token:             r.Header.Get("X-Auth-Token"),
			ProjectHeader:     r.Header.Get("X-Project-Id"),
			AllProjectsHeader: r.Header.Get("X-Auth-All-Projects") + r.Header.Get("X-OpenStack-All-Projects"),
			ContentLength:     r.ContentLength,
		})
		handler := s.routes[r.URL.Path]
		s.mu.Unlock()
		if handler == nil {
			http.NotFound(w, r)
			return
		}
		handler(w, r)
	}))
	t.Cleanup(s.server.Close)
	s.setupDefaultRoutes()
	if customize != nil {
		customize(s)
	}
	return s
}

func hypervisorFixtures() []map[string]any {
	return []map[string]any{
		{
			"id": "synth-hv-id-a", "hypervisor_hostname": "synth-hv-host-secret-a", "hypervisor_type": "QEMU", "hypervisor_version": 8002000,
			"state": "up", "status": "enabled", "vcpus": 32, "vcpus_used": 8, "memory_mb": 131072, "memory_mb_used": 32768,
			"local_gb": 1000, "local_gb_used": 200, "running_vms": 2, "cpu_info": "SYNTH-CPU-INFO-MUST-NOT-LEAK",
			"service": map[string]any{"id": "synth-hv-service-id", "host": "synth-hv-host-secret-a"},
		},
		{
			"id": "synth-hv-id-b", "hypervisor_hostname": "synth-hv-host-secret-b", "hypervisor_type": "QEMU", "hypervisor_version": 8002000,
			"state": "down", "status": "disabled", "vcpus": 16, "vcpus_used": 4, "memory_mb": 65536, "memory_mb_used": 8192,
			"local_gb": 500, "local_gb_used": 50, "running_vms": 1, "cpu_info": "SYNTH-CPU-INFO-B-MUST-NOT-LEAK",
		},
	}
}

func instanceFixtures() []map[string]any {
	return []map[string]any{
		{
			"id": "synth-instance-id-1", "name": "synth-instance-secret-name-1", "status": "ACTIVE",
			"OS-EXT-SRV-ATTR:hypervisor_hostname": "synth-hv-host-secret-a", "OS-EXT-AZ:availability_zone": "synth-az-a",
			"flavor":    map[string]any{"id": "synth-flavor-id-1", "original_name": "SYNTH-FLAVOR-NAME", "vcpus": 2, "ram": 2048, "disk": 20},
			"addresses": map[string]any{"synth-net": []any{map[string]any{"addr": "198.51.100.77", "mac_addr": "02:00:00:00:00:77"}}},
			"metadata":  map[string]any{"secret": "SYNTH-METADATA-MUST-NOT-LEAK"}, "user_data": "SYNTH-USER-DATA-MUST-NOT-LEAK", "key_name": "SYNTH-KEY-NAME-MUST-NOT-LEAK",
		},
		{
			"id": "synth-instance-id-2", "name": "synth-instance-secret-name-2", "status": "SHUTOFF",
			"OS-EXT-SRV-ATTR:hypervisor_hostname": "synth-hv-host-secret-a", "OS-EXT-AZ:availability_zone": "synth-az-b",
			"flavor":   map[string]any{"id": "synth-flavor-id-2", "vcpus": 4, "ram": 4096, "disk": 40},
			"metadata": map[string]any{"note": "SYNTH-METADATA-2-MUST-NOT-LEAK"},
		},
		{
			"id": "synth-instance-id-3", "name": "synth-instance-secret-name-3", "status": "ERROR",
			"OS-EXT-SRV-ATTR:hypervisor_hostname": "synth-hv-host-secret-b", "OS-EXT-AZ:availability_zone": "synth-az-a",
			"flavor": map[string]any{"id": "synth-flavor-id-3", "vcpus": 1, "ram": 1024, "disk": 10},
		},
	}
}

func agentFixtures() []map[string]any {
	return []map[string]any{
		{"id": "synth-agent-id-1", "agent_type": "Open vSwitch agent", "host": "synth-agent-host-secret-a", "alive": true, "admin_state_up": true, "binary": "neutron-openvswitch-agent", "configurations": map[string]any{"bridge_mappings": "SYNTH-IFACE-MAP-SECRET"}},
		{"id": "synth-agent-id-2", "agent_type": "DHCP agent", "host": "synth-agent-host-secret-b", "alive": false, "admin_state_up": false, "binary": "neutron-dhcp-agent"},
	}
}

func networkFixtures() []map[string]any {
	return []map[string]any{
		{"id": "synth-network-id-1", "name": "synth-network-secret-name-1", "status": "ACTIVE", "admin_state_up": true, "shared": false, "router:external": false, "mtu": 1450, "subnets": []any{"synth-subnet-id-1", "synth-subnet-id-2"}, "tenant_id": "SYNTH-TENANT-SECRET", "provider:network_type": "vxlan", "provider:physical_network": "SYNTH-PHYS-SECRET"},
		{"id": "synth-network-id-2", "name": "synth-network-secret-name-2", "status": "DOWN", "admin_state_up": false, "shared": true, "router:external": true, "mtu": 1500, "subnets": []any{}},
	}
}

func portFixtures() []map[string]any {
	return []map[string]any{
		{"id": "synth-port-id-1", "network_id": "synth-network-id-1", "status": "ACTIVE", "admin_state_up": true, "fixed_ips": []any{map[string]any{"ip_address": "198.51.100.10", "subnet_id": "synth-subnet-id-1"}}, "mac_address": "02:00:00:00:00:10", "security_groups": []any{"synth-sg-1"}, "device_owner": "compute:nova", "binding:vnic_type": "normal"},
		{"id": "synth-port-id-2", "network_id": "synth-network-id-1", "status": "DOWN", "admin_state_up": false, "fixed_ips": []any{map[string]any{"ip_address": "198.51.100.11", "subnet_id": "synth-subnet-id-1"}}, "mac_address": "02:00:00:00:00:11", "security_groups": []any{}, "device_owner": "network:router_interface"},
		{"id": "synth-port-id-3", "network_id": "synth-network-id-2", "status": "ACTIVE", "admin_state_up": true, "fixed_ips": []any{}, "mac_address": "02:00:00:00:00:12", "security_groups": []any{"synth-sg-1", "synth-sg-2"}},
	}
}

func loadBalancerFixtures() []map[string]any {
	return []map[string]any{
		{"id": "synth-lb-id-1", "name": "synth-lb-secret-name-1", "provisioning_status": "ACTIVE", "operating_status": "ONLINE", "admin_state_up": true, "listeners": []any{map[string]any{"id": "synth-listener-secret-1"}}, "pools": []any{map[string]any{"id": "synth-pool-secret-1"}, map[string]any{"id": "synth-pool-secret-2"}}, "vip_address": "198.51.100.88", "vip_port_id": "synth-vip-port-secret", "provider": "amphora"},
		{"id": "synth-lb-id-2", "name": "synth-lb-secret-name-2", "provisioning_status": "PENDING_UPDATE", "operating_status": "DRAINING", "admin_state_up": false, "listeners": []any{}, "pools": []any{}, "vip_address": "198.51.100.89"},
	}
}

func haHostFixtures() []map[string]any {
	return []map[string]any{
		{"uuid": "synth-ha-host-uuid-1", "name": "synth-ha-host-secret-a", "type": "compute", "status": "enabled", "on_maintenance": false, "reserved": false, "failover_segment_id": "synth-seg-1"},
		{"uuid": "synth-ha-host-uuid-2", "name": "synth-ha-host-secret-b", "type": "storage", "status": "disabled", "on_maintenance": true, "reserved": true, "failover_segment_id": "synth-seg-1"},
	}
}

func haAlertFixtures() []map[string]any {
	return []map[string]any{
		{"id": "synth-notif-id-1", "type": "VM_HA", "status": "RUNNING", "host": "synth-ha-host-secret-a", "cluster": "synth-cluster-secret-a", "progress": 30, "created_at": "2026-01-02T03:04:05Z", "payload": "SYNTH-PAYLOAD-MUST-NOT-LEAK"},
		{"id": "synth-notif-id-2", "type": "HOST_HA", "status": "SUCCEEDED", "host": "synth-ha-host-secret-b", "cluster": "synth-cluster-secret-b", "progress": 100, "created_at": "2026-01-02T03:05:05Z"},
	}
}

var syntheticOpenStackResolvers = map[*Handler]*syntheticCredentialResolver{}

func newOpenStackHandler(s *syntheticOpenStack, options ...Option) *Handler {
	base := []Option{WithDoer(s.server.Client()), WithClock(fixedSyntheticClock)}
	base = append(base, options...)
	h := NewHandler(base...)
	syntheticOpenStackResolvers[h] = &syntheticCredentialResolver{material: capapi.CredentialMaterial{
		ID:     testCredentialID,
		TypeID: "openstack_readonly",
		Fields: map[string]string{
			"endpoint":   s.server.URL,
			"token":      testToken,
			"project_id": testProject,
			"password":   "SYNTH-PASSWORD-MUST-NOT-LEAK",
		},
	}}
	return h
}

// openStackInput deliberately ignores its first historical argument: callers
// cannot supply an endpoint. The endpoint, token and authoritative project
// identity are provided only by the synthetic bound CredentialResolver.
func openStackInput(_ string, extra map[string]any) json.RawMessage {
	value := map[string]any{"credential_id": testCredentialID, "project_id": testProject}
	for key, item := range extra {
		value[key] = item
	}
	raw, _ := json.Marshal(value)
	return raw
}

func runOpenStackResult(t *testing.T, h *Handler, ctx context.Context, input json.RawMessage, timeout time.Duration, credentials capapi.CredentialResolver) (Inventory, capapi.Result, []int, error) {
	t.Helper()
	if ctx == nil {
		ctx = context.Background()
	}
	if credentials == nil {
		if synthetic := syntheticOpenStackResolvers[h]; synthetic != nil {
			credentials = synthetic
		}
	}
	var progress []int
	request := capapi.Request{
		ExecutionID:  "exec-synth-094",
		StageID:      "stage-synth",
		TaskID:       "task-synth",
		ActionID:     "action-synth",
		ModuleID:     "openstack",
		CapabilityID: CapabilityCollect,
		Input:        input,
		Timeout:      timeout,
		Attempt:      1,
		MaxAttempts:  1,
		Credentials:  credentials,
		Progress: func(percent int, _ string) {
			progress = append(progress, percent)
		},
	}
	result, err := h.Handle(ctx, request)
	var inventory Inventory
	if result.Output != nil {
		output, ok := result.Output.(Inventory)
		if !ok {
			t.Fatalf("output type = %T, want Inventory", result.Output)
		}
		inventory = output
	}
	return inventory, result, progress, err
}

func runOpenStack(t *testing.T, h *Handler, ctx context.Context, input json.RawMessage, timeout time.Duration, credentials capapi.CredentialResolver) (Inventory, capapi.Result, []int) {
	t.Helper()
	inventory, result, progress, err := runOpenStackResult(t, h, ctx, input, timeout, credentials)
	if err != nil {
		t.Fatalf("Handle returned unexpected error: %v", err)
	}
	return inventory, result, progress
}

func capabilityByName(t *testing.T, caps []CapabilityState, name string) CapabilityState {
	t.Helper()
	for _, state := range caps {
		if state.Name == name {
			return state
		}
	}
	t.Fatalf("capability state %q not found in %+v", name, caps)
	return CapabilityState{}
}

func countObjects(inventory Inventory, objectType string) int {
	count := 0
	for _, object := range inventory.Objects {
		if object.Type == objectType {
			count++
		}
	}
	return count
}

func countRelations(inventory Inventory, kind string) int {
	count := 0
	for _, relation := range inventory.Relations {
		if relation.Kind == kind {
			count++
		}
	}
	return count
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func assertProgressComplete(t *testing.T, progress []int) {
	t.Helper()
	if len(progress) == 0 {
		t.Fatal("no progress reported")
	}
	if progress[len(progress)-1] != 100 {
		t.Fatalf("final progress = %d, want 100 (%v)", progress[len(progress)-1], progress)
	}
	previous := -1
	for _, value := range progress {
		if value < previous {
			t.Fatalf("progress regressed: %v", progress)
		}
		previous = value
	}
}

func (s *syntheticOpenStack) assertReadOnlyRequests(t *testing.T) {
	t.Helper()
	requests := s.requestSnapshot()
	if len(requests) == 0 {
		t.Fatal("no HTTP requests recorded")
	}
	for _, request := range requests {
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			t.Errorf("non-read-only method %q on %s", request.Method, request.Path)
		}
		if request.Token != testToken {
			t.Errorf("request %s did not carry the injected read-only token", request.Path)
		}
		if request.ProjectHeader != testProject {
			t.Errorf("request %s project header = %q, want bound project", request.Path, request.ProjectHeader)
		}
		if request.AllProjectsHeader != "" {
			t.Errorf("request %s carried a cross-project header", request.Path)
		}
		if request.ContentLength > 0 {
			t.Errorf("request %s carried a request body", request.Path)
		}
		if strings.Contains(request.RawQuery, "all_tenants") || strings.Contains(request.RawQuery, "all_projects") {
			t.Errorf("request %s carried cross-project query %q", request.Path, request.RawQuery)
		}
		query, err := url.ParseQuery(request.RawQuery)
		if err != nil {
			t.Errorf("request %s has unparsable query: %v", request.Path, err)
			continue
		}
		for key := range query {
			if key != "limit" && key != "marker" {
				t.Errorf("request %s carried unexpected query key %q", request.Path, key)
			}
		}
	}
}

func assertNoLeak(t *testing.T, payload []byte, markers ...string) {
	t.Helper()
	text := string(payload)
	for _, marker := range markers {
		if marker != "" && strings.Contains(text, marker) {
			t.Errorf("output leaked sensitive marker %q", marker)
		}
	}
}

func TestOpenStackInventorySyntheticSuccess(t *testing.T) {
	s := newSyntheticOpenStack(t, nil)
	h := newOpenStackHandler(s)
	input := openStackInput(s.server.URL, map[string]any{"region": testRegion, "credential_id": testCredentialID})
	inventory, result, progress := runOpenStack(t, h, nil, input, 2*time.Second, nil)
	assertProgressComplete(t, progress)
	if inventory.Status != StatusOK {
		t.Fatalf("status = %q, want ok; caps = %+v", inventory.Status, inventory.Capabilities)
	}
	if inventory.ObservedAt != "2026-01-02T03:04:05Z" {
		t.Fatalf("observed_at = %q", inventory.ObservedAt)
	}
	if inventory.Mode != "read_only" || inventory.Static.AuthScope != "project_bound" {
		t.Fatalf("unexpected mode/auth scope: %q %q", inventory.Mode, inventory.Static.AuthScope)
	}
	if inventory.Static.CloudRef != refFor("openstack_cloud", testProject) || inventory.ProjectRef != refFor("openstack_project", testProject) {
		t.Fatalf("unexpected normalized refs")
	}
	if len(inventory.Static.Regions) != 1 || inventory.Static.Regions[0] != testRegion {
		t.Fatalf("regions = %v", inventory.Static.Regions)
	}
	if len(inventory.Static.Services) != 5 {
		t.Fatalf("services = %d, want 5", len(inventory.Static.Services))
	}
	if inventory.Static.CloudRef == "" || len(inventory.Static.Versions) != 5 {
		t.Fatalf("unexpected static model: versions=%d", len(inventory.Static.Versions))
	}
	versions := map[string]VersionSummary{}
	for _, version := range inventory.Static.Versions {
		versions[version.ServiceType] = version
	}
	for serviceType, want := range map[string]string{"identity": "3.14", "compute": "2.1", "network": "2.0", "load-balancer": "2.0", "masakari": "1.0"} {
		got, ok := versions[serviceType]
		if !ok || got.Version != want || got.Status != CapOK {
			t.Errorf("version[%s] = %+v, want %q ok", serviceType, got, want)
		}
	}
	for _, service := range inventory.Static.Services {
		if service.Status != CapOK || service.APIVersion == "" || service.VersionStatus != CapOK {
			t.Errorf("unexpected service summary: %+v", service)
		}
		if service.ServiceType != "identity" && service.SelectedRegion != testRegion {
			t.Errorf("service %s selected_region = %q, want %q", service.ServiceType, service.SelectedRegion, testRegion)
		}
	}
	if len(inventory.Capabilities) != 14 || len(inventory.Evidence) != 14 {
		t.Fatalf("capabilities=%d evidence=%d, want 14/14", len(inventory.Capabilities), len(inventory.Evidence))
	}
	for _, state := range inventory.Capabilities {
		if state.Status != CapOK {
			t.Errorf("capability %q status = %q, want ok (%s)", state.Name, state.Status, state.Detail)
		}
		if state.ObservedAt != inventory.ObservedAt {
			t.Errorf("capability %q has different observed_at", state.Name)
		}
	}
	seenEvidence := map[string]bool{}
	for _, item := range inventory.Evidence {
		if item.ID == "" || seenEvidence[item.ID] {
			t.Errorf("evidence id missing/duplicate: %q", item.ID)
		}
		seenEvidence[item.ID] = true
		if item.Method != http.MethodGet || item.Source != "openstack-readonly-http" {
			t.Errorf("unexpected evidence method/source: %+v", item)
		}
	}
	dynamic := inventory.Dynamic
	if len(dynamic.Hypervisors) != 2 || len(dynamic.Instances) != 3 || len(dynamic.NetworkAgents) != 2 || len(dynamic.Networks) != 2 || len(dynamic.Ports) != 3 || len(dynamic.LoadBalancers) != 2 || len(dynamic.HAHosts) != 2 || len(dynamic.HAAlerts) != 2 {
		t.Fatalf("unexpected dynamic counts: hv=%d inst=%d agents=%d nets=%d ports=%d lb=%d hosts=%d alerts=%d", len(dynamic.Hypervisors), len(dynamic.Instances), len(dynamic.NetworkAgents), len(dynamic.Networks), len(dynamic.Ports), len(dynamic.LoadBalancers), len(dynamic.HAHosts), len(dynamic.HAAlerts))
	}
	if dynamic.PortCounts == nil || dynamic.PortCounts.Total != 3 || dynamic.PortCounts.AdminUp != 2 || dynamic.PortCounts.AdminDown != 1 || dynamic.PortCounts.ByStatus["active"] != 2 || dynamic.PortCounts.ByStatus["down"] != 1 {
		t.Fatalf("unexpected port counts: %+v", dynamic.PortCounts)
	}
	if len(dynamic.PortCounts.ByNetwork) != 2 {
		t.Fatalf("port counts by network = %v", dynamic.PortCounts.ByNetwork)
	}
	hvA := dynamic.Hypervisors[0]
	if hvA.State != "up" || hvA.AdminState != "enabled" || hvA.VCPUs == nil || *hvA.VCPUs != 32 || hvA.MemoryMB == nil || *hvA.MemoryMB != 131072 || hvA.FieldsStatus != CapOK {
		t.Fatalf("unexpected hypervisor summary: %+v", hvA)
	}
	if dynamic.Hypervisors[1].State != "down" || dynamic.Hypervisors[1].AdminState != "disabled" {
		t.Fatalf("unexpected second hypervisor: %+v", dynamic.Hypervisors[1])
	}
	inst1 := dynamic.Instances[0]
	if inst1.Status != "active" || inst1.AvailabilityZone != "synth-az-a" || inst1.VCPUs == nil || *inst1.VCPUs != 2 || inst1.RAMMB == nil || *inst1.RAMMB != 2048 || inst1.DiskGB == nil || *inst1.DiskGB != 20 {
		t.Fatalf("unexpected instance summary: %+v", inst1)
	}
	if inst1.HostRef != hvA.Ref {
		t.Fatalf("instance host_ref = %q, want hypervisor ref %q", inst1.HostRef, hvA.Ref)
	}
	if dynamic.Instances[1].Status != "shutoff" || dynamic.Instances[2].Status != "error" {
		t.Fatalf("unexpected instance statuses: %q %q", dynamic.Instances[1].Status, dynamic.Instances[2].Status)
	}
	if dynamic.NetworkAgents[0].AgentType != "open vswitch agent" || dynamic.NetworkAgents[0].Alive == nil || !*dynamic.NetworkAgents[0].Alive {
		t.Fatalf("unexpected agent summary: %+v", dynamic.NetworkAgents[0])
	}
	if dynamic.Networks[0].Status != "active" || dynamic.Networks[0].MTU == nil || *dynamic.Networks[0].MTU != 1450 || dynamic.Networks[0].SubnetCount == nil || *dynamic.Networks[0].SubnetCount != 2 || dynamic.Networks[1].External == nil || !*dynamic.Networks[1].External {
		t.Fatalf("unexpected network summaries: %+v", dynamic.Networks)
	}
	if dynamic.Ports[0].FixedIPCount == nil || *dynamic.Ports[0].FixedIPCount != 1 || dynamic.Ports[0].HasMAC == nil || !*dynamic.Ports[0].HasMAC || dynamic.Ports[0].SecurityGroupCount == nil || *dynamic.Ports[0].SecurityGroupCount != 1 {
		t.Fatalf("unexpected port summary: %+v", dynamic.Ports[0])
	}
	if dynamic.Ports[0].NetworkRef != dynamic.Networks[0].Ref {
		t.Fatalf("port network_ref does not match observed network ref")
	}
	lb1 := dynamic.LoadBalancers[0]
	if lb1.ProvisioningStatus != "active" || lb1.OperatingStatus != "online" || lb1.ListenerCount == nil || *lb1.ListenerCount != 1 || lb1.PoolCount == nil || *lb1.PoolCount != 2 {
		t.Fatalf("unexpected load balancer summary: %+v", lb1)
	}
	if dynamic.LoadBalancers[1].ProvisioningStatus != "pending_update" || dynamic.LoadBalancers[1].OperatingStatus != "draining" {
		t.Fatalf("unexpected second load balancer: %+v", dynamic.LoadBalancers[1])
	}
	if dynamic.HAHosts[0].HostType != "compute" || dynamic.HAHosts[0].Status != "enabled" || dynamic.HAHosts[0].SegmentRef == "" || dynamic.HAHosts[1].OnMaintenance == nil || !*dynamic.HAHosts[1].OnMaintenance {
		t.Fatalf("unexpected HA hosts: %+v", dynamic.HAHosts)
	}
	alert1 := dynamic.HAAlerts[0]
	if alert1.AlertType != "vm_ha" || alert1.State != "running" || alert1.Progress == nil || *alert1.Progress != 30 || alert1.OccurredAt != "2026-01-02T03:04:05Z" || alert1.HostRef != dynamic.HAHosts[0].Ref {
		t.Fatalf("unexpected HA alert: %+v", alert1)
	}
	if countRelations(inventory, "openstack_has_service") != 5 || countRelations(inventory, "openstack_hosts") != 3 || countRelations(inventory, "openstack_contains") != 3 || countRelations(inventory, "openstack_raises") != 2 || countRelations(inventory, "openstack_owns") != 18 {
		t.Fatalf("unexpected relation counts: has_service=%d hosts=%d contains=%d raises=%d owns=%d", countRelations(inventory, "openstack_has_service"), countRelations(inventory, "openstack_hosts"), countRelations(inventory, "openstack_contains"), countRelations(inventory, "openstack_raises"), countRelations(inventory, "openstack_owns"))
	}
	for objectType, want := range map[string]int{"openstack_cloud": 1, "openstack_service": 5, "openstack_hypervisor": 2, "openstack_instance": 3, "openstack_network_agent": 2, "openstack_network": 2, "openstack_port": 3, "openstack_loadbalancer": 2, "openstack_ha_host": 2, "openstack_ha_alert": 2} {
		if got := countObjects(inventory, objectType); got != want {
			t.Errorf("objects[%s] = %d, want %d", objectType, got, want)
		}
	}
	if len(inventory.Objects) != 24 || len(inventory.Relations) != 31 {
		t.Fatalf("objects=%d relations=%d, want 24/31", len(inventory.Objects), len(inventory.Relations))
	}
	for _, object := range inventory.Objects {
		if object.Scope == ScopeStatic && object.Dynamic != nil {
			t.Errorf("static object %s carries dynamic data", object.ID)
		}
		if object.Scope == ScopeDynamic && object.Static != nil {
			t.Errorf("dynamic object %s carries static data", object.ID)
		}
		if !strings.HasPrefix(object.ID, object.Type+":") {
			t.Errorf("object id %q is not a normalized opaque ref for %s", object.ID, object.Type)
		}
	}
	if len(result.Artifacts) != 0 {
		t.Fatalf("artifacts = %v, want empty (no raw output artifacts)", result.Artifacts)
	}
	raw, err := json.Marshal(result.Output)
	if err != nil {
		t.Fatalf("marshal output: %v", err)
	}
	if !strings.Contains(string(raw), `"static":{`) || !strings.Contains(string(raw), `"dynamic":{`) {
		t.Fatalf("output does not separate static and dynamic sections")
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("decode output: %v", err)
	}
	staticSection, _ := decoded["static"].(map[string]any)
	if _, exists := staticSection["hypervisors"]; exists {
		t.Fatalf("runtime hypervisors leaked into static section")
	}
	assertNoLeak(t, raw,
		testToken, s.server.URL, "127.0.0.1", testProject, testCredentialID,
		"synth-instance-secret-name-1", "synth-instance-secret-name-2", "SYNTH-USER-DATA-MUST-NOT-LEAK", "SYNTH-METADATA-MUST-NOT-LEAK", "SYNTH-KEY-NAME-MUST-NOT-LEAK", "SYNTH-FLAVOR-NAME",
		"198.51.100.77", "198.51.100.10", "198.51.100.88", "02:00:00:00:00:10", "02:00:00:00:00:77",
		"synth-hv-host-secret-a", "synth-hv-host-secret-b", "synth-hv-id-a", "synth-instance-id-1",
		"synth-network-secret-name-1", "SYNTH-PHYS-SECRET", "SYNTH-TENANT-SECRET", "synth-network-id-1",
		"synth-port-id-1", "synth-agent-id-1", "SYNTH-IFACE-MAP-SECRET", "synth-agent-host-secret-a",
		"synth-lb-secret-name-1", "synth-lb-id-1", "synth-vip-port-secret", "synth-listener-secret-1",
		"synth-ha-host-secret-a", "synth-ha-host-uuid-1", "synth-notif-id-1", "SYNTH-PAYLOAD-MUST-NOT-LEAK", "synth-cluster-secret-a",
		"SYNTH-CPU-INFO-MUST-NOT-LEAK", "synth-service-compute", "synth-ep-compute",
	)
	assertNoLeak(t, []byte(result.Summary), testToken, s.server.URL, "127.0.0.1", testProject)
	s.assertReadOnlyRequests(t)
}

func TestOpenStackPartialServiceUnavailableAndUnsupported(t *testing.T) {
	s := newSyntheticOpenStack(t, func(s *syntheticOpenStack) {
		s.override("/v3/auth/catalog", func(w http.ResponseWriter, _ *http.Request) {
			writeSyntheticJSON(w, s.catalogDocument("masakari"))
		})
		s.override("/lb/", statusOnly(http.StatusServiceUnavailable))
		s.override("/lb/v2.0/lbaas/loadbalancers", statusOnly(http.StatusServiceUnavailable))
	})
	h := newOpenStackHandler(s)
	inventory, result, _ := runOpenStack(t, h, nil, openStackInput(s.server.URL, nil), 2*time.Second, nil)
	if inventory.Status != StatusPartial {
		t.Fatalf("status = %q, want partial; caps=%+v", inventory.Status, inventory.Capabilities)
	}
	lbState := capabilityByName(t, inventory.Capabilities, "loadbalancer.loadbalancers")
	if lbState.Status != CapUnavailable || lbState.HTTPStatus != http.StatusServiceUnavailable || lbState.Detail != "http_503" {
		t.Fatalf("load balancer capability = %+v", lbState)
	}
	if inventory.Dynamic.LoadBalancers != nil || countObjects(inventory, "openstack_loadbalancer") != 0 {
		t.Fatalf("unavailable load balancer data must stay nil/omitted, got %+v", inventory.Dynamic.LoadBalancers)
	}
	versionLB := capabilityByName(t, inventory.Capabilities, "version.load-balancer")
	if versionLB.Status != CapUnknown || versionLB.Detail != "version_unknown" {
		t.Fatalf("version.load-balancer = %+v", versionLB)
	}
	for _, name := range []string{"version.masakari", "masakari.hosts", "masakari.alerts"} {
		state := capabilityByName(t, inventory.Capabilities, name)
		if state.Status != CapUnsupported || state.Detail != "service_not_in_catalog" {
			t.Errorf("capability %s = %+v, want unsupported service_not_in_catalog", name, state)
		}
	}
	if inventory.Dynamic.HAHosts != nil || inventory.Dynamic.HAAlerts != nil {
		t.Fatalf("unsupported masakari data must stay nil")
	}
	if countObjects(inventory, "openstack_ha_host") != 0 || countObjects(inventory, "openstack_ha_alert") != 0 {
		t.Fatalf("no masakari objects may be fabricated")
	}
	for _, name := range []string{"catalog", "compute.hypervisors", "compute.instances", "network.agents", "network.networks", "network.ports"} {
		if state := capabilityByName(t, inventory.Capabilities, name); state.Status != CapOK {
			t.Errorf("capability %s = %+v, want ok", name, state)
		}
	}
	if len(inventory.Dynamic.Hypervisors) != 2 || len(inventory.Dynamic.Instances) != 3 || len(inventory.Dynamic.Networks) != 2 || len(inventory.Dynamic.Ports) != 3 {
		t.Fatalf("healthy collections missing: %+v", inventory.Dynamic)
	}
	if len(inventory.Static.Services) != 4 {
		t.Fatalf("services = %d, want 4 without masakari", len(inventory.Static.Services))
	}
	raw, _ := json.Marshal(result.Output)
	assertNoLeak(t, raw, testToken, s.server.URL, "127.0.0.1", testProject)
	s.assertReadOnlyRequests(t)
}

func TestOpenStackUnauthorizedAndForbidden(t *testing.T) {
	t.Run("catalog 401 explicit error without retry", func(t *testing.T) {
		s := newSyntheticOpenStack(t, func(s *syntheticOpenStack) {
			s.override("/v3/auth/catalog", statusOnly(http.StatusUnauthorized))
		})
		h := newOpenStackHandler(s)
		inventory, _, _, err := runOpenStackResult(t, h, nil, openStackInput(s.server.URL, nil), 2*time.Second, nil)
		if !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("Handle error = %v, want errors.Is ErrUnauthorized", err)
		}
		var inventoryErr *InventoryError
		if !errors.As(err, &inventoryErr) || inventoryErr.Code != "unauthorized" {
			t.Fatalf("Handle error = %v, want classified InventoryError code unauthorized", err)
		}
		if inventory.Status != StatusError {
			t.Fatalf("status = %q, want error", inventory.Status)
		}
		state := capabilityByName(t, inventory.Capabilities, "catalog")
		if state.Status != CapUnauthorized || state.HTTPStatus != http.StatusUnauthorized || state.Detail != "http_401" {
			t.Fatalf("catalog state = %+v", state)
		}
		if len(inventory.Objects) != 0 || len(inventory.Relations) != 0 || len(inventory.Static.Services) != 0 {
			t.Fatalf("401 catalog must not emit objects/services")
		}
		if s.requestCount() != 1 {
			t.Fatalf("requests = %d, want exactly 1 catalog request with no retry or anonymous fallback", s.requestCount())
		}
		s.assertReadOnlyRequests(t)
	})
	t.Run("catalog 403 explicit error without account switch", func(t *testing.T) {
		s := newSyntheticOpenStack(t, func(s *syntheticOpenStack) {
			s.override("/v3/auth/catalog", statusOnly(http.StatusForbidden))
		})
		h := newOpenStackHandler(s)
		inventory, _, _, err := runOpenStackResult(t, h, nil, openStackInput(s.server.URL, nil), 2*time.Second, nil)
		if !errors.Is(err, ErrForbidden) {
			t.Fatalf("Handle error = %v, want errors.Is ErrForbidden", err)
		}
		var inventoryErr *InventoryError
		if !errors.As(err, &inventoryErr) || inventoryErr.Code != "forbidden" {
			t.Fatalf("Handle error = %v, want classified InventoryError code forbidden", err)
		}
		if inventory.Status != StatusError {
			t.Fatalf("status = %q, want error", inventory.Status)
		}
		state := capabilityByName(t, inventory.Capabilities, "catalog")
		if state.Status != CapForbidden || state.HTTPStatus != http.StatusForbidden || state.Detail != "http_403" {
			t.Fatalf("catalog state = %+v", state)
		}
		if s.requestCount() != 1 {
			t.Fatalf("requests = %d, want exactly 1", s.requestCount())
		}
		s.assertReadOnlyRequests(t)
	})
	for _, tc := range []struct {
		name       string
		code       int
		wantStatus string
	}{
		{name: "compute 403 partial", code: http.StatusForbidden, wantStatus: CapForbidden},
		{name: "compute 401 partial", code: http.StatusUnauthorized, wantStatus: CapUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newSyntheticOpenStack(t, func(s *syntheticOpenStack) {
				for _, path := range []string{"/compute/", "/compute/v2.1/os-hypervisors/detail", "/compute/v2.1/servers/detail"} {
					s.override(path, statusOnly(tc.code))
				}
			})
			h := newOpenStackHandler(s)
			inventory, _, _, err := runOpenStackResult(t, h, nil, openStackInput(s.server.URL, nil), 2*time.Second, nil)
			wantErr := ErrForbidden
			wantCode := "forbidden"
			if tc.wantStatus == CapUnauthorized {
				wantErr = ErrUnauthorized
				wantCode = "unauthorized"
			}
			if !errors.Is(err, wantErr) {
				t.Fatalf("Handle error = %v, want errors.Is %v", err, wantErr)
			}
			var inventoryErr *InventoryError
			if !errors.As(err, &inventoryErr) || inventoryErr.Code != wantCode {
				t.Fatalf("Handle error = %v, want classified code %s", err, wantCode)
			}
			if inventory.Status != StatusPartial {
				t.Fatalf("status = %q, want partial; caps=%+v", inventory.Status, inventory.Capabilities)
			}
			for _, name := range []string{"compute.hypervisors", "compute.instances"} {
				state := capabilityByName(t, inventory.Capabilities, name)
				if state.Status != tc.wantStatus || state.HTTPStatus != tc.code {
					t.Errorf("capability %s = %+v, want %s http %d", name, state, tc.wantStatus, tc.code)
				}
			}
			if inventory.Dynamic.Hypervisors != nil || inventory.Dynamic.Instances != nil {
				t.Fatalf("denied compute data must remain nil")
			}
			if countObjects(inventory, "openstack_hypervisor") != 0 || countObjects(inventory, "openstack_instance") != 0 {
				t.Fatalf("denied compute resources must not be fabricated")
			}
			for _, name := range []string{"network.agents", "network.networks", "network.ports", "loadbalancer.loadbalancers", "masakari.hosts", "masakari.alerts"} {
				if state := capabilityByName(t, inventory.Capabilities, name); state.Status != CapOK {
					t.Errorf("unrelated capability %s = %+v, want ok", name, state)
				}
			}
			requests := s.requestSnapshot()
			counts := map[string]int{}
			for _, request := range requests {
				counts[request.Path]++
				if request.Token != testToken || request.ProjectHeader != testProject {
					t.Errorf("request %s did not use the bound token/project", request.Path)
				}
			}
			if counts["/compute/v2.1/os-hypervisors/detail"] != 1 || counts["/compute/v2.1/servers/detail"] != 1 || counts["/compute/"] != 1 {
				t.Fatalf("compute paths were retried or bypassed: %v", counts)
			}
			s.assertReadOnlyRequests(t)
		})
	}
}
