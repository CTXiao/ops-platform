package backend

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestMySQLTopologyWhitelistIsFixedReadOnlySet(t *testing.T) {
	queries := WhitelistedQueries()
	if len(queries) != 10 {
		t.Fatalf("whitelist size = %d, want 10 fixed templates", len(queries))
	}
	seen := map[QueryID]bool{}
	for _, query := range queries {
		if seen[query.ID] {
			t.Fatalf("duplicate query id %q", query.ID)
		}
		seen[query.ID] = true
		trimmed := strings.ToUpper(strings.TrimSpace(query.SQL))
		if !strings.HasPrefix(trimmed, "SELECT ") && !strings.HasPrefix(trimmed, "SHOW ") {
			t.Fatalf("%s is not a SELECT/SHOW template: %q", query.ID, query.SQL)
		}
		if forbiddenSQLKeywordRE.MatchString(query.SQL) {
			t.Fatalf("%s contains a forbidden write/DDL keyword: %q", query.ID, query.SQL)
		}
		if err := ValidateQuery(query); err != nil {
			t.Fatalf("whitelisted query %s rejected: %v", query.ID, err)
		}
		if err := ValidateReadOnlySQL(query.SQL); err != nil {
			t.Fatalf("whitelisted SQL %s rejected: %v", query.ID, err)
		}
		lower := strings.ToLower(query.SQL)
		for _, forbidden := range []string{"mysql.user", "mysql.db", "orders", "customers", " * from ", "processlist", "show tables", "show databases", "show grants"} {
			if strings.Contains(lower, forbidden) {
				t.Fatalf("%s reads business/user rows: %q", query.ID, query.SQL)
			}
		}
	}
	for _, required := range []QueryID{QueryVersion, QueryReadOnly, QueryReplicationConfig, QueryReplicaStatus, QuerySlaveStatus, QueryGroupReplicationMembers, QueryWsrepStatus, QuerySourceReplicas, QuerySlaveHosts, QuerySchemaStats} {
		if !seen[required] {
			t.Fatalf("missing required template %q", required)
		}
	}
	// The live order never executes both replica status dialects by default.
	if queries[3].ID != QueryReplicaStatus || queries[4].ID != QuerySlaveStatus {
		t.Fatalf("unexpected replica compatibility template order: %q, %q", queries[3].ID, queries[4].ID)
	}
	// Case and surrounding/internal whitespace do not change the fixed template.
	version := queries[0].SQL
	if err := ValidateReadOnlySQL("  " + strings.ToLower(version) + "  "); err != nil {
		t.Fatalf("normalized whitelist template should validate: %v", err)
	}

	// The returned copy must not mutate the internal whitelist.
	queries[0].SQL = "UPDATE t SET x=1"
	fresh, _ := LookupQuery(QueryVersion)
	if fresh.SQL != version {
		t.Fatalf("WhitelistedQueries leaked internal slice")
	}
}

func TestMySQLTopologySQLGuardRejectsWriteStatements(t *testing.T) {
	writes := []string{
		"SET GLOBAL read_only=ON",
		"SET @a=1",
		"UPDATE orders SET status='x' WHERE id=1",
		"INSERT INTO orders(id) VALUES (1)",
		"DELETE FROM orders WHERE id=1",
		"REPLACE INTO orders(id) VALUES (1)",
		"DROP TABLE orders",
		"ALTER TABLE orders ADD COLUMN x INT",
		"CREATE TABLE orders (id INT)",
		"TRUNCATE TABLE orders",
		"RENAME TABLE orders TO archive_orders",
		"GRANT ALL ON *.* TO u",
		"REVOKE ALL ON *.* FROM u",
		"FLUSH PRIVILEGES",
		"START REPLICA",
		"STOP REPLICA",
		"REPLICAOF source.invalid:3306",
		"CHANGE REPLICATION SOURCE TO SOURCE_HOST='source.invalid'",
		"RESET MASTER",
		"KILL 123",
		"LOAD DATA INFILE 'x' INTO TABLE orders",
		"LOCK TABLES orders WRITE",
		"CALL rotate()",
		"BEGIN",
		"COMMIT",
		"SELECT 1; SET GLOBAL read_only=ON",
		"SELECT VERSION() INTO OUTFILE 'x'",
	}
	for _, sql := range writes {
		if err := ValidateReadOnlySQL(sql); !errors.Is(err, ErrWriteQueryRejected) {
			t.Fatalf("write SQL %q: err = %v, want ErrWriteQueryRejected", sql, err)
		}
		if err := ValidateQuery(Query{ID: QueryVersion, SQL: sql}); !errors.Is(err, ErrWriteQueryRejected) {
			t.Fatalf("ValidateQuery write %q: err = %v, want ErrWriteQueryRejected", sql, err)
		}
	}
}

func TestMySQLTopologySQLGuardRejectsBusinessReadsAndArbitraryQueries(t *testing.T) {
	queries := []string{
		"SELECT * FROM orders LIMIT 1",
		"SELECT id, email FROM customers",
		"SELECT user, host FROM mysql.user",
		"SELECT * FROM mysql.db",
		"SHOW TABLES",
		"SHOW DATABASES",
		"SHOW PROCESSLIST",
		"SHOW GRANTS",
		"SELECT @@version",
		"SELECT @@hostname",
		"SELECT 1",
		"SELECT * FROM performance_schema.threads",
		"SHOW REPLICA STATUS; SHOW SLAVE STATUS",
		"SELECT VERSION() AS version -- trailing comment",
		"SELECT VERSION() /* embedded comment */",
		"SHOW REPLICA STATUS # comment",
		"",
		"   ",
		"SELECT VERSION()\x00",
	}
	for _, sql := range queries {
		if err := ValidateReadOnlySQL(sql); !errors.Is(err, ErrQueryNotWhitelisted) {
			t.Fatalf("non-whitelisted SQL %q: err = %v, want ErrQueryNotWhitelisted", sql, err)
		}
	}
	if err := ValidateQuery(Query{ID: "arbitrary", SQL: "SELECT VERSION()"}); !errors.Is(err, ErrQueryNotWhitelisted) {
		t.Fatalf("unknown template id: %v", err)
	}
	if err := ValidateQuery(Query{ID: QueryVersion, SQL: "SELECT 1"}); !errors.Is(err, ErrQueryNotWhitelisted) {
		t.Fatalf("id/SQL mismatch: %v", err)
	}
	if _, ok := LookupQuery("sql"); ok {
		t.Fatalf("arbitrary query id unexpectedly exists")
	}
}

func TestMySQLTopologyCLIExecutorGuardsBeforeSpawningClient(t *testing.T) {
	executor := &cliQueryExecutor{binary: "definitely-not-a-real-binary-for-test", target: executionTarget{host: "db-synthetic.invalid"}}
	ctx := context.Background()
	if _, err := executor.Query(ctx, Query{ID: QueryVersion, SQL: "UPDATE orders SET status='x'"}); !errors.Is(err, ErrWriteQueryRejected) {
		t.Fatalf("cli executor write: err = %v, want ErrWriteQueryRejected", err)
	}
	if _, err := executor.Query(ctx, Query{ID: "business", SQL: "SELECT * FROM orders"}); !errors.Is(err, ErrQueryNotWhitelisted) {
		t.Fatalf("cli executor arbitrary select: err = %v, want ErrQueryNotWhitelisted", err)
	}
	if _, err := executor.Query(ctx, Query{ID: QuerySlaveStatus, SQL: "SHOW SLAVE STATUS"}); err == nil {
		t.Fatalf("expected sanitized client failure for unavailable test binary")
	} else if strings.Contains(err.Error(), "definitely-not-a-real-binary") || strings.Contains(err.Error(), "SELECT") || strings.Contains(err.Error(), "SHOW") {
		t.Fatalf("client failure leaked raw command detail: %v", err)
	}
}

func TestMySQLTopologyErrorClassificationStaysSanitized(t *testing.T) {
	cases := []struct {
		text       string
		wantStatus string
		wantReason string
	}{
		{text: "ERROR 1064 (42000) at line 1: You have an error in your SQL syntax; check the manual near 'REPLICA STATUS'", wantStatus: StatusUnsupported, wantReason: "not_supported"},
		{text: "ERROR 1146 (42S02): Table 'performance_schema.replication_group_members' doesn't exist", wantStatus: StatusUnsupported, wantReason: "not_supported"},
		{text: "ERROR 1227 (42000): Access denied; you need REPLICA MONITOR privilege", wantStatus: StatusForbidden, wantReason: "permission_denied"},
		{text: "ERROR 1142 (42000): SELECT command denied to user 'synthetic'@'db-synthetic.invalid'", wantStatus: StatusForbidden, wantReason: "permission_denied"},
		{text: "unexpected transport failure password=synthetic-canary", wantStatus: StatusDegraded, wantReason: "observation_failed"},
	}
	for _, tc := range cases {
		status, reason := classifyExecutorError(errors.New(tc.text))
		if status != tc.wantStatus || reason != tc.wantReason {
			t.Fatalf("classify %q = %s/%s, want %s/%s", tc.text, status, reason, tc.wantStatus, tc.wantReason)
		}
		if strings.Contains(reason, "synthetic-canary") {
			t.Fatalf("classification leaked raw error text into reason")
		}
	}
	status, reason := classifyExecutorError(&QueryError{Status: StatusDegraded, Reason: "password=synthetic-canary"})
	if status != StatusDegraded || reason != "observation_degraded" {
		t.Fatalf("unsafe QueryError reason was not collapsed: %s/%s", status, reason)
	}
}
