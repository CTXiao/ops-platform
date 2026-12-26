package backend

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	capapi "ops-platform/platform/core/api/capabilities"
)

// CapabilityTopology is the native read-only MySQL topology capability ID.
const CapabilityTopology = "service.mysql.topology"

// FunctionCollectTopology is the manifest function ID handled by CapabilityTopology.
const FunctionCollectTopology = "service.mysql.collect_topology"

// TopologyHandler normalizes MySQL static/dynamic facts, role and replication
// evidence. It is read-only: it never writes storage or changes server state.
type TopologyHandler struct {
	// Executor is an injected read-only executor (tests or a controlled runtime).
	Executor QueryExecutor
	factory  executorFactory
}

// NewTopologyHandler builds a handler around an injected read-only executor.
// A nil executor yields explicit unknown/degraded output instead of guessing.
func NewTopologyHandler(executor QueryExecutor) *TopologyHandler {
	return &TopologyHandler{Executor: executor}
}

// newProductionTopologyHandler uses the read-only mysql CLI executor.
func newProductionTopologyHandler() *TopologyHandler {
	return &TopologyHandler{factory: newCLIQueryExecutor}
}

// Handle implements capapi.Handler. It accepts either synthetic observation
// snapshots or a live read-only executor, never arbitrary client SQL.
func (h *TopologyHandler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if request.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, request.Timeout)
		defer cancel()
	}
	if err := ctx.Err(); err != nil {
		return capapi.Result{}, contextObservationError(err)
	}
	request.Report(5, "validating mysql topology input")
	input, err := decodeTopologyInput(request.Input)
	if err != nil {
		return capapi.Result{}, err
	}
	var analyses []instanceAnalysis
	switch {
	case len(input.Instances) > 0:
		if input.Snapshot != nil {
			return capapi.Result{}, errors.New("mysql topology: snapshot and instances are mutually exclusive")
		}
		analyses = make([]instanceAnalysis, 0, len(input.Instances))
		for index, instance := range input.Instances {
			if index == 0 {
				request.Report(25, "normalizing mysql observation snapshots")
			}
			fallback := fmt.Sprintf("mysql:unresolved-%d", index+1)
			analyses = append(analyses, analyzeInstance(index, instance.Host, instance.Port, normalizeSnapshot(instance.Snapshot), fallback))
		}
	case input.Snapshot != nil:
		request.Report(25, "normalizing mysql observation snapshot")
		analyses = append(analyses, analyzeInstance(0, input.Host, input.Port, normalizeSnapshot(input.Snapshot), "mysql:unresolved"))
	default:
		executor, execErr := h.liveExecutor(ctx, request, input)
		if execErr != nil {
			if ctx.Err() != nil {
				return capapi.Result{}, contextObservationError(ctx.Err())
			}
			return capapi.Result{}, execErr
		}
		snapshot, observeErr := collectLiveObservations(ctx, request, executor)
		if observeErr != nil {
			return capapi.Result{}, observeErr
		}
		request.Report(85, "normalizing mysql live observations")
		analyses = append(analyses, analyzeInstance(0, input.Host, input.Port, snapshot, "mysql:unresolved"))
	}
	request.Report(95, "building mysql topology relations")
	output := buildTopology(analyses)
	request.Report(100, "mysql topology observation complete")
	return capapi.Result{Output: output, Summary: summarizeTopology(output)}, nil
}

func decodeTopologyInput(raw json.RawMessage) (TopologyInput, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return TopologyInput{}, errors.New("mysql topology: input is required")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var input TopologyInput
	if err := decoder.Decode(&input); err != nil {
		return TopologyInput{}, fmt.Errorf("mysql topology: invalid input: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err == nil {
		return TopologyInput{}, errors.New("mysql topology: invalid input: trailing data")
	} else if !errors.Is(err, io.EOF) {
		return TopologyInput{}, errors.New("mysql topology: invalid input: trailing data")
	}
	if input.Port < 0 || input.Port > 65535 {
		return TopologyInput{}, errors.New("mysql topology: invalid input: port out of range")
	}
	for _, instance := range input.Instances {
		if instance.Port < 0 || instance.Port > 65535 {
			return TopologyInput{}, errors.New("mysql topology: invalid input: port out of range")
		}
	}
	return input, nil
}

func (h *TopologyHandler) liveExecutor(ctx context.Context, request capapi.Request, input TopologyInput) (QueryExecutor, error) {
	if h != nil && h.Executor != nil {
		return h.Executor, nil
	}
	if h == nil || h.factory == nil {
		return nil, nil
	}
	host := strings.TrimSpace(input.Host)
	if host == "" {
		return nil, errors.New("mysql topology: host is required for live observation")
	}
	user := strings.TrimSpace(input.User)
	password := ""
	if credentialID := strings.TrimSpace(input.CredentialID); credentialID != "" {
		if request.Credentials == nil {
			return nil, errors.New("mysql topology: credential reference could not be resolved")
		}
		material, err := request.Credentials.Resolve(ctx, credentialID)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, contextObservationError(ctxErr)
			}
			if errors.Is(err, context.DeadlineExceeded) {
				return nil, contextObservationError(context.DeadlineExceeded)
			}
			if errors.Is(err, context.Canceled) {
				return nil, contextObservationError(context.Canceled)
			}
			return nil, errors.New("mysql topology: credential reference could not be resolved")
		}
		if user == "" {
			user = strings.TrimSpace(material.Fields["username"])
		}
		password = material.Fields["password"]
		if password == "" {
			password = material.Fields["passwd"]
		}
	}
	executor, err := h.factory(ctx, executionTarget{host: host, port: input.Port, user: user, password: password})
	if err != nil {
		return nil, errors.New("mysql topology: live query executor unavailable")
	}
	return executor, nil
}

// collectLiveObservations runs each fixed template at most once. The only
// compatibility fallback is SHOW SLAVE STATUS after an unsupported SHOW
// REPLICA STATUS; timeouts, cancellation and permission failures are never
// retried and never switch account.
func collectLiveObservations(ctx context.Context, request capapi.Request, executor QueryExecutor) (Snapshot, error) {
	snapshot := make(Snapshot, len(canonicalQueries))
	if executor == nil {
		for _, query := range canonicalQueries {
			snapshot[string(query.ID)] = Observation{Status: StatusUnknown, reason: "executor_unavailable"}
		}
		return snapshot, nil
	}
	order := []QueryID{
		QueryVersion,
		QueryReadOnly,
		QueryReplicationConfig,
		QueryReplicaStatus,
		QueryGroupReplicationMembers,
		QueryWsrepStatus,
		QuerySourceReplicas,
		QuerySchemaStats,
	}
	for index, id := range order {
		if err := ctx.Err(); err != nil {
			return nil, contextObservationError(err)
		}
		query, ok := canonicalByID[id]
		if !ok {
			continue
		}
		request.Report(20+index*9, "observing mysql "+string(id))
		result, err := executor.Query(ctx, query)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, contextObservationError(ctxErr)
			}
			status, reason := classifyExecutorError(err)
			switch status {
			case StatusTimeout:
				return nil, contextObservationError(context.DeadlineExceeded)
			case StatusCancelled:
				return nil, contextObservationError(context.Canceled)
			}
			snapshot[string(id)] = Observation{Status: status, reason: reason}
			fallbackID := QueryID("")
			if status == StatusUnsupported {
				switch id {
				case QueryReplicaStatus:
					fallbackID = QuerySlaveStatus
				case QuerySourceReplicas:
					fallbackID = QuerySlaveHosts
				}
			}
			if fallbackID != "" {
				if err := ctx.Err(); err != nil {
					return nil, contextObservationError(err)
				}
				legacy := canonicalByID[fallbackID]
				legacyResult, legacyErr := executor.Query(ctx, legacy)
				if legacyErr != nil {
					if ctxErr := ctx.Err(); ctxErr != nil {
						return nil, contextObservationError(ctxErr)
					}
					legacyStatus, legacyReason := classifyExecutorError(legacyErr)
					switch legacyStatus {
					case StatusTimeout:
						return nil, contextObservationError(context.DeadlineExceeded)
					case StatusCancelled:
						return nil, contextObservationError(context.Canceled)
					}
					snapshot[string(fallbackID)] = Observation{Status: legacyStatus, reason: legacyReason}
				} else {
					snapshot[string(fallbackID)] = Observation{Status: StatusOK, Columns: legacyResult.Columns, Rows: legacyResult.Rows}
				}
			}
			continue
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, contextObservationError(ctxErr)
		}
		snapshot[string(id)] = Observation{Status: StatusOK, Columns: result.Columns, Rows: result.Rows}
	}
	return snapshot, nil
}

func contextObservationError(err error) error {
	if errors.Is(err, context.Canceled) {
		return fmt.Errorf("mysql topology: observation cancelled: %w", context.Canceled)
	}
	return fmt.Errorf("mysql topology: observation timed out: %w", context.DeadlineExceeded)
}

func normalizeSnapshot(snapshot Snapshot) map[string]Observation {
	normalized := make(map[string]Observation, len(snapshot))
	for key, value := range snapshot {
		name := strings.ToLower(strings.TrimSpace(key))
		if name == "" {
			continue
		}
		if _, exists := normalized[name]; !exists {
			if len(value.Rows) > maxObservationRows {
				value = Observation{Status: StatusDegraded, reason: "row_limit_exceeded"}
			}
			normalized[name] = value
		}
	}
	return normalized
}

func observationFor(snapshot map[string]Observation, id QueryID) (Observation, bool) {
	value, ok := snapshot[string(id)]
	return value, ok
}

// observationStatus normalizes an observation to fixed status/reason codes and
// classifies snapshot error text locally without ever emitting that text.
func observationStatus(observation Observation, present bool) (string, string) {
	if !present {
		return StatusUnknown, "observation_missing"
	}
	raw := strings.ToLower(strings.TrimSpace(observation.Status))
	switch raw {
	case "":
		if strings.TrimSpace(observation.Error) != "" {
			return classifyErrorText(observation.Error)
		}
		if observation.reason != "" {
			return StatusDegraded, observation.reason
		}
		return StatusOK, ""
	case "ok", "success":
		return StatusOK, ""
	case "forbidden":
		return StatusForbidden, reasonOr(observation.reason, "permission_denied")
	case "unsupported":
		return StatusUnsupported, reasonOr(observation.reason, "not_supported")
	case "degraded":
		return StatusDegraded, reasonOr(observation.reason, "observation_degraded")
	case "unknown", "missing":
		if raw == "missing" {
			return StatusUnknown, reasonOr(observation.reason, "observation_missing")
		}
		return StatusUnknown, reasonOr(observation.reason, "observation_unknown")
	case "timeout":
		return StatusTimeout, reasonOr(observation.reason, "timeout")
	case "cancelled", "canceled":
		return StatusCancelled, reasonOr(observation.reason, "cancelled")
	case "error", "failed", "failure":
		if observation.reason != "" {
			return StatusDegraded, observation.reason
		}
		if strings.TrimSpace(observation.Error) != "" {
			return classifyErrorText(observation.Error)
		}
		return StatusDegraded, "observation_failed"
	default:
		if observation.reason != "" {
			return normalizeStatusTokenOr(raw), observation.reason
		}
		return StatusDegraded, "malformed_observation_status"
	}
}

func reasonOr(reason, fallback string) string {
	if strings.TrimSpace(reason) != "" {
		return reason
	}
	return fallback
}

func normalizeStatusTokenOr(raw string) string {
	if status := normalizeStatusToken(raw); status != "" {
		return status
	}
	return StatusDegraded
}

func makeEvidenceID(index int, subject, category string) string {
	sum := sha256.Sum256([]byte(strconv.Itoa(index) + "\x00" + subject + "\x00" + category))
	return "ev-" + hex.EncodeToString(sum[:8])
}

func summarizeTopology(output TopologyOutput) string {
	counts := make(map[string]int)
	for _, object := range output.Objects {
		counts[object.Dynamic.Role]++
	}
	order := []string{RolePrimary, RoleReplica, RoleRelay, RoleStandalone, RoleGroupReplica, RoleUnknown}
	parts := make([]string, 0, len(order))
	for _, role := range order {
		if counts[role] > 0 {
			parts = append(parts, role+"="+strconv.Itoa(counts[role]))
		}
	}
	if len(parts) == 0 {
		parts = append(parts, "none")
	}
	return fmt.Sprintf("mysql topology: %d instance(s), %d replication relation(s), roles: %s", len(output.Objects), len(output.Relations), strings.Join(parts, ", "))
}

// buildTopology resolves evidenced source-to-replica edges, finalizes instance
// roles using those positive downstream signals, then assembles normalized
// objects, sanitized evidence and observed capability tokens. An edge is
// resolved to an observed source identity only when Server_UUID (and Server_Id
// when known) match exactly; otherwise it carries an explicit source
// UUID/server-id reference and never counts as cross-instance role evidence.
func buildTopology(analyses []instanceAnalysis) TopologyOutput {
	type relationKey struct{ kind, source, target, channel string }
	type pendingRelation struct {
		targetIndex int
		relation    Relation
	}
	seen := make(map[relationKey]bool)
	pending := make([]pendingRelation, 0)
	for targetIndex := range analyses {
		analysis := &analyses[targetIndex]
		for _, edge := range analysis.edges {
			source := ""
			resolved := false
			sourceIndex := -1
			if edge.sourceUUID != "" {
				for candidateIndex := range analyses {
					if candidateIndex == targetIndex {
						continue
					}
					candidate := &analyses[candidateIndex]
					if !strings.EqualFold(candidate.object.Static.ServerUUID, edge.sourceUUID) {
						continue
					}
					if edge.sourceServerID != nil && *edge.sourceServerID > 0 {
						if candidate.object.Static.ServerID == nil || *candidate.object.Static.ServerID != *edge.sourceServerID {
							continue
						}
					}
					source = candidate.object.Identity
					resolved = candidate.object.IdentityResolved
					sourceIndex = candidateIndex
					break
				}
			} else if edge.sourceServerID != nil && *edge.sourceServerID > 0 {
				matches := make([]int, 0, 1)
				for candidateIndex := range analyses {
					candidate := &analyses[candidateIndex]
					if candidateIndex == targetIndex || candidate.object.Static.ServerID == nil {
						continue
					}
					if *candidate.object.Static.ServerID == *edge.sourceServerID {
						matches = append(matches, candidateIndex)
					}
				}
				if len(matches) == 1 {
					candidate := &analyses[matches[0]]
					source = candidate.object.Identity
					resolved = candidate.object.IdentityResolved
					sourceIndex = matches[0]
				}
			}
			if source == "" {
				if edge.sourceUUID != "" {
					source = "mysql:uuid:" + edge.sourceUUID
				} else if edge.sourceServerID != nil {
					source = "mysql:server-id:" + strconv.FormatUint(uint64(*edge.sourceServerID), 10)
				} else {
					continue
				}
				resolved = false
				sourceIndex = -1
			}
			key := relationKey{kind: RelationKindReplication, source: source, target: analysis.object.Identity, channel: edge.channel}
			if seen[key] {
				continue
			}
			seen[key] = true
			if sourceIndex >= 0 && sourceIndex != targetIndex {
				// A confirmed edge from an observed replica to this instance is
				// positive downstream replication evidence for the source role.
				analyses[sourceIndex].crossDownstreamCount++
			}
			relation := Relation{
				Kind:           RelationKindReplication,
				Source:         source,
				Target:         analysis.object.Identity,
				Channel:        edge.channel,
				SourceUUID:     edge.sourceUUID,
				SourceResolved: resolved,
			}
			if edge.sourceServerID != nil {
				serverID := *edge.sourceServerID
				relation.SourceServerID = &serverID
			}
			pending = append(pending, pendingRelation{targetIndex: targetIndex, relation: relation})
		}
	}
	for index := range analyses {
		finalizeRole(&analyses[index])
	}
	output := TopologyOutput{
		Objects:      make([]InstanceObject, 0, len(analyses)),
		Relations:    make([]Relation, 0, len(pending)),
		Evidence:     make([]EvidenceItem, 0),
		Capabilities: make([]string, 0),
	}
	capabilitySet := make(map[string]bool)
	for index := range analyses {
		analysis := &analyses[index]
		output.Objects = append(output.Objects, analysis.object)
		output.Evidence = append(output.Evidence, analysis.evidence...)
		for _, capability := range analysis.capabilities {
			capabilitySet[capability] = true
		}
	}
	relations := make([]Relation, 0, len(pending))
	for _, item := range pending {
		relation := item.relation
		analysis := &analyses[item.targetIndex]
		evidenceIDs := make([]string, 0, 2)
		if analysis.replicaEvidenceID != "" {
			evidenceIDs = append(evidenceIDs, analysis.replicaEvidenceID)
		}
		if analysis.roleEvidenceID != "" {
			evidenceIDs = append(evidenceIDs, analysis.roleEvidenceID)
		}
		relation.EvidenceIDs = evidenceIDs
		relations = append(relations, relation)
	}
	sort.Slice(relations, func(i, j int) bool {
		if relations[i].Source != relations[j].Source {
			return relations[i].Source < relations[j].Source
		}
		if relations[i].Target != relations[j].Target {
			return relations[i].Target < relations[j].Target
		}
		return relations[i].Channel < relations[j].Channel
	})
	output.Relations = relations
	capabilities := make([]string, 0, len(capabilitySet))
	for capability := range capabilitySet {
		capabilities = append(capabilities, capability)
	}
	sort.Strings(capabilities)
	output.Capabilities = capabilities
	return output
}
