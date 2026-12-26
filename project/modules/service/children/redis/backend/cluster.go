package backend

import (
	"errors"
	"strings"
)

func (c *collector) collectCluster() {
	rawTarget := strings.TrimSpace(c.input.Target)
	rawResponses := c.input.Responses
	defaultPort := 6379
	if rawTarget == "" && len(c.input.Endpoints) > 0 {
		ep := c.input.Endpoints[0]
		rawTarget = ep.Target
		if ep.CachePort > 0 {
			defaultPort = ep.CachePort
		}
		if len(rawResponses) == 0 && len(ep.CacheResponses) > 0 {
			rawResponses = ep.CacheResponses
		}
	}
	host, port, dial, ok := parseTarget(rawTarget, defaultPort)
	ref := ""
	if ok {
		ref = AddrRef(host, port)
	} else if id := strings.TrimSpace(c.input.TargetID); id != "" {
		ref = TargetRef(id)
	} else if len(c.input.Endpoints) > 0 && strings.TrimSpace(c.input.Endpoints[0].TargetID) != "" {
		ref = TargetRef(c.input.Endpoints[0].TargetID)
	}
	if ref == "" {
		c.unavailable("missing_field")
		return
	}
	snapshot := normalizeResponses(rawResponses)

	server := ServerInfoView{}
	infoServer, _ := infoCommand("server")
	if value, err := c.fetch(dial, infoServer, snapshot); err != nil {
		if errors.Is(err, errSnapshotMissing) {
			c.degrade("missing_response")
		} else if c.handleFetchError(err, true) {
			return
		}
	} else if info, infoOK := parseInfoValue(value); !infoOK {
		c.degrade("malformed_response")
	} else {
		server = ParseServerInfo(info)
		if len(server.Missing) > 0 {
			c.degrade("missing_field")
		}
		if server.RedisMode != "" && server.RedisMode != "cluster" {
			c.degrade("mode_mismatch")
		}
		fields := map[string]any{}
		if server.RedisVersion != "" {
			fields["redis_version"] = server.RedisVersion
		}
		if server.RedisMode != "" {
			fields["redis_mode"] = server.RedisMode
		}
		if server.TCPPort != nil {
			fields["tcp_port"] = *server.TCPPort
		}
		c.addEvidence(ref, infoServer.String(), fields)
	}

	clusterInfoCmd, _ := clusterCommand("info")
	clusterInfo := ClusterInfoView{}
	clusterInfoObserved := false
	var clusterInfoEvidence string
	if value, err := c.fetch(dial, clusterInfoCmd, snapshot); err != nil {
		if errors.Is(err, errSnapshotMissing) {
			c.degrade("missing_response")
		} else if c.handleFetchError(err, true) {
			return
		}
	} else if text, textErr := textReply(value); textErr != nil {
		c.degrade("malformed_response")
	} else {
		clusterInfo = ParseClusterInfo(text)
		clusterInfoObserved = true
		if len(clusterInfo.Missing) > 0 {
			c.degrade("missing_field")
		}
		fields := map[string]any{}
		if clusterInfo.State != "" {
			fields["cluster_state"] = clusterInfo.State
		}
		if clusterInfo.KnownNodes != nil {
			fields["cluster_known_nodes"] = *clusterInfo.KnownNodes
		}
		if clusterInfo.Size != nil {
			fields["cluster_size"] = *clusterInfo.Size
		}
		if clusterInfo.SlotsAssigned != nil {
			fields["cluster_slots_assigned"] = *clusterInfo.SlotsAssigned
		}
		if clusterInfo.SlotsOK != nil {
			fields["cluster_slots_ok"] = *clusterInfo.SlotsOK
		}
		if clusterInfo.SlotsPFail != nil {
			fields["cluster_slots_pfail"] = *clusterInfo.SlotsPFail
		}
		if clusterInfo.SlotsFail != nil {
			fields["cluster_slots_fail"] = *clusterInfo.SlotsFail
		}
		clusterInfoEvidence = c.addEvidence(ref, clusterInfoCmd.String(), fields)
	}

	if clusterInfoObserved {
		if clusterInfo.State != "" && clusterInfo.State != "ok" {
			if clusterInfo.State == "fail" {
				c.degrade("cluster_state_fail")
			} else {
				c.degrade("cluster_state_not_ok")
			}
		}
		if clusterInfo.SlotsAssigned != nil {
			if *clusterInfo.SlotsAssigned < 16384 {
				c.degrade("slots_partial")
			}
			if *clusterInfo.SlotsAssigned > 16384 {
				c.degrade("slots_invalid")
			}
		}
		if clusterInfo.SlotsFail != nil && *clusterInfo.SlotsFail > 0 {
			c.degrade("slots_fail")
		}
		if clusterInfo.SlotsPFail != nil && *clusterInfo.SlotsPFail > 0 {
			c.degrade("slots_pfail")
		}
		if clusterInfo.SlotsOK != nil && clusterInfo.SlotsAssigned != nil && *clusterInfo.SlotsOK < *clusterInfo.SlotsAssigned {
			c.degrade("slots_not_ok")
		}
	}

	nodesCmd, _ := clusterCommand("nodes")
	var nodes []ClusterNodeView
	nodesObserved := false
	var nodesEvidence string
	if value, err := c.fetch(dial, nodesCmd, snapshot); err != nil {
		if errors.Is(err, errSnapshotMissing) {
			c.degrade("missing_response")
		} else if c.handleFetchError(err, true) {
			return
		}
	} else if text, textErr := textReply(value); textErr != nil {
		c.degrade("malformed_response")
	} else if parsed, parseErr := ParseClusterNodes(text); parseErr != nil {
		c.degrade("malformed_response")
	} else {
		nodes = parsed
		nodesObserved = true
		masters, replicas := 0, 0
		slotTotal := int64(0)
		for _, node := range nodes {
			switch node.Role {
			case "master":
				masters++
				slotTotal += node.SlotCount
			case "replica":
				replicas++
			}
		}
		nodesEvidence = c.addEvidence(ref, nodesCmd.String(), map[string]any{
			"node_count":        len(nodes),
			"master_count":      masters,
			"replica_count":     replicas,
			"master_slot_total": slotTotal,
		})
	}

	if clusterInfoObserved && nodesObserved && clusterInfo.KnownNodes != nil && int64(len(nodes)) != *clusterInfo.KnownNodes {
		c.degrade("node_count_mismatch")
	}

	masters, replicas := 0, 0
	nodeByRef := map[string]ClusterNodeView{}
	for _, node := range nodes {
		nodeByRef[node.NodeRef] = node
	}
	coverage := make([]bool, 16384)
	overlap := false
	for _, node := range nodes {
		role := node.Role
		if len(node.Missing) > 0 {
			c.degrade("missing_field")
		}
		switch role {
		case "master":
			masters++
		case "replica":
			replicas++
		default:
			c.degrade("unknown_role")
		}
		attrs := map[string]any{
			"node_ref": node.NodeRef,
			"flags":    node.Flags,
		}
		if node.LinkState != "" {
			attrs["link_state"] = node.LinkState
			if node.LinkState != "connected" {
				c.degrade("node_link_disconnected")
			}
		}
		if node.ConfigEpoch != nil {
			attrs["config_epoch"] = *node.ConfigEpoch
		}
		if role == "replica" && node.MasterRef != "" {
			attrs["master_ref"] = node.MasterRef
		}
		if role == "master" {
			attrs["slot_ranges"] = node.SlotRanges
			attrs["slot_count"] = node.SlotCount
			for _, slotRange := range node.SlotRanges {
				for slot := slotRange.Start; slot <= slotRange.End; slot++ {
					if coverage[slot] {
						overlap = true
					}
					coverage[slot] = true
				}
			}
		}
		c.upsertInstance(node.NodeRef, node.Port, "cluster", role, attrs)
	}
	if nodesObserved {
		covered := int64(0)
		for _, present := range coverage {
			if present {
				covered++
			}
		}
		if overlap {
			c.degrade("slot_overlap")
		}
		if covered < 16384 {
			c.degrade("slots_partial")
		}
		if clusterInfoObserved && clusterInfo.SlotsAssigned != nil && covered != *clusterInfo.SlotsAssigned {
			c.degrade("slot_assignment_mismatch")
		}
		if clusterInfoObserved && clusterInfo.Size != nil && int64(masters) != *clusterInfo.Size {
			c.degrade("cluster_size_mismatch")
		}
	}

	clusterAttrs := map[string]any{}
	if clusterInfoObserved {
		if clusterInfo.State != "" {
			clusterAttrs["cluster_state"] = clusterInfo.State
		}
		if clusterInfo.KnownNodes != nil {
			clusterAttrs["known_nodes"] = *clusterInfo.KnownNodes
		}
		if clusterInfo.Size != nil {
			clusterAttrs["cluster_size"] = *clusterInfo.Size
		}
		slots := map[string]any{"expected_total": 16384}
		if clusterInfo.SlotsAssigned != nil {
			slots["assigned"] = *clusterInfo.SlotsAssigned
		}
		if clusterInfo.SlotsOK != nil {
			slots["ok"] = *clusterInfo.SlotsOK
		}
		if clusterInfo.SlotsPFail != nil {
			slots["pfail"] = *clusterInfo.SlotsPFail
		}
		if clusterInfo.SlotsFail != nil {
			slots["fail"] = *clusterInfo.SlotsFail
		}
		if clusterInfo.SlotsAssigned != nil && clusterInfo.SlotsOK != nil && clusterInfo.SlotsPFail != nil && clusterInfo.SlotsFail != nil {
			slots["complete"] = *clusterInfo.SlotsAssigned == 16384 && *clusterInfo.SlotsOK == 16384 && *clusterInfo.SlotsPFail == 0 && *clusterInfo.SlotsFail == 0
		}
		clusterAttrs["slots"] = slots
	}
	if nodesObserved {
		clusterAttrs["observed_master_count"] = masters
		clusterAttrs["observed_replica_count"] = replicas
	}
	clusterID := c.upsertCluster(ref, clusterAttrs)

	if nodesObserved {
		for _, node := range nodes {
			instanceID := "redis-instance:" + node.NodeRef
			c.addRelation("service_cluster_member", clusterID, instanceID, nodesEvidence)
			if node.Role == "replica" && node.MasterRef != "" {
				if _, exists := nodeByRef[node.MasterRef]; !exists {
					c.degrade("missing_master_node")
				}
			}
		}
		for _, master := range nodes {
			if master.Role != "master" {
				continue
			}
			masterID := "redis-instance:" + master.NodeRef
			replicaRefs := []string{}
			for _, replica := range nodes {
				if replica.Role != "replica" || replica.MasterRef != master.NodeRef {
					continue
				}
				replicaID := "redis-instance:" + replica.NodeRef
				replicaRefs = append(replicaRefs, replica.NodeRef)
				c.addRelation("service_replication", masterID, replicaID, nodesEvidence)
			}
			shardID := c.upsertShard(ref, master.NodeRef, map[string]any{
				"slot_ranges":  master.SlotRanges,
				"slot_count":   master.SlotCount,
				"replica_refs": replicaRefs,
			})
			c.addRelation("service_cluster_shard", clusterID, shardID, nodesEvidence)
			c.addRelation("service_shard_master", shardID, masterID, nodesEvidence)
			for _, replicaRef := range replicaRefs {
				c.addRelation("service_shard_replica", shardID, "redis-instance:"+replicaRef, nodesEvidence)
			}
		}
	}
	_ = clusterInfoEvidence
}
