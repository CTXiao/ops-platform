package backend

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

type scriptedExecutor struct {
	mu      sync.Mutex
	calls   []Query
	handler func(ctx context.Context, query Query, call int) (ResultSet, error)
}

func (e *scriptedExecutor) Query(ctx context.Context, query Query) (ResultSet, error) {
	e.mu.Lock()
	e.calls = append(e.calls, query)
	call := len(e.calls)
	e.mu.Unlock()
	if e.handler != nil {
		return e.handler(ctx, query, call)
	}
	return ResultSet{}, nil
}

func (e *scriptedExecutor) recorded() []Query {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]Query, len(e.calls))
	copy(out, e.calls)
	return out
}

func executorFromSnapshot(snapshot Snapshot) *scriptedExecutor {
	return &scriptedExecutor{handler: func(_ context.Context, query Query, _ int) (ResultSet, error) {
		obs, ok := snapshot[string(query.ID)]
		if !ok {
			return ResultSet{}, &QueryError{Status: StatusUnsupported, Reason: "missing_fixture"}
		}
		if obs.Status != "" && obs.Status != StatusOK {
			return ResultSet{}, &QueryError{Status: obs.Status, Reason: defaultReason(normalizeStatusTokenOr(obs.Status))}
		}
		return ResultSet{Columns: obs.Columns, Rows: obs.Rows}, nil
	}}
}

type syntheticCredentialResolver struct {
	id       string
	material capapi.CredentialMaterial
	err      error
	calls    int
}

func (r *syntheticCredentialResolver) Resolve(_ context.Context, credentialID string) (capapi.CredentialMaterial, error) {
	r.calls++
	if r.err != nil {
		return capapi.CredentialMaterial{}, r.err
	}
	if credentialID != r.id {
		return capapi.CredentialMaterial{}, errors.New("unknown synthetic credential reference")
	}
	return r.material, nil
}

type captureRegistry struct {
	handlers map[string]capapi.Handler
}

func (r *captureRegistry) Register(capabilityID string, handler capapi.Handler) error {
	if r.handlers == nil {
		r.handlers = make(map[string]capapi.Handler)
	}
	r.handlers[capabilityID] = handler
	return nil
}

func callIDs(calls []Query) []QueryID {
	ids := make([]QueryID, len(calls))
	for i, call := range calls {
		ids[i] = call.ID
	}
	return ids
}

func TestMySQLTopologyExecutorRunsOnlyWhitelistedTemplatesInOrder(t *testing.T) {
	cfg := defaultSyntheticInstance()
	cfg.readOnly = false
	cfg.superReadOnly = false
	snapshot := syntheticSnapshot(cfg)
	executor := executorFromSnapshot(snapshot)
	handler := NewTopologyHandler(executor)
	var progress []int
	result, err := handler.Handle(context.Background(), capapi.Request{
		Input: json.RawMessage(`{"project_id":"p-synthetic","host":"db-live-a","port":3306}`),
		Progress: func(percent int, _ string) {
			progress = append(progress, percent)
		},
	})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	calls := executor.recorded()
	want := []QueryID{QueryVersion, QueryReadOnly, QueryReplicationConfig, QueryReplicaStatus, QueryGroupReplicationMembers, QueryWsrepStatus, QuerySourceReplicas, QuerySchemaStats}
	ids := callIDs(calls)
	if len(ids) != len(want) {
		t.Fatalf("executed %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("call[%d] = %q, want %q", i, ids[i], want[i])
		}
		if err := ValidateQuery(calls[i]); err != nil {
			t.Fatalf("executor received non-whitelisted query %+v: %v", calls[i], err)
		}
	}
	output := result.Output.(TopologyOutput)
	if len(output.Objects) != 1 || output.Objects[0].Identity != "db-live-a:3306" || output.Objects[0].Dynamic.Role != RoleStandalone {
		t.Fatalf("unexpected live output: %+v", output.Objects)
	}
	if len(progress) < 2 || progress[0] != 5 || progress[len(progress)-1] != 100 {
		t.Fatalf("progress not reported start/end: %v", progress)
	}
	if !strings.Contains(result.Summary, "standalone=1") || strings.Contains(result.Summary, "db-live-a") {
		t.Fatalf("summary = %q", result.Summary)
	}
}

func TestMySQLTopologyExecutorFallsBackToSlaveStatusOnlyWhenUnsupported(t *testing.T) {
	cfg := defaultSyntheticInstance()
	cfg.readOnly = true
	cfg.superReadOnly = true
	cfg.logReplicaUpdates = false
	cfg.gtidMode = "OFF"
	snapshot := syntheticSnapshot(cfg)
	legacyValues := map[string]string{
		"Channel_Name":          "",
		"Master_UUID":           syntheticUUIDSourceA,
		"Master_Server_Id":      "101",
		"Slave_IO_Running":      "Yes",
		"Slave_SQL_Running":     "Yes",
		"Seconds_Behind_Master": "0",
		"Auto_Position":         "0",
		"Master_Log_File":       "mysql-bin.000001",
		"Read_Master_Log_Pos":   "100",
		"Exec_Master_Log_Pos":   "100",
		"Relay_Log_File":        "relay-bin.000001",
		"Relay_Log_Pos":         "64",
		"Relay_Log_Space":       "900",
		"Retrieved_Gtid_Set":    "",
		"Executed_Gtid_Set":     "",
	}
	executor := &scriptedExecutor{handler: func(_ context.Context, query Query, _ int) (ResultSet, error) {
		switch query.ID {
		case QueryReplicaStatus:
			return ResultSet{}, &QueryError{Status: StatusUnsupported, Reason: "not_supported"}
		case QuerySlaveStatus:
			return ResultSet{Columns: legacyReplicaColumns, Rows: [][]string{rowFor(legacyReplicaColumns, legacyValues)}}, nil
		default:
			obs := snapshot[string(query.ID)]
			return ResultSet{Columns: obs.Columns, Rows: obs.Rows}, nil
		}
	}}
	handler := NewTopologyHandler(executor)
	result, err := handler.Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"host":"db-legacy-live","port":3306}`)})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	want := []QueryID{QueryVersion, QueryReadOnly, QueryReplicationConfig, QueryReplicaStatus, QuerySlaveStatus, QueryGroupReplicationMembers, QueryWsrepStatus, QuerySourceReplicas, QuerySchemaStats}
	ids := callIDs(executor.recorded())
	if len(ids) != len(want) {
		t.Fatalf("executed %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("call[%d] = %q, want %q", i, ids[i], want[i])
		}
	}
	output := result.Output.(TopologyOutput)
	if output.Objects[0].Dynamic.Role != RoleReplica {
		t.Fatalf("fallback role = %q, want replica; degradations=%+v", output.Objects[0].Dynamic.Role, output.Objects[0].Degradations)
	}
	if len(output.Relations) != 1 || output.Relations[0].Source != "mysql:uuid:"+syntheticUUIDSourceA || output.Relations[0].SourceResolved {
		t.Fatalf("fallback relation = %+v", output.Relations)
	}

	// If the compatibility dialect is also unsupported, the role stays unknown.
	bothUnsupported := &scriptedExecutor{handler: func(_ context.Context, query Query, _ int) (ResultSet, error) {
		switch query.ID {
		case QueryReplicaStatus, QuerySlaveStatus:
			return ResultSet{}, &QueryError{Status: StatusUnsupported, Reason: "not_supported"}
		default:
			obs := snapshot[string(query.ID)]
			return ResultSet{Columns: obs.Columns, Rows: obs.Rows}, nil
		}
	}}
	resultUnsupported, err := NewTopologyHandler(bothUnsupported).Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"host":"db-legacy-live","port":3306}`)})
	if err != nil {
		t.Fatalf("Handle unsupported: %v", err)
	}
	outputUnsupported := resultUnsupported.Output.(TopologyOutput)
	if outputUnsupported.Objects[0].Dynamic.Role != RoleUnknown || len(outputUnsupported.Relations) != 0 {
		t.Fatalf("both unsupported guessed: %+v", outputUnsupported)
	}
	if len(bothUnsupported.recorded()) != 9 {
		t.Fatalf("both unsupported calls = %d, want 9", len(bothUnsupported.recorded()))
	}
}

func TestMySQLTopologyExecutorPermissionErrorRedactsAndDoesNotFallback(t *testing.T) {
	canary := "synthetic-canary-not-a-real-credential"
	cfg := defaultSyntheticInstance()
	snapshot := syntheticSnapshot(cfg)
	executor := &scriptedExecutor{handler: func(_ context.Context, query Query, _ int) (ResultSet, error) {
		if query.ID == QueryReplicaStatus {
			return ResultSet{}, errors.New("Access denied for user 'synthetic-probe-user' using password=" + canary + " dsn=mysql://synthetic-probe-user:" + canary + "@db-synthetic.invalid:3306/?password=" + canary)
		}
		obs := snapshot[string(query.ID)]
		return ResultSet{Columns: obs.Columns, Rows: obs.Rows}, nil
	}}
	result, err := NewTopologyHandler(executor).Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"host":"db-denied-live","port":3306}`)})
	if err != nil {
		t.Fatalf("permission failure should degrade, not abort: %v", err)
	}
	calls := executor.recorded()
	if len(calls) != 8 {
		t.Fatalf("calls = %v, want 8 without slave fallback", callIDs(calls))
	}
	for _, call := range calls {
		if call.ID == QuerySlaveStatus || call.ID == QuerySlaveHosts {
			t.Fatalf("permission failure retried with compatibility dialect %q", call.ID)
		}
	}
	output := result.Output.(TopologyOutput)
	object := output.Objects[0]
	if object.Dynamic.Role != RoleUnknown || len(output.Relations) != 0 {
		t.Fatalf("permission failure guessed role/relation: %q %+v", object.Dynamic.Role, output.Relations)
	}
	if !findDegradation(object, "replica_status", StatusForbidden, "permission_denied") {
		t.Fatalf("forbidden degradation absent: %+v", object.Degradations)
	}
	encoded, _ := json.Marshal(result.Output)
	assertNoCanary(t, "permission output", string(encoded), canary)
	assertNoCanary(t, "permission output user", string(encoded), "synthetic-probe-user")
	assertNoCanary(t, "permission summary", result.Summary, canary)
	if strings.Contains(string(encoded), "mysql://") || strings.Contains(result.Summary, "mysql://") {
		t.Fatalf("connection string leaked into output or summary")
	}
}

func TestMySQLTopologyLivePrimaryRequiresConnectedReplicaObservation(t *testing.T) {
	cfg := defaultSyntheticInstance()
	cfg.readOnly = false
	cfg.superReadOnly = false
	cfg.logBin = true
	cfg.serverID = 101
	cfg.serverUUID = syntheticUUIDSourceA
	snapshot := syntheticSnapshot(cfg)
	connected := syntheticSourceReplicas(map[string]string{"Server_Id": "102", "Replica_UUID": syntheticUUIDReplicaA, "Source_Id": "101"})
	executor := &scriptedExecutor{handler: func(_ context.Context, query Query, _ int) (ResultSet, error) {
		if query.ID == QuerySourceReplicas {
			return ResultSet{Columns: connected.Columns, Rows: connected.Rows}, nil
		}
		if query.ID == QuerySlaveHosts {
			return ResultSet{}, &QueryError{Status: StatusUnsupported, Reason: "not_supported"}
		}
		obs := snapshot[string(query.ID)]
		return ResultSet{Columns: obs.Columns, Rows: obs.Rows}, nil
	}}
	result, err := NewTopologyHandler(executor).Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"host":"db-live-source","port":3306}`)})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	want := []QueryID{QueryVersion, QueryReadOnly, QueryReplicationConfig, QueryReplicaStatus, QueryGroupReplicationMembers, QueryWsrepStatus, QuerySourceReplicas, QuerySchemaStats}
	ids := callIDs(executor.recorded())
	if len(ids) != len(want) {
		t.Fatalf("executed %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("call[%d] = %q, want %q", i, ids[i], want[i])
		}
	}
	output := result.Output.(TopologyOutput)
	object := output.Objects[0]
	if object.Dynamic.Role != RolePrimary {
		t.Fatalf("role = %q, want primary from connected replica observation (basis=%v degradations=%+v)", object.Dynamic.Role, object.Dynamic.RoleBasis, object.Degradations)
	}
	foundBasis := false
	for _, token := range object.Dynamic.RoleBasis {
		if token == "connected_replicas_observed" {
			foundBasis = true
		}
	}
	if !foundBasis || len(output.Relations) != 0 || !hasCapability(output, "connected_replicas") {
		t.Fatalf("live primary basis/relations/caps = %v / %+v / %v", object.Dynamic.RoleBasis, output.Relations, output.Capabilities)
	}
}

func TestMySQLTopologyExecutorFallsBackToSlaveHostsOnlyWhenSourceReplicasUnsupported(t *testing.T) {
	cfg := defaultSyntheticInstance()
	cfg.readOnly = false
	cfg.superReadOnly = false
	cfg.logBin = true
	cfg.serverID = 101
	cfg.serverUUID = syntheticUUIDSourceA
	snapshot := syntheticSnapshot(cfg)
	executor := &scriptedExecutor{handler: func(_ context.Context, query Query, _ int) (ResultSet, error) {
		switch query.ID {
		case QuerySourceReplicas:
			return ResultSet{}, &QueryError{Status: StatusUnsupported, Reason: "not_supported"}
		case QuerySlaveHosts:
			return ResultSet{
				Columns: []string{"Server_id", "Host", "Port", "Master_id", "Slave_UUID"},
				Rows:    [][]string{{"102", "synthetic-host.invalid", "3306", "101", syntheticUUIDReplicaA}},
			}, nil
		default:
			obs := snapshot[string(query.ID)]
			return ResultSet{Columns: obs.Columns, Rows: obs.Rows}, nil
		}
	}}
	result, err := NewTopologyHandler(executor).Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"host":"db-live-legacy-source","port":3306}`)})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	want := []QueryID{QueryVersion, QueryReadOnly, QueryReplicationConfig, QueryReplicaStatus, QueryGroupReplicationMembers, QueryWsrepStatus, QuerySourceReplicas, QuerySlaveHosts, QuerySchemaStats}
	ids := callIDs(executor.recorded())
	if len(ids) != len(want) {
		t.Fatalf("executed %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("call[%d] = %q, want %q", i, ids[i], want[i])
		}
	}
	output := result.Output.(TopologyOutput)
	if output.Objects[0].Dynamic.Role != RolePrimary {
		t.Fatalf("legacy hosts fallback role = %q, want primary (basis=%v degradations=%+v)", output.Objects[0].Dynamic.Role, output.Objects[0].Dynamic.RoleBasis, output.Objects[0].Degradations)
	}
	encoded, _ := json.Marshal(result.Output)
	if strings.Contains(string(encoded), "synthetic-host.invalid") {
		t.Fatalf("legacy host column leaked: %s", encoded)
	}

	// A forbidden source-side observation is not retried with the legacy dialect
	// and leaves the role explicitly unknown.
	forbidden := &scriptedExecutor{handler: func(_ context.Context, query Query, _ int) (ResultSet, error) {
		if query.ID == QuerySourceReplicas {
			return ResultSet{}, errors.New("Access denied for user 'synthetic-probe-user' to SHOW REPLICAS")
		}
		if query.ID == QuerySlaveHosts {
			return ResultSet{}, errors.New("unexpected fallback call")
		}
		obs := snapshot[string(query.ID)]
		return ResultSet{Columns: obs.Columns, Rows: obs.Rows}, nil
	}}
	resultForbidden, err := NewTopologyHandler(forbidden).Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"host":"db-live-denied-source","port":3306}`)})
	if err != nil {
		t.Fatalf("Handle forbidden source replicas: %v", err)
	}
	for _, call := range forbidden.recorded() {
		if call.ID == QuerySlaveHosts {
			t.Fatalf("forbidden source replica observation fell back to %q", call.ID)
		}
	}
	outputForbidden := resultForbidden.Output.(TopologyOutput)
	if outputForbidden.Objects[0].Dynamic.Role != RoleUnknown {
		t.Fatalf("forbidden source replica role = %q, want unknown", outputForbidden.Objects[0].Dynamic.Role)
	}
	if !findDegradation(outputForbidden.Objects[0], "source_replicas", StatusForbidden, "permission_denied") {
		t.Fatalf("forbidden source replica degradation absent: %+v", outputForbidden.Objects[0].Degradations)
	}
}

func TestMySQLTopologyTimeoutStopsWithoutRetry(t *testing.T) {
	executor := &scriptedExecutor{handler: func(ctx context.Context, query Query, _ int) (ResultSet, error) {
		if query.ID == QueryReplicaStatus {
			select {
			case <-ctx.Done():
				return ResultSet{}, ctx.Err()
			case <-time.After(2 * time.Second):
				return ResultSet{}, errors.New("fake executor was not cancelled")
			}
		}
		return ResultSet{}, nil
	}}
	start := time.Now()
	_, err := NewTopologyHandler(executor).Handle(context.Background(), capapi.Request{
		Input:   json.RawMessage(`{"host":"db-timeout.invalid","port":3306}`),
		Timeout: 30 * time.Millisecond,
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timeout err = %v, want DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("timeout took too long: %v", elapsed)
	}
	want := []QueryID{QueryVersion, QueryReadOnly, QueryReplicationConfig, QueryReplicaStatus}
	ids := callIDs(executor.recorded())
	if len(ids) != len(want) {
		t.Fatalf("timeout executed %v, want %v (no retry, no legacy fallback)", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("timeout call[%d] = %q, want %q", i, ids[i], want[i])
		}
	}

	// An executor returning DeadlineExceeded without context expiry stops too.
	direct := &scriptedExecutor{handler: func(_ context.Context, query Query, _ int) (ResultSet, error) {
		if query.ID == QueryReplicaStatus {
			return ResultSet{}, context.DeadlineExceeded
		}
		return ResultSet{}, nil
	}}
	if _, err := NewTopologyHandler(direct).Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"host":"db-timeout.invalid"}`)}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("direct deadline err = %v", err)
	}
	if len(direct.recorded()) != 4 {
		t.Fatalf("direct deadline calls = %v", callIDs(direct.recorded()))
	}
}

func TestMySQLTopologyCancelStopsWithoutRetryOrNewAccount(t *testing.T) {
	var cancel context.CancelFunc
	executor := &scriptedExecutor{handler: func(_ context.Context, _ Query, call int) (ResultSet, error) {
		if call == 1 {
			cancel()
			return ResultSet{}, context.Canceled
		}
		return ResultSet{}, nil
	}}
	ctx, cancelFunc := context.WithCancel(context.Background())
	cancel = cancelFunc
	defer cancelFunc()
	_, err := NewTopologyHandler(executor).Handle(ctx, capapi.Request{Input: json.RawMessage(`{"host":"db-cancel.invalid"}`)})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel err = %v, want context.Canceled", err)
	}
	if len(executor.recorded()) != 1 {
		t.Fatalf("cancel executed %v, want only the first query", callIDs(executor.recorded()))
	}

	preCanceled, cancelPre := context.WithCancel(context.Background())
	cancelPre()
	preExecutor := &scriptedExecutor{}
	if _, err := NewTopologyHandler(preExecutor).Handle(preCanceled, capapi.Request{Input: json.RawMessage(`{"host":"db-cancel.invalid"}`)}); !errors.Is(err, context.Canceled) {
		t.Fatalf("pre-canceled err = %v", err)
	}
	if len(preExecutor.recorded()) != 0 {
		t.Fatalf("pre-canceled handler executed %v", callIDs(preExecutor.recorded()))
	}
}

func TestMySQLTopologyCredentialBoundaryDoesNotLeakPassword(t *testing.T) {
	canary := "synthetic-canary-credential-7f3a"
	credentialInstance := defaultSyntheticInstance()
	credentialInstance.port = 3307
	snapshot := syntheticSnapshot(credentialInstance)
	executor := executorFromSnapshot(snapshot)
	var captured executionTarget
	handler := &TopologyHandler{factory: func(_ context.Context, target executionTarget) (QueryExecutor, error) {
		captured = target
		return executor, nil
	}}
	resolver := &syntheticCredentialResolver{
		id: "cred-synthetic-ref",
		material: capapi.CredentialMaterial{
			ID:     "cred-synthetic-ref",
			Fields: map[string]string{"username": "synthetic-readonly", "password": canary},
		},
	}
	result, err := handler.Handle(context.Background(), capapi.Request{
		Input:       json.RawMessage(`{"project_id":"p-synthetic","host":"db-cred","port":3307,"credential_id":"cred-synthetic-ref"}`),
		Credentials: resolver,
	})
	if err != nil {
		t.Fatalf("Handle credential mode: %v", err)
	}
	if resolver.calls != 1 {
		t.Fatalf("credential resolve calls = %d, want 1", resolver.calls)
	}
	if captured.host != "db-cred" || captured.port != 3307 || captured.user != "synthetic-readonly" || captured.password != canary {
		t.Fatalf("captured target mismatch (password compared internally only)")
	}
	encoded, _ := json.Marshal(result.Output)
	for _, marker := range []string{canary, "synthetic-readonly", "cred-synthetic-ref"} {
		if strings.Contains(string(encoded), marker) || strings.Contains(result.Summary, marker) {
			t.Fatalf("credential material %q leaked into output/summary", marker)
		}
	}
	output := result.Output.(TopologyOutput)
	if output.Objects[0].Identity != "db-cred:3307" || output.Objects[0].Dynamic.Role != RoleStandalone {
		t.Fatalf("credential mode output = %+v", output.Objects[0])
	}

	// A resolver error containing a secret must not be echoed.
	resolverErr := &syntheticCredentialResolver{err: errors.New("resolve failed password=" + canary)}
	failHandler := &TopologyHandler{factory: func(_ context.Context, _ executionTarget) (QueryExecutor, error) {
		t.Fatalf("factory must not be called when credential resolution fails")
		return nil, nil
	}}
	_, err = failHandler.Handle(context.Background(), capapi.Request{
		Input:       json.RawMessage(`{"host":"db-cred","port":3307,"credential_id":"cred-synthetic-ref"}`),
		Credentials: resolverErr,
	})
	if err == nil {
		t.Fatalf("expected credential resolution error")
	}
	assertNoCanary(t, "credential resolver error", err.Error(), canary)
}

func TestMySQLTopologyCLIArgsAndEnvironmentRedactPassword(t *testing.T) {
	canary := "synthetic-canary-cli-9c1d"
	target := executionTarget{host: "db-cli.invalid", port: 3306, user: "synthetic-readonly", password: canary}
	query, ok := LookupQuery(QueryVersion)
	if !ok {
		t.Fatalf("version template missing")
	}
	args := buildMySQLArgs(target, query)
	joined := strings.Join(args, " ")
	if strings.Contains(joined, canary) || strings.Contains(joined, "--password") {
		t.Fatalf("CLI args leaked password material: %v", args)
	}
	if !strings.Contains(joined, "--execute="+query.SQL) || !strings.Contains(joined, "--host=db-cli.invalid") {
		t.Fatalf("CLI args missing fixed template/target: %v", args)
	}
	env := withMySQLPassword([]string{"PATH=synthetic", "MYSQL_PWD=old-synthetic-secret"}, canary)
	found := 0
	for _, entry := range env {
		if strings.HasPrefix(entry, "MYSQL_PWD=") {
			found++
			if entry != "MYSQL_PWD="+canary {
				t.Fatalf("MYSQL_PWD not replaced correctly")
			}
		} else if strings.Contains(entry, canary) {
			t.Fatalf("password leaked outside MYSQL_PWD")
		}
	}
	if found != 1 {
		t.Fatalf("MYSQL_PWD entries = %d, want 1", found)
	}
	untouched := withMySQLPassword([]string{"PATH=synthetic"}, "")
	if len(untouched) != 1 || untouched[0] != "PATH=synthetic" {
		t.Fatalf("empty password altered environment: %v", untouched)
	}
}

func TestMySQLTopologyCLIBatchOutputParsing(t *testing.T) {
	result, err := parseBatchOutput("version\tport\n8.0.0-synthetic\t3306\n")
	if err != nil {
		t.Fatalf("parseBatchOutput: %v", err)
	}
	if len(result.Columns) != 2 || result.Columns[0] != "version" || len(result.Rows) != 1 || result.Rows[0][1] != "3306" {
		t.Fatalf("parsed batch result = %+v", result)
	}
	empty, err := parseBatchOutput("")
	if err != nil || len(empty.Rows) != 0 {
		t.Fatalf("empty batch output = %+v, err=%v", empty, err)
	}
	escaped, err := parseBatchOutput("Executed_Gtid_Set\tRelay_Log_File\n11111111-1111-1111-1111-111111111111:1-10\\n22222222-2222-2222-2222-222222222222:1-2\trelay-bin.000001\n")
	if err != nil {
		t.Fatalf("parse escaped batch output: %v", err)
	}
	if len(escaped.Rows) != 1 || escaped.Rows[0][0] != "11111111-1111-1111-1111-111111111111:1-10\n22222222-2222-2222-2222-222222222222:1-2" {
		t.Fatalf("escaped GTID row = %+v", escaped.Rows)
	}
	if _, err := parseBatchOutput("a\tb\n1\n"); err == nil {
		t.Fatalf("malformed row count was accepted")
	}
	oversized := "v\n" + strings.Repeat("1\n", maxObservationRows+1)
	if _, err := parseBatchOutput(oversized); err == nil {
		t.Fatalf("oversized batch output was accepted")
	}
}

func TestMySQLTopologyRegisterKeepsInventoryAndAddsTopology(t *testing.T) {
	registry := &captureRegistry{}
	deps := capapi.Deps{Storage: &fakeStore{}, Modules: dirResolver{dir: ".."}}
	if err := Register(deps, registry); err != nil {
		t.Fatalf("Register: %v", err)
	}
	for _, id := range []string{CapabilityInventory, CapabilityTopology} {
		if registry.handlers[id] == nil {
			t.Fatalf("capability %q is not registered", id)
		}
	}
	if len(registry.handlers) != 2 {
		t.Fatalf("registered %d handlers, want 2", len(registry.handlers))
	}
}
