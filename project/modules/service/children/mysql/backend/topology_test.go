package backend

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	capapi "ops-platform/platform/core/api/capabilities"
)

func runTopologyJSON(t *testing.T, input any) (TopologyOutput, capapi.Result) {
	t.Helper()
	raw, err := json.Marshal(input)
	if err != nil {
		t.Fatalf("marshal input: %v", err)
	}
	handler := NewTopologyHandler(nil)
	result, err := handler.Handle(context.Background(), capapi.Request{Input: raw})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	output, ok := result.Output.(TopologyOutput)
	if !ok {
		t.Fatalf("output type = %T, want TopologyOutput", result.Output)
	}
	return output, result
}

func runSingleSnapshot(t *testing.T, host string, port int, snapshot Snapshot) TopologyOutput {
	t.Helper()
	output, _ := runTopologyJSON(t, map[string]any{"host": host, "port": port, "snapshot": snapshot})
	return output
}

func findDegradation(object InstanceObject, scope, status, reason string) bool {
	for _, item := range object.Degradations {
		if item.Scope == scope && item.Status == status && item.Reason == reason {
			return true
		}
	}
	return false
}

func hasCapability(output TopologyOutput, name string) bool {
	for _, item := range output.Capabilities {
		if item == name {
			return true
		}
	}
	return false
}

func assertNoCanary(t *testing.T, label, payload, canary string) {
	t.Helper()
	if strings.Contains(payload, canary) {
		t.Fatalf("%s leaked synthetic canary", label)
	}
}

func TestMySQLTopologyTwoReplicationPairsAndGTID(t *testing.T) {
	primaryA := defaultSyntheticInstance()
	primaryA.readOnly = false
	primaryA.superReadOnly = false
	primaryA.serverID = 101
	primaryA.serverUUID = syntheticUUIDSourceA
	primaryA.schemaCount = 4
	primaryA.tableCount = 24

	gtidA := syntheticUUIDSourceA + ":1-10"
	replicaA := defaultSyntheticInstance()
	replicaA.readOnly = true
	replicaA.superReadOnly = true
	replicaA.logReplicaUpdates = false
	replicaA.serverID = 102
	replicaA.serverUUID = syntheticUUIDReplicaA
	replicaA.schemaCount = 4
	replicaA.tableCount = 24
	replicaA.replicaRows = [][]string{rowFor(modernReplicaColumns, replicaValues(syntheticUUIDSourceA, 101, "Yes", "Yes", "0", "1", "mysql-bin.000001", "100", "100", gtidA, gtidA))}

	primaryB := defaultSyntheticInstance()
	primaryB.readOnly = false
	primaryB.superReadOnly = false
	primaryB.serverID = 201
	primaryB.serverUUID = syntheticUUIDSourceB
	primaryB.schemaCount = 7
	primaryB.tableCount = 91
	primaryB.gtidMode = "ON"

	gtidB := syntheticUUIDSourceB + ":1-42"
	replicaB := defaultSyntheticInstance()
	replicaB.readOnly = true
	replicaB.superReadOnly = true
	replicaB.logReplicaUpdates = false
	replicaB.serverID = 202
	replicaB.serverUUID = syntheticUUIDReplicaB
	replicaB.schemaCount = 7
	replicaB.tableCount = 91
	replicaB.replicaRows = [][]string{rowFor(modernReplicaColumns, replicaValues(syntheticUUIDSourceB, 201, "Yes", "Yes", "5", "1", "mysql-bin.000009", "900", "900", gtidB, gtidB))}

	instances := []map[string]any{
		{"host": "db-a", "port": 3306, "snapshot": syntheticSnapshot(primaryA)},
		{"host": "db-b", "port": 3306, "snapshot": syntheticSnapshot(replicaA)},
		{"host": "db-c", "port": 3306, "snapshot": syntheticSnapshot(primaryB)},
		{"host": "db-d", "port": 3306, "snapshot": syntheticSnapshot(replicaB)},
	}
	output, _ := runTopologyJSON(t, map[string]any{"instances": instances})
	if len(output.Objects) != 4 {
		t.Fatalf("objects = %d, want 4", len(output.Objects))
	}
	if len(output.Relations) != 2 {
		t.Fatalf("relations = %d, want 2: %+v", len(output.Relations), output.Relations)
	}
	wantRoles := []string{RolePrimary, RoleReplica, RolePrimary, RoleReplica}
	wantSchemas := []int64{4, 4, 7, 7}
	wantTables := []int64{24, 24, 91, 91}
	for i, object := range output.Objects {
		if object.Dynamic.Role != wantRoles[i] {
			t.Fatalf("object[%d] role = %q, want %q (basis=%v degradations=%+v)", i, object.Dynamic.Role, wantRoles[i], object.Dynamic.RoleBasis, object.Degradations)
		}
		if object.Dynamic.SchemaStats == nil || object.Dynamic.SchemaStats.SchemaCount != wantSchemas[i] || object.Dynamic.SchemaStats.TableCount != wantTables[i] {
			t.Fatalf("object[%d] schema stats = %+v", i, object.Dynamic.SchemaStats)
		}
	}
	if output.Objects[0].Dynamic.ReadOnly == nil || *output.Objects[0].Dynamic.ReadOnly || output.Objects[1].Dynamic.ReadOnly == nil || !*output.Objects[1].Dynamic.ReadOnly {
		t.Fatalf("read_only difference not preserved: primary=%v replica=%v", output.Objects[0].Dynamic.ReadOnly, output.Objects[1].Dynamic.ReadOnly)
	}
	if !strings.EqualFold(output.Objects[1].Dynamic.GTIDMode, "ON") || !strings.EqualFold(output.Objects[0].Static.Flavor, "mysql") {
		t.Fatalf("gtid/flavor not normalized: %+v", output.Objects[1].Dynamic)
	}
	channel := output.Objects[1].Dynamic.Replication.Channels[0]
	if !channel.EdgeReady || channel.SourceUUID != syntheticUUIDSourceA || channel.SourceServerID == nil || *channel.SourceServerID != 101 {
		t.Fatalf("replica channel source evidence = %+v", channel)
	}
	if channel.IOThread != "yes" || channel.SQLThread != "yes" || channel.AutoPosition == nil || !*channel.AutoPosition {
		t.Fatalf("replica thread/auto_position = %+v", channel)
	}
	if channel.SecondsBehindSource == nil || *channel.SecondsBehindSource != 0 {
		t.Fatalf("seconds behind source = %v", channel.SecondsBehindSource)
	}
	if channel.GTIDRetrievedSet != gtidA || channel.GTIDExecutedSet != gtidA {
		t.Fatalf("GTID sets = %q / %q", channel.GTIDRetrievedSet, channel.GTIDExecutedSet)
	}
	if channel.RelayLogFile != "relay-bin.000001" || channel.RelayLogPos == nil || *channel.RelayLogPos != 64 || channel.RelayLogSpace == nil || *channel.RelayLogSpace != 960 {
		t.Fatalf("relay log = %+v", channel)
	}
	if channel.SourceLogFile != "mysql-bin.000001" || channel.ReadSourceLogPos == nil || *channel.ReadSourceLogPos != 100 || channel.ExecSourceLogPos == nil || *channel.ExecSourceLogPos != 100 {
		t.Fatalf("source log = %+v", channel)
	}
	if output.Relations[0].Source != "db-a:3306" || output.Relations[0].Target != "db-b:3306" || output.Relations[1].Source != "db-c:3306" || output.Relations[1].Target != "db-d:3306" {
		t.Fatalf("unexpected pair edges: %+v", output.Relations)
	}
	for _, relation := range output.Relations {
		if relation.Kind != RelationKindReplication || !relation.SourceResolved || len(relation.EvidenceIDs) == 0 {
			t.Fatalf("relation lacks evidence: %+v", relation)
		}
	}
	for _, capability := range []string{"version", "read_only", "binlog", "gtid", "replication_status", "replication", "relay_log", "schema_summary"} {
		if !hasCapability(output, capability) {
			t.Fatalf("observed capability %q missing from %v", capability, output.Capabilities)
		}
	}
	if hasCapability(output, "group_replication") || hasCapability(output, "galera") {
		t.Fatalf("false group capability reported: %v", output.Capabilities)
	}
	if len(output.Evidence) == 0 {
		t.Fatalf("evidence is empty")
	}
}

func TestMySQLTopologyRoleFromReadOnlyAndBinlogEvidence(t *testing.T) {
	cases := []struct {
		name              string
		readOnly          bool
		superReadOnly     bool
		logBin            bool
		gtidMode          string
		logReplicaUpdates bool
		wantRole          string
		wantRoleReason    string
		wantBasisToken    string
	}{
		{name: "default MySQL8 writable with binlog and no replicas is standalone not primary", readOnly: false, logBin: true, gtidMode: "ON", wantRole: RoleStandalone, wantBasisToken: "no_positive_replication_evidence"},
		{name: "writable without binlog is standalone", readOnly: false, logBin: false, gtidMode: "OFF", wantRole: RoleStandalone},
		{name: "read-only without binlog remains standalone", readOnly: true, superReadOnly: true, logBin: false, gtidMode: "OFF", wantRole: RoleStandalone},
		{name: "read-only with binlog and no upstream is explicit candidate unknown", readOnly: true, superReadOnly: true, logBin: true, gtidMode: "ON", wantRole: RoleUnknown, wantRoleReason: "read_only_candidate"},
		{name: "super_read_only blocks primary classification as candidate unknown", readOnly: false, superReadOnly: true, logBin: true, gtidMode: "ON", wantRole: RoleUnknown, wantRoleReason: "read_only_candidate"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := defaultSyntheticInstance()
			cfg.readOnly = tc.readOnly
			cfg.superReadOnly = tc.superReadOnly
			cfg.logBin = tc.logBin
			cfg.gtidMode = tc.gtidMode
			cfg.logReplicaUpdates = tc.logReplicaUpdates
			output := runSingleSnapshot(t, "db-role", 3306, syntheticSnapshot(cfg))
			if got := output.Objects[0].Dynamic.Role; got != tc.wantRole {
				t.Fatalf("role = %q, want %q (basis=%v degradations=%+v)", got, tc.wantRole, output.Objects[0].Dynamic.RoleBasis, output.Objects[0].Degradations)
			}
			if tc.wantRoleReason != "" && !findDegradation(output.Objects[0], "role", StatusUnknown, tc.wantRoleReason) {
				t.Fatalf("role degradation %q absent: %+v", tc.wantRoleReason, output.Objects[0].Degradations)
			}
			if tc.wantBasisToken != "" {
				found := false
				for _, token := range output.Objects[0].Dynamic.RoleBasis {
					if token == tc.wantBasisToken {
						found = true
					}
				}
				if !found {
					t.Fatalf("role basis %v lacks %q", output.Objects[0].Dynamic.RoleBasis, tc.wantBasisToken)
				}
			}
			if len(output.Relations) != 0 {
				t.Fatalf("empty replication produced relations: %+v", output.Relations)
			}
		})
	}
}

func TestMySQLTopologyPrimaryRequiresPositiveReplicaEvidence(t *testing.T) {
	// A connected replica reported by the source-side observation is positive
	// replication evidence and permits a writable, binlog-enabled primary.
	cfg := defaultSyntheticInstance()
	cfg.readOnly = false
	cfg.superReadOnly = false
	cfg.logBin = true
	cfg.serverID = 101
	cfg.serverUUID = syntheticUUIDSourceA
	snapshot := syntheticSnapshot(cfg)
	snapshot[string(QuerySourceReplicas)] = syntheticSourceReplicas(map[string]string{
		"Server_Id":    "102",
		"Replica_UUID": syntheticUUIDReplicaA,
		"Source_Id":    "101",
	})
	output := runSingleSnapshot(t, "db-source", 3306, snapshot)
	object := output.Objects[0]
	if object.Dynamic.Role != RolePrimary {
		t.Fatalf("role = %q, want primary from connected replica evidence (basis=%v degradations=%+v)", object.Dynamic.Role, object.Dynamic.RoleBasis, object.Degradations)
	}
	if len(output.Relations) != 0 {
		t.Fatalf("source-side replica listing must not fabricate a target object edge: %+v", output.Relations)
	}
	if !hasCapability(output, "connected_replicas") || !hasCapability(output, "source_replica_status") {
		t.Fatalf("positive replica evidence capabilities missing: %v", output.Capabilities)
	}
	// Legacy SHOW SLAVE HOSTS is accepted as the same positive evidence and raw
	// host columns never leak into output or evidence.
	legacyHosts := syntheticSnapshot(cfg)
	delete(legacyHosts, string(QuerySourceReplicas))
	legacyHosts[string(QuerySlaveHosts)] = syntheticRows(
		[]string{"Server_id", "Host", "Port", "Master_id", "Slave_UUID"},
		map[string]string{"Server_id": "102", "Host": "synthetic-replica.invalid", "Port": "3306", "Master_id": "101", "Slave_UUID": syntheticUUIDReplicaA},
	)
	legacyOutput, _ := runTopologyJSON(t, map[string]any{"host": "db-source-legacy", "port": 3306, "snapshot": legacyHosts})
	if got := legacyOutput.Objects[0].Dynamic.Role; got != RolePrimary {
		t.Fatalf("legacy SHOW SLAVE HOSTS role = %q, want primary (basis=%v degradations=%+v)", got, legacyOutput.Objects[0].Dynamic.RoleBasis, legacyOutput.Objects[0].Degradations)
	}
	encoded, _ := json.Marshal(legacyOutput)
	if strings.Contains(string(encoded), "synthetic-replica.invalid") {
		t.Fatalf("SHOW SLAVE HOSTS raw host leaked into output: %s", encoded)
	}
	// Connected replica evidence on a read-only server is a read-only candidate,
	// not a confirmed primary.
	readOnlyCfg := cfg
	readOnlyCfg.readOnly = true
	readOnlyCfg.superReadOnly = true
	readOnlySnapshot := syntheticSnapshot(readOnlyCfg)
	readOnlySnapshot[string(QuerySourceReplicas)] = snapshot[string(QuerySourceReplicas)]
	readOnlyOutput := runSingleSnapshot(t, "db-source-ro", 3306, readOnlySnapshot)
	if got := readOnlyOutput.Objects[0].Dynamic.Role; got != RoleUnknown {
		t.Fatalf("read-only connected-source role = %q, want unknown read_only_candidate", got)
	}
	if !findDegradation(readOnlyOutput.Objects[0], "role", StatusUnknown, "read_only_candidate") {
		t.Fatalf("read_only_candidate degradation absent: %+v", readOnlyOutput.Objects[0].Degradations)
	}
}

func TestMySQLTopologyMissingOrForbiddenSourceReplicaEvidenceNeverGuesses(t *testing.T) {
	cfg := defaultSyntheticInstance()
	cfg.readOnly = false
	cfg.superReadOnly = false
	cfg.logBin = true
	cfg.serverID = 101
	cfg.serverUUID = syntheticUUIDSourceA
	// Default writable MySQL8 with connected-replica observation unavailable is
	// explicit unknown rather than primary or a claimed independent standalone.
	forbidden := syntheticSnapshot(cfg)
	forbidden[string(QuerySourceReplicas)] = Observation{Status: StatusForbidden}
	outputForbidden := runSingleSnapshot(t, "db-source-denied", 3306, forbidden)
	if got := outputForbidden.Objects[0].Dynamic.Role; got != RoleUnknown {
		t.Fatalf("forbidden source replica evidence role = %q, want unknown", got)
	}
	if !findDegradation(outputForbidden.Objects[0], "source_replicas", StatusForbidden, "permission_denied") ||
		!findDegradation(outputForbidden.Objects[0], "role", StatusUnknown, "downstream_status_unavailable") {
		t.Fatalf("forbidden source replica degradations absent: %+v", outputForbidden.Objects[0].Degradations)
	}
	if len(outputForbidden.Relations) != 0 || hasCapability(outputForbidden, "connected_replicas") {
		t.Fatalf("forbidden evidence produced positive output: %+v %v", outputForbidden.Relations, outputForbidden.Capabilities)
	}
	// Missing observation is likewise explicit unknown, never primary.
	missing := syntheticSnapshot(cfg)
	delete(missing, string(QuerySourceReplicas))
	outputMissing := runSingleSnapshot(t, "db-source-missing", 3306, missing)
	if got := outputMissing.Objects[0].Dynamic.Role; got != RoleUnknown {
		t.Fatalf("missing source replica evidence role = %q, want unknown", got)
	}
	if !findDegradation(outputMissing.Objects[0], "source_replicas", StatusUnknown, "observation_missing") {
		t.Fatalf("missing source replica degradation absent: %+v", outputMissing.Objects[0].Degradations)
	}
	// A replica row whose Source_Id contradicts this instance cannot prove primary.
	mismatch := syntheticSnapshot(cfg)
	mismatch[string(QuerySourceReplicas)] = syntheticSourceReplicas(map[string]string{
		"Server_Id":    "102",
		"Replica_UUID": syntheticUUIDReplicaA,
		"Source_Id":    "999",
	})
	outputMismatch := runSingleSnapshot(t, "db-source-mismatch", 3306, mismatch)
	if got := outputMismatch.Objects[0].Dynamic.Role; got != RoleUnknown {
		t.Fatalf("mismatched Source_Id role = %q, want unknown", got)
	}
	if !findDegradation(outputMismatch.Objects[0], "source_replicas", StatusDegraded, "source_id_mismatch") {
		t.Fatalf("source_id_mismatch degradation absent: %+v", outputMismatch.Objects[0].Degradations)
	}
	// A self-referencing or malformed row is not a connected replica.
	self := syntheticSnapshot(cfg)
	self[string(QuerySourceReplicas)] = syntheticSourceReplicas(map[string]string{
		"Server_Id":    "101",
		"Replica_UUID": syntheticUUIDSourceA,
		"Source_Id":    "101",
	})
	outputSelf := runSingleSnapshot(t, "db-source-self", 3306, self)
	if got := outputSelf.Objects[0].Dynamic.Role; got != RoleUnknown {
		t.Fatalf("self replica row role = %q, want unknown", got)
	}
	if !findDegradation(outputSelf.Objects[0], "source_replicas", StatusDegraded, "self_reference_replica") ||
		!findDegradation(outputSelf.Objects[0], "source_replicas", StatusDegraded, "no_valid_replica_rows") {
		t.Fatalf("self replica degradations absent: %+v", outputSelf.Objects[0].Degradations)
	}
}

func TestMySQLTopologyRelayRoleRequiresLoggedReplicatedUpdates(t *testing.T) {
	cfg := defaultSyntheticInstance()
	cfg.readOnly = true
	cfg.superReadOnly = true
	cfg.logBin = true
	cfg.logReplicaUpdates = true
	gtid := syntheticUUIDSourceA + ":1-20"
	cfg.replicaRows = [][]string{rowFor(modernReplicaColumns, replicaValues(syntheticUUIDSourceA, 101, "Yes", "Yes", "0", "1", "mysql-bin.000001", "200", "200", gtid, gtid))}
	output := runSingleSnapshot(t, "db-relay", 3306, syntheticSnapshot(cfg))
	if got := output.Objects[0].Dynamic.Role; got != RoleRelay {
		t.Fatalf("role = %q, want relay (basis=%v degradations=%+v)", got, output.Objects[0].Dynamic.RoleBasis, output.Objects[0].Degradations)
	}
	if len(output.Relations) != 1 || !strings.HasPrefix(output.Relations[0].Source, "mysql:uuid:") {
		t.Fatalf("relay edge = %+v", output.Relations)
	}
}

func TestMySQLTopologyLegacySlaveStatusColumnsAreCompatible(t *testing.T) {
	columns := append([]string{}, legacyReplicaColumns...)
	values := map[string]string{
		"Channel_Name":          "legacy-chan",
		"Master_UUID":           syntheticUUIDSourceA,
		"Master_Server_Id":      "101",
		"Slave_IO_Running":      "Yes",
		"Slave_SQL_Running":     "Yes",
		"Seconds_Behind_Master": "3",
		"Auto_Position":         "0",
		"Master_Log_File":       "mysql-bin.000002",
		"Read_Master_Log_Pos":   "500",
		"Exec_Master_Log_Pos":   "500",
		"Relay_Log_File":        "relay-bin.000002",
		"Relay_Log_Pos":         "80",
		"Relay_Log_Space":       "1000",
		"Retrieved_Gtid_Set":    "",
		"Executed_Gtid_Set":     "",
	}
	snapshot := map[string]Observation{
		string(QueryVersion):                 syntheticVersion("8.0.0-synthetic", 3306),
		string(QueryReadOnly):                syntheticReadOnly(true, true),
		string(QueryReplicationConfig):       syntheticConfig(defaultReplicationConfig(102, syntheticUUIDReplicaA, true, "OFF", false)),
		string(QuerySlaveStatus):             syntheticRows(columns, values),
		string(QueryGroupReplicationMembers): syntheticGroup(0),
		string(QueryWsrepStatus):             syntheticWsrepEmpty(),
		string(QuerySchemaStats):             syntheticSchema(2, 8),
	}
	output, _ := runTopologyJSON(t, map[string]any{"host": "db-legacy", "port": 3306, "snapshot": Snapshot(snapshot)})
	object := output.Objects[0]
	if object.Dynamic.Role != RoleReplica {
		t.Fatalf("legacy replica role = %q, basis=%v degradations=%+v", object.Dynamic.Role, object.Dynamic.RoleBasis, object.Degradations)
	}
	channel := object.Dynamic.Replication.Channels[0]
	if channel.Name != "legacy-chan" || channel.SourceUUID != syntheticUUIDSourceA || channel.SourceServerID == nil || *channel.SourceServerID != 101 {
		t.Fatalf("legacy source columns = %+v", channel)
	}
	if channel.IOThread != "yes" || channel.SQLThread != "yes" || channel.SecondsBehindSource == nil || *channel.SecondsBehindSource != 3 {
		t.Fatalf("legacy thread/delay = %+v", channel)
	}
	if channel.AutoPosition == nil || *channel.AutoPosition || channel.SourceLogFile != "mysql-bin.000002" || !channel.EdgeReady {
		t.Fatalf("legacy file-position evidence = %+v", channel)
	}
	if len(output.Relations) != 1 || output.Relations[0].Source != "mysql:uuid:"+syntheticUUIDSourceA || output.Relations[0].SourceResolved {
		t.Fatalf("legacy relation = %+v", output.Relations)
	}
}

func TestMySQLTopologyEmptyReplicationAndAbsentGroupEvidence(t *testing.T) {
	cfg := defaultSyntheticInstance()
	cfg.readOnly = false
	cfg.superReadOnly = false
	cfg.logBin = true
	cfg.memberCount = 0
	output := runSingleSnapshot(t, "db-empty", 3306, syntheticSnapshot(cfg))
	object := output.Objects[0]
	if object.Dynamic.Role != RoleStandalone {
		t.Fatalf("role = %q, want standalone for independent MySQL8 with log_bin ON/read_only OFF and no replica evidence", object.Dynamic.Role)
	}
	basisHasNoPositive := false
	for _, token := range object.Dynamic.RoleBasis {
		if token == "no_positive_replication_evidence" {
			basisHasNoPositive = true
		}
	}
	if !basisHasNoPositive {
		t.Fatalf("standalone basis = %v, want explicit no_positive_replication_evidence", object.Dynamic.RoleBasis)
	}
	if object.Dynamic.Replication == nil || object.Dynamic.Replication.Configured || len(object.Dynamic.Replication.Channels) != 0 {
		t.Fatalf("empty replication state = %+v", object.Dynamic.Replication)
	}
	if object.Dynamic.GroupReplication == nil || object.Dynamic.GroupReplication.Present || object.Dynamic.GroupReplication.MemberCount != 0 {
		t.Fatalf("MGR zero count misreported: %+v", object.Dynamic.GroupReplication)
	}
	if object.Dynamic.Galera == nil || object.Dynamic.Galera.Present || object.Dynamic.Galera.ClusterSize != 0 {
		t.Fatalf("absent wsrep misreported: %+v", object.Dynamic.Galera)
	}
	if len(output.Relations) != 0 || hasCapability(output, "group_replication") || hasCapability(output, "galera") {
		t.Fatalf("negative group evidence produced positive output: relations=%+v caps=%v", output.Relations, output.Capabilities)
	}

	// Missing wsrep observation is explicit unknown evidence, never a guessed cluster.
	missingWsrep := syntheticSnapshot(cfg)
	delete(missingWsrep, string(QueryWsrepStatus))
	outputMissing := runSingleSnapshot(t, "db-empty", 3306, missingWsrep)
	if got := outputMissing.Objects[0].Dynamic.Role; got != RoleUnknown {
		t.Fatalf("missing wsrep role = %q, want unknown", got)
	}
	if outputMissing.Objects[0].Dynamic.Galera != nil || hasCapability(outputMissing, "galera") {
		t.Fatalf("missing wsrep reported galera: %+v", outputMissing.Objects[0].Dynamic.Galera)
	}
	if !findDegradation(outputMissing.Objects[0], "wsrep_status", StatusUnknown, "observation_missing") {
		t.Fatalf("missing wsrep degradation absent: %+v", outputMissing.Objects[0].Degradations)
	}
}

func TestMySQLTopologyGroupReplicationAndGaleraEvidence(t *testing.T) {
	mgr := defaultSyntheticInstance()
	mgr.readOnly = true
	mgr.superReadOnly = true
	mgr.memberCount = 3
	outputMGR := runSingleSnapshot(t, "db-mgr-1", 3306, syntheticSnapshot(mgr))
	objectMGR := outputMGR.Objects[0]
	if objectMGR.Dynamic.Role != RoleGroupReplica {
		t.Fatalf("MGR role = %q, want group_replica", objectMGR.Dynamic.Role)
	}
	if objectMGR.Dynamic.GroupReplication == nil || !objectMGR.Dynamic.GroupReplication.Present || objectMGR.Dynamic.GroupReplication.MemberCount != 3 {
		t.Fatalf("MGR state = %+v", objectMGR.Dynamic.GroupReplication)
	}
	if objectMGR.Dynamic.Galera != nil && objectMGR.Dynamic.Galera.Present {
		t.Fatalf("MGR fixture reported Galera: %+v", objectMGR.Dynamic.Galera)
	}
	if !hasCapability(outputMGR, "group_replication") || hasCapability(outputMGR, "galera") || len(outputMGR.Relations) != 0 {
		t.Fatalf("MGR capabilities/relations = %v / %+v", outputMGR.Capabilities, outputMGR.Relations)
	}

	galera := defaultSyntheticInstance()
	galera.readOnly = true
	galera.superReadOnly = true
	galera.memberCount = 0
	wsrep := syntheticWsrep(2, "ON", "Primary")
	galera.wsrep = &wsrep
	outputGalera := runSingleSnapshot(t, "db-galera-1", 3306, syntheticSnapshot(galera))
	objectGalera := outputGalera.Objects[0]
	if objectGalera.Dynamic.Role != RoleGroupReplica {
		t.Fatalf("Galera role = %q, want group_replica", objectGalera.Dynamic.Role)
	}
	if objectGalera.Dynamic.Galera == nil || !objectGalera.Dynamic.Galera.Present || objectGalera.Dynamic.Galera.ClusterSize != 2 || objectGalera.Dynamic.Galera.Ready != "on" || objectGalera.Dynamic.Galera.ClusterStatus != "primary" {
		t.Fatalf("Galera state = %+v", objectGalera.Dynamic.Galera)
	}
	if objectGalera.Dynamic.GroupReplication == nil || objectGalera.Dynamic.GroupReplication.Present {
		t.Fatalf("Galera fixture reported MGR: %+v", objectGalera.Dynamic.GroupReplication)
	}
	if !hasCapability(outputGalera, "galera") || hasCapability(outputGalera, "group_replication") {
		t.Fatalf("Galera capabilities = %v", outputGalera.Capabilities)
	}

	// A zero-size wsrep status must never be reported as a cluster.
	zero := defaultSyntheticInstance()
	zero.readOnly = true
	zero.superReadOnly = true
	zeroWsrep := syntheticWsrep(0, "ON", "Primary")
	zero.wsrep = &zeroWsrep
	outputZero := runSingleSnapshot(t, "db-galera-0", 3306, syntheticSnapshot(zero))
	if outputZero.Objects[0].Dynamic.Role == RoleGroupReplica || outputZero.Objects[0].Dynamic.Galera.Present || hasCapability(outputZero, "galera") {
		t.Fatalf("zero wsrep cluster misreported: %+v", outputZero.Objects[0])
	}
}

func TestMySQLTopologyPermissionForbiddenDegradesWithoutGuessing(t *testing.T) {
	forbidden := Observation{Status: StatusForbidden}
	snapshot := syntheticSnapshot(defaultSyntheticInstance())
	snapshot[string(QueryReplicaStatus)] = forbidden
	snapshot[string(QueryGroupReplicationMembers)] = forbidden
	output := runSingleSnapshot(t, "db-denied", 3306, snapshot)
	object := output.Objects[0]
	if object.Dynamic.Role != RoleUnknown {
		t.Fatalf("forbidden evidence guessed role %q", object.Dynamic.Role)
	}
	if object.Dynamic.Replication != nil || len(output.Relations) != 0 {
		t.Fatalf("forbidden evidence produced replication: %+v %+v", object.Dynamic.Replication, output.Relations)
	}
	if !findDegradation(object, "replica_status", StatusForbidden, "permission_denied") {
		t.Fatalf("replica forbidden degradation absent: %+v", object.Degradations)
	}
	if !findDegradation(object, "group_replication_members", StatusForbidden, "permission_denied") {
		t.Fatalf("group forbidden degradation absent: %+v", object.Degradations)
	}

	// Unsupported status dialect without a usable compatibility result is explicit.
	unsupported := syntheticSnapshot(defaultSyntheticInstance())
	unsupported[string(QueryReplicaStatus)] = Observation{Status: StatusUnsupported}
	unsupported[string(QuerySlaveStatus)] = Observation{Status: StatusUnsupported}
	outputUnsupported := runSingleSnapshot(t, "db-unsupported", 3306, unsupported)
	if outputUnsupported.Objects[0].Dynamic.Role != RoleUnknown {
		t.Fatalf("unsupported evidence guessed role %q", outputUnsupported.Objects[0].Dynamic.Role)
	}
	if !findDegradation(outputUnsupported.Objects[0], "replica_status", StatusUnsupported, "not_supported") {
		t.Fatalf("unsupported degradation absent: %+v", outputUnsupported.Objects[0].Degradations)
	}
}

func TestMySQLTopologyMissingFieldsDegradeNeutrally(t *testing.T) {
	// Replica rows without identity columns cannot establish a source or a replica role.
	cfg := defaultSyntheticInstance()
	cfg.readOnly = true
	cfg.superReadOnly = true
	cfg.replicaColumns = []string{"Replica_IO_Running", "Replica_SQL_Running"}
	cfg.replicaRows = [][]string{{"Yes", "Yes"}}
	output := runSingleSnapshot(t, "db-missing-identity", 3306, syntheticSnapshot(cfg))
	object := output.Objects[0]
	if object.Dynamic.Role != RoleUnknown {
		t.Fatalf("role without source identity = %q, want unknown", object.Dynamic.Role)
	}
	if object.Dynamic.Replication != nil || len(output.Relations) != 0 {
		t.Fatalf("missing identity produced replication: %+v %+v", object.Dynamic.Replication, output.Relations)
	}
	if !findDegradation(object, "replica_status", StatusDegraded, "missing_field:source_identity") {
		t.Fatalf("missing source identity degradation absent: %+v", object.Degradations)
	}

	// Missing read_only observation leaves the primary decision unknown.
	missingReadOnly := syntheticSnapshot(defaultSyntheticInstance())
	delete(missingReadOnly, string(QueryReadOnly))
	outputReadOnly := runSingleSnapshot(t, "db-missing-ro", 3306, missingReadOnly)
	if outputReadOnly.Objects[0].Dynamic.Role != RoleUnknown || outputReadOnly.Objects[0].Dynamic.ReadOnly != nil {
		t.Fatalf("missing read_only role/value = %q / %v", outputReadOnly.Objects[0].Dynamic.Role, outputReadOnly.Objects[0].Dynamic.ReadOnly)
	}
	if !findDegradation(outputReadOnly.Objects[0], "read_only", StatusUnknown, "observation_missing") {
		t.Fatalf("missing read_only degradation absent: %+v", outputReadOnly.Objects[0].Degradations)
	}

	// Missing log_bin variable degrades primary decision explicitly.
	cfgMissingLogBin := defaultSyntheticInstance()
	config := defaultReplicationConfig(cfgMissingLogBin.serverID, cfgMissingLogBin.serverUUID, true, "ON", true)
	delete(config, "log_bin")
	missingLogBin := syntheticSnapshot(cfgMissingLogBin)
	missingLogBin[string(QueryReplicationConfig)] = syntheticConfig(config)
	outputLogBin := runSingleSnapshot(t, "db-missing-logbin", 3306, missingLogBin)
	if outputLogBin.Objects[0].Dynamic.Role != RoleUnknown || outputLogBin.Objects[0].Dynamic.LogBin != nil {
		t.Fatalf("missing log_bin role/value = %q / %v", outputLogBin.Objects[0].Dynamic.Role, outputLogBin.Objects[0].Dynamic.LogBin)
	}
	if !findDegradation(outputLogBin.Objects[0], "replication_config", StatusDegraded, "missing_field:log_bin") {
		t.Fatalf("missing log_bin degradation absent: %+v", outputLogBin.Objects[0].Degradations)
	}

	// A configured replica lacking GTID/file-position/thread confirmation keeps the
	// replica role but emits no replication edge.
	noEdge := defaultSyntheticInstance()
	noEdge.readOnly = true
	noEdge.superReadOnly = true
	noEdge.logReplicaUpdates = false
	values := replicaValues(syntheticUUIDSourceA, 101, "No", "No", "", "1", "", "0", "0", "", "")
	noEdge.replicaRows = [][]string{rowFor(modernReplicaColumns, values)}
	outputNoEdge := runSingleSnapshot(t, "db-no-edge", 3306, syntheticSnapshot(noEdge))
	objectNoEdge := outputNoEdge.Objects[0]
	if objectNoEdge.Dynamic.Role != RoleReplica {
		t.Fatalf("configured stopped replica role = %q, want replica", objectNoEdge.Dynamic.Role)
	}
	if len(outputNoEdge.Relations) != 0 || objectNoEdge.Dynamic.Replication.Channels[0].EdgeReady {
		t.Fatalf("unconfirmed channel produced edge: %+v / %+v", outputNoEdge.Relations, objectNoEdge.Dynamic.Replication.Channels[0])
	}
	if !findDegradation(objectNoEdge, "replication_edge", StatusDegraded, "insufficient_edge_evidence") {
		t.Fatalf("edge degradation absent: %+v", objectNoEdge.Degradations)
	}
}

func TestMySQLTopologySnapshotRedactsCredentialsAndRawColumns(t *testing.T) {
	canary := "synthetic-canary-not-a-real-credential"
	columns := append([]string{}, modernReplicaColumns...)
	columns = append(columns, "Source_User", "Source_Password", "Last_IO_Error", "Source_Host", "Source_Port", "Master_User")
	gtid := syntheticUUIDSourceA + ":1-10"
	values := replicaValues(syntheticUUIDSourceA, 101, "Yes", "Yes", "0", "1", "mysql-bin.000001", "100", "100", gtid, gtid)
	values["Source_User"] = "synthetic-probe-user"
	values["Source_Password"] = canary
	values["Last_IO_Error"] = "mysql://synthetic-probe-user:" + canary + "@db-synthetic.invalid:3306/?password=" + canary
	values["Source_Host"] = "db-synthetic.invalid"
	values["Source_Port"] = "3306"
	values["Master_User"] = "synthetic-probe-user"
	// A malformed whitelisted field carrying a DSN-like value is dropped, not echoed.
	values["Relay_Log_File"] = "mysql://synthetic-probe-user:" + canary + "@db-synthetic.invalid/relay"
	cfg := defaultSyntheticInstance()
	cfg.readOnly = true
	cfg.superReadOnly = true
	cfg.logReplicaUpdates = false
	snapshot := syntheticSnapshot(cfg)
	snapshot[string(QueryReplicaStatus)] = syntheticRows(columns, values)
	snapshot[string(QuerySchemaStats)] = Observation{Status: StatusDegraded, Error: "connect failed mysql://synthetic-probe-user:" + canary + "@db-synthetic.invalid/?password=" + canary}
	output := runSingleSnapshot(t, "db-redact", 3306, snapshot)
	encoded, err := json.Marshal(output)
	if err != nil {
		t.Fatalf("marshal output: %v", err)
	}
	payload := string(encoded)
	for _, marker := range []string{canary, "synthetic-probe-user", "mysql://", "db-synthetic.invalid", "Last_IO_Error", "Source_Password", "Source_User"} {
		if strings.Contains(payload, marker) {
			t.Fatalf("output leaked %q: %s", marker, payload)
		}
	}
	object := output.Objects[0]
	if object.Dynamic.Role != RoleReplica || len(output.Relations) != 1 {
		t.Fatalf("sanitized replica lost evidence: role=%q relations=%+v degradations=%+v", object.Dynamic.Role, output.Relations, object.Degradations)
	}
	if object.Dynamic.Replication.Channels[0].RelayLogFile != "" || !findDegradation(object, "replica_status", StatusDegraded, "malformed_field:relay_log_file") {
		t.Fatalf("malformed relay field not dropped/degraded: %+v degradations=%+v", object.Dynamic.Replication.Channels[0], object.Degradations)
	}
}

func TestMySQLTopologyOversizedObservationDegradesExplicitly(t *testing.T) {
	snapshot := syntheticSnapshot(defaultSyntheticInstance())
	rows := make([][]string, 0, maxObservationRows+1)
	for i := 0; i < maxObservationRows+1; i++ {
		rows = append(rows, []string{"ON", "ON"})
	}
	snapshot[string(QueryReadOnly)] = Observation{Status: StatusOK, Columns: []string{"read_only", "super_read_only"}, Rows: rows}
	output := runSingleSnapshot(t, "db-row-limit", 3306, snapshot)
	object := output.Objects[0]
	if object.Dynamic.ReadOnly != nil || object.Dynamic.SuperReadOnly != nil {
		t.Fatalf("oversized observation was parsed: %+v", object.Dynamic)
	}
	if object.Dynamic.Role != RoleUnknown {
		t.Fatalf("oversized observation guessed role %q", object.Dynamic.Role)
	}
	if !findDegradation(object, "read_only", StatusDegraded, "row_limit_exceeded") {
		t.Fatalf("row limit degradation absent: %+v", object.Degradations)
	}
}
