package backend

import (
	"encoding/json"
	"sort"
	"strings"
)

type glusterClusterBinding struct {
	ref string
}

type glusterPeerStatusSnapshot struct {
	ClusterID string                `json:"cluster_id"`
	Version   string                `json:"version"`
	Release   string                `json:"release"`
	Quorum    json.RawMessage       `json:"quorum"`
	Peers     []glusterPeerSnapshot `json:"peers"`
}

type glusterPeerSnapshot struct {
	UUID  string `json:"uuid"`
	State string `json:"state"`
}

type glusterVolumeListSnapshot struct {
	ClusterID string                  `json:"cluster_id"`
	Version   string                  `json:"version"`
	Release   string                  `json:"release"`
	Volumes   []glusterVolumeSnapshot `json:"volumes"`
}

type glusterVolumeSnapshot struct {
	UUID            string                 `json:"uuid"`
	Name            string                 `json:"name"`
	Type            string                 `json:"type"`
	Status          string                 `json:"status"`
	ReplicaCount    *int                   `json:"replica_count"`
	DisperseCount   *int                   `json:"disperse_count"`
	RedundancyCount *int                   `json:"redundancy_count"`
	NumBricks       *int                   `json:"num_bricks"`
	Bricks          []glusterBrickSnapshot `json:"bricks"`
}

type glusterBrickSnapshot struct {
	UUID   string `json:"uuid"`
	Path   string `json:"path"`
	Status string `json:"status"`
}

func decodePayload(payload []byte, target any) bool {
	if len(payload) == 0 {
		return false
	}
	return json.Unmarshal(payload, target) == nil
}

func cleanCount(value *int) (*int, bool) {
	if value == nil || *value < 0 {
		return nil, false
	}
	return intPtr(*value), true
}

// applyGlusterPeers normalizes gluster.peer.list. Cluster identity comes only
// from the observed cluster identifier or the observed peer UUID set; peer
// hostnames and addresses are never read into output models.
func (c *collector) applyGlusterPeers(obs resolvedObservation) glusterClusterBinding {
	query := QueryGlusterPeerList
	if !obs.usable() {
		return glusterClusterBinding{}
	}
	var raw glusterPeerStatusSnapshot
	if !decodePayload(obs.payload, &raw) {
		c.degrade(query, StatusUnknown, "malformed_payload")
		return glusterClusterBinding{}
	}
	raw.ClusterID = strings.TrimSpace(raw.ClusterID)
	clusterRef := ""
	if raw.ClusterID != "" {
		clusterRef = opaqueRef("cluster", raw.ClusterID)
	} else {
		uuids := make([]string, 0, len(raw.Peers))
		for _, peer := range raw.Peers {
			if uuid := strings.TrimSpace(peer.UUID); uuid != "" {
				uuids = append(uuids, uuid)
			}
		}
		if len(uuids) > 0 {
			sort.Strings(uuids)
			clusterRef = opaqueRef("cluster", "peers:"+strings.Join(uuids, ","))
		}
	}
	if clusterRef == "" {
		c.degrade(query, StatusUnknown, "missing_fields")
		return glusterClusterBinding{}
	}

	partialReason := ""
	notePartial := func(reason string) {
		if partialReason == "" {
			partialReason = reason
		}
	}
	version, versionOK := safeVersion(raw.Version)
	release, releaseOK := safeVersion(raw.Release)
	if !versionOK || !releaseOK {
		notePartial("missing_fields")
	}
	quorum := normalizeQuorum(raw.Quorum)
	if quorum == "unknown" {
		notePartial("missing_fields")
	}
	peersMissing := raw.Peers == nil
	if peersMissing {
		notePartial("missing_fields")
	}
	rawPeerCount := len(raw.Peers)
	if rawPeerCount > c.maxEntities {
		raw.Peers = raw.Peers[:c.maxEntities]
		notePartial("limit_exceeded")
	}

	clusterObjID := objectID(ObjectTypeGlusterCluster, clusterRef)
	summary := &PeerSummary{Total: rawPeerCount}
	if peersMissing {
		summary = nil
	}
	for _, peer := range raw.Peers {
		uuid := strings.TrimSpace(peer.UUID)
		if uuid == "" {
			notePartial("missing_fields")
			if summary != nil {
				summary.Unknown++
			}
			continue
		}
		state := normalizePeerState(peer.State)
		if state == "unknown" {
			notePartial("missing_fields")
		}
		peerRef := opaqueRef("peer", clusterRef+"|"+uuid)
		peerObjID := objectID(ObjectTypeGlusterPeer, peerRef)
		c.addObject(Object{
			Type:        ObjectTypeGlusterPeer,
			ID:          peerObjID,
			Identity:    peerRef,
			ProjectID:   c.projectID,
			Source:      query,
			EvidenceIDs: []string{obs.evidenceID},
			ObservedAt:  obs.observedAt,
			Static:      PeerStatic{Component: "gluster", PlatformVersion: version},
			Dynamic:     PeerDynamic{State: state},
		})
		c.addRelation(RelationContains, clusterObjID, peerObjID, obs.evidenceID)
		if summary != nil {
			switch state {
			case "connected":
				summary.Connected++
			case "disconnected":
				summary.Disconnected++
			default:
				summary.Unknown++
			}
		}
	}

	if summary != nil && rawPeerCount > len(raw.Peers) {
		summary.Unknown += rawPeerCount - len(raw.Peers)
	}
	health := "unknown"
	switch {
	case quorum == "not_quorate" || (summary != nil && summary.Disconnected > 0):
		health = "degraded"
	case quorum == "quorate" && summary != nil && summary.Unknown == 0:
		health = "healthy"
	}
	c.addObject(Object{
		Type:        ObjectTypeGlusterCluster,
		ID:          clusterObjID,
		Identity:    clusterRef,
		ProjectID:   c.projectID,
		Source:      query,
		EvidenceIDs: []string{obs.evidenceID},
		ObservedAt:  obs.observedAt,
		Static:      ClusterStatic{Component: "gluster", PlatformVersion: version, ReleaseVersion: release},
		Dynamic:     ClusterDynamic{Quorum: quorum, Health: health, Peers: summary},
	})
	if partialReason != "" {
		c.markPartial(query, partialReason)
	}
	return glusterClusterBinding{ref: clusterRef}
}

// applyGlusterVolumes normalizes gluster.volume.list. Brick paths and hosts
// are only used as hash inputs for opaque references and never emitted.
func (c *collector) applyGlusterVolumes(obs resolvedObservation, peer glusterClusterBinding) {
	query := QueryGlusterVolumeList
	if !obs.usable() {
		return
	}
	var raw glusterVolumeListSnapshot
	if !decodePayload(obs.payload, &raw) {
		c.degrade(query, StatusUnknown, "malformed_payload")
		return
	}
	if raw.Volumes == nil {
		c.degrade(query, StatusUnknown, "missing_fields")
		return
	}
	partialReason := ""
	notePartial := func(reason string) {
		if partialReason == "" {
			partialReason = reason
		}
	}
	version, versionOK := safeVersion(raw.Version)
	release, releaseOK := safeVersion(raw.Release)
	if !versionOK || !releaseOK {
		notePartial("missing_fields")
	}

	explicitRef := ""
	if clusterID := strings.TrimSpace(raw.ClusterID); clusterID != "" {
		explicitRef = opaqueRef("cluster", clusterID)
	}
	scope := ""
	linked := false
	switch {
	case explicitRef != "" && peer.ref != "" && explicitRef == peer.ref:
		linked = true
		scope = peer.ref
	case explicitRef != "":
		scope = explicitRef
	case peer.ref != "":
		linked = true
		scope = peer.ref
	default:
		scope = opaqueRef("cluster", "unscoped")
	}

	if len(raw.Volumes) > c.maxEntities {
		raw.Volumes = raw.Volumes[:c.maxEntities]
		notePartial("limit_exceeded")
	}
	for _, volume := range raw.Volumes {
		key := strings.TrimSpace(volume.UUID)
		if key == "" {
			key = strings.TrimSpace(volume.Name)
		}
		if key == "" {
			notePartial("missing_fields")
			continue
		}
		volumeRef := opaqueRef("vol", scope+"|"+key)
		volumeObjID := objectID(ObjectTypeGlusterVolume, volumeRef)

		volumeType := normalizeVolumeType(volume.Type)
		if volumeType == "unknown" {
			notePartial("missing_fields")
		}
		replica, replicaOK := cleanCount(volume.ReplicaCount)
		disperse, disperseOK := cleanCount(volume.DisperseCount)
		redundancy, redundancyOK := cleanCount(volume.RedundancyCount)
		if volumeNeedsReplica(volumeType) && !replicaOK {
			notePartial("missing_fields")
		}
		if volumeNeedsDisperse(volumeType) && !disperseOK {
			notePartial("missing_fields")
		}
		_ = redundancyOK

		state := normalizeVolumeState(volume.Status)
		if state == "unknown" {
			notePartial("missing_fields")
		}

		var brickCount *int
		var brickSummary *BrickSummary
		downCount := 0
		bricksObserved := volume.Bricks != nil
		if bricksObserved {
			brickCount = intPtr(len(volume.Bricks))
			brickSummary = &BrickSummary{Total: len(volume.Bricks)}
			process := volume.Bricks
			if len(process) > c.maxEntities {
				process = process[:c.maxEntities]
				notePartial("limit_exceeded")
			}
			for _, brick := range process {
				brickKey := strings.TrimSpace(brick.UUID)
				if brickKey == "" {
					brickKey = strings.TrimSpace(brick.Path)
				}
				if brickKey == "" {
					brickSummary.Unknown++
					notePartial("missing_fields")
					continue
				}
				brickState := normalizeBrickState(brick.Status)
				if brickState == "unknown" {
					notePartial("missing_fields")
				}
				switch brickState {
				case "up":
					brickSummary.Up++
				case "down":
					brickSummary.Down++
					downCount++
				default:
					brickSummary.Unknown++
				}
				brickRef := opaqueRef("brick", volumeRef+"|"+brickKey)
				brickObjID := objectID(ObjectTypeGlusterBrick, brickRef)
				c.addObject(Object{
					Type:        ObjectTypeGlusterBrick,
					ID:          brickObjID,
					Identity:    brickRef,
					ProjectID:   c.projectID,
					Source:      query,
					EvidenceIDs: []string{obs.evidenceID},
					ObservedAt:  obs.observedAt,
					Static:      BrickStatic{Component: "gluster", PlatformVersion: version},
					Dynamic:     BrickDynamic{State: brickState},
				})
				c.addRelation(RelationContains, volumeObjID, brickObjID, obs.evidenceID)
			}
			brickSummary.Unknown += len(volume.Bricks) - len(process)
		} else if count, ok := cleanCount(volume.NumBricks); ok {
			brickCount = count
			notePartial("missing_fields")
		} else {
			notePartial("missing_fields")
		}

		health := "unknown"
		switch {
		case state == "stopped" || downCount > 0:
			health = "degraded"
		case state == "started" && brickSummary != nil && brickSummary.Total > 0 && brickSummary.Up == brickSummary.Total:
			health = "healthy"
		}
		c.addObject(Object{
			Type:        ObjectTypeGlusterVolume,
			ID:          volumeObjID,
			Identity:    volumeRef,
			ProjectID:   c.projectID,
			Source:      query,
			EvidenceIDs: []string{obs.evidenceID},
			ObservedAt:  obs.observedAt,
			Static: VolumeStatic{
				Component:       "gluster",
				PlatformVersion: version,
				ReleaseVersion:  release,
				VolumeType:      volumeType,
				ReplicaCount:    replica,
				DisperseCount:   disperse,
				RedundancyCount: redundancy,
				BrickCount:      brickCount,
			},
			Dynamic: VolumeDynamic{State: state, Health: health, Bricks: brickSummary},
		})
		if linked {
			c.addRelation(RelationContains, objectID(ObjectTypeGlusterCluster, peer.ref), volumeObjID, obs.evidenceID)
		}
	}
	if partialReason != "" {
		c.markPartial(query, partialReason)
	}
}
