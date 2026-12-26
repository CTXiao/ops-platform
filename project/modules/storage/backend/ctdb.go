package backend

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type ctdbStatusSnapshot struct {
	ClusterID string             `json:"cluster_id"`
	Version   string             `json:"version"`
	Release   string             `json:"release"`
	Quorate   json.RawMessage    `json:"quorate"`
	Quorum    json.RawMessage    `json:"quorum"`
	Nodes     []ctdbNodeSnapshot `json:"nodes"`
}

type ctdbNodeSnapshot struct {
	UUID  string `json:"uuid"`
	PNN   *int   `json:"pnn"`
	Role  string `json:"role"`
	State string `json:"state"`
}

type ctdbNodeParsed struct {
	key   string
	role  string
	state string
}

type ctdbParsed struct {
	query         string
	evidenceID    string
	observedAt    string
	clusterID     string
	version       string
	release       string
	quorum        string
	nodes         []ctdbNodeParsed
	rawNodeCount  int
	partialReason string
}

func (c *collector) parseCTDBSnapshot(query string, obs resolvedObservation, strictHeader bool) (ctdbParsed, bool) {
	if !obs.usable() {
		return ctdbParsed{}, false
	}
	var raw ctdbStatusSnapshot
	if !decodePayload(obs.payload, &raw) {
		c.degrade(query, StatusUnknown, "malformed_payload")
		return ctdbParsed{}, false
	}
	if raw.Nodes == nil {
		c.degrade(query, StatusUnknown, "missing_fields")
		return ctdbParsed{}, false
	}
	parsed := ctdbParsed{
		query:        query,
		evidenceID:   obs.evidenceID,
		observedAt:   obs.observedAt,
		clusterID:    strings.TrimSpace(raw.ClusterID),
		quorum:       "unknown",
		rawNodeCount: len(raw.Nodes),
	}
	notePartial := func(reason string) {
		if parsed.partialReason == "" {
			parsed.partialReason = reason
		}
	}
	version, versionOK := safeVersion(raw.Version)
	release, releaseOK := safeVersion(raw.Release)
	parsed.version, parsed.release = version, release
	if strictHeader {
		if !versionOK || !releaseOK {
			notePartial("missing_fields")
		}
	} else {
		if strings.TrimSpace(raw.Version) != "" && !versionOK {
			notePartial("partial_payload")
		}
		if strings.TrimSpace(raw.Release) != "" && !releaseOK {
			notePartial("partial_payload")
		}
	}
	quorum := normalizeQuorum(raw.Quorum)
	if quorum == "unknown" {
		quorum = normalizeQuorum(raw.Quorate)
	}
	parsed.quorum = quorum
	if strictHeader && quorum == "unknown" {
		notePartial("missing_fields")
	}
	nodes := raw.Nodes
	if len(nodes) > c.maxEntities {
		nodes = nodes[:c.maxEntities]
		notePartial("limit_exceeded")
	}
	for _, node := range nodes {
		key := ""
		if node.PNN != nil && *node.PNN >= 0 {
			key = fmt.Sprintf("pnn:%d", *node.PNN)
		} else if uuid := strings.TrimSpace(node.UUID); uuid != "" {
			key = "uuid:" + uuid
		}
		if key == "" {
			notePartial("missing_fields")
			continue
		}
		role := normalizeCTDBRole(node.Role)
		if strictHeader && role == "unknown" {
			notePartial("missing_fields")
		}
		state := normalizeCTDBState(node.State)
		if state == "unknown" {
			notePartial("missing_fields")
		}
		parsed.nodes = append(parsed.nodes, ctdbNodeParsed{key: key, role: role, state: state})
	}
	return parsed, true
}

type ctdbMergedNode struct {
	key         string
	role        string
	state       string
	evidenceIDs []string
	observedAt  string
}

// applyCTDB merges ctdb.status and ctdb.nodestatus into one cluster object and
// a deduplicated node set. Roles come from status; node state is taken from
// nodestatus when present. Missing answers never create guessed members.
func (c *collector) applyCTDB(statusObs, nodeObs resolvedObservation) {
	status, statusOK := c.parseCTDBSnapshot(QueryCTDBStatus, statusObs, true)
	node, nodeOK := c.parseCTDBSnapshot(QueryCTDBNodestatus, nodeObs, false)
	if statusOK && nodeOK && status.clusterID != "" && node.clusterID != "" && status.clusterID != node.clusterID {
		c.degrade(QueryCTDBNodestatus, StatusUnknown, "source_mismatch")
		nodeOK = false
		node = ctdbParsed{}
	}
	if !statusOK && !nodeOK {
		return
	}

	clusterRaw := ""
	if statusOK && status.clusterID != "" {
		clusterRaw = status.clusterID
	} else if nodeOK && node.clusterID != "" {
		clusterRaw = node.clusterID
	}
	version := "unknown"
	release := "unknown"
	if statusOK && status.version != "unknown" {
		version = status.version
	} else if nodeOK && node.version != "unknown" {
		version = node.version
	}
	if statusOK && status.release != "unknown" {
		release = status.release
	} else if nodeOK && node.release != "unknown" {
		release = node.release
	}
	quorum := "unknown"
	if statusOK && status.quorum != "unknown" {
		quorum = status.quorum
	} else if nodeOK && node.quorum != "unknown" {
		quorum = node.quorum
	}

	merged := map[string]*ctdbMergedNode{}
	order := make([]string, 0)
	touch := func(key string) *ctdbMergedNode {
		if existing, ok := merged[key]; ok {
			return existing
		}
		entry := &ctdbMergedNode{key: key, role: "unknown", state: "unknown"}
		merged[key] = entry
		order = append(order, key)
		return entry
	}
	total := 0
	if statusOK {
		if status.rawNodeCount > total {
			total = status.rawNodeCount
		}
		for _, parsedNode := range status.nodes {
			entry := touch(parsedNode.key)
			entry.evidenceIDs = append(entry.evidenceIDs, status.evidenceID)
			entry.observedAt = status.observedAt
			if parsedNode.role != "unknown" {
				entry.role = parsedNode.role
			}
			if parsedNode.state != "unknown" {
				entry.state = parsedNode.state
			}
		}
	}
	if nodeOK {
		if node.rawNodeCount > total {
			total = node.rawNodeCount
		}
		for _, parsedNode := range node.nodes {
			entry := touch(parsedNode.key)
			entry.evidenceIDs = append(entry.evidenceIDs, node.evidenceID)
			if entry.observedAt == "" {
				entry.observedAt = node.observedAt
			}
			if parsedNode.role != "unknown" && entry.role == "unknown" {
				entry.role = parsedNode.role
			}
			if parsedNode.state != "unknown" {
				entry.state = parsedNode.state
			}
		}
	}

	if clusterRaw == "" {
		if len(order) == 0 {
			if statusOK {
				c.degrade(QueryCTDBStatus, StatusUnknown, "missing_fields")
			}
			if nodeOK {
				c.degrade(QueryCTDBNodestatus, StatusUnknown, "missing_fields")
			}
			return
		}
		keys := append([]string(nil), order...)
		sort.Strings(keys)
		clusterRaw = "nodes:" + strings.Join(keys, ",")
	}
	clusterRef := opaqueRef("ctdbcluster", clusterRaw)
	clusterObjID := objectID(ObjectTypeCTDBCluster, clusterRef)

	okCount, unhealthyCount := 0, 0
	for _, key := range order {
		entry := merged[key]
		nodeRef := opaqueRef("ctdbnode", clusterRef+"|"+key)
		nodeObjID := objectID(ObjectTypeCTDBNode, nodeRef)
		switch entry.state {
		case "ok":
			okCount++
		case "unhealthy":
			unhealthyCount++
		}
		nodeSource := QueryCTDBNodestatus
		if statusOK && containsString(entry.evidenceIDs, status.evidenceID) {
			nodeSource = QueryCTDBStatus
		}
		c.addObject(Object{
			Type:        ObjectTypeCTDBNode,
			ID:          nodeObjID,
			Identity:    nodeRef,
			ProjectID:   c.projectID,
			Source:      nodeSource,
			EvidenceIDs: sortedUniqueStrings(entry.evidenceIDs),
			ObservedAt:  entry.observedAt,
			Static:      CTDBNodeStatic{Component: "ctdb", PlatformVersion: version},
			Dynamic:     CTDBNodeDynamic{Role: entry.role, State: entry.state},
		})
		c.addRelation(RelationContains, clusterObjID, nodeObjID, entry.evidenceIDs...)
	}
	unknownCount := total - okCount - unhealthyCount
	if unknownCount < 0 {
		unknownCount = 0
	}
	health := "unknown"
	switch {
	case quorum == "not_quorate" || unhealthyCount > 0:
		health = "degraded"
	case quorum == "quorate" && total > 0 && okCount == total && unhealthyCount == 0:
		health = "healthy"
	}
	clusterEvidence := make([]string, 0, 2)
	clusterSource := ""
	clusterObservedAt := ""
	if statusOK {
		clusterEvidence = append(clusterEvidence, status.evidenceID)
		clusterSource = QueryCTDBStatus
		clusterObservedAt = status.observedAt
	}
	if nodeOK {
		clusterEvidence = append(clusterEvidence, node.evidenceID)
		if clusterSource == "" {
			clusterSource = QueryCTDBNodestatus
			clusterObservedAt = node.observedAt
		}
	}
	c.addObject(Object{
		Type:        ObjectTypeCTDBCluster,
		ID:          clusterObjID,
		Identity:    clusterRef,
		ProjectID:   c.projectID,
		Source:      clusterSource,
		EvidenceIDs: sortedUniqueStrings(clusterEvidence),
		ObservedAt:  clusterObservedAt,
		Static:      CTDBClusterStatic{Component: "ctdb", PlatformVersion: version, ReleaseVersion: release},
		Dynamic: CTDBClusterDynamic{
			Quorum: quorum,
			Health: health,
			Nodes:  &CTDBNodeSummary{Total: total, OK: okCount, Unhealthy: unhealthyCount, Unknown: unknownCount},
		},
	})
	if statusOK && status.partialReason != "" {
		c.markPartial(QueryCTDBStatus, status.partialReason)
	}
	if nodeOK && node.partialReason != "" {
		c.markPartial(QueryCTDBNodestatus, node.partialReason)
	}
}
