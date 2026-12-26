package backend

import (
	"testing"
)

func TestParseIdentityDoesNotGuessFamilyOrRoleFromFreeText(t *testing.T) {
	huaweiTextOnly := `Huawei Versatile Routing Platform Software
VRP (R) software, Version 8.220 (CE6865E V200R005C10SPC800)
Copyright (C) 2012-2026 Huawei Router Firewall Switch Security Co., Ltd.
HUAWEI CE6865E-48S8CQ Router Firewall Switch uptime is 3 weeks
`
	huaweiExplicit := `Huawei Versatile Routing Platform Software
VRP (R) software, Version 8.220 (CE6865E V200R005C10SPC800)
Product Family: CloudEngine
Device Role: switch
HUAWEI CE6865E-48S8CQ Router Firewall Switch uptime is 3 weeks
`
	huaweiUnknownExplicitRole := `Huawei Versatile Routing Platform Software
VRP (R) software, Version 8.220 (CE6865E V200R005C10SPC800)
Device Role: quantum
HUAWEI CE6865E-48S8CQ Firewall Router Switch uptime is 3 weeks
`
	cases := []struct {
		name       string
		command    string
		raw        string
		wantVendor string
		wantModel  string
		wantFamily string
		wantRole   string
	}{
		{
			name: "huawei_model_prefix_and_role_words_not_guessed", command: "display version", raw: huaweiTextOnly,
			wantVendor: "huawei", wantModel: "CE6865E-48S8CQ", wantFamily: "unknown", wantRole: "unknown",
		},
		{
			name: "huawei_explicit_family_and_role_used", command: "display version", raw: huaweiExplicit,
			wantVendor: "huawei", wantModel: "CE6865E-48S8CQ", wantFamily: "CloudEngine", wantRole: "switch",
		},
		{
			name: "explicit_unrecognized_role_stays_unknown", command: "display version", raw: huaweiUnknownExplicitRole,
			wantVendor: "huawei", wantModel: "CE6865E-48S8CQ", wantFamily: "unknown", wantRole: "unknown",
		},
		{
			name: "h3c_keyword_text_not_guessed", command: "display version", raw: h3cVersionOutput,
			wantVendor: "h3c", wantModel: "S6850-56HF-G", wantFamily: "unknown", wantRole: "unknown",
		},
		{
			name: "zte_keyword_text_not_guessed", command: "show version", raw: zteVersionOutput,
			wantVendor: "zte", wantModel: "ZXR10 5952D(V2)", wantFamily: "unknown", wantRole: "unknown",
		},
		{
			name: "ruijie_explicit_role_but_missing_family", command: "show version", raw: ruijieVersionOutput,
			wantVendor: "ruijie", wantModel: "N18010-X", wantFamily: "unknown", wantRole: "switch",
		},
		{
			name: "dptech_explicit_fields_used", command: "show version", raw: dptechVersionOutput,
			wantVendor: "dptech", wantModel: "FW1000-TS-GC", wantFamily: "FW1000", wantRole: "firewall",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			input := Input{
				ObservedAt: syntheticObservedAt,
				Source:     "synthetic",
				Observed:   map[string]string{tc.command: tc.raw},
			}
			out := Parse(input)
			if out.Status != StatusAvailable {
				t.Fatalf("status = %q (%+v)", out.Status, out.Capabilities)
			}
			devices := objectsOfType(out, TypeDevice)
			if len(devices) != 1 {
				t.Fatalf("devices = %d, want 1", len(devices))
			}
			attrs := devices[0].Attributes
			if attrs["vendor"] != tc.wantVendor || attrs["model"] != tc.wantModel ||
				attrs["product_family"] != tc.wantFamily || attrs["role"] != tc.wantRole {
				t.Errorf("identity = vendor:%v model:%v family:%v role:%v, want %s/%s/%s/%s",
					attrs["vendor"], attrs["model"], attrs["product_family"], attrs["role"],
					tc.wantVendor, tc.wantModel, tc.wantFamily, tc.wantRole)
			}
			if attrs["software_version"] == "unknown" || attrs["software_version"] == "" {
				t.Errorf("software_version = %v, want explicit parsed version", attrs["software_version"])
			}
			assertEnvelopeIsSafe(t, out, "synthetic", syntheticObservedAt)
		})
	}
}
