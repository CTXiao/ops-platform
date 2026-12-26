package backend

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	capapi "ops-platform/platform/core/api/capabilities"
)

func TestLBRegisterRegistersReadOnlyInventoryCapability(t *testing.T) {
	registry := &captureLBRegistry{}
	if err := Register(capapi.Deps{}, registry); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if !reflect.DeepEqual(registry.ids, []string{CapabilityInventory}) {
		t.Fatalf("registered ids = %v, want [%s]", registry.ids, CapabilityInventory)
	}
	if registry.handlers[CapabilityInventory] == nil {
		t.Fatalf("handler for %s not registered", CapabilityInventory)
	}
}

func TestLBRegisteredDefaultDegradesToUnsupported(t *testing.T) {
	registry := &captureLBRegistry{}
	if err := Register(capapi.Deps{}, registry); err != nil {
		t.Fatalf("Register: %v", err)
	}
	input, _ := json.Marshal(InventoryInput{ProjectID: syntheticProjectID})
	result, err := registry.handlers[CapabilityInventory].Handle(context.Background(), capapi.Request{Input: input})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	inventory, ok := result.Output.(Inventory)
	if !ok {
		t.Fatalf("output type = %T", result.Output)
	}
	if inventory.Status != StatusUnsupported {
		t.Fatalf("status = %q, want unsupported", inventory.Status)
	}
	if len(inventory.Objects) != 0 || len(inventory.Relations) != 0 || len(inventory.HealthSummaries) != 0 {
		t.Fatalf("default unsupported runner must not fabricate objects or health: %+v", inventory)
	}
	for _, query := range inventory.Queries {
		if query.Status != StatusUnsupported || query.Reason != "live_adapter_not_sampled" {
			t.Fatalf("query %s = %s/%s, want unsupported/live_adapter_not_sampled", query.Query, query.Status, query.Reason)
		}
	}
}

func TestLBInventorySuccessNormalizesDPVSAndESLB(t *testing.T) {
	runner := newSuccessLBRunner()
	handler := NewInventoryHandler(runner)
	handler.Now = lbFixedNow
	input, _ := json.Marshal(InventoryInput{ProjectID: syntheticProjectID})
	var progress []int
	var messages []string
	result, err := handler.Handle(context.Background(), capapi.Request{
		Input: input,
		Progress: func(percent int, message string) {
			progress = append(progress, percent)
			messages = append(messages, message)
		},
	})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	inventory, ok := result.Output.(Inventory)
	if !ok {
		t.Fatalf("output type = %T", result.Output)
	}
	if !reflect.DeepEqual(runner.calls, ReadOnlyQueries()) {
		t.Fatalf("runner calls = %v, want whitelist %v", runner.calls, ReadOnlyQueries())
	}
	for _, call := range runner.calls {
		if !IsReadOnlyQuery(call) {
			t.Fatalf("runner called non-whitelisted query %q", call)
		}
	}
	if inventory.Status != StatusOK {
		t.Fatalf("status = %q, want ok; queries=%+v", inventory.Status, inventory.Queries)
	}
	if inventory.Summary.Objects != 12 || len(inventory.Objects) != 12 {
		t.Fatalf("objects = %d (summary %d), want 12", len(inventory.Objects), inventory.Summary.Objects)
	}
	if inventory.Summary.Relations != 14 || len(inventory.Relations) != 14 {
		t.Fatalf("relations = %d (summary %d), want 14", len(inventory.Relations), inventory.Summary.Relations)
	}
	if len(inventory.Evidence) != 8 || inventory.Summary.QueriesOK != 8 || inventory.Summary.QueriesDegraded != 0 {
		t.Fatalf("evidence/queries = %d/%d/%d", len(inventory.Evidence), inventory.Summary.QueriesOK, inventory.Summary.QueriesDegraded)
	}
	if len(progress) == 0 || progress[len(progress)-1] != 100 {
		t.Fatalf("progress = %v, want final 100", progress)
	}
	for index := 1; index < len(progress); index++ {
		if progress[index] < progress[index-1] {
			t.Fatalf("progress not monotonic: %v", progress)
		}
	}
	if !strings.Contains(result.Summary, "status=ok objects=12 relations=14 evidence=8") {
		t.Fatalf("summary = %q", result.Summary)
	}
	assertLBNoCanaries(t, lbInventoryJSON(t, inventory))
	assertLBNoCanaries(t, result.Summary)
	assertLBNoCanaries(t, strings.Join(messages, "|"))

	relationKinds := map[string]int{}
	for _, relation := range inventory.Relations {
		relationKinds[relation.Kind]++
	}
	wantKinds := map[string]int{RelationContains: 6, RelationExposes: 2, RelationUses: 2, RelationMonitors: 4}
	if !reflect.DeepEqual(relationKinds, wantKinds) {
		t.Fatalf("relation kinds = %v, want %v", relationKinds, wantKinds)
	}

	instances := lbObjectsOfType(inventory.Objects, ObjectTypeInstance)
	if len(instances) != 2 {
		t.Fatalf("instances = %d", len(instances))
	}
	instanceByProduct := map[string]Object{}
	for _, instance := range instances {
		static, ok := instance.Static.(InstanceStatic)
		if !ok {
			t.Fatalf("instance static type = %T", instance.Static)
		}
		instanceByProduct[static.Product] = instance
	}
	dpvsInstance := instanceByProduct[ProductDPVS]
	dpvsStatic := dpvsInstance.Static.(InstanceStatic)
	if dpvsStatic.Version != "1.9.0-synth" || dpvsStatic.CapabilitiesStatus != "observed" || !reflect.DeepEqual(dpvsStatic.Capabilities, []string{"health.summary", "rs.list", "vs.list"}) {
		t.Fatalf("dpvs instance static = %#v", dpvsStatic)
	}
	if dynamic := dpvsInstance.Dynamic.(InstanceDynamic); dynamic.State != "running" {
		t.Fatalf("dpvs instance dynamic = %#v", dynamic)
	}
	eslbInstance := instanceByProduct[ProductESLB]
	if static := eslbInstance.Static.(InstanceStatic); static.Version != "2.4.1-synth" {
		t.Fatalf("eslb instance static = %#v", static)
	}
	if dynamic := eslbInstance.Dynamic.(InstanceDynamic); dynamic.State != "degraded" {
		t.Fatalf("eslb instance dynamic = %#v", dynamic)
	}

	services := lbObjectsOfType(inventory.Objects, ObjectTypeVirtualService)
	if len(services) != 2 {
		t.Fatalf("virtual services = %d", len(services))
	}
	serviceByProduct := map[string]Object{}
	for _, service := range services {
		static := service.Static.(VirtualServiceStatic)
		serviceByProduct[static.Product] = service
	}
	dpvsVS := serviceByProduct[ProductDPVS]
	dpvsVSStatic := dpvsVS.Static.(VirtualServiceStatic)
	if dpvsVSStatic.AddressFamily != "ipv4" || dpvsVSStatic.Protocol != "tcp" || dpvsVSStatic.Port == nil || *dpvsVSStatic.Port != 18080 || dpvsVSStatic.Scheduler != "wrr" {
		t.Fatalf("dpvs vs static = %#v", dpvsVSStatic)
	}
	if dynamic := dpvsVS.Dynamic.(VirtualServiceDynamic); dynamic.State != "up" || dynamic.Health != "healthy" {
		t.Fatalf("dpvs vs dynamic = %#v", dynamic)
	}
	eslbVS := serviceByProduct[ProductESLB]
	eslbVSStatic := eslbVS.Static.(VirtualServiceStatic)
	if eslbVSStatic.AddressFamily != "ipv6" || eslbVSStatic.Protocol != "udp" || eslbVSStatic.Port == nil || *eslbVSStatic.Port != 15353 || eslbVSStatic.Scheduler != "rr" {
		t.Fatalf("eslb vs static = %#v", eslbVSStatic)
	}

	realServers := lbObjectsOfType(inventory.Objects, ObjectTypeRealServer)
	if len(realServers) != 4 {
		t.Fatalf("real servers = %d", len(realServers))
	}
	dpvsHealthyFound := false
	eslbUnhealthyFound := false
	eslbNestedCheckFound := false
	for _, server := range realServers {
		static := server.Static.(RealServerStatic)
		dynamic := server.Dynamic.(RealServerDynamic)
		if static.Weight == nil {
			t.Fatalf("real server weight missing: %#v", static)
		}
		if static.Product == ProductDPVS && *static.Weight == 100 {
			if static.AdminState != "enabled" || dynamic.State != "up" || dynamic.Health != "healthy" || dynamic.HealthCheckResult != "pass" {
				t.Fatalf("dpvs healthy rs = %#v / %#v", static, dynamic)
			}
			dpvsHealthyFound = true
		}
		if static.Product == ProductESLB && static.AdminState == "disabled" && *static.Weight == 0 {
			if dynamic.State == "down" && dynamic.Health == "unhealthy" && dynamic.HealthCheckResult == "fail" {
				eslbUnhealthyFound = true
			}
		}
		if static.Product == ProductESLB && static.AdminState == "enabled" && *static.Weight == 10 {
			if dynamic.HealthCheckResult == "pass" && dynamic.State == "up" && dynamic.Health == "healthy" {
				eslbNestedCheckFound = true
			}
		}
	}
	if !dpvsHealthyFound || !eslbUnhealthyFound || !eslbNestedCheckFound {
		t.Fatalf("real servers not normalized correctly")
	}

	listeners := lbObjectsOfType(inventory.Objects, ObjectTypeListener)
	if len(listeners) != 2 {
		t.Fatalf("listeners = %d", len(listeners))
	}
	for _, listener := range listeners {
		static := listener.Static.(ListenerStatic)
		dynamic := listener.Dynamic.(ListenerDynamic)
		if static.Port == nil || dynamic.State != "up" {
			t.Fatalf("listener = %#v / %#v", static, dynamic)
		}
	}

	monitors := lbObjectsOfType(inventory.Objects, ObjectTypeHealthMonitor)
	if len(monitors) != 2 {
		t.Fatalf("health monitors = %d", len(monitors))
	}
	monitorByProduct := map[string]Object{}
	for _, monitor := range monitors {
		static := monitor.Static.(HealthMonitorStatic)
		monitorByProduct[static.Product] = monitor
	}
	dpvsMonitor := monitorByProduct[ProductDPVS]
	dpvsMonitorStatic := dpvsMonitor.Static.(HealthMonitorStatic)
	if dpvsMonitorStatic.MonitorType != "http" || dpvsMonitorStatic.IntervalMS == nil || *dpvsMonitorStatic.IntervalMS != 5000 ||
		dpvsMonitorStatic.TimeoutMS == nil || *dpvsMonitorStatic.TimeoutMS != 2000 || dpvsMonitorStatic.Retries == nil || *dpvsMonitorStatic.Retries != 3 {
		t.Fatalf("dpvs monitor static = %#v", dpvsMonitorStatic)
	}
	if dynamic := dpvsMonitor.Dynamic.(HealthMonitorDynamic); dynamic.State != "up" {
		t.Fatalf("dpvs monitor dynamic = %#v", dynamic)
	}
	eslbMonitorStatic := monitorByProduct[ProductESLB].Static.(HealthMonitorStatic)
	if eslbMonitorStatic.MonitorType != "tcp" || eslbMonitorStatic.IntervalMS == nil || *eslbMonitorStatic.IntervalMS != 3000 {
		t.Fatalf("eslb monitor static = %#v", eslbMonitorStatic)
	}

	if len(inventory.HealthSummaries) != 2 {
		t.Fatalf("health summaries = %d", len(inventory.HealthSummaries))
	}
	if inventory.HealthSummaries[0].Product != ProductDPVS || inventory.HealthSummaries[1].Product != ProductESLB {
		t.Fatalf("health summary order = %+v", inventory.HealthSummaries)
	}
	for _, summary := range inventory.HealthSummaries {
		if summary.Healthy == nil || *summary.Healthy != 1 || summary.Unhealthy == nil || *summary.Unhealthy != 1 || summary.Unknown == nil || *summary.Unknown != 0 {
			t.Fatalf("health summary = %#v", summary)
		}
	}
}

func TestLBInventoryDegradesExplicitly(t *testing.T) {
	type testCase struct {
		name        string
		mutate      func(*fakeLBRunner)
		wantStatus  string
		wantQueries map[string][2]string
		check       func(t *testing.T, inventory Inventory)
	}
	cases := []testCase{
		{
			name: "all queries forbidden yields forbidden and no fabricated objects",
			mutate: func(r *fakeLBRunner) {
				for _, query := range ReadOnlyQueries() {
					r.results[query] = Observation{Query: query, Status: StatusForbidden, Reason: "permission_denied"}
				}
			},
			wantStatus: StatusForbidden,
			check: func(t *testing.T, inventory Inventory) {
				if len(inventory.Objects) != 0 || len(inventory.Relations) != 0 || len(inventory.HealthSummaries) != 0 {
					t.Fatalf("forbidden inventory fabricated data: %+v", inventory)
				}
				for _, query := range inventory.Queries {
					if query.Status != StatusForbidden || query.Reason != "permission_denied" {
						t.Fatalf("query %s = %s/%s", query.Query, query.Status, query.Reason)
					}
				}
			},
		},
		{
			name: "dpvs forbidden keeps eslb partial",
			mutate: func(r *fakeLBRunner) {
				for _, query := range []string{QueryDPVSInstanceStatus, QueryDPVSVSList, QueryDPVSRSList, QueryDPVSHealthSummary} {
					r.results[query] = Observation{Query: query, Status: StatusForbidden, Reason: "permission_denied"}
				}
			},
			wantStatus: StatusPartial,
			check: func(t *testing.T, inventory Inventory) {
				if len(inventory.Objects) != 6 || len(inventory.Relations) != 7 || len(inventory.HealthSummaries) != 1 {
					t.Fatalf("objects/relations/health = %d/%d/%d, want 6/7/1", len(inventory.Objects), len(inventory.Relations), len(inventory.HealthSummaries))
				}
				for _, object := range inventory.Objects {
					if static, ok := object.Static.(InstanceStatic); ok && static.Product != ProductESLB {
						t.Fatalf("unexpected instance product %q", static.Product)
					}
				}
				for _, query := range []string{QueryDPVSInstanceStatus, QueryDPVSVSList, QueryDPVSRSList, QueryDPVSHealthSummary} {
					assertLBQuery(t, inventory, query, StatusForbidden, "permission_denied")
				}
			},
		},
		{
			name: "dpvs rs timeout yields unavailable timeout and unresolved references",
			mutate: func(r *fakeLBRunner) {
				r.errs = map[string]error{QueryDPVSRSList: context.DeadlineExceeded}
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QueryDPVSRSList: {StatusUnavailable, "timeout"}},
			check: func(t *testing.T, inventory Inventory) {
				for _, server := range lbObjectsOfType(inventory.Objects, ObjectTypeRealServer) {
					if server.Static.(RealServerStatic).Product == ProductDPVS {
						t.Fatalf("timeout dpvs rs must not be fabricated")
					}
				}
				if len(inventory.Objects) != 10 || len(inventory.Relations) != 10 {
					t.Fatalf("objects/relations = %d/%d, want 10/10", len(inventory.Objects), len(inventory.Relations))
				}
				if inventory.Summary.UnresolvedReferences != 0 {
					t.Fatalf("unresolved = %d, want 0 when failed query emits no relations", inventory.Summary.UnresolvedReferences)
				}
			},
		},
		{
			name: "eslb instance unsupported keeps vs rs without instance relation",
			mutate: func(r *fakeLBRunner) {
				r.results[QueryESLBInstanceStatus] = Observation{Query: QueryESLBInstanceStatus, Status: StatusUnsupported, Reason: "not_supported"}
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QueryESLBInstanceStatus: {StatusUnsupported, "not_supported"}},
			check: func(t *testing.T, inventory Inventory) {
				instances := lbObjectsOfType(inventory.Objects, ObjectTypeInstance)
				if len(instances) != 1 || instances[0].Static.(InstanceStatic).Product != ProductDPVS {
					t.Fatalf("instances = %+v", instances)
				}
				if len(inventory.Objects) != 11 || len(inventory.Relations) != 13 || inventory.Summary.UnresolvedReferences != 1 {
					t.Fatalf("objects/relations/unresolved = %d/%d/%d, want 11/13/1", len(inventory.Objects), len(inventory.Relations), inventory.Summary.UnresolvedReferences)
				}
				for _, service := range lbObjectsOfType(inventory.Objects, ObjectTypeVirtualService) {
					if service.Static.(VirtualServiceStatic).Product == ProductESLB {
						if dynamic := service.Dynamic.(VirtualServiceDynamic); dynamic.State != "up" || dynamic.Health != "healthy" {
							t.Fatalf("eslb vs dynamic = %#v", dynamic)
						}
					}
				}
			},
		},
		{
			name: "missing vs fields stay explicit unknown and partial",
			mutate: func(r *fakeLBRunner) {
				payload := `{"product":"eslb","instance_id":"synth-eslb-instance-a","virtual_services":[{"id":"synth-eslb-vs-a","protocol":"udp","port":15353,"scheduler":"rr","state":"up","listeners":[]}]}`
				r.results[QueryESLBVSList] = okLBObs(QueryESLBVSList, payload)
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QueryESLBVSList: {StatusPartial, "missing_fields"}},
			check: func(t *testing.T, inventory Inventory) {
				services := lbObjectsOfType(inventory.Objects, ObjectTypeVirtualService)
				found := false
				for _, service := range services {
					static := service.Static.(VirtualServiceStatic)
					if static.Product != ProductESLB {
						continue
					}
					found = true
					if static.AddressFamily != "unknown" || static.Port == nil || *static.Port != 15353 {
						t.Fatalf("eslb vs static = %#v", static)
					}
					dynamic := service.Dynamic.(VirtualServiceDynamic)
					if dynamic.State != "up" || dynamic.Health != "unknown" {
						t.Fatalf("eslb vs dynamic = %#v", dynamic)
					}
				}
				if !found {
					t.Fatalf("eslb vs missing")
				}
			},
		},
		{
			name: "missing rs fields stay explicit unknown and partial",
			mutate: func(r *fakeLBRunner) {
				payload := `{"product":"dpvs","instance_id":"synth-dpvs-instance-a","real_servers":[{"id":"synth-dpvs-rs-a1","vs_id":"synth-dpvs-vs-a","monitor_id":"synth-dpvs-monitor-a"}]}`
				r.results[QueryDPVSRSList] = okLBObs(QueryDPVSRSList, payload)
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QueryDPVSRSList: {StatusPartial, "missing_fields"}},
			check: func(t *testing.T, inventory Inventory) {
				servers := lbObjectsOfType(inventory.Objects, ObjectTypeRealServer)
				found := false
				for _, server := range servers {
					static := server.Static.(RealServerStatic)
					if static.Product != ProductDPVS {
						continue
					}
					found = true
					if static.Weight != nil || static.AdminState != "unknown" {
						t.Fatalf("dpvs rs static = %#v", static)
					}
					dynamic := server.Dynamic.(RealServerDynamic)
					if dynamic.State != "unknown" || dynamic.Health != "unknown" || dynamic.HealthCheckResult != "unknown" {
						t.Fatalf("dpvs rs dynamic = %#v", dynamic)
					}
				}
				if !found {
					t.Fatalf("dpvs rs missing")
				}
			},
		},
		{
			name: "malformed rs payload degrades unknown without rs objects",
			mutate: func(r *fakeLBRunner) {
				r.results[QueryDPVSRSList] = okLBObs(QueryDPVSRSList, `{"real_servers":`)
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QueryDPVSRSList: {StatusUnknown, "malformed_payload"}},
			check: func(t *testing.T, inventory Inventory) {
				for _, server := range lbObjectsOfType(inventory.Objects, ObjectTypeRealServer) {
					if server.Static.(RealServerStatic).Product == ProductDPVS {
						t.Fatalf("malformed response fabricated dpvs rs")
					}
				}
				if inventory.Summary.UnresolvedReferences != 0 {
					t.Fatalf("unresolved = %d, want 0 when failed query emits no relations", inventory.Summary.UnresolvedReferences)
				}
			},
		},
		{
			name: "product source mismatch is refused",
			mutate: func(r *fakeLBRunner) {
				payload := strings.Replace(lbDPVSInstancePayload(), `"product": "dpvs"`, `"product": "eslb"`, 1)
				r.results[QueryDPVSInstanceStatus] = okLBObs(QueryDPVSInstanceStatus, payload)
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QueryDPVSInstanceStatus: {StatusUnknown, "source_mismatch"}},
			check: func(t *testing.T, inventory Inventory) {
				for _, instance := range lbObjectsOfType(inventory.Objects, ObjectTypeInstance) {
					if instance.Static.(InstanceStatic).Product == ProductDPVS {
						t.Fatalf("product mismatch must not create dpvs instance")
					}
				}
				if inventory.Summary.UnresolvedReferences != 1 {
					t.Fatalf("unresolved = %d, want 1", inventory.Summary.UnresolvedReferences)
				}
			},
		},
		{
			name: "missing instance id degrades unknown missing_fields",
			mutate: func(r *fakeLBRunner) {
				r.results[QueryDPVSInstanceStatus] = okLBObs(QueryDPVSInstanceStatus, `{"product":"dpvs","version":"1.9.0","state":"running","capabilities":["vs.list"]}`)
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QueryDPVSInstanceStatus: {StatusUnknown, "missing_fields"}},
			check: func(t *testing.T, inventory Inventory) {
				for _, instance := range lbObjectsOfType(inventory.Objects, ObjectTypeInstance) {
					if instance.Static.(InstanceStatic).Product == ProductDPVS {
						t.Fatalf("instance without observed id must not be created")
					}
				}
			},
		},
		{
			name: "instance missing fields stay unknown and partial",
			mutate: func(r *fakeLBRunner) {
				r.results[QueryDPVSInstanceStatus] = okLBObs(QueryDPVSInstanceStatus, `{"product":"dpvs","instance_id":"synth-dpvs-instance-a"}`)
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QueryDPVSInstanceStatus: {StatusPartial, "missing_fields"}},
			check: func(t *testing.T, inventory Inventory) {
				for _, instance := range lbObjectsOfType(inventory.Objects, ObjectTypeInstance) {
					static := instance.Static.(InstanceStatic)
					if static.Product != ProductDPVS {
						continue
					}
					if static.Version != "unknown" || static.CapabilitiesStatus != "unknown" || len(static.Capabilities) != 0 {
						t.Fatalf("dpvs instance static = %#v", static)
					}
					if dynamic := instance.Dynamic.(InstanceDynamic); dynamic.State != "unknown" {
						t.Fatalf("dpvs instance dynamic = %#v", dynamic)
					}
				}
			},
		},
		{
			name: "health summary missing counts stay null without fabricated zero",
			mutate: func(r *fakeLBRunner) {
				r.results[QueryDPVSHealthSummary] = okLBObs(QueryDPVSHealthSummary, `{"product":"dpvs","instance_id":"synth-dpvs-instance-a","summary":{"healthy":-1,"unhealthy":2}}`)
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QueryDPVSHealthSummary: {StatusPartial, "missing_fields"}},
			check: func(t *testing.T, inventory Inventory) {
				if len(inventory.HealthSummaries) != 2 {
					t.Fatalf("health summaries = %d", len(inventory.HealthSummaries))
				}
				dpvsSummary := inventory.HealthSummaries[0]
				if dpvsSummary.Product != ProductDPVS || dpvsSummary.Healthy != nil || dpvsSummary.Unknown != nil || dpvsSummary.Unhealthy == nil || *dpvsSummary.Unhealthy != 2 {
					t.Fatalf("dpvs health summary = %#v", dpvsSummary)
				}
				for _, monitor := range lbObjectsOfType(inventory.Objects, ObjectTypeHealthMonitor) {
					if monitor.Static.(HealthMonitorStatic).Product == ProductDPVS {
						t.Fatalf("health checks missing must not fabricate dpvs monitor")
					}
				}
			},
		},
		{
			name: "orphan rs reference yields no guessed relation but counts unresolved",
			mutate: func(r *fakeLBRunner) {
				payload := strings.ReplaceAll(lbDPVSRSPayload(), `"vs_id": "synth-dpvs-vs-a"`, `"vs_id": "missing-vs"`)
				r.results[QueryDPVSRSList] = okLBObs(QueryDPVSRSList, payload)
			},
			wantStatus: StatusPartial,
			check: func(t *testing.T, inventory Inventory) {
				if len(inventory.Relations) != 12 || inventory.Summary.UnresolvedReferences != 2 {
					t.Fatalf("relations/unresolved = %d/%d, want 12/2", len(inventory.Relations), inventory.Summary.UnresolvedReferences)
				}
				if len(lbObjectsOfType(inventory.Objects, ObjectTypeRealServer)) != 4 {
					t.Fatalf("observed rs objects should remain")
				}
			},
		},
		{
			name: "runner unknown status maps to unknown invalid_status",
			mutate: func(r *fakeLBRunner) {
				r.results[QueryESLBRSList] = Observation{Query: QueryESLBRSList, Status: "bogus", Payload: json.RawMessage(lbESLBRSListPayload()), ObservedAt: syntheticObservedAt}
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QueryESLBRSList: {StatusUnknown, "invalid_status"}},
			check: func(t *testing.T, inventory Inventory) {
				for _, server := range lbObjectsOfType(inventory.Objects, ObjectTypeRealServer) {
					if server.Static.(RealServerStatic).Product == ProductESLB {
						t.Fatalf("invalid status payload must not be parsed")
					}
				}
			},
		},
		{
			name: "runner mismatched query source is rejected",
			mutate: func(r *fakeLBRunner) {
				r.results[QueryESLBVSList] = Observation{Query: QueryDPVSVSList, Status: StatusOK, Payload: json.RawMessage(lbESLBVSPayload()), ObservedAt: syntheticObservedAt}
			},
			wantStatus:  StatusPartial,
			wantQueries: map[string][2]string{QueryESLBVSList: {StatusUnknown, "source_mismatch"}},
			check: func(t *testing.T, inventory Inventory) {
				for _, service := range lbObjectsOfType(inventory.Objects, ObjectTypeVirtualService) {
					if service.Static.(VirtualServiceStatic).Product == ProductESLB {
						t.Fatalf("mismatched query source must not produce eslb vs")
					}
				}
			},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			runner := newSuccessLBRunner()
			testCase.mutate(runner)
			inventory, result, err := runLBInventory(t, runner)
			if err != nil {
				t.Fatalf("Handle: %v", err)
			}
			if inventory.Status != testCase.wantStatus {
				t.Fatalf("status = %q, want %q; queries=%+v", inventory.Status, testCase.wantStatus, inventory.Queries)
			}
			for query, want := range testCase.wantQueries {
				assertLBQuery(t, inventory, query, want[0], want[1])
			}
			if testCase.check != nil {
				testCase.check(t, inventory)
			}
			assertLBNoCanaries(t, lbInventoryJSON(t, inventory))
			assertLBNoCanaries(t, result.Summary)
		})
	}
}

func TestLBInventoryRunnerTimeoutStatusReason(t *testing.T) {
	runner := newSuccessLBRunner()
	runner.results[QueryESLBHealthSummary] = Observation{Query: QueryESLBHealthSummary, Status: "timeout", ObservedAt: syntheticObservedAt}
	inventory, _, err := runLBInventory(t, runner)
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	assertLBQuery(t, inventory, QueryESLBHealthSummary, StatusUnavailable, "timeout")
	if inventory.Status != StatusPartial {
		t.Fatalf("status = %q, want partial", inventory.Status)
	}
	if len(inventory.HealthSummaries) != 1 || inventory.HealthSummaries[0].Product != ProductDPVS {
		t.Fatalf("health summaries = %+v", inventory.HealthSummaries)
	}
	for _, monitor := range lbObjectsOfType(inventory.Objects, ObjectTypeHealthMonitor) {
		if monitor.Static.(HealthMonitorStatic).Product == ProductESLB {
			t.Fatalf("timeout health summary must not fabricate eslb monitor")
		}
	}
}

func TestLBInventoryReadOnlyWhitelistGuard(t *testing.T) {
	wantQueries := []string{
		"dpvs.instance.status", "dpvs.vs.list", "dpvs.rs.list", "dpvs.health.summary",
		"eslb.instance.status", "eslb.vs.list", "eslb.rs.list", "eslb.health.summary",
	}
	if got := ReadOnlyQueries(); !reflect.DeepEqual(got, wantQueries) {
		t.Fatalf("ReadOnlyQueries = %v, want %v", got, wantQueries)
	}
	for _, query := range wantQueries {
		if !IsReadOnlyQuery(query) {
			t.Fatalf("whitelisted read-only query %q rejected", query)
		}
	}
	forbidden := []string{
		"dpvs.vs.add", "dpvs.vs.delete", "dpvs.vs.update", "dpvs.rs.add", "dpvs.rs.delete",
		"dpvs.rs.update_weight", "dpvs.pool.create", "dpvs.pool.delete", "dpvs.pool.member.add",
		"dpvs.acl.add", "dpvs.schedule.set", "dpvs.reload", "dpvs.restart", "dpvs.stop", "dpvs.start",
		"dpvs.config.set", "eslb.config.set", "eslb.vs.create", "eslb.vs.update", "eslb.backend.remove",
		"eslb.healthcheck.modify", "eslb.reload", "eslb.restart", "eslb.reset", "eslb.flush",
		"session.list", "connection.detail", "connection.table.read", "tls.private_key.read",
		"capture.start", "stats.reset", "ipvsadm -A", "ipvsadm -a", "ipvsadm -E", "ipvsadm -D",
		"iptables -F", "rm -rf /", "write_config", "",
	}
	runner := UnsupportedRunner{}
	for _, query := range forbidden {
		if IsReadOnlyQuery(query) {
			t.Fatalf("forbidden query %q accepted by whitelist", query)
		}
		if _, err := runner.Run(context.Background(), query); !errors.Is(err, ErrReadOnlyViolation) {
			t.Fatalf("runner on %q error = %v, want ErrReadOnlyViolation", query, err)
		}
	}
	for _, query := range wantQueries {
		obs, err := runner.Run(context.Background(), query)
		if err != nil {
			t.Fatalf("whitelisted runner query %q: %v", query, err)
		}
		if obs.Status != StatusUnsupported {
			t.Fatalf("default unsupported runner status = %q", obs.Status)
		}
	}
}

func TestLBInventorySnapshotModeValidationAndGuard(t *testing.T) {
	runner := newSuccessLBRunner()
	handler := NewInventoryHandler(runner)
	handler.Now = lbFixedNow
	input, _ := json.Marshal(InventoryInput{
		ProjectID:    syntheticProjectID,
		Observations: []Observation{okLBObs(QueryDPVSInstanceStatus, lbDPVSInstancePayload())},
	})
	result, err := handler.Handle(context.Background(), capapi.Request{Input: input})
	if err != nil {
		t.Fatalf("Handle snapshot: %v", err)
	}
	if len(runner.calls) != 0 {
		t.Fatalf("snapshot mode must not call runner, calls=%v", runner.calls)
	}
	inventory := result.Output.(Inventory)
	if inventory.Status != StatusPartial {
		t.Fatalf("snapshot subset status = %q, want partial", inventory.Status)
	}
	assertLBQuery(t, inventory, QueryDPVSInstanceStatus, StatusOK, "")
	for _, query := range []string{QueryDPVSVSList, QueryDPVSRSList, QueryDPVSHealthSummary, QueryESLBInstanceStatus, QueryESLBVSList, QueryESLBRSList, QueryESLBHealthSummary} {
		assertLBQuery(t, inventory, query, StatusUnavailable, "not_observed")
	}
	if len(lbObjectsOfType(inventory.Objects, ObjectTypeInstance)) != 1 {
		t.Fatalf("snapshot instance normalization missing: %+v", inventory.Objects)
	}

	guardCases := []struct {
		name      string
		input     string
		wantError string
		sentinel  error
	}{
		{
			name:      "disallowed vs create observation rejected",
			input:     `{"project_id":"proj-synth-097","observations":[{"query":"dpvs.vs.add","status":"ok","payload":{"virtual_services":[]}}]}`,
			wantError: "read-only query whitelist violation",
			sentinel:  ErrReadOnlyViolation,
		},
		{
			name:      "disallowed reload observation rejected",
			input:     `{"project_id":"proj-synth-097","observations":[{"query":"eslb.reload","status":"ok"}]}`,
			wantError: "read-only query whitelist violation",
			sentinel:  ErrReadOnlyViolation,
		},
		{
			name:      "disallowed session observation rejected",
			input:     `{"project_id":"proj-synth-097","observations":[{"query":"connection.detail","status":"ok"}]}`,
			wantError: "read-only query whitelist violation",
			sentinel:  ErrReadOnlyViolation,
		},
		{
			name:      "unknown observation rejected",
			input:     `{"project_id":"proj-synth-097","observations":[{"query":"unknown.query","status":"ok"}]}`,
			wantError: "read-only query whitelist violation",
			sentinel:  ErrReadOnlyViolation,
		},
		{
			name:      "duplicate observation rejected",
			input:     `{"project_id":"proj-synth-097","observations":[{"query":"eslb.vs.list","status":"ok"},{"query":"eslb.vs.list","status":"ok"}]}`,
			wantError: "duplicate observation query",
		},
		{
			name:      "missing project id rejected",
			input:     `{"observations":[]}`,
			wantError: "project_id is required",
		},
		{
			name:      "invalid input does not echo canary secret",
			input:     `{"project_id":"proj-synth-097","secret":"canary-secret-input"`,
			wantError: "invalid input",
		},
	}
	for _, testCase := range guardCases {
		t.Run(testCase.name, func(t *testing.T) {
			runner := newSuccessLBRunner()
			handler := NewInventoryHandler(runner)
			handler.Now = lbFixedNow
			result, err := handler.Handle(context.Background(), capapi.Request{Input: json.RawMessage(testCase.input)})
			if err == nil {
				t.Fatalf("expected error, got result %+v", result)
			}
			if !strings.Contains(err.Error(), testCase.wantError) {
				t.Fatalf("error = %q, want contains %q", err.Error(), testCase.wantError)
			}
			if strings.Contains(err.Error(), "canary-secret") {
				t.Fatalf("error leaked canary: %q", err.Error())
			}
			if testCase.sentinel != nil && !errors.Is(err, testCase.sentinel) {
				t.Fatalf("error = %v, want errors.Is(%v)", err, testCase.sentinel)
			}
			if len(runner.calls) != 0 {
				t.Fatalf("rejected input executed runner calls: %v", runner.calls)
			}
		})
	}
}

func TestLBInventoryRunnerGuardViolationFailsClosed(t *testing.T) {
	runner := &fakeLBRunner{errs: map[string]error{QueryDPVSInstanceStatus: ErrReadOnlyViolation}}
	inventory, _, err := runLBInventory(t, runner)
	if !errors.Is(err, ErrReadOnlyViolation) {
		t.Fatalf("error = %v, want ErrReadOnlyViolation", err)
	}
	if len(inventory.Objects) != 0 {
		t.Fatalf("fail-closed path returned objects: %+v", inventory.Objects)
	}
	if len(runner.calls) != 1 || runner.calls[0] != QueryDPVSInstanceStatus {
		t.Fatalf("calls = %v, want stop at first guarded query", runner.calls)
	}
}

func TestLBInventoryPayloadAndEntityLimits(t *testing.T) {
	t.Run("oversized payload degrades to payload_too_large", func(t *testing.T) {
		handler := NewInventoryHandler(newSuccessLBRunner())
		handler.Now = lbFixedNow
		handler.MaxPayloadBytes = 16
		input, _ := json.Marshal(InventoryInput{ProjectID: syntheticProjectID})
		result, err := handler.Handle(context.Background(), capapi.Request{Input: input})
		if err != nil {
			t.Fatalf("Handle: %v", err)
		}
		inventory := result.Output.(Inventory)
		if inventory.Status != StatusUnknown {
			t.Fatalf("status = %q, want unknown", inventory.Status)
		}
		for _, query := range inventory.Queries {
			if query.Status != StatusUnknown || query.Reason != "payload_too_large" {
				t.Fatalf("query %s = %s/%s, want unknown/payload_too_large", query.Query, query.Status, query.Reason)
			}
		}
		if len(inventory.Objects) != 0 || len(inventory.HealthSummaries) != 0 {
			t.Fatalf("oversized payload produced objects/health")
		}
	})
	t.Run("entity limit truncates explicitly without guessing health", func(t *testing.T) {
		handler := NewInventoryHandler(newSuccessLBRunner())
		handler.Now = lbFixedNow
		handler.MaxEntities = 1
		input, _ := json.Marshal(InventoryInput{ProjectID: syntheticProjectID})
		result, err := handler.Handle(context.Background(), capapi.Request{Input: input})
		if err != nil {
			t.Fatalf("Handle: %v", err)
		}
		inventory := result.Output.(Inventory)
		if inventory.Status != StatusPartial {
			t.Fatalf("status = %q, want partial", inventory.Status)
		}
		for _, query := range []string{QueryDPVSRSList, QueryESLBRSList} {
			assertLBQuery(t, inventory, query, StatusPartial, "limit_exceeded")
		}
		for _, query := range []string{QueryDPVSInstanceStatus, QueryDPVSVSList, QueryDPVSHealthSummary, QueryESLBInstanceStatus, QueryESLBVSList, QueryESLBHealthSummary} {
			assertLBQuery(t, inventory, query, StatusOK, "")
		}
		if got := len(lbObjectsOfType(inventory.Objects, ObjectTypeRealServer)); got != 2 {
			t.Fatalf("real servers = %d, want 1 per product truncated", got)
		}
		if got := len(lbObjectsOfType(inventory.Objects, ObjectTypeListener)); got != 2 {
			t.Fatalf("listeners = %d, want 1 per product truncated", got)
		}
		assertLBNoCanaries(t, lbInventoryJSON(t, inventory))
	})
}

func TestLBInventoryInputValidation(t *testing.T) {
	handler := NewInventoryHandler(newSuccessLBRunner())
	handler.Now = lbFixedNow
	if _, err := handler.Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"project_id":"   "}`)}); err == nil || !strings.Contains(err.Error(), "project_id is required") {
		t.Fatalf("missing project error = %v", err)
	}
	if _, err := handler.Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"project_id":"proj-synth-097","private_key":"canary-private-key-input"`)}); err == nil || !strings.Contains(err.Error(), "invalid input") {
		t.Fatalf("invalid input error = %v", err)
	} else if strings.Contains(err.Error(), "canary-private") {
		t.Fatalf("invalid input error leaked canary: %v", err)
	}
	if _, err := handler.Handle(context.Background(), capapi.Request{}); err == nil {
		t.Fatalf("empty input must fail")
	}
	var nilHandler *InventoryHandler
	if _, err := nilHandler.Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"project_id":"p"}`)}); err == nil {
		t.Fatalf("nil handler must fail")
	}
}

func TestLBInventoryCancelledContextFailsClosed(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	runner := newSuccessLBRunner()
	runner.errs = map[string]error{QueryDPVSInstanceStatus: context.Canceled}
	handler := NewInventoryHandler(runner)
	handler.Now = lbFixedNow
	input, _ := json.Marshal(InventoryInput{ProjectID: syntheticProjectID})
	if _, err := handler.Handle(ctx, capapi.Request{Input: input}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled error = %v, want context.Canceled", err)
	}
}
