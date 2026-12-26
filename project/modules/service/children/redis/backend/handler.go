package backend

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

var (
	errSnapshotMissing     = errors.New("snapshot response missing")
	errExecutorUnavailable = errors.New("executor unavailable")
)

// Option configures a topology Handler.
type Option func(*Handler)

// WithRunner injects a synthetic or custom read-only command executor.
func WithRunner(runner Runner) Option { return func(h *Handler) { h.runner = runner } }

// WithNow injects the clock used when observed_at is absent.
func WithNow(now func() time.Time) Option {
	return func(h *Handler) {
		if now != nil {
			h.now = now
		}
	}
}

// WithTimeout bounds one collection call.
func WithTimeout(timeout time.Duration) Option {
	return func(h *Handler) {
		if timeout > 0 {
			h.timeout = timeout
		}
	}
}

// Handler executes the Redis read-only topology capability.
type Handler struct {
	runner       Runner
	now          func() time.Time
	timeout      time.Duration
	maxEndpoints int
}

// NewHandler creates a handler with a bounded read-only TCP runner by default.
func NewHandler(options ...Option) *Handler {
	h := &Handler{
		runner:       &TCPRunner{Timeout: 5 * time.Second, MaxReplyBytes: 1 << 20},
		now:          func() time.Time { return time.Now().UTC() },
		timeout:      10 * time.Second,
		maxEndpoints: 32,
	}
	for _, option := range options {
		option(h)
	}
	return h
}

type collector struct {
	h                 *Handler
	ctx               context.Context
	input             Input
	auth              *Auth
	out               *TopologyOutput
	observedAt        string
	reasons           []string
	unavailableReason string
	objectIndex       map[string]int
	relationIndex     map[string]bool
	evidenceIndex     map[string]bool
}

// Handle consumes synthetic read-only responses or executes the fixed whitelist
// through the injected Runner, then returns normalized objects, relations,
// evidence and capability status. Operational failures are explicit statuses,
// never raw errors.
func (h *Handler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	rawInput := strings.TrimSpace(string(request.Input))
	if rawInput == "" {
		return capapi.Result{}, errors.New("redis topology: input is required")
	}
	var input Input
	if err := json.Unmarshal([]byte(rawInput), &input); err != nil {
		return capapi.Result{}, errors.New("redis topology: invalid input")
	}
	mode := strings.ToLower(strings.TrimSpace(input.Mode))
	observedAt, observedOK := h.resolveObservedAt(input.ObservedAt)
	c := &collector{
		h:          h,
		ctx:        ctx,
		input:      input,
		observedAt: observedAt,
		out: &TopologyOutput{
			Mode:             mode,
			ObservedAt:       observedAt,
			Objects:          []Object{},
			Relations:        []Relation{},
			Evidence:         []Evidence{},
			CapabilityStatus: CapabilityStatus{Capability: CapabilityTopology, Status: "ok"},
		},
		objectIndex:   map[string]int{},
		relationIndex: map[string]bool{},
		evidenceIndex: map[string]bool{},
	}
	if !observedOK {
		c.degrade("invalid_observed_at")
	}
	switch mode {
	case "sentinel", "standalone", "cluster":
	case "":
		c.unavailable("missing_field")
		c.finish()
		return capapi.Result{Output: *c.out, Summary: c.summary()}, nil
	default:
		c.unavailable("unsupported_mode")
		c.finish()
		return capapi.Result{Output: *c.out, Summary: c.summary()}, nil
	}
	if !c.prepareAuth(request) {
		c.finish()
		return capapi.Result{Output: *c.out, Summary: c.summary()}, nil
	}
	timeout := request.Timeout
	if timeout <= 0 {
		timeout = h.timeout
	}
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	bounded, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	c.ctx = bounded
	switch mode {
	case "sentinel":
		c.collectSentinel()
	case "standalone":
		c.collectStandalone()
	case "cluster":
		c.collectCluster()
	}
	c.finish()
	return capapi.Result{Output: *c.out, Summary: c.summary()}, nil
}

func (h *Handler) resolveObservedAt(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return h.now().UTC().Format(time.RFC3339), true
	}
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return h.now().UTC().Format(time.RFC3339), false
	}
	return parsed.UTC().Format(time.RFC3339), true
}

func (c *collector) prepareAuth(request capapi.Request) bool {
	id := strings.TrimSpace(c.input.CredentialID)
	if id == "" {
		return true
	}
	if request.Credentials == nil {
		c.unavailable("credential_unavailable")
		return false
	}
	material, err := request.Credentials.Resolve(c.ctx, id)
	if err != nil {
		c.unavailable("credential_unavailable")
		return false
	}
	password := material.Fields["password"]
	if password == "" {
		c.unavailable("auth_failed")
		return false
	}
	c.auth = &Auth{Username: material.Fields["username"], Password: password}
	return true
}

func (c *collector) degrade(reason string) {
	if reason == "" {
		return
	}
	for _, existing := range c.reasons {
		if existing == reason {
			return
		}
	}
	c.reasons = append(c.reasons, reason)
}

func (c *collector) unavailable(reason string) {
	if reason != "" {
		c.unavailableReason = reason
	}
}

func (c *collector) finish() {
	status := CapabilityStatus{Capability: CapabilityTopology, Status: "ok"}
	if len(c.reasons) > 0 {
		status.Reasons = append([]string(nil), c.reasons...)
	}
	switch {
	case c.unavailableReason != "":
		status.Status = "unavailable"
		status.Reason = c.unavailableReason
	case len(c.reasons) > 0:
		status.Status = "degraded"
		status.Reason = c.reasons[0]
	}
	c.out.CapabilityStatus = status
}

func (c *collector) summary() string {
	status := c.out.CapabilityStatus
	reason := status.Reason
	if reason == "" {
		reason = "none"
	}
	return "redis " + c.out.Mode + " " + status.Status + "/" + reason + " objects=" + strconv.Itoa(len(c.out.Objects)) + " relations=" + strconv.Itoa(len(c.out.Relations))
}

func (c *collector) addEvidence(targetRef, command string, fields map[string]any) string {
	if fields == nil {
		fields = map[string]any{}
	}
	payload, err := json.Marshal(fields)
	if err != nil {
		payload = []byte("{}")
	}
	id := "ev-" + shortHash(CapabilityTopology+"|"+targetRef+"|"+command+"|"+string(payload))
	if !c.evidenceIndex[id] {
		c.evidenceIndex[id] = true
		c.out.Evidence = append(c.out.Evidence, Evidence{
			ID:         id,
			Capability: CapabilityTopology,
			TargetRef:  targetRef,
			Command:    command,
			ObservedAt: c.observedAt,
			Fields:     fields,
		})
	}
	return id
}

func (c *collector) addRelation(kind, sourceID, targetID string, evidenceIDs ...string) {
	if sourceID == "" || targetID == "" || sourceID == targetID {
		return
	}
	key := kind + "|" + sourceID + "|" + targetID
	if c.relationIndex[key] {
		return
	}
	c.relationIndex[key] = true
	refs := make([]string, 0, len(evidenceIDs))
	seen := map[string]bool{}
	for _, id := range evidenceIDs {
		if id != "" && !seen[id] {
			seen[id] = true
			refs = append(refs, id)
		}
	}
	c.out.Relations = append(c.out.Relations, Relation{
		ID:           "rel-" + shortHash(key),
		SourceID:     sourceID,
		TargetID:     targetID,
		Kind:         kind,
		EvidenceRefs: refs,
	})
}

func (c *collector) upsertInstance(ref string, port int, mode, role string, extra map[string]any) string {
	id := "redis-instance:" + ref
	if index, exists := c.objectIndex[id]; exists {
		object := &c.out.Objects[index]
		c.mergeInstance(object, port, mode, role, extra)
		return id
	}
	labels := map[string]string{
		"target_ref":      ref,
		"deployment_mode": mode,
		"role":            role,
		"observed_at":     c.observedAt,
	}
	if port > 0 {
		labels["port"] = strconv.Itoa(port)
	}
	attrs := map[string]any{
		"role":            role,
		"deployment_mode": mode,
		"observed_at":     c.observedAt,
	}
	for key, value := range extra {
		attrs[key] = value
	}
	c.objectIndex[id] = len(c.out.Objects)
	c.out.Objects = append(c.out.Objects, Object{
		ID:          id,
		Type:        "redis_instance",
		Name:        "redis-instance-" + ref,
		IdentityKey: id,
		Labels:      labels,
		Attributes:  attrs,
	})
	return id
}

func (c *collector) mergeInstance(object *Object, port int, mode, role string, extra map[string]any) {
	existingRole := object.Labels["role"]
	if role != "" && role != "unknown" {
		if existingRole == "" || existingRole == "unknown" {
			object.Labels["role"] = role
			object.Attributes["role"] = role
		} else if existingRole != role {
			c.degrade("role_mismatch")
		}
	}
	if port > 0 {
		if existingPort, ok := object.Labels["port"]; !ok || existingPort == "" {
			object.Labels["port"] = strconv.Itoa(port)
		} else if existingPort != strconv.Itoa(port) {
			c.degrade("port_mismatch")
		}
	}
	if object.Labels["deployment_mode"] == "" {
		object.Labels["deployment_mode"] = mode
	}
	for key, value := range extra {
		if value == nil {
			continue
		}
		if existing, ok := object.Attributes[key]; ok && !reflect.DeepEqual(existing, value) {
			switch key {
			case "master_link_status":
				c.degrade("master_link_status_mismatch")
			case "version":
				c.degrade("version_mismatch")
			case "redis_mode":
				c.degrade("mode_mismatch")
			case "role":
				c.degrade("role_mismatch")
			}
		}
		object.Attributes[key] = value
	}
}

func (c *collector) upsertSentinel(ref string, port int, extra map[string]any) string {
	id := "redis-sentinel:" + ref
	if index, exists := c.objectIndex[id]; exists {
		object := &c.out.Objects[index]
		for key, value := range extra {
			if value != nil {
				object.Attributes[key] = value
			}
		}
		return id
	}
	labels := map[string]string{
		"target_ref":      ref,
		"deployment_mode": "sentinel",
		"role":            "sentinel",
		"observed_at":     c.observedAt,
	}
	if port > 0 {
		labels["port"] = strconv.Itoa(port)
	}
	attrs := map[string]any{
		"role":            "sentinel",
		"deployment_mode": "sentinel",
		"observed_at":     c.observedAt,
	}
	for key, value := range extra {
		if value != nil {
			attrs[key] = value
		}
	}
	c.objectIndex[id] = len(c.out.Objects)
	c.out.Objects = append(c.out.Objects, Object{
		ID:          id,
		Type:        "redis_sentinel",
		Name:        "redis-sentinel-" + ref,
		IdentityKey: id,
		Labels:      labels,
		Attributes:  attrs,
	})
	return id
}

func (c *collector) upsertCluster(ref string, extra map[string]any) string {
	id := "redis-cluster:" + ref
	if index, exists := c.objectIndex[id]; exists {
		object := &c.out.Objects[index]
		for key, value := range extra {
			if value != nil {
				object.Attributes[key] = value
			}
		}
		return id
	}
	attrs := map[string]any{
		"deployment_mode": "cluster",
		"observed_at":     c.observedAt,
	}
	for key, value := range extra {
		if value != nil {
			attrs[key] = value
		}
	}
	c.objectIndex[id] = len(c.out.Objects)
	c.out.Objects = append(c.out.Objects, Object{
		ID:          id,
		Type:        "redis_cluster",
		Name:        "redis-cluster-" + ref,
		IdentityKey: id,
		Labels: map[string]string{
			"target_ref":      ref,
			"deployment_mode": "cluster",
			"observed_at":     c.observedAt,
		},
		Attributes: attrs,
	})
	return id
}

func (c *collector) upsertShard(clusterRef, masterRef string, extra map[string]any) string {
	id := "redis-shard:" + clusterRef + ":" + masterRef
	if index, exists := c.objectIndex[id]; exists {
		object := &c.out.Objects[index]
		for key, value := range extra {
			if value != nil {
				object.Attributes[key] = value
			}
		}
		return id
	}
	attrs := map[string]any{
		"master_ref":      masterRef,
		"deployment_mode": "cluster",
		"observed_at":     c.observedAt,
	}
	for key, value := range extra {
		if value != nil {
			attrs[key] = value
		}
	}
	c.objectIndex[id] = len(c.out.Objects)
	c.out.Objects = append(c.out.Objects, Object{
		ID:          id,
		Type:        "redis_shard",
		Name:        "redis-shard-" + shortHash(masterRef),
		IdentityKey: id,
		Labels: map[string]string{
			"cluster_ref":     clusterRef,
			"master_ref":      masterRef,
			"deployment_mode": "cluster",
			"observed_at":     c.observedAt,
		},
		Attributes: attrs,
	})
	return id
}

// ---- shared response helpers ----

func normalizeResponses(responses map[string]string) map[string]string {
	if len(responses) == 0 {
		return nil
	}
	normalized := make(map[string]string, len(responses))
	for key, value := range responses {
		normalized[normalizeKey(key)] = value
	}
	return normalized
}

func normalizeKey(key string) string {
	return strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(key))), " ")
}

func (c *collector) fetch(target string, command Command, snapshot map[string]string) (respValue, error) {
	if err := ValidateReadCommand(command); err != nil {
		return respValue{}, err
	}
	if snapshot != nil {
		payload, ok := snapshot[command.Key()]
		if !ok {
			return respValue{}, errSnapshotMissing
		}
		return decodeReply([]byte(payload))
	}
	if c.h.runner == nil {
		return respValue{}, errExecutorUnavailable
	}
	payload, err := c.h.runner.Execute(c.ctx, ExecRequest{Target: target, Command: command, Auth: c.auth})
	if err != nil {
		return respValue{}, normalizeTransportError(c.ctx, err)
	}
	return decodeReply(payload)
}

func reasonForError(err error) string {
	switch {
	case errors.Is(err, ErrAuthFailed):
		return "auth_failed"
	case errors.Is(err, ErrAuthRequired):
		return "auth_required"
	case errors.Is(err, ErrTimeout):
		return "timeout"
	case errors.Is(err, ErrMalformedReply):
		return "malformed_response"
	case errors.Is(err, ErrReplyTooLarge):
		return "reply_too_large"
	case errors.Is(err, ErrUnsupported):
		return "unsupported_command"
	case errors.Is(err, ErrRemoteError):
		return "server_error"
	case errors.Is(err, errExecutorUnavailable):
		return "executor_unavailable"
	default:
		return "unreachable"
	}
}

func isAuthError(err error) bool {
	return errors.Is(err, ErrAuthFailed) || errors.Is(err, ErrAuthRequired)
}

// handleFetchError records an explicit degradation. auth failures are always
// fatal (no retry, no alternate password); network failures are fatal only when
// fatalNetwork is set.
func (c *collector) handleFetchError(err error, fatalNetwork bool) bool {
	if err == nil {
		return false
	}
	reason := reasonForError(err)
	if isAuthError(err) {
		c.unavailable(reason)
		return true
	}
	if fatalNetwork && (errors.Is(err, ErrTimeout) || errors.Is(err, ErrUnreachable) || errors.Is(err, errExecutorUnavailable)) {
		c.unavailable(reason)
		return true
	}
	c.degrade(reason)
	return false
}

func parseInfoValue(value respValue) (InfoData, bool) {
	text, err := textReply(value)
	if err != nil {
		return nil, false
	}
	return ParseInfo(text), true
}

func replyText(value respValue) (string, bool) {
	if value.kind == '+' || (value.kind == '$' && !value.null) {
		return value.str, true
	}
	return "", false
}

func parseTarget(raw string, defaultPort int) (host string, port int, dial string, ok bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", 0, "", false
	}
	if strings.Contains(raw, "://") {
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Host == "" {
			return "", 0, "", false
		}
		raw = parsed.Host
	}
	if h, p, err := net.SplitHostPort(raw); err == nil {
		parsed, convErr := strconv.Atoi(p)
		if convErr != nil || parsed <= 0 || parsed > 65535 {
			return "", 0, "", false
		}
		host, port = h, parsed
	} else {
		if strings.Contains(raw, ":") {
			return "", 0, "", false
		}
		host, port = raw, defaultPort
	}
	host = strings.Trim(host, "[]")
	if host == "" || port <= 0 || port > 65535 {
		return "", 0, "", false
	}
	return host, port, net.JoinHostPort(host, strconv.Itoa(port)), true
}

// ---- standalone ----

func (c *collector) collectStandalone() {
	host, port, dial, ok := parseTarget(c.input.Target, 6379)
	ref := ""
	if ok {
		ref = AddrRef(host, port)
	} else if len(c.input.Endpoints) > 0 {
		ep := c.input.Endpoints[0]
		cachePort := ep.CachePort
		if cachePort <= 0 {
			cachePort = 6379
		}
		if h, p, d, epOK := parseTarget(ep.Target, cachePort); epOK {
			host, port, dial, ok = h, p, d, true
			ref = AddrRef(host, port)
		}
	}
	if ref == "" && strings.TrimSpace(c.input.TargetID) != "" {
		ref = TargetRef(c.input.TargetID)
		ok = false
	}
	if ref == "" {
		c.unavailable("missing_field")
		return
	}
	snapshot := normalizeResponses(c.input.Responses)
	if snapshot == nil && len(c.input.Endpoints) > 0 && len(c.input.Endpoints[0].CacheResponses) > 0 {
		snapshot = normalizeResponses(c.input.Endpoints[0].CacheResponses)
	}
	var roleEvidence string
	if value, err := c.fetch(dial, pingCommand(), snapshot); err != nil {
		if errors.Is(err, errSnapshotMissing) {
			c.degrade("missing_response")
		} else if c.handleFetchError(err, true) {
			return
		}
	} else if text, textOK := replyText(value); textOK && strings.EqualFold(strings.TrimSpace(text), "PONG") {
		c.addEvidence(ref, "PING", map[string]any{"pong": true})
	} else {
		c.degrade("invalid_ping_response")
	}

	roleView := RoleView{Role: "unknown"}
	if value, err := c.fetch(dial, roleCommand(), snapshot); err != nil {
		if errors.Is(err, errSnapshotMissing) {
			c.degrade("missing_response")
		} else if c.handleFetchError(err, true) {
			return
		}
	} else if view, parseErr := ParseRole(value); parseErr != nil {
		c.degrade("malformed_response")
	} else {
		roleView = view
		roleEvidence = c.addEvidence(ref, "ROLE", map[string]any{"role": view.Role})
	}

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
		c.addEvidence(ref, infoServer.String(), fields)
	}

	repl := ReplicationView{Role: "unknown"}
	infoReplication, _ := infoCommand("replication")
	var replEvidence string
	if value, err := c.fetch(dial, infoReplication, snapshot); err != nil {
		if errors.Is(err, errSnapshotMissing) {
			c.degrade("missing_response")
		} else if c.handleFetchError(err, true) {
			return
		}
	} else if info, infoOK := parseInfoValue(value); !infoOK {
		c.degrade("malformed_response")
	} else {
		repl = ParseReplicationInfo(info)
		if len(repl.Missing) > 0 {
			c.degrade("missing_field")
		}
		if repl.Role == "replica" && repl.MasterLinkStatus == "" {
			c.degrade("missing_field")
		}
		if repl.Role == "master" && repl.ConnectedSlaves == nil {
			c.degrade("missing_field")
		}
		replEvidence = c.addEvidence(ref, infoReplication.String(), replicationEvidenceFields(repl))
	}

	keyspace := KeyspaceView{Databases: []KeyspaceDB{}}
	keyspaceObserved := false
	infoKeyspace, _ := infoCommand("keyspace")
	if value, err := c.fetch(dial, infoKeyspace, snapshot); err != nil {
		if errors.Is(err, errSnapshotMissing) {
			c.degrade("missing_response")
		} else if c.handleFetchError(err, true) {
			return
		}
	} else if info, infoOK := parseInfoValue(value); !infoOK {
		c.degrade("malformed_response")
	} else {
		keyspace = ParseKeyspaceInfo(info)
		keyspaceObserved = true
		if keyspace.Malformed > 0 {
			c.degrade("missing_field")
		}
		c.addEvidence(ref, infoKeyspace.String(), map[string]any{"databases": keyspace.Databases})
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
	instanceID := c.upsertInstance(ref, port, "standalone", role, attrs)
	if role == "master" {
		seenReplicas := map[string]bool{}
		for _, link := range append(repl.ReplicaLinks, roleView.Replicas...) {
			if !validReplicaLink(link) {
				c.degrade("missing_field")
				continue
			}
			if seenReplicas[link.Ref] {
				continue
			}
			seenReplicas[link.Ref] = true
			replicaID := c.upsertInstance(link.Ref, link.Port, "standalone", "replica", map[string]any{"observed_via": "master_replication"})
			c.addRelation("service_replication", instanceID, replicaID, roleEvidence, replEvidence)
		}
	}
}

func replicationEvidenceFields(repl ReplicationView) map[string]any {
	fields := map[string]any{"role": repl.Role}
	if len(repl.Missing) > 0 {
		fields["missing_fields"] = append([]string(nil), repl.Missing...)
	}
	if repl.MasterEndpointUnresolved {
		fields["master_endpoint"] = "unknown"
	}
	if repl.ConnectedSlaves != nil {
		fields["connected_slaves"] = *repl.ConnectedSlaves
	}
	if repl.MasterLinkStatus != "" {
		fields["master_link_status"] = repl.MasterLinkStatus
	}
	if repl.ReadOnly != nil {
		fields["read_only"] = *repl.ReadOnly
	}
	if repl.ReplicaOffset != nil {
		fields["replica_offset"] = *repl.ReplicaOffset
	}
	if repl.MasterReplOffset != nil {
		fields["master_repl_offset"] = *repl.MasterReplOffset
	}
	if repl.MasterLinkDownTime != nil {
		fields["master_link_down_time"] = *repl.MasterLinkDownTime
	}
	return fields
}

func mergeReplicationAttrs(attrs map[string]any, repl ReplicationView) {
	if repl.ConnectedSlaves != nil {
		attrs["connected_slaves"] = *repl.ConnectedSlaves
	}
	if repl.MasterRef != nil {
		attrs["master_ref"] = *repl.MasterRef
	} else if repl.MasterHostObserved {
		// Keep the unresolved endpoint explicit without emitting a guessed ref.
		attrs["master_endpoint"] = "unknown"
	}
	if repl.MasterLinkStatus != "" {
		attrs["master_link_status"] = repl.MasterLinkStatus
	}
	if repl.MasterLinkDownTime != nil {
		attrs["master_link_down_time"] = *repl.MasterLinkDownTime
	}
	if repl.MasterSyncInProgress != nil {
		attrs["master_sync_in_progress"] = *repl.MasterSyncInProgress
	}
	if repl.ReadOnly != nil {
		attrs["read_only"] = *repl.ReadOnly
	}
	if repl.ReplicaOffset != nil {
		attrs["replica_offset"] = *repl.ReplicaOffset
	}
	if repl.MasterReplOffset != nil {
		attrs["master_repl_offset"] = *repl.MasterReplOffset
	}
	if repl.ReplicaPriority != nil {
		attrs["replica_priority"] = *repl.ReplicaPriority
	}
}
