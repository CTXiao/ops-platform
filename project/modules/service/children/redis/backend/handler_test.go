package backend

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

type fakeCapRegistry struct{ ids []string }

func (f *fakeCapRegistry) Register(id string, _ capapi.Handler) error {
	f.ids = append(f.ids, id)
	return nil
}

type fakeCredResolver struct {
	calls    int
	material capapi.CredentialMaterial
	err      error
}

func (f *fakeCredResolver) Resolve(context.Context, string) (capapi.CredentialMaterial, error) {
	f.calls++
	return f.material, f.err
}

type fakeRedisRunner struct {
	calls   []ExecRequest
	handler func(ExecRequest) ([]byte, error)
}

func (f *fakeRedisRunner) Execute(_ context.Context, request ExecRequest) ([]byte, error) {
	f.calls = append(f.calls, request)
	if f.handler == nil {
		return nil, ErrUnreachable
	}
	return f.handler(request)
}

const (
	fixtureMasterHost   = "node-a.fixture.invalid"
	fixtureReplica1Host = "node-b.fixture.invalid"
	fixtureReplica2Host = "node-c.fixture.invalid"
	fixtureObservedAt   = "2026-12-26T01:00:00Z"
)

func fixedRedisHandler(options ...Option) *Handler {
	base := []Option{WithNow(func() time.Time { return time.Date(2026, 12, 26, 1, 0, 0, 0, time.UTC) })}
	return NewHandler(append(base, options...)...)
}

func sentinelMasterWire(quorum string, includeQuorum bool) string {
	pairs := []string{
		"name", "mymaster", "ip", fixtureMasterHost, "port", "6379",
		"flags", "master", "role-reported", "master", "num-slaves", "2",
		"num-other-sentinels", "2",
	}
	if includeQuorum {
		pairs = append(pairs, "quorum", quorum)
	}
	return respKV(pairs...)
}

func sentinelReplicasWire(link2 string) string {
	return respArray(
		respKV("ip", fixtureReplica1Host, "port", "6379", "flags", "slave", "role-reported", "slave", "master_link_status", "up", "master_link_down_time", "0", "slave_repl_offset", "8123", "slave_priority", "100"),
		respKV("ip", fixtureReplica2Host, "port", "6379", "flags", "slave", "role-reported", "slave", "master_link_status", link2, "master_link_down_time", "5", "slave_repl_offset", "0", "slave_priority", "100"),
	)
}

func sentinelPeersWire(selfHost string) string {
	peers := []string{}
	for _, host := range []string{fixtureMasterHost, fixtureReplica1Host, fixtureReplica2Host} {
		if host == selfHost {
			continue
		}
		peers = append(peers, respKV("ip", host, "port", "26379", "flags", "sentinel", "runid", "synthetic-run-"+host))
	}
	return respArray(peers...)
}

func sentinelResponses(selfHost string, quorum string, includeQuorum bool, link2 string) map[string]string {
	return map[string]string{
		"PING":                        respSimple("PONG"),
		"ROLE":                        respArray(respBulk("sentinel"), respArray()),
		"SENTINEL master mymaster":    sentinelMasterWire(quorum, includeQuorum),
		"SENTINEL replicas mymaster":  sentinelReplicasWire(link2),
		"SENTINEL sentinels mymaster": sentinelPeersWire(selfHost),
		"SENTINEL get-master-addr-by-name mymaster": respArray(respBulk(fixtureMasterHost), respBulk("6379")),
	}
}

func cacheResponses(roleValue string) map[string]string {
	infoServer := respBulk("# Server\r\nredis_version:5.0.14\r\nredis_mode:standalone\r\ntcp_port:6379\r\n")
	keyspace := respBulk("# Keyspace\r\ndb0:keys=120,expires=7,avg_ttl=0\r\ndb2:keys=3,expires=0,avg_ttl=0\r\n")
	if roleValue == "master" {
		role := respArray(respBulk("master"), respInt(9000), respArray(
			respArray(respBulk(fixtureReplica1Host), respBulk("6379"), respBulk("8123")),
			respArray(respBulk(fixtureReplica2Host), respBulk("6379"), respBulk("0")),
		))
		replication := respBulk("# Replication\r\nrole:master\r\nconnected_slaves:2\r\nmaster_repl_offset:9000\r\nreplica_read_only:0\r\n")
		return map[string]string{
			"ROLE": role, "INFO server": infoServer, "INFO replication": replication, "INFO keyspace": keyspace,
		}
	}
	role := respArray(respBulk("slave"), respBulk(fixtureMasterHost), respBulk("6379"), respBulk("connected"), respInt(8123))
	replication := respBulk("# Replication\r\nrole:slave\r\nmaster_host:" + fixtureMasterHost + "\r\nmaster_port:6379\r\nmaster_link_status:up\r\nmaster_last_io_seconds_ago:0\r\nslave_read_only:1\r\nslave_repl_offset:8123\r\nslave_priority:100\r\nmaster_repl_offset:9000\r\n")
	return map[string]string{
		"ROLE": role, "INFO server": infoServer, "INFO replication": replication, "INFO keyspace": keyspace,
	}
}

func sentinelEndpointsFixture(quorum string, includeQuorum bool, link2 string) []EndpointInput {
	return []EndpointInput{
		{Target: fixtureMasterHost, SentinelPort: 26379, CachePort: 6379, SentinelResponses: sentinelResponses(fixtureMasterHost, quorum, includeQuorum, link2), CacheResponses: cacheResponses("master")},
		{Target: fixtureReplica1Host, SentinelPort: 26379, CachePort: 6379, SentinelResponses: sentinelResponses(fixtureReplica1Host, quorum, includeQuorum, link2), CacheResponses: cacheResponses("replica")},
		{Target: fixtureReplica2Host, SentinelPort: 26379, CachePort: 6379, SentinelResponses: sentinelResponses(fixtureReplica2Host, quorum, includeQuorum, link2), CacheResponses: cacheResponses("replica")},
	}
}

func standaloneMasterSnapshot() map[string]string {
	return map[string]string{
		"PING":             respSimple("PONG"),
		"ROLE":             respArray(respBulk("master"), respInt(9000), respArray(respArray(respBulk(fixtureReplica1Host), respBulk("6379"), respBulk("8123")))),
		"INFO server":      respBulk("# Server\r\nredis_version:5.0.14\r\nredis_mode:standalone\r\ntcp_port:6379\r\n"),
		"INFO replication": respBulk("# Replication\r\nrole:master\r\nconnected_slaves:1\r\nmaster_repl_offset:9000\r\nslave_read_only:0\r\n"),
		"INFO keyspace":    respBulk("# Keyspace\r\ndb0:keys=120,expires=7,avg_ttl=0\r\n"),
	}
}

func clusterResponses(state string, assigned, okSlots, pfail, fail, known, size int) map[string]string {
	info := fmt.Sprintf("cluster_state:%s\r\ncluster_slots_assigned:%d\r\ncluster_slots_ok:%d\r\ncluster_slots_pfail:%d\r\ncluster_slots_fail:%d\r\ncluster_known_nodes:%d\r\ncluster_size:%d\r\n", state, assigned, okSlots, pfail, fail, known, size)
	nodes := strings.Join([]string{
		"cluster-node-0001 node-c1.fixture.invalid:6379@16379 myself,master - 0 0 1 connected 0-5460",
		"cluster-node-0002 node-c2.fixture.invalid:6379@16379 master - 0 0 2 connected 5461-10922",
		"cluster-node-0003 node-c3.fixture.invalid:6379@16379 master - 0 0 3 connected 10923-16383",
		"cluster-node-0004 node-c4.fixture.invalid:6379@16379 slave cluster-node-0001 0 0 1 connected",
		"cluster-node-0005 node-c5.fixture.invalid:6379@16379 slave cluster-node-0002 0 0 2 connected",
		"cluster-node-0006 node-c6.fixture.invalid:6379@16379 slave cluster-node-0003 0 0 3 connected",
	}, "\n")
	return map[string]string{
		"INFO server":   respBulk("# Server\r\nredis_version:5.0.14\r\nredis_mode:cluster\r\ntcp_port:6379\r\n"),
		"CLUSTER INFO":  respBulk(info),
		"CLUSTER NODES": respBulk(nodes),
	}
}

func outputJSON(t *testing.T, result capapi.Result) string {
	t.Helper()
	encoded, err := json.Marshal(result.Output)
	if err != nil {
		t.Fatalf("marshal output: %v", err)
	}
	return string(encoded)
}

func objectsByType(output TopologyOutput, objectType string) []Object {
	var out []Object
	for _, object := range output.Objects {
		if object.Type == objectType {
			out = append(out, object)
		}
	}
	return out
}

func relationCount(output TopologyOutput, kind string) int {
	count := 0
	for _, relation := range output.Relations {
		if relation.Kind == kind {
			count++
		}
	}
	return count
}

func findObject(output TopologyOutput, id string) *Object {
	for index := range output.Objects {
		if output.Objects[index].ID == id {
			return &output.Objects[index]
		}
	}
	return nil
}

func TestRegisterRedisTopologyCapability(t *testing.T) {
	registry := &fakeCapRegistry{}
	if err := Register(capapi.Deps{}, registry); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if len(registry.ids) != 1 || registry.ids[0] != CapabilityTopology {
		t.Fatalf("registered = %v", registry.ids)
	}
}

func TestRedisSentinelSnapshotTopology(t *testing.T) {
	handler := fixedRedisHandler()
	input := map[string]any{
		"mode": "sentinel", "master_name": "mymaster", "observed_at": fixtureObservedAt,
		"endpoints": sentinelEndpointsFixture("2", true, "up"),
	}
	raw, _ := json.Marshal(input)
	result, err := handler.Handle(context.Background(), capapi.Request{ExecutionID: "exec-sentinel", Input: raw})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	output := result.Output.(TopologyOutput)
	if output.CapabilityStatus.Status != "ok" || output.CapabilityStatus.Reason != "" {
		t.Fatalf("capability = %+v", output.CapabilityStatus)
	}
	sentinels := objectsByType(output, "redis_sentinel")
	instances := objectsByType(output, "redis_instance")
	if len(sentinels) != 3 || len(instances) != 3 {
		t.Fatalf("sentinels=%d instances=%d", len(sentinels), len(instances))
	}
	masterRef := AddrRef(fixtureMasterHost, 6379)
	masterID := "redis-instance:" + masterRef
	master := findObject(output, masterID)
	if master == nil {
		t.Fatalf("master object %s missing", masterID)
	}
	if master.Labels["role"] != "master" || master.Labels["deployment_mode"] != "sentinel" || master.Labels["target_ref"] != masterRef {
		t.Fatalf("master labels = %+v", master.Labels)
	}
	if master.Attributes["quorum"] != 2 || master.Attributes["num_other_sentinels"] != 2 || master.Attributes["connected_slaves"] != 2 {
		t.Fatalf("master attributes = %+v", master.Attributes)
	}
	if master.Attributes["version"] != "5.0.14" {
		t.Fatalf("master version = %v", master.Attributes["version"])
	}
	keyspace, ok := master.Attributes["keyspace"].(KeyspaceView)
	if !ok || len(keyspace.Databases) != 2 || keyspace.Databases[0].Keys != 120 {
		t.Fatalf("keyspace = %#v", master.Attributes["keyspace"])
	}
	replica1 := findObject(output, "redis-instance:"+AddrRef(fixtureReplica1Host, 6379))
	replica2 := findObject(output, "redis-instance:"+AddrRef(fixtureReplica2Host, 6379))
	if replica1 == nil || replica2 == nil {
		t.Fatalf("replicas missing: %v %v", replica1, replica2)
	}
	if replica1.Labels["role"] != "replica" || replica1.Attributes["master_link_status"] != "up" || replica1.Attributes["replica_offset"] != int64(8123) {
		t.Fatalf("replica1 = %+v", replica1.Attributes)
	}
	if replica1.Attributes["read_only"] != true {
		t.Fatalf("replica1 read_only = %v", replica1.Attributes["read_only"])
	}
	for _, sentinel := range sentinels {
		if sentinel.Labels["role"] != "sentinel" || sentinel.Attributes["role"] != "sentinel" {
			t.Fatalf("sentinel role = %+v", sentinel)
		}
		if sentinel.Attributes["quorum"] != 2 {
			t.Fatalf("sentinel quorum = %+v", sentinel.Attributes)
		}
		if sentinel.Attributes["num_other_sentinels"] != 2 || sentinel.Attributes["other_sentinels"] != 2 {
			t.Fatalf("sentinel other count = %+v", sentinel.Attributes)
		}
		if refs, ok := sentinel.Attributes["other_sentinel_refs"].([]string); !ok || len(refs) != 2 {
			t.Fatalf("sentinel peer refs = %#v", sentinel.Attributes["other_sentinel_refs"])
		}
		if refs, ok := sentinel.Attributes["replica_refs"].([]string); !ok || len(refs) != 2 {
			t.Fatalf("sentinel replica refs = %#v", sentinel.Attributes["replica_refs"])
		}
		if sentinel.Attributes["master_ref"] != masterRef {
			t.Fatalf("sentinel master_ref = %v", sentinel.Attributes["master_ref"])
		}
	}
	if relationCount(output, "service_replication") != 2 || relationCount(output, "service_sentinel_monitor") != 3 || relationCount(output, "service_sentinel_observes") != 6 {
		t.Fatalf("relations = %+v", output.Relations)
	}
	if len(output.Evidence) == 0 {
		t.Fatalf("expected evidence")
	}
	rendered := outputJSON(t, result)
	for _, forbidden := range []string{fixtureMasterHost, fixtureReplica1Host, fixtureReplica2Host, "WRONGPASS", "PONG\r\n", "slave_read_only", "master_host"} {
		if strings.Contains(rendered, forbidden) {
			t.Fatalf("output leaked %q: %s", forbidden, rendered)
		}
	}
}

func TestRedisSentinelInjectedRunnerNoPassword(t *testing.T) {
	fixtureByHost := map[string]map[string]string{}
	for _, host := range []string{fixtureMasterHost, fixtureReplica1Host, fixtureReplica2Host} {
		fixtureByHost[host] = sentinelResponses(host, "2", true, "up")
	}
	runner := &fakeRedisRunner{handler: func(request ExecRequest) ([]byte, error) {
		if err := ValidateReadCommand(request.Command); err != nil {
			t.Fatalf("runner received non-whitelisted command %q: %v", request.Command.String(), err)
		}
		if request.Auth != nil {
			t.Fatalf("no credential should be injected for passwordless sentinel: %+v", request.Auth)
		}
		host, port, err := net.SplitHostPort(request.Target)
		if err != nil {
			return nil, ErrUnreachable
		}
		var responses map[string]string
		switch port {
		case "26379":
			responses = normalizeResponses(fixtureByHost[host])
		case "6379":
			if host == fixtureMasterHost {
				responses = normalizeResponses(cacheResponses("master"))
			} else {
				responses = normalizeResponses(cacheResponses("replica"))
			}
		}
		payload, ok := responses[request.Command.Key()]
		if !ok {
			return []byte(respError("ERR synthetic missing")), nil
		}
		return []byte(payload), nil
	}}
	handler := fixedRedisHandler(WithRunner(runner))
	input := map[string]any{
		"mode": "sentinel", "master_name": "mymaster",
		"endpoints": []EndpointInput{
			{Target: fixtureMasterHost, SentinelPort: 26379, CachePort: 6379},
			{Target: fixtureReplica1Host, SentinelPort: 26379, CachePort: 6379},
			{Target: fixtureReplica2Host, SentinelPort: 26379, CachePort: 6379},
		},
	}
	raw, _ := json.Marshal(input)
	result, err := handler.Handle(context.Background(), capapi.Request{ExecutionID: "exec-runner", Input: raw})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	output := result.Output.(TopologyOutput)
	if output.CapabilityStatus.Status != "ok" {
		t.Fatalf("capability = %+v", output.CapabilityStatus)
	}
	if len(objectsByType(output, "redis_sentinel")) != 3 || len(objectsByType(output, "redis_instance")) != 3 {
		t.Fatalf("objects = %d", len(output.Objects))
	}
	if len(runner.calls) == 0 || len(runner.calls) > 60 {
		t.Fatalf("runner calls = %d", len(runner.calls))
	}
	for _, call := range runner.calls {
		if call.Auth != nil {
			t.Fatalf("unexpected auth material on call %q", call.Command.String())
		}
		if err := ValidateReadCommand(call.Command); err != nil {
			t.Fatalf("non-whitelisted call %q", call.Command.String())
		}
	}
}

func TestRedisSentinelDegradesOnMissingField(t *testing.T) {
	handler := fixedRedisHandler()
	input := map[string]any{
		"mode": "sentinel", "master_name": "mymaster",
		"endpoints": []EndpointInput{{
			Target: fixtureMasterHost, SentinelPort: 26379, CachePort: 6379,
			SentinelResponses: sentinelResponses(fixtureMasterHost, "", false, "down"),
		}},
	}
	raw, _ := json.Marshal(input)
	result, err := handler.Handle(context.Background(), capapi.Request{Input: raw})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	output := result.Output.(TopologyOutput)
	if output.CapabilityStatus.Status != "degraded" || output.CapabilityStatus.Reason != "missing_field" {
		t.Fatalf("capability = %+v", output.CapabilityStatus)
	}
	master := findObject(output, "redis-instance:"+AddrRef(fixtureMasterHost, 6379))
	if master == nil {
		t.Fatalf("master missing")
	}
	if _, present := master.Attributes["quorum"]; present {
		t.Fatalf("missing quorum must not be zero-filled: %+v", master.Attributes)
	}
	replica2 := findObject(output, "redis-instance:"+AddrRef(fixtureReplica2Host, 6379))
	if replica2 == nil || replica2.Attributes["master_link_status"] != "down" {
		t.Fatalf("replica2 = %+v", replica2)
	}
}

func TestRedisUnknownModeAndMissingResponseDegrade(t *testing.T) {
	runner := &fakeRedisRunner{}
	handler := fixedRedisHandler(WithRunner(runner))
	result, err := handler.Handle(context.Background(), capapi.Request{Input: json.RawMessage("{\"mode\":\"proxy\"}")})
	if err != nil {
		t.Fatalf("unknown mode Handle: %v", err)
	}
	output := result.Output.(TopologyOutput)
	if output.CapabilityStatus.Status != "unavailable" || output.CapabilityStatus.Reason != "unsupported_mode" {
		t.Fatalf("unknown mode capability = %+v", output.CapabilityStatus)
	}
	if len(output.Objects) != 0 || len(runner.calls) != 0 {
		t.Fatalf("unknown mode must not execute commands: objects=%d calls=%d", len(output.Objects), len(runner.calls))
	}
	result, err = handler.Handle(context.Background(), capapi.Request{Input: json.RawMessage("{\"mode\":\"standalone\",\"target\":\"standalone.fixture.invalid:6379\"}")})
	if err != nil {
		t.Fatalf("missing response Handle: %v", err)
	}
	output = result.Output.(TopologyOutput)
	if len(runner.calls) != 1 {
		t.Fatalf("handler must use the injected runner when no snapshot is present: calls=%d", len(runner.calls))
	}
	if output.CapabilityStatus.Status != "unavailable" || output.CapabilityStatus.Reason != "unreachable" {
		t.Fatalf("unreachable runner must degrade explicitly: %+v", output.CapabilityStatus)
	}

	snapshot := standaloneMasterSnapshot()
	delete(snapshot, "INFO keyspace")
	raw, _ := json.Marshal(map[string]any{"mode": "standalone", "target": "standalone.fixture.invalid:6379", "responses": snapshot})
	handler = fixedRedisHandler()
	result, err = handler.Handle(context.Background(), capapi.Request{Input: raw})
	if err != nil {
		t.Fatalf("missing snapshot key Handle: %v", err)
	}
	output = result.Output.(TopologyOutput)
	if output.CapabilityStatus.Status != "degraded" || output.CapabilityStatus.Reason != "missing_response" {
		t.Fatalf("missing snapshot capability = %+v", output.CapabilityStatus)
	}
	instance := findObject(output, "redis-instance:"+AddrRef("standalone.fixture.invalid", 6379))
	if instance == nil {
		t.Fatalf("standalone instance missing")
	}
	if _, present := instance.Attributes["keyspace"]; present {
		t.Fatalf("missing keyspace must not be faked: %+v", instance.Attributes)
	}
}

func TestRedisStandaloneSnapshotAndExecutor(t *testing.T) {
	raw, _ := json.Marshal(map[string]any{"mode": "standalone", "target": "standalone.fixture.invalid:6379", "responses": standaloneMasterSnapshot()})
	result, err := fixedRedisHandler().Handle(context.Background(), capapi.Request{Input: raw})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	output := result.Output.(TopologyOutput)
	if output.CapabilityStatus.Status != "ok" {
		t.Fatalf("capability = %+v", output.CapabilityStatus)
	}
	master := findObject(output, "redis-instance:"+AddrRef("standalone.fixture.invalid", 6379))
	if master == nil || master.Labels["role"] != "master" || master.Labels["deployment_mode"] != "standalone" {
		t.Fatalf("master = %+v", master)
	}
	if master.Attributes["version"] != "5.0.14" || master.Attributes["connected_slaves"] != 1 || master.Attributes["master_repl_offset"] != int64(9000) {
		t.Fatalf("master attrs = %+v", master.Attributes)
	}
	if relationCount(output, "service_replication") != 1 {
		t.Fatalf("relations = %+v", output.Relations)
	}

	runner := &fakeRedisRunner{handler: func(request ExecRequest) ([]byte, error) {
		switch request.Command.Key() {
		case "ping":
			return []byte("+PONG\r\n"), nil
		case "role":
			return []byte(respArray(respBulk("master"), respInt(9000), respArray())), nil
		case "info server":
			return []byte(respBulk("# Server\r\nredis_version:5.0.14\r\nredis_mode:standalone\r\ntcp_port:6379\r\n")), nil
		case "info replication":
			return []byte(respBulk("# Replication\r\nrole:master\r\nconnected_slaves:0\r\nmaster_repl_offset:9000\r\n")), nil
		case "info keyspace":
			return []byte(respBulk("# Keyspace\r\ndb0:keys=1,expires=0,avg_ttl=0\r\n")), nil
		default:
			return nil, ErrUnsupported
		}
	}}
	resolver := &fakeCredResolver{material: capapi.CredentialMaterial{Fields: map[string]string{"username": "synthetic-user", "password": "synthetic-exec-password"}}}
	handler := fixedRedisHandler(WithRunner(runner))
	raw, _ = json.Marshal(map[string]any{
		"mode": "standalone", "target": "redis-exec.fixture.invalid:6379", "credential_id": "cred-synthetic",
	})
	result, err = handler.Handle(context.Background(), capapi.Request{Input: raw, Credentials: resolver})
	if err != nil {
		t.Fatalf("executor Handle: %v", err)
	}
	output = result.Output.(TopologyOutput)
	if output.CapabilityStatus.Status != "ok" {
		t.Fatalf("executor capability = %+v", output.CapabilityStatus)
	}
	if resolver.calls != 1 || len(runner.calls) != 5 {
		t.Fatalf("resolver calls=%d runner calls=%d", resolver.calls, len(runner.calls))
	}
	for _, call := range runner.calls {
		if err := ValidateReadCommand(call.Command); err != nil {
			t.Fatalf("non-whitelisted runner command %q", call.Command.String())
		}
		if call.Auth == nil || call.Auth.Password != "synthetic-exec-password" {
			t.Fatalf("credential must be supplied only at the execution boundary")
		}
	}
	rendered := outputJSON(t, result)
	if strings.Contains(rendered, "synthetic-exec-password") || strings.Contains(rendered, "synthetic-user") || strings.Contains(result.Summary, "synthetic-exec-password") {
		t.Fatalf("output leaked credential material: %s", rendered)
	}
}

func TestRedisAuthFailureStopsWithoutRetryOrLeak(t *testing.T) {
	const wrongPassword = "synthetic-WRONG-password-value"
	runner := &fakeRedisRunner{handler: func(ExecRequest) ([]byte, error) { return nil, ErrAuthFailed }}
	resolver := &fakeCredResolver{material: capapi.CredentialMaterial{Fields: map[string]string{"username": "synthetic-user", "password": wrongPassword}}}
	handler := fixedRedisHandler(WithRunner(runner))
	raw, _ := json.Marshal(map[string]any{
		"mode": "standalone", "target": "redis-auth.fixture.invalid:6379", "credential_id": "cred-synthetic",
	})
	result, err := handler.Handle(context.Background(), capapi.Request{Input: raw, Credentials: resolver})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	output := result.Output.(TopologyOutput)
	if output.CapabilityStatus.Status != "unavailable" || output.CapabilityStatus.Reason != "auth_failed" {
		t.Fatalf("capability = %+v", output.CapabilityStatus)
	}
	if len(runner.calls) != 1 || resolver.calls != 1 {
		t.Fatalf("auth failure must stop immediately: runner=%d resolver=%d", len(runner.calls), resolver.calls)
	}
	rendered := outputJSON(t, result)
	if strings.Contains(rendered, wrongPassword) || strings.Contains(result.Summary, wrongPassword) || strings.Contains(rendered, "WRONGPASS") || strings.Contains(rendered, "-ERR") {
		t.Fatalf("auth failure leaked secret or raw reply: %s", rendered)
	}

	runner = &fakeRedisRunner{handler: func(ExecRequest) ([]byte, error) { return nil, ErrAuthRequired }}
	handler = fixedRedisHandler(WithRunner(runner))
	result, err = handler.Handle(context.Background(), capapi.Request{Input: raw, Credentials: resolver})
	if err != nil {
		t.Fatalf("auth required Handle: %v", err)
	}
	output = result.Output.(TopologyOutput)
	if output.CapabilityStatus.Status != "unavailable" || output.CapabilityStatus.Reason != "auth_required" || len(runner.calls) != 1 {
		t.Fatalf("auth required = %+v calls=%d", output.CapabilityStatus, len(runner.calls))
	}

	// A raw RESP error snapshot is classified identically and raw text is dropped.
	rawSnapshot, _ := json.Marshal(map[string]any{
		"mode": "standalone", "target": "redis-auth.fixture.invalid:6379",
		"responses": map[string]string{"PING": "-WRONGPASS invalid username-password pair or user is disabled. " + wrongPassword + "\r\n"},
	})
	result, err = fixedRedisHandler().Handle(context.Background(), capapi.Request{Input: rawSnapshot})
	if err != nil {
		t.Fatalf("snapshot auth Handle: %v", err)
	}
	output = result.Output.(TopologyOutput)
	if output.CapabilityStatus.Status != "unavailable" || output.CapabilityStatus.Reason != "auth_failed" {
		t.Fatalf("snapshot auth = %+v", output.CapabilityStatus)
	}
	rendered = outputJSON(t, result)
	if strings.Contains(rendered, wrongPassword) || strings.Contains(rendered, "WRONGPASS") || strings.Contains(rendered, "disabled") {
		t.Fatalf("snapshot auth leaked raw reply: %s", rendered)
	}

	// Missing resolver is an explicit degradation and never falls into network access.
	runner = &fakeRedisRunner{}
	handler = fixedRedisHandler(WithRunner(runner))
	result, err = handler.Handle(context.Background(), capapi.Request{Input: raw})
	if err != nil {
		t.Fatalf("missing resolver Handle: %v", err)
	}
	output = result.Output.(TopologyOutput)
	if output.CapabilityStatus.Status != "unavailable" || output.CapabilityStatus.Reason != "credential_unavailable" || len(runner.calls) != 0 {
		t.Fatalf("credential unavailable = %+v calls=%d", output.CapabilityStatus, len(runner.calls))
	}
}

func TestRedisClusterSixNodeFixtureAndAbnormalSlots(t *testing.T) {
	handler := fixedRedisHandler()
	raw, _ := json.Marshal(map[string]any{
		"mode": "cluster", "target": "cluster-seed.fixture.invalid:6379",
		"responses": clusterResponses("ok", 16384, 16384, 0, 0, 6, 3),
	})
	result, err := handler.Handle(context.Background(), capapi.Request{Input: raw})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	output := result.Output.(TopologyOutput)
	if output.CapabilityStatus.Status != "ok" {
		t.Fatalf("capability = %+v", output.CapabilityStatus)
	}
	clusters := objectsByType(output, "redis_cluster")
	instances := objectsByType(output, "redis_instance")
	shards := objectsByType(output, "redis_shard")
	if len(clusters) != 1 || len(instances) != 6 || len(shards) != 3 {
		t.Fatalf("clusters=%d instances=%d shards=%d", len(clusters), len(instances), len(shards))
	}
	masters, replicas := 0, 0
	for _, instance := range instances {
		switch instance.Labels["role"] {
		case "master":
			masters++
			if slotCount, ok := instance.Attributes["slot_count"].(int64); !ok || slotCount <= 0 || instance.Labels["deployment_mode"] != "cluster" {
				t.Fatalf("master instance = %+v", instance)
			}
		case "replica":
			replicas++
			if instance.Attributes["master_ref"] == "" || instance.Labels["deployment_mode"] != "cluster" {
				t.Fatalf("replica instance = %+v", instance)
			}
		default:
			t.Fatalf("unexpected role: %+v", instance.Labels)
		}
	}
	if masters != 3 || replicas != 3 {
		t.Fatalf("masters=%d replicas=%d", masters, replicas)
	}
	if len(clusters) != 1 || clusters[0].Attributes["cluster_state"] != "ok" || clusters[0].Attributes["cluster_size"] != int64(3) || clusters[0].Attributes["known_nodes"] != int64(6) {
		t.Fatalf("cluster attrs = %+v", clusters[0].Attributes)
	}
	slots, ok := clusters[0].Attributes["slots"].(map[string]any)
	if !ok || slots["complete"] != true || slots["assigned"] != int64(16384) || slots["ok"] != int64(16384) || slots["fail"] != int64(0) {
		t.Fatalf("cluster slots = %#v", clusters[0].Attributes["slots"])
	}
	if relationCount(output, "service_cluster_member") != 6 || relationCount(output, "service_cluster_shard") != 3 || relationCount(output, "service_shard_master") != 3 || relationCount(output, "service_replication") != 3 || relationCount(output, "service_shard_replica") != 3 {
		t.Fatalf("relations = %+v", output.Relations)
	}
	rendered := outputJSON(t, result)
	for _, forbidden := range []string{"cluster-node-0001", "node-c1.fixture.invalid", "node-c4.fixture.invalid"} {
		if strings.Contains(rendered, forbidden) {
			t.Fatalf("cluster output leaked raw identity %q: %s", forbidden, rendered)
		}
	}

	raw, _ = json.Marshal(map[string]any{
		"mode": "cluster", "target": "cluster-seed.fixture.invalid:6379",
		"responses": clusterResponses("fail", 16380, 16370, 5, 5, 6, 3),
	})
	result, err = fixedRedisHandler().Handle(context.Background(), capapi.Request{Input: raw})
	if err != nil {
		t.Fatalf("abnormal Handle: %v", err)
	}
	output = result.Output.(TopologyOutput)
	if output.CapabilityStatus.Status != "degraded" {
		t.Fatalf("abnormal capability = %+v", output.CapabilityStatus)
	}
	reasons := strings.Join(output.CapabilityStatus.Reasons, ",")
	for _, want := range []string{"cluster_state_fail", "slots_partial", "slots_fail", "slots_pfail", "slots_not_ok"} {
		if !strings.Contains(reasons, want) {
			t.Fatalf("missing degradation %q in %q", want, reasons)
		}
	}
	clusters = objectsByType(output, "redis_cluster")
	if clusters[0].Attributes["cluster_state"] != "fail" {
		t.Fatalf("abnormal cluster attrs = %+v", clusters[0].Attributes)
	}
	slots, _ = clusters[0].Attributes["slots"].(map[string]any)
	if slots["complete"] != false || slots["assigned"] != int64(16380) || slots["pfail"] != int64(5) || slots["fail"] != int64(5) {
		t.Fatalf("abnormal slots = %#v", slots)
	}
}

func TestRedisTCPRunnerSyntheticServerAndReadOnlyGuard(t *testing.T) {
	// The guard must reject a write command before any dial is attempted.
	runner := &TCPRunner{Timeout: 2 * time.Second, MaxReplyBytes: 1 << 16}
	if _, err := runner.Execute(context.Background(), ExecRequest{
		Target: "should-not-dial.fixture.invalid:6379", Command: Command{Name: "SET", Args: []string{"k", "v"}},
	}); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("TCPRunner write command err = %v", err)
	}

	const password = "synthetic-tcp-password"
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer listener.Close()
	serverDone := make(chan error, 1)
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			serverDone <- acceptErr
			return
		}
		defer conn.Close()
		reader := bufio.NewReader(conn)
		readCommand := func() ([]string, error) {
			line, err := reader.ReadString('\n')
			if err != nil {
				return nil, err
			}
			if !strings.HasPrefix(line, "*") {
				return nil, fmt.Errorf("bad array")
			}
			count := 0
			if _, err := fmt.Sscanf(line, "*%d\r\n", &count); err != nil {
				return nil, err
			}
			args := make([]string, 0, count)
			for index := 0; index < count; index++ {
				header, err := reader.ReadString('\n')
				if err != nil {
					return nil, err
				}
				length := 0
				if _, err := fmt.Sscanf(header, "$%d\r\n", &length); err != nil {
					return nil, err
				}
				payload := make([]byte, length+2)
				if _, err := io.ReadFull(reader, payload); err != nil {
					return nil, err
				}
				args = append(args, string(payload[:length]))
			}
			return args, nil
		}
		authArgs, err := readCommand()
		if err != nil || len(authArgs) != 3 || authArgs[0] != "AUTH" || authArgs[2] != password {
			serverDone <- fmt.Errorf("unexpected auth command")
			return
		}
		if _, err := conn.Write([]byte("+OK\r\n")); err != nil {
			serverDone <- err
			return
		}
		pingArgs, err := readCommand()
		if err != nil || len(pingArgs) != 1 || pingArgs[0] != "PING" {
			serverDone <- fmt.Errorf("unexpected read command")
			return
		}
		if _, err := conn.Write([]byte("+PONG\r\n")); err != nil {
			serverDone <- err
			return
		}
		serverDone <- nil
	}()
	frame, err := runner.Execute(context.Background(), ExecRequest{
		Target: listener.Addr().String(), Command: pingCommand(), Auth: &Auth{Username: "synthetic-user", Password: password},
	})
	if err != nil {
		t.Fatalf("TCPRunner Execute: %v", err)
	}
	if strings.TrimSpace(string(frame)) != "+PONG" {
		t.Fatalf("frame = %q", frame)
	}
	if serverErr := <-serverDone; serverErr != nil {
		t.Fatalf("synthetic server: %v", serverErr)
	}

	listener2, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen2: %v", err)
	}
	defer listener2.Close()
	go func() {
		conn, acceptErr := listener2.Accept()
		if acceptErr != nil {
			return
		}
		defer conn.Close()
		reader := bufio.NewReader(conn)
		line, _ := reader.ReadString('\n')
		count := 0
		_, _ = fmt.Sscanf(line, "*%d\r\n", &count)
		for index := 0; index < count; index++ {
			header, _ := reader.ReadString('\n')
			length := 0
			_, _ = fmt.Sscanf(header, "$%d\r\n", &length)
			payload := make([]byte, length+2)
			_, _ = io.ReadFull(reader, payload)
		}
		_, _ = conn.Write([]byte("-WRONGPASS invalid username-password pair " + password + "\r\n"))
	}()
	_, err = runner.Execute(context.Background(), ExecRequest{
		Target: listener2.Addr().String(), Command: pingCommand(), Auth: &Auth{Password: password},
	})
	if !errors.Is(err, ErrAuthFailed) {
		t.Fatalf("wrong password err = %v", err)
	}
	if strings.Contains(err.Error(), password) || strings.Contains(err.Error(), "WRONGPASS") {
		t.Fatalf("runner error leaked raw reply: %v", err)
	}
}
