package backend

import (
	"encoding/json"
	"sort"
	"strings"
	"time"
	"unicode"
)

// validReasons bounds reason codes to a fixed vocabulary so raw runner or
// snapshot text can never flow into output through a reason field.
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

// aggregateStatus folds per-query outcomes into one explicit overall status.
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

// safeVersion keeps only a bounded, benign version/release token. Anything
// else becomes explicit unknown.
func safeVersion(raw string) (string, bool) {
	value := strings.TrimSpace(raw)
	if value == "" || len(value) > 64 {
		return "unknown", false
	}
	for _, char := range value {
		if unicode.IsLetter(char) || unicode.IsDigit(char) || strings.ContainsRune("._+- ", char) {
			continue
		}
		return "unknown", false
	}
	return value, true
}

func normalizeQuorum(raw json.RawMessage) string {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return "unknown"
	}
	var boolean bool
	if err := json.Unmarshal(raw, &boolean); err == nil {
		if boolean {
			return "quorate"
		}
		return "not_quorate"
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		trimmed = text
	}
	switch strings.ToLower(strings.TrimSpace(trimmed)) {
	case "true", "yes", "y", "1", "quorate", "ok", "healthy":
		return "quorate"
	case "false", "no", "n", "0", "lost", "not_quorate", "not-quorate", "no_quorum", "degraded":
		return "not_quorate"
	default:
		return "unknown"
	}
}

func normalizePeerState(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "connected", "online", "up", "ok":
		return "connected"
	case "disconnected", "offline", "down", "failed", "lost":
		return "disconnected"
	default:
		return "unknown"
	}
}

func normalizeVolumeType(raw string) string {
	value := strings.ToLower(strings.TrimSpace(raw))
	value = strings.NewReplacer("_", "-", " ", "-").Replace(value)
	switch value {
	case "distribute", "distributed":
		return "distribute"
	case "replicate", "replicated", "replica":
		return "replicate"
	case "distribute-replicate", "distributed-replicate", "distributed-replicated":
		return "distribute-replicate"
	case "disperse", "dispersed":
		return "disperse"
	case "distribute-disperse", "distributed-disperse", "distributed-dispersed":
		return "distribute-disperse"
	case "stripe", "striped":
		return "stripe"
	case "distribute-stripe", "distributed-stripe":
		return "distribute-stripe"
	default:
		return "unknown"
	}
}

func volumeNeedsReplica(volumeType string) bool {
	return volumeType == "replicate" || volumeType == "distribute-replicate"
}

func volumeNeedsDisperse(volumeType string) bool {
	return volumeType == "disperse" || volumeType == "distribute-disperse"
}

func normalizeVolumeState(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "started", "start", "online", "up", "ok", "running":
		return "started"
	case "stopped", "stop", "offline", "down":
		return "stopped"
	default:
		return "unknown"
	}
}

func normalizeBrickState(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "up", "online", "started", "ok", "connected", "running":
		return "up"
	case "down", "offline", "failed", "stopped", "disconnected":
		return "down"
	default:
		return "unknown"
	}
}

func normalizeNFSProtocols(values []string, single string) ([]string, bool) {
	if len(values) == 0 && strings.TrimSpace(single) != "" {
		values = []string{single}
	}
	if len(values) == 0 {
		return []string{"unknown"}, false
	}
	seen := map[string]bool{}
	allValid := true
	for _, raw := range values {
		var protocol string
		switch strings.ToLower(strings.TrimSpace(raw)) {
		case "nfsv3", "nfs3", "v3", "3":
			protocol = "nfsv3"
		case "nfsv4", "nfs4", "v4", "4":
			protocol = "nfsv4"
		case "nfsv4.1", "nfs41", "v4.1", "4.1":
			protocol = "nfsv4.1"
		case "nfsv4.2", "nfs42", "v4.2", "4.2":
			protocol = "nfsv4.2"
		case "nfs":
			protocol = "nfs"
		default:
			allValid = false
			continue
		}
		seen[protocol] = true
	}
	if len(seen) == 0 {
		return []string{"unknown"}, false
	}
	out := make([]string, 0, len(seen))
	for protocol := range seen {
		out = append(out, protocol)
	}
	sort.Strings(out)
	return out, allValid
}

func normalizeAccessMode(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "ro", "read-only", "read_only", "readonly":
		return "read_only"
	case "rw", "read-write", "read_write", "readwrite":
		return "read_write"
	case "mixed", "both":
		return "mixed"
	default:
		return "unknown"
	}
}

// accessModeFromRules summarizes access rules without retaining their text.
func accessModeFromRules(rules []string) string {
	hasRead, hasWrite := false, false
	for _, rule := range rules {
		value := strings.ToLower(strings.TrimSpace(rule))
		write := strings.Contains(value, "(rw)") || strings.Contains(value, "(read_write)") || strings.HasSuffix(value, " rw")
		read := strings.Contains(value, "(ro)") || strings.Contains(value, "(read_only)") || strings.HasSuffix(value, " ro")
		if write {
			hasWrite = true
		} else if read {
			hasRead = true
		}
	}
	switch {
	case hasRead && hasWrite:
		return "mixed"
	case hasWrite:
		return "read_write"
	case hasRead:
		return "read_only"
	default:
		return "unknown"
	}
}

func normalizeShareKind(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "filesystem", "fs", "disk":
		return "filesystem"
	case "print", "printer", "printers":
		return "print"
	case "ipc":
		return "ipc"
	default:
		return "unknown"
	}
}

func normalizeSambaProtocol(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "smb", "cifs", "smb2", "smb3", "smbv2", "smbv3":
		return "smb"
	default:
		return "unknown"
	}
}

func normalizeCTDBRole(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "leader", "master", "primary":
		return "leader"
	case "candidate":
		return "candidate"
	case "follower", "member", "backup", "secondary":
		return "follower"
	default:
		return "unknown"
	}
}

func normalizeCTDBState(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "ok", "healthy", "up", "connected", "active", "running":
		return "ok"
	case "unhealthy", "disconnected", "banned", "failed", "down", "stopped", "offline", "error":
		return "unhealthy"
	default:
		return "unknown"
	}
}

func normalizedShareState(enabled *bool) string {
	if enabled != nil && !*enabled {
		return "disabled"
	}
	return "present"
}
