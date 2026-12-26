package backend

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	capapi "ops-platform/platform/core/api/capabilities"
)

func containsReason(reasons []string, want string) bool {
	for _, reason := range reasons {
		if reason == want {
			return true
		}
	}
	return false
}

func TestParseReplicationInfoMasterEndpointStrict(t *testing.T) {
	const host = "master-strict.fixture.invalid"
	makeInfo := func(portLine string) InfoData {
		text := "# Replication\r\nrole:slave\r\nmaster_host:" + host + "\r\n" + portLine +
			"master_link_status:up\r\nslave_read_only:1\r\nslave_repl_offset:8123\r\n"
		return ParseInfo(text)
	}
	valid := ParseReplicationInfo(makeInfo("master_port:6379\r\n"))
	wantRef := AddrRef(host, 6379)
	if valid.Role != "replica" || valid.MasterRef == nil || *valid.MasterRef != wantRef {
		t.Fatalf("valid master endpoint = %+v", valid)
	}
	if valid.MasterEndpointUnresolved || len(valid.Missing) != 0 {
		t.Fatalf("valid endpoint must not degrade: %+v", valid)
	}

	invalidCases := []struct {
		name     string
		portLine string
	}{
		{"missing", ""},
		{"empty", "master_port:\r\n"},
		{"non_numeric", "master_port:six\r\n"},
		{"zero", "master_port:0\r\n"},
		{"negative", "master_port:-1\r\n"},
		{"overflow", "master_port:65536\r\n"},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			view := ParseReplicationInfo(makeInfo(tc.portLine))
			if view.Role != "replica" || view.MasterHostObserved != true || view.MasterEndpointUnresolved != true {
				t.Fatalf("view flags = %+v", view)
			}
			if view.MasterRef != nil {
				t.Fatalf("invalid master_port must not produce MasterRef: %q", *view.MasterRef)
			}
			if !containsReason(view.Missing, "master_port") {
				t.Fatalf("missing fields = %v", view.Missing)
			}
			if rendered := fmt.Sprintf("%+v", view); strings.Contains(rendered, host) {
				t.Fatalf("raw master host leaked into view: %s", rendered)
			}
		})
	}

	missingHost := ParseReplicationInfo(ParseInfo("# Replication\r\nrole:slave\r\nmaster_port:6379\r\nmaster_link_status:up\r\n"))
	if missingHost.MasterRef != nil || missingHost.MasterHostObserved || !containsReason(missingHost.Missing, "master_host") {
		t.Fatalf("missing master_host = %+v", missingHost)
	}
}

func standaloneReplicaSnapshotForPort(portLine string) map[string]string {
	infoServer := respBulk("# Server\r\nredis_version:5.0.14\r\nredis_mode:standalone\r\ntcp_port:6379\r\n")
	role := respArray(respBulk("slave"), respBulk(fixtureMasterHost), respBulk("6379"), respBulk("connected"), respInt(8123))
	replication := respBulk("# Replication\r\nrole:slave\r\nmaster_host:" + fixtureMasterHost + "\r\n" + portLine +
		"master_link_status:up\r\nmaster_last_io_seconds_ago:0\r\nslave_read_only:1\r\nslave_repl_offset:8123\r\nslave_priority:100\r\nmaster_repl_offset:9000\r\n")
	keyspace := respBulk("# Keyspace\r\ndb0:keys=120,expires=7,avg_ttl=0\r\n")
	return map[string]string{
		"PING":             respSimple("PONG"),
		"ROLE":             role,
		"INFO server":      infoServer,
		"INFO replication": replication,
		"INFO keyspace":    keyspace,
	}
}

func TestRedisReplicationInvalidMasterPortNoGuessedEdge(t *testing.T) {
	invalidCases := []struct {
		name     string
		portLine string
	}{
		{"missing", ""},
		{"non_numeric", "master_port:not-a-port\r\n"},
		{"out_of_range", "master_port:70000\r\n"},
		{"zero", "master_port:0\r\n"},
	}
	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			target := "replica-strict.fixture.invalid:6379"
			snapshot := standaloneReplicaSnapshotForPort(tc.portLine)
			raw, _ := json.Marshal(map[string]any{"mode": "standalone", "target": target, "responses": snapshot})
			result, err := fixedRedisHandler().Handle(context.Background(), capapi.Request{Input: raw})
			if err != nil {
				t.Fatalf("Handle: %v", err)
			}
			output := result.Output.(TopologyOutput)
			if output.CapabilityStatus.Status != "degraded" || output.CapabilityStatus.Reason != "missing_field" || !containsReason(output.CapabilityStatus.Reasons, "missing_field") {
				t.Fatalf("capability = %+v", output.CapabilityStatus)
			}
			replicaID := "redis-instance:" + AddrRef("replica-strict.fixture.invalid", 6379)
			if len(output.Objects) != 1 {
				t.Fatalf("objects = %+v", output.Objects)
			}
			replica := findObject(output, replicaID)
			if replica == nil || replica.Labels["role"] != "replica" {
				t.Fatalf("replica object = %+v", replica)
			}
			if _, present := replica.Attributes["master_ref"]; present {
				t.Fatalf("invalid master_port must not set master_ref: %+v", replica.Attributes)
			}
			if replica.Attributes["master_endpoint"] != "unknown" {
				t.Fatalf("unresolved master endpoint must be explicit: %+v", replica.Attributes)
			}
			if replica.Attributes["master_link_status"] != "up" {
				t.Fatalf("observed link status lost: %+v", replica.Attributes)
			}
			if relationCount(output, "service_replication") != 0 || len(output.Relations) != 0 {
				t.Fatalf("guessed replication edge generated: %+v", output.Relations)
			}
			guessedRef := AddrRef(fixtureMasterHost, 6379)
			rendered := outputJSON(t, result)
			if strings.Contains(rendered, guessedRef) || strings.Contains(rendered, fixtureMasterHost) {
				t.Fatalf("output leaked guessed master reference or raw host: %s", rendered)
			}
			foundMissing := false
			for _, evidence := range output.Evidence {
				if evidence.Command != "INFO replication" {
					continue
				}
				if evidence.Fields["master_endpoint"] != "unknown" {
					t.Fatalf("evidence must mark unresolved endpoint: %+v", evidence.Fields)
				}
				if fields, ok := evidence.Fields["missing_fields"].([]string); ok && containsReason(fields, "master_port") {
					foundMissing = true
				}
			}
			if !foundMissing {
				t.Fatalf("evidence missing missing_fields master_port: %+v", output.Evidence)
			}
		})
	}

	// Positive control: an explicit valid port still yields a definite master_ref.
	target := "replica-strict.fixture.invalid:6379"
	raw, _ := json.Marshal(map[string]any{"mode": "standalone", "target": target, "responses": standaloneReplicaSnapshotForPort("master_port:6379\r\n")})
	result, err := fixedRedisHandler().Handle(context.Background(), capapi.Request{Input: raw})
	if err != nil {
		t.Fatalf("positive Handle: %v", err)
	}
	output := result.Output.(TopologyOutput)
	if output.CapabilityStatus.Status != "ok" || output.CapabilityStatus.Reason != "" {
		t.Fatalf("positive capability = %+v", output.CapabilityStatus)
	}
	replica := findObject(output, "redis-instance:"+AddrRef("replica-strict.fixture.invalid", 6379))
	wantRef := AddrRef(fixtureMasterHost, 6379)
	if replica == nil || replica.Attributes["master_ref"] != wantRef {
		t.Fatalf("positive master_ref = %+v", replica)
	}
}

func sentinelMasterWireForCache(numSlaves, numOther, quorum string) string {
	return respKV(
		"name", "mymaster", "ip", fixtureMasterHost, "port", "6379",
		"flags", "master", "role-reported", "master", "num-slaves", numSlaves,
		"num-other-sentinels", numOther, "quorum", quorum,
	)
}

func sentinelResponsesForEmptyReplicaList() map[string]string {
	return map[string]string{
		"PING":                        respSimple("PONG"),
		"ROLE":                        respArray(respBulk("sentinel"), respArray()),
		"SENTINEL master mymaster":    sentinelMasterWireForCache("0", "0", "2"),
		"SENTINEL replicas mymaster":  respArray(),
		"SENTINEL sentinels mymaster": respArray(),
		"SENTINEL get-master-addr-by-name mymaster": respArray(respBulk(fixtureMasterHost), respBulk("6379")),
	}
}

func cacheReplicaResponsesForPort(portLine string) map[string]string {
	role := respArray(respBulk("slave"), respBulk(fixtureMasterHost), respBulk("6379"), respBulk("connected"), respInt(8123))
	replication := respBulk("# Replication\r\nrole:slave\r\nmaster_host:" + fixtureMasterHost + "\r\n" + portLine +
		"master_link_status:up\r\nmaster_last_io_seconds_ago:0\r\nslave_read_only:1\r\nslave_repl_offset:8123\r\nslave_priority:100\r\nmaster_repl_offset:9000\r\n")
	return map[string]string{
		"ROLE":             role,
		"INFO server":      respBulk("# Server\r\nredis_version:5.0.14\r\nredis_mode:standalone\r\ntcp_port:6379\r\n"),
		"INFO replication": replication,
		"INFO keyspace":    respBulk("# Keyspace\r\ndb0:keys=3,expires=0,avg_ttl=0\r\n"),
	}
}

func TestRedisSentinelCacheInvalidMasterPortNoGuessedReplicationEdge(t *testing.T) {
	run := func(portLine string) (capapi.Result, TopologyOutput) {
		input := map[string]any{
			"mode": "sentinel", "master_name": "mymaster",
			"endpoints": []EndpointInput{{
				Target: fixtureReplica1Host, SentinelPort: 26379, CachePort: 6379,
				SentinelResponses: sentinelResponsesForEmptyReplicaList(),
				CacheResponses:    cacheReplicaResponsesForPort(portLine),
			}},
		}
		raw, _ := json.Marshal(input)
		result, err := fixedRedisHandler().Handle(context.Background(), capapi.Request{Input: raw})
		if err != nil {
			t.Fatalf("Handle: %v", err)
		}
		return result, result.Output.(TopologyOutput)
	}
	replicaID := "redis-instance:" + AddrRef(fixtureReplica1Host, 6379)

	for _, tc := range []struct {
		name     string
		portLine string
	}{
		{"missing", ""},
		{"non_numeric", "master_port:not-a-port\r\n"},
		{"out_of_range", "master_port:99999\r\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, output := run(tc.portLine)
			if output.CapabilityStatus.Status != "degraded" || !containsReason(output.CapabilityStatus.Reasons, "missing_field") {
				t.Fatalf("sentinel cache capability = %+v", output.CapabilityStatus)
			}
			replica := findObject(output, replicaID)
			if replica == nil {
				t.Fatalf("replica object missing: %+v", output.Objects)
			}
			if _, present := replica.Attributes["master_ref"]; present {
				t.Fatalf("sentinel cache must not set guessed master_ref: %+v", replica.Attributes)
			}
			if replica.Attributes["master_endpoint"] != "unknown" {
				t.Fatalf("sentinel cache unresolved endpoint = %+v", replica.Attributes)
			}
			if relationCount(output, "service_replication") != 0 {
				t.Fatalf("sentinel cache generated guessed replication edge: %+v", output.Relations)
			}
			rendered := outputJSON(t, result)
			if strings.Contains(rendered, fixtureMasterHost) {
				t.Fatalf("sentinel output leaked raw host: %s", rendered)
			}
		})
	}

	// Positive control: explicit valid port creates the definite edge to the observed master.
	result, output := run("master_port:6379\r\n")
	if output.CapabilityStatus.Status != "ok" {
		t.Fatalf("positive sentinel cache capability = %+v", output.CapabilityStatus)
	}
	replica := findObject(output, replicaID)
	wantRef := AddrRef(fixtureMasterHost, 6379)
	if replica == nil || replica.Attributes["master_ref"] != wantRef {
		t.Fatalf("positive sentinel cache replica = %+v", replica)
	}
	if relationCount(output, "service_replication") != 1 {
		t.Fatalf("positive sentinel cache relations = %+v", output.Relations)
	}
	masterID := "redis-instance:" + wantRef
	found := false
	for _, relation := range output.Relations {
		if relation.Kind == "service_replication" && relation.SourceID == masterID && relation.TargetID == replicaID {
			found = true
		}
	}
	if !found {
		t.Fatalf("positive replication edge missing: %+v", output.Relations)
	}
	_ = result
}
