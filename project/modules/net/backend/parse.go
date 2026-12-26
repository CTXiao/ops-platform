package backend

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
	"time"
)

type observation struct {
	raw      map[string]string
	conflict map[string]bool
}

func buildObservation(input map[string]string) *observation {
	obs := &observation{raw: map[string]string{}, conflict: map[string]bool{}}
	for rawKey, raw := range input {
		canonical := CanonicalCommand(rawKey)
		if canonical == "" {
			continue
		}
		if existing, ok := obs.raw[canonical]; ok {
			if existing != raw {
				obs.conflict[canonical] = true
			}
			continue
		}
		obs.raw[canonical] = raw
	}
	return obs
}

func (o *observation) lookup(command string) (string, string, string) {
	if o.conflict[command] {
		return "", StatusMalformed, "ambiguous_observation"
	}
	raw, ok := o.raw[command]
	if !ok {
		return "", StatusUnknown, "not_observed"
	}
	status, message := classifyResponse(raw)
	if status != "" {
		return "", status, message
	}
	return raw, "", ""
}

var (
	forbiddenResponseMarkers = []string{
		"permission denied", "insufficient privilege", "authorization failed",
		"authorisation failed", "not authorized", "access denied", "access is denied",
		"insufficient permission", "privilege level is too low", "forbidden",
	}
	timeoutResponseMarkers     = []string{"timed out", "timeout", "deadline exceeded"}
	unsupportedResponseMarkers = []string{
		"unrecognized command", "unknown command", "invalid command", "not supported",
		"unsupported", "command not found", "incomplete command", "ambiguous command",
		"not implemented", "does not support", "no such command", "not available",
	}
)

func containsAny(text string, markers []string) bool {
	for _, marker := range markers {
		if strings.Contains(text, marker) {
			return true
		}
	}
	return false
}

// classifyResponse maps explicit boundary error responses to degraded statuses.
// The returned messages are static codes; raw output is never echoed.
func classifyResponse(raw string) (string, string) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return StatusMalformed, "empty_output"
	}
	forbidden, timeout, unsupported := false, false, false
	for _, line := range strings.Split(trimmed, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		line = strings.TrimLeft(line, "%# ")
		lower := strings.ToLower(line)
		lower = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(lower, "error:"), "error "))
		if containsAny(lower, forbiddenResponseMarkers) {
			forbidden = true
		}
		if containsAny(lower, timeoutResponseMarkers) {
			timeout = true
		}
		if containsAny(lower, unsupportedResponseMarkers) {
			unsupported = true
		}
	}
	switch {
	case forbidden:
		return StatusForbidden, "forbidden_response"
	case timeout:
		return StatusTimeout, "timeout_response"
	case unsupported:
		return StatusUnsupported, "unsupported_response"
	}
	return "", ""
}

func normalizeObservedAt(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "unknown"
	}
	parsed, err := time.Parse(time.RFC3339Nano, trimmed)
	if err != nil {
		return "unknown"
	}
	return parsed.UTC().Format(time.RFC3339)
}

func normalizeSource(raw string) string {
	if strings.EqualFold(strings.TrimSpace(raw), "synthetic") {
		return "synthetic"
	}
	return "observed"
}

// degradedOutput builds an explicit fail-closed envelope with no objects,
// relations, evidence or raw input.
func degradedOutput(status, observedAt, message string) Output {
	out := Output{
		Status:       status,
		ObservedAt:   observedAt,
		Objects:      []Object{},
		Relations:    []Relation{},
		Evidence:     []Evidence{},
		Capabilities: make([]CapabilityState, 0, len(loadedCatalog.Families)),
	}
	for _, family := range loadedCatalog.Families {
		out.Capabilities = append(out.Capabilities, CapabilityState{Name: family, Status: status, Message: message})
	}
	return out
}

var versionCommands = buildVersionCommands()

func buildVersionCommands() []string {
	set := map[string]bool{}
	for _, dialect := range loadedCatalog.Dialects {
		for _, def := range dialect.Queries[FamilyVersion] {
			set[def.Command] = true
		}
	}
	return sortedKeys(set)
}

func summarizeParts(parts []CapabilityPart) (string, string) {
	anyAvailable := false
	counts := map[string]int{}
	firstMessage := map[string]string{}
	for _, part := range parts {
		if part.Status == StatusAvailable {
			anyAvailable = true
			continue
		}
		counts[part.Status]++
		if firstMessage[part.Status] == "" {
			firstMessage[part.Status] = part.Message
		} else if part.Status == StatusUnknown && firstMessage[part.Status] == "not_observed" && part.Message != "" && part.Message != "not_observed" {
			firstMessage[part.Status] = part.Message
		}
	}
	if anyAvailable {
		return StatusAvailable, ""
	}
	for _, status := range []string{StatusForbidden, StatusTimeout, StatusMalformed, StatusUnsupported, StatusUnknown} {
		if counts[status] > 0 {
			message := firstMessage[status]
			if message == "" && status == StatusUnknown {
				message = "not_observed"
			}
			return status, message
		}
	}
	return StatusUnknown, "not_observed"
}

// evaluateVersion chooses the vendor dialect from version-response evidence
// only. Command labels and input target/source labels never select a vendor.
func evaluateVersion(obs *observation) (CapabilityState, string, identity) {
	type scanned struct {
		part      CapabilityPart
		candidate bool
	}
	items := make([]scanned, 0, len(versionCommands))
	detected := map[string][]string{}
	for _, command := range versionCommands {
		raw, status, message := obs.lookup(command)
		if status != "" {
			items = append(items, scanned{part: CapabilityPart{Command: command, Status: status, Message: message}})
			continue
		}
		vendors := detectVendors(raw)
		if len(vendors) == 0 {
			items = append(items, scanned{part: CapabilityPart{Command: command, Status: StatusUnknown, Message: "unrecognized_vendor"}})
			continue
		}
		for _, vendor := range vendors {
			detected[vendor] = append(detected[vendor], raw)
		}
		items = append(items, scanned{part: CapabilityPart{Command: command, Status: StatusUnknown, Message: "ambiguous_vendor"}, candidate: true})
	}
	state := CapabilityState{Name: FamilyVersion}
	id := unknownIdentity()
	vendor := ""
	switch {
	case len(detected) > 1:
		state.Status = StatusUnknown
		state.Message = "ambiguous_vendor"
		for _, item := range items {
			part := item.part
			if item.candidate {
				part.Status = StatusUnknown
				part.Message = "ambiguous_vendor"
			}
			state.Parts = append(state.Parts, part)
		}
	case len(detected) == 1:
		for key := range detected {
			vendor = key
		}
		id = parseIdentity(vendor, detected[vendor])
		complete := id.Model != "unknown" && id.SoftwareVersion != "unknown"
		if complete {
			state.Status = StatusAvailable
		} else {
			state.Status = StatusMalformed
			state.Message = "incomplete_identity"
		}
		allowed := map[string]bool{}
		for _, command := range DialectQueries(vendor, FamilyVersion) {
			allowed[command] = true
		}
		for _, item := range items {
			part := item.part
			if !allowed[part.Command] && !item.candidate {
				continue
			}
			if part.Status == StatusUnknown && part.Message == "not_observed" && !item.candidate {
				continue
			}
			if item.candidate {
				if complete {
					part.Status = StatusAvailable
					part.Message = ""
				} else {
					part.Status = StatusMalformed
					part.Message = "incomplete_identity"
				}
			}
			state.Parts = append(state.Parts, part)
		}
	default:
		for _, item := range items {
			state.Parts = append(state.Parts, item.part)
		}
		state.Status, state.Message = summarizeParts(state.Parts)
	}
	return state, vendor, id
}

func buildDeviceObject(id identity, observedAt, source string) Object {
	attributes := map[string]any{
		"vendor":           valueOrUnknown(id.Vendor),
		"product_family":   valueOrUnknown(id.ProductFamily),
		"model":            valueOrUnknown(id.Model),
		"software_version": valueOrUnknown(id.SoftwareVersion),
		"role":             valueOrUnknown(id.Role),
		"source":           source,
		"observed_at":      observedAt,
	}
	if id.Patch != "" && id.Patch != "unknown" {
		attributes["patch"] = id.Patch
	}
	if id.SerialDigest != "" {
		attributes["serial_digest"] = id.SerialDigest
	}
	return Object{ID: deviceID(id), Type: TypeDevice, Name: "device", Attributes: attributes}
}

func valueOrUnknown(value string) string {
	if value == "" {
		return "unknown"
	}
	return value
}

type parsedGraph struct {
	objects   map[string]Object
	relations []Relation
	deviceID  string
}

func newGraph() *parsedGraph {
	return &parsedGraph{objects: map[string]Object{}, relations: []Relation{}}
}

func toInt(value any) int {
	switch typed := value.(type) {
	case int:
		return typed
	case int64:
		return int(typed)
	default:
		return 0
	}
}

func mergeObject(existing, incoming Object) Object {
	if existing.Name == "" || existing.Name == "unknown" {
		existing.Name = incoming.Name
	}
	if existing.Attributes == nil {
		existing.Attributes = map[string]any{}
	}
	for key, value := range incoming.Attributes {
		current, ok := existing.Attributes[key]
		if !ok || current == nil || current == "" || current == "unknown" {
			existing.Attributes[key] = value
			continue
		}
		if key == "member_count" && toInt(value) > toInt(current) {
			existing.Attributes[key] = value
		}
	}
	return existing
}

func (g *parsedGraph) addObject(object Object) {
	if existing, ok := g.objects[object.ID]; ok {
		g.objects[object.ID] = mergeObject(existing, object)
		return
	}
	g.objects[object.ID] = object
}

func (g *parsedGraph) addRelation(sourceID, targetID, semantics string) {
	if sourceID == "" || targetID == "" || sourceID == targetID {
		return
	}
	g.relations = append(g.relations, Relation{SourceID: sourceID, TargetID: targetID, Semantics: semantics})
}

func addChassisBoardRelations(graph *parsedGraph) {
	chassis := make([]string, 0, 1)
	boards := make([]string, 0, 4)
	for id, object := range graph.objects {
		switch object.Type {
		case TypeChassis:
			chassis = append(chassis, id)
		case TypeBoard:
			boards = append(boards, id)
		}
	}
	if len(chassis) != 1 {
		return
	}
	sort.Strings(boards)
	for _, board := range boards {
		graph.addRelation(chassis[0], board, SemanticsContains)
	}
}

var objectTypeOrder = map[string]int{
	TypeDevice: 0, TypeChassis: 1, TypeBoard: 2, TypeInterface: 3, TypeAggregate: 4,
	TypeVLAN: 5, TypeRoute: 6, TypeNeighbor: 7, TypeAlarm: 8, TypeResource: 9,
}

func sortedObjects(objects map[string]Object) []Object {
	result := make([]Object, 0, len(objects))
	for _, object := range objects {
		result = append(result, object)
	}
	sort.Slice(result, func(i, j int) bool {
		left, right := objectTypeOrder[result[i].Type], objectTypeOrder[result[j].Type]
		if left != right {
			return left < right
		}
		return result[i].ID < result[j].ID
	})
	return result
}

func finalizeRelations(relations []Relation, objects map[string]Object) []Relation {
	seen := map[string]bool{}
	result := make([]Relation, 0, len(relations))
	for _, relation := range relations {
		if _, ok := objects[relation.SourceID]; !ok {
			continue
		}
		if _, ok := objects[relation.TargetID]; !ok {
			continue
		}
		key := relation.SourceID + "|" + relation.TargetID + "|" + relation.Semantics
		if seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, relation)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].SourceID != result[j].SourceID {
			return result[i].SourceID < result[j].SourceID
		}
		if result[i].Semantics != result[j].Semantics {
			return result[i].Semantics < result[j].Semantics
		}
		return result[i].TargetID < result[j].TargetID
	})
	return result
}

func buildEvidence(family string, parts []CapabilityPart, source, observedAt string, obs *observation) (Evidence, bool) {
	hasher := sha256.New()
	used := false
	for _, part := range parts {
		if part.Status != StatusAvailable {
			continue
		}
		raw, ok := obs.raw[part.Command]
		if !ok {
			continue
		}
		used = true
		hasher.Write([]byte(family))
		hasher.Write([]byte{0})
		hasher.Write([]byte(part.Command))
		hasher.Write([]byte{0})
		hasher.Write([]byte(raw))
		hasher.Write([]byte{0})
	}
	if !used {
		return Evidence{}, false
	}
	return Evidence{
		Capability: family,
		Source:     source,
		ObservedAt: observedAt,
		Digest:     "sha256:" + hex.EncodeToString(hasher.Sum(nil)),
	}, true
}

// Parse is the pure parser shared by the capability handler and tests. It
// returns only normalized objects, relations, evidence digests and capability
// states; raw observations are never retained or echoed.
func Parse(input Input) Output {
	observedAt := normalizeObservedAt(input.ObservedAt)
	source := normalizeSource(input.Source)
	if len(input.Observed) == 0 {
		out := Output{Status: StatusUnknown, ObservedAt: observedAt, Objects: []Object{}, Relations: []Relation{}, Evidence: []Evidence{}}
		for _, family := range loadedCatalog.Families {
			out.Capabilities = append(out.Capabilities, CapabilityState{Name: family, Status: StatusUnknown, Message: "not_observed"})
		}
		return out
	}
	for rawKey := range input.Observed {
		if ForbiddenCommand(rawKey) {
			return degradedOutput(StatusForbidden, observedAt, "forbidden_command")
		}
	}
	obs := buildObservation(input.Observed)
	versionState, vendor, id := evaluateVersion(obs)
	graph := newGraph()
	hasAllowed := false
	for canonical := range obs.raw {
		if allowedQuerySet[canonical] {
			hasAllowed = true
			break
		}
	}
	if hasAllowed {
		device := buildDeviceObject(id, observedAt, source)
		graph.deviceID = device.ID
		graph.addObject(device)
	}
	capabilities := make([]CapabilityState, 0, len(loadedCatalog.Families))
	evidence := make([]Evidence, 0)
	for _, family := range loadedCatalog.Families {
		if family == FamilyVersion {
			capabilities = append(capabilities, versionState)
			if versionState.Status == StatusAvailable {
				if item, ok := buildEvidence(family, versionState.Parts, source, observedAt, obs); ok {
					evidence = append(evidence, item)
				}
			}
			continue
		}
		if vendor == "" {
			capabilities = append(capabilities, CapabilityState{Name: family, Status: StatusUnknown, Message: "vendor_unknown"})
			continue
		}
		state := parseNamedFamily(vendor, family, obs, graph)
		capabilities = append(capabilities, state)
		if state.Status == StatusAvailable {
			if item, ok := buildEvidence(family, state.Parts, source, observedAt, obs); ok {
				evidence = append(evidence, item)
			}
		}
	}
	addChassisBoardRelations(graph)
	status := StatusUnknown
	if versionState.Status == StatusAvailable {
		status = StatusAvailable
	}
	return Output{
		Status:       status,
		ObservedAt:   observedAt,
		Objects:      sortedObjects(graph.objects),
		Relations:    finalizeRelations(graph.relations, graph.objects),
		Evidence:     evidence,
		Capabilities: capabilities,
	}
}
