package backend

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Observation statuses are fixed, machine-readable degradation markers. They
// are the only status values emitted by the topology capability.
const (
	StatusOK          = "ok"
	StatusForbidden   = "forbidden"
	StatusUnsupported = "unsupported"
	StatusDegraded    = "degraded"
	StatusUnknown     = "unknown"
	StatusTimeout     = "timeout"
	StatusCancelled   = "cancelled"
)

// maxObservationRows bounds every observation to fixed-template scale and
// rejects oversized synthetic/executor results as an explicit degradation.
const maxObservationRows = 256

// QueryID identifies one fixed read-only query template.
type QueryID string

// The complete, closed set of read-only query templates the MySQL topology
// capability may execute. Business tables, user/privilege tables, arbitrary
// variable content and any state-changing statement are intentionally absent.
const (
	QueryVersion                 QueryID = "version"
	QueryReadOnly                QueryID = "read_only"
	QueryReplicationConfig       QueryID = "replication_config"
	QueryReplicaStatus           QueryID = "replica_status"
	QuerySlaveStatus             QueryID = "slave_status"
	QueryGroupReplicationMembers QueryID = "group_replication_members"
	QueryWsrepStatus             QueryID = "wsrep_status"
	QuerySourceReplicas          QueryID = "source_replicas"
	QuerySlaveHosts              QueryID = "slave_hosts"
	QuerySchemaStats             QueryID = "schema_stats"
)

// Query is one whitelisted read-only template. SQL is always a fixed literal.
type Query struct {
	ID  QueryID
	SQL string
}

// Sentinel errors returned by the SQL guard.
var (
	ErrQueryNotWhitelisted = errors.New("mysql topology: query is not in the fixed read-only whitelist")
	ErrWriteQueryRejected  = errors.New("mysql topology: state-changing SQL is forbidden")
)

// canonicalQueries is the single source of truth for executable SQL. The order
// is deterministic and is also the live observation order (except that
// SHOW SLAVE STATUS is only tried as a compatibility fallback).
var canonicalQueries = []Query{
	{QueryVersion, "SELECT VERSION() AS version, @@port AS port, @@character_set_server AS character_set_server, @@collation_server AS collation_server, @@default_storage_engine AS default_storage_engine"},
	{QueryReadOnly, "SELECT @@read_only AS read_only, @@super_read_only AS super_read_only"},
	{QueryReplicationConfig, "SHOW GLOBAL VARIABLES WHERE Variable_name IN ('log_bin','binlog_format','gtid_mode','enforce_gtid_consistency','log_replica_updates','log_slave_updates','server_id','server_uuid')"},
	{QueryReplicaStatus, "SHOW REPLICA STATUS"},
	{QuerySlaveStatus, "SHOW SLAVE STATUS"},
	{QueryGroupReplicationMembers, "SELECT COUNT(*) AS member_count FROM performance_schema.replication_group_members"},
	{QueryWsrepStatus, "SHOW GLOBAL STATUS WHERE Variable_name IN ('wsrep_cluster_size','wsrep_ready','wsrep_cluster_status')"},
	{QuerySourceReplicas, "SHOW REPLICAS"},
	{QuerySlaveHosts, "SHOW SLAVE HOSTS"},
	{QuerySchemaStats, "SELECT (SELECT COUNT(*) FROM information_schema.schemata) AS schema_count, (SELECT COUNT(*) FROM information_schema.tables) AS table_count"},
}

var canonicalByID = func() map[QueryID]Query {
	m := make(map[QueryID]Query, len(canonicalQueries))
	for _, q := range canonicalQueries {
		m[q.ID] = q
	}
	return m
}()

// forbiddenSQLKeywordRE rejects state-changing, locking, file and transaction
// control keywords anywhere in a candidate SQL string. It is a second line of
// defence behind the exact whitelist comparison.
var forbiddenSQLKeywordRE = regexp.MustCompile(`(?i)\b(SET|UPDATE|INSERT|DELETE|REPLACE|UPSERT|MERGE|DROP|ALTER|CREATE|TRUNCATE|RENAME|GRANT|REVOKE|FLUSH|START|STOP|REPLICAOF|CHANGE|RESET|KILL|CALL|DO|LOAD|LOCK|UNLOCK|HANDLER|PREPARE|EXECUTE|DEALLOCATE|BEGIN|COMMIT|ROLLBACK|SAVEPOINT|RELEASE|XA|INSTALL|UNINSTALL|SHUTDOWN|PURGE|OPTIMIZE|REPAIR|ANALYZE|USE|INTO|OUTFILE|DUMPFILE)\b`)

// WhitelistedQueries returns a defensive copy of the fixed read-only query set.
func WhitelistedQueries() []Query {
	out := make([]Query, len(canonicalQueries))
	copy(out, canonicalQueries)
	return out
}

// LookupQuery returns a whitelisted query by ID.
func LookupQuery(id QueryID) (Query, bool) {
	q, ok := canonicalByID[id]
	return q, ok
}

// ValidateReadOnlySQL accepts only a fixed whitelist template (tolerant of
// surrounding whitespace and keyword case). It rejects every write/DDL/locking
// statement, multiple statements, comments, and arbitrary SELECT/SHOW queries
// including any query that would read business rows, user/privilege details or
// variable content outside the approved templates.
func ValidateReadOnlySQL(sql string) error {
	trimmed := strings.TrimSpace(sql)
	if trimmed == "" {
		return fmt.Errorf("%w: empty SQL", ErrQueryNotWhitelisted)
	}
	if strings.ContainsRune(trimmed, 0) {
		return fmt.Errorf("%w: control characters are not allowed", ErrQueryNotWhitelisted)
	}
	if forbiddenSQLKeywordRE.MatchString(trimmed) {
		return fmt.Errorf("%w: only fixed read-only SELECT/SHOW templates are allowed", ErrWriteQueryRejected)
	}
	if strings.ContainsAny(trimmed, ";#") || strings.Contains(trimmed, "--") || strings.Contains(trimmed, "/*") || strings.Contains(trimmed, "*/") {
		return fmt.Errorf("%w: multiple statements, comments and statement separators are not allowed", ErrQueryNotWhitelisted)
	}
	first := strings.ToUpper(strings.Fields(trimmed)[0])
	if first != "SELECT" && first != "SHOW" {
		return fmt.Errorf("%w: only SELECT and SHOW are accepted", ErrQueryNotWhitelisted)
	}
	normalized := strings.Join(strings.Fields(trimmed), " ")
	for _, q := range canonicalQueries {
		if strings.EqualFold(normalized, q.SQL) {
			return nil
		}
	}
	return fmt.Errorf("%w: arbitrary queries and business-row reads are rejected", ErrQueryNotWhitelisted)
}

// ValidateQuery verifies both the template ID and its exact fixed SQL.
func ValidateQuery(q Query) error {
	canonical, ok := canonicalByID[q.ID]
	if !ok {
		return fmt.Errorf("%w: unknown query id", ErrQueryNotWhitelisted)
	}
	if err := ValidateReadOnlySQL(q.SQL); err != nil {
		return err
	}
	normalized := strings.Join(strings.Fields(strings.TrimSpace(q.SQL)), " ")
	if !strings.EqualFold(normalized, canonical.SQL) {
		return fmt.Errorf("%w: query id %q does not match its fixed template", ErrQueryNotWhitelisted, q.ID)
	}
	return nil
}

// QueryError is a sanitized observation failure. It deliberately carries only a
// fixed status/reason code, never stderr, returned rows or connection details.
type QueryError struct {
	Status string
	Reason string
}

func (e *QueryError) Error() string {
	if e == nil {
		return "mysql topology: query observation failed"
	}
	status := normalizeStatusToken(e.Status)
	if status == "" {
		status = StatusDegraded
	}
	return "mysql topology: query observation " + status
}

// classifyExecutorError maps an executor error to a fixed status/reason without
// retaining any raw error text in outputs.
func classifyExecutorError(err error) (string, string) {
	if err == nil {
		return StatusOK, ""
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return StatusTimeout, "timeout"
	}
	if errors.Is(err, context.Canceled) {
		return StatusCancelled, "cancelled"
	}
	var queryErr *QueryError
	if errors.As(err, &queryErr) {
		status := normalizeStatusToken(queryErr.Status)
		if status == "" {
			status = StatusDegraded
		}
		return status, safeReason(status, queryErr.Reason)
	}
	return classifyErrorText(err.Error())
}

// fixedReasons is the closed set of sanitized observation reasons that may
// appear in output. Anything else collapses to the status default.
var fixedReasons = map[string]bool{
	"permission_denied":             true,
	"not_supported":                 true,
	"observation_degraded":          true,
	"observation_failed":            true,
	"observation_unknown":           true,
	"timeout":                       true,
	"cancelled":                     true,
	"client_failed":                 true,
	"mysql_client_unavailable":      true,
	"malformed_result":              true,
	"missing_target_host":           true,
	"row_limit_exceeded":            true,
	"executor_unavailable":          true,
	"read_only_candidate":           true,
	"downstream_status_unavailable": true,
	"primary_evidence_unconfirmed":  true,
	"insufficient_role_evidence":    true,
	"group_membership_unavailable":  true,
	"replica_status_unavailable":    true,
}

func safeReason(status, reason string) string {
	if fixedReasons[reason] {
		return reason
	}
	return defaultReason(status)
}

// classifyErrorText classifies a text failure for local decision making only.
// The text itself is never copied into results, errors, evidence or summaries.
func classifyErrorText(text string) (string, string) {
	lower := strings.ToLower(text)
	switch {
	case strings.Contains(lower, "deadline exceeded"), strings.Contains(lower, "timed out"), strings.Contains(lower, "timeout"):
		return StatusTimeout, "timeout"
	case strings.Contains(lower, "context canceled"), strings.Contains(lower, "cancelled"), strings.Contains(lower, "canceled"):
		return StatusCancelled, "cancelled"
	case containsAny(lower, "access denied", "command denied", "permission denied", "permission", "not allowed", "privilege", "denied"):
		return StatusForbidden, "permission_denied"
	case containsAny(lower, "syntax error", "sql syntax", "not supported", "unsupported", "unknown column", "unknown table", "unknown system variable", "doesn't exist", "does not exist", "no such table", "no such column"):
		return StatusUnsupported, "not_supported"
	default:
		return StatusDegraded, "observation_failed"
	}
}

func containsAny(value string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(value, needle) {
			return true
		}
	}
	return false
}

func normalizeStatusToken(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "ok", "success":
		return StatusOK
	case "forbidden":
		return StatusForbidden
	case "unsupported":
		return StatusUnsupported
	case "degraded", "error", "failed", "failure":
		return StatusDegraded
	case "unknown", "missing":
		return StatusUnknown
	case "timeout":
		return StatusTimeout
	case "cancelled", "canceled":
		return StatusCancelled
	default:
		return ""
	}
}

func defaultReason(status string) string {
	switch status {
	case StatusOK:
		return ""
	case StatusForbidden:
		return "permission_denied"
	case StatusUnsupported:
		return "not_supported"
	case StatusUnknown:
		return "observation_unknown"
	case StatusTimeout:
		return "timeout"
	case StatusCancelled:
		return "cancelled"
	default:
		return "observation_degraded"
	}
}
