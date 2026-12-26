package backend

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

func TestOpenStackMissingFieldsDegraded(t *testing.T) {
	s := newSyntheticOpenStack(t, func(s *syntheticOpenStack) {
		s.override("/compute/v2.1/os-hypervisors/detail", func(w http.ResponseWriter, _ *http.Request) {
			writeSyntheticJSON(w, map[string]any{"hypervisors": []any{
				map[string]any{"id": "synth-hv-missing", "hypervisor_hostname": "synth-hv-host-secret-missing", "state": "up"},
			}})
		})
		s.override("/compute/v2.1/servers/detail", func(w http.ResponseWriter, _ *http.Request) {
			writeSyntheticJSON(w, map[string]any{"servers": []any{
				map[string]any{"id": "synth-instance-missing", "status": "ACTIVE", "flavor": map[string]any{"vcpus": 2}, "addresses": map[string]any{"x": "SYNTH-MISSING-ADDR-MUST-NOT-LEAK"}},
				map[string]any{"status": "ACTIVE"},
			}})
		})
		s.override("/network/v2.0/networks", func(w http.ResponseWriter, _ *http.Request) {
			writeSyntheticJSON(w, map[string]any{})
		})
	})
	h := newOpenStackHandler(s)
	inventory, result, _ := runOpenStack(t, h, nil, openStackInput(s.server.URL, nil), 2*time.Second, nil)
	if inventory.Status != StatusDegraded {
		t.Fatalf("status = %q, want degraded; caps=%+v", inventory.Status, inventory.Capabilities)
	}
	hvState := capabilityByName(t, inventory.Capabilities, "compute.hypervisors")
	if hvState.Status != CapPartial || hvState.Detail != "missing_fields" {
		t.Fatalf("compute.hypervisors = %+v", hvState)
	}
	if len(inventory.Dynamic.Hypervisors) != 1 {
		t.Fatalf("hypervisors = %d, want 1 partial item", len(inventory.Dynamic.Hypervisors))
	}
	hv := inventory.Dynamic.Hypervisors[0]
	if hv.FieldsStatus != CapDegraded || hv.State != "up" || hv.AdminState != CapUnknown || hv.HypervisorType != CapUnknown {
		t.Fatalf("hypervisor = %+v", hv)
	}
	if hv.VCPUs != nil || hv.MemoryMB != nil || hv.RunningVMs != nil {
		t.Fatalf("missing numeric fields must stay nil, got %+v", hv)
	}
	for _, field := range []string{"status", "hypervisor_type", "vcpus", "memory_mb", "running_vms"} {
		if !containsString(hv.MissingFields, field) {
			t.Errorf("hypervisor missing_fields lacks %q: %v", field, hv.MissingFields)
		}
	}
	instState := capabilityByName(t, inventory.Capabilities, "compute.instances")
	if instState.Status != CapPartial || instState.Detail != "pagination_marker_missing" || instState.Items != 1 {
		t.Fatalf("compute.instances = %+v, want partial pagination_marker_missing (last item lacked an id)", instState)
	}
	if len(inventory.Dynamic.Instances) != 1 {
		t.Fatalf("instances = %d, want 1 (missing-id item skipped)", len(inventory.Dynamic.Instances))
	}
	inst := inventory.Dynamic.Instances[0]
	if inst.FieldsStatus != CapDegraded || inst.Status != "active" || inst.HostRef != "" || inst.AvailabilityZone != CapUnknown {
		t.Fatalf("instance = %+v", inst)
	}
	if inst.VCPUs == nil || *inst.VCPUs != 2 || inst.RAMMB != nil || inst.DiskGB != nil {
		t.Fatalf("instance partial flavor fields = %+v", inst)
	}
	for _, field := range []string{"hypervisor_hostname", "availability_zone", "flavor_ram_mb", "flavor_disk_gb"} {
		if !containsString(inst.MissingFields, field) {
			t.Errorf("instance missing_fields lacks %q: %v", field, inst.MissingFields)
		}
	}
	if countRelations(inventory, "openstack_hosts") != 0 {
		t.Fatalf("instance without hypervisor hostname must not invent a host relation")
	}
	netState := capabilityByName(t, inventory.Capabilities, "network.networks")
	if netState.Status != CapDegraded || netState.Detail != "missing_field_networks" {
		t.Fatalf("network.networks = %+v", netState)
	}
	if inventory.Dynamic.Networks != nil || countObjects(inventory, "openstack_network") != 0 {
		t.Fatalf("missing networks envelope must stay nil/omitted")
	}
	for _, name := range []string{"catalog", "network.agents", "network.ports", "loadbalancer.loadbalancers", "masakari.hosts", "masakari.alerts"} {
		if state := capabilityByName(t, inventory.Capabilities, name); state.Status != CapOK {
			t.Errorf("unrelated capability %s = %+v, want ok", name, state)
		}
	}
	raw, _ := json.Marshal(result.Output)
	assertNoLeak(t, raw, "SYNTH-MISSING-ADDR-MUST-NOT-LEAK", "synth-instance-missing", "synth-hv-host-secret-missing", testToken, s.server.URL, "127.0.0.1", testProject)
	s.assertReadOnlyRequests(t)
}

func TestOpenStackMalformedAndOversizedResponses(t *testing.T) {
	t.Run("malformed service JSON degrades explicitly", func(t *testing.T) {
		s := newSyntheticOpenStack(t, func(s *syntheticOpenStack) {
			s.override("/compute/v2.1/os-hypervisors/detail", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("{\"hypervisors\": [ SYNTH-RAW-BODY-MARKER"))
			})
		})
		h := newOpenStackHandler(s)
		inventory, result, _ := runOpenStack(t, h, nil, openStackInput(s.server.URL, nil), 2*time.Second, nil)
		if inventory.Status != StatusDegraded {
			t.Fatalf("status = %q, want degraded", inventory.Status)
		}
		state := capabilityByName(t, inventory.Capabilities, "compute.hypervisors")
		if state.Status != CapDegraded || state.Detail != "malformed_json" || state.HTTPStatus != http.StatusOK {
			t.Fatalf("compute.hypervisors = %+v", state)
		}
		if inventory.Dynamic.Hypervisors != nil || countObjects(inventory, "openstack_hypervisor") != 0 {
			t.Fatalf("malformed response must not fabricate hypervisors")
		}
		if capabilityByName(t, inventory.Capabilities, "compute.instances").Status != CapOK {
			t.Fatalf("healthy instances should still be collected")
		}
		raw, _ := json.Marshal(result.Output)
		assertNoLeak(t, raw, "SYNTH-RAW-BODY-MARKER", testToken, s.server.URL)
		s.assertReadOnlyRequests(t)
	})
	t.Run("malformed catalog JSON is explicit error", func(t *testing.T) {
		s := newSyntheticOpenStack(t, func(s *syntheticOpenStack) {
			s.override("/v3/auth/catalog", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("SYNTH-CATALOG-RAW-MARKER not-json"))
			})
		})
		h := newOpenStackHandler(s)
		inventory, result, _, err := runOpenStackResult(t, h, nil, openStackInput(s.server.URL, nil), 2*time.Second, nil)
		var inventoryErr *InventoryError
		if err == nil || !errors.As(err, &inventoryErr) || inventoryErr.Code != "malformed_response" {
			t.Fatalf("Handle error = %v, want classified malformed_response", err)
		}
		if inventory.Status != StatusError {
			t.Fatalf("status = %q, want error", inventory.Status)
		}
		state := capabilityByName(t, inventory.Capabilities, "catalog")
		if state.Status != CapDegraded || state.Detail != "malformed_json" {
			t.Fatalf("catalog = %+v", state)
		}
		if len(inventory.Capabilities) != 1 || len(inventory.Objects) != 0 || len(inventory.Relations) != 0 {
			t.Fatalf("malformed catalog must stop with explicit error state")
		}
		if s.requestCount() != 1 {
			t.Fatalf("requests = %d, want 1", s.requestCount())
		}
		raw, _ := json.Marshal(result.Output)
		assertNoLeak(t, raw, "SYNTH-CATALOG-RAW-MARKER", testToken, s.server.URL)
		s.assertReadOnlyRequests(t)
	})
	t.Run("oversized response degrades", func(t *testing.T) {
		s := newSyntheticOpenStack(t, func(s *syntheticOpenStack) {
			s.override("/compute/v2.1/os-hypervisors/detail", func(w http.ResponseWriter, _ *http.Request) {
				writeSyntheticJSON(w, map[string]any{"hypervisors": []any{}, "padding": strings.Repeat("x", 6000)})
			})
		})
		h := newOpenStackHandler(s, WithMaxResponseBytes(4096))
		inventory, _, _ := runOpenStack(t, h, nil, openStackInput(s.server.URL, nil), 2*time.Second, nil)
		state := capabilityByName(t, inventory.Capabilities, "compute.hypervisors")
		if state.Status != CapDegraded || state.Detail != "response_too_large" {
			t.Fatalf("compute.hypervisors = %+v", state)
		}
		if inventory.Dynamic.Hypervisors != nil || inventory.Status != StatusDegraded {
			t.Fatalf("oversized response handling: status=%q hypervisors=%v", inventory.Status, inventory.Dynamic.Hypervisors)
		}
		s.assertReadOnlyRequests(t)
	})
}

func TestOpenStackTimeoutAndCancellation(t *testing.T) {
	s := newSyntheticOpenStack(t, func(s *syntheticOpenStack) {
		s.override("/compute/v2.1/os-hypervisors/detail", func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
			case <-time.After(2 * time.Second):
			}
		})
	})
	h := newOpenStackHandler(s)
	started := time.Now()
	inventory, _, _, err := runOpenStackResult(t, h, nil, openStackInput(s.server.URL, nil), 40*time.Millisecond, nil)
	elapsed := time.Since(started)
	if elapsed > time.Second {
		t.Fatalf("timeout handling took %v, want bounded by request timeout", elapsed)
	}
	if err == nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Handle error = %v, want non-nil errors.Is context.DeadlineExceeded", err)
	}
	var inventoryErr *InventoryError
	if !errors.As(err, &inventoryErr) || inventoryErr.Code != "timeout" {
		t.Fatalf("Handle error = %v, want classified code timeout", err)
	}
	if inventory.Status != StatusPartial {
		t.Fatalf("status = %q, want partial; caps=%+v", inventory.Status, inventory.Capabilities)
	}
	hvState := capabilityByName(t, inventory.Capabilities, "compute.hypervisors")
	if hvState.Status != CapTimeout || hvState.Detail != "timeout" {
		t.Fatalf("compute.hypervisors = %+v", hvState)
	}
	if inventory.Dynamic.Hypervisors != nil || countObjects(inventory, "openstack_hypervisor") != 0 {
		t.Fatalf("timed out hypervisor query must not fabricate objects")
	}
	if capabilityByName(t, inventory.Capabilities, "catalog").Status != CapOK {
		t.Fatalf("catalog should have been collected before timeout")
	}

	beforeCancel := s.requestCount()
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	inventory2, _, _, err2 := runOpenStackResult(t, h, canceled, openStackInput(s.server.URL, nil), 2*time.Second, nil)
	if err2 == nil || !errors.Is(err2, context.Canceled) {
		t.Fatalf("Handle error = %v, want non-nil errors.Is context.Canceled", err2)
	}
	var inventoryErr2 *InventoryError
	if !errors.As(err2, &inventoryErr2) || inventoryErr2.Code != "cancelled" {
		t.Fatalf("Handle error = %v, want classified code cancelled", err2)
	}
	if s.requestCount() != beforeCancel {
		t.Fatalf("canceled context must not issue requests, issued %d", s.requestCount()-beforeCancel)
	}
	if inventory2.Status != StatusError {
		t.Fatalf("canceled context status = %q, want error", inventory2.Status)
	}
	authState := capabilityByName(t, inventory2.Capabilities, "auth")
	if authState.Status != CapUnavailable || authState.Detail != "cancelled" {
		t.Fatalf("canceled binding state = %+v", authState)
	}
}

func TestOpenStackPaginationBoundedAndTruncated(t *testing.T) {
	t.Run("marker pagination collects all pages", func(t *testing.T) {
		s := newSyntheticOpenStack(t, nil)
		h := newOpenStackHandler(s, WithPagination(2, 10))
		inventory, _, _ := runOpenStack(t, h, nil, openStackInput(s.server.URL, nil), 2*time.Second, nil)
		if inventory.Status != StatusOK {
			t.Fatalf("status = %q, want ok; caps=%+v", inventory.Status, inventory.Capabilities)
		}
		if len(inventory.Dynamic.Instances) != 3 {
			t.Fatalf("instances = %d, want 3", len(inventory.Dynamic.Instances))
		}
		if state := capabilityByName(t, inventory.Capabilities, "compute.instances"); state.Status != CapOK {
			t.Fatalf("compute.instances = %+v", state)
		}
		var serverRequests []recordedRequest
		for _, request := range s.requestSnapshot() {
			if request.Path == "/compute/v2.1/servers/detail" {
				serverRequests = append(serverRequests, request)
			}
		}
		if len(serverRequests) != 3 {
			t.Fatalf("server list requests = %d, want 3 (two data pages plus terminating empty page)", len(serverRequests))
		}
		first, _ := url.ParseQuery(serverRequests[0].RawQuery)
		second, _ := url.ParseQuery(serverRequests[1].RawQuery)
		third, _ := url.ParseQuery(serverRequests[2].RawQuery)
		if first.Get("limit") != "2" || first.Get("marker") != "" {
			t.Fatalf("first page query = %q", serverRequests[0].RawQuery)
		}
		if second.Get("limit") != "2" || second.Get("marker") != "synth-instance-id-2" {
			t.Fatalf("second page query = %q, want marker from previous page", serverRequests[1].RawQuery)
		}
		if third.Get("limit") != "2" || third.Get("marker") != "synth-instance-id-3" {
			t.Fatalf("third page query = %q, want marker after short page (short page must not end pagination)", serverRequests[2].RawQuery)
		}
		s.assertReadOnlyRequests(t)
	})
	t.Run("server-capped short pages without links still collect all until empty page", func(t *testing.T) {
		s := newSyntheticOpenStack(t, nil)
		items := instanceFixtures()
		s.override("/compute/v2.1/servers/detail", func(w http.ResponseWriter, r *http.Request) {
			start := 0
			if marker := r.URL.Query().Get("marker"); marker != "" {
				start = len(items)
				for index, item := range items {
					if item["id"].(string) == marker {
						start = index + 1
						break
					}
				}
			}
			page := []map[string]any{}
			if start < len(items) {
				// Deliberately ignore the requested limit and return only one item.
				page = items[start : start+1]
			}
			writeSyntheticJSON(w, map[string]any{"servers": page})
		})
		h := newOpenStackHandler(s, WithPagination(5, 10))
		inventory, _, _ := runOpenStack(t, h, nil, openStackInput(s.server.URL, nil), 2*time.Second, nil)
		if inventory.Status != StatusOK {
			t.Fatalf("status = %q, want ok; caps=%+v", inventory.Status, inventory.Capabilities)
		}
		if len(inventory.Dynamic.Instances) != 3 {
			t.Fatalf("instances = %d, want all 3 despite server-capped short pages", len(inventory.Dynamic.Instances))
		}
		if state := capabilityByName(t, inventory.Capabilities, "compute.instances"); state.Status != CapOK || state.Items != 3 {
			t.Fatalf("compute.instances = %+v", state)
		}
		dataRequests := 0
		for _, request := range s.requestSnapshot() {
			if request.Path == "/compute/v2.1/servers/detail" {
				dataRequests++
				query, _ := url.ParseQuery(request.RawQuery)
				if query.Get("limit") != "5" {
					t.Errorf("server-capped pagination changed requested limit: %q", request.RawQuery)
				}
			}
		}
		if dataRequests != 4 {
			t.Fatalf("server list requests = %d, want 4 (three short data pages plus terminating empty page)", dataRequests)
		}
		s.assertReadOnlyRequests(t)
	})
	t.Run("short page with links.next continues and explicit no-next ends", func(t *testing.T) {
		s := newSyntheticOpenStack(t, nil)
		items := instanceFixtures()
		s.override("/compute/v2.1/servers/detail", func(w http.ResponseWriter, r *http.Request) {
			marker := r.URL.Query().Get("marker")
			switch marker {
			case "":
				writeSyntheticJSON(w, map[string]any{
					"servers": items[0:1],
					"links":   []any{map[string]any{"rel": "next", "href": "/synthetic/next-page"}},
				})
			case "synth-instance-id-1":
				writeSyntheticJSON(w, map[string]any{
					"servers": items[1:3],
					"links":   []any{},
				})
			default:
				w.WriteHeader(http.StatusInternalServerError)
			}
		})
		h := newOpenStackHandler(s, WithPagination(5, 10))
		inventory, _, _ := runOpenStack(t, h, nil, openStackInput(s.server.URL, nil), 2*time.Second, nil)
		if len(inventory.Dynamic.Instances) != 3 {
			t.Fatalf("instances = %d, want 3; short page with links.next must continue pagination", len(inventory.Dynamic.Instances))
		}
		if state := capabilityByName(t, inventory.Capabilities, "compute.instances"); state.Status != CapOK || state.Items != 3 {
			t.Fatalf("compute.instances = %+v", state)
		}
		requests := 0
		for _, request := range s.requestSnapshot() {
			if request.Path == "/compute/v2.1/servers/detail" {
				requests++
			}
		}
		if requests != 2 {
			t.Fatalf("server list requests = %d, want 2 (links.next page plus explicit no-next page)", requests)
		}
		s.assertReadOnlyRequests(t)
	})
	t.Run("max pages truncation is explicit partial", func(t *testing.T) {
		s := newSyntheticOpenStack(t, nil)
		h := newOpenStackHandler(s, WithPagination(1, 2))
		inventory, _, _ := runOpenStack(t, h, nil, openStackInput(s.server.URL, nil), 2*time.Second, nil)
		state := capabilityByName(t, inventory.Capabilities, "compute.instances")
		if state.Status != CapPartial || state.Detail != "pagination_truncated" || state.Items != 2 {
			t.Fatalf("compute.instances = %+v", state)
		}
		if len(inventory.Dynamic.Instances) != 2 {
			t.Fatalf("instances = %d, want 2 bounded pages only", len(inventory.Dynamic.Instances))
		}
		if inventory.Status != StatusDegraded {
			t.Fatalf("status = %q, want degraded (soft truncation only); caps=%+v", inventory.Status, inventory.Capabilities)
		}
		s.assertReadOnlyRequests(t)
	})
}

func TestOpenStackRegionFilterAndNoCrossRegionRequests(t *testing.T) {
	s := newSyntheticOpenStack(t, nil)
	h := newOpenStackHandler(s)
	inventory, _, _ := runOpenStack(t, h, nil, openStackInput(s.server.URL, map[string]any{"region": "synth-region-missing"}), 2*time.Second, nil)
	if inventory.Status != StatusPartial {
		t.Fatalf("status = %q, want partial; caps=%+v", inventory.Status, inventory.Capabilities)
	}
	for _, name := range []string{"version.compute", "version.network", "version.load-balancer", "version.masakari", "compute.hypervisors", "compute.instances", "network.agents", "network.networks", "network.ports", "loadbalancer.loadbalancers", "masakari.hosts", "masakari.alerts"} {
		state := capabilityByName(t, inventory.Capabilities, name)
		if state.Status != CapUnsupported || state.Detail != "region_not_available" {
			t.Errorf("capability %s = %+v, want unsupported region_not_available", name, state)
		}
	}
	if capabilityByName(t, inventory.Capabilities, "catalog").Status != CapOK || capabilityByName(t, inventory.Capabilities, "version.identity").Status != CapOK {
		t.Fatalf("catalog/identity version should still be collected")
	}
	if inventory.Dynamic.Hypervisors != nil || inventory.Dynamic.Instances != nil {
		t.Fatalf("no dynamic compute data may be collected for a missing region")
	}
	if inventory.Dynamic.NetworkAgents != nil || inventory.Dynamic.Networks != nil || inventory.Dynamic.Ports != nil || inventory.Dynamic.LoadBalancers != nil || inventory.Dynamic.HAHosts != nil || inventory.Dynamic.HAAlerts != nil {
		t.Fatalf("all dynamic sections must stay nil for a missing region")
	}
	if countObjects(inventory, "openstack_cloud") != 1 || countObjects(inventory, "openstack_service") != 5 || len(inventory.Relations) != 5 {
		t.Fatalf("only static cloud/service objects expected, got objects=%d relations=%d", len(inventory.Objects), len(inventory.Relations))
	}
	requests := s.requestSnapshot()
	if len(requests) != 2 {
		t.Fatalf("requests = %d, want only catalog + identity version for missing region", len(requests))
	}
	for _, request := range requests {
		if strings.Contains(request.Path, "/compute") || strings.Contains(request.Path, "/network") || strings.Contains(request.Path, "/lb") || strings.Contains(request.Path, "/masakari") {
			t.Errorf("cross-region/undiscovered endpoint queried: %s", request.Path)
		}
	}
	s.assertReadOnlyRequests(t)
}

func TestOpenStackInputAndCrossProjectGuards(t *testing.T) {
	s := newSyntheticOpenStack(t, nil)
	h := newOpenStackHandler(s)
	badInputs := []struct {
		name string
		raw  string
	}{
		{"missing credential id", `{"project_id":"synth-project-094"}`},
		{"path injection project", `{"credential_id":"synth-cred-094","project_id":"synth-project-094/../other"}`},
		{"path injection credential id", `{"credential_id":"synth-cred/../other","project_id":"synth-project-094"}`},
		{"unknown all_projects field", `{"credential_id":"synth-cred-094","project_id":"synth-project-094","all_projects":true}`},
		{"unknown headers field", `{"credential_id":"synth-cred-094","project_id":"synth-project-094","headers":{"X-Auth-All-Projects":"true"}}`},
		{"raw endpoint field rejected", `{"credential_id":"synth-cred-094","project_id":"synth-project-094","endpoint":"http://SYNTH-ATTACKER-ENDPOINT.invalid/steal"}`},
		{"raw token field rejected", `{"credential_id":"synth-cred-094","project_id":"synth-project-094","token":"SYNTH-INPUT-TOKEN-MUST-NOT-BE-TRUSTED"}`},
		{"invalid region", `{"credential_id":"synth-cred-094","project_id":"synth-project-094","region":"bad region"}`},
		{"invalid json", `{"credential_id":`},
	}
	for _, tc := range badInputs {
		t.Run(tc.name, func(t *testing.T) {
			var progress []int
			_, err := h.Handle(context.Background(), capapi.Request{
				Input: json.RawMessage(tc.raw),
				Progress: func(percent int, _ string) {
					progress = append(progress, percent)
				},
			})
			if err == nil {
				t.Fatal("expected validation error")
			}
			text := err.Error()
			for _, marker := range []string{"SYNTH-USERINFO-SECRET", "SYNTH-ATTACKER-ENDPOINT", "SYNTH-INPUT-TOKEN", "synthetic.invalid", "synth-project-094/../other", "all_tenants", "all_projects"} {
				if strings.Contains(text, marker) {
					t.Errorf("error leaked input marker %q: %q", marker, text)
				}
			}
			if len(progress) == 0 {
				t.Error("expected a progress report before validation failure")
			}
		})
	}
	if s.requestCount() != 0 {
		t.Fatalf("invalid inputs must not send requests, got %d", s.requestCount())
	}
}

type countingDoer struct {
	calls   int
	methods []string
}

func (d *countingDoer) Do(req *http.Request) (*http.Response, error) {
	d.calls++
	d.methods = append(d.methods, req.Method)
	return nil, errors.New("synthetic transport disabled")
}

func TestOpenStackReadOnlyClientRejectsWriteMethodsAndCrossProjectRequests(t *testing.T) {
	doer := &countingDoer{}
	client := &readOnlyClient{doer: doer, token: testToken, projectID: testProject, maxBytes: 1024}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		result := client.fetch(context.Background(), method, "http://synthetic.invalid/v3/auth/catalog")
		if result.OK || result.Status != CapForbidden || result.Detail != "method_not_allowed" {
			t.Errorf("method %s result = %+v", method, result)
		}
	}
	if doer.calls != 0 {
		t.Fatalf("write methods reached Doer %d times (%v)", doer.calls, doer.methods)
	}

	valid, _ := http.NewRequest(http.MethodGet, "http://synthetic.invalid/v3/auth/catalog?limit=2&marker=synth-marker", nil)
	valid.Header.Set("X-Project-Id", testProject)
	if err := validateReadOnlyRequest(valid, testProject); err != nil {
		t.Fatalf("valid read-only request rejected: %v", err)
	}
	badQuery, _ := http.NewRequest(http.MethodGet, "http://synthetic.invalid/v3/auth/catalog?all_tenants=1", nil)
	badQuery.Header.Set("X-Project-Id", testProject)
	if err := validateReadOnlyRequest(badQuery, testProject); err == nil {
		t.Error("all_tenants query must be rejected")
	}
	badHeader, _ := http.NewRequest(http.MethodGet, "http://synthetic.invalid/v3/auth/catalog", nil)
	badHeader.Header.Set("X-Project-Id", testProject)
	badHeader.Header.Set("X-Auth-All-Projects", "true")
	if err := validateReadOnlyRequest(badHeader, testProject); err == nil {
		t.Error("cross-project header must be rejected")
	}
	wrongProject, _ := http.NewRequest(http.MethodGet, "http://synthetic.invalid/v3/auth/catalog", nil)
	wrongProject.Header.Set("X-Project-Id", "synth-other-project")
	if err := validateReadOnlyRequest(wrongProject, testProject); err == nil {
		t.Error("project header mismatch must be rejected")
	}
	writeReq, _ := http.NewRequest(http.MethodDelete, "http://synthetic.invalid/v3/auth/catalog", nil)
	writeReq.Header.Set("X-Project-Id", testProject)
	if err := validateReadOnlyRequest(writeReq, testProject); err == nil {
		t.Error("DELETE must be rejected")
	}
	headReq, _ := http.NewRequest(http.MethodHead, "http://synthetic.invalid/v3/auth/catalog", nil)
	headReq.Header.Set("X-Project-Id", testProject)
	if err := validateReadOnlyRequest(headReq, testProject); err != nil {
		t.Errorf("HEAD must be allowed for version discovery: %v", err)
	}
	headResult := client.fetch(context.Background(), http.MethodHead, "http://synthetic.invalid/v3/auth/catalog")
	if headResult.Status != CapUnavailable || doer.calls != 1 || doer.methods[0] != http.MethodHead {
		t.Fatalf("HEAD fetch did not reach transport as expected: %+v calls=%d", headResult, doer.calls)
	}
}

type syntheticCredentialResolver struct {
	material capapi.CredentialMaterial
	err      error
	calls    int
	ids      []string
}

func (r *syntheticCredentialResolver) Resolve(_ context.Context, credentialID string) (capapi.CredentialMaterial, error) {
	r.calls++
	r.ids = append(r.ids, credentialID)
	if r.err != nil {
		return capapi.CredentialMaterial{}, r.err
	}
	return r.material, nil
}

func TestOpenStackCredentialResolutionAndTokenRedaction(t *testing.T) {
	s := newSyntheticOpenStack(t, nil)
	h := NewHandler(WithDoer(s.server.Client()), WithClock(fixedSyntheticClock))
	fields := func(remove ...string) map[string]string {
		values := map[string]string{
			"endpoint":   s.server.URL,
			"token":      testToken,
			"project_id": testProject,
			"password":   "SYNTH-PASSWORD-MUST-NOT-LEAK",
			"username":   "SYNTH-USER-MUST-NOT-LEAK",
		}
		for _, key := range remove {
			delete(values, key)
		}
		return values
	}
	resolver := &syntheticCredentialResolver{material: capapi.CredentialMaterial{ID: testCredentialID, TypeID: "openstack_readonly", Fields: fields()}}
	input := openStackInput(s.server.URL, map[string]any{"credential_id": testCredentialID})
	inventory, result, _, err := runOpenStackResult(t, h, nil, input, 2*time.Second, resolver)
	if err != nil {
		t.Fatalf("Handle returned unexpected error: %v", err)
	}
	if inventory.Status != StatusOK {
		t.Fatalf("status = %q, want ok; caps=%+v", inventory.Status, inventory.Capabilities)
	}
	if resolver.calls != 1 || len(resolver.ids) != 1 || resolver.ids[0] != testCredentialID {
		t.Fatalf("resolver calls=%d ids=%v, want one bound resolution", resolver.calls, resolver.ids)
	}
	s.assertReadOnlyRequests(t)
	raw, _ := json.Marshal(result.Output)
	assertNoLeak(t, raw, testToken, "SYNTH-PASSWORD-MUST-NOT-LEAK", "SYNTH-USER-MUST-NOT-LEAK", s.server.URL, "127.0.0.1", testProject, testCredentialID)
	assertNoLeak(t, []byte(result.Summary), testToken, s.server.URL, testProject, testCredentialID)

	before := s.requestCount()
	badCases := []struct {
		name        string
		input       json.RawMessage
		credentials capapi.CredentialResolver
		wantErr     error
		wantCode    string
		capStatus   string
		capDetail   string
	}{
		{"missing credential id", json.RawMessage(`{"project_id":"synth-project-094"}`), resolver, nil, "invalid_input", "", ""},
		{"nil resolver", input, nil, ErrCredentialRequired, "credential_binding_required", CapUnauthorized, "credential_binding_required"},
		{"resolver error", input, &syntheticCredentialResolver{err: errors.New("SYNTH-RESOLVER-ERROR-MUST-NOT-LEAK")}, ErrCredentialRequired, "credential_unavailable", CapUnavailable, "credential_unavailable"},
		{"credential missing token", input, &syntheticCredentialResolver{material: capapi.CredentialMaterial{Fields: fields("token")}}, ErrCredentialRequired, "credential_incomplete", CapUnauthorized, "credential_incomplete"},
		{"credential missing endpoint", input, &syntheticCredentialResolver{material: capapi.CredentialMaterial{Fields: fields("endpoint")}}, ErrCredentialRequired, "credential_incomplete", CapUnauthorized, "credential_incomplete"},
		{"credential missing project", input, &syntheticCredentialResolver{material: capapi.CredentialMaterial{Fields: fields("project_id")}}, ErrCredentialRequired, "credential_incomplete", CapUnauthorized, "credential_incomplete"},
		{"credential endpoint userinfo rejected", input, &syntheticCredentialResolver{material: capapi.CredentialMaterial{Fields: map[string]string{"endpoint": "http://user:SYNTH-USERINFO-SECRET@synthetic.invalid", "token": testToken, "project_id": testProject}}}, ErrCredentialRequired, "credential_endpoint_invalid", CapUnauthorized, "credential_endpoint_invalid"},
		{"credential endpoint query rejected", input, &syntheticCredentialResolver{material: capapi.CredentialMaterial{Fields: map[string]string{"endpoint": "http://synthetic.invalid?all_tenants=1", "token": testToken, "project_id": testProject}}}, ErrCredentialRequired, "credential_endpoint_invalid", CapUnauthorized, "credential_endpoint_invalid"},
		{"input project mismatch is forbidden", json.RawMessage(`{"credential_id":"synth-cred-094","project_id":"synth-project-other"}`), resolver, ErrCredentialMismatch, "project_scope_mismatch", CapForbidden, "project_scope_mismatch"},
		{"raw input endpoint cannot redirect token", json.RawMessage(`{"credential_id":"synth-cred-094","project_id":"synth-project-094","endpoint":"http://SYNTH-ATTACKER-ENDPOINT.invalid/steal"}`), resolver, nil, "invalid_input", "", ""},
		{"raw input token rejected", json.RawMessage(`{"credential_id":"synth-cred-094","project_id":"synth-project-094","token":"SYNTH-INPUT-TOKEN-MUST-NOT-BE-TRUSTED"}`), resolver, nil, "invalid_input", "", ""},
	}
	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			inv, res, _, handleErr := runOpenStackResult(t, h, nil, tc.input, 2*time.Second, tc.credentials)
			if handleErr == nil {
				t.Fatal("Handle returned nil error, want classified non-nil error")
			}
			var inventoryErr *InventoryError
			if !errors.As(handleErr, &inventoryErr) || inventoryErr.Code != tc.wantCode {
				t.Fatalf("Handle error = %v, want InventoryError code %q", handleErr, tc.wantCode)
			}
			if tc.wantErr != nil && !errors.Is(handleErr, tc.wantErr) {
				t.Fatalf("Handle error = %v, want errors.Is %v", handleErr, tc.wantErr)
			}
			if tc.capStatus != "" {
				if inv.Status != StatusError {
					t.Fatalf("status = %q, want error", inv.Status)
				}
				if len(inv.Capabilities) != 1 || inv.Capabilities[0].Name != "auth" || inv.Capabilities[0].Status != tc.capStatus || inv.Capabilities[0].Detail != tc.capDetail {
					t.Fatalf("auth capability = %+v, want %s/%s", inv.Capabilities, tc.capStatus, tc.capDetail)
				}
				if inv.Static.AuthScope != "unbound" || inv.ProjectRef != "" || inv.Static.ProjectRef != "" {
					t.Fatalf("binding failure must not attribute an unbound project: %+v", inv.Static)
				}
				if len(inv.Objects) != 0 || len(inv.Relations) != 0 {
					t.Fatalf("failed binding must not emit objects/relations")
				}
			}
			leakMarkers := []string{"SYNTH-RESOLVER-ERROR-MUST-NOT-LEAK", "SYNTH-PASSWORD-MUST-NOT-LEAK", "SYNTH-USER-MUST-NOT-LEAK", "SYNTH-USERINFO-SECRET", "SYNTH-ATTACKER-ENDPOINT", "SYNTH-INPUT-TOKEN", testToken, testCredentialID, testProject, "synth-project-other", s.server.URL, "127.0.0.1", "all_tenants"}
			assertNoLeak(t, []byte(handleErr.Error()), leakMarkers...)
			assertNoLeak(t, []byte(res.Summary), leakMarkers...)
			if res.Output != nil {
				raw, _ := json.Marshal(res.Output)
				assertNoLeak(t, raw, leakMarkers...)
			}
		})
	}
	if s.requestCount() != before {
		t.Fatalf("invalid/missing credentials issued %d requests; token must never be sent without a complete bound credential", s.requestCount()-before)
	}
}

type captureRegistry struct {
	ids      []string
	handlers []capapi.Handler
	failID   string
	err      error
}

func (r *captureRegistry) Register(capabilityID string, handler capapi.Handler) error {
	if r.failID != "" && capabilityID == r.failID {
		return r.err
	}
	r.ids = append(r.ids, capabilityID)
	r.handlers = append(r.handlers, handler)
	return nil
}

func TestOpenStackRegisterRegistersBothReadOnlyCapabilities(t *testing.T) {
	registry := &captureRegistry{}
	if err := Register(capapi.Deps{}, registry); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if len(registry.ids) != 2 || registry.ids[0] != CapabilityInventory || registry.ids[1] != CapabilityCollect {
		t.Fatalf("registered ids = %v", registry.ids)
	}
	for index, handler := range registry.handlers {
		if handler == nil {
			t.Fatalf("handler %d is nil", index)
		}
	}
	failure := errors.New("synthetic register failure")
	failing := &captureRegistry{failID: CapabilityCollect, err: failure}
	if err := Register(capapi.Deps{}, failing); !errors.Is(err, failure) {
		t.Fatalf("Register error = %v, want propagated failure", err)
	}
	if len(failing.ids) != 1 || failing.ids[0] != CapabilityInventory {
		t.Fatalf("partial registration ids = %v", failing.ids)
	}
}
