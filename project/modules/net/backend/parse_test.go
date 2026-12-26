package backend

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

var (
	digestPattern      = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	deviceIDPattern    = regexp.MustCompile(`^net_device:[a-z0-9-]+:[a-z0-9-]+(:[0-9a-f]{12})?$`)
	neighborRefPattern = regexp.MustCompile(`^nb-[0-9a-f]{10}$`)
)

func capabilityByName(t *testing.T, out Output, name string) CapabilityState {
	t.Helper()
	for _, item := range out.Capabilities {
		if item.Name == name {
			return item
		}
	}
	t.Fatalf("capability %q not found in %+v", name, out.Capabilities)
	return CapabilityState{}
}

func objectsOfType(out Output, objectType string) []Object {
	result := make([]Object, 0)
	for _, object := range out.Objects {
		if object.Type == objectType {
			result = append(result, object)
		}
	}
	return result
}

func relationsWithSemantics(out Output, semantics string) []Relation {
	result := make([]Relation, 0)
	for _, relation := range out.Relations {
		if relation.Semantics == semantics {
			result = append(result, relation)
		}
	}
	return result
}

func objectsByID(out Output) map[string]Object {
	result := make(map[string]Object, len(out.Objects))
	for _, object := range out.Objects {
		result[object.ID] = object
	}
	return result
}

func sensitiveCanaries() []string {
	return []string{
		"SYNTH-HOST-ALPHA", "SYNTH-HOST-BRAVO", "SYNTH-HOST-CHARLIE", "SYNTH-HOST-DELTA", "SYNTH-HOST-ECHO",
		"192.0.2.10", "192.0.2.11", "192.0.2.12", "192.0.2.13", "192.0.2.14",
		"198.51.100.23", syntheticTarget,
		"SYNTH-SERIAL-HUAWEI-0001", "SYNTH-SERIAL-H3C-0001", "SYNTH-SERIAL-ZTE-0001",
		"SYNTH-SERIAL-RUIJIE-0001", "SYNTH-SERIAL-DPTECH-0001",
		"SYNTH-SN-RUIJIE-0001", "SYNTH-SN-RUIJIE-0002", "SYNTH-SN-RUIJIE-0003", "SYNTH-SN-RUIJIE-0004",
		"02:00:00:00:00:11", "02:00:00:00:00:12", "02:00:00:00:00:13", "02:00:00:00:00:14",
		"SYNTH-NEIGHBOR-A", "SYNTH-NEIGHBOR-B", "0200-0000-0001", "0200-0000-0002",
		"SYNTH-ALARM-", "SYNTH-uplink", "SYNTH-spare", "SYNTH-CUSTOMER",
		"SYNTH-PASSWORD", "SYNTH-TOKEN", "SYNTH-CANARY",
	}
}

func assertNoSensitiveLeak(t *testing.T, out Output) {
	t.Helper()
	encoded, err := json.Marshal(out)
	if err != nil {
		t.Fatalf("marshal output: %v", err)
	}
	text := string(encoded)
	for _, canary := range sensitiveCanaries() {
		if strings.Contains(text, canary) {
			t.Errorf("output leaks sensitive raw value %q", canary)
		}
	}
}

var allowedCapabilityStatuses = map[string]bool{
	StatusAvailable: true, StatusUnsupported: true, StatusForbidden: true,
	StatusTimeout: true, StatusMalformed: true, StatusUnknown: true,
}

var allowedAttributeKeys = map[string]map[string]bool{
	TypeDevice:    {"vendor": true, "product_family": true, "model": true, "software_version": true, "patch": true, "role": true, "serial_digest": true, "source": true, "observed_at": true},
	TypeChassis:   {"chassis": true, "status": true},
	TypeBoard:     {"slot": true, "board_type": true, "status": true, "role": true},
	TypeInterface: {"interface_type": true, "subtype": true, "admin_status": true, "oper_status": true},
	TypeAggregate: {"status": true, "mode": true, "member_count": true},
	TypeVLAN:      {"vlan_id": true},
	TypeRoute:     {"protocol": true, "routes": true, "active": true},
	TypeNeighbor:  {"local_interface": true, "neighbor_ref": true},
	TypeAlarm:     {"severity": true, "count": true},
	TypeResource:  {"resource": true, "utilization_percent": true, "unit": true},
}

var allowedSemantics = map[string]bool{
	SemanticsContains: true, SemanticsOwns: true, SemanticsAggregates: true,
	SemanticsTerminatesOn: true, SemanticsHasRouteSummary: true,
	SemanticsHasNeighbor: true, SemanticsHasAlarm: true, SemanticsHasResource: true,
}

func assertEnvelopeIsSafe(t *testing.T, out Output, source, observedAt string) {
	t.Helper()
	encoded, err := json.Marshal(out)
	if err != nil {
		t.Fatalf("marshal output: %v", err)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &top); err != nil {
		t.Fatalf("decode output envelope: %v", err)
	}
	for _, key := range []string{"status", "observed_at", "objects", "relations", "evidence", "capabilities"} {
		if _, ok := top[key]; !ok {
			t.Errorf("envelope lacks %q", key)
		}
	}
	if len(top) != 6 {
		t.Errorf("envelope has unexpected fields: %d", len(top))
	}
	if len(out.Objects) == 0 && string(top["objects"]) != "[]" {
		t.Errorf("empty objects must encode as [], got %s", top["objects"])
	}
	objectIDs := map[string]bool{}
	for _, object := range out.Objects {
		objectIDs[object.ID] = true
		if object.ID == "" || object.Type == "" || object.Name == "" {
			t.Errorf("object lacks id/type/name: %+v", object)
		}
		allowed, ok := allowedAttributeKeys[object.Type]
		if !ok {
			t.Errorf("unexpected object type %q", object.Type)
			continue
		}
		for key := range object.Attributes {
			if !allowed[key] {
				t.Errorf("object %s (%s) emits disallowed attribute %q", object.ID, object.Type, key)
			}
		}
	}
	for _, relation := range out.Relations {
		if !allowedSemantics[relation.Semantics] {
			t.Errorf("unexpected relation semantics %q", relation.Semantics)
		}
		if !objectIDs[relation.SourceID] {
			t.Errorf("relation source %q is not an emitted object", relation.SourceID)
		}
		if !objectIDs[relation.TargetID] {
			t.Errorf("relation target %q is not an emitted object", relation.TargetID)
		}
	}
	if len(out.Evidence) != 0 {
		var rawEvidence []map[string]any
		if err := json.Unmarshal(top["evidence"], &rawEvidence); err != nil {
			t.Fatalf("decode evidence: %v", err)
		}
		for index, item := range rawEvidence {
			if len(item) != 4 {
				t.Errorf("evidence[%d] must have only capability/source/observed_at/digest, got %v", index, item)
			}
			for _, key := range []string{"capability", "source", "observed_at", "digest"} {
				if _, ok := item[key]; !ok {
					t.Errorf("evidence[%d] lacks %q", index, key)
				}
			}
		}
	}
	for _, item := range out.Evidence {
		if !digestPattern.MatchString(item.Digest) {
			t.Errorf("evidence digest %q is not sha256", item.Digest)
		}
		if item.Source != source || item.ObservedAt != observedAt {
			t.Errorf("evidence metadata = %q/%q, want %q/%q", item.Source, item.ObservedAt, source, observedAt)
		}
	}
	for _, capability := range out.Capabilities {
		if !allowedCapabilityStatuses[capability.Status] {
			t.Errorf("capability %q has invalid status %q", capability.Name, capability.Status)
		}
		for _, part := range capability.Parts {
			if !allowedCapabilityStatuses[part.Status] {
				t.Errorf("capability %q part %q has invalid status %q", capability.Name, part.Command, part.Status)
			}
		}
	}
	assertNoSensitiveLeak(t, out)
}

func TestParseFiveVendorDialectsAndHierarchy(t *testing.T) {
	bgpWant := map[string][2]int{
		"huawei": {3, 3}, "h3c": {5, 4}, "zte": {3, 3}, "ruijie": {5, 5}, "dptech": {5, 4},
	}
	resourceWant := map[string]map[string]int{
		"huawei": {"cpu": 12, "memory": 25},
		"h3c":    {"cpu": 9, "memory": 25},
		"zte":    {"cpu": 17, "memory": 41},
		"ruijie": {"cpu": 22, "memory": 35},
		"dptech": {"cpu": 18, "memory": 46},
	}
	alarmWant := map[string]map[string]int{
		"huawei": {"critical": 1, "major": 2, "minor": 1},
		"h3c":    {"critical": 1, "major": 1},
		"zte":    {"major": 1, "minor": 1},
		"ruijie": {"minor": 1, "warning": 1, "major": 1},
		"dptech": {"warning": 1, "critical": 1},
	}

	for _, fixture := range vendorFixtures() {
		fixture := fixture
		t.Run(fixture.name, func(t *testing.T) {
			input := testInput(fixture)
			out := Parse(input)
			if out.Status != StatusAvailable {
				t.Fatalf("envelope status = %q, want available", out.Status)
			}
			if out.ObservedAt != syntheticObservedAt {
				t.Errorf("observed_at = %q, want %q", out.ObservedAt, syntheticObservedAt)
			}
			if len(out.Capabilities) != len(QueryFamilies()) {
				t.Fatalf("capabilities = %d, want %d", len(out.Capabilities), len(QueryFamilies()))
			}
			for index, name := range QueryFamilies() {
				capability := out.Capabilities[index]
				if capability.Name != name {
					t.Errorf("capability order[%d] = %q, want %q", index, capability.Name, name)
				}
				if capability.Status != StatusAvailable {
					t.Errorf("capability %s status = %q (%s), want available", name, capability.Status, capability.Message)
				}
				if len(capability.Parts) == 0 {
					t.Errorf("capability %s has no command parts", name)
				}
				for _, part := range capability.Parts {
					if part.Status != StatusAvailable {
						t.Errorf("capability %s part %q status = %q (%s)", name, part.Command, part.Status, part.Message)
					}
					if !IsAllowedQuery(part.Command) {
						t.Errorf("capability part %q is not allowlisted", part.Command)
					}
				}
			}

			devices := objectsOfType(out, TypeDevice)
			if len(devices) != 1 {
				t.Fatalf("devices = %d, want 1", len(devices))
			}
			device := devices[0]
			if !deviceIDPattern.MatchString(device.ID) {
				t.Errorf("device id %q is not built from normalized fields", device.ID)
			}
			attrs := device.Attributes
			if attrs["vendor"] != fixture.vendor || attrs["model"] != fixture.wantModel ||
				attrs["product_family"] != fixture.wantFamily || attrs["software_version"] != fixture.wantSoftware ||
				attrs["role"] != fixture.wantRole {
				t.Errorf("identity attrs = %+v", attrs)
			}
			if attrs["source"] != "synthetic" || attrs["observed_at"] != syntheticObservedAt {
				t.Errorf("device metadata = %v/%v", attrs["source"], attrs["observed_at"])
			}
			patch, patchSet := attrs["patch"]
			if patchSet != fixture.wantPatchSet || (patchSet && patch != fixture.wantPatch) {
				t.Errorf("patch = %v (present=%v), want %q (present=%v)", patch, patchSet, fixture.wantPatch, fixture.wantPatchSet)
			}
			serial, ok := attrs["serial_digest"].(string)
			if !ok || !digestPattern.MatchString(serial) {
				t.Errorf("serial_digest = %v, want sha256 digest", attrs["serial_digest"])
			}
			if strings.Contains(device.ID, "SYNTH-SERIAL") {
				t.Errorf("device id leaks serial: %q", device.ID)
			}

			counts := map[string]int{}
			for _, object := range out.Objects {
				counts[object.Type]++
			}
			checks := map[string]int{
				TypeDevice: 1, TypeChassis: fixture.wantChassis, TypeBoard: fixture.wantBoards,
				TypeInterface: fixture.wantInterfaces, TypeAggregate: fixture.wantAggregates,
				TypeVLAN: fixture.wantVLANs, TypeRoute: fixture.wantRoutes,
				TypeNeighbor: fixture.wantNeighbors, TypeAlarm: fixture.wantAlarmObjects,
				TypeResource: fixture.wantResources,
			}
			for objectType, want := range checks {
				if counts[objectType] != want {
					t.Errorf("%s count = %d, want %d", objectType, counts[objectType], want)
				}
			}

			physical, logical := 0, 0
			for _, object := range objectsOfType(out, TypeInterface) {
				switch object.Attributes["interface_type"] {
				case "physical":
					physical++
				case "logical":
					logical++
				default:
					t.Errorf("interface %s has unexpected type %v", object.Name, object.Attributes["interface_type"])
				}
				if object.Attributes["admin_status"] == "" || object.Attributes["oper_status"] == "" {
					t.Errorf("interface %s lacks admin/oper status", object.Name)
				}
			}
			if physical != fixture.wantPhysicalIface || logical != fixture.wantLogicalIface {
				t.Errorf("physical/logical = %d/%d, want %d/%d", physical, logical, fixture.wantPhysicalIface, fixture.wantLogicalIface)
			}

			aggregates := objectsOfType(out, TypeAggregate)
			memberTotal := 0
			for _, aggregate := range aggregates {
				memberTotal += toInt(aggregate.Attributes["member_count"])
				if aggregate.Attributes["status"] == "" {
					t.Errorf("aggregate %s lacks status", aggregate.Name)
				}
			}
			if memberTotal != 2 {
				t.Errorf("aggregate member_count total = %d, want 2", memberTotal)
			}
			if got := len(relationsWithSemantics(out, SemanticsAggregates)); got != 2 {
				t.Errorf("aggregates relations = %d, want 2", got)
			}
			contains := relationsWithSemantics(out, SemanticsContains)
			chassisToBoard := 0
			for _, relation := range contains {
				if strings.HasPrefix(relation.TargetID, "net_board:") && strings.HasPrefix(relation.SourceID, "net_chassis:") {
					chassisToBoard++
				}
			}
			if chassisToBoard != fixture.wantBoards {
				t.Errorf("chassis->board relations = %d, want %d", chassisToBoard, fixture.wantBoards)
			}

			if fixture.wantVLANs == 1 {
				vlans := objectsOfType(out, TypeVLAN)
				if len(vlans) != 1 || toInt(vlans[0].Attributes["vlan_id"]) != 100 || vlans[0].Name != "vlan-100" {
					t.Errorf("vlan objects = %+v", vlans)
				}
				if got := len(relationsWithSemantics(out, SemanticsTerminatesOn)); got != 1 {
					t.Errorf("interface->vlan relations = %d, want 1", got)
				}
			}

			routes := map[string]Object{}
			for _, route := range objectsOfType(out, TypeRoute) {
				routes[route.Name] = route
			}
			bgp, ok := routes["bgp"]
			if !ok {
				t.Fatalf("missing bgp route summary: %+v", routes)
			}
			wantBGP := bgpWant[fixture.name]
			if toInt(bgp.Attributes["routes"]) != wantBGP[0] || toInt(bgp.Attributes["active"]) != wantBGP[1] {
				t.Errorf("bgp routes/active = %v/%v, want %d/%d", bgp.Attributes["routes"], bgp.Attributes["active"], wantBGP[0], wantBGP[1])
			}

			resources := map[string]int{}
			for _, resource := range objectsOfType(out, TypeResource) {
				kind, _ := resource.Attributes["resource"].(string)
				resources[kind] = toInt(resource.Attributes["utilization_percent"])
				if resource.Attributes["unit"] != "percent" {
					t.Errorf("resource %s unit = %v", resource.Name, resource.Attributes["unit"])
				}
			}
			if !reflect.DeepEqual(resources, resourceWant[fixture.name]) {
				t.Errorf("resource summary = %v, want %v", resources, resourceWant[fixture.name])
			}

			alarms := map[string]int{}
			for _, alarm := range objectsOfType(out, TypeAlarm) {
				severity, _ := alarm.Attributes["severity"].(string)
				alarms[severity] = toInt(alarm.Attributes["count"])
			}
			if !reflect.DeepEqual(alarms, alarmWant[fixture.name]) {
				t.Errorf("alarm summary = %v, want %v", alarms, alarmWant[fixture.name])
			}

			for _, neighbor := range objectsOfType(out, TypeNeighbor) {
				ref, _ := neighbor.Attributes["neighbor_ref"].(string)
				if !neighborRefPattern.MatchString(ref) {
					t.Errorf("neighbor_ref = %q, want digest reference", ref)
				}
				if local, _ := neighbor.Attributes["local_interface"].(string); !validInterfaceName(local) {
					t.Errorf("neighbor local_interface = %q", local)
				}
			}

			if len(out.Evidence) != len(QueryFamilies()) {
				t.Fatalf("evidence = %d, want %d", len(out.Evidence), len(QueryFamilies()))
			}
			for index, item := range out.Evidence {
				if item.Capability != QueryFamilies()[index] {
					t.Errorf("evidence[%d] capability = %q, want %q", index, item.Capability, QueryFamilies()[index])
				}
			}
			assertEnvelopeIsSafe(t, out, "synthetic", syntheticObservedAt)

			encoded, _ := json.Marshal(out)
			for _, raw := range fixture.observed {
				if text := strings.TrimSpace(raw); text != "" && strings.Contains(string(encoded), text) {
					t.Errorf("output contains raw command output verbatim")
				}
			}
			if !reflect.DeepEqual(out, Parse(input)) {
				t.Errorf("Parse is not deterministic for %s", fixture.name)
			}
			if !reflect.DeepEqual(out, Parse(testInput(fixture))) {
				t.Errorf("Parse mutated input for %s", fixture.name)
			}
		})
	}
}

func TestParseUnknownAndMalformedResponses(t *testing.T) {
	base := func(observed map[string]string) Input {
		return Input{ObservedAt: syntheticObservedAt, Source: "synthetic", Observed: observed}
	}
	cases := []struct {
		name           string
		input          Input
		wantVersion    string
		wantVersionMsg string
		wantVendor     string
		wantModel      string
		wantSoftware   string
		wantStatus     string
	}{
		{
			name:           "unknown_vendor_text",
			input:          base(map[string]string{"display version": "SYNTHETIC-OPAQUE-DEVICE\nFirmware level forty-two\nSYNTH-CANARY-UNKNOWN\n"}),
			wantVersion:    StatusUnknown,
			wantVersionMsg: "unrecognized_vendor",
			wantVendor:     "unknown", wantModel: "unknown", wantSoftware: "unknown",
			wantStatus: StatusUnknown,
		},
		{
			name:           "known_vendor_incomplete_identity",
			input:          base(map[string]string{"display version": "Huawei Versatile Routing Platform Software\nSYNTH-CANARY-INCOMPLETE\n"}),
			wantVersion:    StatusMalformed,
			wantVersionMsg: "incomplete_identity",
			wantVendor:     "huawei", wantModel: "unknown", wantSoftware: "unknown",
			wantStatus: StatusUnknown,
		},
		{
			name:           "conflicting_vendor_fingerprints",
			input:          base(map[string]string{"display version": "Huawei Versatile Routing Platform Software\nH3C Comware Software, Version 7.1.070, Release 8307P57\nHUAWEI CE6865E-48S8CQ Routing Switch uptime is 1 day\n"}),
			wantVersion:    StatusUnknown,
			wantVersionMsg: "ambiguous_vendor",
			wantVendor:     "unknown", wantModel: "unknown", wantSoftware: "unknown",
			wantStatus: StatusUnknown,
		},
		{
			name:           "two_version_outputs_disagree",
			input:          base(map[string]string{"display version": huaweiVersionOutput, "show version": zteVersionOutput}),
			wantVersion:    StatusUnknown,
			wantVersionMsg: "ambiguous_vendor",
			wantVendor:     "unknown", wantModel: "unknown", wantSoftware: "unknown",
			wantStatus: StatusUnknown,
		},
		{
			name:           "empty_version_output",
			input:          base(map[string]string{"display version": "  \n\t\n"}),
			wantVersion:    StatusMalformed,
			wantVersionMsg: "empty_output",
			wantVendor:     "unknown", wantModel: "unknown", wantSoftware: "unknown",
			wantStatus: StatusUnknown,
		},
		{
			name:           "unsupported_version_output",
			input:          base(map[string]string{"show version": "% Error: Unrecognized command found at '^' position."}),
			wantVersion:    StatusUnsupported,
			wantVersionMsg: "unsupported_response",
			wantVendor:     "unknown", wantModel: "unknown", wantSoftware: "unknown",
			wantStatus: StatusUnknown,
		},
		{
			name:           "conflicting_normalized_command_labels",
			input:          base(map[string]string{"display version": huaweiVersionOutput, "Display  Version": "SYNTH-CANARY-DUPLICATE"}),
			wantVersion:    StatusMalformed,
			wantVersionMsg: "ambiguous_observation",
			wantVendor:     "unknown", wantModel: "unknown", wantSoftware: "unknown",
			wantStatus: StatusUnknown,
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			out := Parse(tc.input)
			if out.Status != tc.wantStatus {
				t.Errorf("envelope status = %q, want %q", out.Status, tc.wantStatus)
			}
			version := capabilityByName(t, out, FamilyVersion)
			if version.Status != tc.wantVersion || version.Message != tc.wantVersionMsg {
				t.Errorf("version = %q/%q, want %q/%q", version.Status, version.Message, tc.wantVersion, tc.wantVersionMsg)
			}
			devices := objectsOfType(out, TypeDevice)
			if len(devices) != 1 {
				t.Fatalf("devices = %d, want 1 placeholder", len(devices))
			}
			attrs := devices[0].Attributes
			if attrs["vendor"] != tc.wantVendor || attrs["model"] != tc.wantModel || attrs["software_version"] != tc.wantSoftware {
				t.Errorf("identity = %v/%v/%v, want %v/%v/%v", attrs["vendor"], attrs["model"], attrs["software_version"], tc.wantVendor, tc.wantModel, tc.wantSoftware)
			}
			for _, name := range QueryFamilies()[1:] {
				capability := capabilityByName(t, out, name)
				if capability.Status != StatusUnknown {
					t.Errorf("capability %s status = %q, want unknown", name, capability.Status)
				}
			}
			if len(out.Evidence) != 0 {
				t.Errorf("evidence = %d, want 0 for unresolved identity", len(out.Evidence))
			}
			assertEnvelopeIsSafe(t, out, "synthetic", syntheticObservedAt)
		})
	}
}

func TestParseExplicitDegradation(t *testing.T) {
	baseFixture := huaweiFixture()
	baseOut := Parse(testInput(baseFixture))
	inputWith := func(mutate func(map[string]string)) Input {
		snapshot := snapshotOf(baseFixture)
		mutate(snapshot)
		input := testInput(baseFixture)
		input.Observed = snapshot
		return input
	}
	assertOtherCapabilitiesAvailable := func(t *testing.T, out Output, degraded string) {
		t.Helper()
		for _, capability := range out.Capabilities {
			if capability.Name == degraded {
				continue
			}
			if capability.Status != StatusAvailable {
				t.Errorf("%s status = %q, expected the rest of the device to stay available", capability.Name, capability.Status)
			}
		}
	}

	t.Run("unsupported_lldp_does_not_fail_device", func(t *testing.T) {
		out := Parse(inputWith(func(snapshot map[string]string) {
			snapshot["display lldp neighbor brief"] = "% Error: Unrecognized command found at '^' position."
		}))
		if out.Status != StatusAvailable {
			t.Fatalf("envelope = %q, want available", out.Status)
		}
		lldp := capabilityByName(t, out, FamilyLLDP)
		if lldp.Status != StatusUnsupported || lldp.Message != "unsupported_response" {
			t.Errorf("lldp = %q/%q", lldp.Status, lldp.Message)
		}
		if got := len(objectsOfType(out, TypeNeighbor)); got != 0 {
			t.Errorf("neighbors = %d, want 0", got)
		}
		if got := len(objectsOfType(out, TypeInterface)); got != baseFixture.wantInterfaces {
			t.Errorf("interfaces = %d, want %d", got, baseFixture.wantInterfaces)
		}
		if len(out.Evidence) != len(QueryFamilies())-1 {
			t.Errorf("evidence = %d, want %d", len(out.Evidence), len(QueryFamilies())-1)
		}
		for _, item := range out.Evidence {
			if item.Capability == FamilyLLDP {
				t.Errorf("unsupported lldp must not produce evidence")
			}
		}
		assertOtherCapabilitiesAvailable(t, out, FamilyLLDP)
		assertEnvelopeIsSafe(t, out, "synthetic", syntheticObservedAt)
	})

	t.Run("missing_alarm_is_unknown_not_fatal", func(t *testing.T) {
		out := Parse(inputWith(func(snapshot map[string]string) { delete(snapshot, "display alarm active") }))
		if out.Status != StatusAvailable {
			t.Fatalf("envelope = %q, want available", out.Status)
		}
		alarm := capabilityByName(t, out, FamilyAlarm)
		if alarm.Status != StatusUnknown || alarm.Message != "not_observed" {
			t.Errorf("alarm = %q/%q, want unknown/not_observed", alarm.Status, alarm.Message)
		}
		if got := len(objectsOfType(out, TypeAlarm)); got != 0 {
			t.Errorf("alarms = %d, want 0", got)
		}
		if len(out.Evidence) != len(QueryFamilies())-1 {
			t.Errorf("evidence = %d, want %d", len(out.Evidence), len(QueryFamilies())-1)
		}
		assertOtherCapabilitiesAvailable(t, out, FamilyAlarm)
	})

	t.Run("forbidden_lldp_response_is_item_level", func(t *testing.T) {
		out := Parse(inputWith(func(snapshot map[string]string) {
			snapshot["display lldp neighbor brief"] = "% Permission denied for this command"
		}))
		if out.Status != StatusAvailable {
			t.Fatalf("envelope = %q, want available", out.Status)
		}
		lldp := capabilityByName(t, out, FamilyLLDP)
		if lldp.Status != StatusForbidden || lldp.Message != "forbidden_response" {
			t.Errorf("lldp = %q/%q", lldp.Status, lldp.Message)
		}
		assertOtherCapabilitiesAvailable(t, out, FamilyLLDP)
		assertEnvelopeIsSafe(t, out, "synthetic", syntheticObservedAt)
	})

	t.Run("route_timeout_is_item_level", func(t *testing.T) {
		out := Parse(inputWith(func(snapshot map[string]string) {
			snapshot["display ip routing-table summary"] = "Error: operation timed out"
		}))
		if out.Status != StatusAvailable {
			t.Fatalf("envelope = %q, want available", out.Status)
		}
		route := capabilityByName(t, out, FamilyRoute)
		if route.Status != StatusTimeout || route.Message != "timeout_response" {
			t.Errorf("route = %q/%q", route.Status, route.Message)
		}
		if got := len(objectsOfType(out, TypeRoute)); got != 0 {
			t.Errorf("routes = %d, want 0", got)
		}
		assertOtherCapabilitiesAvailable(t, out, FamilyRoute)
	})

	t.Run("malformed_alarm_output_is_item_level", func(t *testing.T) {
		out := Parse(inputWith(func(snapshot map[string]string) {
			snapshot["display alarm active"] = "nothing recognizable at all"
		}))
		if out.Status != StatusAvailable {
			t.Fatalf("envelope = %q, want available", out.Status)
		}
		alarm := capabilityByName(t, out, FamilyAlarm)
		if alarm.Status != StatusMalformed || alarm.Message != "unrecognized_response" {
			t.Errorf("alarm = %q/%q", alarm.Status, alarm.Message)
		}
		assertOtherCapabilitiesAvailable(t, out, FamilyAlarm)
	})

	t.Run("resources_single_command_timeout_keeps_memory", func(t *testing.T) {
		out := Parse(inputWith(func(snapshot map[string]string) {
			snapshot["display cpu-usage"] = "Error: operation timed out"
		}))
		resources := capabilityByName(t, out, FamilyResources)
		if resources.Status != StatusAvailable {
			t.Fatalf("resources = %q/%q, want available", resources.Status, resources.Message)
		}
		if len(resources.Parts) != 2 {
			t.Fatalf("resources parts = %d, want 2", len(resources.Parts))
		}
		if resources.Parts[0].Command != "display cpu-usage" || resources.Parts[0].Status != StatusTimeout {
			t.Errorf("cpu part = %+v", resources.Parts[0])
		}
		if resources.Parts[1].Command != "display memory-usage" || resources.Parts[1].Status != StatusAvailable {
			t.Errorf("memory part = %+v", resources.Parts[1])
		}
		items := objectsOfType(out, TypeResource)
		if len(items) != 1 || items[0].Name != "memory" || toInt(items[0].Attributes["utilization_percent"]) != 25 {
			t.Errorf("resources objects = %+v, want only memory=25", items)
		}
		assertOtherCapabilitiesAvailable(t, out, FamilyResources)
	})

	t.Run("resources_both_parts_forbidden", func(t *testing.T) {
		out := Parse(inputWith(func(snapshot map[string]string) {
			snapshot["display cpu-usage"] = "% Permission denied"
			snapshot["display memory-usage"] = "% Authorization failed"
		}))
		if out.Status != StatusAvailable {
			t.Fatalf("envelope = %q, want available", out.Status)
		}
		resources := capabilityByName(t, out, FamilyResources)
		if resources.Status != StatusForbidden {
			t.Errorf("resources = %q/%q, want forbidden", resources.Status, resources.Message)
		}
		if got := len(objectsOfType(out, TypeResource)); got != 0 {
			t.Errorf("resources objects = %d, want 0", got)
		}
		assertOtherCapabilitiesAvailable(t, out, FamilyResources)
		for _, item := range out.Evidence {
			if item.Capability == FamilyResources {
				t.Errorf("forbidden resources must not produce evidence")
			}
		}
	})

	t.Run("benign_unlisted_command_is_ignored", func(t *testing.T) {
		input := inputWith(func(snapshot map[string]string) {
			snapshot["show clock"] = "SYNTH-CANARY-CLOCK 12:00:00"
		})
		out := Parse(input)
		if !reflect.DeepEqual(out, baseOut) {
			t.Errorf("unlisted benign command changed normalized output")
		}
		encoded, _ := json.Marshal(out)
		if strings.Contains(string(encoded), "SYNTH-CANARY-CLOCK") {
			t.Errorf("ignored raw output leaked")
		}
	})

	for _, forbidden := range []string{"save", "system-view", "display version | save", "display version\nsave", "configure terminal"} {
		forbidden := forbidden
		t.Run("forbidden_observation_"+strings.ReplaceAll(forbidden, " ", "_"), func(t *testing.T) {
			input := inputWith(func(snapshot map[string]string) {
				snapshot[forbidden] = "SYNTH-CANARY-FORBIDDEN"
			})
			out := Parse(input)
			if out.Status != StatusForbidden {
				t.Fatalf("status = %q, want forbidden", out.Status)
			}
			if len(out.Objects) != 0 || len(out.Relations) != 0 || len(out.Evidence) != 0 {
				t.Errorf("forbidden observation must emit no objects/relations/evidence")
			}
			for _, capability := range out.Capabilities {
				if capability.Status != StatusForbidden || capability.Message != "forbidden_command" {
					t.Errorf("capability %s = %q/%q, want forbidden/forbidden_command", capability.Name, capability.Status, capability.Message)
				}
			}
			encoded, _ := json.Marshal(out)
			if strings.Contains(string(encoded), "SYNTH-CANARY-FORBIDDEN") || strings.Contains(string(encoded), "SYNTH-HOST-ALPHA") {
				t.Errorf("forbidden output leaked raw data")
			}
			assertEnvelopeIsSafe(t, out, "observed", syntheticObservedAt)
		})
	}
}

func TestParseEvidenceDigestChangesWithOutputOnly(t *testing.T) {
	fixture := huaweiFixture()
	base := Parse(testInput(fixture))
	changedInput := testInput(fixture)
	changedObserved := snapshotOf(fixture)
	changedObserved["display memory-usage"] = strings.Replace(huaweiMemoryOutput, "25%", "26%", 1)
	changedInput.Observed = changedObserved
	changed := Parse(changedInput)
	baseDigest := map[string]string{}
	for _, item := range base.Evidence {
		baseDigest[item.Capability] = item.Digest
	}
	changedDigest := map[string]string{}
	for _, item := range changed.Evidence {
		changedDigest[item.Capability] = item.Digest
	}
	if baseDigest[FamilyResources] == changedDigest[FamilyResources] {
		t.Errorf("resources digest did not change when raw observation changed")
	}
	if baseDigest[FamilyVersion] != changedDigest[FamilyVersion] {
		t.Errorf("version digest changed although version observation was untouched")
	}
	if baseDigest[FamilyAlarm] != changedDigest[FamilyAlarm] {
		t.Errorf("alarm digest changed although alarm observation was untouched")
	}
}

func TestParseNormalizesMetadataAndSource(t *testing.T) {
	fixture := huaweiFixture()
	input := testInput(fixture)
	input.ObservedAt = "2026-01-02T11:04:05+08:00"
	input.Source = "arbitrary-SYNTH-CANARY-label"
	out := Parse(input)
	if out.ObservedAt != syntheticObservedAt {
		t.Errorf("observed_at = %q, want %q", out.ObservedAt, syntheticObservedAt)
	}
	devices := objectsOfType(out, TypeDevice)
	if len(devices) != 1 || devices[0].Attributes["source"] != "observed" || devices[0].Attributes["observed_at"] != syntheticObservedAt {
		t.Errorf("device metadata = %+v", devices)
	}
	for _, item := range out.Evidence {
		if item.Source != "observed" || item.ObservedAt != syntheticObservedAt {
			t.Errorf("evidence metadata = %+v", item)
		}
	}
	assertNoSensitiveLeak(t, out)

	input.ObservedAt = "not-a-timestamp"
	input.Source = ""
	out = Parse(input)
	if out.ObservedAt != "unknown" {
		t.Errorf("invalid observed_at = %q, want unknown", out.ObservedAt)
	}
	if devices := objectsOfType(out, TypeDevice); len(devices) != 1 || devices[0].Attributes["source"] != "observed" {
		t.Errorf("default source/device = %+v", devices)
	}
}

func TestParseIncompleteAndEmptyObservation(t *testing.T) {
	out := Parse(Input{ObservedAt: syntheticObservedAt, Source: "synthetic"})
	if out.Status != StatusUnknown || len(out.Objects) != 0 || len(out.Relations) != 0 || len(out.Evidence) != 0 {
		t.Errorf("empty observation output = %+v", out)
	}
	if len(out.Capabilities) != len(QueryFamilies()) {
		t.Fatalf("capabilities = %d, want %d", len(out.Capabilities), len(QueryFamilies()))
	}
	for _, capability := range out.Capabilities {
		if capability.Status != StatusUnknown || capability.Message != "not_observed" {
			t.Errorf("capability %s = %q/%q, want unknown/not_observed", capability.Name, capability.Status, capability.Message)
		}
	}
	assertEnvelopeIsSafe(t, out, "observed", syntheticObservedAt)

	onlyBenign := Parse(Input{ObservedAt: syntheticObservedAt, Observed: map[string]string{"show clock": "12:00:00"}})
	if onlyBenign.Status != StatusUnknown || len(onlyBenign.Objects) != 0 {
		t.Errorf("only benign unlisted command should emit no device, got %+v", onlyBenign)
	}
	assertEnvelopeIsSafe(t, onlyBenign, "observed", syntheticObservedAt)
}

func TestResponseClassificationStatuses(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		status  string
		message string
	}{
		{"forbidden_permission", "% Permission denied", StatusForbidden, "forbidden_response"},
		{"forbidden_privilege", "Error: Insufficient privilege level", StatusForbidden, "forbidden_response"},
		{"timeout", "Timeout: operation timed out", StatusTimeout, "timeout_response"},
		{"unsupported", "Error: Unrecognized command", StatusUnsupported, "unsupported_response"},
		{"unsupported_word", "command not supported on this device", StatusUnsupported, "unsupported_response"},
		{"empty", "  \n\t\n", StatusMalformed, "empty_output"},
		{"valid_text", "CPU Usage: 18%", "", ""},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			status, message := classifyResponse(tc.raw)
			if status != tc.status || message != tc.message {
				t.Errorf("classifyResponse = %q/%q, want %q/%q", status, message, tc.status, tc.message)
			}
		})
	}
}
func TestParseIdentityUsesResponseEvidenceNotCommandLabels(t *testing.T) {
	cases := []struct {
		name         string
		command      string
		raw          string
		wantVendor   string
		wantModel    string
		wantSoftware string
	}{
		{"huawei_output_under_show_label", "show version", huaweiVersionOutput, "huawei", "CE6865E-48S8CQ", "8.220"},
		{"zte_output_under_display_label", "display version", zteVersionOutput, "zte", "ZXR10 5952D(V2)", "V3.07.03.03B8"},
		{"dptech_output_under_display_label", "display version", dptechVersionOutput, "dptech", "FW1000-TS-GC", "H10C7.1.35R11"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			input := Input{
				ObservedAt: syntheticObservedAt,
				Source:     "synthetic",
				Target:     "h3c-brand-label-198.51.100.99",
				Observed:   map[string]string{tc.command: tc.raw},
			}
			out := Parse(input)
			if out.Status != StatusAvailable {
				t.Fatalf("status = %q (%+v)", out.Status, out.Capabilities)
			}
			version := capabilityByName(t, out, FamilyVersion)
			if version.Status != StatusAvailable {
				t.Fatalf("version = %q/%q", version.Status, version.Message)
			}
			if len(version.Parts) != 1 || version.Parts[0].Command != tc.command || version.Parts[0].Status != StatusAvailable {
				t.Errorf("version parts = %+v, want actual observed command %q available", version.Parts, tc.command)
			}
			devices := objectsOfType(out, TypeDevice)
			if len(devices) != 1 {
				t.Fatalf("devices = %d", len(devices))
			}
			attrs := devices[0].Attributes
			if attrs["vendor"] != tc.wantVendor || attrs["model"] != tc.wantModel || attrs["software_version"] != tc.wantSoftware {
				t.Errorf("identity = %v/%v/%v, want %s/%s/%s", attrs["vendor"], attrs["model"], attrs["software_version"], tc.wantVendor, tc.wantModel, tc.wantSoftware)
			}
			encoded, _ := json.Marshal(out)
			if strings.Contains(strings.ToLower(string(encoded)), "h3c") {
				t.Errorf("input target label leaked or influenced identity: %s", encoded)
			}
			assertEnvelopeIsSafe(t, out, "synthetic", syntheticObservedAt)
		})
	}

	t.Run("wrong_dialect_command_label_is_not_consumed", func(t *testing.T) {
		fixture := huaweiFixture()
		snapshot := snapshotOf(fixture)
		delete(snapshot, "display interface brief")
		snapshot["show interface brief"] = huaweiInterfaceOutput
		input := testInput(fixture)
		input.Observed = snapshot
		out := Parse(input)
		if out.Status != StatusAvailable {
			t.Fatalf("status = %q", out.Status)
		}
		iface := capabilityByName(t, out, FamilyInterface)
		if iface.Status != StatusUnknown || iface.Message != "not_observed" {
			t.Errorf("interface = %q/%q, want unknown/not_observed", iface.Status, iface.Message)
		}
		for _, part := range iface.Parts {
			if part.Command == "show interface brief" {
				t.Errorf("huawei dialect must not consume show interface brief")
			}
			if part.Command != "display interface brief" || part.Status != StatusUnknown {
				t.Errorf("interface part = %+v", part)
			}
		}
		assertEnvelopeIsSafe(t, out, "synthetic", syntheticObservedAt)
	})
}
