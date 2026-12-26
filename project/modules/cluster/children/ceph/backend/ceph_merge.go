package ceph

import (
	"reflect"
	"sort"
	"strings"
	"time"
)

type snapshotEval struct {
	cluster         *ClusterInventory
	fatalCode       string
	commandOutcomes map[string]string
	missing         []MissingObservation
	evidence        []InventoryEvidence
}

func addCommandMissingFields(cluster *ClusterInventory, command, reason string) {
	if cluster == nil {
		return
	}
	add := func(fields ...string) {
		for _, field := range fields {
			cluster.Missing = append(cluster.Missing, MissingField{Command: command, Field: field, Reason: reason})
		}
	}
	switch command {
	case cmdVersions:
		add("versions.mon", "versions.mgr", "versions.osd", "versions.rgw")
	case cmdOSDTree:
		add("tree", "tree.counts")
	case cmdOSDMetadata:
		add("osd.version")
	case cmdPGStat:
		add("pg.count", "pg.by_state")
	case cmdDF:
		add("capacity.total", "capacity.used", "capacity.avail", "capacity.used_ratio")
	case cmdRGWVersion:
		add("rgw_admin")
	}
}

func evidenceFor(snapshot Snapshot, observedAt, command, outcome string, stdoutBytes int) InventoryEvidence {
	source := strings.TrimSpace(snapshot.Source)
	if !sourceLabelRE.MatchString(source) {
		source = "ceph-cli"
	}
	return InventoryEvidence{Capability: CapabilityInventory, Source: source, Command: command, ObservedAt: observedAt, Outcome: outcome, Bytes: stdoutBytes}
}

// evaluateSnapshot normalizes exactly one control-plane observation. It never
// copies raw stdout/stderr, hostnames, addresses, UUIDs, fsid or pool names into
// the normalized cluster.
func evaluateSnapshot(snapshot Snapshot) snapshotEval {
	eval := snapshotEval{commandOutcomes: map[string]string{}, missing: []MissingObservation{}, evidence: []InventoryEvidence{}}
	observedAt := ""
	if !snapshot.ObservedAt.IsZero() {
		observedAt = snapshot.ObservedAt.UTC().Format(time.RFC3339)
	}
	records := map[string]CommandRecord{}
	recordOrder := []CommandRecord{}
	for _, record := range snapshot.Records {
		if commandIndex(strings.Fields(record.Command)) < 0 {
			continue
		}
		records[record.Command] = record
		recordOrder = append(recordOrder, record)
	}
	explicitMissing := map[string]string{}
	for _, item := range snapshot.Missing {
		if commandIndex(strings.Fields(item.Command)) < 0 {
			continue
		}
		if _, ok := records[item.Command]; ok {
			continue
		}
		explicitMissing[item.Command] = item.Reason
		if _, seen := explicitMissing[item.Command]; seen {
			// keep the first declared reason; evidence is emitted below
		}
	}
	// Evidence for explicit missing commands without a record.
	seenExplicit := map[string]bool{}
	for _, item := range snapshot.Missing {
		if commandIndex(strings.Fields(item.Command)) < 0 || seenExplicit[item.Command] {
			continue
		}
		if _, ok := records[item.Command]; ok {
			continue
		}
		seenExplicit[item.Command] = true
		eval.evidence = append(eval.evidence, evidenceFor(snapshot, observedAt, item.Command, item.Reason, 0))
	}

	// 1. ceph -s establishes cluster identity and core summaries.
	statusRecord, hasStatus := records[cmdStatus]
	if !hasStatus {
		eval.fatalCode = "ceph_status_missing"
		eval.commandOutcomes[cmdStatus] = "not_observed"
		if reason, ok := explicitMissing[cmdStatus]; ok {
			eval.commandOutcomes[cmdStatus] = reason
			eval.missing = append(eval.missing, MissingObservation{Command: cmdStatus, Reason: reason})
		} else {
			eval.missing = append(eval.missing, MissingObservation{Command: cmdStatus, Reason: "not_observed"})
		}
		return eval
	}
	statusFailure := recordFailureCode(statusRecord)
	if statusFailure != "" {
		eval.fatalCode = statusFailure
		eval.commandOutcomes[cmdStatus] = statusFailure
		eval.missing = append(eval.missing, MissingObservation{Command: cmdStatus, Reason: statusFailure})
		eval.evidence = append(eval.evidence, evidenceFor(snapshot, observedAt, cmdStatus, statusFailure, len(statusRecord.Stdout)))
		return eval
	}
	statusRoot, statusOK := decodeObject(statusRecord.Stdout)
	if !statusOK {
		eval.fatalCode = "malformed"
		eval.commandOutcomes[cmdStatus] = "malformed"
		eval.missing = append(eval.missing, MissingObservation{Command: cmdStatus, Reason: "malformed"})
		eval.evidence = append(eval.evidence, evidenceFor(snapshot, observedAt, cmdStatus, "malformed", len(statusRecord.Stdout)))
		return eval
	}
	fsid := findFSID(statusRoot)
	if fsid == "" {
		eval.fatalCode = "missing_fsid"
		eval.commandOutcomes[cmdStatus] = "missing_fsid"
		eval.missing = append(eval.missing, MissingObservation{Command: cmdStatus, Reason: "missing_fsid"})
		eval.evidence = append(eval.evidence, evidenceFor(snapshot, observedAt, cmdStatus, "missing_fsid", len(statusRecord.Stdout)))
		return eval
	}
	digest := digestFSID(fsid)
	status, err := parseStatus(statusRecord.Stdout, digest)
	if err != nil {
		eval.fatalCode = "malformed"
		eval.commandOutcomes[cmdStatus] = "malformed"
		eval.missing = append(eval.missing, MissingObservation{Command: cmdStatus, Reason: "malformed"})
		eval.evidence = append(eval.evidence, evidenceFor(snapshot, observedAt, cmdStatus, "malformed", len(statusRecord.Stdout)))
		return eval
	}
	eval.commandOutcomes[cmdStatus] = "ok"
	eval.evidence = append(eval.evidence, evidenceFor(snapshot, observedAt, cmdStatus, "ok", len(statusRecord.Stdout)))
	if _, declared := explicitMissing[cmdStatus]; declared {
		// A successful record supersedes an unused explicit missing declaration.
	}

	cluster := &ClusterInventory{
		ID: "ceph_cluster:" + digest, ObjectType: "ceph_cluster",
		Static: CephStatic{
			FSIDDigest: digest, ObservedAt: observedAt, RGWAdminVersion: UnknownValue[string](),
		},
		Dynamic: CephDynamic{
			Health: status.health, Mon: status.mon, Quorum: status.quorum, Mgr: status.mgr,
			OSDs: UnknownValue[[]OSD](), OSDTree: UnknownValue[[]TreeBucket](), TreeCounts: UnknownValue[map[string]int64](),
			OSDCounts: UnknownValue[OSDCounts](), PG: UnknownValue[PGSummary](), Capacity: UnknownValue[Capacity](), RGW: UnknownValue[RGW](),
		},
		Summary:   CephSummary{Warnings: []string{}, DeviceClasses: UnknownValue[map[string]int64]()},
		Relations: []InventoryRelation{},
		Missing:   append([]MissingField{}, status.fields...),
	}
	if status.osdCountsKnown {
		cluster.Dynamic.OSDCounts = KnownValue(status.osdCounts)
	}

	var matrix VersionMatrix
	rgwAdmin := UnknownValue[string]()
	var tree *parsedTree
	var metadataVersions map[int64]string
	pgObserved := UnknownValue[PGSummary]()
	pgCap := UnknownValue[Capacity]()
	var dfCap Observed[Capacity]

	for _, spec := range commandCatalog {
		if spec.name == cmdStatus {
			continue
		}
		record, ok := records[spec.name]
		if !ok {
			if reason, declared := explicitMissing[spec.name]; declared {
				eval.commandOutcomes[spec.name] = reason
				eval.missing = append(eval.missing, MissingObservation{Command: spec.name, Reason: reason})
				addCommandMissingFields(cluster, spec.name, reason)
			} else {
				eval.commandOutcomes[spec.name] = "not_observed"
				eval.missing = append(eval.missing, MissingObservation{Command: spec.name, Reason: "not_observed"})
				addCommandMissingFields(cluster, spec.name, "not_observed")
			}
			continue
		}
		failure := recordFailureCode(record)
		if failure == "" {
			switch spec.name {
			case cmdVersions:
				parsed, fields, parseErr := parseVersions(record.Stdout)
				if parseErr != nil {
					failure = "malformed"
				} else {
					matrix = parsed
					cluster.Missing = append(cluster.Missing, fields...)
				}
			case cmdRGWVersion:
				version, parseErr := parseRGWAdminVersion(record.Stdout)
				if parseErr != nil {
					failure = "malformed"
				} else {
					rgwAdmin = KnownValue(version)
				}
			case cmdOSDTree:
				parsed, parseErr := parseOSDTree(record.Stdout, digest)
				if parseErr != nil {
					failure = "malformed"
				} else {
					tree = &parsed
					cluster.Missing = append(cluster.Missing, parsed.fields...)
				}
			case cmdOSDMetadata:
				parsed, fields, parseErr := parseOSDMetadata(record.Stdout)
				if parseErr != nil {
					failure = "malformed"
				} else {
					metadataVersions = parsed
					cluster.Missing = append(cluster.Missing, fields...)
				}
			case cmdPGStat:
				pg, capValue, fields, parseErr := parsePGStat(record.Stdout)
				if parseErr != nil {
					failure = "malformed"
				} else {
					pgObserved = pg
					pgCap = capValue
					cluster.Missing = append(cluster.Missing, fields...)
				}
			case cmdDF:
				capValue, fields, parseErr := parseDF(record.Stdout)
				if parseErr != nil {
					failure = "malformed"
				} else {
					dfCap = capValue
					cluster.Missing = append(cluster.Missing, fields...)
				}
			}
		}
		if failure != "" {
			eval.commandOutcomes[spec.name] = failure
			eval.missing = append(eval.missing, MissingObservation{Command: spec.name, Reason: failure})
			addCommandMissingFields(cluster, spec.name, failure)
			eval.evidence = append(eval.evidence, evidenceFor(snapshot, observedAt, spec.name, failure, len(record.Stdout)))
			continue
		}
		eval.commandOutcomes[spec.name] = "ok"
		eval.evidence = append(eval.evidence, evidenceFor(snapshot, observedAt, spec.name, "ok", len(record.Stdout)))
	}
	if len(recordOrder) > 0 {
		_ = recordOrder
	}

	cluster.Static.Versions = matrix
	cluster.Static.RGWAdminVersion = rgwAdmin
	if tree != nil && tree.nodesObserved {
		cluster.Dynamic.OSDTree = KnownValue(tree.buckets)
		cluster.Dynamic.TreeCounts = KnownValue(tree.counts)
	}

	// Merge OSD leaves from the tree with per-OSD metadata versions.
	if tree != nil && tree.nodesObserved {
		parent := map[int64]int64{}
		for _, info := range tree.nodes {
			if info.isOSD {
				continue
			}
			for _, child := range info.children {
				if _, seen := parent[child]; !seen {
					parent[child] = info.id
				}
			}
		}
		ids := make([]int64, 0, len(tree.osds))
		for id := range tree.osds {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		osds := make([]OSD, 0, len(ids))
		for _, id := range ids {
			leaf := tree.osds[id]
			version := "unknown"
			if metadataVersions != nil {
				if observed, ok := metadataVersions[id]; ok {
					version = observed
				} else {
					cluster.Missing = append(cluster.Missing, MissingField{Command: cmdOSDMetadata, Field: "osd.version", Reason: "field_missing"})
				}
			}
			hostKnown := false
			hostAlias, hostID := "unknown", ""
			for current, hops := id, 0; hops < 256; hops++ {
				ancestorID, ok := parent[current]
				if !ok {
					break
				}
				ancestor, ok := tree.nodes[ancestorID]
				if !ok {
					break
				}
				if ancestor.kindRaw == "host" {
					hostKnown = true
					hostAlias = ancestor.alias
					hostID = treeBucketID(digest, ancestor.id, ancestor.objectType)
					break
				}
				if ancestor.isOSD {
					break
				}
				current = ancestorID
			}
			if !hostKnown {
				cluster.Missing = append(cluster.Missing, MissingField{Command: cmdOSDTree, Field: "osd.host", Reason: "field_missing"})
			}
			osds = append(osds, OSD{
				ID: osdObjectID(digest, id), ClusterID: cluster.ID, ObjectType: "ceph_osd", OSDID: id, Name: "osd." + formatInt(id),
				Host: hostAlias, HostKnown: hostKnown, HostID: hostID, DeviceClass: leaf.deviceClass, Status: leaf.status, Version: version,
				CrushWeight: leaf.crushWeight, Reweight: leaf.reweight,
			})
		}
		cluster.Dynamic.OSDs = KnownValue(osds)
	} else if metadataVersions != nil {
		ids := make([]int64, 0, len(metadataVersions))
		for id := range metadataVersions {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		osds := make([]OSD, 0, len(ids))
		for _, id := range ids {
			osds = append(osds, OSD{
				ID: osdObjectID(digest, id), ClusterID: cluster.ID, ObjectType: "ceph_osd", OSDID: id, Name: "osd." + formatInt(id),
				Host: "unknown", DeviceClass: "unknown", Status: "unknown", Version: metadataVersions[id],
			})
		}
		cluster.Dynamic.OSDs = KnownValue(osds)
		for _, field := range []string{"osd.status", "osd.device_class", "osd.host", "osd.crush_weight", "osd.reweight"} {
			cluster.Missing = append(cluster.Missing, MissingField{Command: cmdOSDTree, Field: field, Reason: "tree_not_observed"})
		}
	}

	// Combine PG summary from pg stat with ceph -s pgmap fallback.
	pgFinal := pgObserved
	if pgFinal.Known {
		value := pgFinal.Value
		if status.pgFallback.Known {
			if !value.Count.Known {
				value.Count = status.pgFallback.Value.Count
			}
			if !value.ByState.Known {
				value.ByState = status.pgFallback.Value.ByState
			}
			if !value.Objects.Known {
				value.Objects = status.pgFallback.Value.Objects
			}
		}
		pgFinal = KnownValue(value)
	} else if status.pgFallback.Known {
		pgFinal = status.pgFallback
	}
	cluster.Dynamic.PG = pgFinal

	// Combine capacity: prefer df, then pg stat, then ceph -s pgmap.
	value := Capacity{}
	if dfCap.Known {
		value = dfCap.Value
	}
	for _, fallback := range []Observed[Capacity]{pgCap, status.capFallback} {
		if !fallback.Known {
			continue
		}
		if !value.TotalBytes.Known {
			value.TotalBytes = fallback.Value.TotalBytes
		}
		if !value.UsedBytes.Known {
			value.UsedBytes = fallback.Value.UsedBytes
		}
		if !value.AvailBytes.Known {
			value.AvailBytes = fallback.Value.AvailBytes
		}
	}
	if value.TotalBytes.Known || value.UsedBytes.Known || value.AvailBytes.Known || value.UsedRatio.Known {
		cluster.Dynamic.Capacity = KnownValue(value)
	}

	if rgwAdmin.Known || matrix.RGW.Known {
		rgw := RGW{BinaryVersion: "unknown", DaemonVersions: matrix.RGW}
		if rgwAdmin.Known {
			rgw.BinaryVersion = rgwAdmin.Value
		}
		cluster.Dynamic.RGW = KnownValue(rgw)
	}

	finalizeCluster(cluster)
	eval.cluster = cluster
	return eval
}

func formatInt(value int64) string {
	if value == 0 {
		return "0"
	}
	negative := value < 0
	if negative {
		value = -value
	}
	var buffer [24]byte
	index := len(buffer)
	for value > 0 {
		index--
		buffer[index] = byte('0' + value%10)
		value /= 10
	}
	if negative {
		index--
		buffer[index] = '-'
	}
	return string(buffer[index:])
}

func fieldKnown(cluster *ClusterInventory, field string) bool {
	dynamic := &cluster.Dynamic
	switch field {
	case "health":
		return dynamic.Health != "UNKNOWN"
	case "mon":
		return dynamic.Mon.Known
	case "quorum":
		return dynamic.Quorum.Known
	case "quorum.available":
		return dynamic.Quorum.Known && dynamic.Quorum.Value.Available.Known
	case "quorum.voters":
		return dynamic.Quorum.Known && dynamic.Quorum.Value.Voters.Known
	case "quorum.mon_count":
		return dynamic.Quorum.Known && dynamic.Quorum.Value.MonCount.Known
	case "mgr.available":
		return dynamic.Mgr.Known && dynamic.Mgr.Value.Available.Known
	case "mgr.standby_count":
		return dynamic.Mgr.Known && dynamic.Mgr.Value.StandbyCount.Known
	case "osd.total":
		return dynamic.OSDCounts.Known && dynamic.OSDCounts.Value.Total.Known
	case "osd.up":
		return dynamic.OSDCounts.Known && dynamic.OSDCounts.Value.Up.Known
	case "osd.in":
		return dynamic.OSDCounts.Known && dynamic.OSDCounts.Value.In.Known
	case "osd.down":
		return dynamic.OSDCounts.Known && dynamic.OSDCounts.Value.Down.Known
	case "osd.out":
		return dynamic.OSDCounts.Known && dynamic.OSDCounts.Value.Out.Known
	case "tree":
		return dynamic.OSDTree.Known
	case "tree.counts":
		return dynamic.TreeCounts.Known
	case "osd.status", "osd.device_class", "osd.crush_weight", "osd.reweight", "osd.host", "osd.version":
		if !dynamic.OSDs.Known {
			return false
		}
		for _, osd := range dynamic.OSDs.Value {
			switch field {
			case "osd.status":
				if osd.Status == "unknown" {
					return false
				}
			case "osd.device_class":
				if osd.DeviceClass == "unknown" {
					return false
				}
			case "osd.crush_weight":
				if !osd.CrushWeight.Known {
					return false
				}
			case "osd.reweight":
				if !osd.Reweight.Known {
					return false
				}
			case "osd.host":
				if !osd.HostKnown {
					return false
				}
			case "osd.version":
				if osd.Version == "unknown" {
					return false
				}
			}
		}
		return true
	case "versions.mon":
		return cluster.Static.Versions.Mon.Known
	case "versions.mgr":
		return cluster.Static.Versions.Mgr.Known
	case "versions.osd":
		return cluster.Static.Versions.OSD.Known
	case "versions.rgw":
		return cluster.Static.Versions.RGW.Known
	case "rgw_admin":
		return cluster.Static.RGWAdminVersion.Known
	case "rgw":
		return dynamic.RGW.Known
	case "pg":
		return dynamic.PG.Known
	case "pg.count":
		return dynamic.PG.Known && dynamic.PG.Value.Count.Known
	case "pg.by_state":
		return dynamic.PG.Known && dynamic.PG.Value.ByState.Known
	case "pg.objects":
		return dynamic.PG.Known && dynamic.PG.Value.Objects.Known
	case "capacity.total":
		return dynamic.Capacity.Known && dynamic.Capacity.Value.TotalBytes.Known
	case "capacity.used":
		return dynamic.Capacity.Known && dynamic.Capacity.Value.UsedBytes.Known
	case "capacity.avail":
		return dynamic.Capacity.Known && dynamic.Capacity.Value.AvailBytes.Known
	case "capacity.used_ratio":
		return dynamic.Capacity.Known && dynamic.Capacity.Value.UsedRatio.Known
	}
	return false
}

func dedupeMissingFields(fields []MissingField) []MissingField {
	seen := map[MissingField]bool{}
	result := make([]MissingField, 0, len(fields))
	for _, field := range fields {
		if seen[field] {
			continue
		}
		seen[field] = true
		result = append(result, field)
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Field != result[j].Field {
			return result[i].Field < result[j].Field
		}
		if result[i].Command != result[j].Command {
			return result[i].Command < result[j].Command
		}
		return result[i].Reason < result[j].Reason
	})
	return result
}

func finalizeCluster(cluster *ClusterInventory) {
	kept := make([]MissingField, 0, len(cluster.Missing))
	for _, item := range cluster.Missing {
		if fieldKnown(cluster, item.Field) {
			continue
		}
		kept = append(kept, item)
	}
	cluster.Missing = dedupeMissingFields(kept)
	if len(cluster.Conflicts) > 0 {
		seen := map[string]bool{}
		unique := make([]string, 0, len(cluster.Conflicts))
		for _, conflict := range cluster.Conflicts {
			if !seen[conflict] {
				seen[conflict] = true
				unique = append(unique, conflict)
			}
		}
		sort.Strings(unique)
		cluster.Conflicts = unique
	}

	warnings := map[string]bool{}
	dynamic := &cluster.Dynamic
	switch dynamic.Health {
	case "WARN":
		warnings["health_warn"] = true
	case "ERR":
		warnings["health_err"] = true
	case "OK":
	default:
		warnings["health_unknown"] = true
	}
	if dynamic.OSDCounts.Known {
		counts := dynamic.OSDCounts.Value
		if (counts.Down.Known && counts.Down.Value > 0) || (counts.Total.Known && counts.Up.Known && counts.Up.Value < counts.Total.Value) {
			warnings["osd_down"] = true
		}
		if (counts.Out.Known && counts.Out.Value > 0) || (counts.Total.Known && counts.In.Known && counts.In.Value < counts.Total.Value) {
			warnings["osd_out"] = true
		}
		if counts.Up.Known && counts.In.Known && counts.Up.Value != counts.In.Value {
			warnings["osd_up_in_mismatch"] = true
		}
	}
	osdVersionMixed := false
	if dynamic.OSDs.Known {
		pseudoVersions := map[string]bool{}
		for _, osd := range dynamic.OSDs.Value {
			if osd.Status == "down" {
				warnings["osd_down"] = true
			}
			if osd.Version != "unknown" {
				pseudoVersions[osd.Version] = true
			}
		}
		if len(pseudoVersions) > 1 {
			osdVersionMixed = true
		}
	}
	if cluster.Static.Versions.OSD.Known && len(cluster.Static.Versions.OSD.Value) > 1 {
		osdVersionMixed = true
	}
	if osdVersionMixed {
		warnings["osd_version_mixed"] = true
	}
	if dynamic.Quorum.Known {
		quorum := dynamic.Quorum.Value
		if quorum.Available.Known && !quorum.Available.Value {
			warnings["mon_quorum_degraded"] = true
		}
		if quorum.Voters.Known && quorum.MonCount.Known && int64(quorum.Voters.Value) < quorum.MonCount.Value {
			warnings["mon_quorum_degraded"] = true
		}
	}
	if dynamic.Mgr.Known && dynamic.Mgr.Value.Available.Known && !dynamic.Mgr.Value.Available.Value {
		warnings["mgr_unavailable"] = true
	}
	if len(cluster.Conflicts) > 0 {
		warnings["observation_conflict"] = true
	}
	list := make([]string, 0, len(warnings))
	for warning := range warnings {
		list = append(list, warning)
	}
	sort.Strings(list)
	cluster.Summary.Warnings = list
	cluster.Summary.OSDVersionMixed = osdVersionMixed
	if dynamic.OSDs.Known {
		classes := map[string]int64{}
		for _, osd := range dynamic.OSDs.Value {
			classes[osd.DeviceClass]++
		}
		cluster.Summary.DeviceClasses = KnownValue(classes)
	} else {
		cluster.Summary.DeviceClasses = UnknownValue[map[string]int64]()
	}

	cluster.Relations = buildCephRelations(cluster)
	if len(cluster.Missing) > 0 {
		cluster.Status = StatusPartial
		cluster.Reason = cluster.Missing[0].Reason
	} else if len(cluster.Conflicts) > 0 {
		cluster.Status = StatusPartial
		cluster.Reason = "observation_conflict"
	} else {
		cluster.Status = StatusOK
		cluster.Reason = ""
	}
}

func buildCephRelations(cluster *ClusterInventory) []InventoryRelation {
	digest := cluster.Static.FSIDDigest
	clusterID := "ceph_cluster:" + digest
	set := map[InventoryRelation]bool{}
	add := func(sourceType, sourceID, targetType, targetID string) {
		set[InventoryRelation{SourceType: sourceType, SourceID: sourceID, TargetType: targetType, TargetID: targetID, Semantics: "contains"}] = true
	}
	dynamic := &cluster.Dynamic
	if dynamic.Mon.Known {
		for _, mon := range dynamic.Mon.Value {
			add("ceph_cluster", clusterID, "ceph_mon", mon.ID)
		}
	}
	if dynamic.Quorum.Known {
		add("ceph_cluster", clusterID, "ceph_mon_quorum", "ceph_mon_quorum:"+digest+"/quorum")
	}
	if dynamic.Mgr.Known {
		add("ceph_cluster", clusterID, "ceph_mgr", "ceph_mgr:"+digest+"/mgr")
	}
	buckets := map[int64]TreeBucket{}
	children := map[int64]bool{}
	if dynamic.OSDTree.Known {
		for _, bucket := range dynamic.OSDTree.Value {
			buckets[bucket.TreeID] = bucket
			for _, child := range bucket.Children {
				children[child] = true
			}
		}
	}
	osds := map[int64]OSD{}
	if dynamic.OSDs.Known {
		for _, osd := range dynamic.OSDs.Value {
			osds[osd.OSDID] = osd
		}
	}
	resolveChild := func(treeID int64) (string, string, bool) {
		if bucket, ok := buckets[treeID]; ok {
			return bucket.ObjectType, bucket.ID, true
		}
		if osd, ok := osds[treeID]; ok {
			return "ceph_osd", osd.ID, true
		}
		return "", "", false
	}
	for _, bucket := range dynamic.OSDTree.Value {
		if !children[bucket.TreeID] {
			add("ceph_cluster", clusterID, bucket.ObjectType, bucket.ID)
		}
		for _, child := range bucket.Children {
			if childType, childID, ok := resolveChild(child); ok {
				add(bucket.ObjectType, bucket.ID, childType, childID)
			}
		}
	}
	if dynamic.OSDs.Known {
		for _, osd := range dynamic.OSDs.Value {
			if osd.HostKnown && osd.HostID != "" {
				add("ceph_osd_tree_host", osd.HostID, "ceph_osd", osd.ID)
			} else if !children[osd.OSDID] {
				add("ceph_cluster", clusterID, "ceph_osd", osd.ID)
			}
		}
	}
	if dynamic.PG.Known {
		add("ceph_cluster", clusterID, "ceph_pg", "ceph_pg:"+digest+"/pg")
	}
	if dynamic.RGW.Known {
		add("ceph_cluster", clusterID, "ceph_rgw", "ceph_rgw:"+digest+"/rgw")
	}
	relations := make([]InventoryRelation, 0, len(set))
	for relation := range set {
		relations = append(relations, relation)
	}
	sort.Slice(relations, func(i, j int) bool {
		left, right := relations[i], relations[j]
		if left.SourceType != right.SourceType {
			return left.SourceType < right.SourceType
		}
		if left.SourceID != right.SourceID {
			return left.SourceID < right.SourceID
		}
		if left.TargetType != right.TargetType {
			return left.TargetType < right.TargetType
		}
		if left.TargetID != right.TargetID {
			return left.TargetID < right.TargetID
		}
		return left.Semantics < right.Semantics
	})
	return relations
}

func mergeObserved[T any](destination *Observed[T], source Observed[T], field string, conflicts *[]string) {
	if !source.Known {
		return
	}
	if !destination.Known {
		*destination = source
		return
	}
	if reflect.DeepEqual(destination.Value, source.Value) {
		return
	}
	*conflicts = append(*conflicts, field)
}

func mergeQuorumObserved(destination *Observed[Quorum], source Observed[Quorum], conflicts *[]string) {
	if !source.Known {
		return
	}
	if !destination.Known {
		*destination = source
		return
	}
	mergeObserved(&destination.Value.Available, source.Value.Available, "quorum.available", conflicts)
	mergeObserved(&destination.Value.Voters, source.Value.Voters, "quorum.voters", conflicts)
	mergeObserved(&destination.Value.MonCount, source.Value.MonCount, "quorum.mon_count", conflicts)
}

func mergeMgrObserved(destination *Observed[Mgr], source Observed[Mgr], conflicts *[]string) {
	if !source.Known {
		return
	}
	if !destination.Known {
		*destination = source
		return
	}
	mergeObserved(&destination.Value.Available, source.Value.Available, "mgr.available", conflicts)
	mergeObserved(&destination.Value.StandbyCount, source.Value.StandbyCount, "mgr.standby_count", conflicts)
	if source.Value.Active != "" && source.Value.Active != "unknown" {
		if destination.Value.Active == "" || destination.Value.Active == "unknown" {
			destination.Value.Active = source.Value.Active
		} else if destination.Value.Active != source.Value.Active {
			*conflicts = append(*conflicts, "mgr.active")
		}
	}
}

func mergeOSDCountsObserved(destination *Observed[OSDCounts], source Observed[OSDCounts], conflicts *[]string) {
	if !source.Known {
		return
	}
	if !destination.Known {
		*destination = source
		return
	}
	mergeObserved(&destination.Value.Total, source.Value.Total, "osd.total", conflicts)
	mergeObserved(&destination.Value.Up, source.Value.Up, "osd.up", conflicts)
	mergeObserved(&destination.Value.In, source.Value.In, "osd.in", conflicts)
	mergeObserved(&destination.Value.Down, source.Value.Down, "osd.down", conflicts)
	mergeObserved(&destination.Value.Out, source.Value.Out, "osd.out", conflicts)
}

func mergePGObserved(destination *Observed[PGSummary], source Observed[PGSummary], conflicts *[]string) {
	if !source.Known {
		return
	}
	if !destination.Known {
		*destination = source
		return
	}
	mergeObserved(&destination.Value.Count, source.Value.Count, "pg.count", conflicts)
	mergeObserved(&destination.Value.ByState, source.Value.ByState, "pg.by_state", conflicts)
	mergeObserved(&destination.Value.Objects, source.Value.Objects, "pg.objects", conflicts)
}

func mergeCapacityObserved(destination *Observed[Capacity], source Observed[Capacity], conflicts *[]string) {
	if !source.Known {
		return
	}
	if !destination.Known {
		*destination = source
		return
	}
	mergeObserved(&destination.Value.TotalBytes, source.Value.TotalBytes, "capacity.total", conflicts)
	mergeObserved(&destination.Value.UsedBytes, source.Value.UsedBytes, "capacity.used", conflicts)
	mergeObserved(&destination.Value.AvailBytes, source.Value.AvailBytes, "capacity.avail", conflicts)
	mergeObserved(&destination.Value.UsedRatio, source.Value.UsedRatio, "capacity.used_ratio", conflicts)
}

func mergeRGWOobserved(destination *Observed[RGW], source Observed[RGW], conflicts *[]string) {
	if !source.Known {
		return
	}
	if !destination.Known {
		*destination = source
		return
	}
	if source.Value.BinaryVersion != "" && source.Value.BinaryVersion != "unknown" {
		if destination.Value.BinaryVersion == "" || destination.Value.BinaryVersion == "unknown" {
			destination.Value.BinaryVersion = source.Value.BinaryVersion
		} else if destination.Value.BinaryVersion != source.Value.BinaryVersion {
			*conflicts = append(*conflicts, "rgw.binary_version")
		}
	}
	mergeObserved(&destination.Value.DaemonVersions, source.Value.DaemonVersions, "rgw.daemon_versions", conflicts)
}

// mergeClusterInto merges one same-fsid observation into an existing cluster.
func mergeClusterInto(destination, source *ClusterInventory) {
	conflicts := append([]string{}, destination.Conflicts...)
	if source.Static.ObservedAt > destination.Static.ObservedAt {
		destination.Static.ObservedAt = source.Static.ObservedAt
	}
	mergeObserved(&destination.Static.Versions.Mon, source.Static.Versions.Mon, "versions.mon", &conflicts)
	mergeObserved(&destination.Static.Versions.Mgr, source.Static.Versions.Mgr, "versions.mgr", &conflicts)
	mergeObserved(&destination.Static.Versions.OSD, source.Static.Versions.OSD, "versions.osd", &conflicts)
	mergeObserved(&destination.Static.Versions.RGW, source.Static.Versions.RGW, "versions.rgw", &conflicts)
	mergeObserved(&destination.Static.RGWAdminVersion, source.Static.RGWAdminVersion, "rgw_admin_version", &conflicts)
	if destination.Dynamic.Health == "UNKNOWN" && source.Dynamic.Health != "UNKNOWN" {
		destination.Dynamic.Health = source.Dynamic.Health
	} else if source.Dynamic.Health != "UNKNOWN" && destination.Dynamic.Health != source.Dynamic.Health {
		conflicts = append(conflicts, "health")
	}
	mergeObserved(&destination.Dynamic.Mon, source.Dynamic.Mon, "mon", &conflicts)
	mergeQuorumObserved(&destination.Dynamic.Quorum, source.Dynamic.Quorum, &conflicts)
	mergeMgrObserved(&destination.Dynamic.Mgr, source.Dynamic.Mgr, &conflicts)
	mergeObserved(&destination.Dynamic.OSDs, source.Dynamic.OSDs, "osds", &conflicts)
	mergeObserved(&destination.Dynamic.OSDTree, source.Dynamic.OSDTree, "osd_tree", &conflicts)
	mergeObserved(&destination.Dynamic.TreeCounts, source.Dynamic.TreeCounts, "tree_counts", &conflicts)
	mergeOSDCountsObserved(&destination.Dynamic.OSDCounts, source.Dynamic.OSDCounts, &conflicts)
	mergePGObserved(&destination.Dynamic.PG, source.Dynamic.PG, &conflicts)
	mergeCapacityObserved(&destination.Dynamic.Capacity, source.Dynamic.Capacity, &conflicts)
	mergeRGWOobserved(&destination.Dynamic.RGW, source.Dynamic.RGW, &conflicts)
	destination.Missing = append(destination.Missing, source.Missing...)
	destination.Conflicts = conflicts
	finalizeCluster(destination)
}

func evidenceKey(item InventoryEvidence) string {
	return item.Command + "\x00" + item.ObservedAt + "\x00" + item.Outcome
}

// MergeSnapshots groups observations strictly by fsid digest. Same-fsid
// observations merge; different fsids remain separate clusters. Conflicting
// non-unknown values on the same fsid are recorded, never silently overwritten.
func MergeSnapshots(snapshots []Snapshot) CollectResult {
	result := CollectResult{Clusters: []ClusterInventory{}, Missing: []MissingObservation{}, Evidence: []InventoryEvidence{}}
	groups := map[string]*ClusterInventory{}
	order := []string{}
	successCommands := map[string]bool{}
	missingCandidates := []MissingObservation{}
	fatalCodes := []string{}
	evidenceSeen := map[string]bool{}
	var latest time.Time
	for _, snapshot := range snapshots {
		eval := evaluateSnapshot(snapshot)
		if snapshot.ObservedAt.After(latest) {
			latest = snapshot.ObservedAt
		}
		for command, outcome := range eval.commandOutcomes {
			if outcome == "ok" {
				successCommands[command] = true
			}
		}
		for _, item := range eval.evidence {
			key := evidenceKey(item)
			if evidenceSeen[key] {
				continue
			}
			evidenceSeen[key] = true
			result.Evidence = append(result.Evidence, item)
		}
		missingCandidates = append(missingCandidates, eval.missing...)
		if eval.fatalCode != "" {
			fatalCodes = append(fatalCodes, eval.fatalCode)
		}
		if eval.cluster == nil {
			continue
		}
		digest := eval.cluster.Static.FSIDDigest
		if existing, ok := groups[digest]; ok {
			mergeClusterInto(existing, eval.cluster)
		} else {
			groups[digest] = eval.cluster
			order = append(order, digest)
		}
	}
	sort.Slice(order, func(i, j int) bool { return order[i] < order[j] })
	for _, digest := range order {
		result.Clusters = append(result.Clusters, *groups[digest])
	}
	missingSeen := map[MissingObservation]bool{}
	for _, item := range missingCandidates {
		if item.Command != cmdStatus && successCommands[item.Command] {
			continue
		}
		if missingSeen[item] {
			continue
		}
		missingSeen[item] = true
		result.Missing = append(result.Missing, item)
	}
	sort.SliceStable(result.Missing, func(i, j int) bool {
		if result.Missing[i].Command != result.Missing[j].Command {
			return result.Missing[i].Command < result.Missing[j].Command
		}
		return result.Missing[i].Reason < result.Missing[j].Reason
	})
	if !latest.IsZero() {
		result.CollectedAt = latest.UTC().Format(time.RFC3339)
	}
	if len(result.Clusters) == 0 {
		result.Status = StatusError
		switch {
		case len(fatalCodes) > 0:
			result.Reason = fatalCodes[0]
		case len(result.Missing) > 0:
			result.Reason = firstSignificantReason(result.Missing)
		default:
			result.Reason = "no_cluster_observed"
		}
		return result
	}
	degraded := len(fatalCodes) > 0 || len(result.Missing) > 0
	reason := ""
	for index := range result.Clusters {
		if result.Clusters[index].Status != StatusOK {
			degraded = true
			if reason == "" {
				reason = result.Clusters[index].Reason
			}
		}
	}
	if len(fatalCodes) > 0 {
		reason = fatalCodes[0]
	} else if len(result.Missing) > 0 {
		significant := firstSignificantReason(result.Missing)
		if significant != "not_observed" || reason == "" {
			reason = significant
		}
	}
	if degraded {
		result.Status = StatusPartial
		result.Reason = reason
	} else {
		result.Status = StatusOK
		result.Reason = ""
	}
	return result
}

func firstSignificantReason(missing []MissingObservation) string {
	for _, item := range missing {
		if item.Reason != "not_observed" {
			return item.Reason
		}
	}
	if len(missing) > 0 {
		return missing[0].Reason
	}
	return ""
}
