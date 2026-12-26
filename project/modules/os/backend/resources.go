package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	capapi "ops-platform/platform/core/api/capabilities"
)

// CapabilityResources is the read-only OS resource normalization capability ID.
const CapabilityResources = "os.resources"

const (
	resourceStatusOK          = "ok"
	resourceStatusPartial     = "partial"
	resourceStatusUnknown     = "unknown"
	resourceStatusForbidden   = "forbidden"
	resourceStatusUnsupported = "unsupported"
	resourceStatusMalformed   = "malformed"
)

const (
	maxObservationBytes    = 256 * 1024
	maxReportedNames       = 64
	maxReportedModuleNames = 128
	maxReportedPorts       = 256
)

// ObservationSource describes one read-only snapshot source and the only
// commands whose output the normalizer accepts for it. The commands are
// documentation and audit metadata; this module never executes them.
type ObservationSource struct {
	Key      string
	Commands []string
}

var resourceSources = []ObservationSource{
	{Key: "os_release", Commands: []string{"cat /etc/os-release"}},
	{Key: "uname", Commands: []string{"uname -srm"}},
	{Key: "lscpu", Commands: []string{"lscpu"}},
	{Key: "meminfo", Commands: []string{"cat /proc/meminfo"}},
	{Key: "lsblk", Commands: []string{"lsblk -b -P -o NAME,TYPE,SIZE,FSTYPE,MOUNTPOINT,PKNAME"}},
	{Key: "lvm", Commands: []string{"lvm fullreport --reportformat json --units b --nosuffix"}},
	{Key: "df", Commands: []string{"df -P -B1 -T"}},
	{Key: "ip", Commands: []string{"ip -o addr show"}},
	{Key: "route", Commands: []string{"ip -o route show", "ip -6 -o route show"}},
	{Key: "systemctl", Commands: []string{"systemctl list-units --type=service --all --no-legend --no-pager --plain"}},
	{Key: "rpm", Commands: []string{"rpm -qa --qf '%{NAME} %{VERSION}-%{RELEASE}\n'"}},
	{Key: "dpkg", Commands: []string{"dpkg-query -W -f='${Package} ${Version}\n'"}},
	{Key: "ss", Commands: []string{"ss -H -lntupn"}},
	{Key: "lsmod", Commands: []string{"lsmod"}},
}

var observationAliases = map[string]string{
	"os_release":    "os_release",
	"os-release":    "os_release",
	"osrelease":     "os_release",
	"uname":         "uname",
	"lscpu":         "lscpu",
	"meminfo":       "meminfo",
	"mem_info":      "meminfo",
	"proc_meminfo":  "meminfo",
	"lsblk":         "lsblk",
	"lvm":           "lvm",
	"df":            "df",
	"ip":            "ip",
	"ip_addr":       "ip",
	"ipaddr":        "ip",
	"route":         "route",
	"routes":        "route",
	"ip_route":      "route",
	"systemctl":     "systemctl",
	"services":      "systemctl",
	"rpm":           "rpm",
	"rpm_packages":  "rpm",
	"dpkg":          "dpkg",
	"dpkg_packages": "dpkg",
	"ss":            "ss",
	"listeners":     "ss",
	"sockets":       "ss",
	"lsmod":         "lsmod",
	"modules":       "lsmod",
}

// ResourcesInput is the snapshot input for os.resources. Observations maps a
// whitelisted source key to either raw command text or an Observation object.
// Unknown keys are ignored and never echoed.
type ResourcesInput struct {
	ProjectID    string                     `json:"project_id,omitempty"`
	Observations map[string]json.RawMessage `json:"observations,omitempty"`
}

// Observation is one read-only command snapshot. Text is parsed in memory and
// never returned raw. Status may be ok, partial, forbidden, unsupported,
// malformed or unknown.
type Observation struct {
	Status    string `json:"status,omitempty"`
	Reason    string `json:"reason,omitempty"`
	Text      string `json:"text,omitempty"`
	ExitCode  *int   `json:"exit_code,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
}

// Section is a normalized resource section with an explicit degradation state.
// Data is absent when the source failed or lacked the required fields.
type Section[T any] struct {
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
	Data   *T     `json:"data,omitempty"`
}

// DistributionData is the normalized os-release identity.
type DistributionData struct {
	ID       string `json:"id"`
	Name     string `json:"name,omitempty"`
	Version  string `json:"version,omitempty"`
	Codename string `json:"codename,omitempty"`
}

// PlatformData is static host platform identity.
type PlatformData struct {
	Distribution       *DistributionData `json:"distribution,omitempty"`
	Architecture       string            `json:"architecture,omitempty"`
	ArchitectureFamily string            `json:"architecture_family,omitempty"`
	ArchitectureSource string            `json:"architecture_source,omitempty"`
}

// X86CPUData holds x86_64-specific normalized lscpu fields.
type X86CPUData struct {
	Family         string `json:"family,omitempty"`
	Model          string `json:"model,omitempty"`
	Stepping       string `json:"stepping,omitempty"`
	Virtualization string `json:"virtualization,omitempty"`
	Microcode      string `json:"microcode,omitempty"`
}

// ARM64CPUData holds aarch64-specific normalized lscpu fields.
type ARM64CPUData struct {
	Implementer     string `json:"implementer,omitempty"`
	Part            string `json:"part,omitempty"`
	Variant         string `json:"variant,omitempty"`
	Revision        string `json:"revision,omitempty"`
	CPUArchitecture string `json:"cpu_architecture,omitempty"`
}

// CPUData is the normalized static CPU summary.
type CPUData struct {
	Architecture       string        `json:"architecture,omitempty"`
	ArchitectureFamily string        `json:"architecture_family,omitempty"`
	Vendor             string        `json:"vendor,omitempty"`
	Model              string        `json:"model,omitempty"`
	LogicalCPUs        *int          `json:"logical_cpus,omitempty"`
	Sockets            *int          `json:"sockets,omitempty"`
	CoresPerSocket     *int          `json:"cores_per_socket,omitempty"`
	ThreadsPerCore     *int          `json:"threads_per_core,omitempty"`
	TotalCores         *int          `json:"total_cores,omitempty"`
	NUMANodes          *int          `json:"numa_nodes,omitempty"`
	X86                *X86CPUData   `json:"x86,omitempty"`
	ARM64              *ARM64CPUData `json:"arm64,omitempty"`
	MissingFields      []string      `json:"missing_fields,omitempty"`
}

// MemoryData is the normalized static memory summary.
type MemoryData struct {
	TotalBytes     *int64 `json:"total_bytes,omitempty"`
	SwapTotalBytes *int64 `json:"swap_total_bytes,omitempty"`
}

// LSBLKData is the normalized block-device summary without device names.
type LSBLKData struct {
	Total           int            `json:"total"`
	ByType          map[string]int `json:"by_type"`
	Disks           int            `json:"disks"`
	Partitions      int            `json:"partitions"`
	LVMDevices      int            `json:"lvm_devices"`
	CryptDevices    int            `json:"crypt_devices"`
	LoopDevices     int            `json:"loop_devices"`
	OtherDevices    int            `json:"other_devices"`
	WithFilesystem  int            `json:"with_filesystem"`
	FilesystemTypes map[string]int `json:"filesystem_types"`
	Mounted         int            `json:"mounted"`
}

// LVMData is the normalized LVM summary without VG/LV/PV names.
type LVMData struct {
	PV          int `json:"pv"`
	VG          int `json:"vg"`
	LV          int `json:"lv"`
	PVWithoutVG int `json:"pv_without_vg"`
}

// DFData is the normalized mounted-filesystem summary.
type DFData struct {
	Total   int            `json:"total"`
	ByType  map[string]int `json:"by_type"`
	Mounted int            `json:"mounted"`
}

// StorageData keeps the static storage sub-sources separated.
type StorageData struct {
	LSBLK Section[LSBLKData] `json:"lsblk"`
	LVM   Section[LVMData]   `json:"lvm"`
	DF    Section[DFData]    `json:"df"`
}

// AddressData is the aggregate address summary; no address is retained.
type AddressData struct {
	Total                 int            `json:"total"`
	IPv4                  int            `json:"ipv4"`
	IPv6                  int            `json:"ipv6"`
	ByScope               map[string]int `json:"by_scope"`
	InterfacesWithIPv4    int            `json:"interfaces_with_ipv4"`
	InterfacesWithIPv6    int            `json:"interfaces_with_ipv6"`
	InterfacesWithoutAddr int            `json:"interfaces_without_address"`
}

// InterfaceData is the classified NIC and address summary.
type InterfaceData struct {
	Total        int            `json:"total"`
	ByClass      map[string]int `json:"by_class"`
	LinkLayers   map[string]int `json:"link_layers,omitempty"`
	Unclassified int            `json:"unclassified"`
	Addresses    AddressData    `json:"addresses"`
}

// RouteData is the normalized routing summary without next-hop addresses.
type RouteData struct {
	Total              int `json:"total"`
	IPv4               int `json:"ipv4"`
	IPv6               int `json:"ipv6"`
	UnspecifiedFamily  int `json:"unspecified_family"`
	Defaults           int `json:"defaults"`
	DefaultIPv4        int `json:"default_ipv4"`
	DefaultIPv6        int `json:"default_ipv6"`
	DefaultUnspecified int `json:"default_unspecified"`
}

// NetworkData keeps interface/address and route observations separated.
type NetworkData struct {
	Interfaces Section[InterfaceData] `json:"interfaces"`
	Routes     Section[RouteData]     `json:"routes"`
}

// KernelModulesData is the normalized lsmod summary.
type KernelModulesData struct {
	Total          int      `json:"total"`
	Names          []string `json:"names"`
	NamesTruncated bool     `json:"names_truncated,omitempty"`
}

// KernelData is the dynamic kernel release summary.
type KernelData struct {
	Release string `json:"release,omitempty"`
}

// PackageData is the normalized package count and key component versions.
type PackageData struct {
	Total       int               `json:"total"`
	KeyVersions map[string]string `json:"key_versions,omitempty"`
}

// PackagesData keeps RPM and DPKG observations separated.
type PackagesData struct {
	RPM         Section[PackageData] `json:"rpm"`
	DPKG        Section[PackageData] `json:"dpkg"`
	KeyVersions map[string]string    `json:"key_versions,omitempty"`
}

// ServicesData is the normalized systemd service state summary.
type ServicesData struct {
	Total                int            `json:"total"`
	Active               int            `json:"active"`
	Failed               int            `json:"failed"`
	ByActiveState        map[string]int `json:"by_active_state"`
	FailedUnits          []string       `json:"failed_units"`
	FailedUnitsTruncated bool           `json:"failed_units_truncated,omitempty"`
}

// ProcessData is the normalized listener process summary.
type ProcessData struct {
	Distinct           int      `json:"distinct"`
	Names              []string `json:"names"`
	NamesTruncated     bool     `json:"names_truncated,omitempty"`
	RowsWithProcess    int      `json:"rows_with_process"`
	RowsWithoutProcess int      `json:"rows_without_process"`
}

// ListenersData is the normalized listening socket summary.
type ListenersData struct {
	Total          int                  `json:"total"`
	ByNetID        map[string]int       `json:"by_netid"`
	DistinctPorts  int                  `json:"distinct_ports"`
	Ports          []int                `json:"ports"`
	PortsTruncated bool                 `json:"ports_truncated,omitempty"`
	Processes      Section[ProcessData] `json:"processes"`
}

// StaticResources groups host identity and hardware/storage/network resources.
type StaticResources struct {
	Status        string                     `json:"status"`
	Reason        string                     `json:"reason,omitempty"`
	Platform      Section[PlatformData]      `json:"platform"`
	CPU           Section[CPUData]           `json:"cpu"`
	Memory        Section[MemoryData]        `json:"memory"`
	Storage       Section[StorageData]       `json:"storage"`
	Network       Section[NetworkData]       `json:"network"`
	KernelModules Section[KernelModulesData] `json:"kernel_modules"`
}

// DynamicResources groups runtime version, service and socket resources.
type DynamicResources struct {
	Status    string                 `json:"status"`
	Reason    string                 `json:"reason,omitempty"`
	Kernel    Section[KernelData]    `json:"kernel"`
	Packages  Section[PackagesData]  `json:"packages"`
	Services  Section[ServicesData]  `json:"services"`
	Listeners Section[ListenersData] `json:"listeners"`
}

// ResourceObject is the transient normalized OS resource object. It carries no
// hostname, address, MAC, serial or raw command output.
type ResourceObject struct {
	ObjectType string           `json:"object_type"`
	ModuleID   string           `json:"module_id"`
	Status     string           `json:"status"`
	Static     StaticResources  `json:"static"`
	Dynamic    DynamicResources `json:"dynamic"`
}

// SourceEvidence records one whitelisted observation's bounded status.
type SourceEvidence struct {
	ID       string `json:"id"`
	Source   string `json:"source"`
	Status   string `json:"status"`
	Reason   string `json:"reason,omitempty"`
	Bytes    int    `json:"bytes"`
	ReadOnly bool   `json:"read_only"`
}

// Degradation records one non-ok resource section.
type Degradation struct {
	Section string `json:"section"`
	Status  string `json:"status"`
	Reason  string `json:"reason,omitempty"`
}

// ResourcesOutput is the handler output: objects/relations/evidence plus the
// static/dynamic split, source states and explicit degradation list.
type ResourcesOutput struct {
	Status              string           `json:"status"`
	Reason              string           `json:"reason,omitempty"`
	Objects             []ResourceObject `json:"objects"`
	Relations           []any            `json:"relations"`
	Evidence            []string         `json:"evidence"`
	Static              StaticResources  `json:"static"`
	Dynamic             DynamicResources `json:"dynamic"`
	Sources             []SourceEvidence `json:"sources"`
	Degradations        []Degradation    `json:"degradations"`
	IgnoredObservations int              `json:"ignored_observations,omitempty"`
}

// ResourcesHandler is a pure in-memory normalizer for read-only OS snapshots.
// It performs no command execution, file access, network access or storage writes.
type ResourcesHandler struct{}

// NewResourcesHandler creates the os.resources handler.
func NewResourcesHandler() *ResourcesHandler { return &ResourcesHandler{} }

type parsedObservation struct {
	Key    string
	State  string
	Reason string
	Bytes  int
	Data   any
}

type parseResult struct {
	State  string
	Reason string
	Data   any
}

type stateReason struct {
	State  string
	Reason string
}

func decodeObservation(raw json.RawMessage) (Observation, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return Observation{}, true
	}
	if trimmed[0] == '"' {
		var text string
		if err := json.Unmarshal(trimmed, &text); err != nil {
			return Observation{}, false
		}
		return Observation{Text: text}, true
	}
	if trimmed[0] != '{' {
		return Observation{}, false
	}
	var observation Observation
	if err := json.Unmarshal(trimmed, &observation); err != nil {
		return Observation{}, false
	}
	return observation, true
}

func validResourceStatus(state string) bool {
	switch state {
	case resourceStatusOK, resourceStatusPartial, resourceStatusUnknown,
		resourceStatusForbidden, resourceStatusUnsupported, resourceStatusMalformed:
		return true
	}
	return false
}

func fixedReason(state string) string {
	switch state {
	case resourceStatusForbidden:
		return "permission_denied"
	case resourceStatusUnsupported:
		return "command_unavailable"
	case resourceStatusMalformed:
		return "invalid_output"
	case resourceStatusPartial:
		return "source_incomplete"
	default:
		return "source_unavailable"
	}
}

func normalizeObservationSafe(key string, observation Observation) (result parsedObservation) {
	defer func() {
		if recover() != nil {
			result = parsedObservation{Key: key, State: resourceStatusMalformed, Reason: "parser_error"}
		}
	}()
	return normalizeObservation(key, observation)
}

func normalizeObservation(key string, observation Observation) parsedObservation {
	text := observation.Text
	truncated := observation.Truncated
	if len(text) > maxObservationBytes {
		text = text[:maxObservationBytes]
		truncated = true
	}
	result := parsedObservation{Key: key, Bytes: len(text)}
	state := strings.ToLower(strings.TrimSpace(observation.Status))
	if state == "" {
		state = resourceStatusOK
	}
	if !validResourceStatus(state) {
		result.State = resourceStatusMalformed
		result.Reason = "invalid_status"
		return result
	}
	if state == resourceStatusForbidden || state == resourceStatusUnsupported ||
		state == resourceStatusMalformed || state == resourceStatusUnknown {
		result.State = state
		result.Reason = fixedReason(state)
		return result
	}
	forcedReason := ""
	if truncated {
		forcedReason = "truncated"
	}
	if observation.ExitCode != nil && *observation.ExitCode != 0 && forcedReason == "" {
		forcedReason = "nonzero_exit"
	}
	if state == resourceStatusPartial && forcedReason == "" {
		forcedReason = "source_incomplete"
	}
	parsed := parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	if strings.TrimSpace(text) != "" {
		parsed = parseObservationText(key, text)
	}
	if parsed.State == "" {
		parsed.State = resourceStatusUnknown
		parsed.Reason = "source_unavailable"
	}
	if forcedReason != "" {
		result.State = resourceStatusPartial
		result.Reason = forcedReason
		if parsed.Data != nil && (parsed.State == resourceStatusOK || parsed.State == resourceStatusPartial) {
			result.Data = parsed.Data
		}
		return result
	}
	result.State = parsed.State
	result.Reason = parsed.Reason
	result.Data = parsed.Data
	return result
}

func parseObservationText(key, text string) parseResult {
	switch key {
	case "os_release":
		return parseOSRelease(text)
	case "uname":
		return parseUname(text)
	case "lscpu":
		return parseLscpu(text)
	case "meminfo":
		return parseMeminfo(text)
	case "lsblk":
		return parseLsblk(text)
	case "lvm":
		return parseLVM(text)
	case "df":
		return parseDf(text)
	case "ip":
		return parseIP(text)
	case "route":
		return parseRoute(text)
	case "systemctl":
		return parseSystemctl(text)
	case "rpm":
		return parsePackages(text, "rpm")
	case "dpkg":
		return parsePackages(text, "dpkg")
	case "ss":
		return parseSS(text)
	case "lsmod":
		return parseLsmod(text)
	}
	return parseResult{State: resourceStatusUnsupported, Reason: "unsupported_source"}
}

// Handle normalizes one snapshot. Invalid top-level input returns a fixed error
// without echoing input; bad individual observations degrade only their section.
func (h *ResourcesHandler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	if err := ctx.Err(); err != nil {
		return capapi.Result{}, err
	}
	request.Report(5, "os resources: validating read-only snapshot")
	input := ResourcesInput{}
	rawInput := bytes.TrimSpace(request.Input)
	if len(rawInput) > 0 && !bytes.Equal(rawInput, []byte("null")) {
		if err := json.Unmarshal(rawInput, &input); err != nil {
			return capapi.Result{}, errors.New("os resources: invalid input")
		}
	}
	byKey := map[string]json.RawMessage{}
	duplicates := map[string]bool{}
	ignored := 0
	for key, value := range input.Observations {
		canonical, ok := observationAliases[strings.ToLower(strings.TrimSpace(key))]
		if !ok {
			ignored++
			continue
		}
		if _, exists := byKey[canonical]; exists {
			duplicates[canonical] = true
			continue
		}
		byKey[canonical] = value
	}
	results := make(map[string]parsedObservation, len(resourceSources))
	for _, source := range resourceSources {
		raw, present := byKey[source.Key]
		if !present {
			results[source.Key] = parsedObservation{Key: source.Key, State: resourceStatusUnknown, Reason: "missing_observation"}
			continue
		}
		if duplicates[source.Key] {
			results[source.Key] = parsedObservation{Key: source.Key, State: resourceStatusMalformed, Reason: "duplicate_observation"}
			continue
		}
		if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			results[source.Key] = parsedObservation{Key: source.Key, State: resourceStatusUnknown, Reason: "missing_observation"}
			continue
		}
		observation, ok := decodeObservation(raw)
		if !ok {
			results[source.Key] = parsedObservation{Key: source.Key, State: resourceStatusMalformed, Reason: "invalid_observation"}
			continue
		}
		results[source.Key] = normalizeObservationSafe(source.Key, observation)
	}
	request.Report(70, "os resources: assembling static and dynamic sections")
	output := buildResourcesOutput(results, ignored)
	request.Report(100, "os resources: normalized")
	okSources := 0
	for _, source := range output.Sources {
		if source.Status == resourceStatusOK {
			okSources++
		}
	}
	summary := fmt.Sprintf("os resources status=%s static=%s dynamic=%s sources_ok=%d/%d degradations=%d",
		output.Status, output.Static.Status, output.Dynamic.Status, okSources, len(output.Sources), len(output.Degradations))
	return capapi.Result{Output: output, Summary: summary, Artifacts: []string{}}, nil
}

func sectionFrom[T any](observation parsedObservation) Section[T] {
	section := Section[T]{Status: observation.State, Reason: observation.Reason}
	if observation.Data != nil {
		if data, ok := observation.Data.(*T); ok {
			section.Data = data
		}
	}
	if section.Status == "" {
		section.Status = resourceStatusUnknown
		section.Reason = "source_unavailable"
	}
	return section
}

func architectureFamily(architecture string) string {
	switch architecture {
	case "x86_64":
		return "x86"
	case "aarch64":
		return "arm64"
	}
	return ""
}

func mergeKeyVersions(target map[string]string, data *PackageData) {
	if data == nil {
		return
	}
	for name, version := range data.KeyVersions {
		if _, exists := target[name]; !exists {
			target[name] = version
		}
	}
}

func combineStates(items ...stateReason) (string, string) {
	allOK := true
	anyAvailable := false
	hasHardFailure := false
	for _, item := range items {
		if item.State != resourceStatusOK {
			allOK = false
		}
		if item.State == resourceStatusOK || item.State == resourceStatusPartial {
			anyAvailable = true
		}
		if item.State != resourceStatusOK && item.State != resourceStatusPartial && item.State != resourceStatusUnknown {
			hasHardFailure = true
		}
	}
	if allOK {
		return resourceStatusOK, ""
	}
	if anyAvailable {
		if hasHardFailure {
			return resourceStatusPartial, "degraded_sources"
		}
		for _, item := range items {
			if item.State == resourceStatusPartial {
				if item.Reason == "" {
					return resourceStatusPartial, "source_incomplete"
				}
				return resourceStatusPartial, item.Reason
			}
		}
		return resourceStatusPartial, "degraded_sources"
	}
	for _, wanted := range []string{resourceStatusMalformed, resourceStatusForbidden, resourceStatusUnsupported, resourceStatusPartial, resourceStatusUnknown} {
		for _, item := range items {
			if item.State == wanted {
				reason := item.Reason
				if reason == "" {
					reason = fixedReason(wanted)
				}
				return wanted, reason
			}
		}
	}
	return resourceStatusUnknown, "missing_observation"
}

func combinePackageStates(rpm, dpkg parsedObservation) (string, string) {
	rpmState, rpmReason := rpm.State, rpm.Reason
	dpkgState, dpkgReason := dpkg.State, dpkg.Reason
	if rpmState == "" {
		rpmState, rpmReason = resourceStatusUnknown, "missing_observation"
	}
	if dpkgState == "" {
		dpkgState, dpkgReason = resourceStatusUnknown, "missing_observation"
	}
	if rpmState == resourceStatusOK || dpkgState == resourceStatusOK {
		otherState := dpkgState
		if rpmState == resourceStatusOK {
			otherState = dpkgState
		} else {
			otherState = rpmState
		}
		if otherState == resourceStatusOK || otherState == resourceStatusUnknown {
			return resourceStatusOK, ""
		}
		return resourceStatusPartial, "degraded_sources"
	}
	if rpmState == resourceStatusPartial || dpkgState == resourceStatusPartial {
		if rpmState == resourceStatusPartial && rpmReason != "" {
			return resourceStatusPartial, rpmReason
		}
		if dpkgState == resourceStatusPartial && dpkgReason != "" {
			return resourceStatusPartial, dpkgReason
		}
		return resourceStatusPartial, "source_incomplete"
	}
	return combineStates(stateReason{rpmState, rpmReason}, stateReason{dpkgState, dpkgReason})
}

func buildResourcesOutput(results map[string]parsedObservation, ignored int) ResourcesOutput {
	get := func(key string) parsedObservation {
		value, ok := results[key]
		if !ok || value.State == "" {
			return parsedObservation{Key: key, State: resourceStatusUnknown, Reason: "missing_observation"}
		}
		return value
	}
	osRelease := get("os_release")
	uname := get("uname")
	lscpu := get("lscpu")
	meminfo := get("meminfo")
	lsblk := get("lsblk")
	lvm := get("lvm")
	df := get("df")
	ip := get("ip")
	route := get("route")
	systemctl := get("systemctl")
	rpm := get("rpm")
	dpkg := get("dpkg")
	ss := get("ss")
	lsmod := get("lsmod")

	osData, _ := osRelease.Data.(*OSReleaseData)
	unameData, _ := uname.Data.(*UnameData)
	lscpuData, _ := lscpu.Data.(*CPUData)
	unameArch := ""
	if unameData != nil && (uname.State == resourceStatusOK || uname.State == resourceStatusPartial || uname.State == resourceStatusUnsupported) {
		unameArch = unameData.Architecture
	}
	lscpuArch := ""
	if lscpuData != nil && (lscpu.State == resourceStatusOK || lscpu.State == resourceStatusPartial || lscpu.State == resourceStatusUnsupported) {
		lscpuArch = lscpuData.Architecture
	}
	conflict := unameArch != "" && lscpuArch != "" && unameArch != lscpuArch
	architecture := ""
	architectureSource := ""
	if !conflict {
		switch {
		case unameArch != "" && lscpuArch != "":
			architecture = unameArch
			architectureSource = "uname+lscpu"
		case unameArch != "":
			architecture = unameArch
			architectureSource = "uname"
		case lscpuArch != "":
			architecture = lscpuArch
			architectureSource = "lscpu"
		}
	}

	platform := Section[PlatformData]{}
	platform.Status, platform.Reason = combineStates(stateReason{osRelease.State, osRelease.Reason}, stateReason{uname.State, uname.Reason})
	if conflict {
		platform.Status = resourceStatusPartial
		platform.Reason = "architecture_conflict"
	}
	var distribution *DistributionData
	if osData != nil && (osData.ID != "" || osData.Name != "" || osData.Version != "") {
		distribution = &DistributionData{ID: osData.ID, Name: osData.Name, Version: osData.Version, Codename: osData.Codename}
	}
	if distribution != nil || architecture != "" {
		platform.Data = &PlatformData{
			Distribution:       distribution,
			Architecture:       architecture,
			ArchitectureFamily: architectureFamily(architecture),
			ArchitectureSource: architectureSource,
		}
	}

	cpu := Section[CPUData]{}
	var cpuData *CPUData
	if lscpuData != nil {
		copied := *lscpuData
		cpuData = &copied
	}
	switch {
	case conflict:
		cpu.Status = resourceStatusPartial
		cpu.Reason = "architecture_conflict"
		if cpuData == nil {
			cpuData = &CPUData{}
		}
		cpuData.Architecture = ""
		cpuData.ArchitectureFamily = ""
		cpuData.X86 = nil
		cpuData.ARM64 = nil
	case lscpu.State == resourceStatusOK:
		cpu.Status = resourceStatusOK
		if cpuData == nil && unameArch != "" {
			cpuData = &CPUData{Architecture: unameArch, ArchitectureFamily: architectureFamily(unameArch)}
		}
	default:
		if unameArch != "" {
			if cpuData == nil {
				cpuData = &CPUData{}
			}
			if cpuData.Architecture == "" {
				cpuData.Architecture = unameArch
				cpuData.ArchitectureFamily = architectureFamily(unameArch)
			}
		}
		if lscpu.State == resourceStatusUnknown && unameArch != "" {
			cpu.Status = resourceStatusPartial
			cpu.Reason = "lscpu_unknown"
		} else {
			cpu.Status = lscpu.State
			cpu.Reason = lscpu.Reason
		}
	}
	if cpuData != nil {
		switch cpuData.Architecture {
		case "x86_64":
			cpuData.ARM64 = nil
		case "aarch64":
			cpuData.X86 = nil
		default:
			cpuData.X86 = nil
			cpuData.ARM64 = nil
		}
		if !cpuData.hasData() {
			cpuData = nil
		}
	}
	cpu.Data = cpuData

	memory := sectionFrom[MemoryData](meminfo)
	kernelModules := sectionFrom[KernelModulesData](lsmod)

	lsblkSection := sectionFrom[LSBLKData](lsblk)
	lvmSection := sectionFrom[LVMData](lvm)
	dfSection := sectionFrom[DFData](df)
	storage := Section[StorageData]{}
	storage.Status, storage.Reason = combineStates(
		stateReason{lsblk.State, lsblk.Reason},
		stateReason{lvm.State, lvm.Reason},
		stateReason{df.State, df.Reason},
	)
	storage.Data = &StorageData{LSBLK: lsblkSection, LVM: lvmSection, DF: dfSection}

	interfaces := sectionFrom[InterfaceData](ip)
	routes := sectionFrom[RouteData](route)
	network := Section[NetworkData]{}
	network.Status, network.Reason = combineStates(stateReason{ip.State, ip.Reason}, stateReason{route.State, route.Reason})
	network.Data = &NetworkData{Interfaces: interfaces, Routes: routes}

	static := StaticResources{
		Platform:      platform,
		CPU:           cpu,
		Memory:        memory,
		Storage:       storage,
		Network:       network,
		KernelModules: kernelModules,
	}
	static.Status, static.Reason = combineSectionStatuses(
		stateReason{platform.Status, platform.Reason},
		stateReason{cpu.Status, cpu.Reason},
		stateReason{memory.Status, memory.Reason},
		stateReason{storage.Status, storage.Reason},
		stateReason{network.Status, network.Reason},
		stateReason{kernelModules.Status, kernelModules.Reason},
	)

	kernel := Section[KernelData]{Status: uname.State, Reason: uname.Reason}
	if unameData != nil && unameData.Release != "" {
		kernel.Data = &KernelData{Release: unameData.Release}
	}
	rpmSection := sectionFrom[PackageData](rpm)
	dpkgSection := sectionFrom[PackageData](dpkg)
	packages := Section[PackagesData]{}
	packages.Status, packages.Reason = combinePackageStates(rpm, dpkg)
	mergedVersions := map[string]string{}
	if rpm.State == resourceStatusOK || rpm.State == resourceStatusPartial {
		mergeKeyVersions(mergedVersions, rpmSection.Data)
	}
	if dpkg.State == resourceStatusOK || dpkg.State == resourceStatusPartial {
		mergeKeyVersions(mergedVersions, dpkgSection.Data)
	}
	packages.Data = &PackagesData{RPM: rpmSection, DPKG: dpkgSection, KeyVersions: mergedVersions}
	services := sectionFrom[ServicesData](systemctl)
	listeners := sectionFrom[ListenersData](ss)

	dynamic := DynamicResources{
		Kernel:    kernel,
		Packages:  packages,
		Services:  services,
		Listeners: listeners,
	}
	dynamic.Status, dynamic.Reason = combineSectionStatuses(
		stateReason{kernel.Status, kernel.Reason},
		stateReason{packages.Status, packages.Reason},
		stateReason{services.Status, services.Reason},
		stateReason{listeners.Status, listeners.Reason},
	)

	overallStatus, overallReason := combineSectionStatuses(
		stateReason{static.Status, static.Reason},
		stateReason{dynamic.Status, dynamic.Reason},
	)

	degradations := make([]Degradation, 0)
	addDegradation := func(section string, item stateReason) {
		if item.State != resourceStatusOK {
			degradations = append(degradations, Degradation{Section: section, Status: item.State, Reason: item.Reason})
		}
	}
	addDegradation("static.platform", stateReason{platform.Status, platform.Reason})
	addDegradation("static.cpu", stateReason{cpu.Status, cpu.Reason})
	addDegradation("static.memory", stateReason{memory.Status, memory.Reason})
	addDegradation("static.storage", stateReason{storage.Status, storage.Reason})
	addDegradation("static.network", stateReason{network.Status, network.Reason})
	addDegradation("static.kernel_modules", stateReason{kernelModules.Status, kernelModules.Reason})
	addDegradation("dynamic.kernel", stateReason{kernel.Status, kernel.Reason})
	addDegradation("dynamic.packages", stateReason{packages.Status, packages.Reason})
	addDegradation("dynamic.services", stateReason{services.Status, services.Reason})
	addDegradation("dynamic.listeners", stateReason{listeners.Status, listeners.Reason})

	evidence := make([]string, 0, len(resourceSources))
	sources := make([]SourceEvidence, 0, len(resourceSources))
	for _, spec := range resourceSources {
		item := get(spec.Key)
		id := "obs:" + spec.Key
		evidence = append(evidence, id)
		sources = append(sources, SourceEvidence{
			ID:       id,
			Source:   spec.Key,
			Status:   item.State,
			Reason:   item.Reason,
			Bytes:    item.Bytes,
			ReadOnly: true,
		})
	}
	objects := []ResourceObject{{
		ObjectType: "os",
		ModuleID:   "os",
		Status:     overallStatus,
		Static:     static,
		Dynamic:    dynamic,
	}}
	return ResourcesOutput{
		Status:              overallStatus,
		Reason:              overallReason,
		Objects:             objects,
		Relations:           []any{},
		Evidence:            evidence,
		Static:              static,
		Dynamic:             dynamic,
		Sources:             sources,
		Degradations:        degradations,
		IgnoredObservations: ignored,
	}
}

func combineSectionStatuses(items ...stateReason) (string, string) {
	return combineStates(items...)
}

func (d *CPUData) hasData() bool {
	if d == nil {
		return false
	}
	return d.Architecture != "" || d.Vendor != "" || d.Model != "" ||
		d.LogicalCPUs != nil || d.Sockets != nil || d.CoresPerSocket != nil ||
		d.ThreadsPerCore != nil || d.TotalCores != nil || d.NUMANodes != nil ||
		d.X86 != nil || d.ARM64 != nil || len(d.MissingFields) > 0
}
