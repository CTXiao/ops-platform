package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

func (c *redfishCollector) normalizeManager(path string, detail redfishManagerDetail) string {
	missing := make([]string, 0)
	id := observeString(detail.ID, "id", &missing)
	name := observeString(detail.Name, "name", &missing)
	manufacturer := observeString(detail.Manufacturer, "manufacturer", &missing)
	model := observeString(detail.Model, "model", &missing)
	firmware := observeString(detail.FirmwareVersion, "firmware_version", &missing)
	managerType := observeString(detail.ManagerType, "manager_type", &missing)
	status := observeStatus(detail.Status, "status.", &missing)
	servers := c.allowedLinks(detail.Links.ManagerForServers)
	chassis := c.allowedLinks(detail.Links.ManagerForChassis)
	logs := c.allowedLinks([]redfishLink{detail.LogServices})
	for _, target := range servers {
		c.addPending(path, target, "manages", "Manager.Links.ManagerForServers")
	}
	for _, target := range chassis {
		c.addPending(path, target, "manages", "Manager.Links.ManagerForChassis")
	}
	attributes := RedfishManager{
		ID: id, Name: name, Manufacturer: manufacturer, Model: model,
		FirmwareVersion: firmware, ManagerType: managerType, Status: status,
		ManagerForServers: servers, ManagerForChassis: chassis, LogServices: logs,
	}
	semantics := map[string]string{
		"id": "static", "name": "static", "manufacturer": "static", "model": "static",
		"firmware_version": "static", "manager_type": "static", "status": "runtime",
		"manager_for_servers": "static", "manager_for_chassis": "static", "log_services": "static",
	}
	c.managerPaths = append(c.managerPaths, path)
	return c.addObject("bmc_manager", path, name, missing, semantics, attributes)
}

func completenessFromMissing(missing []string, anyKnown bool) string {
	if len(missing) == 0 {
		return RedfishStatusComplete
	}
	if anyKnown {
		return RedfishStatusPartial
	}
	return "unknown"
}

func normalizeProcessorSummary(input redfishProcessorSummaryJSON) (RedfishProcessorSummary, []string) {
	missing := make([]string, 0)
	count := observeInt(input.Count, "count", &missing)
	model := observeString(input.Model, "model", &missing)
	totalCores := observeInt(input.TotalCores, "total_cores", &missing)
	totalThreads := observeInt(input.TotalThreads, "total_threads", &missing)
	health := "unknown"
	if input.Status == nil || strings.TrimSpace(input.Status.Health) == "" {
		missing = append(missing, "health")
	} else {
		health = strings.TrimSpace(input.Status.Health)
	}
	anyKnown := count.Known || model != "unknown" || totalCores.Known || totalThreads.Known || health != "unknown"
	summary := RedfishProcessorSummary{
		Count: count, Model: model, TotalCores: totalCores, TotalThreads: totalThreads,
		Health: health, Completeness: completenessFromMissing(missing, anyKnown), MissingFields: missing,
	}
	return summary, missing
}

func normalizeMemorySummary(input redfishMemorySummaryJSON) (RedfishMemorySummary, []string) {
	missing := make([]string, 0)
	total := observeFloat(input.TotalSystemMemoryGiB, "total_system_memory_gib", &missing)
	health := "unknown"
	if input.Status == nil || strings.TrimSpace(input.Status.Health) == "" {
		missing = append(missing, "health")
	} else {
		health = strings.TrimSpace(input.Status.Health)
	}
	anyKnown := total.Known || health != "unknown"
	summary := RedfishMemorySummary{
		TotalSystemMemoryGiB: total, Health: health,
		Completeness: completenessFromMissing(missing, anyKnown), MissingFields: missing,
	}
	return summary, missing
}

func (c *redfishCollector) normalizeSystem(path string, detail redfishSystemDetail) string {
	missing := make([]string, 0)
	id := observeString(detail.ID, "id", &missing)
	name := observeString(detail.Name, "name", &missing)
	manufacturer := observeString(detail.Manufacturer, "manufacturer", &missing)
	model := observeString(detail.Model, "model", &missing)
	bios := observeString(detail.BiosVersion, "bios_version", &missing)
	powerState := observeString(detail.PowerState, "power_state", &missing)
	status := observeStatus(detail.Status, "status.", &missing)
	processorSummary, processorMissing := normalizeProcessorSummary(detail.ProcessorSummary)
	for _, field := range processorMissing {
		missing = append(missing, "processor_summary."+field)
	}
	memorySummary, memoryMissing := normalizeMemorySummary(detail.MemorySummary)
	for _, field := range memoryMissing {
		missing = append(missing, "memory_summary."+field)
	}
	managedBy := c.allowedLinks(detail.Links.ManagedBy)
	for _, managerPath := range managedBy {
		c.addPending(managerPath, path, "manages", "System.Links.ManagedBy")
	}
	logs := c.allowedLinks([]redfishLink{detail.LogServices})
	attributes := RedfishSystem{
		ID: id, Name: name, Manufacturer: manufacturer, Model: model,
		BIOSVersion: bios, PowerState: powerState, Status: status,
		ProcessorSummary: processorSummary, MemorySummary: memorySummary,
		ProcessorsRef:         c.allowedLink(detail.Processors),
		MemoryRef:             c.allowedLink(detail.Memory),
		StorageRef:            c.allowedLink(detail.Storage),
		EthernetInterfacesRef: c.allowedLink(detail.EthernetInterfaces),
		LogServices:           logs,
	}
	semantics := map[string]string{
		"id": "static", "name": "static", "manufacturer": "static", "model": "static",
		"bios_version": "static", "power_state": "runtime", "status": "runtime",
		"processor_summary": "mixed", "memory_summary": "mixed",
		"processors_ref": "static", "memory_ref": "static", "storage_ref": "static",
		"ethernet_interfaces_ref": "static", "log_services": "static",
	}
	return c.addObject("system", path, name, missing, semantics, attributes)
}

func (c *redfishCollector) normalizeChassis(path string, detail redfishChassisDetail) string {
	missing := make([]string, 0)
	id := observeString(detail.ID, "id", &missing)
	name := observeString(detail.Name, "name", &missing)
	chassisType := observeString(detail.ChassisType, "chassis_type", &missing)
	manufacturer := observeString(detail.Manufacturer, "manufacturer", &missing)
	model := observeString(detail.Model, "model", &missing)
	powerState := observeString(detail.PowerState, "power_state", &missing)
	status := observeStatus(detail.Status, "status.", &missing)
	computerSystems := c.allowedLinks(detail.Links.ComputerSystems)
	managedBy := c.allowedLinks(detail.Links.ManagedBy)
	contains := c.allowedLinks(detail.Links.Contains)
	for _, target := range computerSystems {
		c.addPending(path, target, "contains", "Chassis.Links.ComputerSystems")
	}
	for _, managerPath := range managedBy {
		c.addPending(managerPath, path, "manages", "Chassis.Links.ManagedBy")
	}
	for _, target := range contains {
		c.addPending(path, target, "contains", "Chassis.Links.Contains")
	}
	pcieRef := ""
	if links, err := parseRedfishLinkList(detail.PCIeDevices); err == nil && len(links) > 0 {
		pcieRef = c.allowedLink(links[0])
	}
	attributes := RedfishChassis{
		ID: id, Name: name, ChassisType: chassisType, Manufacturer: manufacturer, Model: model,
		PowerState: powerState, Status: status,
		MemberLinks:        RedfishChassisMemberLinks{ComputerSystems: computerSystems, ManagedBy: managedBy, Contains: contains},
		PowerRef:           c.allowedLink(detail.Power),
		ThermalRef:         c.allowedLink(detail.Thermal),
		SensorsRef:         c.allowedLink(detail.Sensors),
		NetworkAdaptersRef: c.allowedLink(detail.NetworkAdapters),
		PCIeDevicesRef:     pcieRef,
		LogServices:        c.allowedLinks([]redfishLink{detail.LogServices}),
	}
	semantics := map[string]string{
		"id": "static", "name": "static", "chassis_type": "static", "manufacturer": "static",
		"model": "static", "power_state": "runtime", "status": "runtime", "member_links": "static",
		"power_ref": "static", "thermal_ref": "static", "sensors_ref": "static",
		"network_adapters_ref": "static", "pcie_devices_ref": "static", "log_services": "static",
	}
	return c.addObject("chassis", path, name, missing, semantics, attributes)
}

func (c *redfishCollector) normalizeFirmware(path string, detail redfishFirmwareDetail) string {
	missing := make([]string, 0)
	id := observeString(detail.ID, "id", &missing)
	name := observeString(detail.Name, "name", &missing)
	version := observeString(detail.Version, "version", &missing)
	updateable := observeBool(detail.Updateable, "updateable", &missing)
	status := observeStatus(detail.Status, "status.", &missing)

	// Ownership is observation-based: only a same-origin, whitelisted reference
	// explicitly present on this firmware resource that exactly matches a
	// discovered Manager object creates a belongs_to edge. Collection membership,
	// resource names and manager order are never used to guess an owner.
	managers := make(map[string]bool, len(c.managerPaths))
	for _, managerPath := range c.managerPaths {
		managers[managerPath] = true
	}
	managerRefs := make([]string, 0)
	matched := make(map[string]bool)
	ownership := "unknown"
	sources := []struct {
		field string
		raw   json.RawMessage
	}{
		{field: "RelatedItem", raw: detail.RelatedItem},
		{field: "Links", raw: detail.Links},
		{field: "Managers", raw: detail.Managers},
	}
	for _, source := range sources {
		for _, reference := range redfishFirmwareReferences(source.field, source.raw) {
			resolved, rerr := c.client.resolveLink(reference.link)
			if rerr != nil {
				continue
			}
			if !managers[resolved.resourcePath] || matched[resolved.resourcePath] {
				continue
			}
			matched[resolved.resourcePath] = true
			managerRefs = append(managerRefs, resolved.resourcePath)
			ownership = "explicit"
			c.addPending(path, resolved.resourcePath, "belongs_to", "FirmwareInventory."+reference.field)
		}
	}

	attributes := RedfishFirmware{
		ID: id, Name: name, Version: version, Updateable: updateable, Status: status,
		Ownership: ownership, ManagerRefs: managerRefs,
	}
	semantics := map[string]string{
		"id": "static", "name": "static", "version": "static", "updateable": "static", "status": "runtime",
		"ownership": "static", "manager_refs": "static",
	}
	return c.addObject("firmware", path, name, missing, semantics, attributes)
}

func (c *redfishCollector) normalizeProcessor(path string, detail redfishProcessorDetail) string {
	missing := make([]string, 0)
	id := observeString(detail.ID, "id", &missing)
	name := id
	socket := observeString(detail.Socket, "socket", &missing)
	model := observeString(detail.Model, "model", &missing)
	manufacturer := observeString(detail.Manufacturer, "manufacturer", &missing)
	totalCores := observeInt(detail.TotalCores, "total_cores", &missing)
	totalThreads := observeInt(detail.TotalThreads, "total_threads", &missing)
	maxSpeed := observeInt(detail.MaxSpeedMHz, "max_speed_mhz", &missing)
	status := observeStatus(detail.Status, "status.", &missing)
	attributes := RedfishProcessor{
		ID: id, Socket: socket, Model: model, Manufacturer: manufacturer,
		TotalCores: totalCores, TotalThreads: totalThreads, MaxSpeedMHz: maxSpeed, Status: status,
	}
	semantics := map[string]string{
		"id": "static", "socket": "static", "model": "static", "manufacturer": "static",
		"total_cores": "static", "total_threads": "static", "max_speed_mhz": "static", "status": "runtime",
	}
	return c.addObject("processor", path, name, missing, semantics, attributes)
}

func (c *redfishCollector) normalizeMemory(path string, detail redfishMemoryDetail) string {
	missing := make([]string, 0)
	id := observeString(detail.ID, "id", &missing)
	name := id
	manufacturer := observeString(detail.Manufacturer, "manufacturer", &missing)
	deviceType := observeString(detail.MemoryDeviceType, "memory_device_type", &missing)
	capacity := observeInt(detail.CapacityMiB, "capacity_mib", &missing)
	speed := observeInt(detail.OperatingSpeedMhz, "operating_speed_mhz", &missing)
	rank := observeInt(detail.RankCount, "rank_count", &missing)
	status := observeStatus(detail.Status, "status.", &missing)
	attributes := RedfishMemory{
		ID: id, Manufacturer: manufacturer, MemoryDeviceType: deviceType,
		CapacityMiB: capacity, OperatingSpeedMHz: speed, RankCount: rank, Status: status,
	}
	semantics := map[string]string{
		"id": "static", "manufacturer": "static", "memory_device_type": "static",
		"capacity_mib": "static", "operating_speed_mhz": "static", "rank_count": "static", "status": "runtime",
	}
	return c.addObject("memory", path, name, missing, semantics, attributes)
}

func (c *redfishCollector) normalizeStorage(path string, detail redfishStorageDetail, driveRefs []string) string {
	missing := make([]string, 0)
	id := observeString(detail.ID, "id", &missing)
	name := observeString(detail.Name, "name", &missing)
	status := observeStatus(detail.Status, "status.", &missing)
	controllers := make([]RedfishStorageController, 0, len(detail.StorageControllers))
	if len(detail.StorageControllers) == 0 {
		missing = append(missing, "storage_controllers")
	}
	for index, controller := range detail.StorageControllers {
		localMissing := make([]string, 0)
		memberID := observeString(controller.MemberID, "member_id", &localMissing)
		controllerName := observeString(controller.Name, "name", &localMissing)
		manufacturer := observeString(controller.Manufacturer, "manufacturer", &localMissing)
		model := observeString(controller.Model, "model", &localMissing)
		firmware := observeString(controller.FirmwareVersion, "firmware_version", &localMissing)
		controllerStatus := observeStatus(controller.Status, "status.", &localMissing)
		for _, field := range localMissing {
			missing = append(missing, fmt.Sprintf("storage_controllers[%d].%s", index, field))
		}
		controllers = append(controllers, RedfishStorageController{
			MemberID: memberID, Name: controllerName, Manufacturer: manufacturer, Model: model,
			FirmwareVersion: firmware, Status: controllerStatus,
		})
	}
	attributes := RedfishStorage{
		ID: id, Name: name, Status: status, Controllers: controllers, DriveRefs: driveRefs,
	}
	semantics := map[string]string{
		"id": "static", "name": "static", "status": "runtime", "controllers": "mixed", "drive_refs": "static",
	}
	return c.addObject("storage", path, name, missing, semantics, attributes)
}

func (c *redfishCollector) normalizeDrive(path string, detail redfishDriveDetail) string {
	missing := make([]string, 0)
	id := observeString(detail.ID, "id", &missing)
	name := observeString(detail.Name, "name", &missing)
	manufacturer := observeString(detail.Manufacturer, "manufacturer", &missing)
	model := observeString(detail.Model, "model", &missing)
	mediaType := observeString(detail.MediaType, "media_type", &missing)
	protocol := observeString(detail.Protocol, "protocol", &missing)
	capacity := observeInt(detail.CapacityBytes, "capacity_bytes", &missing)
	status := observeStatus(detail.Status, "status.", &missing)
	attributes := RedfishDrive{
		ID: id, Name: name, Manufacturer: manufacturer, Model: model,
		MediaType: mediaType, Protocol: protocol, CapacityBytes: capacity, Status: status,
	}
	semantics := map[string]string{
		"id": "static", "name": "static", "manufacturer": "static", "model": "static",
		"media_type": "static", "protocol": "static", "capacity_bytes": "static", "status": "runtime",
	}
	return c.addObject("drive", path, name, missing, semantics, attributes)
}

func (c *redfishCollector) normalizeEthernetInterface(path string, detail redfishEthernetInterfaceDetail) string {
	missing := make([]string, 0)
	id := observeString(detail.ID, "id", &missing)
	name := observeString(detail.Name, "name", &missing)
	linkStatus := observeString(detail.LinkStatus, "link_status", &missing)
	speed := observeInt(detail.SpeedMbps, "speed_mbps", &missing)
	status := observeStatus(detail.Status, "status.", &missing)
	attributes := RedfishEthernetInterface{ID: id, Name: name, LinkStatus: linkStatus, SpeedMbps: speed, Status: status}
	semantics := map[string]string{
		"id": "static", "name": "static", "link_status": "runtime", "speed_mbps": "runtime", "status": "runtime",
	}
	return c.addObject("ethernet_interface", path, name, missing, semantics, attributes)
}

func (c *redfishCollector) normalizeNetworkAdapter(path string, detail redfishNetworkAdapterDetail) string {
	missing := make([]string, 0)
	id := observeString(detail.ID, "id", &missing)
	name := observeString(detail.Name, "name", &missing)
	manufacturer := observeString(detail.Manufacturer, "manufacturer", &missing)
	model := observeString(detail.Model, "model", &missing)
	status := observeStatus(detail.Status, "status.", &missing)
	attributes := RedfishNetworkAdapter{ID: id, Name: name, Manufacturer: manufacturer, Model: model, Status: status}
	semantics := map[string]string{
		"id": "static", "name": "static", "manufacturer": "static", "model": "static", "status": "runtime",
	}
	return c.addObject("network_adapter", path, name, missing, semantics, attributes)
}

func (c *redfishCollector) normalizePCIeDevice(path string, detail redfishPCIeDeviceDetail) string {
	missing := make([]string, 0)
	id := observeString(detail.ID, "id", &missing)
	name := observeString(detail.Name, "name", &missing)
	manufacturer := observeString(detail.Manufacturer, "manufacturer", &missing)
	model := observeString(detail.Model, "model", &missing)
	deviceType := observeString(detail.DeviceType, "device_type", &missing)
	maxType := "unknown"
	var maxLanes KnownInt
	if detail.PCIeInterface == nil {
		missing = append(missing, "max_pcie_type", "max_lanes")
	} else {
		maxType = observeString(detail.PCIeInterface.MaxPCIeType, "max_pcie_type", &missing)
		maxLanes = observeInt(detail.PCIeInterface.MaxLanes, "max_lanes", &missing)
	}
	status := observeStatus(detail.Status, "status.", &missing)
	attributes := RedfishPCIeDevice{
		ID: id, Name: name, Manufacturer: manufacturer, Model: model, DeviceType: deviceType,
		MaxPCIeType: maxType, MaxLanes: maxLanes, Status: status,
	}
	semantics := map[string]string{
		"id": "static", "name": "static", "manufacturer": "static", "model": "static",
		"device_type": "static", "max_pcie_type": "static", "max_lanes": "static", "status": "runtime",
	}
	return c.addObject("pcie_device", path, name, missing, semantics, attributes)
}

func (c *redfishCollector) normalizeSensor(path string, detail redfishSensorDetail) string {
	missing := make([]string, 0)
	id := observeString(detail.ID, "id", &missing)
	name := observeString(detail.Name, "name", &missing)
	readingType := observeString(detail.ReadingType, "reading_type", &missing)
	readingUnits := observeString(detail.ReadingUnits, "reading_units", &missing)
	reading := observeFloat(detail.Reading, "reading", &missing)
	status := observeStatus(detail.Status, "status.", &missing)
	attributes := RedfishSensor{
		ID: id, Name: name, ReadingType: readingType, ReadingUnits: readingUnits, Reading: reading, Status: status,
	}
	semantics := map[string]string{
		"id": "static", "name": "static", "reading_type": "static", "reading_units": "static",
		"reading": "runtime", "status": "runtime",
	}
	return c.addObject("sensor", path, name, missing, semantics, attributes)
}

func (c *redfishCollector) normalizePower(path string, detail redfishPowerDetail) string {
	missing := make([]string, 0)
	id := observeString(detail.ID, "id", &missing)
	name := observeString(detail.Name, "name", &missing)
	controls := make([]RedfishPowerControl, 0, len(detail.PowerControl))
	if len(detail.PowerControl) == 0 {
		missing = append(missing, "power_controls")
	}
	for index, control := range detail.PowerControl {
		localMissing := make([]string, 0)
		memberID := observeString(control.MemberID, "member_id", &localMissing)
		controlName := observeString(control.Name, "name", &localMissing)
		consumed := observeFloat(control.PowerConsumedWatts, "power_consumed_watts", &localMissing)
		capacity := observeFloat(control.PowerCapacityWatts, "power_capacity_watts", &localMissing)
		var limitValue *float64
		if control.PowerLimit != nil {
			limitValue = control.PowerLimit.LimitInWatts
		}
		limit := observeFloat(limitValue, "power_limit_in_watts", &localMissing)
		controlStatus := observeStatus(control.Status, "status.", &localMissing)
		for _, field := range localMissing {
			missing = append(missing, fmt.Sprintf("power_controls[%d].%s", index, field))
		}
		controls = append(controls, RedfishPowerControl{
			MemberID: memberID, Name: controlName, PowerConsumedWatts: consumed,
			PowerCapacityWatts: capacity, PowerLimitInWatts: limit, Status: controlStatus,
		})
	}
	if len(detail.PowerSupplies) == 0 {
		missing = append(missing, "power_supplies")
	}
	attributes := RedfishPower{ID: id, Name: name, PowerControls: controls}
	semantics := map[string]string{
		"id": "static", "name": "static", "power_controls": "runtime",
	}
	powerID := c.addObject("power", path, name, missing, semantics, attributes)
	for index, supply := range detail.PowerSupplies {
		localMissing := make([]string, 0)
		memberID := observeString(supply.MemberID, "member_id", &localMissing)
		supplyName := observeString(supply.Name, "name", &localMissing)
		manufacturer := observeString(supply.Manufacturer, "manufacturer", &localMissing)
		model := observeString(supply.Model, "model", &localMissing)
		firmware := observeString(supply.FirmwareVersion, "firmware_version", &localMissing)
		supplyType := observeString(supply.PowerSupplyType, "power_supply_type", &localMissing)
		capacity := observeFloat(supply.CapacityWatts, "capacity_watts", &localMissing)
		lastOutput := observeFloat(supply.LastPowerOutputWatts, "last_power_output_watts", &localMissing)
		supplyStatus := observeStatus(supply.Status, "status.", &localMissing)
		segment := memberID
		if segment == "unknown" {
			segment = fmt.Sprintf("index-%d", index)
		}
		source := path + "#" + segment
		supplyAttributes := RedfishPowerSupply{
			ID: memberID, MemberID: memberID, Name: supplyName, Manufacturer: manufacturer, Model: model,
			FirmwareVersion: firmware, PowerSupplyType: supplyType, CapacityWatts: capacity,
			LastPowerOutputWatts: lastOutput, Status: supplyStatus,
		}
		supplySemantics := map[string]string{
			"id": "static", "member_id": "static", "name": "static", "manufacturer": "static",
			"model": "static", "firmware_version": "static", "power_supply_type": "static",
			"capacity_watts": "static", "last_power_output_watts": "runtime", "status": "runtime",
		}
		supplyID := c.addObject("power_supply", source, supplyName, localMissing, supplySemantics, supplyAttributes)
		c.addRelation(powerID, supplyID, "contains", "Power.PowerSupplies")
	}
	return powerID
}

func (c *redfishCollector) normalizeThermal(path string, detail redfishThermalDetail) string {
	missing := make([]string, 0)
	id := observeString(detail.ID, "id", &missing)
	name := observeString(detail.Name, "name", &missing)
	if len(detail.Temperatures) == 0 && len(detail.Fans) == 0 {
		missing = append(missing, "temperatures", "fans")
	}
	temperatures := make([]RedfishTemperature, 0, len(detail.Temperatures))
	for index, temperature := range detail.Temperatures {
		localMissing := make([]string, 0)
		memberID := observeString(temperature.MemberID, "member_id", &localMissing)
		sensorName := observeString(temperature.Name, "name", &localMissing)
		reading := observeFloat(temperature.ReadingCelsius, "reading_celsius", &localMissing)
		sensorStatus := observeStatus(temperature.Status, "status.", &localMissing)
		for _, field := range localMissing {
			missing = append(missing, fmt.Sprintf("temperatures[%d].%s", index, field))
		}
		temperatures = append(temperatures, RedfishTemperature{MemberID: memberID, Name: sensorName, ReadingCelsius: reading, Status: sensorStatus})
	}
	fans := make([]RedfishFan, 0, len(detail.Fans))
	for index, fan := range detail.Fans {
		localMissing := make([]string, 0)
		memberID := observeString(fan.MemberID, "member_id", &localMissing)
		fanName := observeString(fan.Name, "name", &localMissing)
		reading := observeFloat(fan.Reading, "reading", &localMissing)
		units := observeString(fan.ReadingUnits, "reading_units", &localMissing)
		fanStatus := observeStatus(fan.Status, "status.", &localMissing)
		for _, field := range localMissing {
			missing = append(missing, fmt.Sprintf("fans[%d].%s", index, field))
		}
		fans = append(fans, RedfishFan{MemberID: memberID, Name: fanName, Reading: reading, ReadingUnits: units, Status: fanStatus})
	}
	attributes := RedfishThermal{ID: id, Name: name, Temperatures: temperatures, Fans: fans}
	semantics := map[string]string{
		"id": "static", "name": "static", "temperatures": "runtime", "fans": "runtime",
	}
	return c.addObject("thermal", path, name, missing, semantics, attributes)
}

func (c *redfishCollector) collectSystemSubresources(ctx context.Context, systemPath string, detail redfishSystemDetail) {
	if link := strings.TrimSpace(detail.Processors.ODataID); link != "" {
		for _, member := range c.collectMembers(ctx, link) {
			var item redfishProcessorDetail
			if path, ok := c.getJSON(ctx, member, &item); ok {
				c.normalizeProcessor(path, item)
			}
		}
	}
	if link := strings.TrimSpace(detail.Memory.ODataID); link != "" {
		for _, member := range c.collectMembers(ctx, link) {
			var item redfishMemoryDetail
			if path, ok := c.getJSON(ctx, member, &item); ok {
				c.normalizeMemory(path, item)
			}
		}
	}
	if link := strings.TrimSpace(detail.Storage.ODataID); link != "" {
		for _, member := range c.collectMembers(ctx, link) {
			var storageDetail redfishStorageDetail
			storagePath, ok := c.getJSON(ctx, member, &storageDetail)
			if !ok {
				continue
			}
			driveLinks := c.allowedLinks(storageDetail.Drives)
			c.normalizeStorage(storagePath, storageDetail, driveLinks)
			for _, driveLink := range driveLinks {
				var driveDetail redfishDriveDetail
				if drivePath, ok := c.getJSON(ctx, driveLink, &driveDetail); ok {
					c.normalizeDrive(drivePath, driveDetail)
					c.addPending(storagePath, drivePath, "contains", "Storage.Drives")
				}
			}
		}
	}
	if link := strings.TrimSpace(detail.EthernetInterfaces.ODataID); link != "" {
		for _, member := range c.collectMembers(ctx, link) {
			var item redfishEthernetInterfaceDetail
			if path, ok := c.getJSON(ctx, member, &item); ok {
				c.normalizeEthernetInterface(path, item)
			}
		}
	}
	c.collectPCIeDevices(ctx, systemPath, "System.PCIeDevices", detail.PCIeDevices)
}

func (c *redfishCollector) collectChassisSubresources(ctx context.Context, chassisPath string, detail redfishChassisDetail) {
	if link := strings.TrimSpace(detail.Power.ODataID); link != "" {
		var powerDetail redfishPowerDetail
		if powerPath, ok := c.getJSON(ctx, link, &powerDetail); ok {
			c.normalizePower(powerPath, powerDetail)
			c.addPending(chassisPath, powerPath, "contains", "Chassis.Power")
		}
	}
	if link := strings.TrimSpace(detail.Thermal.ODataID); link != "" {
		var thermalDetail redfishThermalDetail
		if thermalPath, ok := c.getJSON(ctx, link, &thermalDetail); ok {
			c.normalizeThermal(thermalPath, thermalDetail)
			c.addPending(chassisPath, thermalPath, "contains", "Chassis.Thermal")
		}
	}
	if link := strings.TrimSpace(detail.Sensors.ODataID); link != "" {
		for _, member := range c.collectMembers(ctx, link) {
			var item redfishSensorDetail
			if sensorPath, ok := c.getJSON(ctx, member, &item); ok {
				c.normalizeSensor(sensorPath, item)
				c.addPending(chassisPath, sensorPath, "contains", "Chassis.Sensors")
			}
		}
	}
	if link := strings.TrimSpace(detail.NetworkAdapters.ODataID); link != "" {
		for _, member := range c.collectMembers(ctx, link) {
			var item redfishNetworkAdapterDetail
			if adapterPath, ok := c.getJSON(ctx, member, &item); ok {
				c.normalizeNetworkAdapter(adapterPath, item)
				c.addPending(chassisPath, adapterPath, "contains", "Chassis.NetworkAdapters")
			}
		}
	}
	c.collectPCIeDevices(ctx, chassisPath, "Chassis.PCIeDevices", detail.PCIeDevices)
}

func (c *redfishCollector) collectPCIeDevices(ctx context.Context, ownerPath, basis string, raw []byte) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return
	}
	links, err := parseRedfishLinkList(raw)
	if err != nil {
		c.addIssue(newRedfishError(RedfishCodeParse, ownerPath, 0, "PCIeDevices link metadata is malformed", nil))
		return
	}
	asCollection := trimmed[0] == '{'
	for _, link := range links {
		if asCollection {
			for _, member := range c.collectMembers(ctx, link.ODataID) {
				c.fetchPCIeDevice(ctx, ownerPath, basis, member)
			}
			continue
		}
		c.fetchPCIeDevice(ctx, ownerPath, basis, strings.TrimSpace(link.ODataID))
	}
}

func (c *redfishCollector) fetchPCIeDevice(ctx context.Context, ownerPath, basis, link string) {
	if link == "" {
		c.addIssue(newRedfishError(RedfishCodeLinkNotAllowed, "", 0, "redfish PCIe link is missing @odata.id", nil))
		return
	}
	resolved, rerr := c.client.resolveLink(link)
	if rerr != nil {
		c.addIssue(rerr)
		return
	}
	key := "pcie:" + resolved.resourcePath
	if c.memberLinks[key] {
		return
	}
	c.memberLinks[key] = true
	var detail redfishPCIeDeviceDetail
	path, ok := c.getJSON(ctx, link, &detail)
	if !ok {
		return
	}
	c.normalizePCIeDevice(path, detail)
	c.addPending(ownerPath, path, "contains", basis)
}
