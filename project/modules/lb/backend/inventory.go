package backend

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

const (
	defaultMaxPayloadBytes = 1 << 20
	defaultMaxEntities     = 1000
	defaultQueryTimeout    = 5 * time.Second
)

// InventoryHandler normalizes controlled read-only LB observations. It never
// writes configuration, reloads/restarts components, reads sessions or private
// keys, and never persists raw answers or business data.
type InventoryHandler struct {
	Runner          Runner
	Now             func() time.Time
	MaxPayloadBytes int
	MaxEntities     int
	QueryTimeout    time.Duration
}

// NewInventoryHandler builds an LB inventory handler around a read-only runner.
// Pass UnsupportedRunner when no live read-only adapter is verified.
func NewInventoryHandler(runner Runner) *InventoryHandler {
	return &InventoryHandler{
		Runner:          runner,
		Now:             time.Now,
		MaxPayloadBytes: defaultMaxPayloadBytes,
		MaxEntities:     defaultMaxEntities,
		QueryTimeout:    defaultQueryTimeout,
	}
}

type resolvedObservation struct {
	payload    []byte
	status     string
	reason     string
	evidenceID string
	observedAt string
}

func (r resolvedObservation) usable() bool {
	return r.status == StatusOK || r.status == StatusPartial
}

type collector struct {
	projectID       string
	maxEntities     int
	objects         map[string]Object
	pending         []Relation
	evidence        []Evidence
	queryResults    []QueryResult
	evidenceIndex   map[string]int
	healthSummaries []SourceHealthSummary
}

func newCollector(projectID string, maxEntities int) *collector {
	if maxEntities <= 0 {
		maxEntities = defaultMaxEntities
	}
	return &collector{
		projectID:       projectID,
		maxEntities:     maxEntities,
		objects:         map[string]Object{},
		evidenceIndex:   map[string]int{},
		healthSummaries: []SourceHealthSummary{},
	}
}

func (c *collector) addObject(object Object) bool {
	if _, exists := c.objects[object.ID]; exists {
		return false
	}
	c.objects[object.ID] = object
	return true
}

func (c *collector) addRelation(kind, sourceID, targetID string, evidenceIDs ...string) {
	c.pending = append(c.pending, Relation{
		SourceID:    sourceID,
		TargetID:    targetID,
		Kind:        kind,
		EvidenceIDs: append([]string(nil), evidenceIDs...),
	})
}

func (c *collector) updateEvidence(query string, mutate func(*Evidence)) {
	index, ok := c.evidenceIndex[query]
	if !ok {
		return
	}
	mutate(&c.evidence[index])
	c.queryResults[index].Status = c.evidence[index].Status
	c.queryResults[index].Reason = c.evidence[index].Reason
}

func (c *collector) markPartial(query, reason string) {
	c.updateEvidence(query, func(ev *Evidence) {
		if ev.Status == StatusOK {
			ev.Status = StatusPartial
			if ev.Reason == "" {
				ev.Reason = canonicalReason(reason)
			}
		}
	})
}

func (c *collector) degrade(query, status, reason string) {
	c.updateEvidence(query, func(ev *Evidence) {
		ev.Status = status
		ev.Reason = canonicalReason(reason)
	})
}

func (c *collector) finalize() Inventory {
	objects := make([]Object, 0, len(c.objects))
	objectSet := make(map[string]bool, len(c.objects))
	for id, object := range c.objects {
		objectSet[id] = true
		objects = append(objects, object)
	}
	sort.Slice(objects, func(i, j int) bool {
		if objects[i].Type != objects[j].Type {
			return objects[i].Type < objects[j].Type
		}
		return objects[i].ID < objects[j].ID
	})

	unresolved := 0
	relationMap := map[string]Relation{}
	for _, pending := range c.pending {
		if !objectSet[pending.SourceID] || !objectSet[pending.TargetID] {
			unresolved++
			continue
		}
		id := opaqueRef("rel", pending.Kind+"|"+pending.SourceID+"|"+pending.TargetID)
		if existing, ok := relationMap[id]; ok {
			existing.EvidenceIDs = sortedUniqueStrings(append(existing.EvidenceIDs, pending.EvidenceIDs...))
			relationMap[id] = existing
			continue
		}
		pending.ID = id
		pending.EvidenceIDs = sortedUniqueStrings(pending.EvidenceIDs)
		relationMap[id] = pending
	}
	relations := make([]Relation, 0, len(relationMap))
	for _, relation := range relationMap {
		relations = append(relations, relation)
	}
	sort.Slice(relations, func(i, j int) bool { return relations[i].ID < relations[j].ID })

	for index := range c.evidence {
		ev := &c.evidence[index]
		ev.Objects = 0
		ev.Relations = 0
		for _, object := range objects {
			if containsString(object.EvidenceIDs, ev.ID) {
				ev.Objects++
			}
		}
		for _, relation := range relations {
			if containsString(relation.EvidenceIDs, ev.ID) {
				ev.Relations++
			}
		}
	}

	statuses := make([]string, 0, len(c.evidence))
	okCount := 0
	for _, ev := range c.evidence {
		statuses = append(statuses, ev.Status)
		if ev.Status == StatusOK {
			okCount++
		}
	}
	overall := aggregateStatus(statuses)
	if unresolved > 0 && overall == StatusOK {
		overall = StatusPartial
	}

	healthSummaries := append([]SourceHealthSummary(nil), c.healthSummaries...)
	sort.Slice(healthSummaries, func(i, j int) bool { return healthSummaries[i].Product < healthSummaries[j].Product })
	queries := append([]QueryResult(nil), c.queryResults...)
	evidence := append([]Evidence(nil), c.evidence...)
	return Inventory{
		ProjectID:       c.projectID,
		Capability:      CapabilityInventory,
		Status:          overall,
		Queries:         queries,
		Objects:         objects,
		Relations:       relations,
		Evidence:        evidence,
		HealthSummaries: healthSummaries,
		Summary: Summary{
			Objects:              len(objects),
			Relations:            len(relations),
			Evidence:             len(evidence),
			QueriesOK:            okCount,
			QueriesDegraded:      len(evidence) - okCount,
			UnresolvedReferences: unresolved,
		},
	}
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func sortedUniqueStrings(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

// Handle executes the read-only LB inventory.
func (h *InventoryHandler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	if h == nil {
		return capapi.Result{}, errors.New("lb inventory: handler is nil")
	}
	if len(bytes.TrimSpace(request.Input)) == 0 {
		return capapi.Result{}, errors.New("lb inventory: input is required")
	}
	var input InventoryInput
	if err := json.Unmarshal(request.Input, &input); err != nil {
		return capapi.Result{}, errors.New("lb inventory: invalid input")
	}
	input.ProjectID = strings.TrimSpace(input.ProjectID)
	if input.ProjectID == "" {
		return capapi.Result{}, errors.New("lb inventory: project_id is required")
	}
	nowFunc := h.Now
	if nowFunc == nil {
		nowFunc = time.Now
	}
	now := nowFunc().UTC()
	defaultObservedAt := now
	if parsed, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(input.ObservedAt)); err == nil {
		defaultObservedAt = parsed.UTC()
	}
	maxPayload := h.MaxPayloadBytes
	if maxPayload <= 0 {
		maxPayload = defaultMaxPayloadBytes
	}

	snapshotMode := len(input.Observations) > 0
	inline := map[string]Observation{}
	if snapshotMode {
		for _, obs := range input.Observations {
			if !IsReadOnlyQuery(obs.Query) {
				return capapi.Result{}, fmt.Errorf("lb inventory: %w", ErrReadOnlyViolation)
			}
			if _, duplicate := inline[obs.Query]; duplicate {
				return capapi.Result{}, errors.New("lb inventory: duplicate observation query")
			}
			inline[obs.Query] = obs
		}
	}

	request.Report(5, "lb inventory: resolving read-only observations")
	c := newCollector(input.ProjectID, h.MaxEntities)
	resolved := map[string]resolvedObservation{}
	for _, spec := range readOnlyQuerySpecs {
		var (
			obs   Observation
			found bool
		)
		if snapshotMode {
			obs, found = inline[spec.ID]
			if !found {
				obs = Observation{Query: spec.ID, Status: StatusUnavailable, Reason: "not_observed"}
			}
		} else if h.Runner == nil {
			obs = Observation{Query: spec.ID, Status: StatusUnavailable, Reason: "runner_error"}
		} else {
			var err error
			obs, err = h.runOne(ctx, spec.ID, request.Timeout)
			if err != nil {
				return capapi.Result{}, fmt.Errorf("lb inventory: %w", err)
			}
		}

		status, hint := canonicalObservationStatus(obs.Status)
		reason := canonicalReason(obs.Reason)
		if reason == "" {
			reason = hint
		}
		if status == StatusOK && reason != "" && hint == "" {
			reason = ""
		}
		if obs.Query != "" && obs.Query != spec.ID {
			status = StatusUnknown
			reason = "source_mismatch"
		}
		observedAt := normalizeObservedAt(obs.ObservedAt, defaultObservedAt)
		payload := obs.Payload
		digest := ""
		if status != StatusOK && status != StatusPartial {
			payload = nil
		} else {
			if len(payload) > maxPayload {
				status = StatusUnknown
				reason = "payload_too_large"
				payload = nil
			} else if len(payload) > 0 {
				sum := sha256.Sum256(payload)
				digest = "sha256:" + hex.EncodeToString(sum[:])
			}
		}
		evidenceID := opaqueRef("ev", input.ProjectID+"|"+spec.ID+"|"+observedAt+"|"+digest)
		evidence := Evidence{
			ID:         evidenceID,
			Query:      spec.ID,
			Component:  spec.Component,
			Status:     status,
			Reason:     reason,
			ObservedAt: observedAt,
			Digest:     digest,
		}
		c.evidenceIndex[spec.ID] = len(c.evidence)
		c.evidence = append(c.evidence, evidence)
		c.queryResults = append(c.queryResults, QueryResult{
			Query:     spec.ID,
			Component: spec.Component,
			Status:    status,
			Reason:    reason,
		})
		resolved[spec.ID] = resolvedObservation{
			payload:    append([]byte(nil), payload...),
			status:     status,
			reason:     reason,
			evidenceID: evidenceID,
			observedAt: observedAt,
		}
	}

	request.Report(60, "lb inventory: normalizing observations")
	c.applyLBInstance(ProductDPVS, QueryDPVSInstanceStatus, resolved[QueryDPVSInstanceStatus])
	c.applyLBVirtualServices(ProductDPVS, QueryDPVSVSList, resolved[QueryDPVSVSList])
	c.applyLBRealServers(ProductDPVS, QueryDPVSRSList, resolved[QueryDPVSRSList])
	c.applyLBHealth(ProductDPVS, QueryDPVSHealthSummary, resolved[QueryDPVSHealthSummary])
	c.applyLBInstance(ProductESLB, QueryESLBInstanceStatus, resolved[QueryESLBInstanceStatus])
	c.applyLBVirtualServices(ProductESLB, QueryESLBVSList, resolved[QueryESLBVSList])
	c.applyLBRealServers(ProductESLB, QueryESLBRSList, resolved[QueryESLBRSList])
	c.applyLBHealth(ProductESLB, QueryESLBHealthSummary, resolved[QueryESLBHealthSummary])

	inventory := c.finalize()
	inventory.ObservedAt = formatTime(now)
	request.Report(100, "lb inventory: completed")
	return capapi.Result{
		Output:  inventory,
		Summary: fmt.Sprintf("lb inventory status=%s objects=%d relations=%d evidence=%d", inventory.Status, len(inventory.Objects), len(inventory.Relations), len(inventory.Evidence)),
	}, nil
}

func (h *InventoryHandler) runOne(ctx context.Context, query string, requestTimeout time.Duration) (Observation, error) {
	timeout := h.QueryTimeout
	if timeout <= 0 {
		timeout = defaultQueryTimeout
	}
	if requestTimeout > 0 && requestTimeout < timeout {
		timeout = requestTimeout
	}
	queryCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	obs, err := h.Runner.Run(queryCtx, query)
	if err != nil {
		if errors.Is(err, ErrReadOnlyViolation) {
			return Observation{}, err
		}
		if errors.Is(err, context.Canceled) && ctx.Err() != nil {
			return Observation{}, context.Canceled
		}
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(queryCtx.Err(), context.DeadlineExceeded) {
			return Observation{Query: query, Status: StatusUnavailable, Reason: "timeout"}, nil
		}
		return Observation{Query: query, Status: StatusUnavailable, Reason: "runner_error"}, nil
	}
	return obs, nil
}
