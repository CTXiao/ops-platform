package backend

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// OSReleaseData is the normalized static distribution identity.
type OSReleaseData struct {
	ID       string
	Name     string
	Version  string
	Codename string
}

// UnameData is the normalized uname -srm observation.
type UnameData struct {
	Release      string
	Architecture string
}

var (
	distroIDRe    = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)
	distroLabelRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ._()+/-]{0,127}$`)
	releaseRe     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+~:^()-]{0,127}$`)
	sysnameRe     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,31}$`)
	attrRe        = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ._()+/-]{0,63}$`)
	moduleNameRe  = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_-]{0,127}$`)
)

func normalizeArch(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "x86_64", "x86-64", "amd64":
		return "x86_64", true
	case "aarch64", "arm64":
		return "aarch64", true
	}
	return "", false
}

func normalizeVendor(raw string) string {
	switch strings.TrimSpace(raw) {
	case "HygonGenuine":
		return "Hygon"
	case "GenuineIntel":
		return "Intel"
	case "AuthenticAMD":
		return "AMD"
	case "ARM Limited", "ARM":
		return "ARM"
	}
	return strings.TrimSpace(raw)
}

func parseOSRelease(text string) parseResult {
	if strings.TrimSpace(text) == "" {
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	values := map[string]string{}
	malformed := false
	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			malformed = true
			continue
		}
		key = strings.ToUpper(strings.TrimSpace(key))
		if key == "" {
			malformed = true
			continue
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 {
			first, last := value[0], value[len(value)-1]
			if (first == '"' && last == '"') || (first == '\'' && last == '\'') {
				value = value[1 : len(value)-1]
			}
		}
		values[key] = value
	}
	id := strings.ToLower(strings.TrimSpace(values["ID"]))
	if id != "" && !distroIDRe.MatchString(id) {
		malformed = true
		id = ""
	}
	name := strings.TrimSpace(values["NAME"])
	if name != "" && !distroLabelRe.MatchString(name) {
		malformed = true
		name = ""
	}
	version := strings.TrimSpace(values["VERSION_ID"])
	if version != "" && !releaseRe.MatchString(version) {
		malformed = true
		version = ""
	}
	codename := strings.TrimSpace(values["VERSION_CODENAME"])
	if codename != "" && !distroLabelRe.MatchString(codename) {
		malformed = true
		codename = ""
	}
	data := &OSReleaseData{ID: id, Name: name, Version: version, Codename: codename}
	if id == "" && name == "" && version == "" && codename == "" {
		if malformed {
			return parseResult{State: resourceStatusMalformed, Reason: "malformed_output"}
		}
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	missing := len(id) == 0 || len(version) == 0
	switch {
	case malformed:
		return parseResult{State: resourceStatusMalformed, Reason: "malformed_output", Data: data}
	case missing:
		return parseResult{State: resourceStatusPartial, Reason: "missing_fields", Data: data}
	default:
		return parseResult{State: resourceStatusOK, Data: data}
	}
}

func parseUname(text string) parseResult {
	if strings.TrimSpace(text) == "" {
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	fields := strings.Fields(text)
	if len(fields) != 3 {
		return parseResult{State: resourceStatusMalformed, Reason: "malformed_output"}
	}
	sysname, release, machine := fields[0], fields[1], fields[2]
	if !sysnameRe.MatchString(sysname) || !releaseRe.MatchString(release) {
		return parseResult{State: resourceStatusMalformed, Reason: "malformed_output"}
	}
	data := &UnameData{Release: release}
	architecture, ok := normalizeArch(machine)
	if !ok {
		return parseResult{State: resourceStatusUnsupported, Reason: "unsupported_architecture", Data: data}
	}
	data.Architecture = architecture
	return parseResult{State: resourceStatusOK, Data: data}
}

func parseLscpu(text string) parseResult {
	if strings.TrimSpace(text) == "" {
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	values := map[string]string{}
	malformed := false
	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			malformed = true
			continue
		}
		key = strings.TrimSpace(key)
		if key == "" {
			malformed = true
			continue
		}
		if _, exists := values[key]; !exists {
			values[key] = strings.TrimSpace(value)
		}
	}
	if len(values) == 0 {
		if malformed {
			return parseResult{State: resourceStatusMalformed, Reason: "malformed_output"}
		}
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	missing := make([]string, 0)
	parsePositiveInt := func(key string, required bool, field string) *int {
		raw, ok := values[key]
		if !ok || strings.TrimSpace(raw) == "" {
			if required {
				missing = append(missing, field)
			}
			return nil
		}
		number, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil || number <= 0 {
			malformed = true
			return nil
		}
		return &number
	}
	architecture := ""
	unsupportedArchitecture := false
	if raw, ok := values["Architecture"]; !ok || strings.TrimSpace(raw) == "" {
		missing = append(missing, "architecture")
	} else if normalized, valid := normalizeArch(raw); valid {
		architecture = normalized
	} else {
		unsupportedArchitecture = true
	}
	model := ""
	if raw, ok := values["Model name"]; !ok || strings.TrimSpace(raw) == "" {
		missing = append(missing, "model")
	} else if attrRe.MatchString(strings.TrimSpace(raw)) {
		model = strings.TrimSpace(raw)
	} else {
		malformed = true
	}
	logicalCPUs := parsePositiveInt("CPU(s)", true, "logical_cpus")
	sockets := parsePositiveInt("Socket(s)", true, "sockets")
	coresPerSocket := parsePositiveInt("Core(s) per socket", true, "cores_per_socket")
	threadsPerCore := parsePositiveInt("Thread(s) per core", true, "threads_per_core")
	numaNodes := parsePositiveInt("NUMA node(s)", false, "")
	vendor := ""
	if raw, ok := values["Vendor ID"]; ok {
		value := strings.TrimSpace(raw)
		if value != "" {
			if attrRe.MatchString(value) {
				vendor = normalizeVendor(value)
			} else {
				malformed = true
			}
		}
	}
	attr := func(key string) string {
		raw, ok := values[key]
		if !ok {
			return ""
		}
		value := strings.TrimSpace(raw)
		if value == "" {
			return ""
		}
		if !attrRe.MatchString(value) {
			malformed = true
			return ""
		}
		return value
	}
	var x86 *X86CPUData
	x86Candidate := X86CPUData{
		Family:         attr("CPU family"),
		Model:          attr("Model"),
		Stepping:       attr("Stepping"),
		Virtualization: attr("Virtualization"),
		Microcode:      attr("Microcode"),
	}
	if x86Candidate != (X86CPUData{}) {
		x86 = &x86Candidate
	}
	var arm64 *ARM64CPUData
	armCandidate := ARM64CPUData{
		Implementer:     attr("CPU implementer"),
		Part:            attr("CPU part"),
		Variant:         attr("CPU variant"),
		Revision:        attr("CPU revision"),
		CPUArchitecture: attr("CPU architecture"),
	}
	if armCandidate != (ARM64CPUData{}) {
		arm64 = &armCandidate
	}
	var totalCores *int
	if sockets != nil && coresPerSocket != nil {
		value := *sockets * *coresPerSocket
		totalCores = &value
	}
	topologyMismatch := false
	if sockets != nil && coresPerSocket != nil && threadsPerCore != nil && logicalCPUs != nil {
		expected := int64(*sockets) * int64(*coresPerSocket) * int64(*threadsPerCore)
		if expected != int64(*logicalCPUs) {
			topologyMismatch = true
		}
	}
	data := &CPUData{
		Architecture:       architecture,
		ArchitectureFamily: architectureFamily(architecture),
		Vendor:             vendor,
		Model:              model,
		LogicalCPUs:        logicalCPUs,
		Sockets:            sockets,
		CoresPerSocket:     coresPerSocket,
		ThreadsPerCore:     threadsPerCore,
		TotalCores:         totalCores,
		NUMANodes:          numaNodes,
		X86:                x86,
		ARM64:              arm64,
		MissingFields:      missing,
	}
	if !data.hasData() && len(missing) == 0 {
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	switch {
	case malformed:
		return parseResult{State: resourceStatusMalformed, Reason: "malformed_output", Data: data}
	case unsupportedArchitecture:
		return parseResult{State: resourceStatusUnsupported, Reason: "unsupported_architecture", Data: data}
	case len(missing) > 0:
		return parseResult{State: resourceStatusPartial, Reason: "missing_fields", Data: data}
	case topologyMismatch:
		return parseResult{State: resourceStatusPartial, Reason: "topology_mismatch", Data: data}
	default:
		return parseResult{State: resourceStatusOK, Data: data}
	}
}

func parseMeminfo(text string) parseResult {
	if strings.TrimSpace(text) == "" {
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	const maxMemoryKib = int64(1) << 52
	var totalBytes *int64
	var swapTotalBytes *int64
	malformed := false
	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			malformed = true
			continue
		}
		key = strings.TrimSpace(key)
		if key != "MemTotal" && key != "SwapTotal" {
			continue
		}
		fields := strings.Fields(value)
		if len(fields) < 2 || !strings.EqualFold(fields[1], "kB") {
			malformed = true
			continue
		}
		number, err := strconv.ParseInt(fields[0], 10, 64)
		if err != nil || number < 0 || number > maxMemoryKib {
			malformed = true
			continue
		}
		bytes := number * 1024
		if key == "MemTotal" {
			totalBytes = &bytes
		} else {
			swapTotalBytes = &bytes
		}
	}
	var data *MemoryData
	if totalBytes != nil || swapTotalBytes != nil {
		data = &MemoryData{TotalBytes: totalBytes, SwapTotalBytes: swapTotalBytes}
	}
	switch {
	case malformed:
		return parseResult{State: resourceStatusMalformed, Reason: "malformed_output", Data: data}
	case totalBytes == nil:
		return parseResult{State: resourceStatusPartial, Reason: "missing_fields", Data: data}
	default:
		return parseResult{State: resourceStatusOK, Data: data}
	}
}

func parseLsmod(text string) parseResult {
	if strings.TrimSpace(text) == "" {
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	names := make([]string, 0)
	seen := map[string]bool{}
	total := 0
	malformed := false
	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 3 && fields[0] == "Module" && fields[1] == "Size" && fields[2] == "Used" {
			continue
		}
		if len(fields) < 3 {
			malformed = true
			continue
		}
		name, size, used := fields[0], fields[1], fields[2]
		if !moduleNameRe.MatchString(name) || !isDigits(size) || (!isDigits(used) && used != "-") {
			malformed = true
			continue
		}
		total++
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	if total == 0 {
		if malformed {
			return parseResult{State: resourceStatusMalformed, Reason: "malformed_output"}
		}
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	sort.Strings(names)
	truncated := false
	if len(names) > maxReportedModuleNames {
		names = names[:maxReportedModuleNames]
		truncated = true
	}
	data := &KernelModulesData{Total: total, Names: names, NamesTruncated: truncated}
	if malformed {
		return parseResult{State: resourceStatusMalformed, Reason: "malformed_output", Data: data}
	}
	return parseResult{State: resourceStatusOK, Data: data}
}

func isDigits(value string) bool {
	if value == "" {
		return false
	}
	for index := 0; index < len(value); index++ {
		if value[index] < '0' || value[index] > '9' {
			return false
		}
	}
	return true
}
