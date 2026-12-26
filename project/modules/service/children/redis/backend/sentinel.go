package backend

import (
	"errors"
	"net"
	"net/url"
	"strconv"
	"strings"
)

func firstReason(reasons []string, fallback string) string {
	if len(reasons) > 0 {
		return reasons[0]
	}
	return fallback
}

func (c *collector) collectSentinel() {
	masterName := strings.TrimSpace(c.input.MasterName)
	if masterName == "" {
		c.unavailable("missing_field")
		return
	}
	if !ValidMasterName(masterName) {
		c.unavailable("invalid_master_name")
		return
	}
	endpoints := c.input.Endpoints
	single := len(endpoints) == 1
	if len(endpoints) == 0 {
		if strings.TrimSpace(c.input.Target) == "" && len(c.input.Responses) == 0 {
			c.unavailable("missing_field")
			return
		}
		endpoints = []EndpointInput{{
			Target:            c.input.Target,
			TargetID:          c.input.TargetID,
			SentinelResponses: c.input.Responses,
		}}
		single = true
	}
	if c.h.maxEndpoints > 0 && len(endpoints) > c.h.maxEndpoints {
		endpoints = endpoints[:c.h.maxEndpoints]
		c.degrade("endpoint_limit_exceeded")
	}
	observed := 0
	for _, endpoint := range endpoints {
		if c.unavailableReason != "" {
			break
		}
		if c.processSentinelEndpoint(endpoint, single, masterName) {
			observed++
		}
	}
	if observed == 0 && c.unavailableReason == "" {
		c.unavailable(firstReason(c.reasons, "unreachable"))
	}
}

func endpointHost(raw string) (host string, hintPort int, ok bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", 0, false
	}
	if strings.Contains(raw, "://") {
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Host == "" {
			return "", 0, false
		}
		raw = parsed.Host
	}
	if h, p, err := net.SplitHostPort(raw); err == nil {
		port, convErr := strconv.Atoi(p)
		if convErr != nil || port <= 0 || port > 65535 {
			return "", 0, false
		}
		host = strings.Trim(h, "[]")
		return host, port, host != ""
	}
	if strings.Contains(raw, ":") {
		return "", 0, false
	}
	return raw, 0, true
}

func (c *collector) processSentinelEndpoint(ep EndpointInput, singleEndpoint bool, masterName string) bool {
	host, hintPort, hostOK := endpointHost(ep.Target)
	sentinelPort := ep.SentinelPort
	if sentinelPort <= 0 || sentinelPort > 65535 {
		sentinelPort = 26379
	}
	cachePort := ep.CachePort
	if cachePort <= 0 || cachePort > 65535 {
		if hintPort > 0 {
			cachePort = hintPort
		} else {
			cachePort = 6379
		}
	}
	sentDial, cacheDial := "", ""
	sentRef, cacheRef := "", ""
	if hostOK {
		sentDial = net.JoinHostPort(host, strconv.Itoa(sentinelPort))
		cacheDial = net.JoinHostPort(host, strconv.Itoa(cachePort))
		sentRef = AddrRef(host, sentinelPort)
		cacheRef = AddrRef(host, cachePort)
	} else if alias := strings.TrimSpace(ep.TargetID); alias != "" {
		sentRef = TargetRef(alias + ":sentinel")
		cacheRef = TargetRef(alias + ":cache")
	} else {
		c.degrade("missing_field")
		return false
	}

	sentinelSnap := normalizeResponses(ep.SentinelResponses)
	if sentinelSnap == nil && singleEndpoint && len(c.input.Responses) > 0 {
		sentinelSnap = normalizeResponses(c.input.Responses)
	}
	cacheSnap := normalizeResponses(ep.CacheResponses)
	snapshotEndpoint := sentinelSnap != nil || cacheSnap != nil
	if snapshotEndpoint && sentinelSnap == nil {
		sentinelSnap = map[string]string{}
	}

	sentinelConfirmed := false
	roleIsSentinel := false
	masterEvidence, replicasEvidence := "", ""
	if value, err := c.fetch(sentDial, pingCommand(), sentinelSnap); err != nil {
		if !errors.Is(err, errSnapshotMissing) {
			if c.handleFetchError(err, false) {
				return false
			}
			if errors.Is(err, ErrTimeout) || errors.Is(err, ErrUnreachable) || errors.Is(err, errExecutorUnavailable) {
				return false
			}
		}
	} else if text, ok := replyText(value); ok && strings.EqualFold(strings.TrimSpace(text), "PONG") {
		c.addEvidence(sentRef, "PING", map[string]any{"pong": true})
	}

	if value, err := c.fetch(sentDial, roleCommand(), sentinelSnap); err != nil {
		if !errors.Is(err, errSnapshotMissing) {
			if c.handleFetchError(err, false) {
				return false
			}
			if errors.Is(err, ErrTimeout) || errors.Is(err, ErrUnreachable) || errors.Is(err, errExecutorUnavailable) {
				return false
			}
		}
	} else if parsed, parseErr := ParseRole(value); parseErr != nil {
		c.degrade("malformed_response")
	} else {
		c.addEvidence(sentRef, "ROLE", map[string]any{"role": parsed.Role})
		switch parsed.Role {
		case "sentinel":
			roleIsSentinel = true
			sentinelConfirmed = true
		case "master", "replica":
			c.degrade("role_not_sentinel")
		}
	}

	var masterView *SentinelMasterView
	masterCmd, _ := sentinelCommand("master", masterName)
	if value, err := c.fetch(sentDial, masterCmd, sentinelSnap); err != nil {
		if errors.Is(err, errSnapshotMissing) {
			c.degrade("missing_response")
		} else {
			if c.handleFetchError(err, false) {
				return false
			}
			if errors.Is(err, ErrTimeout) || errors.Is(err, ErrUnreachable) || errors.Is(err, errExecutorUnavailable) {
				return false
			}
		}
	} else if view, parseErr := ParseSentinelMaster(value); parseErr != nil {
		c.degrade("malformed_response")
	} else {
		masterView = &view
		sentinelConfirmed = true
		if len(view.Missing) > 0 {
			c.degrade("missing_field")
		}
		fields := map[string]any{}
		if len(view.Flags) > 0 {
			fields["flags"] = view.Flags
		}
		if view.RoleReported != "" {
			fields["role_reported"] = view.RoleReported
		}
		if view.Quorum != nil {
			fields["quorum"] = *view.Quorum
		}
		if view.NumSlaves != nil {
			fields["num_slaves"] = *view.NumSlaves
		}
		if view.NumOtherSentinels != nil {
			fields["num_other_sentinels"] = *view.NumOtherSentinels
		}
		masterEvidence = c.addEvidence(sentRef, masterCmd.String(), fields)
	}

	var replicaViews []SentinelReplicaView
	replicasCmd, _ := sentinelCommand("replicas", masterName)
	if value, err := c.fetch(sentDial, replicasCmd, sentinelSnap); err != nil {
		if errors.Is(err, errSnapshotMissing) {
			c.degrade("missing_response")
		} else {
			if c.handleFetchError(err, false) {
				return false
			}
			if errors.Is(err, ErrTimeout) || errors.Is(err, ErrUnreachable) || errors.Is(err, errExecutorUnavailable) {
				return false
			}
		}
	} else if parsed, parseErr := ParseSentinelReplicas(value); parseErr != nil {
		c.degrade("malformed_response")
	} else {
		replicaViews = parsed
		sentinelConfirmed = true
		up, down := 0, 0
		for _, replica := range parsed {
			switch replica.MasterLinkStatus {
			case "up":
				up++
			case "down":
				down++
			}
		}
		replicasEvidence = c.addEvidence(sentRef, replicasCmd.String(), map[string]any{
			"replica_count": len(parsed),
			"link_up":       up,
			"link_down":     down,
		})
	}

	var peerViews []SentinelPeerView
	peersParsed := false
	sentinelsCmd, _ := sentinelCommand("sentinels", masterName)
	if value, err := c.fetch(sentDial, sentinelsCmd, sentinelSnap); err != nil {
		if errors.Is(err, errSnapshotMissing) {
			c.degrade("missing_response")
		} else {
			if c.handleFetchError(err, false) {
				return false
			}
			if errors.Is(err, ErrTimeout) || errors.Is(err, ErrUnreachable) || errors.Is(err, errExecutorUnavailable) {
				return false
			}
		}
	} else if parsed, parseErr := ParseSentinelSentinels(value); parseErr != nil {
		c.degrade("malformed_response")
	} else {
		peerViews = parsed
		peersParsed = true
		sentinelConfirmed = true
		c.addEvidence(sentRef, sentinelsCmd.String(), map[string]any{"other_sentinels": len(parsed)})
	}

	addrCmd, _ := sentinelCommand("get-master-addr-by-name", masterName)
	addrRef := ""
	if value, err := c.fetch(sentDial, addrCmd, sentinelSnap); err == nil {
		if parsedRef, _, parseErr := ParseSentinelMasterAddr(value); parseErr != nil {
			c.degrade("malformed_response")
		} else {
			addrRef = parsedRef
			c.addEvidence(sentRef, addrCmd.String(), map[string]any{"master_ref": parsedRef})
		}
	} else if !errors.Is(err, errSnapshotMissing) {
		if c.handleFetchError(err, false) {
			return false
		}
	}

	if !sentinelConfirmed && !roleIsSentinel {
		return false
	}

	sentinelAttrs := map[string]any{}
	masterID := ""
	if masterView != nil {
		role := roleFromFlags(masterView.Flags, masterView.RoleReported)
		if role != "master" {
			role = "unknown"
			c.degrade("unknown_role")
		}
		if masterView.MasterRef != "" {
			masterAttrs := map[string]any{}
			if len(masterView.Flags) > 0 {
				masterAttrs["flags"] = masterView.Flags
			}
			if masterView.RoleReported != "" {
				masterAttrs["role_reported"] = masterView.RoleReported
			}
			if masterView.Quorum != nil {
				masterAttrs["quorum"] = *masterView.Quorum
				sentinelAttrs["quorum"] = *masterView.Quorum
			}
			if masterView.NumSlaves != nil {
				masterAttrs["num_slaves"] = *masterView.NumSlaves
			}
			if masterView.NumOtherSentinels != nil {
				masterAttrs["num_other_sentinels"] = *masterView.NumOtherSentinels
				sentinelAttrs["num_other_sentinels"] = *masterView.NumOtherSentinels
			}
			masterID = c.upsertInstance(masterView.MasterRef, masterView.Port, "sentinel", role, masterAttrs)
			sentinelAttrs["master_ref"] = masterView.MasterRef
		}
	}

	replicaRefs := []string{}
	seenReplicaRefs := map[string]bool{}
	for _, replica := range replicaViews {
		if len(replica.Missing) > 0 {
			c.degrade("missing_field")
		}
		if replica.Ref == "" || seenReplicaRefs[replica.Ref] {
			continue
		}
		seenReplicaRefs[replica.Ref] = true
		role := roleFromFlags(replica.Flags, replica.RoleReported)
		if role != "replica" {
			if role == "master" {
				c.degrade("role_conflict")
			}
			role = "unknown"
			c.degrade("unknown_role")
		}
		replicaAttrs := map[string]any{}
		if len(replica.Flags) > 0 {
			replicaAttrs["flags"] = replica.Flags
		}
		if replica.RoleReported != "" {
			replicaAttrs["role_reported"] = replica.RoleReported
		}
		if replica.MasterLinkStatus != "" {
			replicaAttrs["master_link_status"] = replica.MasterLinkStatus
		}
		if replica.MasterLinkDownTime != nil {
			replicaAttrs["master_link_down_time"] = *replica.MasterLinkDownTime
		}
		if replica.ReplicaOffset != nil {
			replicaAttrs["replica_offset"] = *replica.ReplicaOffset
		}
		if replica.ReplicaPriority != nil {
			replicaAttrs["replica_priority"] = *replica.ReplicaPriority
		}
		replicaID := c.upsertInstance(replica.Ref, replica.Port, "sentinel", role, replicaAttrs)
		replicaRefs = append(replicaRefs, replica.Ref)
		if masterID != "" {
			c.addRelation("service_replication", masterID, replicaID, masterEvidence, replicasEvidence)
		}
	}
	if len(replicaRefs) > 0 {
		sentinelAttrs["replica_refs"] = replicaRefs
	}

	peerRefs := []string{}
	seenPeers := map[string]bool{}
	for _, peer := range peerViews {
		if len(peer.Missing) > 0 {
			c.degrade("missing_field")
		}
		if peer.Ref != "" && !seenPeers[peer.Ref] {
			seenPeers[peer.Ref] = true
			peerRefs = append(peerRefs, peer.Ref)
		}
	}
	if peersParsed {
		sentinelAttrs["other_sentinels"] = len(peerViews)
	}
	if len(peerRefs) > 0 {
		sentinelAttrs["other_sentinel_refs"] = peerRefs
	}
	if masterView != nil && masterView.NumOtherSentinels != nil && peersParsed && *masterView.NumOtherSentinels != len(peerViews) {
		c.degrade("other_sentinel_count_mismatch")
	}
	if addrRef != "" && masterView != nil && masterView.MasterRef != "" && addrRef != masterView.MasterRef {
		c.degrade("master_address_mismatch")
	}

	sentinelID := c.upsertSentinel(sentRef, sentinelPort, sentinelAttrs)
	if masterID != "" {
		c.addRelation("service_sentinel_monitor", sentinelID, masterID, masterEvidence)
	}
	for _, replicaRef := range replicaRefs {
		c.addRelation("service_sentinel_observes", sentinelID, "redis-instance:"+replicaRef, replicasEvidence)
	}

	if cacheSnap != nil || (!snapshotEndpoint && c.h.runner != nil) {
		c.collectSentinelCache(cacheDial, cacheRef, cachePort, cacheSnap, masterView, replicaViews)
	}
	return true
}

func (c *collector) collectSentinelCache(dial, cacheRef string, cachePort int, snapshot map[string]string, masterView *SentinelMasterView, replicaViews []SentinelReplicaView) {
	if cacheRef == "" {
		return
	}
	fetch := func(command Command) (respValue, bool) {
		if err := c.ctx.Err(); err != nil {
			c.degrade(reasonForError(normalizeTransportError(c.ctx, err)))
			return respValue{}, false
		}
		value, err := c.fetch(dial, command, snapshot)
		if err != nil {
			if errors.Is(err, errSnapshotMissing) {
				c.degrade("missing_response")
				return respValue{}, false
			}
			if c.handleFetchError(err, false) {
				return respValue{}, false
			}
			return respValue{}, false
		}
		return value, true
	}

	roleView := RoleView{Role: "unknown"}
	roleEvidence := ""
	if value, ok := fetch(roleCommand()); ok {
		if parsed, parseErr := ParseRole(value); parseErr != nil {
			c.degrade("malformed_response")
		} else {
			roleView = parsed
			roleEvidence = c.addEvidence(cacheRef, "ROLE", map[string]any{"role": parsed.Role})
			if parsed.Role == "sentinel" {
				c.degrade("role_not_cache")
				return
			}
		}
	}

	server := ServerInfoView{}
	infoServer, _ := infoCommand("server")
	if value, ok := fetch(infoServer); ok {
		if info, infoOK := parseInfoValue(value); !infoOK {
			c.degrade("malformed_response")
		} else {
			server = ParseServerInfo(info)
			if len(server.Missing) > 0 {
				c.degrade("missing_field")
			}
			if server.RedisMode != "" && server.RedisMode != "standalone" && server.RedisMode != "sentinel" {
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
			c.addEvidence(cacheRef, infoServer.String(), fields)
		}
	}

	repl := ReplicationView{Role: "unknown"}
	infoReplication, _ := infoCommand("replication")
	replEvidence := ""
	if value, ok := fetch(infoReplication); ok {
		if info, infoOK := parseInfoValue(value); !infoOK {
			c.degrade("malformed_response")
		} else {
			repl = ParseReplicationInfo(info)
			if len(repl.Missing) > 0 {
				c.degrade("missing_field")
			}
			if repl.Role == "master" && repl.ConnectedSlaves == nil {
				c.degrade("missing_field")
			}
			if repl.Role == "replica" && repl.MasterLinkStatus == "" {
				c.degrade("missing_field")
			}
			replEvidence = c.addEvidence(cacheRef, infoReplication.String(), replicationEvidenceFields(repl))
		}
	}

	keyspace := KeyspaceView{Databases: []KeyspaceDB{}}
	keyspaceObserved := false
	infoKeyspace, _ := infoCommand("keyspace")
	if value, ok := fetch(infoKeyspace); ok {
		if info, infoOK := parseInfoValue(value); !infoOK {
			c.degrade("malformed_response")
		} else {
			keyspace = ParseKeyspaceInfo(info)
			keyspaceObserved = true
			if keyspace.Malformed > 0 {
				c.degrade("missing_field")
			}
			c.addEvidence(cacheRef, infoKeyspace.String(), map[string]any{"databases": keyspace.Databases})
		}
	}

	role := repl.Role
	if role == "unknown" && roleView.Role != "unknown" {
		role = roleView.Role
	}
	if roleView.Role != "unknown" && repl.Role != "unknown" && roleView.Role != repl.Role {
		c.degrade("role_conflict")
	}
	if role == "unknown" {
		c.degrade("unknown_role")
	}

	attrs := map[string]any{}
	if server.RedisVersion != "" {
		attrs["version"] = server.RedisVersion
	}
	if server.RedisMode != "" {
		attrs["redis_mode"] = server.RedisMode
	}
	mergeReplicationAttrs(attrs, repl)
	if keyspaceObserved {
		attrs["keyspace"] = keyspace
	}
	known := masterView != nil && masterView.MasterRef == cacheRef
	for _, replica := range replicaViews {
		if replica.Ref == cacheRef {
			known = true
		}
	}
	if !known {
		attrs["membership"] = "not_reported_by_sentinel"
	}
	instanceID := c.upsertInstance(cacheRef, cachePort, "sentinel", role, attrs)

	if role == "master" {
		seen := map[string]bool{}
		for _, link := range append(repl.ReplicaLinks, roleView.Replicas...) {
			if !validReplicaLink(link) {
				c.degrade("missing_field")
				continue
			}
			if seen[link.Ref] {
				continue
			}
			seen[link.Ref] = true
			replicaID := c.upsertInstance(link.Ref, link.Port, "sentinel", "replica", map[string]any{"observed_via": "master_replication"})
			c.addRelation("service_replication", instanceID, replicaID, replEvidence, roleEvidence)
		}
	}
	if role == "replica" {
		masterRef := repl.MasterRef
		if masterRef == nil && repl.Role != "replica" {
			// Do not guess a master address. Only when replication INFO did not
			// identify a replica at all may an explicit ROLE reply supply it.
			masterRef = roleView.MasterRef
		}
		if masterRef != nil && *masterRef != "" {
			if masterView != nil && masterView.MasterRef != "" && masterView.MasterRef != *masterRef {
				c.degrade("master_mismatch")
			}
			c.addRelation("service_replication", "redis-instance:"+*masterRef, instanceID, replEvidence, roleEvidence)
		}
	}
}
