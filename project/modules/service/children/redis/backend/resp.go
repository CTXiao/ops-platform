package backend

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
)

const (
	maxRESPDepth       = 8
	maxRESPElements    = 4096
	maxRESPBulkBytes   = 1 << 20
	maxClusterNodeLine = 4096
)

// respValue is the decoded RESP2 value used by the pure parsers.
type respValue struct {
	kind byte // '+', '-', ':', '$', '*'
	str  string
	num  int64
	arr  []respValue
	null bool
}

// ParseRESP parses one complete RESP2 frame. Errors are generic and never echo
// reply bytes.
func ParseRESP(data []byte) (respValue, error) {
	// Only leading whitespace may be ignored; trailing CRLF is part of the frame.
	trimmed := bytes.TrimLeft(data, " \t\r\n")
	if len(trimmed) == 0 {
		return respValue{}, ErrMalformedReply
	}
	value, next, err := parseRESPAt(trimmed, 0, 0)
	if err != nil {
		return respValue{}, err
	}
	if next != len(trimmed) && len(bytes.TrimSpace(trimmed[next:])) > 0 {
		return respValue{}, ErrMalformedReply
	}
	return value, nil
}

func parseRESPAt(data []byte, offset, depth int) (respValue, int, error) {
	if depth > maxRESPDepth || offset >= len(data) {
		return respValue{}, offset, ErrMalformedReply
	}
	kind := data[offset]
	lineEnd := bytes.Index(data[offset:], []byte("\r\n"))
	if lineEnd < 0 {
		return respValue{}, offset, ErrMalformedReply
	}
	line := string(data[offset+1 : offset+lineEnd])
	next := offset + lineEnd + 2
	switch kind {
	case '+', '-':
		return respValue{kind: kind, str: line}, next, nil
	case ':':
		value, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			return respValue{}, offset, ErrMalformedReply
		}
		return respValue{kind: ':', num: value}, next, nil
	case '$':
		length, err := strconv.Atoi(line)
		if err != nil || length < -1 || length > maxRESPBulkBytes {
			return respValue{}, offset, ErrMalformedReply
		}
		if length == -1 {
			return respValue{kind: '$', null: true}, next, nil
		}
		if next+length+2 > len(data) || data[next+length] != '\r' || data[next+length+1] != '\n' {
			return respValue{}, offset, ErrMalformedReply
		}
		return respValue{kind: '$', str: string(data[next : next+length])}, next + length + 2, nil
	case '*':
		count, err := strconv.Atoi(line)
		if err != nil || count < -1 || count > maxRESPElements {
			return respValue{}, offset, ErrMalformedReply
		}
		if count == -1 {
			return respValue{kind: '*', null: true}, next, nil
		}
		items := make([]respValue, 0, count)
		cursor := next
		for index := 0; index < count; index++ {
			item, after, itemErr := parseRESPAt(data, cursor, depth+1)
			if itemErr != nil {
				return respValue{}, offset, itemErr
			}
			items = append(items, item)
			cursor = after
		}
		return respValue{kind: '*', arr: items}, cursor, nil
	default:
		return respValue{}, offset, ErrMalformedReply
	}
}

// decodeReply accepts either a RESP2 frame or an inline text snapshot (used by
// synthetic INFO/CLUSTER NODES fixtures). Server error frames are mapped to
// sentinel errors without exposing their raw text.
func decodeReply(payload []byte) (respValue, error) {
	trimmed := bytes.TrimSpace(payload)
	if len(trimmed) == 0 {
		return respValue{kind: '$', str: ""}, nil
	}
	// Pass the original payload to ParseRESP so the frame's final CRLF survives.
	switch trimmed[0] {
	case '+', '-', ':', '$', '*':
		value, err := ParseRESP(payload)
		if err != nil {
			return respValue{}, err
		}
		if value.kind == '-' {
			return respValue{}, classifyReplyError(value.str)
		}
		return value, nil
	default:
		return respValue{kind: '$', str: string(payload)}, nil
	}
}

func classifyReplyError(message string) error {
	lower := strings.ToLower(strings.TrimSpace(message))
	switch {
	case strings.Contains(lower, "noauth") || strings.Contains(lower, "authentication required"):
		return ErrAuthRequired
	case strings.Contains(lower, "wrongpass") || strings.Contains(lower, "invalid password") || strings.Contains(lower, "invalid username-password"):
		return ErrAuthFailed
	case strings.Contains(lower, "unknown command") || strings.Contains(lower, "unknown subcommand") || strings.Contains(lower, "unknown section"):
		return ErrUnsupported
	default:
		return ErrRemoteError
	}
}

func (v respValue) text() (string, error) {
	if (v.kind == '$' || v.kind == '+') && !v.null {
		return v.str, nil
	}
	if v.kind == ':' {
		return strconv.FormatInt(v.num, 10), nil
	}
	return "", ErrMalformedReply
}

func (v respValue) integer() (int64, error) {
	if v.kind == ':' {
		return v.num, nil
	}
	if v.kind == '$' && !v.null {
		n, err := strconv.ParseInt(strings.TrimSpace(v.str), 10, 64)
		if err != nil {
			return 0, ErrMalformedReply
		}
		return n, nil
	}
	return 0, ErrMalformedReply
}

func (v respValue) items() ([]respValue, error) {
	if v.kind != '*' || v.null {
		return nil, ErrMalformedReply
	}
	return v.arr, nil
}

func bytesText(value respValue) (string, bool) {
	if (value.kind == '$' && !value.null) || value.kind == '+' {
		return value.str, true
	}
	if value.kind == ':' {
		return strconv.FormatInt(value.num, 10), true
	}
	return "", false
}

// textReply extracts the text payload of INFO-like replies (RESP bulk string
// or inline text snapshot).
func textReply(value respValue) (string, error) {
	if value.kind == '$' && !value.null {
		return value.str, nil
	}
	if value.kind == '+' {
		return value.str, nil
	}
	return "", ErrMalformedReply
}

// ---- INFO parsing ----

// InfoData maps lower-case section names to key/value pairs.
type InfoData map[string]map[string]string

// ParseInfo parses INFO text into sections. It never returns raw text to callers
// other than this parsed map; output builders whitelist fields explicitly.
func ParseInfo(text string) InfoData {
	data := InfoData{}
	section := "default"
	for _, rawLine := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			name := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(line, "#")))
			if name != "" {
				section = name
			}
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		if key == "" {
			continue
		}
		if data[section] == nil {
			data[section] = map[string]string{}
		}
		data[section][key] = strings.TrimSpace(value)
	}
	return data
}

// ServerInfoView is the safe subset of INFO server.
type ServerInfoView struct {
	RedisVersion string
	RedisMode    string
	TCPPort      *int
	Missing      []string
}

// ParseServerInfo extracts only observed version/mode/port fields.
func ParseServerInfo(info InfoData) ServerInfoView {
	view := ServerInfoView{}
	section := info["server"]
	if value := section["redis_version"]; value != "" {
		view.RedisVersion = sanitizeToken(value, 40)
	} else {
		view.Missing = append(view.Missing, "redis_version")
	}
	if value := section["redis_mode"]; value != "" {
		view.RedisMode = strings.ToLower(sanitizeToken(value, 24))
	}
	if value := section["tcp_port"]; value != "" {
		if port, err := strconv.Atoi(value); err == nil && port > 0 && port <= 65535 {
			view.TCPPort = &port
		} else {
			view.Missing = append(view.Missing, "tcp_port")
		}
	}
	return view
}

// ReplicaLinkView is a master-observed replica link without raw address.
type ReplicaLinkView struct {
	Ref    string
	Port   int
	State  string
	Offset *int64
	Lag    *int64
}

// ReplicationView is the safe structured subset of INFO replication.
type ReplicationView struct {
	Role                     string
	ConnectedSlaves          *int
	MasterRef                *string
	MasterHostObserved       bool
	MasterEndpointUnresolved bool
	MasterLinkStatus         string
	MasterLinkDownTime       *int64
	MasterSyncInProgress     *bool
	ReadOnly                 *bool
	ReplicaOffset            *int64
	MasterReplOffset         *int64
	ReplicaPriority          *int
	ReplicaLinks             []ReplicaLinkView
	Missing                  []string
}

func appendMissingField(view *ReplicationView, field string) {
	for _, existing := range view.Missing {
		if existing == field {
			return
		}
	}
	view.Missing = append(view.Missing, field)
}

// ParseReplicationInfo normalizes role and replication fields. Addresses are
// irreversibly referenced; raw host values are discarded.
func ParseReplicationInfo(info InfoData) ReplicationView {
	view := ReplicationView{}
	section := info["replication"]
	role := strings.ToLower(strings.TrimSpace(section["role"]))
	switch role {
	case "master":
		view.Role = "master"
	case "slave", "replica":
		view.Role = "replica"
	case "":
		view.Role = "unknown"
		view.Missing = append(view.Missing, "role")
	default:
		view.Role = "unknown"
		view.Missing = append(view.Missing, "role")
	}
	if value, ok := section["connected_slaves"]; ok {
		if n, err := strconv.Atoi(value); err == nil && n >= 0 {
			view.ConnectedSlaves = &n
		} else {
			view.Missing = append(view.Missing, "connected_slaves")
		}
	}
	// A replica's master reference is only definite when the observed host AND
	// a valid explicit port are both present. Never default a missing or invalid
	// master_port to 6379: keep MasterRef nil and record the missing field.
	if view.Role == "replica" {
		host := strings.TrimSpace(section["master_host"])
		if host == "" {
			appendMissingField(&view, "master_host")
		} else {
			view.MasterHostObserved = true
			if port, ok := parseStrictDecimalPort(section["master_port"]); !ok {
				view.MasterEndpointUnresolved = true
				appendMissingField(&view, "master_port")
			} else {
				ref := AddrRef(host, port)
				view.MasterRef = &ref
			}
		}
	}
	if status := strings.ToLower(strings.TrimSpace(section["master_link_status"])); status != "" {
		view.MasterLinkStatus = sanitizeToken(status, 24)
	}
	if value, ok := section["master_link_down_time"]; ok {
		if n, err := strconv.ParseInt(value, 10, 64); err == nil && n >= 0 {
			view.MasterLinkDownTime = &n
		}
	}
	if value, ok := section["master_sync_in_progress"]; ok {
		if b, ok := parseBool01(value); ok {
			view.MasterSyncInProgress = &b
		}
	}
	if value := firstNonEmpty(section["slave_read_only"], section["replica_read_only"]); value != "" {
		if b, ok := parseBool01(value); ok {
			view.ReadOnly = &b
		}
	}
	if value := firstNonEmpty(section["slave_repl_offset"], section["replica_repl_offset"]); value != "" {
		if n, err := strconv.ParseInt(value, 10, 64); err == nil && n >= 0 {
			view.ReplicaOffset = &n
		}
	}
	if value := section["master_repl_offset"]; value != "" {
		if n, err := strconv.ParseInt(value, 10, 64); err == nil && n >= 0 {
			view.MasterReplOffset = &n
		}
	}
	if value := firstNonEmpty(section["slave_priority"], section["replica_priority"]); value != "" {
		if n, err := strconv.Atoi(value); err == nil && n >= 0 {
			view.ReplicaPriority = &n
		}
	}
	for index := 0; index < 64; index++ {
		prefix := "slave"
		raw, ok := section["slave"+strconv.Itoa(index)]
		if !ok {
			prefix = "replica"
			raw, ok = section["replica"+strconv.Itoa(index)]
		}
		if !ok {
			break
		}
		fields := parseKVTokens(raw)
		host := strings.TrimSpace(fields["ip"])
		if host == "" {
			appendMissingField(&view, prefix+"_ip")
			appendMissingField(&view, prefix+"_ip:"+strconv.Itoa(index))
			continue
		}
		port, portOK := parseStrictDecimalPort(fields["port"])
		if !portOK {
			appendMissingField(&view, prefix+"_port")
			appendMissingField(&view, prefix+"_port:"+strconv.Itoa(index))
			continue
		}
		link := ReplicaLinkView{Ref: AddrRef(host, port), Port: port, State: sanitizeToken(fields["state"], 24)}
		if n, err := strconv.ParseInt(fields["offset"], 10, 64); err == nil && n >= 0 {
			link.Offset = &n
		}
		if n, err := strconv.ParseInt(fields["lag"], 10, 64); err == nil && n >= 0 {
			link.Lag = &n
		}
		view.ReplicaLinks = append(view.ReplicaLinks, link)
	}
	return view
}

// parseStrictDecimalPort accepts only an unsigned decimal integer in 1..65535.
// It rejects empty values, signs, whitespace, non-digits and out-of-range ports.
func parseStrictDecimalPort(raw string) (int, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 5 {
		return 0, false
	}
	for index := 0; index < len(raw); index++ {
		if raw[index] < '0' || raw[index] > '9' {
			return 0, false
		}
	}
	port, err := strconv.Atoi(raw)
	if err != nil || port < 1 || port > 65535 {
		return 0, false
	}
	return port, true
}

// validReplicaLink reports whether a replica link has a definite, bounded
// identity. Callers must never create instances or edges for port 0/guessed refs.
func validReplicaLink(link ReplicaLinkView) bool {
	return strings.TrimSpace(link.Ref) != "" && link.Port >= 1 && link.Port <= 65535
}

func parseKVTokens(raw string) map[string]string {
	out := map[string]string{}
	for _, token := range strings.Split(raw, ",") {
		key, value, ok := strings.Cut(token, "=")
		if ok {
			out[strings.ToLower(strings.TrimSpace(key))] = strings.TrimSpace(value)
		}
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func parseBool01(value string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "yes", "true":
		return true, true
	case "0", "no", "false":
		return false, true
	default:
		return false, false
	}
}

// KeyspaceDB is the observed statistics for one database; no key names or
// values are parsed or represented.
type KeyspaceDB struct {
	DB      int    `json:"db"`
	Keys    int64  `json:"keys"`
	Expires int64  `json:"expires"`
	AvgTTL  *int64 `json:"avg_ttl,omitempty"`
}

// KeyspaceView is the keyspace statistics summary.
type KeyspaceView struct {
	Databases []KeyspaceDB `json:"databases"`
	Malformed int          `json:"malformed,omitempty"`
}

// ParseKeyspaceInfo extracts only db index, key count, expires count and avg_ttl.
func ParseKeyspaceInfo(info InfoData) KeyspaceView {
	view := KeyspaceView{Databases: []KeyspaceDB{}}
	for key, raw := range info["keyspace"] {
		if !strings.HasPrefix(key, "db") {
			continue
		}
		index, err := strconv.Atoi(strings.TrimPrefix(key, "db"))
		if err != nil || index < 0 {
			view.Malformed++
			continue
		}
		fields := parseKVTokens(raw)
		keysValue, keysOK := fields["keys"]
		keys, keysErr := strconv.ParseInt(keysValue, 10, 64)
		if !keysOK || keysErr != nil {
			view.Malformed++
			continue
		}
		expires := int64(0)
		if value, ok := fields["expires"]; ok {
			parsed, err := strconv.ParseInt(value, 10, 64)
			if err != nil || parsed < 0 {
				view.Malformed++
				continue
			}
			expires = parsed
		}
		entry := KeyspaceDB{DB: index, Keys: keys, Expires: expires}
		if value, ok := fields["avg_ttl"]; ok {
			if parsed, err := strconv.ParseInt(value, 10, 64); err == nil && parsed >= 0 {
				entry.AvgTTL = &parsed
			}
		}
		view.Databases = append(view.Databases, entry)
	}
	sortKeyspace(view.Databases)
	return view
}

func sortKeyspace(items []KeyspaceDB) {
	for i := 1; i < len(items); i++ {
		for j := i; j > 0 && items[j].DB < items[j-1].DB; j-- {
			items[j], items[j-1] = items[j-1], items[j]
		}
	}
}

// ---- ROLE parsing ----

// RoleView is the normalized ROLE reply without raw addresses.
type RoleView struct {
	Role      string
	Offset    *int64
	State     string
	MasterRef *string
	Replicas  []ReplicaLinkView
}

// ParseRole parses ROLE master/slave/sentinel replies.
func ParseRole(value respValue) (RoleView, error) {
	items, err := value.items()
	if err != nil || len(items) == 0 {
		return RoleView{}, ErrMalformedReply
	}
	role, ok := bytesText(items[0])
	if !ok {
		return RoleView{}, ErrMalformedReply
	}
	view := RoleView{Role: "unknown"}
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "master":
		view.Role = "master"
		if len(items) > 1 {
			if offset, err := items[1].integer(); err == nil && offset >= 0 {
				view.Offset = &offset
			}
		}
		if len(items) > 2 && items[2].kind == '*' && !items[2].null {
			for _, entry := range items[2].arr {
				replicas, err := entry.items()
				if err != nil || len(replicas) < 2 {
					return RoleView{}, ErrMalformedReply
				}
				host, okHost := bytesText(replicas[0])
				port, errPort := replicas[1].integer()
				if !okHost || errPort != nil || port <= 0 || port > 65535 {
					return RoleView{}, ErrMalformedReply
				}
				link := ReplicaLinkView{Ref: AddrRef(host, int(port)), Port: int(port)}
				if len(replicas) > 2 {
					if offset, err := replicas[2].integer(); err == nil && offset >= 0 {
						link.Offset = &offset
					}
				}
				view.Replicas = append(view.Replicas, link)
			}
		}
	case "slave", "replica":
		view.Role = "replica"
		if len(items) < 5 {
			return RoleView{}, ErrMalformedReply
		}
		host, okHost := bytesText(items[1])
		port, errPort := items[2].integer()
		if !okHost || errPort != nil || port <= 0 || port > 65535 {
			return RoleView{}, ErrMalformedReply
		}
		ref := AddrRef(host, int(port))
		view.MasterRef = &ref
		state, okState := bytesText(items[3])
		if !okState {
			return RoleView{}, ErrMalformedReply
		}
		view.State = sanitizeToken(state, 24)
		if offset, err := items[4].integer(); err == nil && offset >= 0 {
			view.Offset = &offset
		}
	case "sentinel":
		view.Role = "sentinel"
	default:
		return view, nil
	}
	return view, nil
}

// ---- Sentinel parsing ----

// SentinelMasterView is the normalized SENTINEL master reply.
type SentinelMasterView struct {
	Name              string
	MasterRef         string
	Port              int
	Flags             []string
	RoleReported      string
	Quorum            *int
	NumSlaves         *int
	NumOtherSentinels *int
	Missing           []string
}

func kvMap(value respValue) (map[string]respValue, error) {
	items, err := value.items()
	if err != nil {
		return nil, err
	}
	if len(items)%2 != 0 {
		return nil, ErrMalformedReply
	}
	out := map[string]respValue{}
	for index := 0; index < len(items); index += 2 {
		key, ok := bytesText(items[index])
		if !ok {
			return nil, ErrMalformedReply
		}
		out[strings.ToLower(strings.TrimSpace(key))] = items[index+1]
	}
	return out, nil
}

// ParseSentinelMaster parses the flat key/value reply. Missing fields are
// reported explicitly and never replaced with zero.
func ParseSentinelMaster(value respValue) (SentinelMasterView, error) {
	fields, err := kvMap(value)
	if err != nil {
		return SentinelMasterView{}, ErrMalformedReply
	}
	view := SentinelMasterView{}
	if raw, ok := fields["name"]; ok {
		if name, ok := bytesText(raw); ok {
			view.Name = sanitizeToken(name, 128)
		}
	}
	if view.Name == "" {
		view.Missing = append(view.Missing, "name")
	}
	host := ""
	if raw, ok := fields["ip"]; ok {
		if text, ok := bytesText(raw); ok {
			host = strings.TrimSpace(text)
		}
	}
	port, portOK := kvInt(fields, "port")
	if host != "" && portOK && port > 0 && port <= 65535 {
		view.Port = int(port)
		view.MasterRef = AddrRef(host, view.Port)
	} else {
		view.Missing = append(view.Missing, "endpoint")
	}
	if raw, ok := fields["flags"]; ok {
		if flags, ok := bytesText(raw); ok {
			view.Flags = sanitizeFlags(flags)
		}
	}
	if len(view.Flags) == 0 {
		view.Missing = append(view.Missing, "flags")
	}
	if raw, ok := fields["role-reported"]; ok {
		if role, ok := bytesText(raw); ok {
			view.RoleReported = normalizeRoleToken(role)
		}
	}
	view.Quorum = kvOptionalInt(fields, "quorum", &view.Missing)
	view.NumSlaves = kvOptionalInt(fields, "num-slaves", &view.Missing)
	view.NumOtherSentinels = kvOptionalInt(fields, "num-other-sentinels", &view.Missing)
	return view, nil
}

func kvInt(fields map[string]respValue, key string) (int64, bool) {
	raw, ok := fields[key]
	if !ok {
		return 0, false
	}
	value, err := raw.integer()
	if err != nil {
		return 0, false
	}
	return value, true
}

func kvOptionalInt(fields map[string]respValue, key string, missing *[]string) *int {
	value, ok := kvInt(fields, key)
	if !ok || value < 0 {
		*missing = append(*missing, key)
		return nil
	}
	n := int(value)
	return &n
}

// ParseSentinelMasterAddr parses SENTINEL get-master-addr-by-name into a hashed ref.
func ParseSentinelMasterAddr(value respValue) (string, int, error) {
	items, err := value.items()
	if err != nil || len(items) != 2 {
		return "", 0, ErrMalformedReply
	}
	host, ok := bytesText(items[0])
	if !ok || strings.TrimSpace(host) == "" {
		return "", 0, ErrMalformedReply
	}
	port, err := items[1].integer()
	if err != nil || port <= 0 || port > 65535 {
		return "", 0, ErrMalformedReply
	}
	return AddrRef(host, int(port)), int(port), nil
}

// SentinelReplicaView is a normalized SENTINEL replicas entry.
type SentinelReplicaView struct {
	Ref                string
	Port               int
	Flags              []string
	RoleReported       string
	MasterLinkStatus   string
	MasterLinkDownTime *int64
	ReplicaOffset      *int64
	ReplicaPriority    *int
	Missing            []string
}

// ParseSentinelReplicas parses SENTINEL replicas replies.
func ParseSentinelReplicas(value respValue) ([]SentinelReplicaView, error) {
	if value.kind != '*' {
		return nil, ErrMalformedReply
	}
	if value.null {
		return []SentinelReplicaView{}, nil
	}
	views := make([]SentinelReplicaView, 0, len(value.arr))
	for _, entry := range value.arr {
		fields, err := kvMap(entry)
		if err != nil {
			return nil, ErrMalformedReply
		}
		view := SentinelReplicaView{}
		host := ""
		if raw, ok := fields["ip"]; ok {
			if text, ok := bytesText(raw); ok {
				host = strings.TrimSpace(text)
			}
		}
		port, portOK := kvInt(fields, "port")
		if host != "" && portOK && port > 0 && port <= 65535 {
			view.Port = int(port)
			view.Ref = AddrRef(host, view.Port)
		} else {
			view.Missing = append(view.Missing, "endpoint")
		}
		if raw, ok := fields["flags"]; ok {
			if text, ok := bytesText(raw); ok {
				view.Flags = sanitizeFlags(text)
			}
		}
		if len(view.Flags) == 0 {
			view.Missing = append(view.Missing, "flags")
		}
		if raw, ok := fields["role-reported"]; ok {
			if text, ok := bytesText(raw); ok {
				view.RoleReported = normalizeRoleToken(text)
			}
		}
		if raw, ok := fields["master_link_status"]; ok {
			if text, ok := bytesText(raw); ok {
				view.MasterLinkStatus = sanitizeToken(strings.ToLower(text), 24)
			}
		}
		if view.MasterLinkStatus == "" {
			view.Missing = append(view.Missing, "master_link_status")
		}
		if raw, ok := fields["master_link_down_time"]; ok {
			if n, err := raw.integer(); err == nil && n >= 0 {
				view.MasterLinkDownTime = &n
			}
		}
		if offset := firstPresentInt(fields, "slave_repl_offset", "replica_repl_offset"); offset != nil {
			view.ReplicaOffset = offset
		}
		if priority := firstPresentInt(fields, "slave_priority", "replica_priority"); priority != nil {
			if *priority >= 0 {
				n := int(*priority)
				view.ReplicaPriority = &n
			}
		}
		views = append(views, view)
	}
	return views, nil
}

func firstPresentInt(fields map[string]respValue, keys ...string) *int64 {
	for _, key := range keys {
		if raw, ok := fields[key]; ok {
			if n, err := raw.integer(); err == nil && n >= 0 {
				return &n
			}
		}
	}
	return nil
}

// SentinelPeerView is a normalized SENTINEL sentinels entry.
type SentinelPeerView struct {
	Ref      string
	Port     int
	Flags    []string
	RunIDRef string
	Missing  []string
}

// ParseSentinelSentinels parses SENTINEL sentinels replies.
func ParseSentinelSentinels(value respValue) ([]SentinelPeerView, error) {
	if value.kind != '*' {
		return nil, ErrMalformedReply
	}
	if value.null {
		return []SentinelPeerView{}, nil
	}
	views := make([]SentinelPeerView, 0, len(value.arr))
	for _, entry := range value.arr {
		fields, err := kvMap(entry)
		if err != nil {
			return nil, ErrMalformedReply
		}
		view := SentinelPeerView{}
		host := ""
		if raw, ok := fields["ip"]; ok {
			if text, ok := bytesText(raw); ok {
				host = strings.TrimSpace(text)
			}
		}
		port, portOK := kvInt(fields, "port")
		if host != "" && portOK && port > 0 && port <= 65535 {
			view.Port = int(port)
			view.Ref = AddrRef(host, view.Port)
		} else {
			view.Missing = append(view.Missing, "endpoint")
		}
		if raw, ok := fields["flags"]; ok {
			if text, ok := bytesText(raw); ok {
				view.Flags = sanitizeFlags(text)
			}
		}
		if raw, ok := fields["runid"]; ok {
			if text, ok := bytesText(raw); ok && text != "" {
				view.RunIDRef = "run-" + shortHash(text)
			}
		}
		views = append(views, view)
	}
	return views, nil
}

// ---- Cluster parsing ----

// ClusterInfoView is the observed CLUSTER INFO summary.
type ClusterInfoView struct {
	State         string
	KnownNodes    *int64
	Size          *int64
	SlotsAssigned *int64
	SlotsOK       *int64
	SlotsPFail    *int64
	SlotsFail     *int64
	Missing       []string
}

// ParseClusterInfo parses CLUSTER INFO key:value text.
func ParseClusterInfo(text string) ClusterInfoView {
	fields := map[string]string{}
	for _, rawLine := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(rawLine)
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		fields[strings.ToLower(strings.TrimSpace(key))] = strings.TrimSpace(value)
	}
	view := ClusterInfoView{}
	if state := strings.ToLower(sanitizeToken(fields["cluster_state"], 24)); state != "" {
		view.State = state
	} else {
		view.Missing = append(view.Missing, "cluster_state")
	}
	view.KnownNodes = clusterInt(fields, "cluster_known_nodes", &view.Missing)
	view.Size = clusterInt(fields, "cluster_size", &view.Missing)
	view.SlotsAssigned = clusterInt(fields, "cluster_slots_assigned", &view.Missing)
	view.SlotsOK = clusterInt(fields, "cluster_slots_ok", &view.Missing)
	view.SlotsPFail = clusterInt(fields, "cluster_slots_pfail", &view.Missing)
	view.SlotsFail = clusterInt(fields, "cluster_slots_fail", &view.Missing)
	return view
}

func clusterInt(fields map[string]string, key string, missing *[]string) *int64 {
	raw, ok := fields[key]
	if !ok {
		*missing = append(*missing, key)
		return nil
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value < 0 {
		*missing = append(*missing, key)
		return nil
	}
	return &value
}

// SlotRange is an inclusive slot interval.
type SlotRange struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// ClusterNodeView is a normalized CLUSTER NODES line without raw ID/address.
type ClusterNodeView struct {
	NodeRef     string
	Role        string
	Port        int
	Flags       []string
	MasterRef   string
	LinkState   string
	ConfigEpoch *int64
	SlotRanges  []SlotRange
	SlotCount   int64
	Missing     []string
}

// ParseClusterNodes parses CLUSTER NODES text and derives roles strictly from
// observed flags and replica master IDs, never from address adjacency.
func ParseClusterNodes(text string) ([]ClusterNodeView, error) {
	normalized := strings.ReplaceAll(text, "\r\n", "\n")
	var views []ClusterNodeView
	for _, rawLine := range strings.Split(normalized, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		if len(line) > maxClusterNodeLine {
			return nil, ErrMalformedReply
		}
		fields := strings.Fields(line)
		if len(fields) < 8 {
			return nil, ErrMalformedReply
		}
		nodeID := fields[0]
		if nodeID == "" {
			return nil, ErrMalformedReply
		}
		view := ClusterNodeView{NodeRef: NodeRef(nodeID), Role: "unknown"}
		if port, ok := clusterAddrPort(fields[1]); ok {
			view.Port = port
		} else {
			view.Missing = append(view.Missing, "address")
		}
		flags := sanitizeFlags(fields[2])
		view.Flags = flags
		if len(flags) == 0 {
			view.Missing = append(view.Missing, "flags")
		} else {
			hasMaster := containsToken(flags, "master")
			hasReplica := containsToken(flags, "slave") || containsToken(flags, "replica")
			switch {
			case hasMaster && !hasReplica:
				view.Role = "master"
			case hasReplica && !hasMaster:
				view.Role = "replica"
			default:
				view.Role = "unknown"
				view.Missing = append(view.Missing, "role")
			}
		}
		masterID := fields[3]
		if view.Role == "replica" {
			if masterID == "" || masterID == "-" {
				view.Missing = append(view.Missing, "master_ref")
			} else {
				view.MasterRef = NodeRef(masterID)
			}
		}
		if epoch, err := strconv.ParseInt(fields[6], 10, 64); err == nil && epoch >= 0 {
			view.ConfigEpoch = &epoch
		} else {
			view.Missing = append(view.Missing, "config_epoch")
		}
		view.LinkState = strings.ToLower(sanitizeToken(fields[7], 24))
		if view.LinkState == "" {
			view.Missing = append(view.Missing, "link_state")
		}
		for _, token := range fields[8:] {
			if strings.HasPrefix(token, "[") {
				// Migration markers are not settled slot assignments.
				continue
			}
			slotRange, ok := parseSlotToken(token)
			if !ok {
				view.Missing = append(view.Missing, "slot_range")
				continue
			}
			view.SlotRanges = append(view.SlotRanges, slotRange)
			view.SlotCount += int64(slotRange.End - slotRange.Start + 1)
		}
		views = append(views, view)
	}
	if len(views) == 0 {
		return nil, ErrMalformedReply
	}
	return views, nil
}

func clusterAddrPort(address string) (int, bool) {
	address = strings.TrimSpace(address)
	if address == "" || address == "-" {
		return 0, false
	}
	if before, _, ok := strings.Cut(address, "@"); ok {
		address = before
	}
	if before, _, ok := strings.Cut(address, ","); ok {
		address = before
	}
	index := strings.LastIndex(address, ":")
	if index < 0 || index == len(address)-1 {
		return 0, false
	}
	port, err := strconv.Atoi(address[index+1:])
	if err != nil || port <= 0 || port > 65535 {
		return 0, false
	}
	return port, true
}

func parseSlotToken(token string) (SlotRange, bool) {
	startText, endText, hasDash := strings.Cut(token, "-")
	start, err := strconv.Atoi(startText)
	if err != nil || start < 0 || start > 16383 {
		return SlotRange{}, false
	}
	end := start
	if hasDash {
		parsed, err := strconv.Atoi(endText)
		if err != nil || parsed < start || parsed > 16383 {
			return SlotRange{}, false
		}
		end = parsed
	}
	return SlotRange{Start: start, End: end}, true
}

// ---- refs and sanitizers ----

// TargetRef returns an irreversible reference for a synthetic or raw target.
func TargetRef(raw string) string { return "target-" + shortHash(strings.TrimSpace(raw)) }

// AddrRef returns an irreversible reference for host:port. Raw addresses never
// appear in output models.
func AddrRef(host string, port int) string {
	normalized := strings.ToLower(strings.TrimSpace(host))
	return "node-" + shortHash(normalized+":"+strconv.Itoa(port))
}

// NodeRef returns an irreversible reference for a cluster node ID.
func NodeRef(nodeID string) string {
	return "node-" + shortHash(strings.TrimSpace(nodeID))
}

func shortHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])[:16]
}

func sanitizeFlags(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		token := strings.ToLower(strings.TrimSpace(part))
		if token == "" {
			continue
		}
		token = sanitizeToken(token, 24)
		if token != "" {
			out = append(out, token)
		}
	}
	return out
}

func sanitizeToken(raw string, max int) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(raw) {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-', r == '.', r == ':':
			b.WriteRune(r)
		default:
			return ""
		}
		if b.Len() >= max {
			break
		}
	}
	return b.String()
}

func normalizeRoleToken(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "master":
		return "master"
	case "slave", "replica":
		return "replica"
	case "sentinel":
		return "sentinel"
	default:
		return ""
	}
}

func containsToken(tokens []string, want string) bool {
	for _, token := range tokens {
		if token == want {
			return true
		}
	}
	return false
}

func roleFromFlags(flags []string, roleReported string) string {
	if roleReported != "" && roleReported != "sentinel" {
		return roleReported
	}
	hasMaster := containsToken(flags, "master")
	hasReplica := containsToken(flags, "slave") || containsToken(flags, "replica")
	switch {
	case hasMaster && !hasReplica:
		return "master"
	case hasReplica && !hasMaster:
		return "replica"
	default:
		return "unknown"
	}
}
