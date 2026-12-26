package backend

import (
	"regexp"
	"strconv"
	"strings"
)

var aggregateNameRE = regexp.MustCompile(`^(?:ethtrunk|bridgeaggregation|bagg|smartgroup|aggregateport|ae|linkaggregation|portchannel|bond)\d+$`)

func isAggregateName(name string) bool {
	compact := strings.ReplaceAll(strings.ToLower(name), "-", "")
	return aggregateNameRE.MatchString(compact)
}

var physicalPrefixes = []string{
	"100ge", "200ge", "400ge", "40ge", "50ge", "25ge", "10ge", "5ge", "2.5ge",
	"xgigabitethernet", "tengigabitethernet", "gigabitethernet", "fastethernet",
	"ethernet", "gei", "xge", "fge", "ge", "fe", "eth", "te",
}

var reTrailingVLANDigits = regexp.MustCompile(`(\d{1,4})$`)

// classifyInterface routes aggregate interfaces to net_aggregate and labels
// every other interface as physical/logical with a stable subtype.
func classifyInterface(name string) (aggregate bool, subtype string, vlanID int) {
	if isAggregateName(name) {
		return true, "aggregate", 0
	}
	lower := strings.ToLower(name)
	compact := strings.ReplaceAll(lower, " ", "")
	compactNoDash := strings.ReplaceAll(compact, "-", "")
	switch {
	case strings.HasPrefix(compact, "loopback"):
		return false, "loopback", 0
	case strings.HasPrefix(compact, "vlanif"), strings.HasPrefix(compactNoDash, "vlaninterface"),
		(strings.HasPrefix(compact, "vlan") && reTrailingVLANDigits.MatchString(compact)):
		if match := reTrailingVLANDigits.FindString(compact); match != "" {
			value, err := strconv.Atoi(match)
			if err == nil && value >= 1 && value <= 4094 {
				vlanID = value
			}
		}
		return false, "vlan", vlanID
	case strings.HasPrefix(compact, "tunnel"):
		return false, "tunnel", 0
	case strings.HasPrefix(compact, "null"):
		return false, "null", 0
	case strings.HasPrefix(compact, "meth"), strings.HasPrefix(compact, "mgmt"), strings.HasPrefix(compact, "management"):
		return false, "management", 0
	}
	for _, prefix := range physicalPrefixes {
		if strings.HasPrefix(compactNoDash, prefix) {
			return false, "ethernet", 0
		}
	}
	return false, "unknown", 0
}

func addInterfaceObject(graph *parsedGraph, deviceID, name, subtype, admin, oper string) string {
	id := "net_interface:" + deviceID + ":" + strings.ToLower(name)
	interfaceType := "logical"
	switch subtype {
	case "ethernet":
		interfaceType = "physical"
	case "unknown":
		interfaceType = "unknown"
	}
	graph.addObject(Object{
		ID:   id,
		Type: TypeInterface,
		Name: name,
		Attributes: map[string]any{
			"interface_type": interfaceType,
			"subtype":        subtype,
			"admin_status":   admin,
			"oper_status":    oper,
		},
	})
	graph.addRelation(deviceID, id, SemanticsOwns)
	return id
}

func addVLANObject(graph *parsedGraph, deviceID string, vlanID int, interfaceID string) {
	id := "net_vlan:" + deviceID + ":" + strconv.Itoa(vlanID)
	graph.addObject(Object{
		ID:         id,
		Type:       TypeVLAN,
		Name:       "vlan-" + strconv.Itoa(vlanID),
		Attributes: map[string]any{"vlan_id": vlanID},
	})
	graph.addRelation(deviceID, id, SemanticsOwns)
	graph.addRelation(interfaceID, id, SemanticsTerminatesOn)
}

// parseInterfaceOutput parses brief/status interface tables. Aggregate-type
// rows become net_aggregate objects; VLAN logical interfaces also evidence a
// net_vlan object. Descriptions, IPs and counters are never emitted.
func parseInterfaceOutput(raw, deviceID string, graph *parsedGraph) bool {
	found := false
	for _, line := range splitLines(raw) {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || isSeparator(trimmed) {
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) < 2 {
			continue
		}
		name, rest, ok := extractInterfaceName(fields)
		if !ok {
			continue
		}
		statuses := collectLinkStatuses(rest)
		if len(statuses) == 0 {
			continue
		}
		admin := statuses[0]
		oper := StatusUnknown
		if len(statuses) > 1 {
			oper = statuses[1]
		}
		aggregate, subtype, vlanID := classifyInterface(name)
		if aggregate {
			id := "net_aggregate:" + deviceID + ":" + strings.ToLower(name)
			graph.addObject(Object{
				ID:   id,
				Type: TypeAggregate,
				Name: name,
				Attributes: map[string]any{
					"status":       admin,
					"member_count": 0,
				},
			})
			graph.addRelation(deviceID, id, SemanticsOwns)
			found = true
			continue
		}
		id := addInterfaceObject(graph, deviceID, name, subtype, admin, oper)
		if subtype == "vlan" && vlanID > 0 {
			addVLANObject(graph, deviceID, vlanID, id)
		}
		found = true
	}
	return found
}

type aggregateRow struct {
	name    string
	status  string
	mode    string
	members []string
}

func applyAggregateRow(graph *parsedGraph, deviceID string, row aggregateRow) {
	id := "net_aggregate:" + deviceID + ":" + strings.ToLower(row.name)
	status := row.status
	if status == "" {
		status = StatusUnknown
	}
	attributes := map[string]any{"status": status, "member_count": len(row.members)}
	if row.mode != "" {
		attributes["mode"] = row.mode
	}
	graph.addObject(Object{ID: id, Type: TypeAggregate, Name: row.name, Attributes: attributes})
	graph.addRelation(deviceID, id, SemanticsOwns)
	for _, member := range row.members {
		memberName := normalizeNameNoSpaces(member)
		if memberName == "" || isAggregateName(memberName) {
			continue
		}
		memberID := "net_interface:" + deviceID + ":" + strings.ToLower(memberName)
		if _, ok := graph.objects[memberID]; !ok {
			_, subtype, _ := classifyInterface(memberName)
			addInterfaceObject(graph, deviceID, memberName, subtype, StatusUnknown, StatusUnknown)
		}
		graph.addRelation(id, memberID, SemanticsAggregates)
	}
}

func parseMemberTokens(tokens []string) []string {
	joined := strings.Join(tokens, " ")
	parts := strings.Split(joined, ",")
	members := make([]string, 0, len(parts))
	for _, part := range parts {
		name := normalizeNameNoSpaces(part)
		if name == "" || !validInterfaceName(name) || isAggregateName(name) {
			continue
		}
		members = append(members, name)
	}
	return members
}

var reHuaweiTrunkSection = regexp.MustCompile(`(?i)^(Eth-Trunk\d+)'s\s+state\s+information\s+is\s*:?\s*$`)

func parseHuaweiTrunks(raw, deviceID string, graph *parsedGraph) bool {
	type trunk struct {
		name    string
		mode    string
		members []string
	}
	trunks := map[string]*trunk{}
	order := make([]string, 0, 2)
	current := ""
	found := false
	for _, line := range splitLines(raw) {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || isSeparator(trimmed) {
			continue
		}
		if match := reHuaweiTrunkSection.FindStringSubmatch(trimmed); match != nil {
			key := strings.ToLower(match[1])
			if _, ok := trunks[key]; !ok {
				trunks[key] = &trunk{name: match[1]}
				order = append(order, key)
			}
			current = key
			found = true
			continue
		}
		if current == "" {
			continue
		}
		lower := strings.ToLower(trimmed)
		if strings.HasPrefix(lower, "workingmode") || strings.HasPrefix(lower, "working mode") {
			if index := strings.Index(trimmed, ":"); index >= 0 {
				modeFields := strings.Fields(strings.ToLower(trimmed[index+1:]))
				if len(modeFields) > 0 {
					trunks[current].mode = modeFields[0]
				}
			}
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) < 2 {
			continue
		}
		first := strings.TrimSuffix(strings.Trim(fields[0], ","), ",")
		if !validInterfaceName(first) || isAggregateName(first) {
			continue
		}
		hasStatus := false
		for _, token := range fields[1:] {
			if normalizeLinkStatus(token) != "" {
				hasStatus = true
				break
			}
		}
		if !hasStatus {
			continue
		}
		trunks[current].members = append(trunks[current].members, first)
	}
	for _, key := range order {
		item := trunks[key]
		applyAggregateRow(graph, deviceID, aggregateRow{name: item.name, mode: strings.ToLower(item.mode), members: item.members})
	}
	return found
}

// parseAggregateOutput parses aggregate summary tables (H3C/ZTE/Ruijie/DPtech)
// and Huawei Eth-Trunk state sections. Members are linked to interface objects.
func parseAggregateOutput(vendor, raw, deviceID string, graph *parsedGraph) bool {
	if vendor == "huawei" {
		return parseHuaweiTrunks(raw, deviceID, graph)
	}
	found := false
	for _, line := range splitLines(raw) {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || isSeparator(trimmed) {
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) < 2 {
			continue
		}
		name, rest, ok := extractInterfaceName(fields)
		if !ok || !isAggregateName(name) {
			continue
		}
		status := ""
		mode := ""
		memberStart := -1
		for index, token := range rest {
			clean := strings.Trim(token, ",;")
			lower := strings.ToLower(clean)
			if mapped := normalizeLinkStatus(clean); mapped != "" {
				if status == "" {
					status = mapped
				}
				continue
			}
			switch lower {
			case "static", "lacp", "dynamic", "manual":
				if mode == "" {
					mode = lower
				}
				continue
			}
			memberStart = index
			break
		}
		var members []string
		if memberStart >= 0 {
			members = parseMemberTokens(rest[memberStart:])
		}
		applyAggregateRow(graph, deviceID, aggregateRow{name: name, status: status, mode: mode, members: members})
		found = true
	}
	return found
}
