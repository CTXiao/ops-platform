package backend

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	capapi "ops-platform/platform/core/api/capabilities"
)

// All fixture values below are synthetic and use reserved/example identifiers.
// No production BMC response, address, serial number or credential is present.
const (
	redfishFixtureUser        = "synthetic-bmc-user"
	redfishFixturePassword    = "synthetic-bmc-password-not-real"
	redfishFixtureCredID      = "credential-ref-synthetic-001"
	redfishFixtureRawSentinel = "SYNTHETIC-RAW-BODY-SENTINEL"
	redfishFixtureTokenCanary = "SYNTHETIC-TOKEN-CANARY"
)

func redfishFixtureAuthorization() string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(redfishFixtureUser+":"+redfishFixturePassword))
}

type redfishFixtureFirmware struct {
	id         string
	name       string
	version    string
	updateable bool
}

type redfishFixtureProfile struct {
	redfishVersion     string
	managerID          string
	managerName        string
	managerVendor      string
	managerModel       string
	managerFirmware    string
	systemID           string
	systemName         string
	systemVendor       string
	systemModel        string
	biosVersion        string
	chassisID          string
	chassisName        string
	chassisVendor      string
	chassisModel       string
	chassisType        string
	cpuModel           string
	processorCount     int
	totalCores         int
	totalThreads       int
	memoryGiB          int
	includeThermal     bool
	includeNetAdapters bool
	includeSystemPCIe  bool
	includeChassisPCIe bool
	firmware           []redfishFixtureFirmware
}

var redfishHDMProfile = redfishFixtureProfile{
	redfishVersion: "1.5.0", managerID: "1", managerName: "Synthetic HDM Manager",
	managerVendor: "H3C", managerModel: "HDM", managerFirmware: "sim-hdm-1.5.0",
	systemID: "1", systemName: "Synthetic HDM Host", systemVendor: "H3C",
	systemModel: "Synthetic Rack Server HDM", biosVersion: "sim-bios-hdm-1.0",
	chassisID: "1", chassisName: "Synthetic HDM Chassis", chassisVendor: "H3C",
	chassisModel: "Synthetic Chassis HDM", chassisType: "RackMount",
	cpuModel: "Synthetic x86 CPU HDM", processorCount: 2, totalCores: 32, totalThreads: 64, memoryGiB: 64,
	includeThermal: true, includeNetAdapters: true, includeSystemPCIe: true,
	firmware: []redfishFixtureFirmware{
		{id: "FW-BMC", name: "BMC Firmware", version: "sim-hdm-1.5.0", updateable: true},
		{id: "FW-BIOS", name: "BIOS Firmware", version: "sim-bios-hdm-1.0", updateable: true},
	},
}

var redfishIBMC3Profile = redfishFixtureProfile{
	redfishVersion: "1.0.2", managerID: "iBMC", managerName: "Synthetic iBMC3 Manager",
	managerVendor: "Huawei", managerModel: "iBMC3", managerFirmware: "sim-ibmc3-1.0.2",
	systemID: "1", systemName: "Synthetic iBMC3 Host", systemVendor: "Huawei",
	systemModel: "Synthetic Server iBMC3", biosVersion: "sim-bios-ibmc-2.0",
	chassisID: "1", chassisName: "Synthetic iBMC3 Chassis", chassisVendor: "Huawei",
	chassisModel: "Synthetic Chassis iBMC3", chassisType: "RackMount",
	cpuModel: "Synthetic ARM CPU iBMC3", processorCount: 2, totalCores: 48, totalThreads: 96, memoryGiB: 128,
	includeChassisPCIe: true,
	firmware: []redfishFixtureFirmware{
		{id: "FW-BMC", name: "iBMC Firmware", version: "sim-ibmc3-1.0.2", updateable: true},
		{id: "FW-BIOS", name: "BIOS Firmware", version: "sim-bios-ibmc-2.0", updateable: true},
		{id: "FW-NIC", name: "NIC Firmware", version: "sim-nic-9.9", updateable: false},
	},
}

func redfishCollectionJSON(memberPaths ...string) string {
	members := make([]string, 0, len(memberPaths))
	for _, path := range memberPaths {
		members = append(members, "{\"@odata.id\":"+strconv.Quote(path)+"}")
	}
	return "{\"Members\":[" + strings.Join(members, ",") + "],\"Members@odata.count\":" + strconv.Itoa(len(memberPaths)) + "}"
}

func redfishFixtureRoutes(profile redfishFixtureProfile) map[string]string {
	routes := map[string]string{}
	managerBase := "/redfish/v1/Managers/" + profile.managerID
	systemBase := "/redfish/v1/Systems/" + profile.systemID
	chassisBase := "/redfish/v1/Chassis/" + profile.chassisID

	actionsSentinel := "\"Actions\":{\"#Synthetic.ResetAction\":{\"target\":\"/redfish/v1/Actions/Synthetic.Reset\",\"@Redfish.ActionInfo\":\"/redfish/v1/ActionInfo/Synthetic.Reset\"}}"

	routes["/redfish/v1/"] = fmt.Sprintf(`{
		"@odata.id": "/redfish/v1/",
		"Id": "RootService",
		"Name": "Synthetic Redfish Service Root",
		"RedfishVersion": %q,
		"Oem": {"FixtureSentinel": %q},
		"Managers": {"@odata.id": "/redfish/v1/Managers"},
		"Systems": {"@odata.id": "/redfish/v1/Systems"},
		"Chassis": {"@odata.id": "/redfish/v1/Chassis"},
		"UpdateService": {"@odata.id": "/redfish/v1/UpdateService"},
		"Links": {"Sessions": {"@odata.id": "/redfish/v1/SessionService/Sessions"}},
		%s
	}`, profile.redfishVersion, redfishFixtureRawSentinel, actionsSentinel)

	routes["/redfish/v1/Managers"] = redfishCollectionJSON(managerBase)
	routes[managerBase] = fmt.Sprintf(`{
		"@odata.id": %q, "Id": %q, "Name": %q, "ManagerType": "BMC",
		"Manufacturer": %q, "Model": %q, "FirmwareVersion": %q,
		"Oem": {"FixtureSentinel": %q},
		"Status": {"State": "Enabled", "Health": "OK"},
		"LogServices": {"@odata.id": %q},
		"Links": {
			"ManagerForServers": [{"@odata.id": %q}],
			"ManagerForChassis": [{"@odata.id": %q}]
		},
		%s
	}`, managerBase, profile.managerID, profile.managerName, profile.managerVendor, profile.managerModel,
		profile.managerFirmware, redfishFixtureRawSentinel, managerBase+"/LogServices", systemBase, chassisBase, actionsSentinel)

	systemPCIe := ""
	if profile.includeSystemPCIe {
		systemPCIe = fmt.Sprintf("\"PCIeDevices\":[{\"@odata.id\":%q}],", chassisBase+"/PCIeDevices/GPU1")
	}
	routes["/redfish/v1/Systems"] = redfishCollectionJSON(systemBase)
	routes[systemBase] = fmt.Sprintf(`{
		"@odata.id": %q, "Id": %q, "Name": %q, "SystemType": "Physical",
		"Manufacturer": %q, "Model": %q, "BiosVersion": %q,
		"PowerState": "On", "Status": {"State": "Enabled", "Health": "OK"},
		"ProcessorSummary": {
			"Count": %d, "Model": %q, "TotalCores": %d, "TotalThreads": %d,
			"Status": {"State": "Enabled", "Health": "OK"}
		},
		"MemorySummary": {
			"TotalSystemMemoryGiB": %d,
			"Status": {"State": "Enabled", "Health": "OK"}
		},
		"Processors": {"@odata.id": %q},
		"Memory": {"@odata.id": %q},
		"Storage": {"@odata.id": %q},
		"EthernetInterfaces": {"@odata.id": %q},
		"LogServices": {"@odata.id": %q},
		%s
		"Links": {"ManagedBy": [{"@odata.id": %q}]},
		"Oem": {"FixtureSentinel": %q},
		%s
	}`, systemBase, profile.systemID, profile.systemName, profile.systemVendor, profile.systemModel, profile.biosVersion,
		profile.processorCount, profile.cpuModel, profile.totalCores, profile.totalThreads, profile.memoryGiB,
		systemBase+"/Processors", systemBase+"/Memory", systemBase+"/Storage", systemBase+"/EthernetInterfaces",
		systemBase+"/LogServices", systemPCIe, managerBase, redfishFixtureRawSentinel, actionsSentinel)

	processorMembers := make([]string, 0, profile.processorCount)
	for index := 0; index < profile.processorCount; index++ {
		processorPath := fmt.Sprintf("%s/Processors/P%d", systemBase, index)
		processorMembers = append(processorMembers, processorPath)
		routes[processorPath] = fmt.Sprintf(`{
			"@odata.id": %q, "Id": "P%d", "Socket": "CPU%d", "Model": %q,
			"Manufacturer": "Synthetic CPU Vendor",
			"TotalCores": %d, "TotalThreads": %d, "MaxSpeedMHz": 3000,
			"Status": {"State": "Enabled", "Health": "OK"}
		}`, processorPath, index, index, profile.cpuModel, profile.totalCores/profile.processorCount,
			profile.totalThreads/profile.processorCount)
	}
	routes[systemBase+"/Processors"] = redfishCollectionJSON(processorMembers...)

	memoryMembers := []string{systemBase + "/Memory/DIMM0", systemBase + "/Memory/DIMM1"}
	for index, memoryPath := range memoryMembers {
		routes[memoryPath] = fmt.Sprintf(`{
			"@odata.id": %q, "Id": "DIMM%d", "Manufacturer": "Synthetic Memory Vendor",
			"MemoryDeviceType": "DDR4", "CapacityMiB": %d, "OperatingSpeedMhz": 2933, "RankCount": 2,
			"Status": {"State": "Enabled", "Health": "OK"}
		}`, memoryPath, index, profile.memoryGiB*1024/len(memoryMembers))
	}
	routes[systemBase+"/Memory"] = redfishCollectionJSON(memoryMembers...)

	storagePath := systemBase + "/Storage/RAID.0"
	drivePath := chassisBase + "/Drives/D0"
	routes[systemBase+"/Storage"] = redfishCollectionJSON(storagePath)
	routes[storagePath] = fmt.Sprintf(`{
		"@odata.id": %q, "Id": "RAID.0", "Name": "Synthetic Storage Controller",
		"Status": {"State": "Enabled", "Health": "OK"},
		"StorageControllers": [{
			"MemberId": "0", "Name": "Synthetic RAID", "Manufacturer": "Synthetic Storage Vendor",
			"Model": "RAID-100", "FirmwareVersion": "sim-raid-fw-1",
			"Status": {"State": "Enabled", "Health": "OK"}
		}],
		"Drives": [{"@odata.id": %q}]
	}`, storagePath, drivePath)
	routes[drivePath] = fmt.Sprintf(`{
		"@odata.id": %q, "Id": "D0", "Name": "Synthetic Drive 0",
		"Manufacturer": "Synthetic Drive Vendor", "Model": "SSD-480",
		"MediaType": "SSD", "Protocol": "SAS", "CapacityBytes": 480103981056,
		"Status": {"State": "Enabled", "Health": "OK"}
	}`, drivePath)

	ethernetPath := systemBase + "/EthernetInterfaces/NIC1"
	routes[systemBase+"/EthernetInterfaces"] = redfishCollectionJSON(ethernetPath)
	routes[ethernetPath] = fmt.Sprintf(`{
		"@odata.id": %q, "Id": "NIC1", "Name": "Synthetic Ethernet Interface",
		"LinkStatus": "LinkUp", "SpeedMbps": 1000,
		"Status": {"State": "Enabled", "Health": "OK"}
	}`, ethernetPath)

	chassisPCIe := ""
	if profile.includeChassisPCIe {
		chassisPCIe = fmt.Sprintf("\"PCIeDevices\":{\"@odata.id\":%q},", chassisBase+"/PCIeDevices")
	}
	thermalField := ""
	if profile.includeThermal {
		thermalField = fmt.Sprintf("\"Thermal\": {\"@odata.id\": %q},", chassisBase+"/Thermal")
	}
	adapterField := ""
	if profile.includeNetAdapters {
		adapterField = fmt.Sprintf("\"NetworkAdapters\": {\"@odata.id\": %q},", chassisBase+"/NetworkAdapters")
	}
	routes["/redfish/v1/Chassis"] = redfishCollectionJSON(chassisBase)
	routes[chassisBase] = fmt.Sprintf(`{
		"@odata.id": %q, "Id": %q, "Name": %q, "ChassisType": %q,
		"Manufacturer": %q, "Model": %q, "PowerState": "On",
		"Status": {"State": "Enabled", "Health": "OK"},
		"Links": {
			"ComputerSystems": [{"@odata.id": %q}],
			"ManagedBy": [{"@odata.id": %q}],
			"Contains": [{"@odata.id": %q}]
		},
		"Power": {"@odata.id": %q},
		%s
		"Sensors": {"@odata.id": %q},
		%s
		"LogServices": {"@odata.id": %q},
		%s
		"Oem": {"FixtureSentinel": %q},
		%s
	}`, chassisBase, profile.chassisID, profile.chassisName, profile.chassisType, profile.chassisVendor,
		profile.chassisModel, systemBase, managerBase, systemBase, chassisBase+"/Power", thermalField,
		chassisBase+"/Sensors", adapterField, chassisBase+"/LogServices", chassisPCIe,
		redfishFixtureRawSentinel, actionsSentinel)

	routes[chassisBase+"/Power"] = fmt.Sprintf(`{
		"@odata.id": %q, "Id": "Power", "Name": "Synthetic Power",
		"PowerControl": [{
			"MemberId": "0", "Name": "Synthetic System Power Control",
			"PowerConsumedWatts": 120.5, "PowerCapacityWatts": 800,
			"PowerLimit": {"LimitInWatts": 700},
			"Status": {"State": "Enabled", "Health": "OK"}
		}],
		"PowerSupplies": [{
			"MemberId": "PSU0", "Name": "Synthetic PSU 0",
			"Manufacturer": "Synthetic Power Vendor", "Model": "PSU-800",
			"FirmwareVersion": "sim-psu-fw-1", "PowerSupplyType": "AC",
			"CapacityWatts": 800, "LastPowerOutputWatts": 120.5,
			"Status": {"State": "Enabled", "Health": "OK"}
		}]
	}`, chassisBase+"/Power")

	if profile.includeThermal {
		routes[chassisBase+"/Thermal"] = fmt.Sprintf(`{
			"@odata.id": %q, "Id": "Thermal", "Name": "Synthetic Thermal",
			"Temperatures": [{
				"MemberId": "0", "Name": "Synthetic Inlet", "ReadingCelsius": 25,
				"Status": {"State": "Enabled", "Health": "OK"}
			}],
			"Fans": [{
				"MemberId": "Fan0", "Name": "Synthetic Fan 0", "Reading": 2400, "ReadingUnits": "RPM",
				"Status": {"State": "Enabled", "Health": "OK"}
			}]
		}`, chassisBase+"/Thermal")
	}

	sensorMembers := []string{chassisBase + "/Sensors/InletTemp", chassisBase + "/Sensors/PowerWatts"}
	routes[chassisBase+"/Sensors"] = redfishCollectionJSON(sensorMembers...)
	routes[chassisBase+"/Sensors/InletTemp"] = fmt.Sprintf(`{
		"@odata.id": %q, "Id": "InletTemp", "Name": "Synthetic Inlet Temperature",
		"ReadingType": "Temperature", "ReadingUnits": "Cel", "Reading": 25.5,
		"Status": {"State": "Enabled", "Health": "OK"}
	}`, sensorMembers[0])
	routes[chassisBase+"/Sensors/PowerWatts"] = fmt.Sprintf(`{
		"@odata.id": %q, "Id": "PowerWatts", "Name": "Synthetic Power Sensor",
		"ReadingType": "Power", "ReadingUnits": "W", "Reading": 120.5,
		"Status": {"State": "Enabled", "Health": "OK"}
	}`, sensorMembers[1])

	if profile.includeNetAdapters {
		adapterPath := chassisBase + "/NetworkAdapters/NIC1"
		routes[chassisBase+"/NetworkAdapters"] = redfishCollectionJSON(adapterPath)
		routes[adapterPath] = fmt.Sprintf(`{
			"@odata.id": %q, "Id": "NIC1", "Name": "Synthetic Network Adapter",
			"Manufacturer": "Synthetic Network Vendor", "Model": "NIC-10G",
			"Status": {"State": "Enabled", "Health": "OK"}
		}`, adapterPath)
	}

	if profile.includeSystemPCIe {
		pciePath := chassisBase + "/PCIeDevices/GPU1"
		routes[pciePath] = fmt.Sprintf(`{
			"@odata.id": %q, "Id": "GPU1", "Name": "Synthetic PCIe GPU",
			"Manufacturer": "Synthetic PCIe Vendor", "Model": "GPU-100", "DeviceType": "Accelerator",
			"PCIeInterface": {"MaxPCIeType": "Gen4", "MaxLanes": 16},
			"Status": {"State": "Enabled", "Health": "OK"}
		}`, pciePath)
	}
	if profile.includeChassisPCIe {
		collectionPath := chassisBase + "/PCIeDevices"
		nicPath := collectionPath + "/NIC1"
		nvmePath := collectionPath + "/NVMe1"
		routes[collectionPath] = redfishCollectionJSON(nicPath, nvmePath)
		routes[nicPath] = fmt.Sprintf(`{
			"@odata.id": %q, "Id": "NIC1", "Name": "Synthetic PCIe NIC",
			"Manufacturer": "Synthetic PCIe Vendor", "Model": "NIC-10G", "DeviceType": "NetworkController",
			"PCIeInterface": {"MaxPCIeType": "Gen3", "MaxLanes": 8},
			"Status": {"State": "Enabled", "Health": "OK"}
		}`, nicPath)
		routes[nvmePath] = fmt.Sprintf(`{
			"@odata.id": %q, "Id": "NVMe1", "Name": "Synthetic PCIe NVMe",
			"Manufacturer": "Synthetic PCIe Vendor", "Model": "NVMe-1", "DeviceType": "StorageController",
			"PCIeInterface": {"MaxPCIeType": "Gen4", "MaxLanes": 4},
			"Status": {"State": "Enabled", "Health": "OK"}
		}`, nvmePath)
	}

	routes["/redfish/v1/UpdateService"] = fmt.Sprintf(`{
		"@odata.id": "/redfish/v1/UpdateService", "Id": "UpdateService", "Name": "Synthetic Update Service",
		"ServiceEnabled": true,
		"FirmwareInventory": {"@odata.id": "/redfish/v1/UpdateService/FirmwareInventory"},
		%s
	}`, actionsSentinel)
	firmwareMembers := make([]string, 0, len(profile.firmware))
	for _, item := range profile.firmware {
		path := "/redfish/v1/UpdateService/FirmwareInventory/" + item.id
		firmwareMembers = append(firmwareMembers, path)
		routes[path] = fmt.Sprintf(`{
			"@odata.id": %q, "Id": %q, "Name": %q, "Version": %q, "Updateable": %t,
			"Status": {"State": "Enabled", "Health": "OK"},
			"Actions": {"#FirmwareInventory.Update": {"target": "/redfish/v1/UpdateService/Actions/UpdateService.SimpleUpdate"}}
		}`, path, item.id, item.name, item.version, item.updateable)
	}
	routes["/redfish/v1/UpdateService/FirmwareInventory"] = redfishCollectionJSON(firmwareMembers...)
	return routes
}

type redfishFixtureServer struct {
	server         *httptest.Server
	certPEM        string
	expectedAuth   string
	mu             sync.Mutex
	methods        []string
	paths          []string
	requestURIs    []string
	authorizations []string
}

func startRedfishFixtureServer(t *testing.T, routes map[string]string, expectedAuth string, denied map[string]int) *redfishFixtureServer {
	t.Helper()
	fixture := &redfishFixtureServer{expectedAuth: expectedAuth}
	fixture.server = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fixture.mu.Lock()
		fixture.methods = append(fixture.methods, r.Method)
		fixture.paths = append(fixture.paths, r.URL.Path)
		fixture.requestURIs = append(fixture.requestURIs, r.URL.RequestURI())
		fixture.authorizations = append(fixture.authorizations, r.Header.Get("Authorization"))
		fixture.mu.Unlock()
		writeSyntheticJSON := func(status int, body string) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
		}
		if r.Method != http.MethodGet {
			writeSyntheticJSON(http.StatusMethodNotAllowed, "{\"error\":\"synthetic fixture accepts GET only\"}")
			return
		}
		if status, ok := denied[r.URL.Path]; ok {
			writeSyntheticJSON(status, "{\"error\":{\"message\":\""+redfishFixtureRawSentinel+"\",\"token\":\""+redfishFixtureTokenCanary+"\"}}")
			return
		}
		if expectedAuth != "" && r.Header.Get("Authorization") != expectedAuth {
			writeSyntheticJSON(http.StatusUnauthorized, "{\"error\":{\"message\":\"synthetic unauthorized\",\"token\":\""+redfishFixtureTokenCanary+"\"}}")
			return
		}
		body, ok := routes[r.URL.RequestURI()]
		if !ok {
			body, ok = routes[r.URL.Path]
		}
		if !ok {
			writeSyntheticJSON(http.StatusNotFound, "{\"error\":{\"message\":\""+redfishFixtureRawSentinel+"\"}}")
			return
		}
		writeSyntheticJSON(http.StatusOK, body)
	}))
	fixture.server.StartTLS()
	t.Cleanup(fixture.server.Close)
	certificate := fixture.server.Certificate()
	fixture.certPEM = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certificate.Raw}))
	return fixture
}

func (f *redfishFixtureServer) recorded() (methods, paths, requestURIs, authorizations []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.methods...), append([]string(nil), f.paths...), append([]string(nil), f.requestURIs...), append([]string(nil), f.authorizations...)
}

type redfishFixtureResolver struct {
	id     string
	fields map[string]string
	err    error
	calls  int
}

func (r *redfishFixtureResolver) Resolve(_ context.Context, credentialID string) (capapi.CredentialMaterial, error) {
	r.calls++
	if r.err != nil {
		return capapi.CredentialMaterial{}, r.err
	}
	if credentialID != r.id {
		return capapi.CredentialMaterial{}, errors.New("synthetic credential not found")
	}
	return capapi.CredentialMaterial{
		ID: credentialID, TypeID: "ipmi", Fields: r.fields, SecretFields: []string{"password"},
	}, nil
}

func newRedfishFixtureResolver() *redfishFixtureResolver {
	return &redfishFixtureResolver{id: redfishFixtureCredID, fields: map[string]string{
		"username": redfishFixtureUser, "password": redfishFixturePassword,
	}}
}

func redfishInputJSON(t *testing.T, fields map[string]any) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(fields)
	if err != nil {
		t.Fatalf("marshal redfish input: %v", err)
	}
	return raw
}

func redfishMutateRoute(t *testing.T, routes map[string]string, path string, mutate func(map[string]any)) {
	t.Helper()
	raw, ok := routes[path]
	if !ok {
		t.Fatalf("fixture route %s is missing", path)
	}
	var document map[string]any
	if err := json.Unmarshal([]byte(raw), &document); err != nil {
		t.Fatalf("decode fixture route %s: %v", path, err)
	}
	mutate(document)
	encoded, err := json.Marshal(document)
	if err != nil {
		t.Fatalf("encode fixture route %s: %v", path, err)
	}
	routes[path] = string(encoded)
}

type redfishProgressRecorder struct{ messages []string }

func (r *redfishProgressRecorder) report(_ int, message string) {
	r.messages = append(r.messages, message)
}

func (r *redfishProgressRecorder) joined() string { return strings.Join(r.messages, "\n") }
