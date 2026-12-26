package backend

import (
	"sort"
	"strconv"
)

// Synthetic, non-production identifiers used only by topology tests.
const (
	syntheticUUIDSourceA  = "11111111-1111-1111-1111-111111111111"
	syntheticUUIDReplicaA = "22222222-2222-2222-2222-222222222222"
	syntheticUUIDSourceB  = "33333333-3333-3333-3333-333333333333"
	syntheticUUIDReplicaB = "44444444-4444-4444-4444-444444444444"
)

var modernReplicaColumns = []string{
	"Channel_Name",
	"Source_UUID",
	"Source_Server_Id",
	"Replica_IO_Running",
	"Replica_SQL_Running",
	"Seconds_Behind_Source",
	"Auto_Position",
	"Source_Log_File",
	"Read_Source_Log_Pos",
	"Exec_Source_Log_Pos",
	"Relay_Log_File",
	"Relay_Log_Pos",
	"Relay_Log_Space",
	"Retrieved_Gtid_Set",
	"Executed_Gtid_Set",
}

var legacyReplicaColumns = []string{
	"Channel_Name",
	"Master_UUID",
	"Master_Server_Id",
	"Slave_IO_Running",
	"Slave_SQL_Running",
	"Seconds_Behind_Master",
	"Auto_Position",
	"Master_Log_File",
	"Read_Master_Log_Pos",
	"Exec_Master_Log_Pos",
	"Relay_Log_File",
	"Relay_Log_Pos",
	"Relay_Log_Space",
	"Retrieved_Gtid_Set",
	"Executed_Gtid_Set",
}

func syntheticVersion(version string, port int) Observation {
	return Observation{
		Status:  StatusOK,
		Columns: []string{"version", "port", "character_set_server", "collation_server", "default_storage_engine"},
		Rows:    [][]string{{version, strconv.Itoa(port), "utf8mb4", "utf8mb4_0900_ai_ci", "InnoDB"}},
	}
}

func syntheticReadOnly(readOnly, superReadOnly bool) Observation {
	readOnlyValue, superValue := "OFF", "OFF"
	if readOnly {
		readOnlyValue = "ON"
	}
	if superReadOnly {
		superValue = "ON"
	}
	return Observation{
		Status:  StatusOK,
		Columns: []string{"read_only", "super_read_only"},
		Rows:    [][]string{{readOnlyValue, superValue}},
	}
}

func syntheticConfig(fields map[string]string) Observation {
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	sort.Strings(names)
	rows := make([][]string, 0, len(names))
	for _, name := range names {
		rows = append(rows, []string{name, fields[name]})
	}
	return Observation{
		Status:  StatusOK,
		Columns: []string{"Variable_name", "Value"},
		Rows:    rows,
	}
}

func defaultReplicationConfig(serverID uint32, serverUUID string, logBin bool, gtidMode string, logReplicaUpdates bool) map[string]string {
	boolText := func(value bool) string {
		if value {
			return "ON"
		}
		return "OFF"
	}
	return map[string]string{
		"log_bin":                  boolText(logBin),
		"binlog_format":            "ROW",
		"gtid_mode":                gtidMode,
		"enforce_gtid_consistency": boolText(gtidMode == "ON"),
		"log_replica_updates":      boolText(logReplicaUpdates),
		"server_id":                strconv.FormatUint(uint64(serverID), 10),
		"server_uuid":              serverUUID,
	}
}

func rowFor(columns []string, values map[string]string) []string {
	row := make([]string, len(columns))
	for i, column := range columns {
		row[i] = values[column]
	}
	return row
}

func syntheticRows(columns []string, rows ...map[string]string) Observation {
	matrix := make([][]string, 0, len(rows))
	for _, values := range rows {
		matrix = append(matrix, rowFor(columns, values))
	}
	return Observation{Status: StatusOK, Columns: columns, Rows: matrix}
}

func replicaValues(sourceUUID string, sourceServerID int, io, sql, behind, autoPosition, sourceLogFile, readPos, execPos, retrievedGTID, executedGTID string) map[string]string {
	return map[string]string{
		"Channel_Name":          "",
		"Source_UUID":           sourceUUID,
		"Source_Server_Id":      strconv.Itoa(sourceServerID),
		"Replica_IO_Running":    io,
		"Replica_SQL_Running":   sql,
		"Seconds_Behind_Source": behind,
		"Auto_Position":         autoPosition,
		"Source_Log_File":       sourceLogFile,
		"Read_Source_Log_Pos":   readPos,
		"Exec_Source_Log_Pos":   execPos,
		"Relay_Log_File":        "relay-bin.000001",
		"Relay_Log_Pos":         "64",
		"Relay_Log_Space":       "960",
		"Retrieved_Gtid_Set":    retrievedGTID,
		"Executed_Gtid_Set":     executedGTID,
	}
}

func syntheticGroup(memberCount int) Observation {
	return Observation{
		Status:  StatusOK,
		Columns: []string{"member_count"},
		Rows:    [][]string{{strconv.Itoa(memberCount)}},
	}
}

func syntheticWsrepEmpty() Observation {
	return Observation{Status: StatusOK, Columns: []string{"Variable_name", "Value"}, Rows: [][]string{}}
}

func syntheticWsrep(clusterSize int, ready, status string) Observation {
	return Observation{
		Status:  StatusOK,
		Columns: []string{"Variable_name", "Value"},
		Rows: [][]string{
			{"wsrep_cluster_size", strconv.Itoa(clusterSize)},
			{"wsrep_ready", ready},
			{"wsrep_cluster_status", status},
		},
	}
}

func syntheticSchema(schemaCount, tableCount int) Observation {
	return Observation{
		Status:  StatusOK,
		Columns: []string{"schema_count", "table_count"},
		Rows:    [][]string{{strconv.Itoa(schemaCount), strconv.Itoa(tableCount)}},
	}
}

var sourceReplicaColumns = []string{"Server_Id", "Replica_UUID", "Source_Id"}

func syntheticConnectedReplicasEmpty() Observation {
	return Observation{Status: StatusOK, Columns: sourceReplicaColumns, Rows: [][]string{}}
}

func syntheticSourceReplicas(rows ...map[string]string) Observation {
	return syntheticRows(sourceReplicaColumns, rows...)
}

type syntheticInstance struct {
	version           string
	port              int
	readOnly          bool
	superReadOnly     bool
	logBin            bool
	gtidMode          string
	logReplicaUpdates bool
	serverID          uint32
	serverUUID        string
	replicaRows       [][]string
	replicaColumns    []string
	memberCount       int
	wsrep             *Observation
	schemaCount       int
	tableCount        int
}

func defaultSyntheticInstance() syntheticInstance {
	return syntheticInstance{
		version:           "8.0.0-synthetic",
		port:              3306,
		logBin:            true,
		gtidMode:          "ON",
		logReplicaUpdates: true,
		serverID:          101,
		serverUUID:        syntheticUUIDSourceA,
		schemaCount:       4,
		tableCount:        24,
	}
}

func syntheticSnapshot(cfg syntheticInstance) Snapshot {
	columns := cfg.replicaColumns
	if columns == nil {
		columns = modernReplicaColumns
	}
	rows := cfg.replicaRows
	if rows == nil {
		rows = [][]string{}
	}
	wsrep := syntheticWsrepEmpty()
	if cfg.wsrep != nil {
		wsrep = *cfg.wsrep
	}
	return Snapshot{
		string(QueryVersion):                 syntheticVersion(cfg.version, cfg.port),
		string(QueryReadOnly):                syntheticReadOnly(cfg.readOnly, cfg.superReadOnly),
		string(QueryReplicationConfig):       syntheticConfig(defaultReplicationConfig(cfg.serverID, cfg.serverUUID, cfg.logBin, cfg.gtidMode, cfg.logReplicaUpdates)),
		string(QueryReplicaStatus):           Observation{Status: StatusOK, Columns: columns, Rows: rows},
		string(QueryGroupReplicationMembers): syntheticGroup(cfg.memberCount),
		string(QueryWsrepStatus):             wsrep,
		string(QuerySourceReplicas):          syntheticConnectedReplicasEmpty(),
		string(QuerySchemaStats):             syntheticSchema(cfg.schemaCount, cfg.tableCount),
	}
}
