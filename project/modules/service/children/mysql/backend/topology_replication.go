package backend

import "strings"

// resolveReplicaObservation prefers an ok SHOW REPLICA STATUS observation, then
// accepts SHOW SLAVE STATUS (legacy compatibility). If neither succeeded it
// returns the most relevant present observation for explicit degradation.
func resolveReplicaObservation(snapshot map[string]Observation) (Observation, QueryID, bool) {
	replica, hasReplica := snapshot[string(QueryReplicaStatus)]
	slave, hasSlave := snapshot[string(QuerySlaveStatus)]
	replicaStatus, _ := observationStatus(replica, hasReplica)
	slaveStatus, _ := observationStatus(slave, hasSlave)
	if hasReplica && replicaStatus == StatusOK {
		return replica, QueryReplicaStatus, true
	}
	if hasSlave && slaveStatus == StatusOK {
		return slave, QuerySlaveStatus, true
	}
	if hasReplica {
		return replica, QueryReplicaStatus, true
	}
	if hasSlave {
		return slave, QuerySlaveStatus, true
	}
	return Observation{}, QueryReplicaStatus, false
}

// parseReplicaStatusObservation normalizes replica status rows into channels.
// It accepts both modern Source_*/Replica_* and legacy Master_*/Slave_* column
// names. Rows with missing identity/thread columns degrade to unusable instead
// of guessing a replica or primary role.
func parseReplicaStatusObservation(obs Observation, scope string, dg *degradationList) (ReplicationState, map[string]any, bool) {
	state := ReplicationState{Configured: false, Channels: make([]ReplicationChannel, 0)}
	if len(obs.Rows) == 0 {
		return state, map[string]any{"configured": false, "channel_count": 0, "channels": []map[string]any{}}, true
	}
	if len(obs.Columns) == 0 {
		dg.add(scope, StatusDegraded, "missing_columns")
		return state, nil, false
	}
	first := newRowView(obs.Columns, obs.Rows[0])
	if !first.has("source_uuid", "master_uuid", "source_server_id", "master_server_id") {
		dg.add(scope, StatusDegraded, "missing_field:source_identity")
		return state, nil, false
	}
	if !first.has("replica_io_running", "slave_io_running", "replica_sql_running", "slave_sql_running") {
		dg.add(scope, StatusDegraded, "missing_field:replica_threads")
		return state, nil, false
	}
	ioColumn := first.has("replica_io_running", "slave_io_running")
	sqlColumn := first.has("replica_sql_running", "slave_sql_running")
	if !ioColumn {
		dg.add(scope, StatusDegraded, "missing_field:replica_io_running")
	}
	if !sqlColumn {
		dg.add(scope, StatusDegraded, "missing_field:replica_sql_running")
	}
	if !first.has("source_uuid", "master_uuid") {
		dg.add(scope, StatusDegraded, "missing_field:source_uuid")
	}
	if !first.has("source_server_id", "master_server_id") {
		dg.add(scope, StatusDegraded, "missing_field:source_server_id")
	}
	if !first.has("seconds_behind_source", "seconds_behind_master") {
		dg.add(scope, StatusDegraded, "missing_field:seconds_behind_source")
	}
	if !first.has("auto_position") {
		dg.add(scope, StatusDegraded, "missing_field:auto_position")
	}
	if !first.has("source_log_file", "master_log_file") {
		dg.add(scope, StatusDegraded, "missing_field:source_log_file")
	}
	if !first.has("read_source_log_pos", "read_master_log_pos") {
		dg.add(scope, StatusDegraded, "missing_field:read_source_log_pos")
	}
	if !first.has("exec_source_log_pos", "exec_master_log_pos") {
		dg.add(scope, StatusDegraded, "missing_field:exec_source_log_pos")
	}
	if !first.has("relay_log_file") {
		dg.add(scope, StatusDegraded, "missing_field:relay_log_file")
	}
	if !first.has("relay_log_pos") {
		dg.add(scope, StatusDegraded, "missing_field:relay_log_pos")
	}
	if !first.has("relay_log_space") {
		dg.add(scope, StatusDegraded, "missing_field:relay_log_space")
	}
	if !first.has("retrieved_gtid_set") {
		dg.add(scope, StatusDegraded, "missing_field:retrieved_gtid_set")
	}
	if !first.has("executed_gtid_set") {
		dg.add(scope, StatusDegraded, "missing_field:executed_gtid_set")
	}
	channelFacts := make([]map[string]any, 0, len(obs.Rows))
	for _, row := range obs.Rows {
		view := newRowView(obs.Columns, row)
		channel := ReplicationChannel{}
		if view.has("channel_name", "connection_name") {
			raw := cleanCell(view.cell("channel_name", "connection_name"))
			if raw != "" {
				if value, ok := sanitizeAllowed(raw, 64, "_.-"); ok {
					channel.Name = value
				} else {
					dg.add(scope, StatusDegraded, "malformed_field:channel_name")
				}
			}
		}
		sourceUUID := ""
		if view.has("source_uuid", "master_uuid") {
			raw := cleanCell(view.cell("source_uuid", "master_uuid"))
			if raw != "" {
				if value, ok := validUUID(raw); ok {
					sourceUUID = value
					channel.SourceUUID = value
				} else {
					dg.add(scope, StatusDegraded, "malformed_field:source_uuid")
				}
			}
		}
		var sourceServerID *uint32
		if view.has("source_server_id", "master_server_id") {
			raw := cleanCell(view.cell("source_server_id", "master_server_id"))
			if raw != "" {
				if value, ok := parseUint32Cell(raw); ok {
					sourceServerID = uint32Pointer(value)
					channel.SourceServerID = uint32Pointer(value)
				} else {
					dg.add(scope, StatusDegraded, "malformed_field:source_server_id")
				}
			}
		}
		ioState := ""
		if ioColumn {
			raw := cleanCell(view.cell("replica_io_running", "slave_io_running"))
			if raw != "" {
				ioState = normalizeThreadState(raw)
				if ioState == "unknown" {
					dg.add(scope, StatusDegraded, "malformed_field:replica_io_running")
				}
			}
		}
		channel.IOThread = ioState
		sqlState := ""
		if sqlColumn {
			raw := cleanCell(view.cell("replica_sql_running", "slave_sql_running"))
			if raw != "" {
				sqlState = normalizeThreadState(raw)
				if sqlState == "unknown" {
					dg.add(scope, StatusDegraded, "malformed_field:replica_sql_running")
				}
			}
		}
		channel.SQLThread = sqlState
		var seconds *int64
		if view.has("seconds_behind_source", "seconds_behind_master") {
			raw := cleanCell(view.cell("seconds_behind_source", "seconds_behind_master"))
			if raw != "" {
				if value, ok := parseInt64Cell(raw); ok && value >= 0 {
					seconds = int64Pointer(value)
					channel.SecondsBehindSource = seconds
				} else {
					dg.add(scope, StatusDegraded, "malformed_field:seconds_behind_source")
				}
			}
		}
		var autoPosition *bool
		if view.has("auto_position") {
			raw := cleanCell(view.cell("auto_position"))
			if raw != "" {
				if value, ok := parseBoolCell(raw); ok {
					autoPosition = boolPointer(value)
					channel.AutoPosition = autoPosition
				} else {
					dg.add(scope, StatusDegraded, "malformed_field:auto_position")
				}
			}
		}
		sourceLogFile := ""
		if view.has("source_log_file", "master_log_file") {
			raw := cleanCell(view.cell("source_log_file", "master_log_file"))
			if raw != "" {
				if value, ok := sanitizeAllowed(raw, 128, "_.-"); ok {
					sourceLogFile = value
					channel.SourceLogFile = value
				} else {
					dg.add(scope, StatusDegraded, "malformed_field:source_log_file")
				}
			}
		}
		relayLogFile := ""
		if view.has("relay_log_file") {
			raw := cleanCell(view.cell("relay_log_file"))
			if raw != "" {
				if value, ok := sanitizeAllowed(raw, 128, "_.-"); ok {
					relayLogFile = value
					channel.RelayLogFile = value
				} else {
					dg.add(scope, StatusDegraded, "malformed_field:relay_log_file")
				}
			}
		}
		parsePosition := func(field string, names ...string) *uint64 {
			if !view.has(names...) {
				return nil
			}
			raw := cleanCell(view.cell(names...))
			if raw == "" {
				return nil
			}
			value, ok := parseUint64Cell(raw)
			if !ok {
				dg.add(scope, StatusDegraded, "malformed_field:"+field)
				return nil
			}
			return uint64Pointer(value)
		}
		readPos := parsePosition("read_source_log_pos", "read_source_log_pos", "read_master_log_pos")
		execPos := parsePosition("exec_source_log_pos", "exec_source_log_pos", "exec_master_log_pos")
		relayPos := parsePosition("relay_log_pos", "relay_log_pos")
		relaySpace := parsePosition("relay_log_space", "relay_log_space")
		channel.ReadSourceLogPos = readPos
		channel.ExecSourceLogPos = execPos
		channel.RelayLogPos = relayPos
		channel.RelayLogSpace = relaySpace
		parseGTID := func(field string, names ...string) string {
			if !view.has(names...) {
				return ""
			}
			raw := cleanCell(view.cell(names...))
			if raw == "" {
				return ""
			}
			value, ok := sanitizeGTID(raw, 1024)
			if !ok {
				dg.add(scope, StatusDegraded, "malformed_field:"+field)
				return ""
			}
			return value
		}
		retrievedGTID := parseGTID("retrieved_gtid_set", "retrieved_gtid_set")
		executedGTID := parseGTID("executed_gtid_set", "executed_gtid_set")
		channel.GTIDRetrievedSet = retrievedGTID
		channel.GTIDExecutedSet = executedGTID
		configured := sourceUUID != "" || (sourceServerID != nil && *sourceServerID > 0) || ioState != "" || sqlState != "" || sourceLogFile != "" || relayLogFile != "" || retrievedGTID != "" || executedGTID != ""
		if !configured {
			continue
		}
		hasSource := sourceUUID != "" || (sourceServerID != nil && *sourceServerID > 0)
		if !hasSource {
			dg.add(scope, StatusDegraded, "degraded_channel:missing_source_identity")
		}
		ioRunning := ioState == "yes" || ioState == "connecting"
		sqlRunning := sqlState == "yes"
		threadOK := ioRunning || sqlRunning
		gtidEvidence := autoPosition != nil && *autoPosition && (retrievedGTID != "" || executedGTID != "")
		filePosEvidence := sourceLogFile != "" && ((readPos != nil && *readPos > 0) || (execPos != nil && *execPos > 0))
		edgeReady := hasSource && threadOK && (gtidEvidence || filePosEvidence)
		channel.EdgeReady = edgeReady
		if !edgeReady {
			dg.add("replication_edge", StatusDegraded, "insufficient_edge_evidence")
		}
		state.Channels = append(state.Channels, channel)
		factsEntry := map[string]any{"edge_ready": edgeReady}
		if channel.Name != "" {
			factsEntry["channel"] = channel.Name
		}
		if channel.SourceUUID != "" {
			factsEntry["source_uuid"] = channel.SourceUUID
		}
		if channel.SourceServerID != nil {
			factsEntry["source_server_id"] = *channel.SourceServerID
		}
		if channel.IOThread != "" {
			factsEntry["io_thread"] = channel.IOThread
		}
		if channel.SQLThread != "" {
			factsEntry["sql_thread"] = channel.SQLThread
		}
		if channel.SecondsBehindSource != nil {
			factsEntry["seconds_behind_source"] = *channel.SecondsBehindSource
		}
		if channel.AutoPosition != nil {
			factsEntry["auto_position"] = *channel.AutoPosition
		}
		if channel.RelayLogFile != "" {
			factsEntry["relay_log_file"] = channel.RelayLogFile
		}
		if channel.RelayLogPos != nil {
			factsEntry["relay_log_pos"] = *channel.RelayLogPos
		}
		if channel.RelayLogSpace != nil {
			factsEntry["relay_log_space"] = *channel.RelayLogSpace
		}
		factsEntry["retrieved_gtid_present"] = channel.GTIDRetrievedSet != ""
		factsEntry["executed_gtid_present"] = channel.GTIDExecutedSet != ""
		channelFacts = append(channelFacts, factsEntry)
	}
	state.Configured = len(state.Channels) > 0
	facts := map[string]any{"configured": state.Configured, "channel_count": len(state.Channels), "channels": channelFacts}
	return state, facts, true
}

func parseGroupMembersObservation(obs Observation, dg *degradationList) (GroupReplicationState, map[string]any, bool) {
	var state GroupReplicationState
	if len(obs.Columns) == 0 {
		dg.add("group_replication_members", StatusDegraded, "missing_columns")
		return state, nil, false
	}
	if !newRowView(obs.Columns, nil).has("member_count") {
		dg.add("group_replication_members", StatusDegraded, "missing_field:member_count")
		return state, nil, false
	}
	if len(obs.Rows) == 0 {
		dg.add("group_replication_members", StatusDegraded, "missing_row")
		return state, nil, false
	}
	if len(obs.Rows) > 1 {
		dg.add("group_replication_members", StatusDegraded, "unexpected_multiple_rows")
	}
	view := newRowView(obs.Columns, obs.Rows[0])
	raw := cleanCell(view.cell("member_count"))
	if raw == "" {
		dg.add("group_replication_members", StatusDegraded, "missing_field:member_count")
		return state, nil, false
	}
	count, ok := parseIntCell(raw)
	if !ok {
		dg.add("group_replication_members", StatusDegraded, "malformed_field:member_count")
		return state, nil, false
	}
	state.MemberCount = count
	state.Present = count > 0
	return state, map[string]any{"member_count": count, "present": state.Present}, true
}

func parseWsrepObservation(obs Observation, dg *degradationList) (GaleraState, map[string]any, bool) {
	state := GaleraState{Present: false, ClusterSize: 0}
	absentFacts := map[string]any{"present": false, "cluster_size": 0}
	if len(obs.Columns) == 0 && len(obs.Rows) == 0 {
		return state, absentFacts, true
	}
	wsrepFields := []string{"wsrep_cluster_size", "wsrep_ready", "wsrep_cluster_status"}
	values := map[string]string{}
	if kv, isKV := extractKV(obs); isKV {
		for _, name := range wsrepFields {
			if value, ok := kv[name]; ok {
				values[name] = cleanCell(value)
			}
		}
		if len(values) == 0 && len(obs.Rows) == 0 {
			return state, absentFacts, true
		}
	} else {
		if len(obs.Columns) == 0 {
			dg.add("wsrep_status", StatusDegraded, "missing_columns")
			return state, nil, false
		}
		if len(obs.Rows) == 0 {
			return state, absentFacts, true
		}
		if len(obs.Rows) > 1 {
			dg.add("wsrep_status", StatusDegraded, "unexpected_multiple_rows")
		}
		view := newRowView(obs.Columns, obs.Rows[0])
		for _, name := range wsrepFields {
			if view.has(name) {
				values[name] = cleanCell(view.cell(name))
			}
		}
	}
	if len(values) == 0 {
		if len(obs.Rows) == 0 {
			return state, absentFacts, true
		}
		dg.add("wsrep_status", StatusDegraded, "missing_field:wsrep_cluster_size")
		return state, nil, false
	}
	if raw, ok := values["wsrep_cluster_size"]; ok {
		if raw != "" {
			if count, valid := parseIntCell(raw); valid {
				state.ClusterSize = count
			} else {
				dg.add("wsrep_status", StatusDegraded, "malformed_field:wsrep_cluster_size")
			}
		}
	} else {
		dg.add("wsrep_status", StatusDegraded, "missing_field:wsrep_cluster_size")
	}
	if raw, ok := values["wsrep_ready"]; ok && raw != "" {
		switch strings.ToLower(raw) {
		case "on":
			state.Ready = "on"
		case "off":
			state.Ready = "off"
		default:
			state.Ready = "unknown"
		}
	}
	if raw, ok := values["wsrep_cluster_status"]; ok && raw != "" {
		switch strings.ToLower(raw) {
		case "primary":
			state.ClusterStatus = "primary"
		case "non-primary", "non_primary":
			state.ClusterStatus = "non_primary"
		default:
			state.ClusterStatus = "unknown"
		}
	}
	state.Present = state.ClusterSize > 0
	facts := map[string]any{"present": state.Present, "cluster_size": state.ClusterSize}
	if state.Ready != "" {
		facts["ready"] = state.Ready
	}
	if state.ClusterStatus != "" {
		facts["cluster_status"] = state.ClusterStatus
	}
	return state, facts, true
}

func parseSchemaStatsObservation(obs Observation, dg *degradationList) (*SchemaStats, map[string]any, bool) {
	if len(obs.Columns) == 0 || len(obs.Rows) == 0 {
		dg.add("schema_stats", StatusDegraded, "missing_row")
		return nil, nil, false
	}
	if len(obs.Rows) > 1 {
		dg.add("schema_stats", StatusDegraded, "unexpected_multiple_rows")
	}
	view := newRowView(obs.Columns, obs.Rows[0])
	parseCount := func(field string) (int64, bool) {
		if !view.has(field) {
			dg.add("schema_stats", StatusDegraded, "missing_field:"+field)
			return 0, false
		}
		raw := cleanCell(view.cell(field))
		if raw == "" {
			dg.add("schema_stats", StatusDegraded, "missing_field:"+field)
			return 0, false
		}
		value, ok := parseInt64Cell(raw)
		if !ok || value < 0 {
			dg.add("schema_stats", StatusDegraded, "malformed_field:"+field)
			return 0, false
		}
		return value, true
	}
	schemas, okSchemas := parseCount("schema_count")
	tables, okTables := parseCount("table_count")
	if !okSchemas || !okTables {
		return nil, nil, false
	}
	stats := &SchemaStats{SchemaCount: schemas, TableCount: tables}
	return stats, map[string]any{"schema_count": schemas, "table_count": tables}, true
}

// resolveSourceReplicaObservation prefers SHOW REPLICAS and accepts the legacy
// SHOW SLAVE HOSTS dialect as the compatibility fallback.
func resolveSourceReplicaObservation(snapshot map[string]Observation) (Observation, QueryID, bool) {
	replicas, hasReplicas := snapshot[string(QuerySourceReplicas)]
	hosts, hasHosts := snapshot[string(QuerySlaveHosts)]
	replicasStatus, _ := observationStatus(replicas, hasReplicas)
	hostsStatus, _ := observationStatus(hosts, hasHosts)
	if hasReplicas && replicasStatus == StatusOK {
		return replicas, QuerySourceReplicas, true
	}
	if hasHosts && hostsStatus == StatusOK {
		return hosts, QuerySlaveHosts, true
	}
	if hasReplicas {
		return replicas, QuerySourceReplicas, true
	}
	if hasHosts {
		return hosts, QuerySlaveHosts, true
	}
	return Observation{}, QuerySourceReplicas, false
}

// parseConnectedReplicasObservation proves whether this instance is observed as
// a replication source with actually connected replicas. Only structural
// identity columns (server id / replica UUID / source id) are inspected; host,
// user and other row text are never emitted. A row whose Source_Id/Master_Id
// contradicts this instance's observed server_id is rejected as degradation.
func parseConnectedReplicasObservation(obs Observation, scope string, static *StaticFields, dg *degradationList) (int, bool, map[string]any) {
	if len(obs.Rows) == 0 {
		return 0, true, map[string]any{"connected_replica_count": 0}
	}
	if len(obs.Columns) == 0 {
		dg.add(scope, StatusDegraded, "missing_columns")
		return 0, false, nil
	}
	first := newRowView(obs.Columns, obs.Rows[0])
	hasServerID := first.has("server_id")
	hasUUID := first.has("replica_uuid", "slave_uuid")
	hasSourceID := first.has("source_id", "master_id")
	if !hasServerID && !hasUUID {
		dg.add(scope, StatusDegraded, "missing_field:replica_identity")
		return 0, false, nil
	}
	valid := 0
	for _, row := range obs.Rows {
		view := newRowView(obs.Columns, row)
		isSelf := false
		identity := false
		if hasServerID {
			raw := cleanCell(view.cell("server_id"))
			if raw != "" {
				if id, ok := parseUint32Cell(raw); ok {
					if id > 0 {
						identity = true
						if static.ServerID != nil && id == *static.ServerID {
							isSelf = true
						}
					}
				} else {
					dg.add(scope, StatusDegraded, "malformed_field:server_id")
				}
			}
		}
		if hasUUID {
			raw := cleanCell(view.cell("replica_uuid", "slave_uuid"))
			if raw != "" {
				if id, ok := validUUID(raw); ok {
					identity = true
					if static.ServerUUID != "" && strings.EqualFold(id, static.ServerUUID) {
						isSelf = true
					}
				} else {
					dg.add(scope, StatusDegraded, "malformed_field:replica_uuid")
				}
			}
		}
		sourceMatch := true
		if hasSourceID {
			raw := cleanCell(view.cell("source_id", "master_id"))
			if raw != "" {
				if id, ok := parseUint32Cell(raw); ok {
					if static.ServerID != nil && id > 0 && id != *static.ServerID {
						sourceMatch = false
						dg.add(scope, StatusDegraded, "source_id_mismatch")
					}
				} else {
					sourceMatch = false
					dg.add(scope, StatusDegraded, "malformed_field:source_id")
				}
			}
		}
		if isSelf {
			dg.add(scope, StatusDegraded, "self_reference_replica")
			continue
		}
		if !sourceMatch {
			continue
		}
		if identity {
			valid++
		}
	}
	if valid == 0 {
		dg.add(scope, StatusDegraded, "no_valid_replica_rows")
		return 0, false, nil
	}
	return valid, true, map[string]any{"connected_replica_count": valid}
}

// downstreamSignals are the positive replication evidence available for a role.
type downstreamSignals struct {
	positive      bool
	ownPositive   bool
	crossMatched  int
	noneConfirmed bool
}

// determineRole derives primary/replica/relay/standalone/group_replica/unknown
// strictly from observed evidence. primary requires positive replication or
// replica evidence (configured replica channel, group membership, or actually
// connected replicas / a confirmed downstream replica edge). log_bin=ON plus
// read_only=OFF alone never proves primary; a silent writable instance with no
// replication evidence is standalone, and a read-only candidate is explicit
// unknown. Missing or degraded evidence never fills in a default primary or
// replica role.
func determineRole(dynamic *DynamicFields, replication *ReplicationState, mgrPresent, galeraPresent, groupExcluded bool, downstream downstreamSignals) (string, []string, string) {
	basis := make([]string, 0, 6)
	if mgrPresent {
		basis = append(basis, "group_replication_member_count_gt_zero")
	}
	if galeraPresent {
		basis = append(basis, "galera_cluster_size_gt_zero")
	}
	if mgrPresent || galeraPresent {
		return RoleGroupReplica, basis, ""
	}
	if replication == nil {
		return RoleUnknown, append(basis, "replica_status_unavailable"), "replica_status_unavailable"
	}
	if len(replication.Channels) > 0 {
		basis = append(basis, "replica_channel_configured")
		if dynamic.LogBin != nil && *dynamic.LogBin && dynamic.LogReplicaUpdates != nil && *dynamic.LogReplicaUpdates {
			basis = append(basis, "log_bin_on", "log_replica_updates_on")
			return RoleRelay, basis, ""
		}
		return RoleReplica, basis, ""
	}
	basis = append(basis, "no_replica_channels")
	if downstream.positive {
		if downstream.ownPositive {
			basis = append(basis, "connected_replicas_observed")
		}
		if downstream.crossMatched > 0 {
			basis = append(basis, "confirmed_downstream_replica_edge")
		}
		if !groupExcluded {
			return RoleUnknown, append(basis, "group_membership_unavailable"), "group_membership_unavailable"
		}
		if dynamic.LogBin == nil || dynamic.ReadOnly == nil {
			return RoleUnknown, append(basis, "missing_role_field"), "primary_evidence_unconfirmed"
		}
		readOnly := *dynamic.ReadOnly || (dynamic.SuperReadOnly != nil && *dynamic.SuperReadOnly)
		if readOnly {
			return RoleUnknown, append(basis, "read_only_candidate"), "read_only_candidate"
		}
		if !*dynamic.LogBin {
			return RoleUnknown, append(basis, "log_bin_off"), "primary_evidence_unconfirmed"
		}
		basis = append(basis, "log_bin_on", "read_only_off")
		return RolePrimary, basis, ""
	}
	if !groupExcluded {
		return RoleUnknown, append(basis, "group_membership_unavailable"), "group_membership_unavailable"
	}
	if dynamic.LogBin == nil || dynamic.ReadOnly == nil {
		return RoleUnknown, append(basis, "missing_role_field"), "insufficient_role_evidence"
	}
	if !downstream.noneConfirmed {
		return RoleUnknown, append(basis, "downstream_status_unavailable"), "downstream_status_unavailable"
	}
	basis = append(basis, "no_connected_replicas")
	readOnly := *dynamic.ReadOnly || (dynamic.SuperReadOnly != nil && *dynamic.SuperReadOnly)
	if !*dynamic.LogBin {
		basis = append(basis, "log_bin_off")
		return RoleStandalone, basis, ""
	}
	if readOnly {
		basis = append(basis, "log_bin_on", "read_only_candidate")
		return RoleUnknown, basis, "read_only_candidate"
	}
	basis = append(basis, "log_bin_on", "read_only_off", "no_positive_replication_evidence")
	return RoleStandalone, basis, ""
}

// finalizeRole runs after confirmed replication edges are matched across the
// observed instance set, so an observed replica's confirmed edge can serve as
// positive downstream evidence for its source instance.
func finalizeRole(analysis *instanceAnalysis) {
	dynamic := &analysis.object.Dynamic
	signals := downstreamSignals{
		ownPositive:   analysis.downstreamOwnPositive,
		crossMatched:  analysis.crossDownstreamCount,
		noneConfirmed: analysis.downstreamNoneConfirmed,
	}
	signals.positive = signals.ownPositive || signals.crossMatched > 0
	role, basis, unknownReason := determineRole(dynamic, dynamic.Replication, analysis.mgrPresent, analysis.galeraPresent, analysis.groupExcluded, signals)
	dynamic.Role = role
	dynamic.RoleBasis = basis
	roleStatus := StatusOK
	if role == RoleUnknown {
		roleStatus = StatusUnknown
	}
	analysis.roleEvidenceID = makeEvidenceID(analysis.index, analysis.object.Identity, "role")
	facts := map[string]any{"role": role, "basis": append([]string(nil), basis...)}
	if signals.positive {
		facts["downstream_positive"] = true
	}
	if signals.noneConfirmed {
		facts["downstream_none_confirmed"] = true
	}
	analysis.evidence = append(analysis.evidence, EvidenceItem{ID: analysis.roleEvidenceID, Subject: analysis.object.Identity, Category: "role", Status: roleStatus, Facts: facts})
	if role == RoleUnknown && unknownReason != "" {
		appendDegradation(&analysis.object, "role", StatusUnknown, unknownReason)
	}
	if signals.positive {
		analysis.capabilities = addCapabilityToken(analysis.capabilities, "connected_replicas")
	}
}
