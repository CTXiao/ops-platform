package backend

import (
	"encoding/json"
	"sort"
	"strings"
	"time"
)

var validReasons = map[string]bool{
	"":                         true,
	"timeout":                  true,
	"permission_denied":        true,
	"not_supported":            true,
	"unreachable":              true,
	"not_observed":             true,
	"malformed_payload":        true,
	"missing_fields":           true,
	"partial_payload":          true,
	"source_mismatch":          true,
	"invalid_status":           true,
	"payload_too_large":        true,
	"runner_error":             true,
	"live_adapter_not_sampled": true,
	"limit_exceeded":           true,
	"unknown":                  true,
}

func canonicalReason(reason string) string {
	value := strings.ToLower(strings.TrimSpace(reason))
	if validReasons[value] {
		return value
	}
	if value == "" {
		return ""
	}
	return "unknown"
}

// canonicalObservationStatus maps runner/observation outcomes onto the rule
// vocabulary. timeout is explicit as unavailable with reason timeout.
func canonicalObservationStatus(raw string) (status string, reason string) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "ok", "success", "succeeded":
		return StatusOK, ""
	case "partial":
		return StatusPartial, ""
	case "forbidden", "permission_denied", "denied", "unauthorized":
		return StatusForbidden, "permission_denied"
	case "unsupported", "not_supported":
		return StatusUnsupported, "not_supported"
	case "unavailable", "unreachable":
		return StatusUnavailable, "unreachable"
	case "timeout", "timed_out", "deadline_exceeded":
		return StatusUnavailable, "timeout"
	case "unknown":
		return StatusUnknown, ""
	default:
		return StatusUnknown, "invalid_status"
	}
}

func aggregateStatus(statuses []string) string {
	if len(statuses) == 0 {
		return StatusUnknown
	}
	allOK := true
	observed := false
	allSame := true
	for index, status := range statuses {
		if status != StatusOK {
			allOK = false
		}
		if status == StatusOK || status == StatusPartial {
			observed = true
		}
		if index > 0 && status != statuses[0] {
			allSame = false
		}
	}
	if allOK {
		return StatusOK
	}
	if observed {
		return StatusPartial
	}
	if allSame {
		return statuses[0]
	}
	return StatusUnknown
}

func formatTime(value time.Time) string {
	return value.UTC().Format(time.RFC3339Nano)
}

func normalizeObservedAt(raw string, fallback time.Time) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return formatTime(fallback)
	}
	parsed, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return formatTime(fallback)
	}
	return formatTime(parsed)
}

// safeVersionToken bounds versions to benign printable tokens; anything else
// becomes explicit unknown.
func safeVersionToken(raw string) (string, bool) {
	value := strings.TrimSpace(raw)
	if value == "" || len(value) > 32 {
		return "unknown", false
	}
	for _, char := range value {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') || strings.ContainsRune("._+-", char) {
			continue
		}
		return "unknown", false
	}
	return value, true
}

func normalizeProductName(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case ProductDPVS:
		return ProductDPVS
	case ProductESLB:
		return ProductESLB
	default:
		return ""
	}
}

// productMatches fails closed when a snapshot declares a different product
// than the read-only query source. Empty product metadata is not guessed from ports.
func productMatches(declared, expected string) bool {
	declared = strings.TrimSpace(declared)
	if declared == "" {
		return true
	}
	return normalizeProductName(declared) == expected
}

func normalizeCapabilities(values []string) ([]string, bool) {
	if values == nil {
		return []string{}, false
	}
	seen := map[string]bool{}
	allValid := true
	for _, raw := range values {
		value := strings.ToLower(strings.TrimSpace(raw))
		if value == "" || len(value) > 64 {
			allValid = false
			continue
		}
		valid := true
		for _, char := range value {
			if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || strings.ContainsRune("._-", char) {
				continue
			}
			valid = false
			break
		}
		if !valid {
			allValid = false
			continue
		}
		seen[value] = true
	}
	out := make([]string, 0, len(seen))
	for value := range seen {
		out = append(out, value)
	}
	sort.Strings(out)
	return out, allValid
}

func normalizeInstanceState(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "running", "active", "up", "ok", "online", "healthy":
		return "running"
	case "degraded":
		return "degraded"
	case "stopped", "inactive", "down", "offline":
		return "stopped"
	default:
		return "unknown"
	}
}

func normalizeAddressFamily(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "ipv4", "inet", "4", "v4":
		return "ipv4"
	case "ipv6", "inet6", "6", "v6":
		return "ipv6"
	default:
		return "unknown"
	}
}

func normalizeProtocol(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "tcp":
		return "tcp"
	case "udp":
		return "udp"
	case "sctp":
		return "sctp"
	case "any":
		return "any"
	default:
		return "unknown"
	}
}

func normalizeVirtualServiceState(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "up", "online", "active", "running", "ok", "enabled":
		return "up"
	case "down", "offline", "inactive", "stopped", "failed", "disabled":
		return "down"
	default:
		return "unknown"
	}
}

func normalizeHealth(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "healthy", "ok", "up", "pass", "passed", "passing":
		return "healthy"
	case "unhealthy", "failed", "fail", "down", "error", "offline":
		return "unhealthy"
	default:
		return "unknown"
	}
}

func normalizeCheckResult(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "pass", "passed", "ok", "success", "healthy", "up":
		return "pass"
	case "fail", "failed", "error", "down", "unhealthy", "timeout":
		return "fail"
	default:
		return "unknown"
	}
}

func normalizeAdminState(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "enabled", "active", "up", "on":
		return "enabled"
	case "disabled", "inactive", "down", "off":
		return "disabled"
	default:
		return "unknown"
	}
}

func normalizeMonitorType(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "http":
		return "http"
	case "https":
		return "https"
	case "tcp":
		return "tcp"
	case "udp":
		return "udp"
	case "icmp":
		return "icmp"
	case "sctp":
		return "sctp"
	case "tls":
		return "tls"
	default:
		return "unknown"
	}
}

func normalizeScheduler(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "rr":
		return "rr"
	case "wrr":
		return "wrr"
	case "lc":
		return "lc"
	case "wlc":
		return "wlc"
	case "sh":
		return "sh"
	case "dh":
		return "dh"
	case "sed":
		return "sed"
	case "nq":
		return "nq"
	case "lblc":
		return "lblc"
	case "lblcr":
		return "lblcr"
	case "fo":
		return "fo"
	case "ovf":
		return "ovf"
	case "mh":
		return "mh"
	default:
		return "unknown"
	}
}

func cleanPort(value *int) (*int, bool) {
	if value == nil || *value < 1 || *value > 65535 {
		return nil, false
	}
	return intPtr(*value), true
}

func cleanWeight(value *int) (*int, bool) {
	if value == nil || *value < 0 || *value > 65535 {
		return nil, false
	}
	return intPtr(*value), true
}

func cleanNonNegative(value *int) (*int, bool) {
	if value == nil || *value < 0 {
		return nil, false
	}
	return intPtr(*value), true
}

func decodePayload(payload []byte, target any) bool {
	if len(payload) == 0 {
		return false
	}
	return json.Unmarshal(payload, target) == nil
}
