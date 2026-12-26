package backend

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func respBulk(value string) string   { return fmt.Sprintf("$%d\r\n%s\r\n", len(value), value) }
func respSimple(value string) string { return "+" + value + "\r\n" }
func respError(value string) string  { return "-" + value + "\r\n" }
func respInt(value int64) string     { return fmt.Sprintf(":%d\r\n", value) }
func respArray(items ...string) string {
	return fmt.Sprintf("*%d\r\n%s", len(items), strings.Join(items, ""))
}
func respKV(pairs ...string) string {
	items := make([]string, 0, len(pairs))
	for _, pair := range pairs {
		items = append(items, respBulk(pair))
	}
	return respArray(items...)
}

func TestParseRESPPure(t *testing.T) {
	value, err := ParseRESP([]byte(respArray(respBulk("master"), respInt(42), respArray(respBulk("host.invalid"), respBulk("6379")))))
	if err != nil {
		t.Fatalf("ParseRESP: %v", err)
	}
	items, err := value.items()
	if err != nil || len(items) != 3 {
		t.Fatalf("items = %+v err=%v", items, err)
	}
	if items[0].str != "master" || items[1].num != 42 || len(items[2].arr) != 2 {
		t.Fatalf("unexpected decoded value: %+v", items)
	}
	if _, err := ParseRESP([]byte("*2\r\n$3\r\nabc")); !errors.Is(err, ErrMalformedReply) {
		t.Fatalf("truncated frame err = %v", err)
	}
	if _, err := ParseRESP([]byte("+PONG\r\n")); err != nil {
		t.Fatalf("simple frame: %v", err)
	}
}

func TestDecodeReplyClassifiesServerErrorsWithoutLeakingText(t *testing.T) {
	const secret = "synthetic-secret-token"
	_, err := decodeReply([]byte("-WRONGPASS " + secret + "\r\n"))
	if !errors.Is(err, ErrAuthFailed) {
		t.Fatalf("want ErrAuthFailed, got %v", err)
	}
	if strings.Contains(err.Error(), secret) {
		t.Fatalf("error leaked raw reply: %v", err)
	}
	if _, err := decodeReply([]byte("-NOAUTH Authentication required.\r\n")); !errors.Is(err, ErrAuthRequired) {
		t.Fatalf("want ErrAuthRequired, got %v", err)
	}
	if _, err := decodeReply([]byte("-ERR unknown command 'KEYS'\r\n")); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("want ErrUnsupported, got %v", err)
	}
	if plain, err := decodeReply([]byte("redis_version:5.0.14\r\n")); err != nil || plain.kind != '$' {
		t.Fatalf("plain snapshot decode = %+v err=%v", plain, err)
	}
}

func TestParseInfoRoleAndKeyspacePure(t *testing.T) {
	text := "# Server\r\nredis_version:5.0.14\r\nredis_mode:standalone\r\ntcp_port:6379\r\n" +
		"# Replication\r\nrole:slave\r\nmaster_host:redis-master.fixture.invalid\r\nmaster_port:6379\r\nmaster_link_status:up\r\n" +
		"slave_read_only:1\r\nslave_repl_offset:8123\r\nslave_priority:100\r\n" +
		"# Keyspace\r\ndb0:keys=120,expires=7,avg_ttl=0\r\ndb2:keys=3,expires=0,avg_ttl=99\r\n"
	info := ParseInfo(text)
	server := ParseServerInfo(info)
	if server.RedisVersion != "5.0.14" || server.RedisMode != "standalone" || server.TCPPort == nil || *server.TCPPort != 6379 {
		t.Fatalf("server = %+v", server)
	}
	repl := ParseReplicationInfo(info)
	if repl.Role != "replica" || repl.MasterLinkStatus != "up" || repl.ReadOnly == nil || !*repl.ReadOnly || repl.ReplicaOffset == nil || *repl.ReplicaOffset != 8123 || repl.ReplicaPriority == nil || *repl.ReplicaPriority != 100 {
		t.Fatalf("replication = %+v", repl)
	}
	wantRef := AddrRef("redis-master.fixture.invalid", 6379)
	if repl.MasterRef == nil || *repl.MasterRef != wantRef {
		t.Fatalf("master ref = %v want %s", repl.MasterRef, wantRef)
	}
	if rendered := fmt.Sprintf("%+v", repl); strings.Contains(rendered, "redis-master.fixture.invalid") {
		t.Fatalf("raw host leaked in replication view: %s", rendered)
	}
	keyspace := ParseKeyspaceInfo(info)
	if keyspace.Malformed != 0 || len(keyspace.Databases) != 2 {
		t.Fatalf("keyspace = %+v", keyspace)
	}
	if keyspace.Databases[0].DB != 0 || keyspace.Databases[0].Keys != 120 || keyspace.Databases[0].Expires != 7 || keyspace.Databases[0].AvgTTL == nil || *keyspace.Databases[0].AvgTTL != 0 {
		t.Fatalf("db0 = %+v", keyspace.Databases[0])
	}
	if keyspace.Databases[1].DB != 2 || keyspace.Databases[1].Keys != 3 {
		t.Fatalf("db2 = %+v", keyspace.Databases[1])
	}
	bad := ParseKeyspaceInfo(InfoData{"keyspace": {"db0": "keys=oops", "dbx": "keys=1"}})
	if bad.Malformed != 2 || len(bad.Databases) != 0 {
		t.Fatalf("bad keyspace = %+v", bad)
	}
}

func TestParseRolePure(t *testing.T) {
	masterReply, _ := ParseRESP([]byte(respArray(
		respBulk("master"), respInt(1000),
		respArray(respArray(respBulk("replica-1.fixture.invalid"), respBulk("6379"), respBulk("900")), respArray(respBulk("replica-2.fixture.invalid"), respBulk("6380"), respBulk("800"))),
	)))
	master, err := ParseRole(masterReply)
	if err != nil || master.Role != "master" || master.Offset == nil || *master.Offset != 1000 || len(master.Replicas) != 2 {
		t.Fatalf("master role = %+v err=%v", master, err)
	}
	if master.Replicas[0].Ref != AddrRef("replica-1.fixture.invalid", 6379) || master.Replicas[0].Port != 6379 {
		t.Fatalf("replica link = %+v", master.Replicas[0])
	}
	if rendered := fmt.Sprintf("%+v", master); strings.Contains(rendered, "replica-1.fixture.invalid") {
		t.Fatalf("raw host leaked in role view: %s", rendered)
	}
	replicaReply, _ := ParseRESP([]byte(respArray(respBulk("slave"), respBulk("master.fixture.invalid"), respBulk("6379"), respBulk("connected"), respInt(777))))
	replica, err := ParseRole(replicaReply)
	if err != nil || replica.Role != "replica" || replica.State != "connected" || replica.Offset == nil || *replica.Offset != 777 {
		t.Fatalf("replica role = %+v err=%v", replica, err)
	}
	if replica.MasterRef == nil || *replica.MasterRef != AddrRef("master.fixture.invalid", 6379) {
		t.Fatalf("master ref = %v", replica.MasterRef)
	}
	sentinelReply, _ := ParseRESP([]byte(respArray(respBulk("sentinel"), respArray())))
	if view, err := ParseRole(sentinelReply); err != nil || view.Role != "sentinel" {
		t.Fatalf("sentinel role = %+v err=%v", view, err)
	}
	if _, err := ParseRole(respValue{kind: '+', str: "master"}); !errors.Is(err, ErrMalformedReply) {
		t.Fatalf("non-array role err = %v", err)
	}
}

func TestParseSentinelViewsPure(t *testing.T) {
	masterWire := respKV(
		"name", "mymaster", "ip", "cache-master.fixture.invalid", "port", "6379",
		"flags", "master", "role-reported", "master", "num-slaves", "2",
		"num-other-sentinels", "2", "quorum", "2",
	)
	value, err := ParseRESP([]byte(masterWire))
	if err != nil {
		t.Fatalf("ParseRESP: %v", err)
	}
	master, err := ParseSentinelMaster(value)
	if err != nil {
		t.Fatalf("ParseSentinelMaster: %v", err)
	}
	if master.Quorum == nil || *master.Quorum != 2 || master.NumSlaves == nil || *master.NumSlaves != 2 || master.NumOtherSentinels == nil || *master.NumOtherSentinels != 2 {
		t.Fatalf("master view = %+v", master)
	}
	if master.MasterRef != AddrRef("cache-master.fixture.invalid", 6379) || len(master.Missing) != 0 {
		t.Fatalf("master ref/missing = %+v", master)
	}
	if rendered := fmt.Sprintf("%+v", master); strings.Contains(rendered, "cache-master.fixture.invalid") {
		t.Fatalf("raw host leaked in sentinel master view: %s", rendered)
	}

	missingWire := respKV("name", "mymaster", "ip", "cache-master.fixture.invalid", "port", "6379", "flags", "master")
	missingValue, _ := ParseRESP([]byte(missingWire))
	missing, err := ParseSentinelMaster(missingValue)
	if err != nil {
		t.Fatalf("missing parse: %v", err)
	}
	if missing.Quorum != nil || len(missing.Missing) == 0 {
		t.Fatalf("missing fields must not be zero-filled: %+v", missing)
	}

	replicasWire := respArray(
		respKV("ip", "cache-replica-1.fixture.invalid", "port", "6379", "flags", "slave", "role-reported", "slave", "master_link_status", "up", "slave_repl_offset", "8123", "slave_priority", "100"),
		respKV("ip", "cache-replica-2.fixture.invalid", "port", "6379", "flags", "slave", "role-reported", "slave", "master_link_status", "down", "slave_repl_offset", "0"),
	)
	replicaValue, _ := ParseRESP([]byte(replicasWire))
	replicas, err := ParseSentinelReplicas(replicaValue)
	if err != nil || len(replicas) != 2 {
		t.Fatalf("replicas = %+v err=%v", replicas, err)
	}
	if replicas[0].MasterLinkStatus != "up" || replicas[0].ReplicaOffset == nil || *replicas[0].ReplicaOffset != 8123 || replicas[1].MasterLinkStatus != "down" {
		t.Fatalf("replica views = %+v", replicas)
	}
	if replicas[1].ReplicaPriority != nil || len(replicas[1].Missing) != 0 {
		t.Fatalf("absent priority must stay nil: %+v", replicas[1])
	}

	peersWire := respArray(
		respKV("ip", "sentinel-b.fixture.invalid", "port", "26379", "flags", "sentinel", "runid", "synthetic-run-b"),
		respKV("ip", "sentinel-c.fixture.invalid", "port", "26379", "flags", "sentinel", "runid", "synthetic-run-c"),
	)
	peerValue, _ := ParseRESP([]byte(peersWire))
	peers, err := ParseSentinelSentinels(peerValue)
	if err != nil || len(peers) != 2 {
		t.Fatalf("peers = %+v err=%v", peers, err)
	}
	if peers[0].Ref != AddrRef("sentinel-b.fixture.invalid", 26379) || peers[0].Port != 26379 || peers[0].RunIDRef == "" {
		t.Fatalf("peer = %+v", peers[0])
	}
	if rendered := fmt.Sprintf("%+v", peers); strings.Contains(rendered, "sentinel-b.fixture.invalid") || strings.Contains(rendered, "synthetic-run-b") {
		t.Fatalf("raw peer identity leaked: %s", rendered)
	}
	addrValue, _ := ParseRESP([]byte(respArray(respBulk("cache-master.fixture.invalid"), respBulk("6379"))))
	ref, port, err := ParseSentinelMasterAddr(addrValue)
	if err != nil || port != 6379 || ref != AddrRef("cache-master.fixture.invalid", 6379) {
		t.Fatalf("master addr = %s %d err=%v", ref, port, err)
	}
}

func TestParseClusterInfoAndNodesPure(t *testing.T) {
	info := ParseClusterInfo("cluster_state:ok\r\ncluster_slots_assigned:16384\r\ncluster_slots_ok:16384\r\ncluster_slots_pfail:0\r\ncluster_slots_fail:0\r\ncluster_known_nodes:6\r\ncluster_size:3\r\n")
	if len(info.Missing) != 0 || info.State != "ok" || info.KnownNodes == nil || *info.KnownNodes != 6 || info.Size == nil || *info.Size != 3 || info.SlotsAssigned == nil || *info.SlotsAssigned != 16384 || info.SlotsOK == nil || *info.SlotsOK != 16384 {
		t.Fatalf("cluster info = %+v", info)
	}
	bad := ParseClusterInfo("cluster_state:fail\r\ncluster_slots_assigned:16380\r\n")
	if bad.State != "fail" || bad.SlotsFail != nil || len(bad.Missing) == 0 {
		t.Fatalf("abnormal cluster info must keep missing nil: %+v", bad)
	}
	nodesText := strings.Join([]string{
		"cluster-node-0001 node-c1.fixture.invalid:6379@16379 myself,master - 0 0 1 connected 0-5460",
		"cluster-node-0002 node-c2.fixture.invalid:6379@16379 master - 0 0 2 connected 5461-10922",
		"cluster-node-0003 node-c3.fixture.invalid:6379@16379 master - 0 0 3 connected 10923-16383",
		"cluster-node-0004 node-c4.fixture.invalid:6379@16379 slave cluster-node-0001 0 0 1 connected",
		"cluster-node-0005 node-c5.fixture.invalid:6379@16379 slave cluster-node-0002 0 0 2 connected",
		"cluster-node-0006 node-c6.fixture.invalid:6379@16379 slave cluster-node-0003 0 0 3 connected",
	}, "\n")
	nodes, err := ParseClusterNodes(nodesText)
	if err != nil || len(nodes) != 6 {
		t.Fatalf("nodes = %+v err=%v", nodes, err)
	}
	masters, replicas, slots := 0, 0, int64(0)
	for _, node := range nodes {
		if len(node.Missing) != 0 {
			t.Fatalf("unexpected missing on %+v", node)
		}
		switch node.Role {
		case "master":
			masters++
			slots += node.SlotCount
		case "replica":
			replicas++
		}
	}
	if masters != 3 || replicas != 3 || slots != 16384 {
		t.Fatalf("masters=%d replicas=%d slots=%d", masters, replicas, slots)
	}
	if nodes[3].MasterRef != NodeRef("cluster-node-0001") || nodes[3].Port != 6379 {
		t.Fatalf("replica relation/master = %+v", nodes[3])
	}
	if rendered := fmt.Sprintf("%+v", nodes); strings.Contains(rendered, "fixture.invalid") || strings.Contains(rendered, "cluster-node-0001") {
		t.Fatalf("raw node identity leaked: %s", rendered)
	}
	if _, err := ParseClusterNodes("too few fields"); !errors.Is(err, ErrMalformedReply) {
		t.Fatalf("malformed nodes err = %v", err)
	}
}

func TestRedisCommandWhitelistRejectsWriteAndScanCommands(t *testing.T) {
	allowed := []Command{
		{Name: "PING"},
		{Name: "ROLE"},
		{Name: "INFO", Args: []string{"server"}},
		{Name: "INFO", Args: []string{"replication", "keyspace", "cluster"}},
		{Name: "SENTINEL", Args: []string{"master", "mymaster"}},
		{Name: "SENTINEL", Args: []string{"replicas", "mymaster"}},
		{Name: "SENTINEL", Args: []string{"sentinels", "mymaster"}},
		{Name: "SENTINEL", Args: []string{"get-master-addr-by-name", "mymaster"}},
		{Name: "CLUSTER", Args: []string{"INFO"}},
		{Name: "CLUSTER", Args: []string{"NODES"}},
		{Name: "CLUSTER", Args: []string{"SLOTS"}},
	}
	for _, command := range allowed {
		if err := ValidateReadCommand(command); err != nil {
			t.Fatalf("allowed command %q rejected: %v", command.String(), err)
		}
	}
	forbidden := []Command{
		{Name: "SET", Args: []string{"k", "v"}}, {Name: "DEL", Args: []string{"k"}}, {Name: "UNLINK", Args: []string{"k"}},
		{Name: "EXPIRE", Args: []string{"k", "1"}}, {Name: "FLUSHALL"}, {Name: "FLUSHDB"},
		{Name: "CONFIG", Args: []string{"SET", "save", ""}}, {Name: "REPLICAOF", Args: []string{"no", "one"}},
		{Name: "SLAVEOF", Args: []string{"no", "one"}}, {Name: "CLUSTER", Args: []string{"MEET", "x", "1"}},
		{Name: "CLUSTER", Args: []string{"ADDSLOTS", "1"}}, {Name: "CLUSTER", Args: []string{"FAILOVER"}},
		{Name: "CLUSTER", Args: []string{"FORGET", "id"}}, {Name: "CLUSTER", Args: []string{"RESET"}},
		{Name: "SENTINEL", Args: []string{"SET", "mymaster", "quorum", "1"}},
		{Name: "SENTINEL", Args: []string{"FAILOVER", "mymaster"}}, {Name: "SENTINEL", Args: []string{"REMOVE", "mymaster"}},
		{Name: "SENTINEL", Args: []string{"FLUSHCONFIG"}}, {Name: "KEYS", Args: []string{"*"}}, {Name: "SCAN", Args: []string{"0"}},
		{Name: "MONITOR"}, {Name: "SLOWLOG", Args: []string{"GET"}}, {Name: "EVAL", Args: []string{"return 1", "0"}},
		{Name: "EVALSHA", Args: []string{"abc", "0"}}, {Name: "AUTH", Args: []string{"synthetic-password"}},
		{Name: "INFO", Args: []string{"all"}}, {Name: "INFO", Args: []string{"commandstats"}}, {Name: "INFO", Args: []string{"clients"}},
		{Name: "INFO", Args: []string{"default"}}, {Name: "INFO", Args: []string{"sentinel"}},
		{Name: "SENTINEL", Args: []string{"master", "bad name"}}, {Name: "SENTINEL", Args: []string{"master"}},
		{Name: "CLUSTER", Args: []string{"INFO", "extra"}}, {Name: "ROLE", Args: []string{"extra"}}, {Name: "PING", Args: []string{"extra"}},
	}
	for _, command := range forbidden {
		if err := ValidateReadCommand(command); !errors.Is(err, ErrUnsupported) {
			t.Fatalf("forbidden command %q err = %v", command.String(), err)
		}
	}
	auth, err := BuildAuthCommand("synthetic-user", "synthetic-password-value")
	if err != nil {
		t.Fatalf("BuildAuthCommand: %v", err)
	}
	if err := ValidateAuthCommand(auth); err != nil {
		t.Fatalf("ValidateAuthCommand: %v", err)
	}
	if strings.Contains(auth.String(), "synthetic-password-value") || auth.String() != "AUTH ***" {
		t.Fatalf("AUTH string must be redacted: %q", auth.String())
	}
	if _, err := BuildAuthCommand("", ""); !errors.Is(err, ErrAuthFailed) {
		t.Fatalf("empty password err = %v", err)
	}
	for _, mode := range []string{"standalone", "cluster", "sentinel"} {
		commands, err := SuggestedReadOnlyCommands(mode, "mymaster")
		if err != nil || len(commands) == 0 {
			t.Fatalf("suggested %s = %v err=%v", mode, commands, err)
		}
		for _, command := range commands {
			if err := ValidateReadCommand(command); err != nil {
				t.Fatalf("suggested command %q rejected: %v", command.String(), err)
			}
		}
	}
	if _, err := SuggestedReadOnlyCommands("unknown-mode", "mymaster"); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("unknown mode err = %v", err)
	}
}
