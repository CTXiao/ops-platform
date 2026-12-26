package backend

import (
	"sort"
	"strconv"
	"strings"
)

// analyzeInstance normalizes one synthetic observation snapshot into static and
// dynamic fields, role evidence, degradation markers and confirmed edges.
func analyzeInstance(index int, host string, port int, snapshot map[string]Observation, fallbackID string) instanceAnalysis {
	host = strings.TrimSpace(host)
	dg := &degradationList{}
	analysis := instanceAnalysis{index: index}
	object := InstanceObject{ObjectType: "mysql", Dynamic: DynamicFields{Role: RoleUnknown}}

	versionObs, versionPresent := observationFor(snapshot, QueryVersion)
	versionStatus, versionReason := observationStatus(versionObs, versionPresent)
	if versionStatus != StatusOK {
		dg.add("version", versionStatus, versionReason)
	} else {
		parseVersionObservation(versionObs, &object.Static, dg)
	}
	if object.Static.Port <= 0 {
		if port >= 1 && port <= 65535 {
			object.Static.Port = port
		} else {
			object.Static.Port = 3306
		}
	}
	if host != "" {
		object.Identity = host + ":" + strconv.Itoa(object.Static.Port)
		object.IdentityResolved = true
		object.Name = object.Identity
	} else {
		object.Identity = fallbackID
		object.IdentityResolved = false
	}
	subject := object.Identity
	addEvidence := func(category, status string, facts map[string]any) string {
		id := makeEvidenceID(index, subject, category)
		analysis.evidence = append(analysis.evidence, EvidenceItem{ID: id, Subject: subject, Category: category, Status: status, Facts: facts})
		return id
	}
	if versionStatus == StatusOK {
		facts := map[string]any{}
		if object.Static.Version != "" {
			facts["version"] = object.Static.Version
			facts["flavor"] = object.Static.Flavor
		}
		if object.Static.Port > 0 {
			facts["port"] = object.Static.Port
		}
		if object.Static.CharacterSet != "" {
			facts["character_set_server"] = object.Static.CharacterSet
		}
		if object.Static.Collation != "" {
			facts["collation_server"] = object.Static.Collation
		}
		if object.Static.DefaultStorageEngine != "" {
			facts["default_storage_engine"] = object.Static.DefaultStorageEngine
		}
		if len(facts) > 0 {
			addEvidence("version", StatusOK, facts)
		}
	}

	readOnlyObs, readOnlyPresent := observationFor(snapshot, QueryReadOnly)
	readOnlyStatus, readOnlyReason := observationStatus(readOnlyObs, readOnlyPresent)
	if readOnlyStatus != StatusOK {
		dg.add("read_only", readOnlyStatus, readOnlyReason)
	} else {
		parseReadOnlyObservation(readOnlyObs, &object.Dynamic, dg)
		facts := map[string]any{}
		if object.Dynamic.ReadOnly != nil {
			facts["read_only"] = *object.Dynamic.ReadOnly
		}
		if object.Dynamic.SuperReadOnly != nil {
			facts["super_read_only"] = *object.Dynamic.SuperReadOnly
		}
		if len(facts) > 0 {
			addEvidence("read_only", StatusOK, facts)
		}
	}

	replicationConfigObs, replicationConfigPresent := observationFor(snapshot, QueryReplicationConfig)
	replicationConfigStatus, replicationConfigReason := observationStatus(replicationConfigObs, replicationConfigPresent)
	if replicationConfigStatus != StatusOK {
		dg.add("replication_config", replicationConfigStatus, replicationConfigReason)
	} else {
		facts := parseReplicationConfigObservation(replicationConfigObs, &object.Dynamic, &object.Static, dg)
		if len(facts) > 0 {
			addEvidence("replication_config", StatusOK, facts)
		}
	}

	replicaObs, replicaID, replicaPresent := resolveReplicaObservation(snapshot)
	replicaStatus, replicaReason := observationStatus(replicaObs, replicaPresent)
	var replication *ReplicationState
	if replicaStatus != StatusOK {
		dg.add(string(replicaID), replicaStatus, replicaReason)
	} else {
		state, facts, usable := parseReplicaStatusObservation(replicaObs, string(replicaID), dg)
		if usable {
			replication = &state
			object.Dynamic.Replication = replication
			analysis.replicaEvidenceID = addEvidence("replica_status", StatusOK, facts)
		}
	}

	groupObs, groupPresent := observationFor(snapshot, QueryGroupReplicationMembers)
	groupStatus, groupReason := observationStatus(groupObs, groupPresent)
	if groupStatus != StatusOK {
		dg.add("group_replication_members", groupStatus, groupReason)
	} else {
		state, facts, ok := parseGroupMembersObservation(groupObs, dg)
		if ok {
			object.Dynamic.GroupReplication = &state
			addEvidence("group_replication_members", StatusOK, facts)
		}
	}

	wsrepObs, wsrepPresent := observationFor(snapshot, QueryWsrepStatus)
	wsrepStatus, wsrepReason := observationStatus(wsrepObs, wsrepPresent)
	if wsrepStatus != StatusOK {
		dg.add("wsrep_status", wsrepStatus, wsrepReason)
	} else {
		state, facts, ok := parseWsrepObservation(wsrepObs, dg)
		if ok {
			object.Dynamic.Galera = &state
			addEvidence("wsrep_status", StatusOK, facts)
		}
	}

	sourceObs, sourceID, sourcePresent := resolveSourceReplicaObservation(snapshot)
	sourceStatus, sourceReason := observationStatus(sourceObs, sourcePresent)
	sourceUsable := false
	if sourceStatus != StatusOK {
		dg.add(string(sourceID), sourceStatus, sourceReason)
	} else {
		count, usable, facts := parseConnectedReplicasObservation(sourceObs, string(sourceID), &object.Static, dg)
		if usable {
			sourceUsable = true
			analysis.downstreamOwnPositive = count > 0
			analysis.downstreamNoneConfirmed = count == 0
			analysis.downstreamOwnCount = count
			addEvidence("source_replicas", StatusOK, facts)
		}
	}

	schemaObs, schemaPresent := observationFor(snapshot, QuerySchemaStats)
	schemaStatus, schemaReason := observationStatus(schemaObs, schemaPresent)
	if schemaStatus != StatusOK {
		dg.add("schema_stats", schemaStatus, schemaReason)
	} else {
		stats, facts, ok := parseSchemaStatsObservation(schemaObs, dg)
		if ok {
			object.Dynamic.SchemaStats = stats
			addEvidence("schema_stats", StatusOK, facts)
		}
	}

	mgrPresent := object.Dynamic.GroupReplication != nil && object.Dynamic.GroupReplication.Present
	galeraPresent := object.Dynamic.Galera != nil && object.Dynamic.Galera.Present
	mgrExcluded := groupStatus == StatusUnsupported || (groupStatus == StatusOK && object.Dynamic.GroupReplication != nil && !object.Dynamic.GroupReplication.Present)
	wsrepExcluded := wsrepStatus == StatusUnsupported || (wsrepStatus == StatusOK && object.Dynamic.Galera != nil && !object.Dynamic.Galera.Present)
	groupExcluded := mgrExcluded && wsrepExcluded
	analysis.mgrPresent = mgrPresent
	analysis.galeraPresent = galeraPresent
	analysis.groupExcluded = groupExcluded

	if replication != nil {
		for _, channel := range replication.Channels {
			if !channel.EdgeReady {
				continue
			}
			edge := edgeCandidate{target: object.Identity, channel: channel.Name, sourceUUID: channel.SourceUUID}
			if channel.SourceServerID != nil {
				edge.sourceServerID = uint32Pointer(*channel.SourceServerID)
			}
			analysis.edges = append(analysis.edges, edge)
		}
	}

	capabilitySet := map[string]bool{}
	if object.Static.Version != "" {
		capabilitySet["version"] = true
	}
	if object.Dynamic.ReadOnly != nil || object.Dynamic.SuperReadOnly != nil {
		capabilitySet["read_only"] = true
	}
	if object.Dynamic.LogBin != nil && *object.Dynamic.LogBin {
		capabilitySet["binlog"] = true
	}
	if strings.EqualFold(object.Dynamic.GTIDMode, "ON") {
		capabilitySet["gtid"] = true
	}
	if replication != nil {
		capabilitySet["replication_status"] = true
		if replication.Configured {
			capabilitySet["replication"] = true
			for _, channel := range replication.Channels {
				if channel.RelayLogFile != "" || channel.RelayLogPos != nil || channel.RelayLogSpace != nil {
					capabilitySet["relay_log"] = true
				}
			}
		}
	}
	if object.Dynamic.GroupReplication != nil && object.Dynamic.GroupReplication.Present {
		capabilitySet["group_replication"] = true
	}
	if object.Dynamic.Galera != nil && object.Dynamic.Galera.Present {
		capabilitySet["galera"] = true
	}
	if sourceUsable {
		capabilitySet["source_replica_status"] = true
	}
	if analysis.downstreamOwnPositive {
		capabilitySet["connected_replicas"] = true
	}
	if object.Dynamic.SchemaStats != nil {
		capabilitySet["schema_summary"] = true
	}
	capabilities := make([]string, 0, len(capabilitySet))
	for capability := range capabilitySet {
		capabilities = append(capabilities, capability)
	}
	sort.Strings(capabilities)
	analysis.capabilities = capabilities
	object.Degradations = dg.list()
	analysis.object = object
	return analysis
}

func parseVersionObservation(obs Observation, static *StaticFields, dg *degradationList) {
	if len(obs.Columns) == 0 || len(obs.Rows) == 0 {
		dg.add("version", StatusDegraded, "missing_row")
		return
	}
	if len(obs.Rows) > 1 {
		dg.add("version", StatusDegraded, "unexpected_multiple_rows")
	}
	view := newRowView(obs.Columns, obs.Rows[0])
	if !view.has("version") {
		dg.add("version", StatusDegraded, "missing_field:version")
	} else if raw := cleanCell(view.cell("version")); raw == "" {
		dg.add("version", StatusDegraded, "missing_field:version")
	} else if value, ok := sanitizeAllowed(raw, 64, "._+-"); ok {
		static.Version = value
		switch lower := strings.ToLower(value); {
		case strings.Contains(lower, "mariadb"):
			static.Flavor = "mariadb"
		case strings.Contains(lower, "percona"):
			static.Flavor = "percona"
		default:
			static.Flavor = "mysql"
		}
	} else {
		dg.add("version", StatusDegraded, "malformed_field:version")
	}
	if !view.has("port") {
		dg.add("version", StatusDegraded, "missing_field:port")
	} else if raw := cleanCell(view.cell("port")); raw == "" {
		dg.add("version", StatusDegraded, "missing_field:port")
	} else if value, ok := parseUint64Cell(raw); ok && value >= 1 && value <= 65535 {
		static.Port = int(value)
	} else {
		dg.add("version", StatusDegraded, "malformed_field:port")
	}
	parseIdentifier := func(field string, target *string) {
		if !view.has(field) {
			dg.add("version", StatusDegraded, "missing_field:"+field)
			return
		}
		raw := cleanCell(view.cell(field))
		if raw == "" {
			dg.add("version", StatusDegraded, "missing_field:"+field)
			return
		}
		if value, ok := sanitizeAllowed(raw, 64, "_"); ok {
			*target = value
			return
		}
		dg.add("version", StatusDegraded, "malformed_field:"+field)
	}
	parseIdentifier("character_set_server", &static.CharacterSet)
	parseIdentifier("collation_server", &static.Collation)
	parseIdentifier("default_storage_engine", &static.DefaultStorageEngine)
}

func parseReadOnlyObservation(obs Observation, dynamic *DynamicFields, dg *degradationList) {
	assign := func(field string, raw string, present bool, target **bool) {
		if !present {
			dg.add("read_only", StatusDegraded, "missing_field:"+field)
			return
		}
		cleaned := cleanCell(raw)
		if cleaned == "" {
			dg.add("read_only", StatusDegraded, "missing_field:"+field)
			return
		}
		value, ok := parseBoolCell(cleaned)
		if !ok {
			dg.add("read_only", StatusDegraded, "malformed_field:"+field)
			return
		}
		*target = boolPointer(value)
	}
	if kv, isKV := extractKV(obs); isKV {
		raw, present := kv["read_only"]
		assign("read_only", raw, present, &dynamic.ReadOnly)
		raw, present = kv["super_read_only"]
		assign("super_read_only", raw, present, &dynamic.SuperReadOnly)
		return
	}
	if len(obs.Columns) == 0 || len(obs.Rows) == 0 {
		dg.add("read_only", StatusDegraded, "missing_row")
		return
	}
	if len(obs.Rows) > 1 {
		dg.add("read_only", StatusDegraded, "unexpected_multiple_rows")
	}
	view := newRowView(obs.Columns, obs.Rows[0])
	assign("read_only", view.cell("read_only"), view.has("read_only"), &dynamic.ReadOnly)
	assign("super_read_only", view.cell("super_read_only"), view.has("super_read_only"), &dynamic.SuperReadOnly)
}

func parseReplicationConfigObservation(obs Observation, dynamic *DynamicFields, static *StaticFields, dg *degradationList) map[string]any {
	facts := map[string]any{}
	kv, isKV := extractKV(obs)
	var view rowView
	if !isKV {
		if len(obs.Columns) == 0 || len(obs.Rows) == 0 {
			dg.add("replication_config", StatusDegraded, "missing_row")
			return facts
		}
		if len(obs.Rows) > 1 {
			dg.add("replication_config", StatusDegraded, "unexpected_multiple_rows")
		}
		view = newRowView(obs.Columns, obs.Rows[0])
	}
	get := func(names ...string) (string, bool) {
		if isKV {
			for _, name := range names {
				if value, ok := kv[name]; ok {
					return cleanCell(value), true
				}
			}
			return "", false
		}
		for _, name := range names {
			if view.has(name) {
				return cleanCell(view.cell(name)), true
			}
		}
		return "", false
	}
	boolField := func(field string, names []string, target **bool) {
		raw, present := get(names...)
		if !present || raw == "" {
			dg.add("replication_config", StatusDegraded, "missing_field:"+field)
			return
		}
		value, ok := parseBoolCell(raw)
		if !ok {
			dg.add("replication_config", StatusDegraded, "malformed_field:"+field)
			return
		}
		*target = boolPointer(value)
		facts[field] = value
	}
	boolField("log_bin", []string{"log_bin"}, &dynamic.LogBin)
	if raw, present := get("binlog_format"); !present || raw == "" {
		dg.add("replication_config", StatusDegraded, "missing_field:binlog_format")
	} else if value, ok := sanitizeAllowed(strings.ToUpper(raw), 16, "_"); ok && (value == "ROW" || value == "MIXED" || value == "STATEMENT") {
		dynamic.BinlogFormat = value
		facts["binlog_format"] = value
	} else {
		dg.add("replication_config", StatusDegraded, "malformed_field:binlog_format")
	}
	if raw, present := get("gtid_mode"); !present || raw == "" {
		dg.add("replication_config", StatusDegraded, "missing_field:gtid_mode")
	} else if value, ok := sanitizeAllowed(strings.ToUpper(raw), 24, "_"); ok && (value == "ON" || value == "OFF" || value == "ON_PERMISSIVE" || value == "OFF_PERMISSIVE") {
		dynamic.GTIDMode = value
		facts["gtid_mode"] = value
	} else {
		dg.add("replication_config", StatusDegraded, "malformed_field:gtid_mode")
	}
	boolField("enforce_gtid_consistency", []string{"enforce_gtid_consistency"}, &dynamic.EnforceGTIDConsistency)
	boolField("log_replica_updates", []string{"log_replica_updates", "log_slave_updates"}, &dynamic.LogReplicaUpdates)
	if raw, present := get("server_id"); !present || raw == "" {
		dg.add("replication_config", StatusDegraded, "missing_field:server_id")
	} else if value, ok := parseUint32Cell(raw); ok {
		static.ServerID = uint32Pointer(value)
		facts["server_id"] = value
	} else {
		dg.add("replication_config", StatusDegraded, "malformed_field:server_id")
	}
	if raw, present := get("server_uuid"); !present || raw == "" {
		dg.add("replication_config", StatusDegraded, "missing_field:server_uuid")
	} else if value, ok := validUUID(raw); ok {
		static.ServerUUID = value
		facts["server_uuid"] = value
	} else {
		dg.add("replication_config", StatusDegraded, "malformed_field:server_uuid")
	}
	return facts
}

// appendDegradation adds one explicit, de-duplicated degradation to an object.
func appendDegradation(object *InstanceObject, scope, status, reason string) {
	for _, item := range object.Degradations {
		if item.Scope == scope && item.Status == status && item.Reason == reason {
			return
		}
	}
	object.Degradations = append(object.Degradations, Degradation{Scope: scope, Status: status, Reason: reason})
}

func addCapabilityToken(tokens []string, token string) []string {
	for _, existing := range tokens {
		if existing == token {
			return tokens
		}
	}
	tokens = append(tokens, token)
	sort.Strings(tokens)
	return tokens
}
