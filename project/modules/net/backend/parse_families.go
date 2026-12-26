package backend

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

func splitLines(raw string) []string {
	lines := strings.Split(raw, "\n")
	for index := range lines {
		lines[index] = strings.TrimSuffix(lines[index], "\r")
	}
	return lines
}

func isSeparator(line string) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return false
	}
	for _, r := range trimmed {
		if r != '-' && r != '=' && r != '_' && r != '+' && r != '*' && r != ' ' {
			return false
		}
	}
	return true
}

func isAllDigits(text string) bool {
	if text == "" {
		return false
	}
	for _, r := range text {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func sanitizeLabel(text string) string {
	var b strings.Builder
	lastSpace := false
	for _, r := range strings.TrimSpace(text) {
		allowed := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') ||
			r == ' ' || r == '-' || r == '_' || r == '/' || r == '(' || r == ')' || r == '.' || r == '+'
		if !allowed {
			continue
		}
		if r == ' ' {
			if lastSpace || b.Len() == 0 {
				continue
			}
			lastSpace = true
			b.WriteRune(r)
			continue
		}
		lastSpace = false
		b.WriteRune(r)
	}
	result := strings.TrimSpace(b.String())
	if len(result) > 64 {
		result = strings.TrimSpace(result[:64])
	}
	return result
}

var presenceStatus = map[string]string{
	"present": "present", "online": "present", "ok": "present", "normal": "present",
	"poweron": "present", "registered": "present", "up": "present", "selected": "present",
	"abnormal": "abnormal", "faulty": "abnormal", "fail": "abnormal", "failed": "abnormal",
	"error": "abnormal", "critical": "abnormal",
	"absent": "absent", "offline": "absent", "notpresent": "absent", "empty": "absent",
	"unregistered": "absent", "poweroff": "absent", "missing": "absent",
}

func statusFromTokens(tokens []string) string {
	presence := ""
	for _, token := range tokens {
		lower := strings.ToLower(strings.Trim(token, ",;:()[]"))
		if lower == "" || lower == "-" || lower == "--" {
			continue
		}
		switch value := presenceStatus[lower]; value {
		case "abnormal":
			return "abnormal"
		case "present":
			if presence == "" {
				presence = "present"
			}
		case "absent":
			if presence == "" {
				presence = "absent"
			}
		}
	}
	if presence == "" {
		return StatusUnknown
	}
	return presence
}

func normalizeLinkStatus(token string) string {
	lower := strings.ToLower(strings.Trim(token, ",;:()[]"))
	lower = strings.TrimPrefix(lower, "*")
	switch lower {
	case "up", "up(s)", "selected":
		return "up"
	case "down", "down(s)", "unselect", "unselected", "dormant", "lowerlayerdown", "notpresent", "inactive":
		return "down"
	}
	return ""
}

func validInterfaceName(name string) bool {
	if name == "" || len(name) > 48 {
		return false
	}
	first := name[0]
	if !((first >= 'a' && first <= 'z') || (first >= 'A' && first <= 'Z') || (first >= '0' && first <= '9')) {
		return false
	}
	hasDigit := first >= '0' && first <= '9'
	hasLetter := (first >= 'a' && first <= 'z') || (first >= 'A' && first <= 'Z')
	for index := 1; index < len(name); index++ {
		ch := name[index]
		switch {
		case ch >= '0' && ch <= '9':
			hasDigit = true
		case (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z'):
			hasLetter = true
		case ch == '/' || ch == '_' || ch == '.' || ch == ':' || ch == '-':
		default:
			return false
		}
	}
	return hasDigit && hasLetter
}

func normalizeNameNoSpaces(raw string) string {
	return strings.Join(strings.Fields(raw), "")
}

func extractInterfaceName(fields []string) (string, []string, bool) {
	if len(fields) == 0 {
		return "", nil, false
	}
	first := fields[0]
	allAlpha := true
	for _, r := range first {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')) {
			allAlpha = false
			break
		}
	}
	if allAlpha && len(fields) >= 2 && strings.ContainsAny(fields[1], "0123456789") && !strings.HasPrefix(fields[1], "(") {
		joined := first + fields[1]
		if validInterfaceName(joined) {
			return joined, fields[2:], true
		}
	}
	if validInterfaceName(first) {
		return first, fields[1:], true
	}
	return "", nil, false
}

func collectLinkStatuses(tokens []string) []string {
	statuses := make([]string, 0, 2)
	for _, token := range tokens {
		if status := normalizeLinkStatus(token); status != "" {
			statuses = append(statuses, status)
		}
	}
	return statuses
}

// lldp layouts differ per vendor dialect. Only the local port name is emitted
// raw; the neighbor identity is reduced to an irreversible digest reference.
func parseLLDPOutput(vendor, raw, deviceID string, graph *parsedGraph) bool {
	found := false
	seen := map[string]bool{}
	for _, line := range splitLines(raw) {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || isSeparator(trimmed) {
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) < 3 {
			continue
		}
		var localRaw, neighborRaw string
		switch vendor {
		case "huawei":
			if len(fields) < 4 {
				continue
			}
			localRaw = fields[0]
			neighborRaw = fields[len(fields)-1]
		case "h3c":
			localRaw = fields[1]
			neighborRaw = fields[0]
		case "zte":
			localRaw = fields[0]
			neighborRaw = fields[len(fields)-1]
		case "ruijie":
			if len(fields) < 4 {
				continue
			}
			localRaw = fields[1]
			neighborRaw = fields[0]
		case "dptech":
			localRaw = fields[0]
			neighborRaw = fields[1]
		default:
			return false
		}
		if isLLDPHeaderField(localRaw) || isLLDPHeaderField(neighborRaw) {
			continue
		}
		local := normalizeNameNoSpaces(localRaw)
		if !validInterfaceName(local) {
			continue
		}
		neighbor := strings.TrimSpace(neighborRaw)
		if neighbor == "" || neighbor == "--" || neighbor == "N/A" || len(neighbor) > 255 {
			continue
		}
		ref := "nb-" + shortHash("net-neighbor", strings.ToLower(neighbor), 10)
		id := "net_neighbor:" + deviceID + ":" + ref + ":" + strings.ToLower(local)
		if seen[id] {
			continue
		}
		seen[id] = true
		graph.addObject(Object{
			ID:         id,
			Type:       TypeNeighbor,
			Name:       "neighbor-" + ref,
			Attributes: map[string]any{"local_interface": local, "neighbor_ref": ref},
		})
		graph.addRelation(deviceID, id, SemanticsHasNeighbor)
		found = true
	}
	return found
}

var lldpHeaderWords = map[string]bool{
	"local": true, "interface": true, "exptime(s)": true, "exptime": true,
	"neighbor": true, "device": true, "system": true, "name": true, "chassis": true,
	"id": true, "port": true, "ttl": true, "information": true, "brief": true,
	"list": true, "neighbors": true, "status": true,
}

func isLLDPHeaderField(value string) bool {
	return lldpHeaderWords[strings.ToLower(strings.Trim(value, ",;:()"))]
}

var routeLineRE = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9\-]*)[ \t]*(?:routes?)?[ \t]*[:=]?[ \t]*(\d+)(?:[ \t]+(\d+))?(?:[ \t]+routes?)?[ \t]*$`)

var routeSkipProtocols = map[string]bool{
	"destinations": true, "destination": true, "routes": true, "route": true,
	"protocol": true, "routing": true, "table": true, "summary": true,
	"total": true, "active": true, "added": true, "deleted": true,
	"subnet": true, "mask": true, "gateway": true,
}

func parseRouteOutput(raw, deviceID string, graph *parsedGraph) bool {
	found := false
	for _, line := range splitLines(raw) {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || isSeparator(trimmed) {
			continue
		}
		match := routeLineRE.FindStringSubmatch(trimmed)
		if match == nil {
			continue
		}
		protocol := strings.ToLower(match[1])
		if routeSkipProtocols[protocol] || len(protocol) > 24 {
			continue
		}
		routes, err := strconv.Atoi(match[2])
		if err != nil || routes < 0 || routes > 100000000 {
			continue
		}
		active := routes
		if match[3] != "" {
			value, err := strconv.Atoi(match[3])
			if err != nil || value < 0 || value > 100000000 {
				continue
			}
			active = value
		}
		id := "net_route:" + deviceID + ":" + protocol
		graph.addObject(Object{
			ID:   id,
			Type: TypeRoute,
			Name: protocol,
			Attributes: map[string]any{
				"protocol": protocol,
				"routes":   routes,
				"active":   active,
			},
		})
		graph.addRelation(deviceID, id, SemanticsHasRouteSummary)
		found = true
	}
	return found
}

var severityAliases = map[string]string{
	"critical": "critical", "crit": "critical", "major": "major", "minor": "minor",
	"warning": "warning", "warn": "warning", "info": "info", "informational": "info",
}

func parseAlarmOutput(raw, deviceID string, graph *parsedGraph) bool {
	counts := map[string]int{}
	for _, line := range splitLines(raw) {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || isSeparator(trimmed) {
			continue
		}
		fields := strings.Fields(trimmed)
		limit := len(fields)
		if limit > 3 {
			limit = 3
		}
		for index := 0; index < limit; index++ {
			token := strings.ToLower(strings.Trim(fields[index], ",;:[]()"))
			if severity, ok := severityAliases[token]; ok {
				counts[severity]++
				break
			}
		}
	}
	if len(counts) == 0 {
		return false
	}
	severities := make([]string, 0, len(counts))
	for severity := range counts {
		severities = append(severities, severity)
	}
	sort.Strings(severities)
	for _, severity := range severities {
		id := "net_alarm:" + deviceID + ":" + severity
		graph.addObject(Object{
			ID:   id,
			Type: TypeAlarm,
			Name: severity,
			Attributes: map[string]any{
				"severity": severity,
				"count":    counts[severity],
			},
		})
		graph.addRelation(deviceID, id, SemanticsHasAlarm)
	}
	return true
}

func parsePercent(raw, kind string) (int, bool) {
	needle := kind
	if kind == "memory" {
		needle = "mem"
	}
	for _, line := range splitLines(raw) {
		lower := strings.ToLower(line)
		if !strings.Contains(lower, needle) {
			continue
		}
		index := strings.Index(lower, "%")
		if index < 0 {
			continue
		}
		end := index
		for end > 0 && (lower[end-1] == ' ' || lower[end-1] == '\t') {
			end--
		}
		start := end
		for start > 0 && lower[start-1] >= '0' && lower[start-1] <= '9' {
			start--
		}
		if start == end {
			continue
		}
		value, err := strconv.Atoi(lower[start:end])
		if err != nil || value < 0 || value > 100 {
			continue
		}
		return value, true
	}
	return 0, false
}

func resourceKind(command string) string {
	lower := strings.ToLower(command)
	switch {
	case strings.Contains(lower, "cpu"):
		return "cpu"
	case strings.Contains(lower, "mem"):
		return "memory"
	}
	return "unknown"
}

func addResourceObject(graph *parsedGraph, deviceID, kind string, value int) {
	id := "net_resource:" + deviceID + ":" + kind
	graph.addObject(Object{
		ID:   id,
		Type: TypeResource,
		Name: kind,
		Attributes: map[string]any{
			"resource":            kind,
			"utilization_percent": value,
			"unit":                "percent",
		},
	})
	graph.addRelation(deviceID, id, SemanticsHasResource)
}

func parseFamilyOutput(vendor, family, raw, deviceID string, graph *parsedGraph) (bool, string) {
	switch family {
	case FamilyDevice:
		if !parseDeviceOutput(raw, deviceID, graph) {
			return false, "unrecognized_response"
		}
	case FamilyBoard:
		if !parseBoardOutput(raw, deviceID, graph) {
			return false, "unrecognized_response"
		}
	case FamilyInterface:
		if !parseInterfaceOutput(raw, deviceID, graph) {
			return false, "unrecognized_response"
		}
	case FamilyAggregate:
		if !parseAggregateOutput(vendor, raw, deviceID, graph) {
			return false, "unrecognized_response"
		}
	case FamilyLLDP:
		if !parseLLDPOutput(vendor, raw, deviceID, graph) {
			return false, "unrecognized_response"
		}
	case FamilyRoute:
		if !parseRouteOutput(raw, deviceID, graph) {
			return false, "unrecognized_response"
		}
	case FamilyAlarm:
		if !parseAlarmOutput(raw, deviceID, graph) {
			return false, "unrecognized_response"
		}
	default:
		return false, "unsupported_family"
	}
	return true, ""
}

func parseNamedFamily(vendor, family string, obs *observation, graph *parsedGraph) CapabilityState {
	state := CapabilityState{Name: family}
	for _, command := range DialectQueries(vendor, family) {
		raw, status, message := obs.lookup(command)
		if status != "" {
			state.Parts = append(state.Parts, CapabilityPart{Command: command, Status: status, Message: message})
			continue
		}
		if family == FamilyResources {
			kind := resourceKind(command)
			value, ok := parsePercent(raw, kind)
			if !ok {
				state.Parts = append(state.Parts, CapabilityPart{Command: command, Status: StatusMalformed, Message: "unrecognized_response"})
				continue
			}
			addResourceObject(graph, graph.deviceID, kind, value)
			state.Parts = append(state.Parts, CapabilityPart{Command: command, Status: StatusAvailable})
			continue
		}
		ok, reason := parseFamilyOutput(vendor, family, raw, graph.deviceID, graph)
		if !ok {
			state.Parts = append(state.Parts, CapabilityPart{Command: command, Status: StatusMalformed, Message: reason})
			continue
		}
		state.Parts = append(state.Parts, CapabilityPart{Command: command, Status: StatusAvailable})
	}
	state.Status, state.Message = summarizeParts(state.Parts)
	return state
}
