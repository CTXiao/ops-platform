package backend

import (
	"encoding/json"
	"strings"
)

// NacosStateView is the public read-only state metadata extracted from
// GET /nacos/v1/console/server/state. All other fields are ignored.
type NacosStateView struct {
	Version     string
	StartupMode string
	AuthEnabled *bool
	Missing     []string
}

// ParseNacosState parses only version, startup_mode and auth_enabled. Unknown
// fields are never copied into the result or evidence.
func ParseNacosState(body []byte) (NacosStateView, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil || raw == nil {
		return NacosStateView{}, errMalformed
	}
	view := NacosStateView{}
	if value, ok := raw["version"]; ok {
		var text string
		if err := json.Unmarshal(value, &text); err == nil {
			view.Version = sanitizeOneLine(text, 40)
		}
	}
	if view.Version == "" {
		view.Missing = append(view.Missing, "version")
	}
	if value, ok := raw["startup_mode"]; ok {
		var text string
		if err := json.Unmarshal(value, &text); err == nil {
			view.StartupMode = sanitizeOneLine(text, 32)
		}
	}
	if view.StartupMode == "" {
		view.Missing = append(view.Missing, "startup_mode")
	}
	if value, ok := raw["auth_enabled"]; ok {
		var flag bool
		if err := json.Unmarshal(value, &flag); err == nil {
			view.AuthEnabled = &flag
		}
	}
	if view.AuthEnabled == nil {
		view.Missing = append(view.Missing, "auth_enabled")
	}
	return view, nil
}

func parseNacosStateForProbe(body []byte) (map[string]any, []string, bool) {
	view, err := ParseNacosState(body)
	if err != nil {
		return map[string]any{"product": "nacos", "malformed": true}, []string{}, true
	}
	out := map[string]any{"product": "nacos"}
	if view.Version != "" {
		out["version"] = view.Version
	}
	if view.StartupMode != "" {
		out["startup_mode"] = view.StartupMode
	}
	if view.AuthEnabled != nil {
		out["auth_enabled"] = *view.AuthEnabled
	}
	if len(view.Missing) > 0 {
		out["missing_fields"] = append([]string(nil), view.Missing...)
	}
	return out, view.Missing, false
}

// NacosStatePath is the only path this module is allowed to request.
const NacosStatePath = "/nacos/v1/console/server/state"

func isNacosStatePath(path string) bool {
	return strings.TrimSpace(path) == NacosStatePath
}
