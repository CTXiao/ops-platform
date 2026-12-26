package backend

import "strings"

func lbInstanceRef(product, rawInstanceID string) string {
	return opaqueRef("lbinst", product+"|"+strings.TrimSpace(rawInstanceID))
}

func lbScope(product, rawInstanceID string) string {
	if id := strings.TrimSpace(rawInstanceID); id != "" {
		return lbInstanceRef(product, id)
	}
	return "unscoped"
}

type lbInstanceSnapshot struct {
	Product      string   `json:"product"`
	InstanceID   string   `json:"instance_id"`
	Version      string   `json:"version"`
	State        string   `json:"state"`
	Capabilities []string `json:"capabilities"`
}

// applyLBInstance normalizes *.instance.status. A response that declares a
// different product is rejected as source_mismatch rather than guessed.
func (c *collector) applyLBInstance(product, query string, obs resolvedObservation) {
	if !obs.usable() {
		return
	}
	var raw lbInstanceSnapshot
	if !decodePayload(obs.payload, &raw) {
		c.degrade(query, StatusUnknown, "malformed_payload")
		return
	}
	if !productMatches(raw.Product, product) {
		c.degrade(query, StatusUnknown, "source_mismatch")
		return
	}
	rawID := strings.TrimSpace(raw.InstanceID)
	if rawID == "" {
		c.degrade(query, StatusUnknown, "missing_fields")
		return
	}
	partialReason := ""
	notePartial := func(reason string) {
		if partialReason == "" {
			partialReason = reason
		}
	}
	version, versionOK := safeVersionToken(raw.Version)
	if !versionOK {
		notePartial("missing_fields")
	}
	state := normalizeInstanceState(raw.State)
	if state == "unknown" {
		notePartial("missing_fields")
	}
	capabilities, capsOK := normalizeCapabilities(raw.Capabilities)
	capStatus := "observed"
	if raw.Capabilities == nil {
		capStatus = "unknown"
	}
	if !capsOK {
		notePartial("missing_fields")
	}
	instanceRef := lbInstanceRef(product, rawID)
	c.addObject(Object{
		Type:        ObjectTypeInstance,
		ID:          objectID(ObjectTypeInstance, instanceRef),
		Identity:    instanceRef,
		ProjectID:   c.projectID,
		Source:      query,
		EvidenceIDs: []string{obs.evidenceID},
		ObservedAt:  obs.observedAt,
		Static: InstanceStatic{
			Product:            product,
			Version:            version,
			Capabilities:       capabilities,
			CapabilitiesStatus: capStatus,
		},
		Dynamic: InstanceDynamic{State: state},
	})
	if partialReason != "" {
		c.markPartial(query, partialReason)
	}
}

type lbVSListSnapshot struct {
	Product         string         `json:"product"`
	InstanceID      string         `json:"instance_id"`
	VirtualServices []lbVSSnapshot `json:"virtual_services"`
}

type lbVSSnapshot struct {
	ID            string               `json:"id"`
	AddressFamily string               `json:"address_family"`
	Protocol      string               `json:"protocol"`
	Port          *int                 `json:"port"`
	Scheduler     string               `json:"scheduler"`
	State         string               `json:"state"`
	Health        string               `json:"health"`
	Listeners     []lbListenerSnapshot `json:"listeners"`
}

type lbListenerSnapshot struct {
	ID       string `json:"id"`
	Protocol string `json:"protocol"`
	Port     *int   `json:"port"`
	State    string `json:"state"`
}

// applyLBVirtualServices normalizes *.vs.list. VS addresses are never read
// into output models; only normalized family/protocol/port/scheduler summaries
// and opaque identities are retained.
func (c *collector) applyLBVirtualServices(product, query string, obs resolvedObservation) {
	if !obs.usable() {
		return
	}
	var raw lbVSListSnapshot
	if !decodePayload(obs.payload, &raw) {
		c.degrade(query, StatusUnknown, "malformed_payload")
		return
	}
	if !productMatches(raw.Product, product) {
		c.degrade(query, StatusUnknown, "source_mismatch")
		return
	}
	if raw.VirtualServices == nil {
		c.degrade(query, StatusUnknown, "missing_fields")
		return
	}
	partialReason := ""
	notePartial := func(reason string) {
		if partialReason == "" {
			partialReason = reason
		}
	}
	rawInstance := strings.TrimSpace(raw.InstanceID)
	if rawInstance == "" {
		notePartial("missing_fields")
	}
	scope := lbScope(product, rawInstance)
	services := raw.VirtualServices
	if len(services) > c.maxEntities {
		services = services[:c.maxEntities]
		notePartial("limit_exceeded")
	}
	for _, service := range services {
		rawID := strings.TrimSpace(service.ID)
		if rawID == "" {
			notePartial("missing_fields")
			continue
		}
		vsRef := opaqueRef("lbvs", product+"|"+scope+"|"+rawID)
		vsObjID := objectID(ObjectTypeVirtualService, vsRef)
		family := normalizeAddressFamily(service.AddressFamily)
		if family == "unknown" {
			notePartial("missing_fields")
		}
		protocol := normalizeProtocol(service.Protocol)
		if protocol == "unknown" {
			notePartial("missing_fields")
		}
		port, portOK := cleanPort(service.Port)
		if !portOK {
			notePartial("missing_fields")
		}
		scheduler := normalizeScheduler(service.Scheduler)
		if scheduler == "unknown" {
			notePartial("missing_fields")
		}
		state := normalizeVirtualServiceState(service.State)
		if state == "unknown" {
			notePartial("missing_fields")
		}
		health := normalizeHealth(service.Health)
		if health == "unknown" {
			notePartial("missing_fields")
		}
		c.addObject(Object{
			Type:        ObjectTypeVirtualService,
			ID:          vsObjID,
			Identity:    vsRef,
			ProjectID:   c.projectID,
			Source:      query,
			EvidenceIDs: []string{obs.evidenceID},
			ObservedAt:  obs.observedAt,
			Static: VirtualServiceStatic{
				Product:       product,
				AddressFamily: family,
				Protocol:      protocol,
				Port:          port,
				Scheduler:     scheduler,
			},
			Dynamic: VirtualServiceDynamic{State: state, Health: health},
		})
		if scope != "unscoped" {
			c.addRelation(RelationContains, objectID(ObjectTypeInstance, scope), vsObjID, obs.evidenceID)
		}
		if service.Listeners == nil {
			notePartial("missing_fields")
			continue
		}
		listeners := service.Listeners
		if len(listeners) > c.maxEntities {
			listeners = listeners[:c.maxEntities]
			notePartial("limit_exceeded")
		}
		for _, listener := range listeners {
			listenerID := strings.TrimSpace(listener.ID)
			if listenerID == "" {
				notePartial("missing_fields")
				continue
			}
			listenerProtocol := normalizeProtocol(listener.Protocol)
			if listenerProtocol == "unknown" {
				notePartial("missing_fields")
			}
			listenerPort, listenerPortOK := cleanPort(listener.Port)
			if !listenerPortOK {
				notePartial("missing_fields")
			}
			listenerState := normalizeVirtualServiceState(listener.State)
			if listenerState == "unknown" {
				notePartial("missing_fields")
			}
			listenerRef := opaqueRef("lblis", product+"|"+scope+"|"+vsRef+"|"+listenerID)
			listenerObjID := objectID(ObjectTypeListener, listenerRef)
			c.addObject(Object{
				Type:        ObjectTypeListener,
				ID:          listenerObjID,
				Identity:    listenerRef,
				ProjectID:   c.projectID,
				Source:      query,
				EvidenceIDs: []string{obs.evidenceID},
				ObservedAt:  obs.observedAt,
				Static: ListenerStatic{
					Product:  product,
					Protocol: listenerProtocol,
					Port:     listenerPort,
				},
				Dynamic: ListenerDynamic{State: listenerState},
			})
			c.addRelation(RelationExposes, vsObjID, listenerObjID, obs.evidenceID)
		}
	}
	if partialReason != "" {
		c.markPartial(query, partialReason)
	}
}

type lbRSListSnapshot struct {
	Product     string         `json:"product"`
	InstanceID  string         `json:"instance_id"`
	RealServers []lbRSSnapshot `json:"real_servers"`
}

type lbRSSnapshot struct {
	ID                string                   `json:"id"`
	VSID              string                   `json:"vs_id"`
	Weight            *int                     `json:"weight"`
	State             string                   `json:"state"`
	Health            string                   `json:"health"`
	HealthCheckResult string                   `json:"health_check_result"`
	AdminState        string                   `json:"admin_state"`
	MonitorID         string                   `json:"monitor_id"`
	HealthCheck       *lbRSHealthCheckSnapshot `json:"health_check"`
}

type lbRSHealthCheckSnapshot struct {
	Result string `json:"result"`
}

// applyLBRealServers normalizes *.rs.list. Backend addresses are never read
// into output models; identities come only from explicit opaque IDs.
func (c *collector) applyLBRealServers(product, query string, obs resolvedObservation) {
	if !obs.usable() {
		return
	}
	var raw lbRSListSnapshot
	if !decodePayload(obs.payload, &raw) {
		c.degrade(query, StatusUnknown, "malformed_payload")
		return
	}
	if !productMatches(raw.Product, product) {
		c.degrade(query, StatusUnknown, "source_mismatch")
		return
	}
	if raw.RealServers == nil {
		c.degrade(query, StatusUnknown, "missing_fields")
		return
	}
	partialReason := ""
	notePartial := func(reason string) {
		if partialReason == "" {
			partialReason = reason
		}
	}
	rawInstance := strings.TrimSpace(raw.InstanceID)
	if rawInstance == "" {
		notePartial("missing_fields")
	}
	scope := lbScope(product, rawInstance)
	servers := raw.RealServers
	if len(servers) > c.maxEntities {
		servers = servers[:c.maxEntities]
		notePartial("limit_exceeded")
	}
	for _, server := range servers {
		rawID := strings.TrimSpace(server.ID)
		if rawID == "" {
			notePartial("missing_fields")
			continue
		}
		rsRef := opaqueRef("lbrs", product+"|"+scope+"|"+rawID)
		rsObjID := objectID(ObjectTypeRealServer, rsRef)
		weight, weightOK := cleanWeight(server.Weight)
		if !weightOK {
			notePartial("missing_fields")
		}
		adminState := normalizeAdminState(server.AdminState)
		if adminState == "unknown" {
			notePartial("missing_fields")
		}
		state := normalizeVirtualServiceState(server.State)
		if state == "unknown" {
			notePartial("missing_fields")
		}
		health := normalizeHealth(server.Health)
		if health == "unknown" {
			notePartial("missing_fields")
		}
		checkRaw := server.HealthCheckResult
		if strings.TrimSpace(checkRaw) == "" && server.HealthCheck != nil {
			checkRaw = server.HealthCheck.Result
		}
		checkResult := normalizeCheckResult(checkRaw)
		if checkResult == "unknown" {
			notePartial("missing_fields")
		}
		c.addObject(Object{
			Type:        ObjectTypeRealServer,
			ID:          rsObjID,
			Identity:    rsRef,
			ProjectID:   c.projectID,
			Source:      query,
			EvidenceIDs: []string{obs.evidenceID},
			ObservedAt:  obs.observedAt,
			Static: RealServerStatic{
				Product:    product,
				Weight:     weight,
				AdminState: adminState,
			},
			Dynamic: RealServerDynamic{State: state, Health: health, HealthCheckResult: checkResult},
		})
		vsID := strings.TrimSpace(server.VSID)
		if vsID == "" {
			notePartial("missing_fields")
		} else {
			vsObjID := objectID(ObjectTypeVirtualService, opaqueRef("lbvs", product+"|"+scope+"|"+vsID))
			c.addRelation(RelationContains, vsObjID, rsObjID, obs.evidenceID)
		}
		if monitorID := strings.TrimSpace(server.MonitorID); monitorID != "" {
			monitorObjID := objectID(ObjectTypeHealthMonitor, opaqueRef("lbhm", product+"|"+scope+"|"+monitorID))
			c.addRelation(RelationMonitors, monitorObjID, rsObjID, obs.evidenceID)
		}
	}
	if partialReason != "" {
		c.markPartial(query, partialReason)
	}
}

type lbHealthSummarySnapshot struct {
	Product      string                  `json:"product"`
	InstanceID   string                  `json:"instance_id"`
	HealthChecks []lbHealthCheckSnapshot `json:"health_checks"`
	Summary      *lbHealthCountsSnapshot `json:"summary"`
}

type lbHealthCheckSnapshot struct {
	ID         string `json:"id"`
	VSID       string `json:"vs_id"`
	Type       string `json:"type"`
	IntervalMS *int   `json:"interval_ms"`
	TimeoutMS  *int   `json:"timeout_ms"`
	Retries    *int   `json:"retries"`
	State      string `json:"state"`
}

type lbHealthCountsSnapshot struct {
	Healthy   *int `json:"healthy"`
	Unhealthy *int `json:"unhealthy"`
	Unknown   *int `json:"unknown"`
}

// applyLBHealth normalizes *.health.summary. Only aggregate counts and health
// check type/config summaries are accepted; session or connection details are
// never read.
func (c *collector) applyLBHealth(product, query string, obs resolvedObservation) {
	if !obs.usable() {
		return
	}
	var raw lbHealthSummarySnapshot
	if !decodePayload(obs.payload, &raw) {
		c.degrade(query, StatusUnknown, "malformed_payload")
		return
	}
	if !productMatches(raw.Product, product) {
		c.degrade(query, StatusUnknown, "source_mismatch")
		return
	}
	if raw.HealthChecks == nil && raw.Summary == nil {
		c.degrade(query, StatusUnknown, "missing_fields")
		return
	}
	partialReason := ""
	notePartial := func(reason string) {
		if partialReason == "" {
			partialReason = reason
		}
	}
	rawInstance := strings.TrimSpace(raw.InstanceID)
	if rawInstance == "" {
		notePartial("missing_fields")
	}
	scope := lbScope(product, rawInstance)
	if raw.HealthChecks != nil {
		checks := raw.HealthChecks
		if len(checks) > c.maxEntities {
			checks = checks[:c.maxEntities]
			notePartial("limit_exceeded")
		}
		for _, check := range checks {
			rawID := strings.TrimSpace(check.ID)
			if rawID == "" {
				notePartial("missing_fields")
				continue
			}
			monitorRef := opaqueRef("lbhm", product+"|"+scope+"|"+rawID)
			monitorObjID := objectID(ObjectTypeHealthMonitor, monitorRef)
			monitorType := normalizeMonitorType(check.Type)
			if monitorType == "unknown" {
				notePartial("missing_fields")
			}
			interval, intervalOK := cleanNonNegative(check.IntervalMS)
			if !intervalOK {
				notePartial("missing_fields")
			}
			timeout, timeoutOK := cleanNonNegative(check.TimeoutMS)
			if !timeoutOK {
				notePartial("missing_fields")
			}
			retries, retriesOK := cleanNonNegative(check.Retries)
			if !retriesOK {
				notePartial("missing_fields")
			}
			state := normalizeVirtualServiceState(check.State)
			if state == "unknown" {
				notePartial("missing_fields")
			}
			c.addObject(Object{
				Type:        ObjectTypeHealthMonitor,
				ID:          monitorObjID,
				Identity:    monitorRef,
				ProjectID:   c.projectID,
				Source:      query,
				EvidenceIDs: []string{obs.evidenceID},
				ObservedAt:  obs.observedAt,
				Static: HealthMonitorStatic{
					Product:     product,
					MonitorType: monitorType,
					IntervalMS:  interval,
					TimeoutMS:   timeout,
					Retries:     retries,
				},
				Dynamic: HealthMonitorDynamic{State: state},
			})
			vsID := strings.TrimSpace(check.VSID)
			if vsID == "" {
				notePartial("missing_fields")
			} else {
				vsObjID := objectID(ObjectTypeVirtualService, opaqueRef("lbvs", product+"|"+scope+"|"+vsID))
				c.addRelation(RelationUses, vsObjID, monitorObjID, obs.evidenceID)
			}
		}
	}
	if raw.Summary == nil {
		notePartial("missing_fields")
	} else {
		healthy, healthyOK := cleanNonNegative(raw.Summary.Healthy)
		unhealthy, unhealthyOK := cleanNonNegative(raw.Summary.Unhealthy)
		unknown, unknownOK := cleanNonNegative(raw.Summary.Unknown)
		if !healthyOK || !unhealthyOK || !unknownOK {
			notePartial("missing_fields")
		}
		if healthy != nil || unhealthy != nil || unknown != nil {
			c.healthSummaries = append(c.healthSummaries, SourceHealthSummary{
				Product:    product,
				Healthy:    healthy,
				Unhealthy:  unhealthy,
				Unknown:    unknown,
				ObservedAt: obs.observedAt,
			})
		} else {
			notePartial("missing_fields")
		}
	}
	if partialReason != "" {
		c.markPartial(query, partialReason)
	}
}
