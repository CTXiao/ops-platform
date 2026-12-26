package backend

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"

	capapi "ops-platform/platform/core/api/capabilities"
)

func TestParseReplicationInfoReplicaLinksStrictPort(t *testing.T) {
	const badHost = "node-x.fixture.invalid"
	invalidPortParts := []struct {
		name     string
		portPart string
	}{
		{"missing", ""},
		{"empty", ",port="},
		{"zero", ",port=0"},
		{"negative", ",port=-1"},
		{"out_of_range", ",port=65536"},
		{"non_numeric", ",port=notaport"},
		{"plus_sign", ",port=+6379"},
		{"overflow_digits", ",port=999999"},
	}
	for _, tc := range invalidPortParts {
		t.Run(tc.name, func(t *testing.T) {
			line := "slave0:ip=" + badHost + tc.portPart + ",state=online,offset=100,lag=0"
			info := ParseInfo("# Replication\r\nrole:master\r\nconnected_slaves:1\r\n" + line + "\r\n")
			view := ParseReplicationInfo(info)
			if view.Role != "master" || view.ConnectedSlaves == nil || *view.ConnectedSlaves != 1 {
				t.Fatalf("master view = %+v", view)
			}
			if len(view.ReplicaLinks) != 0 {
				t.Fatalf("invalid port produced replica links: %+v", view.ReplicaLinks)
			}
			if !containsReason(view.Missing, "slave_port") || !containsReason(view.Missing, "slave_port:0") {
				t.Fatalf("missing fields = %v", view.Missing)
			}
			if rendered := fmtView(view); strings.Contains(rendered, badHost) {
				t.Fatalf("raw host leaked: %s", rendered)
			}
		})
	}

	t.Run("replica_prefix", func(t *testing.T) {
		line := "replica0:ip=" + badHost + ",port=abc,state=online,offset=100,lag=0"
		info := ParseInfo("# Replication\r\nrole:master\r\nconnected_slaves:1\r\n" + line + "\r\n")
		view := ParseReplicationInfo(info)
		if len(view.ReplicaLinks) != 0 {
			t.Fatalf("invalid replica prefix produced links: %+v", view.ReplicaLinks)
		}
		if !containsReason(view.Missing, "replica_port") || !containsReason(view.Missing, "replica_port:0") {
			t.Fatalf("missing fields = %v", view.Missing)
		}
	})

	t.Run("missing_ip", func(t *testing.T) {
		line := "slave0:port=6380,state=online,offset=100,lag=0"
		info := ParseInfo("# Replication\r\nrole:master\r\nconnected_slaves:1\r\n" + line + "\r\n")
		view := ParseReplicationInfo(info)
		if len(view.ReplicaLinks) != 0 {
			t.Fatalf("missing ip produced links: %+v", view.ReplicaLinks)
		}
		if !containsReason(view.Missing, "slave_ip") || !containsReason(view.Missing, "slave_ip:0") {
			t.Fatalf("missing fields = %v", view.Missing)
		}
	})

	t.Run("valid_positive", func(t *testing.T) {
		const goodHost = "node-valid.fixture.invalid"
		line := "slave0:ip=" + goodHost + ",port=6380,state=online,offset=100,lag=0"
		info := ParseInfo("# Replication\r\nrole:master\r\nconnected_slaves:1\r\n" + line + "\r\n")
		view := ParseReplicationInfo(info)
		if len(view.ReplicaLinks) != 1 || len(view.Missing) != 0 {
			t.Fatalf("valid view = %+v", view)
		}
		link := view.ReplicaLinks[0]
		if link.Ref != AddrRef(goodHost, 6380) || link.Port != 6380 || link.State != "online" || link.Offset == nil || *link.Offset != 100 || link.Lag == nil || *link.Lag != 0 {
			t.Fatalf("valid link = %+v", link)
		}
	})

	t.Run("mixed_valid_and_invalid", func(t *testing.T) {
		lines := []string{
			"slave0:ip=node-bad0.fixture.invalid,state=online,offset=100,lag=0",
			"slave1:ip=node-good1.fixture.invalid,port=6381,state=online,offset=200,lag=1",
			"slave2:ip=node-bad2.fixture.invalid,port=0,state=online,offset=0,lag=0",
			"slave3:ip=node-good3.fixture.invalid,port=6383,state=online,offset=300,lag=2",
			"slave4:ip=node-bad4.fixture.invalid,port=abc,state=online,offset=0,lag=0",
		}
		info := ParseInfo("# Replication\r\nrole:master\r\nconnected_slaves:5\r\n" + strings.Join(lines, "\r\n") + "\r\n")
		view := ParseReplicationInfo(info)
		if len(view.ReplicaLinks) != 2 {
			t.Fatalf("mixed links = %+v", view.ReplicaLinks)
		}
		if view.ReplicaLinks[0].Ref != AddrRef("node-good1.fixture.invalid", 6381) || view.ReplicaLinks[0].Port != 6381 {
			t.Fatalf("mixed first link = %+v", view.ReplicaLinks[0])
		}
		if view.ReplicaLinks[1].Ref != AddrRef("node-good3.fixture.invalid", 6383) || view.ReplicaLinks[1].Port != 6383 {
			t.Fatalf("mixed second link = %+v", view.ReplicaLinks[1])
		}
		for _, want := range []string{"slave_port", "slave_port:0", "slave_port:2", "slave_port:4"} {
			if !containsReason(view.Missing, want) {
				t.Fatalf("missing %s in %v", want, view.Missing)
			}
		}
		for _, link := range view.ReplicaLinks {
			if link.Ref == AddrRef("node-bad0.fixture.invalid", 0) || link.Port == 0 {
				t.Fatalf("invalid link survived: %+v", link)
			}
		}
		rendered := fmtView(view)
		for _, raw := range []string{"node-bad0.fixture.invalid", "node-bad2.fixture.invalid", "node-bad4.fixture.invalid"} {
			if strings.Contains(rendered, raw) {
				t.Fatalf("raw host %s leaked: %s", raw, rendered)
			}
		}
	})
}

func fmtView(value any) string { return fmt.Sprintf("%+v", value) }

func masterInfoWithReplicaLines(connected int, lines ...string) string {
	text := "# Replication\r\nrole:master\r\nconnected_slaves:" + strconv.Itoa(connected) + "\r\nmaster_repl_offset:9000\r\n"
	for _, line := range lines {
		text += line + "\r\n"
	}
	return text
}

func standaloneMasterSnapshotWithLinks(infoReplication string) map[string]string {
	return map[string]string{
		"PING":             respSimple("PONG"),
		"ROLE":             respArray(respBulk("master"), respInt(9000), respArray()),
		"INFO server":      respBulk("# Server\r\nredis_version:5.0.14\r\nredis_mode:standalone\r\ntcp_port:6379\r\n"),
		"INFO replication": respBulk(infoReplication),
		"INFO keyspace":    respBulk("# Keyspace\r\ndb0:keys=1,expires=0,avg_ttl=0\r\n"),
	}
}

func TestRedisMasterReplicaLinksInvalidPortsNoGuessedInstancesOrEdges(t *testing.T) {
	const masterHost = "master-strict.fixture.invalid"
	const target = masterHost + ":6379"
	const badHost = "node-bad-replica.fixture.invalid"
	invalid := []struct {
		name     string
		portPart string
	}{
		{"missing", ""},
		{"empty", ",port="},
		{"zero", ",port=0"},
		{"negative", ",port=-1"},
		{"out_of_range", ",port=70000"},
		{"non_numeric", ",port=xyz"},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			line := "slave0:ip=" + badHost + tc.portPart + ",state=online,offset=100,lag=0"
			snapshot := standaloneMasterSnapshotWithLinks(masterInfoWithReplicaLines(1, line))
			raw, _ := json.Marshal(map[string]any{"mode": "standalone", "target": target, "responses": snapshot})
			result, err := fixedRedisHandler().Handle(context.Background(), capapi.Request{Input: raw})
			if err != nil {
				t.Fatalf("Handle: %v", err)
			}
			output := result.Output.(TopologyOutput)
			if output.CapabilityStatus.Status != "degraded" || output.CapabilityStatus.Reason != "missing_field" || !containsReason(output.CapabilityStatus.Reasons, "missing_field") {
				t.Fatalf("capability = %+v", output.CapabilityStatus)
			}
			if len(output.Objects) != 1 {
				t.Fatalf("invalid replica link created objects: %+v", output.Objects)
			}
			master := findObject(output, "redis-instance:"+AddrRef(masterHost, 6379))
			if master == nil || master.Labels["role"] != "master" {
				t.Fatalf("master object = %+v", master)
			}
			if relationCount(output, "service_replication") != 0 || len(output.Relations) != 0 {
				t.Fatalf("invalid replica link created edges: %+v", output.Relations)
			}
			for _, port := range []int{0, 6379, 70000} {
				guessed := "redis-instance:" + AddrRef(badHost, port)
				if findObject(output, guessed) != nil {
					t.Fatalf("guessed replica object %s created", guessed)
				}
			}
			rendered := outputJSON(t, result)
			if strings.Contains(rendered, badHost) || strings.Contains(rendered, AddrRef(badHost, 0)) || strings.Contains(rendered, AddrRef(badHost, 6379)) {
				t.Fatalf("output leaked guessed replica ref or raw host: %s", rendered)
			}
			foundMissing := false
			for _, evidence := range output.Evidence {
				if evidence.Command != "INFO replication" {
					continue
				}
				if fields, ok := evidence.Fields["missing_fields"].([]string); ok && containsReason(fields, "slave_port:0") {
					foundMissing = true
				}
			}
			if !foundMissing {
				t.Fatalf("evidence missing slave_port:0: %+v", output.Evidence)
			}
		})
	}

	t.Run("mixed_valid_and_invalid", func(t *testing.T) {
		lines := []string{
			"slave0:ip=node-bad0.fixture.invalid,state=online,offset=100,lag=0",
			"slave1:ip=node-good1.fixture.invalid,port=6381,state=online,offset=200,lag=1",
			"slave2:ip=node-bad2.fixture.invalid,port=0,state=online,offset=0,lag=0",
			"slave3:ip=node-good3.fixture.invalid,port=6383,state=online,offset=300,lag=2",
		}
		snapshot := standaloneMasterSnapshotWithLinks(masterInfoWithReplicaLines(4, lines...))
		raw, _ := json.Marshal(map[string]any{"mode": "standalone", "target": target, "responses": snapshot})
		result, err := fixedRedisHandler().Handle(context.Background(), capapi.Request{Input: raw})
		if err != nil {
			t.Fatalf("Handle: %v", err)
		}
		output := result.Output.(TopologyOutput)
		if output.CapabilityStatus.Status != "degraded" || output.CapabilityStatus.Reason != "missing_field" {
			t.Fatalf("mixed capability = %+v", output.CapabilityStatus)
		}
		if len(output.Objects) != 3 {
			t.Fatalf("mixed objects = %+v", output.Objects)
		}
		if relationCount(output, "service_replication") != 2 {
			t.Fatalf("mixed relations = %+v", output.Relations)
		}
		masterID := "redis-instance:" + AddrRef(masterHost, 6379)
		for _, good := range []struct {
			host string
			port int
		}{{"node-good1.fixture.invalid", 6381}, {"node-good3.fixture.invalid", 6383}} {
			replicaID := "redis-instance:" + AddrRef(good.host, good.port)
			replica := findObject(output, replicaID)
			if replica == nil || replica.Labels["role"] != "replica" || replica.Labels["port"] != strconv.Itoa(good.port) {
				t.Fatalf("valid replica %s = %+v", replicaID, replica)
			}
			foundEdge := false
			for _, relation := range output.Relations {
				if relation.Kind == "service_replication" && relation.SourceID == masterID && relation.TargetID == replicaID {
					foundEdge = true
				}
			}
			if !foundEdge {
				t.Fatalf("valid edge missing for %s: %+v", replicaID, output.Relations)
			}
		}
		for _, badHost := range []string{"node-bad0.fixture.invalid", "node-bad2.fixture.invalid"} {
			for _, port := range []int{0, 6379, 6381} {
				if findObject(output, "redis-instance:"+AddrRef(badHost, port)) != nil {
					t.Fatalf("invalid replica object created for %s:%d", badHost, port)
				}
			}
		}
		rendered := outputJSON(t, result)
		for _, forbidden := range []string{"node-bad0.fixture.invalid", "node-bad2.fixture.invalid", AddrRef("node-bad0.fixture.invalid", 0), AddrRef("node-bad2.fixture.invalid", 0)} {
			if strings.Contains(rendered, forbidden) {
				t.Fatalf("mixed output leaked %s: %s", forbidden, rendered)
			}
		}
	})

	t.Run("valid_positive", func(t *testing.T) {
		const goodHost = "node-valid-replica.fixture.invalid"
		line := "slave0:ip=" + goodHost + ",port=6391,state=online,offset=100,lag=0"
		snapshot := standaloneMasterSnapshotWithLinks(masterInfoWithReplicaLines(1, line))
		raw, _ := json.Marshal(map[string]any{"mode": "standalone", "target": target, "responses": snapshot})
		result, err := fixedRedisHandler().Handle(context.Background(), capapi.Request{Input: raw})
		if err != nil {
			t.Fatalf("Handle: %v", err)
		}
		output := result.Output.(TopologyOutput)
		if output.CapabilityStatus.Status != "ok" || output.CapabilityStatus.Reason != "" {
			t.Fatalf("positive capability = %+v", output.CapabilityStatus)
		}
		masterID := "redis-instance:" + AddrRef(masterHost, 6379)
		replicaID := "redis-instance:" + AddrRef(goodHost, 6391)
		replica := findObject(output, replicaID)
		if replica == nil || replica.Labels["role"] != "replica" || replica.Labels["port"] != "6391" {
			t.Fatalf("positive replica = %+v", replica)
		}
		if relationCount(output, "service_replication") != 1 {
			t.Fatalf("positive relations = %+v", output.Relations)
		}
		relation := output.Relations[0]
		if relation.SourceID != masterID || relation.TargetID != replicaID {
			t.Fatalf("positive relation = %+v", relation)
		}
		for _, evidence := range output.Evidence {
			if evidence.Command == "INFO replication" {
				if _, present := evidence.Fields["missing_fields"]; present {
					t.Fatalf("valid positive should not have missing_fields: %+v", evidence.Fields)
				}
			}
		}
	})
}

func sentinelCacheMasterResponses(infoReplication string) map[string]string {
	return map[string]string{
		"ROLE":             respArray(respBulk("master"), respInt(9000), respArray()),
		"INFO server":      respBulk("# Server\r\nredis_version:5.0.14\r\nredis_mode:standalone\r\ntcp_port:6379\r\n"),
		"INFO replication": respBulk(infoReplication),
		"INFO keyspace":    respBulk("# Keyspace\r\ndb0:keys=1,expires=0,avg_ttl=0\r\n"),
	}
}

func TestRedisSentinelCacheMasterReplicaLinksStrictPort(t *testing.T) {
	run := func(t *testing.T, infoReplication string) (capapi.Result, TopologyOutput) {
		t.Helper()
		input := map[string]any{
			"mode": "sentinel", "master_name": "mymaster",
			"endpoints": []EndpointInput{{
				Target: fixtureMasterHost, SentinelPort: 26379, CachePort: 6379,
				SentinelResponses: sentinelResponsesForEmptyReplicaList(),
				CacheResponses:    sentinelCacheMasterResponses(infoReplication),
			}},
		}
		raw, _ := json.Marshal(input)
		result, err := fixedRedisHandler().Handle(context.Background(), capapi.Request{Input: raw})
		if err != nil {
			t.Fatalf("Handle: %v", err)
		}
		return result, result.Output.(TopologyOutput)
	}
	const badHost = "node-bad-cache-replica.fixture.invalid"
	invalid := []struct {
		name     string
		portPart string
	}{
		{"missing", ""},
		{"empty", ",port="},
		{"zero", ",port=0"},
		{"negative", ",port=-1"},
		{"out_of_range", ",port=65536"},
		{"non_numeric", ",port=bad"},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			line := "slave0:ip=" + badHost + tc.portPart + ",state=online,offset=100,lag=0"
			result, output := run(t, masterInfoWithReplicaLines(1, line))
			if output.CapabilityStatus.Status != "degraded" || !containsReason(output.CapabilityStatus.Reasons, "missing_field") {
				t.Fatalf("sentinel capability = %+v", output.CapabilityStatus)
			}
			if len(output.Objects) != 2 {
				t.Fatalf("invalid sentinel replica created objects: %+v", output.Objects)
			}
			if relationCount(output, "service_replication") != 0 {
				t.Fatalf("invalid sentinel replica created edges: %+v", output.Relations)
			}
			for _, port := range []int{0, 6379, 65536} {
				if findObject(output, "redis-instance:"+AddrRef(badHost, port)) != nil {
					t.Fatalf("guessed sentinel replica created for port %d", port)
				}
			}
			rendered := outputJSON(t, result)
			if strings.Contains(rendered, badHost) || strings.Contains(rendered, AddrRef(badHost, 0)) || strings.Contains(rendered, AddrRef(badHost, 6379)) {
				t.Fatalf("sentinel output leaked guessed ref or raw host: %s", rendered)
			}
			foundMissing := false
			for _, evidence := range output.Evidence {
				if evidence.Command != "INFO replication" || evidence.TargetRef != AddrRef(fixtureMasterHost, 6379) {
					continue
				}
				if fields, ok := evidence.Fields["missing_fields"].([]string); ok && containsReason(fields, "slave_port:0") {
					foundMissing = true
				}
			}
			if !foundMissing {
				t.Fatalf("sentinel evidence missing slave_port:0: %+v", output.Evidence)
			}
		})
	}

	t.Run("mixed_valid_and_invalid", func(t *testing.T) {
		lines := []string{
			"slave0:ip=node-bad-s0.fixture.invalid,state=online,offset=100,lag=0",
			"slave1:ip=node-good-s1.fixture.invalid,port=6390,state=online,offset=200,lag=1",
			"slave2:ip=node-bad-s2.fixture.invalid,port=0,state=online,offset=0,lag=0",
			"slave3:ip=node-good-s3.fixture.invalid,port=6391,state=online,offset=300,lag=2",
		}
		result, output := run(t, masterInfoWithReplicaLines(4, lines...))
		if output.CapabilityStatus.Status != "degraded" || output.CapabilityStatus.Reason != "missing_field" {
			t.Fatalf("mixed sentinel capability = %+v", output.CapabilityStatus)
		}
		if len(output.Objects) != 4 {
			t.Fatalf("mixed sentinel objects = %+v", output.Objects)
		}
		if relationCount(output, "service_replication") != 2 {
			t.Fatalf("mixed sentinel relations = %+v", output.Relations)
		}
		masterID := "redis-instance:" + AddrRef(fixtureMasterHost, 6379)
		for _, good := range []struct {
			host string
			port int
		}{{"node-good-s1.fixture.invalid", 6390}, {"node-good-s3.fixture.invalid", 6391}} {
			replicaID := "redis-instance:" + AddrRef(good.host, good.port)
			replica := findObject(output, replicaID)
			if replica == nil || replica.Labels["role"] != "replica" || replica.Labels["deployment_mode"] != "sentinel" || replica.Labels["port"] != strconv.Itoa(good.port) {
				t.Fatalf("valid sentinel replica %s = %+v", replicaID, replica)
			}
			foundEdge := false
			for _, relation := range output.Relations {
				if relation.Kind == "service_replication" && relation.SourceID == masterID && relation.TargetID == replicaID {
					foundEdge = true
				}
			}
			if !foundEdge {
				t.Fatalf("valid sentinel edge missing for %s: %+v", replicaID, output.Relations)
			}
		}
		for _, badHost := range []string{"node-bad-s0.fixture.invalid", "node-bad-s2.fixture.invalid"} {
			for _, port := range []int{0, 6379, 6390} {
				if findObject(output, "redis-instance:"+AddrRef(badHost, port)) != nil {
					t.Fatalf("invalid sentinel replica object created for %s:%d", badHost, port)
				}
			}
		}
		rendered := outputJSON(t, result)
		for _, forbidden := range []string{"node-bad-s0.fixture.invalid", "node-bad-s2.fixture.invalid", AddrRef("node-bad-s0.fixture.invalid", 0), AddrRef("node-bad-s2.fixture.invalid", 0)} {
			if strings.Contains(rendered, forbidden) {
				t.Fatalf("mixed sentinel output leaked %s: %s", forbidden, rendered)
			}
		}
	})

	t.Run("valid_positive", func(t *testing.T) {
		const goodHost = "node-valid-sentinel-replica.fixture.invalid"
		line := "slave0:ip=" + goodHost + ",port=6392,state=online,offset=100,lag=0"
		result, output := run(t, masterInfoWithReplicaLines(1, line))
		if output.CapabilityStatus.Status != "ok" || output.CapabilityStatus.Reason != "" {
			t.Fatalf("positive sentinel capability = %+v", output.CapabilityStatus)
		}
		masterID := "redis-instance:" + AddrRef(fixtureMasterHost, 6379)
		replicaID := "redis-instance:" + AddrRef(goodHost, 6392)
		replica := findObject(output, replicaID)
		if replica == nil || replica.Labels["role"] != "replica" || replica.Labels["deployment_mode"] != "sentinel" || replica.Labels["port"] != "6392" {
			t.Fatalf("positive sentinel replica = %+v", replica)
		}
		if relationCount(output, "service_replication") != 1 {
			t.Fatalf("positive sentinel relations = %+v", output.Relations)
		}
		foundReplication := false
		for _, relation := range output.Relations {
			if relation.Kind == "service_replication" && relation.SourceID == masterID && relation.TargetID == replicaID {
				foundReplication = true
			}
		}
		if !foundReplication {
			t.Fatalf("positive sentinel replication relation missing: %+v", output.Relations)
		}
		rendered := outputJSON(t, result)
		if strings.Contains(rendered, goodHost) || strings.Contains(rendered, fixtureMasterHost) {
			t.Fatalf("positive sentinel output leaked raw host: %s", rendered)
		}
	})
}
