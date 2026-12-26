package backend

import (
	"net/netip"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var (
	interfaceNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)
	layerTokenRe    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,31}$`)
	scopeTokenRe    = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,31}$`)
	serviceUnitRe   = regexp.MustCompile(`^[A-Za-z0-9@_.:-]{1,128}\.service$`)
	stateTokenRe    = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)
	rpmNameRe       = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9+._-]{0,127}$`)
	dpkgNameRe      = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9+._-]{0,127}(:[A-Za-z0-9-]{1,32})?$`)
	packageVerRe    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.+:~_^-]{0,127}$`)
	ssNetIDRe       = regexp.MustCompile(`^[a-z0-9_]{1,16}$`)
	ssStateRe       = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,31}$`)
	processNameRe   = regexp.MustCompile(`^[A-Za-z0-9._+:@/-]{1,64}$`)
	processUsersRe  = regexp.MustCompile(`\("([^"]+)",pid=[0-9]+`)
)

var keyPackageNames = map[string]bool{
	"kernel":              true,
	"kernel-core":         true,
	"linux-image-generic": true,
	"linux-image-arm64":   true,
	"openssl":             true,
	"openssh":             true,
	"openssh-server":      true,
	"glibc":               true,
	"libc6":               true,
	"systemd":             true,
	"bash":                true,
	"python3":             true,
}

func classifyInterface(name string) string {
	switch {
	case name == "lo":
		return "loopback"
	case strings.HasPrefix(name, "bond"):
		return "bond"
	case strings.HasPrefix(name, "br"), strings.HasPrefix(name, "bridge"),
		strings.HasPrefix(name, "docker"), strings.HasPrefix(name, "virbr"):
		return "bridge"
	case strings.HasPrefix(name, "veth"):
		return "veth"
	case strings.HasPrefix(name, "tun"):
		return "tun"
	case strings.HasPrefix(name, "tap"):
		return "tap"
	case strings.HasPrefix(name, "dummy"):
		return "dummy"
	case strings.HasPrefix(name, "eth"), strings.HasPrefix(name, "en"), strings.HasPrefix(name, "em"):
		return "ethernet"
	case strings.HasPrefix(name, "wl"):
		return "wireless"
	default:
		return "unknown"
	}
}

func parseIP(text string) parseResult {
	if strings.TrimSpace(text) == "" {
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	interfaces := map[string]bool{}
	linkLayers := map[string]int{}
	byScope := map[string]int{}
	addr4 := map[string]int{}
	addr6 := map[string]int{}
	total, ipv4, ipv6 := 0, 0, 0
	malformed := false
	missingScope := false
	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		index := 0
		if strings.HasSuffix(fields[0], ":") {
			if !isDigits(strings.TrimSuffix(fields[0], ":")) {
				malformed = true
				continue
			}
			index = 1
		}
		if index+1 >= len(fields) {
			malformed = true
			continue
		}
		name := fields[index]
		if at := strings.IndexByte(name, '@'); at > 0 {
			name = name[:at]
		}
		if !interfaceNameRe.MatchString(name) {
			malformed = true
			continue
		}
		kind := fields[index+1]
		if !strings.HasPrefix(kind, "link/") && kind != "inet" && kind != "inet6" {
			malformed = true
			continue
		}
		interfaces[name] = true
		if strings.HasPrefix(kind, "link/") {
			layer := strings.TrimPrefix(kind, "link/")
			if !layerTokenRe.MatchString(layer) {
				malformed = true
				continue
			}
			linkLayers[layer]++
			continue
		}
		if index+2 >= len(fields) {
			malformed = true
			continue
		}
		prefix, err := netip.ParsePrefix(fields[index+2])
		if err != nil {
			malformed = true
			continue
		}
		is4, is6 := prefix.Addr().Is4(), prefix.Addr().Is6()
		if (kind == "inet" && !is4) || (kind == "inet6" && !is6) {
			malformed = true
			continue
		}
		scope := ""
		for scan := index + 3; scan+1 < len(fields); scan++ {
			if fields[scan] == "scope" {
				scope = strings.ToLower(fields[scan+1])
				break
			}
		}
		if scope == "" {
			missingScope = true
			scope = "unspecified"
		} else if !scopeTokenRe.MatchString(scope) {
			malformed = true
			scope = "other"
		}
		total++
		byScope[scope]++
		if is4 {
			ipv4++
			addr4[name]++
		} else {
			ipv6++
			addr6[name]++
		}
	}
	if len(interfaces) == 0 && total == 0 {
		if malformed {
			return parseResult{State: resourceStatusMalformed, Reason: "malformed_output"}
		}
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	byClass := map[string]int{}
	for name := range interfaces {
		byClass[classifyInterface(name)]++
	}
	with4, with6, without := 0, 0, 0
	for name := range interfaces {
		if addr4[name] > 0 {
			with4++
		}
		if addr6[name] > 0 {
			with6++
		}
		if addr4[name] == 0 && addr6[name] == 0 {
			without++
		}
	}
	data := &InterfaceData{
		Total:        len(interfaces),
		ByClass:      byClass,
		LinkLayers:   linkLayers,
		Unclassified: byClass["unknown"],
		Addresses: AddressData{
			Total:                 total,
			IPv4:                  ipv4,
			IPv6:                  ipv6,
			ByScope:               byScope,
			InterfacesWithIPv4:    with4,
			InterfacesWithIPv6:    with6,
			InterfacesWithoutAddr: without,
		},
	}
	switch {
	case malformed:
		return parseResult{State: resourceStatusMalformed, Reason: "malformed_output", Data: data}
	case missingScope:
		return parseResult{State: resourceStatusPartial, Reason: "missing_fields", Data: data}
	default:
		return parseResult{State: resourceStatusOK, Data: data}
	}
}

func parseRoute(text string) parseResult {
	if strings.TrimSpace(text) == "" {
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	data := &RouteData{}
	malformed := false
	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		destination := fields[0]
		family := ""
		isDefault := destination == "default"
		if isDefault {
			for scan := 1; scan+1 < len(fields); scan++ {
				if fields[scan] == "via" {
					address, err := netip.ParseAddr(fields[scan+1])
					if err != nil {
						malformed = true
					} else if address.Is4() {
						family = "ipv4"
					} else if address.Is6() {
						family = "ipv6"
					}
					break
				}
			}
		} else {
			prefix, err := netip.ParsePrefix(destination)
			if err != nil {
				malformed = true
				continue
			}
			if prefix.Addr().Is4() {
				family = "ipv4"
			} else if prefix.Addr().Is6() {
				family = "ipv6"
			}
		}
		for scan := 1; scan < len(fields); scan++ {
			if fields[scan] == "dev" {
				if scan+1 >= len(fields) || !interfaceNameRe.MatchString(fields[scan+1]) {
					malformed = true
				}
				break
			}
		}
		data.Total++
		switch family {
		case "ipv4":
			data.IPv4++
		case "ipv6":
			data.IPv6++
		default:
			data.UnspecifiedFamily++
		}
		if isDefault {
			data.Defaults++
			switch family {
			case "ipv4":
				data.DefaultIPv4++
			case "ipv6":
				data.DefaultIPv6++
			default:
				data.DefaultUnspecified++
			}
		}
	}
	if data.Total == 0 {
		if malformed {
			return parseResult{State: resourceStatusMalformed, Reason: "malformed_output"}
		}
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	if malformed {
		return parseResult{State: resourceStatusMalformed, Reason: "malformed_output", Data: data}
	}
	return parseResult{State: resourceStatusOK, Data: data}
}

func parseSystemctl(text string) parseResult {
	if strings.TrimSpace(text) == "" {
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	data := &ServicesData{ByActiveState: map[string]int{}, FailedUnits: make([]string, 0)}
	malformed := false
	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "\u25cf"))
		fields := strings.Fields(line)
		if len(fields) < 4 {
			malformed = true
			continue
		}
		unit, loadState, activeState, subState := fields[0], fields[1], fields[2], fields[3]
		if !serviceUnitRe.MatchString(unit) || !stateTokenRe.MatchString(loadState) ||
			!stateTokenRe.MatchString(activeState) || !stateTokenRe.MatchString(subState) {
			malformed = true
			continue
		}
		data.Total++
		data.ByActiveState[activeState]++
		switch activeState {
		case "active":
			data.Active++
		case "failed":
			data.Failed++
			data.FailedUnits = append(data.FailedUnits, unit)
		}
	}
	if data.Total == 0 {
		if malformed {
			return parseResult{State: resourceStatusMalformed, Reason: "malformed_output"}
		}
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	sort.Strings(data.FailedUnits)
	if len(data.FailedUnits) > maxReportedNames {
		data.FailedUnits = data.FailedUnits[:maxReportedNames]
		data.FailedUnitsTruncated = true
	}
	if malformed {
		return parseResult{State: resourceStatusMalformed, Reason: "malformed_output", Data: data}
	}
	return parseResult{State: resourceStatusOK, Data: data}
}

func parsePackages(text, flavor string) parseResult {
	if strings.TrimSpace(text) == "" {
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	nameRe := rpmNameRe
	if flavor == "dpkg" {
		nameRe = dpkgNameRe
	}
	data := &PackageData{KeyVersions: map[string]string{}}
	malformed := false
	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 {
			malformed = true
			continue
		}
		name, version := fields[0], fields[1]
		if !nameRe.MatchString(name) || !packageVerRe.MatchString(version) {
			malformed = true
			continue
		}
		data.Total++
		baseName := name
		if colon := strings.IndexByte(baseName, ':'); colon > 0 {
			baseName = baseName[:colon]
		}
		if keyPackageNames[baseName] {
			if _, exists := data.KeyVersions[baseName]; !exists {
				data.KeyVersions[baseName] = version
			}
		}
	}
	if data.Total == 0 {
		if malformed {
			return parseResult{State: resourceStatusMalformed, Reason: "malformed_output"}
		}
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	if malformed {
		return parseResult{State: resourceStatusMalformed, Reason: "malformed_output", Data: data}
	}
	return parseResult{State: resourceStatusOK, Data: data}
}

func parseSS(text string) parseResult {
	if strings.TrimSpace(text) == "" {
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	data := &ListenersData{ByNetID: map[string]int{}, Ports: make([]int, 0)}
	portSet := map[int]bool{}
	processSet := map[string]bool{}
	rowsWithProcess, rowsWithoutProcess := 0, 0
	malformed := false
	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if strings.EqualFold(fields[0], "Netid") || strings.EqualFold(fields[0], "State") {
			continue
		}
		if len(fields) < 6 {
			malformed = true
			continue
		}
		netID := strings.ToLower(fields[0])
		state := fields[1]
		if !ssNetIDRe.MatchString(netID) || !ssStateRe.MatchString(state) ||
			!isDigits(fields[2]) || !isDigits(fields[3]) {
			malformed = true
			continue
		}
		port, ok := portFromSSLocal(fields[4])
		if !ok {
			malformed = true
			continue
		}
		data.Total++
		data.ByNetID[netID]++
		portSet[port] = true
		rest := strings.Join(fields[6:], " ")
		matches := processUsersRe.FindAllStringSubmatch(rest, -1)
		if len(matches) == 0 {
			rowsWithoutProcess++
			continue
		}
		rowsWithProcess++
		for _, match := range matches {
			name := match[1]
			if !processNameRe.MatchString(name) {
				malformed = true
				continue
			}
			processSet[name] = true
		}
	}
	if data.Total == 0 {
		if malformed {
			return parseResult{State: resourceStatusMalformed, Reason: "malformed_output"}
		}
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	for port := range portSet {
		data.Ports = append(data.Ports, port)
	}
	sort.Ints(data.Ports)
	data.DistinctPorts = len(data.Ports)
	if len(data.Ports) > maxReportedPorts {
		data.Ports = data.Ports[:maxReportedPorts]
		data.PortsTruncated = true
	}
	names := make([]string, 0, len(processSet))
	for name := range processSet {
		names = append(names, name)
	}
	sort.Strings(names)
	namesTruncated := false
	if len(names) > maxReportedNames {
		names = names[:maxReportedNames]
		namesTruncated = true
	}
	processData := &ProcessData{
		Distinct:           len(processSet),
		Names:              names,
		NamesTruncated:     namesTruncated,
		RowsWithProcess:    rowsWithProcess,
		RowsWithoutProcess: rowsWithoutProcess,
	}
	processes := Section[ProcessData]{}
	switch {
	case rowsWithProcess == 0:
		processes.Status = resourceStatusUnknown
		processes.Reason = "process_info_unavailable"
	case rowsWithoutProcess > 0:
		processes.Status = resourceStatusPartial
		processes.Reason = "process_info_partial"
		processes.Data = processData
	default:
		processes.Status = resourceStatusOK
		processes.Data = processData
	}
	data.Processes = processes
	switch {
	case malformed:
		return parseResult{State: resourceStatusMalformed, Reason: "malformed_output", Data: data}
	case rowsWithProcess == 0:
		return parseResult{State: resourceStatusPartial, Reason: "process_info_unavailable", Data: data}
	case rowsWithoutProcess > 0:
		return parseResult{State: resourceStatusPartial, Reason: "process_info_partial", Data: data}
	default:
		return parseResult{State: resourceStatusOK, Data: data}
	}
}

func portFromSSLocal(local string) (int, bool) {
	colon := strings.LastIndexByte(local, ':')
	if colon <= 0 || colon+1 >= len(local) {
		return 0, false
	}
	portText := local[colon+1:]
	if !isDigits(portText) {
		return 0, false
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return 0, false
	}
	return port, true
}
