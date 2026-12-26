package ceph

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

const (
	cmdStatus      = "ceph -s --format json"
	cmdVersions    = "ceph versions --format json"
	cmdOSDTree     = "ceph osd tree --format json"
	cmdOSDMetadata = "ceph osd metadata --format json"
	cmdPGStat      = "ceph pg stat --format json"
	cmdDF          = "ceph df --format json"
	cmdRGWVersion  = "radosgw-admin --version"
)

var errMalformed = errors.New("ceph inventory: malformed response")

var (
	cephVersionRE = regexp.MustCompile(`(?i)ceph version\s+([0-9][0-9A-Za-z.+~_-]*)`)
	bareVersionRE = regexp.MustCompile(`^[0-9][0-9A-Za-z.+~_-]{0,63}$`)
	safeTokenRE   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9+._-]{0,63}$`)
	safeTypeRE    = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)
)

func digestFSID(fsid string) string {
	sum := sha256.Sum256([]byte("ceph-fsid:" + strings.TrimSpace(fsid)))
	return "ceph-" + hex.EncodeToString(sum[:8])
}

func aliasFor(digest, kind, raw string) string {
	if strings.TrimSpace(raw) == "" {
		raw = "unknown"
	}
	sum := sha256.Sum256([]byte(digest + "\x00" + kind + "\x00" + raw))
	return kind + "-" + hex.EncodeToString(sum[:4])
}

func normalizeCephVersion(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if match := cephVersionRE.FindStringSubmatch(trimmed); len(match) == 2 {
		return match[1]
	}
	if bareVersionRE.MatchString(trimmed) {
		return trimmed
	}
	return "unknown"
}

func sanitizeDeviceClass(raw string) string {
	trimmed := strings.ToLower(strings.TrimSpace(raw))
	if safeTokenRE.MatchString(trimmed) {
		return trimmed
	}
	return "unknown"
}

func sanitizeState(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if safeTokenRE.MatchString(trimmed) {
		return trimmed
	}
	return "unknown"
}

func decodeObject(raw []byte) (map[string]json.RawMessage, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, false
	}
	var object map[string]json.RawMessage
	if json.Unmarshal(trimmed, &object) != nil || object == nil {
		return nil, false
	}
	return object, true
}

func isNull(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) == 0 || string(trimmed) == "null"
}

func parseString(raw json.RawMessage) (string, bool) {
	if isNull(raw) {
		return "", false
	}
	var value string
	if json.Unmarshal(raw, &value) != nil {
		return "", false
	}
	return value, true
}

func parseBool(raw json.RawMessage) (bool, bool) {
	if isNull(raw) {
		return false, false
	}
	var value bool
	if json.Unmarshal(raw, &value) != nil {
		return false, false
	}
	return value, true
}

func parseInt64(raw json.RawMessage) (int64, bool) {
	if isNull(raw) {
		return 0, false
	}
	var value int64
	if json.Unmarshal(raw, &value) != nil {
		return 0, false
	}
	return value, true
}

func parseFloat64(raw json.RawMessage) (float64, bool) {
	if isNull(raw) {
		return 0, false
	}
	var value float64
	if json.Unmarshal(raw, &value) != nil {
		return 0, false
	}
	return value, true
}

func present(raw json.RawMessage) bool { return !isNull(raw) }

func parseStringArray(raw json.RawMessage) ([]string, bool) {
	if isNull(raw) {
		return nil, false
	}
	var values []string
	if json.Unmarshal(raw, &values) != nil || values == nil {
		return nil, false
	}
	return values, true
}

func parseInt64Array(raw json.RawMessage) ([]int64, bool) {
	if isNull(raw) {
		return nil, false
	}
	var values []int64
	if json.Unmarshal(raw, &values) != nil || values == nil {
		return nil, false
	}
	return values, true
}

func parseInt64ArrayStrict(raw json.RawMessage) ([]int64, error) {
	if isNull(raw) {
		return []int64{}, nil
	}
	var values []int64
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, errMalformed
	}
	if values == nil {
		values = []int64{}
	}
	return values, nil
}

func missing(command, field, reason string) MissingField {
	return MissingField{Command: command, Field: field, Reason: reason}
}

// parsedStatus is the transient parse result of ceph -s.
type parsedStatus struct {
	fsid           string
	health         string
	healthKnown    bool
	mon            Observed[[]Mon]
	quorum         Observed[Quorum]
	mgr            Observed[Mgr]
	osdCounts      OSDCounts
	osdCountsKnown bool
	pgFallback     Observed[PGSummary]
	capFallback    Observed[Capacity]
	fields         []MissingField
}

func findFSID(root map[string]json.RawMessage) string {
	if raw, ok := root["cluster"]; ok {
		if cluster, ok := decodeObject(raw); ok {
			for _, key := range []string{"fsid", "id"} {
				if value, ok := parseString(cluster[key]); ok && strings.TrimSpace(value) != "" {
					return strings.TrimSpace(value)
				}
			}
		}
	}
	if value, ok := parseString(root["fsid"]); ok {
		return strings.TrimSpace(value)
	}
	return ""
}

func normalizeHealth(raw string) (string, bool) {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "HEALTH_OK", "OK":
		return "OK", true
	case "HEALTH_WARN", "WARN":
		return "WARN", true
	case "HEALTH_ERR", "ERR":
		return "ERR", true
	}
	return "UNKNOWN", false
}

func parseStatus(raw []byte, digest string) (parsedStatus, error) {
	result := parsedStatus{health: "UNKNOWN", fields: []MissingField{}}
	root, ok := decodeObject(raw)
	if !ok {
		return result, errMalformed
	}
	result.fsid = findFSID(root)
	if result.fsid == "" {
		return result, nil
	}
	if digest == "" {
		return result, errMalformed
	}

	if healthRaw, ok := root["health"]; ok {
		if healthObj, ok := decodeObject(healthRaw); ok {
			if status, ok := parseString(healthObj["status"]); ok {
				result.health, result.healthKnown = normalizeHealth(status)
			}
		}
	}
	if !result.healthKnown {
		result.health = "UNKNOWN"
		result.fields = append(result.fields, missing(cmdStatus, "health", "field_missing"))
	}

	// Monitor map, quorum and monitor objects.
	if monmapRaw, ok := root["monmap"]; ok {
		if monmap, ok := decodeObject(monmapRaw); ok {
			quorumNames, namesPresent := parseStringArray(monmap["quorum_names"])
			if !namesPresent {
				quorumNames, namesPresent = parseStringArray(root["quorum_names"])
			}
			quorumRanks, ranksPresent := parseInt64Array(monmap["quorum"])
			if !ranksPresent {
				quorumRanks, ranksPresent = parseInt64Array(root["quorum"])
			}
			nameSet := map[string]bool{}
			for _, name := range quorumNames {
				nameSet[name] = true
			}
			rankSet := map[int64]bool{}
			for _, rank := range quorumRanks {
				rankSet[rank] = true
			}

			monsKnown := false
			mons := make([]Mon, 0)
			if monsRaw, ok := monmap["mons"]; ok && present(monsRaw) {
				var entries []json.RawMessage
				if json.Unmarshal(monsRaw, &entries) == nil && entries != nil {
					monsKnown = true
					for index, entry := range entries {
						entryObj, ok := decodeObject(entry)
						if !ok {
							return result, errMalformed
						}
						name, nameOK := parseString(entryObj["name"])
						if !nameOK || strings.TrimSpace(name) == "" {
							name = fmt.Sprintf("rank-%d", index)
							result.fields = append(result.fields, missing(cmdStatus, "mon.name", "field_missing"))
						}
						rank64, rankOK := parseInt64(entryObj["rank"])
						rank := int(rank64)
						if !rankOK {
							result.fields = append(result.fields, missing(cmdStatus, "mon.rank", "field_missing"))
							rank = 0
						}
						alias := aliasFor(digest, "mon", name)
						inQuorum := UnknownValue[bool]()
						if namesPresent {
							inQuorum = KnownValue(nameSet[name])
						} else if ranksPresent && rankOK {
							inQuorum = KnownValue(rankSet[rank64])
						} else {
							result.fields = append(result.fields, missing(cmdStatus, "mon.in_quorum", "field_missing"))
						}
						mons = append(mons, Mon{
							ID: "ceph_mon:" + digest + "/" + alias, ClusterID: "ceph_cluster:" + digest, ObjectType: "ceph_mon",
							Alias: alias, Rank: rank, RankKnown: rankOK, InQuorum: inQuorum,
						})
					}
				}
			}
			if monsKnown {
				sort.Slice(mons, func(i, j int) bool {
					if mons[i].RankKnown != mons[j].RankKnown {
						return mons[i].RankKnown
					}
					if mons[i].Rank != mons[j].Rank {
						return mons[i].Rank < mons[j].Rank
					}
					return mons[i].Alias < mons[j].Alias
				})
				result.mon = KnownValue(mons)
			} else {
				result.fields = append(result.fields, missing(cmdStatus, "mon", "field_missing"))
			}

			quorum := Quorum{}
			if namesPresent {
				quorum.Available = KnownValue(len(quorumNames) > 0)
				quorum.Voters = KnownValue(len(quorumNames))
			} else if ranksPresent {
				quorum.Available = KnownValue(len(quorumRanks) > 0)
				quorum.Voters = KnownValue(len(quorumRanks))
			} else {
				result.fields = append(result.fields, missing(cmdStatus, "quorum.available", "field_missing"))
				result.fields = append(result.fields, missing(cmdStatus, "quorum.voters", "field_missing"))
			}
			if count, ok := parseInt64(monmap["num_mons"]); ok && count >= 0 {
				quorum.MonCount = KnownValue(count)
			} else if monsKnown {
				quorum.MonCount = KnownValue(int64(len(mons)))
			} else {
				result.fields = append(result.fields, missing(cmdStatus, "quorum.mon_count", "field_missing"))
			}
			result.quorum = KnownValue(quorum)
		} else {
			result.fields = append(result.fields, missing(cmdStatus, "mon", "field_missing"))
			result.fields = append(result.fields, missing(cmdStatus, "quorum", "field_missing"))
		}
	} else {
		result.fields = append(result.fields, missing(cmdStatus, "mon", "field_missing"))
		result.fields = append(result.fields, missing(cmdStatus, "quorum", "field_missing"))
	}

	// Manager summary. Ceph Nautilus v14.2.8 get_cluster_status emits the
	// manager map as top-level "mgrmap"; older/other shapes use "mgr". Prefer
	// mgrmap whenever it is present and non-null, and keep "mgr" as fallback.
	mgrRaw, mgrFound := root["mgrmap"]
	if !mgrFound || isNull(mgrRaw) {
		mgrRaw, mgrFound = root["mgr"]
	}
	if mgrFound {
		if mgrObj, ok := decodeObject(mgrRaw); ok {
			mgr := Mgr{}
			if available, ok := parseBool(mgrObj["available"]); ok {
				mgr.Available = KnownValue(available)
			} else {
				result.fields = append(result.fields, missing(cmdStatus, "mgr.available", "field_missing"))
			}
			mgr.Active = "unknown"
			if activeRaw, ok := parseString(mgrObj["active_name"]); ok && strings.TrimSpace(activeRaw) != "" {
				mgr.Active = aliasFor(digest, "mgr", activeRaw)
			}
			if standbysRaw, ok := mgrObj["standbys"]; ok && present(standbysRaw) {
				var standbys []json.RawMessage
				if json.Unmarshal(standbysRaw, &standbys) == nil && standbys != nil {
					mgr.StandbyCount = KnownValue(int64(len(standbys)))
				} else {
					result.fields = append(result.fields, missing(cmdStatus, "mgr.standby_count", "field_missing"))
				}
			} else {
				result.fields = append(result.fields, missing(cmdStatus, "mgr.standby_count", "field_missing"))
			}
			result.mgr = KnownValue(mgr)
		} else {
			result.fields = append(result.fields, missing(cmdStatus, "mgr.available", "field_missing"))
			result.fields = append(result.fields, missing(cmdStatus, "mgr.standby_count", "field_missing"))
		}
	} else {
		result.fields = append(result.fields, missing(cmdStatus, "mgr.available", "field_missing"))
		result.fields = append(result.fields, missing(cmdStatus, "mgr.standby_count", "field_missing"))
	}

	// OSD map aggregate counts.
	if osdmapRaw, ok := root["osdmap"]; ok {
		if osdmapObj, ok := decodeObject(osdmapRaw); ok {
			result.osdCountsKnown = true
			inner := map[string]json.RawMessage{}
			if nestedRaw, ok := osdmapObj["osdmap"]; ok {
				if nested, ok := decodeObject(nestedRaw); ok {
					inner = nested
				}
			}
			lookup := func(key string) (int64, bool) {
				if raw, ok := osdmapObj[key]; ok && present(raw) {
					value, ok := parseInt64(raw)
					return value, ok && value >= 0
				}
				if raw, ok := inner[key]; ok && present(raw) {
					value, ok := parseInt64(raw)
					return value, ok && value >= 0
				}
				return 0, false
			}
			assign := func(key, field string) Observed[int64] {
				if value, ok := lookup(key); ok {
					return KnownValue(value)
				}
				result.fields = append(result.fields, missing(cmdStatus, field, "field_missing"))
				return UnknownValue[int64]()
			}
			result.osdCounts = OSDCounts{
				Total: assign("num_osds", "osd.total"),
				Up:    assign("num_up_osds", "osd.up"),
				In:    assign("num_in_osds", "osd.in"),
				Down:  assign("num_down_osds", "osd.down"),
				Out:   assign("num_out_osds", "osd.out"),
			}
		}
	}
	if !result.osdCountsKnown {
		for _, field := range []string{"osd.total", "osd.up", "osd.in", "osd.down", "osd.out"} {
			result.fields = append(result.fields, missing(cmdStatus, field, "field_missing"))
		}
	}

	// pgmap is a valid fallback observation within the same control-plane answer.
	if pgmapRaw, ok := root["pgmap"]; ok {
		if pgmap, ok := decodeObject(pgmapRaw); ok {
			pg := PGSummary{}
			any := false
			if raw, ok := pgmap["num_pgs"]; ok {
				if value, ok := parseInt64(raw); ok && value >= 0 {
					pg.Count, any = KnownValue(value), true
				}
			} else if raw, ok := pgmap["pgs"]; ok {
				if value, ok := parseInt64(raw); ok && value >= 0 {
					pg.Count, any = KnownValue(value), true
				}
			}
			if raw, ok := pgmap["pgs_by_state"]; ok && present(raw) {
				if states, ok := parsePGStates(raw); ok {
					pg.ByState, any = KnownValue(states), true
				}
			}
			if raw, ok := pgmap["num_objects"]; ok {
				if value, ok := parseInt64(raw); ok && value >= 0 {
					pg.Objects, any = KnownValue(value), true
				}
			}
			if any {
				result.pgFallback = KnownValue(pg)
			}
			capacity := Capacity{}
			capAny := false
			if raw, ok := pgmap["bytes_total"]; ok {
				if value, ok := parseInt64(raw); ok && value >= 0 {
					capacity.TotalBytes, capAny = KnownValue(value), true
				}
			}
			if raw, ok := pgmap["bytes_used"]; ok {
				if value, ok := parseInt64(raw); ok && value >= 0 {
					capacity.UsedBytes, capAny = KnownValue(value), true
				}
			}
			if raw, ok := pgmap["bytes_avail"]; ok {
				if value, ok := parseInt64(raw); ok && value >= 0 {
					capacity.AvailBytes, capAny = KnownValue(value), true
				}
			}
			if capAny {
				result.capFallback = KnownValue(capacity)
			}
		}
	}
	return result, nil
}

func parsePGStates(raw json.RawMessage) (map[string]int64, bool) {
	var entries []json.RawMessage
	if json.Unmarshal(raw, &entries) != nil || entries == nil {
		return nil, false
	}
	states := map[string]int64{}
	for _, entry := range entries {
		obj, ok := decodeObject(entry)
		if !ok {
			return nil, false
		}
		name, ok := parseString(obj["state_name"])
		if !ok {
			return nil, false
		}
		count, ok := parseInt64(obj["count"])
		if !ok || count < 0 {
			return nil, false
		}
		states[sanitizeState(name)] += count
	}
	return states, true
}

func parseVersions(raw []byte) (VersionMatrix, []MissingField, error) {
	matrix := VersionMatrix{}
	fields := []MissingField{}
	root, ok := decodeObject(raw)
	if !ok {
		return matrix, fields, errMalformed
	}
	// Ceph Nautilus v14.2.8 (Monitor.cc `versions`) wraps all role maps in a
	// top-level "version" object: {"version":{"mon":{...},"mgr":{...},...}}.
	// Prefer that real shape whenever the wrapper key exists; only fall back to
	// the legacy flat synthetic shape when the wrapper key is absent.
	rolesRoot := root
	if wrappedRaw, wrapped := root["version"]; wrapped {
		if isNull(wrappedRaw) {
			return matrix, fields, errMalformed
		}
		wrappedObj, ok := decodeObject(wrappedRaw)
		if !ok {
			return matrix, fields, errMalformed
		}
		rolesRoot = wrappedObj
	}
	roles := []struct {
		key    string
		assign func(Observed[[]VersionCount])
	}{
		{"mon", func(value Observed[[]VersionCount]) { matrix.Mon = value }},
		{"mgr", func(value Observed[[]VersionCount]) { matrix.Mgr = value }},
		{"osd", func(value Observed[[]VersionCount]) { matrix.OSD = value }},
		{"rgw", func(value Observed[[]VersionCount]) { matrix.RGW = value }},
	}
	for _, role := range roles {
		roleRaw, ok := rolesRoot[role.key]
		if !ok || isNull(roleRaw) {
			fields = append(fields, missing(cmdVersions, "versions."+role.key, "field_missing"))
			continue
		}
		roleObj, ok := decodeObject(roleRaw)
		if !ok {
			return matrix, fields, errMalformed
		}
		counts := map[string]int64{}
		for versionRaw, countRaw := range roleObj {
			count, ok := parseInt64(countRaw)
			if !ok || count < 0 {
				return matrix, fields, errMalformed
			}
			version := normalizeCephVersion(versionRaw)
			counts[version] += count
		}
		if len(counts) == 0 {
			fields = append(fields, missing(cmdVersions, "versions."+role.key, "field_missing"))
			continue
		}
		list := make([]VersionCount, 0, len(counts))
		for version, count := range counts {
			list = append(list, VersionCount{Version: version, Count: count})
		}
		sort.Slice(list, func(i, j int) bool { return list[i].Version < list[j].Version })
		role.assign(KnownValue(list))
	}
	return matrix, fields, nil
}

func parseRGWAdminVersion(raw []byte) (string, error) {
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		version := normalizeCephVersion(line)
		if version == "unknown" {
			return "", errMalformed
		}
		return version, nil
	}
	return "", errMalformed
}

type treeOSD struct {
	id          int64
	status      string
	deviceClass string
	crushWeight Observed[float64]
	reweight    Observed[float64]
}

type parsedTree struct {
	nodes         map[int64]treeNodeInfo
	osds          map[int64]treeOSD
	buckets       []TreeBucket
	counts        map[string]int64
	fields        []MissingField
	nodesObserved bool
}

type treeNodeInfo struct {
	id         int64
	kindRaw    string
	alias      string
	objectType string
	children   []int64
	isOSD      bool
}

func bucketObjectType(rawType string) string {
	switch rawType {
	case "root":
		return "ceph_osd_tree_root"
	case "rack":
		return "ceph_osd_tree_rack"
	case "host":
		return "ceph_osd_tree_host"
	}
	return "ceph_osd_tree"
}

func treeBucketID(digest string, treeID int64, objectType string) string {
	return objectType + ":" + digest + "/" + fmt.Sprintf("%d", treeID)
}

func osdObjectID(digest string, osdID int64) string {
	return "ceph_osd:" + digest + "/osd." + fmt.Sprintf("%d", osdID)
}

func parseOSDTree(raw []byte, digest string) (parsedTree, error) {
	result := parsedTree{nodes: map[int64]treeNodeInfo{}, osds: map[int64]treeOSD{}, buckets: []TreeBucket{}, counts: map[string]int64{}, fields: []MissingField{}}
	root, ok := decodeObject(raw)
	if !ok {
		return result, errMalformed
	}
	nodesRaw, exists := root["nodes"]
	if !exists || isNull(nodesRaw) {
		result.fields = append(result.fields, missing(cmdOSDTree, "tree", "field_missing"))
		result.fields = append(result.fields, missing(cmdOSDTree, "tree.counts", "field_missing"))
		return result, nil
	}
	result.nodesObserved = true
	var entries []json.RawMessage
	if json.Unmarshal(nodesRaw, &entries) != nil || entries == nil {
		return result, errMalformed
	}
	for _, entry := range entries {
		obj, ok := decodeObject(entry)
		if !ok {
			return result, errMalformed
		}
		id, ok := parseInt64(obj["id"])
		if !ok {
			return result, errMalformed
		}
		rawType, ok := parseString(obj["type"])
		if !ok || strings.TrimSpace(rawType) == "" {
			return result, errMalformed
		}
		rawType = strings.ToLower(strings.TrimSpace(rawType))
		if !safeTypeRE.MatchString(rawType) {
			rawType = "unknown"
		}
		if rawType == "osd" {
			osd := treeOSD{id: id, status: "unknown", deviceClass: "unknown"}
			statusRaw, ok := parseString(obj["status"])
			if ok && (statusRaw == "up" || statusRaw == "down") {
				osd.status = statusRaw
			} else {
				result.fields = append(result.fields, missing(cmdOSDTree, "osd.status", "field_missing"))
			}
			classRaw, ok := parseString(obj["device_class"])
			if ok && sanitizeDeviceClass(classRaw) != "unknown" {
				osd.deviceClass = sanitizeDeviceClass(classRaw)
			} else {
				osd.deviceClass = "unknown"
				result.fields = append(result.fields, missing(cmdOSDTree, "osd.device_class", "field_missing"))
			}
			if weightRaw, ok := obj["crush_weight"]; ok && present(weightRaw) {
				if value, ok := parseFloat64(weightRaw); ok {
					osd.crushWeight = KnownValue(value)
				} else {
					result.fields = append(result.fields, missing(cmdOSDTree, "osd.crush_weight", "field_missing"))
				}
			} else {
				result.fields = append(result.fields, missing(cmdOSDTree, "osd.crush_weight", "field_missing"))
			}
			if reweightRaw, ok := obj["reweight"]; ok && present(reweightRaw) {
				if value, ok := parseFloat64(reweightRaw); ok {
					osd.reweight = KnownValue(value)
				} else {
					result.fields = append(result.fields, missing(cmdOSDTree, "osd.reweight", "field_missing"))
				}
			} else {
				result.fields = append(result.fields, missing(cmdOSDTree, "osd.reweight", "field_missing"))
			}
			result.osds[id] = osd
			result.nodes[id] = treeNodeInfo{id: id, kindRaw: "osd", objectType: "ceph_osd", isOSD: true}
			result.counts["osd"]++
			continue
		}
		name, _ := parseString(obj["name"])
		name = strings.TrimSpace(name)
		if name == "" {
			name = fmt.Sprintf("%s-%d", rawType, id)
			result.fields = append(result.fields, missing(cmdOSDTree, "tree.name", "field_missing"))
		}
		children := []int64{}
		if childrenRaw, ok := obj["children"]; ok {
			parsed, err := parseInt64ArrayStrict(childrenRaw)
			if err != nil {
				return result, err
			}
			children = parsed
		}
		objectType := bucketObjectType(rawType)
		alias := aliasFor(digest, rawType, name)
		result.nodes[id] = treeNodeInfo{id: id, kindRaw: rawType, alias: alias, objectType: objectType, children: children}
		result.buckets = append(result.buckets, TreeBucket{
			ID: treeBucketID(digest, id, objectType), ClusterID: "ceph_cluster:" + digest, ObjectType: objectType,
			TreeID: id, Type: rawType, Alias: alias, Children: append([]int64(nil), children...),
		})
		result.counts[rawType]++
	}
	for _, info := range result.nodes {
		if info.isOSD {
			continue
		}
		for _, child := range info.children {
			if _, ok := result.nodes[child]; !ok {
				result.fields = append(result.fields, missing(cmdOSDTree, "tree.child", "field_missing"))
			}
		}
	}
	sort.Slice(result.buckets, func(i, j int) bool { return result.buckets[i].TreeID < result.buckets[j].TreeID })
	return result, nil
}

func parseOSDMetadata(raw []byte) (map[int64]string, []MissingField, error) {
	versions := map[int64]string{}
	fields := []MissingField{}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return versions, fields, errMalformed
	}
	entries := []json.RawMessage{}
	switch trimmed[0] {
	case '[':
		if json.Unmarshal(trimmed, &entries) != nil || entries == nil {
			return versions, fields, errMalformed
		}
	case '{':
		var top map[string]json.RawMessage
		if json.Unmarshal(trimmed, &top) != nil || top == nil {
			return versions, fields, errMalformed
		}
		if _, single := top["id"]; single {
			entries = append(entries, trimmed)
		} else {
			keys := make([]string, 0, len(top))
			for key := range top {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			for _, key := range keys {
				entries = append(entries, top[key])
			}
		}
	default:
		return versions, fields, errMalformed
	}
	for _, entry := range entries {
		obj, ok := decodeObject(entry)
		if !ok {
			return versions, fields, errMalformed
		}
		id, ok := parseInt64(obj["id"])
		if !ok {
			id, ok = parseInt64(obj["osd"])
		}
		if !ok {
			return versions, fields, errMalformed
		}
		rawVersion := ""
		for _, key := range []string{"ceph_version_short", "ceph_version", "version"} {
			if value, ok := parseString(obj[key]); ok && strings.TrimSpace(value) != "" {
				rawVersion = value
				break
			}
		}
		version := normalizeCephVersion(rawVersion)
		if version == "unknown" {
			fields = append(fields, missing(cmdOSDMetadata, "osd.version", "field_missing"))
		}
		versions[id] = version
	}
	return versions, fields, nil
}

func parsePGStat(raw []byte) (Observed[PGSummary], Observed[Capacity], []MissingField, error) {
	fields := []MissingField{}
	root, ok := decodeObject(raw)
	if !ok {
		return UnknownValue[PGSummary](), UnknownValue[Capacity](), fields, errMalformed
	}
	pg := PGSummary{}
	anyPG := false
	if pgRaw, ok := root["num_pgs"]; ok && present(pgRaw) {
		value, ok := parseInt64(pgRaw)
		if !ok || value < 0 {
			return UnknownValue[PGSummary](), UnknownValue[Capacity](), fields, errMalformed
		}
		pg.Count, anyPG = KnownValue(value), true
	} else if pgRaw, ok := root["pgs"]; ok && present(pgRaw) {
		value, ok := parseInt64(pgRaw)
		if !ok || value < 0 {
			return UnknownValue[PGSummary](), UnknownValue[Capacity](), fields, errMalformed
		}
		pg.Count, anyPG = KnownValue(value), true
	} else {
		fields = append(fields, missing(cmdPGStat, "pg.count", "field_missing"))
	}
	if statesRaw, ok := root["pgs_by_state"]; ok && present(statesRaw) {
		states, valid := parsePGStates(statesRaw)
		if !valid {
			return UnknownValue[PGSummary](), UnknownValue[Capacity](), fields, errMalformed
		}
		pg.ByState, anyPG = KnownValue(states), true
	} else {
		fields = append(fields, missing(cmdPGStat, "pg.by_state", "field_missing"))
	}
	if objectsRaw, ok := root["num_objects"]; ok && present(objectsRaw) {
		value, ok := parseInt64(objectsRaw)
		if !ok || value < 0 {
			return UnknownValue[PGSummary](), UnknownValue[Capacity](), fields, errMalformed
		}
		pg.Objects, anyPG = KnownValue(value), true
	}
	capacity := Capacity{}
	anyCap := false
	if raw, ok := root["bytes_total"]; ok && present(raw) {
		if value, ok := parseInt64(raw); ok && value >= 0 {
			capacity.TotalBytes, anyCap = KnownValue(value), true
		}
	}
	if raw, ok := root["bytes_used"]; ok && present(raw) {
		if value, ok := parseInt64(raw); ok && value >= 0 {
			capacity.UsedBytes, anyCap = KnownValue(value), true
		}
	}
	if raw, ok := root["bytes_avail"]; ok && present(raw) {
		if value, ok := parseInt64(raw); ok && value >= 0 {
			capacity.AvailBytes, anyCap = KnownValue(value), true
		}
	}
	pgObserved := UnknownValue[PGSummary]()
	if anyPG {
		pgObserved = KnownValue(pg)
	}
	capObserved := UnknownValue[Capacity]()
	if anyCap {
		capObserved = KnownValue(capacity)
	}
	return pgObserved, capObserved, fields, nil
}

func parseDF(raw []byte) (Observed[Capacity], []MissingField, error) {
	fields := []MissingField{}
	root, ok := decodeObject(raw)
	if !ok {
		return UnknownValue[Capacity](), fields, errMalformed
	}
	statsRaw, ok := root["stats"]
	if !ok || isNull(statsRaw) {
		for _, field := range []string{"capacity.total", "capacity.used", "capacity.avail", "capacity.used_ratio"} {
			fields = append(fields, missing(cmdDF, field, "field_missing"))
		}
		return UnknownValue[Capacity](), fields, nil
	}
	stats, ok := decodeObject(statsRaw)
	if !ok {
		return UnknownValue[Capacity](), fields, errMalformed
	}
	capacity := Capacity{}
	anyKnown := false
	if raw, ok := stats["total_bytes"]; ok && present(raw) {
		value, ok := parseInt64(raw)
		if !ok || value < 0 {
			return UnknownValue[Capacity](), fields, errMalformed
		}
		capacity.TotalBytes, anyKnown = KnownValue(value), true
	} else {
		fields = append(fields, missing(cmdDF, "capacity.total", "field_missing"))
	}
	if raw, ok := stats["total_used_raw_bytes"]; ok && present(raw) {
		value, ok := parseInt64(raw)
		if !ok || value < 0 {
			return UnknownValue[Capacity](), fields, errMalformed
		}
		capacity.UsedBytes, anyKnown = KnownValue(value), true
	} else if raw, ok := stats["total_used_bytes"]; ok && present(raw) {
		value, ok := parseInt64(raw)
		if !ok || value < 0 {
			return UnknownValue[Capacity](), fields, errMalformed
		}
		capacity.UsedBytes, anyKnown = KnownValue(value), true
	} else {
		fields = append(fields, missing(cmdDF, "capacity.used", "field_missing"))
	}
	if raw, ok := stats["total_avail_bytes"]; ok && present(raw) {
		value, ok := parseInt64(raw)
		if !ok || value < 0 {
			return UnknownValue[Capacity](), fields, errMalformed
		}
		capacity.AvailBytes, anyKnown = KnownValue(value), true
	} else {
		fields = append(fields, missing(cmdDF, "capacity.avail", "field_missing"))
	}
	if raw, ok := stats["total_used_raw_ratio"]; ok && present(raw) {
		value, ok := parseFloat64(raw)
		if !ok || value < 0 || value > 1 {
			return UnknownValue[Capacity](), fields, errMalformed
		}
		capacity.UsedRatio, anyKnown = KnownValue(value), true
	} else {
		fields = append(fields, missing(cmdDF, "capacity.used_ratio", "field_missing"))
	}
	if !anyKnown {
		return UnknownValue[Capacity](), fields, nil
	}
	return KnownValue(capacity), fields, nil
}
