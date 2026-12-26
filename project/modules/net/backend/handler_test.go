package backend

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

type captureRegistry struct {
	handlers map[string]capapi.Handler
}

func (c *captureRegistry) Register(id string, handler capapi.Handler) error {
	if c.handlers == nil {
		c.handlers = map[string]capapi.Handler{}
	}
	c.handlers[id] = handler
	return nil
}

type errorRegistry struct{ err error }

func (e errorRegistry) Register(string, capapi.Handler) error { return e.err }

type progressRecorder struct {
	percents []int
	messages []string
}

func (p *progressRecorder) report(percent int, message string) {
	p.percents = append(p.percents, percent)
	p.messages = append(p.messages, message)
}

func TestRegisterRegistersNetInventoryCapability(t *testing.T) {
	registry := &captureRegistry{}
	if err := Register(capapi.Deps{}, registry); err != nil {
		t.Fatalf("Register: %v", err)
	}
	handler, ok := registry.handlers[CapabilityInventory]
	if !ok || handler == nil {
		t.Fatalf("capability %q was not registered", CapabilityInventory)
	}
	if len(registry.handlers) != 1 {
		t.Errorf("registered capabilities = %d, want 1", len(registry.handlers))
	}
	if CapabilityInventory != "net.inventory" {
		t.Errorf("capability id = %q, want net.inventory", CapabilityInventory)
	}
	if err := Register(capapi.Deps{}, nil); err == nil {
		t.Errorf("nil registry must return an error")
	}
	boom := errors.New("duplicate registration")
	if err := Register(capapi.Deps{}, errorRegistry{err: boom}); !errors.Is(err, boom) {
		t.Errorf("registration error = %v, want %v", err, boom)
	}
}

func TestHandlerParsesSnapshotAndReportsProgress(t *testing.T) {
	fixture := huaweiFixture()
	input := testInput(fixture)
	raw, err := json.Marshal(input)
	if err != nil {
		t.Fatalf("marshal input: %v", err)
	}
	recorder := &progressRecorder{}
	result, err := NewHandler().Handle(context.Background(), capapi.Request{
		ExecutionID: "exec-synthetic-1",
		Input:       raw,
		Progress:    recorder.report,
	})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	output, ok := result.Output.(Output)
	if !ok {
		t.Fatalf("Output type = %T, want backend.Output", result.Output)
	}
	if !reflect.DeepEqual(output, Parse(input)) {
		t.Errorf("handler output differs from pure Parse output")
	}
	if len(result.Artifacts) != 0 {
		t.Errorf("artifacts = %v, want none", result.Artifacts)
	}
	if !strings.Contains(result.Summary, "status=available") || strings.Contains(result.Summary, "SYNTH") {
		t.Errorf("summary = %q", result.Summary)
	}
	encoded, err := json.Marshal(output)
	if err != nil {
		t.Fatalf("marshal output: %v", err)
	}
	for _, forbidden := range append(sensitiveCanaries(), "project-synthetic-0001", "cred-synthetic-0001") {
		if strings.Contains(string(encoded), forbidden) {
			t.Errorf("handler output leaks input/raw value %q", forbidden)
		}
	}
	if len(recorder.percents) < 3 {
		t.Fatalf("progress reports = %v, want start/key/end", recorder.percents)
	}
	if recorder.percents[0] != 0 || recorder.percents[len(recorder.percents)-1] != 100 {
		t.Errorf("progress endpoints = %v", recorder.percents)
	}
	for index := 1; index < len(recorder.percents); index++ {
		if recorder.percents[index] <= recorder.percents[index-1] {
			t.Errorf("progress is not increasing: %v", recorder.percents)
		}
	}
}

func TestHandlerDegradesMalformedAndInlineCredentialInputs(t *testing.T) {
	cases := []struct {
		name        string
		raw         string
		wantStatus  string
		wantMessage string
	}{
		{"empty_input", "", StatusMalformed, "malformed_input"},
		{"json_null", "null", StatusMalformed, "malformed_input"},
		{"invalid_json", "{not-json", StatusMalformed, "malformed_input"},
		{"json_array", "[]", StatusMalformed, "malformed_input"},
		{"observed_not_object", `{"observed":["display version"]}`, StatusMalformed, "malformed_observed"},
		{"observed_non_string_value", `{"observed":{"display version":123}}`, StatusMalformed, "malformed_observed"},
		{"observed_at_wrong_type", `{"observed_at":123,"observed":{}}`, StatusMalformed, "malformed_input"},
		{"inline_password", `{"project_id":"p1","password":"SYNTH-PASSWORD-NOT-REAL","observed":{}}`, StatusForbidden, "inline_credential_rejected"},
		{"inline_api_token", `{"api_token":"SYNTH-TOKEN-NOT-REAL"}`, StatusForbidden, "inline_credential_rejected"},
		{"inline_client_secret", `{"client_secret":"SYNTH-TOKEN-NOT-REAL"}`, StatusForbidden, "inline_credential_rejected"},
		{"inline_private_key", `{"private_key":"SYNTH-TOKEN-NOT-REAL"}`, StatusForbidden, "inline_credential_rejected"},
		{"nested_credentials_object", `{"credentials":{"password":"SYNTH-PASSWORD-NOT-REAL"}}`, StatusForbidden, "inline_credential_rejected"},
		{"trailing_garbage", `{"observed":{}} trailing`, StatusMalformed, "malformed_input"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewHandler().Handle(context.Background(), capapi.Request{Input: []byte(tc.raw)})
			if err != nil {
				t.Fatalf("Handle must degrade explicitly instead of failing: %v", err)
			}
			output, ok := result.Output.(Output)
			if !ok {
				t.Fatalf("Output type = %T, want backend.Output", result.Output)
			}
			if output.Status != tc.wantStatus {
				t.Errorf("status = %q, want %q", output.Status, tc.wantStatus)
			}
			if output.Objects == nil || output.Relations == nil || output.Evidence == nil || output.Capabilities == nil {
				t.Errorf("degraded output slices must be non-nil")
			}
			if len(output.Objects) != 0 || len(output.Relations) != 0 || len(output.Evidence) != 0 {
				t.Errorf("degraded output must be empty")
			}
			if len(output.Capabilities) != len(QueryFamilies()) {
				t.Fatalf("capabilities = %d, want %d", len(output.Capabilities), len(QueryFamilies()))
			}
			for index, capability := range output.Capabilities {
				if capability.Name != QueryFamilies()[index] || capability.Status != tc.wantStatus || capability.Message != tc.wantMessage {
					t.Errorf("capability[%d] = %+v", index, capability)
				}
			}
			if _, err := time.Parse(time.RFC3339, output.ObservedAt); err != nil {
				t.Errorf("observed_at %q is not RFC3339: %v", output.ObservedAt, err)
			}
			encoded, _ := json.Marshal(output)
			for _, canary := range sensitiveCanaries() {
				if strings.Contains(string(encoded), canary) {
					t.Errorf("degraded output leaks %q", canary)
				}
			}
			if !strings.Contains(string(encoded), `"objects":[]`) || !strings.Contains(string(encoded), `"evidence":[]`) {
				t.Errorf("degraded output must encode empty arrays, got %s", encoded)
			}
			if result.Summary != "net inventory status="+tc.wantStatus {
				t.Errorf("summary = %q", result.Summary)
			}
		})
	}
}

func TestHandlerIdentityIgnoresInputLabels(t *testing.T) {
	fixture := zteFixture()
	raw, err := json.Marshal(map[string]any{
		"project_id":       "project-synthetic-0002",
		"credential_id":    "cred-synthetic-0002",
		"target":           "huawei-brand-documentation-198.51.100.99",
		"vendor":           "huawei",
		"vendor_label":     "huawei",
		"documented_brand": "huawei",
		"observed_at":      syntheticObservedAt,
		"source":           "synthetic",
		"observed":         fixture.observed,
	})
	if err != nil {
		t.Fatalf("marshal input: %v", err)
	}
	result, err := NewHandler().Handle(context.Background(), capapi.Request{Input: raw})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	output, ok := result.Output.(Output)
	if !ok {
		t.Fatalf("Output type = %T", result.Output)
	}
	if output.Status != StatusAvailable {
		t.Fatalf("status = %q (%+v)", output.Status, output.Capabilities)
	}
	devices := objectsOfType(output, TypeDevice)
	if len(devices) != 1 {
		t.Fatalf("devices = %d", len(devices))
	}
	attrs := devices[0].Attributes
	if attrs["vendor"] != "zte" || attrs["model"] != fixture.wantModel || attrs["software_version"] != fixture.wantSoftware {
		t.Errorf("identity = %+v, want ZTE evidence despite huawei labels", attrs)
	}
	encoded, _ := json.Marshal(output)
	lower := strings.ToLower(string(encoded))
	for _, forbidden := range []string{"huawei", syntheticTarget, "project-synthetic-0002", "cred-synthetic-0002"} {
		if strings.Contains(lower, strings.ToLower(forbidden)) {
			t.Errorf("output leaks input label %q", forbidden)
		}
	}
}

func TestHandlerDefaultsObservedAtAtExecutionBoundary(t *testing.T) {
	fixture := dptechFixture()
	input := testInput(fixture)
	input.ObservedAt = ""
	input.Target = ""
	raw, err := json.Marshal(input)
	if err != nil {
		t.Fatalf("marshal input: %v", err)
	}
	before := time.Now().UTC().Add(-2 * time.Second)
	result, err := NewHandler().Handle(context.Background(), capapi.Request{Input: raw})
	after := time.Now().UTC().Add(2 * time.Second)
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	output := result.Output.(Output)
	if output.Status != StatusAvailable {
		t.Fatalf("status = %q", output.Status)
	}
	stamp, err := time.Parse(time.RFC3339, output.ObservedAt)
	if err != nil {
		t.Fatalf("observed_at %q: %v", output.ObservedAt, err)
	}
	if stamp.Before(before) || stamp.After(after) {
		t.Errorf("observed_at %v outside boundary window [%v, %v]", stamp, before, after)
	}
	for _, item := range output.Evidence {
		if item.ObservedAt != output.ObservedAt {
			t.Errorf("evidence observed_at = %q, want %q", item.ObservedAt, output.ObservedAt)
		}
	}
	assertNoSensitiveLeak(t, output)
}
