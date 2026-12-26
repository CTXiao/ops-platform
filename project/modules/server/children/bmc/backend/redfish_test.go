package backend

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

func redfishGenerateUnrelatedCertPEM(t *testing.T) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate unrelated key: %v", err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(4242),
		Subject:      pkix.Name{CommonName: "unrelated.synthetic.invalid"},
		DNSNames:     []string{"unrelated.synthetic.invalid"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create unrelated certificate: %v", err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

func redfishCertPEM(t *testing.T, server *httptest.Server) string {
	t.Helper()
	certificate := server.Certificate()
	if certificate == nil {
		t.Fatal("TLS test server has no certificate")
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certificate.Raw}))
}

func redfishMarshalString(t *testing.T, value any) string {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal value: %v", err)
	}
	return string(raw)
}

func redfishAssertNoLeak(t *testing.T, label string, text string, secrets ...string) {
	t.Helper()
	for _, secret := range secrets {
		if secret != "" && strings.Contains(text, secret) {
			t.Fatalf("%s leaked forbidden synthetic secret %q", label, secret)
		}
	}
}

func redfishObjectsOfType(inventory *RedfishInventory, kind string) []RedfishObject {
	out := make([]RedfishObject, 0)
	for _, object := range inventory.Objects {
		if object.Type == kind {
			out = append(out, object)
		}
	}
	return out
}

func redfishFindObject(t *testing.T, inventory *RedfishInventory, kind string) RedfishObject {
	t.Helper()
	objects := redfishObjectsOfType(inventory, kind)
	if len(objects) == 0 {
		t.Fatalf("inventory has no object of type %q; types present: %v", kind, func() []string {
			types := make([]string, 0, len(inventory.Objects))
			for _, object := range inventory.Objects {
				types = append(types, object.Type)
			}
			return types
		}())
	}
	return objects[0]
}

func redfishHasRelation(inventory *RedfishInventory, kind, sourcePrefix, targetPrefix string) bool {
	for _, relation := range inventory.Relations {
		if relation.Kind == kind && strings.HasPrefix(relation.Source, sourcePrefix) && strings.HasPrefix(relation.Target, targetPrefix) {
			return true
		}
	}
	return false
}

func redfishFindExactRelation(inventory *RedfishInventory, kind, source, target string) (RedfishRelation, bool) {
	for _, relation := range inventory.Relations {
		if relation.Kind == kind && relation.Source == source && relation.Target == target {
			return relation, true
		}
	}
	return RedfishRelation{}, false
}

func redfishFirmwareAttributesByID(t *testing.T, inventory *RedfishInventory) map[string]RedfishFirmware {
	t.Helper()
	result := map[string]RedfishFirmware{}
	for _, object := range redfishObjectsOfType(inventory, "firmware") {
		attributes, ok := object.Attributes.(RedfishFirmware)
		if !ok {
			t.Fatalf("firmware attributes type = %T", object.Attributes)
		}
		result[attributes.ID] = attributes
	}
	return result
}

func redfishIssuesContain(inventory *RedfishInventory, code, resourceContains string) bool {
	for _, issue := range inventory.Issues {
		if issue.Code == code && (resourceContains == "" || strings.Contains(issue.Resource, resourceContains)) {
			return true
		}
	}
	return false
}

func redfishRunFixture(t *testing.T, handler *RedfishHandler, fixture *redfishFixtureServer, input map[string]any, resolver *redfishFixtureResolver, progress *redfishProgressRecorder) (capapi.Result, error) {
	t.Helper()
	if resolver == nil {
		resolver = newRedfishFixtureResolver()
	}
	if progress == nil {
		progress = &redfishProgressRecorder{}
	}
	return handler.Handle(context.Background(), capapi.Request{
		ExecutionID: "exec-synthetic",
		Input:       redfishInputJSON(t, input),
		Credentials: resolver,
		Progress:    progress.report,
	})
}

func TestRedfishHDMInventorySuccessNormalizesSyntheticGETResponses(t *testing.T) {
	fixture := startRedfishFixtureServer(t, redfishFixtureRoutes(redfishHDMProfile), redfishFixtureAuthorization(), nil)
	handler := NewRedfishHandler()
	progress := &redfishProgressRecorder{}
	resolver := newRedfishFixtureResolver()
	result, err := redfishRunFixture(t, handler, fixture, map[string]any{
		"base_url":      fixture.server.URL,
		"credential_id": redfishFixtureCredID,
		"tls":           map[string]any{"ca_pem": fixture.certPEM},
	}, resolver, progress)
	if err != nil {
		t.Fatalf("Handle returned error: %v", err)
	}
	inventory, ok := result.Output.(*RedfishInventory)
	if !ok {
		t.Fatalf("output type = %T", result.Output)
	}
	if inventory.Status != RedfishStatusComplete {
		t.Fatalf("status = %q, issues = %+v", inventory.Status, inventory.Issues)
	}
	if len(inventory.Issues) != 0 {
		t.Fatalf("unexpected issues: %+v", inventory.Issues)
	}
	if inventory.RedfishVersion != "1.5.0" {
		t.Fatalf("RedfishVersion = %q", inventory.RedfishVersion)
	}
	if inventory.Target != fixture.server.URL+"/redfish/v1/" {
		t.Fatalf("target = %q", inventory.Target)
	}

	managerObject := redfishFindObject(t, inventory, "bmc_manager")
	if managerObject.Observation != "mixed" || managerObject.Status != RedfishStatusComplete {
		t.Fatalf("manager observation/status = %q/%q", managerObject.Observation, managerObject.Status)
	}
	manager, ok := managerObject.Attributes.(RedfishManager)
	if !ok {
		t.Fatalf("manager attributes type = %T", managerObject.Attributes)
	}
	if manager.Manufacturer != "H3C" || manager.Model != "HDM" || manager.FirmwareVersion != "sim-hdm-1.5.0" {
		t.Fatalf("manager identity = %+v", manager)
	}
	if manager.FirmwareVersion == "unknown" || manager.Status.Health != "OK" {
		t.Fatalf("manager status = %+v", manager.Status)
	}
	if managerObject.FieldSemantics["manufacturer"] != "static" || managerObject.FieldSemantics["status"] != "runtime" {
		t.Fatalf("manager field semantics = %+v", managerObject.FieldSemantics)
	}

	systemObject := redfishFindObject(t, inventory, "system")
	if systemObject.Observation != "mixed" || systemObject.Status != RedfishStatusComplete {
		t.Fatalf("system observation/status = %q/%q, missing=%v", systemObject.Observation, systemObject.Status, systemObject.MissingFields)
	}
	system, ok := systemObject.Attributes.(RedfishSystem)
	if !ok {
		t.Fatalf("system attributes type = %T", systemObject.Attributes)
	}
	if system.Manufacturer != "H3C" || system.Model != "Synthetic Rack Server HDM" || system.BIOSVersion != "sim-bios-hdm-1.0" || system.PowerState != "On" {
		t.Fatalf("system identity = %+v", system)
	}
	if system.ProcessorSummary.Count != (KnownInt{Value: 2, Known: true}) ||
		system.ProcessorSummary.TotalCores != (KnownInt{Value: 32, Known: true}) ||
		system.ProcessorSummary.TotalThreads != (KnownInt{Value: 64, Known: true}) ||
		system.ProcessorSummary.Model != "Synthetic x86 CPU HDM" ||
		system.ProcessorSummary.Completeness != RedfishStatusComplete {
		t.Fatalf("processor summary = %+v", system.ProcessorSummary)
	}
	if system.MemorySummary.TotalSystemMemoryGiB != (KnownFloat{Value: 64, Known: true}) || system.MemorySummary.Completeness != RedfishStatusComplete {
		t.Fatalf("memory summary = %+v", system.MemorySummary)
	}
	if systemObject.FieldSemantics["power_state"] != "runtime" || systemObject.FieldSemantics["processor_summary"] != "mixed" {
		t.Fatalf("system field semantics = %+v", systemObject.FieldSemantics)
	}

	chassisObject := redfishFindObject(t, inventory, "chassis")
	chassis, ok := chassisObject.Attributes.(RedfishChassis)
	if !ok {
		t.Fatalf("chassis attributes type = %T", chassisObject.Attributes)
	}
	if chassis.ChassisType != "RackMount" || chassis.Manufacturer != "H3C" || chassis.Model != "Synthetic Chassis HDM" {
		t.Fatalf("chassis identity = %+v", chassis)
	}
	if len(chassis.MemberLinks.ComputerSystems) != 1 || chassis.MemberLinks.ComputerSystems[0] != "/redfish/v1/Systems/1" {
		t.Fatalf("chassis member links = %+v", chassis.MemberLinks)
	}
	if len(chassis.MemberLinks.ManagedBy) != 1 || chassis.MemberLinks.ManagedBy[0] != "/redfish/v1/Managers/1" {
		t.Fatalf("chassis managed_by links = %+v", chassis.MemberLinks)
	}

	firmwareObjects := redfishObjectsOfType(inventory, "firmware")
	if len(firmwareObjects) != 2 {
		t.Fatalf("firmware count = %d, want 2", len(firmwareObjects))
	}
	versions := map[string]string{}
	for _, object := range firmwareObjects {
		attributes, ok := object.Attributes.(RedfishFirmware)
		if !ok {
			t.Fatalf("firmware attributes type = %T", object.Attributes)
		}
		versions[attributes.ID] = attributes.Version
		if attributes.Ownership != "unknown" || len(attributes.ManagerRefs) != 0 {
			t.Fatalf("firmware %s has no explicit manager reference but ownership=%q refs=%v", attributes.ID, attributes.Ownership, attributes.ManagerRefs)
		}
	}
	if versions["FW-BMC"] != "sim-hdm-1.5.0" || versions["FW-BIOS"] != "sim-bios-hdm-1.0" {
		t.Fatalf("firmware versions = %+v", versions)
	}

	wantTypes := []string{
		"bmc_manager", "system", "chassis", "firmware", "processor", "memory", "storage", "drive",
		"ethernet_interface", "network_adapter", "pcie_device", "sensor", "power", "power_supply", "thermal",
	}
	for _, kind := range wantTypes {
		if len(redfishObjectsOfType(inventory, kind)) == 0 {
			t.Fatalf("missing normalized object type %q", kind)
		}
	}
	if len(redfishObjectsOfType(inventory, "processor")) != 2 || len(redfishObjectsOfType(inventory, "memory")) != 2 ||
		len(redfishObjectsOfType(inventory, "sensor")) != 2 || len(redfishObjectsOfType(inventory, "power_supply")) != 1 {
		t.Fatalf("unexpected subresource counts: processors=%d memory=%d sensors=%d psu=%d",
			len(redfishObjectsOfType(inventory, "processor")), len(redfishObjectsOfType(inventory, "memory")),
			len(redfishObjectsOfType(inventory, "sensor")), len(redfishObjectsOfType(inventory, "power_supply")))
	}
	processorObject := redfishFindObject(t, inventory, "processor")
	processor, ok := processorObject.Attributes.(RedfishProcessor)
	if !ok || processor.TotalCores != (KnownInt{Value: 16, Known: true}) || processor.MaxSpeedMHz != (KnownInt{Value: 3000, Known: true}) {
		t.Fatalf("processor attributes = %+v", processorObject.Attributes)
	}
	powerObject := redfishFindObject(t, inventory, "power")
	power, ok := powerObject.Attributes.(RedfishPower)
	if !ok || len(power.PowerControls) != 1 || power.PowerControls[0].PowerConsumedWatts != (KnownFloat{Value: 120.5, Known: true}) ||
		power.PowerControls[0].PowerLimitInWatts != (KnownFloat{Value: 700, Known: true}) {
		t.Fatalf("power attributes = %+v", powerObject.Attributes)
	}
	sensorObject := redfishFindObject(t, inventory, "sensor")
	sensor, ok := sensorObject.Attributes.(RedfishSensor)
	if !ok || sensor.Reading != (KnownFloat{Value: 25.5, Known: true}) || sensor.ReadingType != "Temperature" {
		t.Fatalf("sensor attributes = %+v", sensorObject.Attributes)
	}
	thermalObject := redfishFindObject(t, inventory, "thermal")
	thermal, ok := thermalObject.Attributes.(RedfishThermal)
	if !ok || len(thermal.Temperatures) != 1 || len(thermal.Fans) != 1 || thermal.Fans[0].Reading != (KnownFloat{Value: 2400, Known: true}) {
		t.Fatalf("thermal attributes = %+v", thermalObject.Attributes)
	}
	pcieObject := redfishFindObject(t, inventory, "pcie_device")
	pcie, ok := pcieObject.Attributes.(RedfishPCIeDevice)
	if !ok || pcie.Model != "GPU-100" || pcie.MaxPCIeType != "Gen4" || pcie.MaxLanes != (KnownInt{Value: 16, Known: true}) {
		t.Fatalf("pcie attributes = %+v", pcieObject.Attributes)
	}

	if !redfishHasRelation(inventory, "manages", "bmc_manager:", "system:") ||
		!redfishHasRelation(inventory, "manages", "bmc_manager:", "chassis:") ||
		!redfishHasRelation(inventory, "contains", "chassis:", "system:") ||
		!redfishHasRelation(inventory, "contains", "storage:", "drive:") ||
		!redfishHasRelation(inventory, "contains", "power:", "power_supply:") ||
		!redfishHasRelation(inventory, "contains", "chassis:", "power:") ||
		!redfishHasRelation(inventory, "contains", "chassis:", "sensor:") {
		t.Fatalf("missing expected relations: %+v", inventory.Relations)
	}

	if redfishHasRelation(inventory, "belongs_to", "firmware:", "bmc_manager:") {
		t.Fatalf("HDM fixture has no explicit firmware ownership but got belongs_to edges: %+v", inventory.Relations)
	}

	if len(inventory.Evidence) == 0 {
		t.Fatal("evidence is empty")
	}
	for _, evidence := range inventory.Evidence {
		if evidence.RawResponseStored {
			t.Fatalf("evidence claims raw response stored: %+v", evidence)
		}
		if evidence.Outcome != "observed" || evidence.ObservedAt == "" || evidence.Target == "" || evidence.ID == "" {
			t.Fatalf("unexpected evidence entry: %+v", evidence)
		}
	}

	methods, paths, _, authorizations := fixture.recorded()
	if len(methods) == 0 {
		t.Fatal("fixture server received no requests")
	}
	for _, method := range methods {
		if method != http.MethodGet {
			t.Fatalf("non-GET method sent: %q", method)
		}
	}
	for _, path := range paths {
		if strings.Contains(path, "/Actions") || strings.Contains(path, "SessionService") || strings.Contains(path, "/UpdateService/Actions") {
			t.Fatalf("disallowed path requested: %q", path)
		}
	}
	for _, authorization := range authorizations {
		if authorization != redfishFixtureAuthorization() {
			t.Fatalf("unexpected Authorization header sent (value suppressed)")
		}
	}
	if resolver.calls != 1 {
		t.Fatalf("resolver calls = %d, want 1", resolver.calls)
	}

	secrets := []string{redfishFixturePassword, redfishFixtureAuthorization(), redfishFixtureTokenCanary, redfishFixtureRawSentinel}
	redfishAssertNoLeak(t, "HDM result output", redfishMarshalString(t, result.Output), secrets...)
	redfishAssertNoLeak(t, "HDM result summary", result.Summary, secrets...)
	redfishAssertNoLeak(t, "HDM progress", progress.joined(), secrets...)
}

func TestRedfishIBMC3InventorySuccessWithPinnedCertificate(t *testing.T) {
	fixture := startRedfishFixtureServer(t, redfishFixtureRoutes(redfishIBMC3Profile), redfishFixtureAuthorization(), nil)
	handler := NewRedfishHandler()
	progress := &redfishProgressRecorder{}
	result, err := redfishRunFixture(t, handler, fixture, map[string]any{
		"target":        fixture.server.URL,
		"credential_id": redfishFixtureCredID,
		"tls":           map[string]any{"pinned_cert_pem": fixture.certPEM},
	}, nil, progress)
	if err != nil {
		t.Fatalf("Handle returned error: %v", err)
	}
	inventory, ok := result.Output.(*RedfishInventory)
	if !ok {
		t.Fatalf("output type = %T", result.Output)
	}
	if inventory.Status != RedfishStatusComplete || len(inventory.Issues) != 0 {
		t.Fatalf("status = %q, issues = %+v", inventory.Status, inventory.Issues)
	}
	if inventory.RedfishVersion != "1.0.2" {
		t.Fatalf("RedfishVersion = %q", inventory.RedfishVersion)
	}
	manager := redfishFindObject(t, inventory, "bmc_manager").Attributes.(RedfishManager)
	if manager.Manufacturer != "Huawei" || manager.Model != "iBMC3" || manager.FirmwareVersion != "sim-ibmc3-1.0.2" {
		t.Fatalf("iBMC3 manager = %+v", manager)
	}
	systemObject := redfishFindObject(t, inventory, "system")
	system := systemObject.Attributes.(RedfishSystem)
	if system.Manufacturer != "Huawei" || system.Model != "Synthetic Server iBMC3" || system.BIOSVersion != "sim-bios-ibmc-2.0" {
		t.Fatalf("iBMC3 system = %+v", system)
	}
	if system.ProcessorSummary.TotalCores != (KnownInt{Value: 48, Known: true}) || system.ProcessorSummary.TotalThreads != (KnownInt{Value: 96, Known: true}) {
		t.Fatalf("iBMC3 processor summary = %+v", system.ProcessorSummary)
	}
	if system.MemorySummary.TotalSystemMemoryGiB != (KnownFloat{Value: 128, Known: true}) {
		t.Fatalf("iBMC3 memory summary = %+v", system.MemorySummary)
	}
	firmwareObjects := redfishObjectsOfType(inventory, "firmware")
	if len(firmwareObjects) != 3 {
		t.Fatalf("iBMC3 firmware count = %d, want 3", len(firmwareObjects))
	}
	foundNonUpdateable := false
	for _, object := range firmwareObjects {
		attributes := object.Attributes.(RedfishFirmware)
		if attributes.Ownership != "unknown" || len(attributes.ManagerRefs) != 0 {
			t.Fatalf("iBMC3 firmware %s has no explicit manager reference but ownership=%q refs=%v", attributes.ID, attributes.Ownership, attributes.ManagerRefs)
		}
		if attributes.ID == "FW-NIC" {
			if attributes.Version != "sim-nic-9.9" || attributes.Updateable != (KnownBool{Value: false, Known: true}) {
				t.Fatalf("FW-NIC attributes = %+v", attributes)
			}
			foundNonUpdateable = true
		}
	}
	if !foundNonUpdateable {
		t.Fatal("FW-NIC was not normalized")
	}
	if len(redfishObjectsOfType(inventory, "pcie_device")) != 2 {
		t.Fatalf("iBMC3 PCIe device count = %d, want 2", len(redfishObjectsOfType(inventory, "pcie_device")))
	}
	if len(redfishObjectsOfType(inventory, "sensor")) != 2 || len(redfishObjectsOfType(inventory, "power_supply")) != 1 {
		t.Fatal("iBMC3 sensors/power supply not normalized")
	}
	if len(redfishObjectsOfType(inventory, "thermal")) != 0 || len(redfishObjectsOfType(inventory, "network_adapter")) != 0 {
		t.Fatal("iBMC3 fixture should not invent absent optional resources")
	}
	if !redfishHasRelation(inventory, "contains", "chassis:", "pcie_device:") {
		t.Fatalf("missing chassis->pcie relation: %+v", inventory.Relations)
	}
	if !redfishHasRelation(inventory, "manages", "bmc_manager:", "system:") {
		t.Fatalf("missing iBMC3 manager relation: %+v", inventory.Relations)
	}
	if redfishHasRelation(inventory, "belongs_to", "firmware:", "bmc_manager:") {
		t.Fatalf("iBMC3 fixture has no explicit firmware ownership but got belongs_to edges: %+v", inventory.Relations)
	}

	methods, paths, _, _ := fixture.recorded()
	for _, method := range methods {
		if method != http.MethodGet {
			t.Fatalf("non-GET method sent: %q", method)
		}
	}
	for _, path := range paths {
		if strings.Contains(path, "/Actions") {
			t.Fatalf("action path requested: %q", path)
		}
	}
	for _, evidence := range inventory.Evidence {
		if evidence.RawResponseStored {
			t.Fatalf("raw response stored: %+v", evidence)
		}
	}
	secrets := []string{redfishFixturePassword, redfishFixtureAuthorization(), redfishFixtureTokenCanary, redfishFixtureRawSentinel}
	redfishAssertNoLeak(t, "iBMC3 output", redfishMarshalString(t, result.Output), secrets...)
	redfishAssertNoLeak(t, "iBMC3 summary", result.Summary, secrets...)
	redfishAssertNoLeak(t, "iBMC3 progress", progress.joined(), secrets...)
}

func TestRedfishMissingTotalCoresIsExplicitlyUnknownAndPartial(t *testing.T) {
	routes := redfishFixtureRoutes(redfishHDMProfile)
	redfishMutateRoute(t, routes, "/redfish/v1/Systems/1", func(document map[string]any) {
		summary, ok := document["ProcessorSummary"].(map[string]any)
		if !ok {
			t.Fatal("fixture ProcessorSummary missing")
		}
		delete(summary, "TotalCores")
	})
	fixture := startRedfishFixtureServer(t, routes, redfishFixtureAuthorization(), nil)
	handler := NewRedfishHandler()
	result, err := redfishRunFixture(t, handler, fixture, map[string]any{
		"base_url": fixture.server.URL, "credential_id": redfishFixtureCredID,
		"tls": map[string]any{"ca_pem": fixture.certPEM},
	}, nil, nil)
	if err != nil {
		t.Fatalf("Handle returned error: %v", err)
	}
	inventory := result.Output.(*RedfishInventory)
	if inventory.Status != RedfishStatusPartial {
		t.Fatalf("inventory status = %q, want partial", inventory.Status)
	}
	systemObject := redfishObjectsOfType(inventory, "system")[0]
	if systemObject.Status != RedfishStatusPartial {
		t.Fatalf("system status = %q, want partial", systemObject.Status)
	}
	if !strings.Contains(strings.Join(systemObject.MissingFields, ","), "processor_summary.total_cores") {
		t.Fatalf("system missing fields = %v", systemObject.MissingFields)
	}
	system := systemObject.Attributes.(RedfishSystem)
	if system.ProcessorSummary.TotalCores.Known {
		t.Fatalf("missing TotalCores was treated as known: %+v", system.ProcessorSummary.TotalCores)
	}
	if system.ProcessorSummary.TotalCores != (KnownInt{}) {
		t.Fatalf("missing TotalCores = %+v, want explicit unknown", system.ProcessorSummary.TotalCores)
	}
	if system.ProcessorSummary.Completeness != RedfishStatusPartial || system.ProcessorSummary.TotalThreads != (KnownInt{Value: 64, Known: true}) {
		t.Fatalf("processor summary = %+v", system.ProcessorSummary)
	}
	if !strings.Contains(strings.Join(system.ProcessorSummary.MissingFields, ","), "total_cores") {
		t.Fatalf("processor summary missing fields = %v", system.ProcessorSummary.MissingFields)
	}
	rawSystem := redfishMarshalString(t, systemObject.Attributes)
	if !strings.Contains(rawSystem, "\"total_cores\":\"unknown\"") {
		t.Fatalf("serialized processor summary lacks explicit unknown: %s", rawSystem)
	}
	if strings.Contains(rawSystem, "\"total_cores\":0") {
		t.Fatalf("missing TotalCores was zero-filled: %s", rawSystem)
	}
}

func TestRedfishHTTPFailureClassification(t *testing.T) {
	cases := []struct {
		name     string
		status   int
		wantCode string
	}{
		{name: "401 unauthorized", status: http.StatusUnauthorized, wantCode: RedfishCodeUnauthorized},
		{name: "403 forbidden", status: http.StatusForbidden, wantCode: RedfishCodeForbidden},
		{name: "404 not found", status: http.StatusNotFound, wantCode: RedfishCodeNotFound},
		{name: "500 server error", status: http.StatusInternalServerError, wantCode: RedfishCodeServerError},
		{name: "503 server error", status: http.StatusServiceUnavailable, wantCode: RedfishCodeServerError},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			body := "{\"error\":{\"message\":\"" + redfishFixtureRawSentinel + "\",\"password\":\"" + redfishFixturePassword + "\",\"token\":\"" + redfishFixtureTokenCanary + "\"}}"
			var mu sync.Mutex
			var methods []string
			server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				methods = append(methods, r.Method)
				mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(testCase.status)
				_, _ = w.Write([]byte(body))
			}))
			server.StartTLS()
			t.Cleanup(server.Close)
			certPEM := redfishCertPEM(t, server)
			handler := NewRedfishHandler()
			progress := &redfishProgressRecorder{}
			resolver := newRedfishFixtureResolver()
			result, err := handler.Handle(context.Background(), capapi.Request{
				ExecutionID: "exec-synthetic",
				Input: redfishInputJSON(t, map[string]any{
					"base_url": server.URL, "credential_id": redfishFixtureCredID,
					"tls": map[string]any{"ca_pem": certPEM},
				}),
				Credentials: resolver, Progress: progress.report,
			})
			if err == nil {
				t.Fatal("expected classified HTTP failure")
			}
			var redfishErr *RedfishError
			if !errors.As(err, &redfishErr) {
				t.Fatalf("error type = %T", err)
			}
			if redfishErr.Code != testCase.wantCode || redfishErr.Status != testCase.status {
				t.Fatalf("error = code %q status %d, want %q/%d", redfishErr.Code, redfishErr.Status, testCase.wantCode, testCase.status)
			}
			inventory, ok := result.Output.(*RedfishInventory)
			if !ok {
				t.Fatalf("output type = %T", result.Output)
			}
			if inventory.Status != RedfishStatusFailed {
				t.Fatalf("inventory status = %q, want failed", inventory.Status)
			}
			if len(inventory.Issues) == 0 || inventory.Issues[0].Code != testCase.wantCode || inventory.Issues[0].HTTPStatus != testCase.status {
				t.Fatalf("issues = %+v", inventory.Issues)
			}
			foundFailedEvidence := false
			for _, evidence := range inventory.Evidence {
				if evidence.Outcome == "failed" && evidence.Code == testCase.wantCode && evidence.HTTPStatus == testCase.status && !evidence.RawResponseStored {
					foundFailedEvidence = true
				}
			}
			if !foundFailedEvidence {
				t.Fatalf("no failed evidence for %s: %+v", testCase.wantCode, inventory.Evidence)
			}
			mu.Lock()
			sentMethods := append([]string(nil), methods...)
			mu.Unlock()
			if len(sentMethods) != 1 || sentMethods[0] != http.MethodGet {
				t.Fatalf("methods = %v, want exactly one GET (no auth retry)", sentMethods)
			}
			secrets := []string{redfishFixturePassword, redfishFixtureAuthorization(), redfishFixtureTokenCanary, redfishFixtureRawSentinel, "inline-secret"}
			redfishAssertNoLeak(t, "error", err.Error(), secrets...)
			redfishAssertNoLeak(t, "output", redfishMarshalString(t, result.Output), secrets...)
			redfishAssertNoLeak(t, "summary", result.Summary, secrets...)
			redfishAssertNoLeak(t, "progress", progress.joined(), secrets...)
		})
	}
}

func TestRedfishPartialPermissionFailureIsNotCompleteSuccess(t *testing.T) {
	fixture := startRedfishFixtureServer(t, redfishFixtureRoutes(redfishHDMProfile), redfishFixtureAuthorization(), map[string]int{
		"/redfish/v1/Systems/1/Processors/P1": http.StatusForbidden,
	})
	handler := NewRedfishHandler()
	progress := &redfishProgressRecorder{}
	result, err := redfishRunFixture(t, handler, fixture, map[string]any{
		"base_url": fixture.server.URL, "credential_id": redfishFixtureCredID,
		"tls": map[string]any{"ca_pem": fixture.certPEM},
	}, nil, progress)
	if err != nil {
		t.Fatalf("partial member failure should still return normalized output without fatal error: %v", err)
	}
	inventory := result.Output.(*RedfishInventory)
	if inventory.Status != RedfishStatusPartial {
		t.Fatalf("inventory status = %q, want partial", inventory.Status)
	}
	if !redfishIssuesContain(inventory, RedfishCodeForbidden, "/redfish/v1/Systems/1/Processors/P1") {
		t.Fatalf("missing forbidden issue: %+v", inventory.Issues)
	}
	if len(redfishObjectsOfType(inventory, "processor")) != 1 {
		t.Fatalf("processor count = %d, want 1", len(redfishObjectsOfType(inventory, "processor")))
	}
	if len(redfishObjectsOfType(inventory, "bmc_manager")) != 1 || len(redfishObjectsOfType(inventory, "firmware")) != 2 {
		t.Fatal("unrelated objects were lost after a partial member failure")
	}
	redfishAssertNoLeak(t, "partial output", redfishMarshalString(t, result.Output), redfishFixturePassword, redfishFixtureAuthorization(), redfishFixtureTokenCanary, redfishFixtureRawSentinel)
	redfishAssertNoLeak(t, "partial progress", progress.joined(), redfishFixturePassword, redfishFixtureAuthorization(), redfishFixtureTokenCanary, redfishFixtureRawSentinel)
}

func TestRedfishTLSFailureClassification(t *testing.T) {
	routes := redfishFixtureRoutes(redfishHDMProfile)
	fixture := startRedfishFixtureServer(t, routes, redfishFixtureAuthorization(), nil)
	otherCertPEM := redfishGenerateUnrelatedCertPEM(t)

	cases := []struct {
		name string
		tls  map[string]any
	}{
		{name: "default strict verification rejects untrusted self-signed BMC", tls: nil},
		{name: "wrong pinned certificate is rejected", tls: map[string]any{"pinned_cert_pem": otherCertPEM}},
		{name: "wrong leaf SHA-256 pin is rejected after normal trust validation", tls: map[string]any{
			"ca_pem": fixture.certPEM, "pinned_cert_sha256": []string{strings.Repeat("00", 32)},
		}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			input := map[string]any{"base_url": fixture.server.URL, "credential_id": redfishFixtureCredID}
			if testCase.tls != nil {
				input["tls"] = testCase.tls
			}
			progress := &redfishProgressRecorder{}
			resolver := newRedfishFixtureResolver()
			result, err := redfishRunFixture(t, NewRedfishHandler(), fixture, input, resolver, progress)
			if err == nil {
				t.Fatal("expected TLS failure")
			}
			var redfishErr *RedfishError
			if !errors.As(err, &redfishErr) || redfishErr.Code != RedfishCodeTLS {
				t.Fatalf("error = %v, want tls_error", err)
			}
			inventory := result.Output.(*RedfishInventory)
			if inventory.Status != RedfishStatusFailed || !redfishIssuesContain(inventory, RedfishCodeTLS, "/redfish/v1") {
				t.Fatalf("status/issues = %q/%+v", inventory.Status, inventory.Issues)
			}
			methods, _, _, _ := fixture.recorded()
			if len(methods) != 0 {
				t.Fatalf("HTTP handler was reached despite TLS verification failure: methods=%v", methods)
			}
			secrets := []string{redfishFixturePassword, redfishFixtureAuthorization(), redfishFixtureTokenCanary, redfishFixtureRawSentinel}
			redfishAssertNoLeak(t, "TLS error", err.Error(), secrets...)
			redfishAssertNoLeak(t, "TLS output", redfishMarshalString(t, result.Output), secrets...)
			redfishAssertNoLeak(t, "TLS progress", progress.joined(), secrets...)
		})
	}
}

func TestRedfishTimeoutIsClassifiedAndBounded(t *testing.T) {
	var mu sync.Mutex
	var methods []string
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		methods = append(methods, r.Method)
		mu.Unlock()
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}))
	server.StartTLS()
	t.Cleanup(server.Close)
	certPEM := redfishCertPEM(t, server)
	handler := NewRedfishHandler()
	handler.Limits = RedfishLimits{Timeout: 40 * time.Millisecond, TotalTimeout: 500 * time.Millisecond}
	progress := &redfishProgressRecorder{}
	resolver := newRedfishFixtureResolver()
	result, err := handler.Handle(context.Background(), capapi.Request{
		ExecutionID: "exec-synthetic",
		Input: redfishInputJSON(t, map[string]any{
			"base_url": server.URL, "credential_id": redfishFixtureCredID,
			"tls": map[string]any{"ca_pem": certPEM},
		}),
		Credentials: resolver, Progress: progress.report,
	})
	if err == nil {
		t.Fatal("expected timeout error")
	}
	var redfishErr *RedfishError
	if !errors.As(err, &redfishErr) || redfishErr.Code != RedfishCodeTimeout {
		t.Fatalf("error = %v, want timeout", err)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timeout error does not unwrap to context.DeadlineExceeded: %v", err)
	}
	inventory := result.Output.(*RedfishInventory)
	if inventory.Status != RedfishStatusFailed || !redfishIssuesContain(inventory, RedfishCodeTimeout, "/redfish/v1") {
		t.Fatalf("status/issues = %q/%+v", inventory.Status, inventory.Issues)
	}
	mu.Lock()
	sentMethods := append([]string(nil), methods...)
	mu.Unlock()
	for _, method := range sentMethods {
		if method != http.MethodGet {
			t.Fatalf("non-GET sent: %q", method)
		}
	}
	secrets := []string{redfishFixturePassword, redfishFixtureAuthorization(), redfishFixtureTokenCanary, redfishFixtureRawSentinel}
	redfishAssertNoLeak(t, "timeout error", err.Error(), secrets...)
	redfishAssertNoLeak(t, "timeout output", redfishMarshalString(t, result.Output), secrets...)
	redfishAssertNoLeak(t, "timeout progress", progress.joined(), secrets...)
}

func TestRedfishRejectsCrossOriginRedirectWithoutContactingTarget(t *testing.T) {
	var mu sync.Mutex
	targetHits := 0
	target := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		targetHits++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{\"synthetic\":\"target should never be called\"}"))
	}))
	target.StartTLS()
	t.Cleanup(target.Close)

	var redirectMethods []string
	redirector := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		redirectMethods = append(redirectMethods, r.Method)
		mu.Unlock()
		w.Header().Set("Location", target.URL+"/redfish/v1/")
		w.WriteHeader(http.StatusFound)
		_, _ = w.Write([]byte(redfishFixtureRawSentinel))
	}))
	redirector.StartTLS()
	t.Cleanup(redirector.Close)
	certPEM := redfishCertPEM(t, redirector)

	handler := NewRedfishHandler()
	resolver := newRedfishFixtureResolver()
	result, err := handler.Handle(context.Background(), capapi.Request{
		ExecutionID: "exec-synthetic",
		Input: redfishInputJSON(t, map[string]any{
			"base_url": redirector.URL, "credential_id": redfishFixtureCredID,
			"tls": map[string]any{"ca_pem": certPEM},
		}),
		Credentials: resolver, Progress: (&redfishProgressRecorder{}).report,
	})
	if err == nil {
		t.Fatal("expected redirect rejection")
	}
	var redfishErr *RedfishError
	if !errors.As(err, &redfishErr) || redfishErr.Code != RedfishCodeRedirectBlocked {
		t.Fatalf("error = %v, want redirect_blocked", err)
	}
	inventory := result.Output.(*RedfishInventory)
	if inventory.Status != RedfishStatusFailed || !redfishIssuesContain(inventory, RedfishCodeRedirectBlocked, "/redfish/v1") {
		t.Fatalf("status/issues = %q/%+v", inventory.Status, inventory.Issues)
	}
	mu.Lock()
	hits := targetHits
	methods := append([]string(nil), redirectMethods...)
	mu.Unlock()
	if hits != 0 {
		t.Fatalf("redirect target was contacted %d times", hits)
	}
	if len(methods) != 1 || methods[0] != http.MethodGet {
		t.Fatalf("redirector methods = %v, want one GET", methods)
	}
	redfishAssertNoLeak(t, "redirect error", err.Error(), redfishFixturePassword, redfishFixtureAuthorization(), redfishFixtureRawSentinel)
	redfishAssertNoLeak(t, "redirect output", redfishMarshalString(t, result.Output), redfishFixturePassword, redfishFixtureAuthorization(), redfishFixtureRawSentinel)
}

func TestRedfishCollectorIgnoresActionsAndDisallowedLinks(t *testing.T) {
	cases := []struct {
		name     string
		link     string
		wantCode string
	}{
		{name: "action path is outside whitelist", link: "/redfish/v1/Systems/1/Actions/ComputerSystem.Reset", wantCode: RedfishCodePathNotAllowed},
		{name: "absolute cross-origin link is rejected", link: "https://other.example.invalid/redfish/v1/Systems/1/Processors", wantCode: RedfishCodeOriginNotAllowed},
		{name: "traversal link is rejected", link: "/redfish/v1/Systems/1/../Managers/1", wantCode: RedfishCodeLinkNotAllowed},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			routes := redfishFixtureRoutes(redfishHDMProfile)
			redfishMutateRoute(t, routes, "/redfish/v1/Systems/1", func(document map[string]any) {
				document["Processors"] = map[string]any{"@odata.id": testCase.link}
			})
			fixture := startRedfishFixtureServer(t, routes, redfishFixtureAuthorization(), nil)
			result, err := redfishRunFixture(t, NewRedfishHandler(), fixture, map[string]any{
				"base_url": fixture.server.URL, "credential_id": redfishFixtureCredID,
				"tls": map[string]any{"ca_pem": fixture.certPEM},
			}, nil, nil)
			if err != nil {
				t.Fatalf("Handle returned fatal error for rejected link: %v", err)
			}
			inventory := result.Output.(*RedfishInventory)
			if inventory.Status != RedfishStatusPartial {
				t.Fatalf("status = %q, want partial", inventory.Status)
			}
			if !redfishIssuesContain(inventory, testCase.wantCode, "") {
				t.Fatalf("issues = %+v, want code %q", inventory.Issues, testCase.wantCode)
			}
			if len(redfishObjectsOfType(inventory, "processor")) != 0 {
				t.Fatal("processors should not be fetched through a rejected link")
			}
			if len(redfishObjectsOfType(inventory, "bmc_manager")) != 1 || len(redfishObjectsOfType(inventory, "system")) != 1 {
				t.Fatal("valid primary objects should still be normalized")
			}
			methods, paths, _, _ := fixture.recorded()
			for _, method := range methods {
				if method != http.MethodGet {
					t.Fatalf("non-GET sent: %q", method)
				}
			}
			for _, path := range paths {
				if strings.Contains(path, "/Actions") || strings.Contains(path, "/Managers/1") && strings.Contains(path, "..") {
					t.Fatalf("disallowed path requested: %q", path)
				}
			}
			redfishAssertNoLeak(t, "rejected link output", redfishMarshalString(t, result.Output), redfishFixturePassword, redfishFixtureAuthorization(), redfishFixtureRawSentinel, "other.example.invalid")
		})
	}
}

func TestRedfishInputAndCredentialBoundaryDoNotLeakOrAcceptInlineSecrets(t *testing.T) {
	const inlineSecret = "INLINE-SECRET-CANARY-DO-NOT-ECHO"
	t.Run("inline password field is rejected", func(t *testing.T) {
		resolver := newRedfishFixtureResolver()
		progress := &redfishProgressRecorder{}
		result, err := NewRedfishHandler().Handle(context.Background(), capapi.Request{
			Input: redfishInputJSON(t, map[string]any{
				"base_url": "https://bmc.example.invalid", "credential_id": redfishFixtureCredID, "password": inlineSecret,
			}),
			Credentials: resolver, Progress: progress.report,
		})
		if err == nil {
			t.Fatal("expected inline password rejection")
		}
		var redfishErr *RedfishError
		if !errors.As(err, &redfishErr) || redfishErr.Code != RedfishCodeInvalidInput {
			t.Fatalf("error = %v, want invalid_input", err)
		}
		inventory := result.Output.(*RedfishInventory)
		if inventory.Status != RedfishStatusFailed || resolver.calls != 0 {
			t.Fatalf("status=%q resolverCalls=%d", inventory.Status, resolver.calls)
		}
		redfishAssertNoLeak(t, "inline error", err.Error(), inlineSecret, redfishFixturePassword)
		redfishAssertNoLeak(t, "inline output", redfishMarshalString(t, result.Output), inlineSecret, redfishFixturePassword)
		redfishAssertNoLeak(t, "inline summary", result.Summary, inlineSecret, redfishFixturePassword)
		redfishAssertNoLeak(t, "inline progress", progress.joined(), inlineSecret, redfishFixturePassword)
	})
	t.Run("tls insecure_skip_verify is not an accepted field", func(t *testing.T) {
		resolver := newRedfishFixtureResolver()
		result, err := NewRedfishHandler().Handle(context.Background(), capapi.Request{
			Input: redfishInputJSON(t, map[string]any{
				"base_url": "https://bmc.example.invalid", "credential_id": redfishFixtureCredID,
				"tls": map[string]any{"insecure_skip_verify": true},
			}),
			Credentials: resolver,
		})
		if err == nil || !strings.Contains(err.Error(), RedfishCodeInvalidInput) {
			t.Fatalf("error = %v, want invalid_input", err)
		}
		if resolver.calls != 0 {
			t.Fatalf("resolver should not be called for invalid input")
		}
		redfishAssertNoLeak(t, "tls bypass output", redfishMarshalString(t, result.Output), redfishFixturePassword)
	})
	t.Run("plaintext HTTP base_url is rejected", func(t *testing.T) {
		resolver := newRedfishFixtureResolver()
		result, err := NewRedfishHandler().Handle(context.Background(), capapi.Request{
			Input:       redfishInputJSON(t, map[string]any{"base_url": "http://bmc.example.invalid", "credential_id": redfishFixtureCredID}),
			Credentials: resolver,
		})
		if err == nil || !strings.Contains(err.Error(), RedfishCodeInvalidInput) {
			t.Fatalf("error = %v, want invalid_input", err)
		}
		if resolver.calls != 0 {
			t.Fatalf("resolver should not be called for invalid input")
		}
		redfishAssertNoLeak(t, "http output", redfishMarshalString(t, result.Output), redfishFixturePassword)
	})
	t.Run("missing credential resolver is classified without secrets", func(t *testing.T) {
		result, err := NewRedfishHandler().Handle(context.Background(), capapi.Request{
			Input: redfishInputJSON(t, map[string]any{"base_url": "https://bmc.example.invalid", "credential_id": redfishFixtureCredID}),
		})
		if err == nil || !strings.Contains(err.Error(), RedfishCodeCredentialError) {
			t.Fatalf("error = %v, want credential_error", err)
		}
		redfishAssertNoLeak(t, "resolver unavailable output", redfishMarshalString(t, result.Output), redfishFixturePassword)
	})
	t.Run("resolver error content is never echoed", func(t *testing.T) {
		resolver := newRedfishFixtureResolver()
		resolver.err = errors.New("synthetic resolver failure password=" + redfishFixturePassword + " token=" + redfishFixtureTokenCanary)
		progress := &redfishProgressRecorder{}
		result, err := NewRedfishHandler().Handle(context.Background(), capapi.Request{
			Input:       redfishInputJSON(t, map[string]any{"base_url": "https://bmc.example.invalid", "credential_id": redfishFixtureCredID}),
			Credentials: resolver, Progress: progress.report,
		})
		if err == nil {
			t.Fatal("expected credential_error")
		}
		var redfishErr *RedfishError
		if !errors.As(err, &redfishErr) || redfishErr.Code != RedfishCodeCredentialError {
			t.Fatalf("error = %v, want credential_error", err)
		}
		if resolver.calls != 1 {
			t.Fatalf("resolver calls = %d, want 1 (no retry)", resolver.calls)
		}
		secrets := []string{redfishFixturePassword, redfishFixtureTokenCanary, redfishFixtureAuthorization(), redfishFixtureRawSentinel}
		redfishAssertNoLeak(t, "resolver error", err.Error(), secrets...)
		redfishAssertNoLeak(t, "resolver output", redfishMarshalString(t, result.Output), secrets...)
		redfishAssertNoLeak(t, "resolver summary", result.Summary, secrets...)
		redfishAssertNoLeak(t, "resolver progress", progress.joined(), secrets...)
	})
	t.Run("resolver credential missing fields", func(t *testing.T) {
		resolver := &redfishFixtureResolver{id: redfishFixtureCredID, fields: map[string]string{"username": "only-user"}}
		result, err := NewRedfishHandler().Handle(context.Background(), capapi.Request{
			Input:       redfishInputJSON(t, map[string]any{"base_url": "https://bmc.example.invalid", "credential_id": redfishFixtureCredID}),
			Credentials: resolver,
		})
		if err == nil || !strings.Contains(err.Error(), RedfishCodeCredentialError) {
			t.Fatalf("error = %v, want credential_error", err)
		}
		redfishAssertNoLeak(t, "incomplete credential output", redfishMarshalString(t, result.Output), redfishFixturePassword)
	})
}

func TestRedfishResponseSizeAndPaginationLimitsAreExplicit(t *testing.T) {
	t.Run("response size limit", func(t *testing.T) {
		routes := redfishFixtureRoutes(redfishHDMProfile)
		rootLength := len(routes["/redfish/v1/"])
		if rootLength <= 1 {
			t.Fatal("unexpected empty root fixture")
		}
		fixture := startRedfishFixtureServer(t, routes, redfishFixtureAuthorization(), nil)
		handler := NewRedfishHandler()
		handler.Limits = RedfishLimits{MaxResponseBytes: int64(rootLength - 1)}
		result, err := redfishRunFixture(t, handler, fixture, map[string]any{
			"base_url": fixture.server.URL, "credential_id": redfishFixtureCredID,
			"tls": map[string]any{"ca_pem": fixture.certPEM},
		}, nil, nil)
		if err == nil {
			t.Fatal("expected response_too_large")
		}
		var redfishErr *RedfishError
		if !errors.As(err, &redfishErr) || redfishErr.Code != RedfishCodeResponseTooLarge {
			t.Fatalf("error = %v, want response_too_large", err)
		}
		inventory := result.Output.(*RedfishInventory)
		if inventory.Status != RedfishStatusFailed || !redfishIssuesContain(inventory, RedfishCodeResponseTooLarge, "/redfish/v1") {
			t.Fatalf("status/issues = %q/%+v", inventory.Status, inventory.Issues)
		}
	})
	t.Run("pagination follows bounded nextLink but respects MaxPages", func(t *testing.T) {
		routes := redfishFixtureRoutes(redfishHDMProfile)
		redfishMutateRoute(t, routes, "/redfish/v1/Managers", func(document map[string]any) {
			document["Members@odata.nextLink"] = "/redfish/v1/Managers?page=2"
		})
		routes["/redfish/v1/Managers?page=2"] = redfishCollectionJSON()
		fixture := startRedfishFixtureServer(t, routes, redfishFixtureAuthorization(), nil)
		input := map[string]any{
			"base_url": fixture.server.URL, "credential_id": redfishFixtureCredID,
			"tls": map[string]any{"ca_pem": fixture.certPEM},
		}
		result, err := redfishRunFixture(t, NewRedfishHandler(), fixture, input, nil, nil)
		if err != nil {
			t.Fatalf("default pagination returned error: %v", err)
		}
		inventory := result.Output.(*RedfishInventory)
		if inventory.Status != RedfishStatusComplete {
			t.Fatalf("default pagination status = %q, issues = %+v", inventory.Status, inventory.Issues)
		}
		_, _, requestURIs, _ := fixture.recorded()
		foundPageTwo := false
		for _, uri := range requestURIs {
			if uri == "/redfish/v1/Managers?page=2" {
				foundPageTwo = true
			}
		}
		if !foundPageTwo {
			t.Fatalf("nextLink page was not requested: %v", requestURIs)
		}

		limitedFixture := startRedfishFixtureServer(t, routes, redfishFixtureAuthorization(), nil)
		limitedHandler := NewRedfishHandler()
		limitedHandler.Limits = RedfishLimits{MaxPages: 1}
		limitedInput := map[string]any{
			"base_url": limitedFixture.server.URL, "credential_id": redfishFixtureCredID,
			"tls": map[string]any{"ca_pem": limitedFixture.certPEM},
		}
		limitedResult, err := redfishRunFixture(t, limitedHandler, limitedFixture, limitedInput, nil, nil)
		if err != nil {
			t.Fatalf("limited pagination returned fatal error: %v", err)
		}
		limitedInventory := limitedResult.Output.(*RedfishInventory)
		if limitedInventory.Status != RedfishStatusPartial || !redfishIssuesContain(limitedInventory, RedfishCodeLimitExceeded, "/redfish/v1/Managers") {
			t.Fatalf("limited status/issues = %q/%+v", limitedInventory.Status, limitedInventory.Issues)
		}
		_, _, limitedURIs, _ := limitedFixture.recorded()
		for _, uri := range limitedURIs {
			if uri == "/redfish/v1/Managers?page=2" {
				t.Fatalf("MaxPages=1 still followed nextLink: %v", limitedURIs)
			}
		}
		if len(redfishObjectsOfType(limitedInventory, "bmc_manager")) != 1 {
			t.Fatal("first manager page should still be normalized")
		}
	})
}

func TestRedfishFirmwareOwnershipRequiresExplicitManagerReference(t *testing.T) {
	const firmwareBase = "/redfish/v1/UpdateService/FirmwareInventory/"
	const biosPath = firmwareBase + "FW-BIOS"
	const bmcPath = firmwareBase + "FW-BMC"
	const managerPath = "/redfish/v1/Managers/1"
	managerID := "bmc_manager:" + managerPath
	link := func(path string) map[string]any { return map[string]any{"@odata.id": path} }

	cases := []struct {
		name         string
		field        string
		value        any
		wantExplicit bool
		wantBasis    string
	}{
		{
			name: "RelatedItem link to matching manager", field: "RelatedItem",
			value: []any{link(managerPath)}, wantExplicit: true, wantBasis: "FirmwareInventory.RelatedItem",
		},
		{
			name: "Links Managers link to matching manager", field: "Links",
			value: map[string]any{"Managers": []any{link(managerPath)}}, wantExplicit: true, wantBasis: "FirmwareInventory.Links",
		},
		{
			name: "top-level Managers link to matching manager", field: "Managers",
			value: []any{link(managerPath)}, wantExplicit: true, wantBasis: "FirmwareInventory.Managers",
		},
		{
			name: "unmatched manager reference creates no edge", field: "RelatedItem",
			value: []any{link("/redfish/v1/Managers/ghost")},
		},
		{
			name: "reference to discovered system does not attach to manager", field: "RelatedItem",
			value: []any{link("/redfish/v1/Systems/1")},
		},
		{
			name: "cross-origin manager reference creates no edge", field: "Links",
			value: map[string]any{"Managers": []any{link("https://other.example.invalid/redfish/v1/Managers/1")}},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			routes := redfishFixtureRoutes(redfishHDMProfile)
			redfishMutateRoute(t, routes, biosPath, func(document map[string]any) {
				document[testCase.field] = testCase.value
			})
			fixture := startRedfishFixtureServer(t, routes, redfishFixtureAuthorization(), nil)
			result, err := redfishRunFixture(t, NewRedfishHandler(), fixture, map[string]any{
				"base_url": fixture.server.URL, "credential_id": redfishFixtureCredID,
				"tls": map[string]any{"ca_pem": fixture.certPEM},
			}, nil, nil)
			if err != nil {
				t.Fatalf("Handle returned error: %v", err)
			}
			inventory := result.Output.(*RedfishInventory)
			if inventory.Status != RedfishStatusComplete {
				t.Fatalf("status = %q, issues = %+v", inventory.Status, inventory.Issues)
			}
			attributes := redfishFirmwareAttributesByID(t, inventory)
			bmcAttributes := attributes["FW-BMC"]
			if bmcAttributes.Ownership != "unknown" || len(bmcAttributes.ManagerRefs) != 0 {
				t.Fatalf("FW-BMC unexpectedly got ownership=%q refs=%v", bmcAttributes.Ownership, bmcAttributes.ManagerRefs)
			}
			if _, ok := redfishFindExactRelation(inventory, "belongs_to", "firmware:"+bmcPath, managerID); ok {
				t.Fatalf("FW-BMC was attached to manager without an explicit reference: %+v", inventory.Relations)
			}
			biosAttributes := attributes["FW-BIOS"]
			if testCase.wantExplicit {
				if biosAttributes.Ownership != "explicit" || len(biosAttributes.ManagerRefs) != 1 || biosAttributes.ManagerRefs[0] != managerPath {
					t.Fatalf("FW-BIOS ownership=%q refs=%v, want explicit [%s]", biosAttributes.Ownership, biosAttributes.ManagerRefs, managerPath)
				}
				relation, ok := redfishFindExactRelation(inventory, "belongs_to", "firmware:"+biosPath, managerID)
				if !ok || relation.Basis != testCase.wantBasis {
					t.Fatalf("FW-BIOS relation = %+v (found=%t), want basis %q", relation, ok, testCase.wantBasis)
				}
				belongsCount := 0
				for _, candidate := range inventory.Relations {
					if candidate.Kind != "belongs_to" {
						continue
					}
					belongsCount++
					if candidate.Source != "firmware:"+biosPath || candidate.Target != managerID {
						t.Fatalf("unexpected belongs_to edge: %+v", candidate)
					}
				}
				if belongsCount != 1 {
					t.Fatalf("belongs_to count = %d, want 1", belongsCount)
				}
			} else {
				if biosAttributes.Ownership != "unknown" || len(biosAttributes.ManagerRefs) != 0 {
					t.Fatalf("FW-BIOS ownership=%q refs=%v, want unknown/empty", biosAttributes.Ownership, biosAttributes.ManagerRefs)
				}
				for _, candidate := range inventory.Relations {
					if candidate.Kind == "belongs_to" {
						t.Fatalf("unexpected inferred belongs_to edge: %+v", candidate)
					}
				}
			}
			methods, _, _, _ := fixture.recorded()
			for _, method := range methods {
				if method != http.MethodGet {
					t.Fatalf("non-GET sent: %q", method)
				}
			}
			secrets := []string{redfishFixturePassword, redfishFixtureAuthorization(), redfishFixtureRawSentinel, "other.example.invalid"}
			redfishAssertNoLeak(t, "firmware ownership output", redfishMarshalString(t, result.Output), secrets...)
		})
	}
}

func TestRedfishFirmwareOwnershipWithMultipleManagersTargetsOnlyExplicitManager(t *testing.T) {
	routes := redfishFixtureRoutes(redfishIBMC3Profile)
	const firmwareBase = "/redfish/v1/UpdateService/FirmwareInventory/"
	managerOne := "/redfish/v1/Managers/iBMC"
	managerTwo := "/redfish/v1/Managers/iBMC2"
	link := func(path string) map[string]any { return map[string]any{"@odata.id": path} }

	routes[managerTwo] = routes[managerOne]
	redfishMutateRoute(t, routes, managerTwo, func(document map[string]any) {
		document["Id"] = "iBMC2"
		document["Name"] = "Synthetic iBMC3 Secondary Manager"
		document["@odata.id"] = managerTwo
		document["Links"] = map[string]any{}
	})
	routes["/redfish/v1/Managers"] = redfishCollectionJSON(managerOne, managerTwo)

	// FW-BMC explicitly belongs to the second Manager via RelatedItem.
	redfishMutateRoute(t, routes, firmwareBase+"FW-BMC", func(document map[string]any) {
		document["RelatedItem"] = []any{link(managerTwo)}
	})
	// FW-BIOS explicitly belongs to the first Manager via Links.Managers.
	redfishMutateRoute(t, routes, firmwareBase+"FW-BIOS", func(document map[string]any) {
		document["Links"] = map[string]any{"Managers": []any{link(managerOne)}}
	})
	// FW-NIC has no explicit manager reference and must remain unowned.

	fixture := startRedfishFixtureServer(t, routes, redfishFixtureAuthorization(), nil)
	result, err := redfishRunFixture(t, NewRedfishHandler(), fixture, map[string]any{
		"base_url": fixture.server.URL, "credential_id": redfishFixtureCredID,
		"tls": map[string]any{"ca_pem": fixture.certPEM},
	}, nil, nil)
	if err != nil {
		t.Fatalf("Handle returned error: %v", err)
	}
	inventory := result.Output.(*RedfishInventory)
	if inventory.Status != RedfishStatusComplete {
		t.Fatalf("status = %q, issues = %+v", inventory.Status, inventory.Issues)
	}
	if len(redfishObjectsOfType(inventory, "bmc_manager")) != 2 {
		t.Fatalf("manager count = %d, want 2", len(redfishObjectsOfType(inventory, "bmc_manager")))
	}
	attributes := redfishFirmwareAttributesByID(t, inventory)
	if attributes["FW-BMC"].Ownership != "explicit" || len(attributes["FW-BMC"].ManagerRefs) != 1 || attributes["FW-BMC"].ManagerRefs[0] != managerTwo {
		t.Fatalf("FW-BMC ownership=%q refs=%v, want explicit [%s]", attributes["FW-BMC"].Ownership, attributes["FW-BMC"].ManagerRefs, managerTwo)
	}
	if attributes["FW-BIOS"].Ownership != "explicit" || len(attributes["FW-BIOS"].ManagerRefs) != 1 || attributes["FW-BIOS"].ManagerRefs[0] != managerOne {
		t.Fatalf("FW-BIOS ownership=%q refs=%v, want explicit [%s]", attributes["FW-BIOS"].Ownership, attributes["FW-BIOS"].ManagerRefs, managerOne)
	}
	if attributes["FW-NIC"].Ownership != "unknown" || len(attributes["FW-NIC"].ManagerRefs) != 0 {
		t.Fatalf("FW-NIC ownership=%q refs=%v, want unknown/empty", attributes["FW-NIC"].Ownership, attributes["FW-NIC"].ManagerRefs)
	}

	wantTargets := map[string]struct {
		target string
		basis  string
	}{
		"firmware:" + firmwareBase + "FW-BMC":  {target: "bmc_manager:" + managerTwo, basis: "FirmwareInventory.RelatedItem"},
		"firmware:" + firmwareBase + "FW-BIOS": {target: "bmc_manager:" + managerOne, basis: "FirmwareInventory.Links"},
	}
	belongsCount := 0
	for _, relation := range inventory.Relations {
		if relation.Kind != "belongs_to" {
			continue
		}
		belongsCount++
		want, ok := wantTargets[relation.Source]
		if !ok {
			t.Fatalf("unexpected firmware ownership edge: %+v", relation)
		}
		if relation.Target != want.target || relation.Basis != want.basis {
			t.Fatalf("firmware ownership edge %+v, want target %q basis %q", relation, want.target, want.basis)
		}
	}
	if belongsCount != 2 {
		t.Fatalf("belongs_to count = %d, want exactly 2 (no FW-NIC default and no cross-manager edges)", belongsCount)
	}
	if _, ok := redfishFindExactRelation(inventory, "belongs_to", "firmware:"+firmwareBase+"FW-BMC", "bmc_manager:"+managerOne); ok {
		t.Fatal("FW-BMC was also attached to the non-referenced first manager")
	}
	if _, ok := redfishFindExactRelation(inventory, "belongs_to", "firmware:"+firmwareBase+"FW-BIOS", "bmc_manager:"+managerTwo); ok {
		t.Fatal("FW-BIOS was also attached to the non-referenced second manager")
	}
	if _, ok := redfishFindExactRelation(inventory, "belongs_to", "firmware:"+firmwareBase+"FW-NIC", "bmc_manager:"+managerOne); ok {
		t.Fatal("FW-NIC was attached to the first manager without explicit ownership evidence")
	}
	if _, ok := redfishFindExactRelation(inventory, "belongs_to", "firmware:"+firmwareBase+"FW-NIC", "bmc_manager:"+managerTwo); ok {
		t.Fatal("FW-NIC was attached to the second manager without explicit ownership evidence")
	}
	secrets := []string{redfishFixturePassword, redfishFixtureAuthorization(), redfishFixtureRawSentinel}
	redfishAssertNoLeak(t, "multi-manager ownership output", redfishMarshalString(t, result.Output), secrets...)
}

func TestRedfishModuleManifestDeclaresReadOnlyContract(t *testing.T) {
	raw, err := os.ReadFile("../module.json")
	if err != nil {
		t.Fatalf("read module manifest: %v", err)
	}
	var manifest struct {
		Provides struct {
			Capabilities []string "json:\"capabilities\""
			Functions    []struct {
				ID            string                    "json:\"id\""
				Handler       struct{ Type, ID string } "json:\"handler\""
				Category      string                    "json:\"category\""
				CategoryTitle string                    "json:\"category_title\""
				CategoryOrder int                       "json:\"category_order\""
				SubjectTypes  []string                  "json:\"subject_types\""
				Audience      string                    "json:\"audience\""
				SideEffect    string                    "json:\"side_effect\""
				Mode          string                    "json:\"mode\""
				Outputs       []struct{ Name string }   "json:\"outputs\""
			} "json:\"functions\""
		} "json:\"provides\""
		Extension struct {
			Access struct {
				CredentialTypes []struct{ ID string } "json:\"credential_types\""
			} "json:\"access\""
		} "json:\"extension\""
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatalf("decode module manifest: %v", err)
	}
	capabilities := map[string]bool{}
	for _, capability := range manifest.Provides.Capabilities {
		capabilities[capability] = true
	}
	for _, capability := range []string{CapabilityInventory, CapabilityAssociate, CapabilityRedfishInventory} {
		if !capabilities[capability] {
			t.Fatalf("manifest missing capability %q", capability)
		}
	}
	var function *struct {
		ID            string                    "json:\"id\""
		Handler       struct{ Type, ID string } "json:\"handler\""
		Category      string                    "json:\"category\""
		CategoryTitle string                    "json:\"category_title\""
		CategoryOrder int                       "json:\"category_order\""
		SubjectTypes  []string                  "json:\"subject_types\""
		Audience      string                    "json:\"audience\""
		SideEffect    string                    "json:\"side_effect\""
		Mode          string                    "json:\"mode\""
		Outputs       []struct{ Name string }   "json:\"outputs\""
	}
	for index := range manifest.Provides.Functions {
		if manifest.Provides.Functions[index].ID == FunctionRedfishCollect {
			function = &manifest.Provides.Functions[index]
			break
		}
	}
	if function == nil {
		t.Fatal("manifest missing server.bmc.redfish.collect")
	}
	if function.Handler.Type != "capability" || function.Handler.ID != CapabilityRedfishInventory {
		t.Fatalf("handler = %+v", function.Handler)
	}
	if function.Category != "collection" || function.CategoryTitle != "采集" || function.CategoryOrder != 20 {
		t.Fatalf("category = %q/%q/%d", function.Category, function.CategoryTitle, function.CategoryOrder)
	}
	if function.SideEffect != "read" || function.Audience != "tool" || function.Mode != "async" {
		t.Fatalf("function flags = side_effect=%q audience=%q mode=%q", function.SideEffect, function.Audience, function.Mode)
	}
	if len(function.SubjectTypes) != 1 || function.SubjectTypes[0] != "server" {
		t.Fatalf("subject_types = %v", function.SubjectTypes)
	}
	outputs := map[string]bool{}
	for _, output := range function.Outputs {
		outputs[output.Name] = true
	}
	for _, want := range []string{"objects", "relations", "evidence"} {
		if !outputs[want] {
			t.Fatalf("function outputs missing %q: %v", want, outputs)
		}
	}
	hasIPMI := false
	for _, credentialType := range manifest.Extension.Access.CredentialTypes {
		if credentialType.ID == "ipmi" {
			hasIPMI = true
		}
	}
	if !hasIPMI {
		t.Fatal("manifest lost IPMI credential type")
	}
}
