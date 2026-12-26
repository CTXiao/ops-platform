package backend

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var reChassisLine = regexp.MustCompile(`(?i)^(?:chassis|shelf|frame|subrack)\s*(?:id)?\s*[:：]?\s*([A-Za-z0-9][A-Za-z0-9._\-/]{0,31})\b(.*)$`)

func containsFold(fields []string, needle string) bool {
	for _, field := range fields {
		if strings.EqualFold(strings.Trim(field, ",;:()[]"), needle) {
			return true
		}
	}
	return false
}

func normalizeChassisKey(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if isAllDigits(trimmed) && len(trimmed) <= 6 {
		return trimmed
	}
	return "ref-" + shortHash("net-chassis", strings.ToLower(trimmed), 10)
}

// parseDeviceOutput extracts chassis/shelf/frame evidence from device output.
// Rows without chassis evidence are left to the board parser.
func parseDeviceOutput(raw, deviceID string, graph *parsedGraph) bool {
	found := false
	for _, line := range splitLines(raw) {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || isSeparator(trimmed) {
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) == 0 {
			continue
		}
		first := strings.ToLower(strings.Trim(fields[0], ":"))
		if first == "slot" || first == "module" || first == "board" || first == "type" || first == "interface" || first == "system" || first == "device" {
			continue
		}
		if isAllDigits(fields[0]) && len(fields) >= 2 {
			if containsFold(fields, "chassis") || containsFold(fields, "shelf") || containsFold(fields, "frame") || containsFold(fields, "subrack") {
				key := normalizeChassisKey(fields[0])
				status := statusFromTokens(fields[1:])
				id := "net_chassis:" + deviceID + ":" + key
				graph.addObject(Object{
					ID:         id,
					Type:       TypeChassis,
					Name:       "chassis-" + key,
					Attributes: map[string]any{"chassis": key, "status": status},
				})
				graph.addRelation(deviceID, id, SemanticsContains)
				found = true
			}
			continue
		}
		match := reChassisLine.FindStringSubmatch(trimmed)
		if match == nil {
			continue
		}
		status := statusFromTokens(strings.Fields(match[2]))
		if status == StatusUnknown {
			continue
		}
		key := normalizeChassisKey(match[1])
		id := "net_chassis:" + deviceID + ":" + key
		graph.addObject(Object{
			ID:         id,
			Type:       TypeChassis,
			Name:       "chassis-" + key,
			Attributes: map[string]any{"chassis": key, "status": status},
		})
		graph.addRelation(deviceID, id, SemanticsContains)
		found = true
	}
	return found
}

// boardTypeAliases is the complete closed vocabulary for board_type. Only the
// canonical values on the right-hand side are ever emitted; raw tokens from a
// board row (model names, serials, MAC/IP values or arbitrary free text) are
// never copied into output.
var boardTypeAliases = map[string]string{
	"mpu": "mpu", "lpu": "lpu", "sfu": "sfu", "sfm": "sfm",
	"sup": "supervisor", "supervisor": "supervisor",
	"main": "main_board", "mainboard": "main_board",
	"line": "line_card", "linecard": "line_card",
	"interface": "interface_card", "interfacecard": "interface_card",
	"service": "service_card", "servicecard": "service_card",
	"switch": "switch_fabric", "fabric": "switch_fabric",
	"power": "power", "pwr": "power", "psu": "power",
	"fan": "fan", "control": "control",
	"mgmt": "management", "management": "management",
}

var boardTypeGenericWords = map[string]bool{
	"board": true, "card": true, "module": true, "unit": true, "subcard": true, "sub": true,
}

func boardTypeWords(token string) []string {
	words := make([]string, 0, 2)
	current := make([]byte, 0, len(token))
	flush := func() {
		if len(current) > 0 {
			words = append(words, string(current))
			current = current[:0]
		}
	}
	for _, r := range strings.ToLower(token) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			current = append(current, byte(r))
			continue
		}
		flush()
	}
	flush()
	return words
}

// boardTypeFromTokens maps a board row to a canonical board_type. Every word
// outside boardTypeAliases/boardTypeGenericWords is dropped, so SN/MAC/IP
// values and free-form column text can never be emitted verbatim.
func boardTypeFromTokens(tokens []string) string {
	seen := map[string]bool{}
	types := make([]string, 0, 2)
	for _, token := range tokens {
		for _, word := range boardTypeWords(token) {
			if boardTypeGenericWords[word] {
				continue
			}
			canonical, ok := boardTypeAliases[word]
			if !ok || seen[canonical] {
				continue
			}
			seen[canonical] = true
			types = append(types, canonical)
		}
	}
	if len(types) == 0 {
		return "unknown"
	}
	return strings.Join(types, "+")
}

// parseBoardOutput extracts slot/board rows. board_type is limited to the
// closed canonical vocabulary above; serial/MAC/IP-like columns and arbitrary
// board model text are dropped instead of being echoed.
func parseBoardOutput(raw, deviceID string, graph *parsedGraph) bool {
	found := false
	counts := map[int]int{}
	for _, line := range splitLines(raw) {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || isSeparator(trimmed) {
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) < 2 || !isAllDigits(fields[0]) {
			continue
		}
		if containsFold(fields, "chassis") || containsFold(fields, "shelf") || containsFold(fields, "frame") || containsFold(fields, "subrack") {
			continue
		}
		slot, err := strconv.Atoi(fields[0])
		if err != nil || slot < 0 || slot > 4096 {
			continue
		}
		status := statusFromTokens(fields[1:])
		role := ""
		typeTokens := make([]string, 0, 4)
		for _, token := range fields[1:] {
			lower := strings.ToLower(strings.Trim(token, ",;:()[]"))
			if lower == "" || lower == "-" || lower == "--" || isAllDigits(lower) {
				continue
			}
			if _, ok := presenceStatus[lower]; ok {
				continue
			}
			switch lower {
			case "master", "standby", "slave", "active", "backup":
				role = lower
				continue
			}
			typeTokens = append(typeTokens, token)
		}
		boardType := boardTypeFromTokens(typeTokens)
		key := fmt.Sprintf("slot-%d", slot)
		if counts[slot] > 0 {
			key = fmt.Sprintf("slot-%d-%d", slot, counts[slot]+1)
		}
		counts[slot]++
		id := "net_board:" + deviceID + ":" + key
		attributes := map[string]any{"slot": slot, "board_type": boardType, "status": status}
		if role != "" {
			attributes["role"] = role
		}
		graph.addObject(Object{ID: id, Type: TypeBoard, Name: key, Attributes: attributes})
		graph.addRelation(deviceID, id, SemanticsOwns)
		found = true
	}
	return found
}
