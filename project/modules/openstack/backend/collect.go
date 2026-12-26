package backend

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"

	capapi "ops-platform/platform/core/api/capabilities"
)

type run struct {
	input      Input
	projectID  string
	endpoint   *url.URL
	client     *readOnlyClient
	observedAt string
	pageLimit  int
	maxPages   int
	caps       []CapabilityState
	evidence   []Evidence
	objects    []Object
	relations  []Relation
	seq        int
}

func refFor(kind, value string) string {
	sum := sha256.Sum256([]byte("ops-platform/openstack-readonly/v1" + "\x00" + kind + "\x00" + value))
	return kind + ":" + hex.EncodeToString(sum[:12])
}

func intPtr(v int) *int       { return &v }
func int64Ptr(v int64) *int64 { return &v }
func boolPtr(v bool) *bool    { return &v }

func (r *run) record(name, status string, httpStatus, items int, detail string) {
	r.caps = append(r.caps, CapabilityState{Name: name, Status: status, Items: items, HTTPStatus: httpStatus, Detail: detail, ObservedAt: r.observedAt})
	r.seq++
	r.evidence = append(r.evidence, Evidence{
		ID:         fmt.Sprintf("ev-openstack-%03d", r.seq),
		Capability: name,
		Source:     "openstack-readonly-http",
		ObservedAt: r.observedAt,
		Status:     status,
		Method:     httpMethodGet,
		HTTPStatus: httpStatus,
		Items:      items,
		Detail:     detail,
	})
}

func (r *run) addObject(object Object) { r.objects = append(r.objects, object) }

func (r *run) addRelation(kind, sourceType, targetType, sourceID, targetID string) {
	r.relations = append(r.relations, Relation{Kind: kind, SourceType: sourceType, TargetType: targetType, SourceID: sourceID, TargetID: targetID, ObservedAt: r.observedAt})
}

func summarizeInventory(inv Inventory) string {
	return fmt.Sprintf("openstack inventory status=%s services=%d objects=%d relations=%d evidence=%d", inv.Status, len(inv.Static.Services), len(inv.Objects), len(inv.Relations), len(inv.Evidence))
}

func aggregateOpenStack(caps []CapabilityState, catalogOK bool) string {
	if !catalogOK {
		return StatusError
	}
	hard, soft, okCount := 0, 0, 0
	for _, c := range caps {
		switch c.Status {
		case CapOK:
			okCount++
		case CapPartial, CapDegraded, CapUnknown:
			soft++
		default:
			hard++
		}
	}
	switch {
	case hard > 0 && okCount > 0:
		return StatusPartial
	case hard > 0:
		return StatusError
	case soft > 0:
		return StatusDegraded
	default:
		return StatusOK
	}
}

func (r *run) finish(inv Inventory, catalogOK bool) Inventory {
	inv.Mode = "read_only"
	if r.objects == nil {
		r.objects = []Object{}
	}
	if r.relations == nil {
		r.relations = []Relation{}
	}
	if r.evidence == nil {
		r.evidence = []Evidence{}
	}
	inv.Objects = r.objects
	inv.Relations = r.relations
	inv.Evidence = r.evidence
	inv.Capabilities = r.caps
	inv.Status = aggregateOpenStack(inv.Capabilities, catalogOK)
	return inv
}

// --- generic JSON field helpers -------------------------------------------------

func decodeObject(raw json.RawMessage) (map[string]json.RawMessage, bool) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil || m == nil {
		return nil, false
	}
	return m, true
}

func fieldString(m map[string]json.RawMessage, key string) (string, bool) {
	raw, ok := m[key]
	if !ok {
		return "", false
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return "", false
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return "", false
		}
		s = strings.TrimSpace(s)
		return s, s != ""
	}
	var number json.Number
	if err := json.Unmarshal(raw, &number); err == nil {
		s := strings.TrimSpace(number.String())
		return s, s != ""
	}
	return "", false
}

func fieldInt64(m map[string]json.RawMessage, key string) (int64, bool) {
	raw, ok := m[key]
	if !ok {
		return 0, false
	}
	var number json.Number
	if err := json.Unmarshal(raw, &number); err != nil {
		return 0, false
	}
	v, err := strconv.ParseInt(strings.TrimSpace(number.String()), 10, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

func fieldInt(m map[string]json.RawMessage, key string) (int, bool) {
	v, ok := fieldInt64(m, key)
	if !ok {
		return 0, false
	}
	return int(v), true
}

func fieldBool(m map[string]json.RawMessage, key string) (bool, bool) {
	raw, ok := m[key]
	if !ok || strings.TrimSpace(string(raw)) == "null" {
		return false, false
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err != nil {
		return false, false
	}
	return b, true
}

func fieldArray(m map[string]json.RawMessage, key string) ([]json.RawMessage, bool) {
	raw, ok := m[key]
	if !ok || strings.TrimSpace(string(raw)) == "null" {
		return nil, false
	}
	var arr []json.RawMessage
	if err := json.Unmarshal(raw, &arr); err != nil || arr == nil {
		return nil, false
	}
	return arr, true
}

func fieldObject(m map[string]json.RawMessage, key string) (map[string]json.RawMessage, bool) {
	raw, ok := m[key]
	if !ok {
		return nil, false
	}
	return decodeObject(raw)
}

func isSafeToken(value string) bool {
	if len(value) == 0 || len(value) > 128 {
		return false
	}
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '.', r == '_', r == '-', r == ':':
		default:
			return false
		}
	}
	return true
}

func isSafeLabel(value string) bool {
	if len(value) == 0 || len(value) > 128 {
		return false
	}
	for index, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '.', r == '_', r == '-', r == ':', r == ' ':
			if index == 0 && r == ' ' {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func fieldsStatusOf(missing []string) string {
	if len(missing) > 0 {
		return CapDegraded
	}
	return CapOK
}

func sortedSet(values map[string]bool) []string {
	out := make([]string, 0, len(values))
	for value := range values {
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func normalizeEnum(raw string, allowed map[string]bool) string {
	value := strings.ToLower(strings.TrimSpace(raw))
	if value == "" || !allowed[value] {
		return ""
	}
	return value
}

var (
	hypervisorStates  = map[string]bool{"up": true, "down": true}
	adminStates       = map[string]bool{"enabled": true, "disabled": true}
	networkStatuses   = map[string]bool{"active": true, "down": true, "build": true, "error": true}
	instanceStatuses  = map[string]bool{"active": true, "build": true, "shutoff": true, "error": true, "paused": true, "suspended": true, "rescue": true, "deleted": true, "soft-deleted": true, "resize": true, "verify_resize": true, "revert_resize": true, "rebuild": true, "reboot": true, "hard_reboot": true}
	lbProvisionStates = map[string]bool{"active": true, "error": true, "pending_create": true, "pending_update": true, "pending_delete": true, "deleted": true}
	lbOperateStates   = map[string]bool{"online": true, "offline": true, "degraded": true, "draining": true, "error": true, "no_monitor": true}
	haHostTypes       = map[string]bool{"compute": true, "storage": true}
	haHostStates      = map[string]bool{"enabled": true, "disabled": true}
	haAlertTypes      = map[string]bool{"vm_ha": true, "host_ha": true, "instance_ha": true, "process_ha": true}
	haAlertStates     = map[string]bool{"running": true, "succeeded": true, "failed": true, "error": true, "ignored": true, "pending": true, "new": true, "completed": true}
)

// --- catalog and version discovery ----------------------------------------------

type catalogEndpoint struct {
	Interface string
	Region    string
	URL       string
}

type catalogService struct {
	Type      string
	Name      string
	Endpoints []catalogEndpoint
}

func parseCatalog(body []byte) ([]catalogService, string) {
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(body, &doc); err != nil || doc == nil {
		return nil, "malformed_json"
	}
	raw, ok := doc["catalog"]
	if !ok || strings.TrimSpace(string(raw)) == "null" {
		return nil, "missing_catalog"
	}
	var entries []json.RawMessage
	if err := json.Unmarshal(raw, &entries); err != nil || entries == nil {
		return nil, "malformed_catalog"
	}
	services := make([]catalogService, 0, len(entries))
	for _, entryRaw := range entries {
		entry, ok := decodeObject(entryRaw)
		if !ok {
			return nil, "malformed_catalog"
		}
		service := catalogService{}
		service.Type, _ = fieldString(entry, "type")
		service.Name, _ = fieldString(entry, "name")
		if endpoints, ok := fieldArray(entry, "endpoints"); ok {
			for _, endpointRaw := range endpoints {
				endpoint, ok := decodeObject(endpointRaw)
				if !ok {
					continue
				}
				item := catalogEndpoint{}
				iface, _ := fieldString(endpoint, "interface")
				item.Interface = strings.ToLower(iface)
				region, _ := fieldString(endpoint, "region")
				if region == "" {
					region, _ = fieldString(endpoint, "region_id")
				}
				item.Region = region
				item.URL, _ = fieldString(endpoint, "url")
				service.Endpoints = append(service.Endpoints, item)
			}
		}
		services = append(services, service)
	}
	return services, ""
}

func buildStaticServices(services []catalogService) ([]ServiceSummary, []string) {
	summaries := make([]ServiceSummary, 0, len(services))
	allRegions := map[string]bool{}
	for index, service := range services {
		serviceType := strings.ToLower(strings.TrimSpace(service.Type))
		if serviceType == "" || !isSafeToken(serviceType) {
			serviceType = "unknown"
		}
		serviceName := ""
		if isSafeToken(strings.TrimSpace(service.Name)) {
			serviceName = strings.TrimSpace(service.Name)
		}
		regions := map[string]bool{}
		interfaces := map[string]bool{}
		for _, endpoint := range service.Endpoints {
			if endpoint.Interface != "" {
				interfaces[endpoint.Interface] = true
			}
			if endpoint.Region != "" {
				regions[endpoint.Region] = true
				allRegions[endpoint.Region] = true
			}
		}
		regionList := sortedSet(regions)
		ref := refFor("openstack_service", fmt.Sprintf("%s\x00%s\x00%s\x00%d", serviceType, serviceName, strings.Join(regionList, ","), index))
		status := CapOK
		if serviceType == "unknown" {
			status = CapDegraded
		}
		summaries = append(summaries, ServiceSummary{
			Ref:           ref,
			ServiceType:   serviceType,
			ServiceName:   serviceName,
			Regions:       regionList,
			Interfaces:    sortedSet(interfaces),
			EndpointCount: len(service.Endpoints),
			APIVersion:    CapUnknown,
			VersionStatus: CapUnknown,
			Status:        status,
		})
	}
	return summaries, sortedSet(allRegions)
}

type serviceTarget struct {
	base         *url.URL
	region       string
	summaryIndex int
}

func serviceKindMatches(kind, serviceType string) bool {
	switch kind {
	case "compute":
		return serviceType == "compute"
	case "network":
		return serviceType == "network"
	case "load-balancer":
		return serviceType == "load-balancer" || serviceType == "lbaas" || serviceType == "octavia" || serviceType == "loadbalancer"
	case "masakari":
		return serviceType == "masakari" || serviceType == "instance-ha" || serviceType == "ha"
	}
	return false
}

func selectTarget(services []catalogService, kind, region string) (*serviceTarget, string, int) {
	matched := -1
	for index := range services {
		if serviceKindMatches(kind, strings.ToLower(strings.TrimSpace(services[index].Type))) {
			matched = index
			break
		}
	}
	if matched < 0 {
		return nil, "service_not_in_catalog", -1
	}
	for _, endpoint := range services[matched].Endpoints {
		if strings.ToLower(strings.TrimSpace(endpoint.Interface)) != "public" {
			continue
		}
		if region != "" && endpoint.Region != region {
			continue
		}
		if strings.TrimSpace(endpoint.URL) == "" {
			continue
		}
		base, err := parseBaseEndpoint(endpoint.URL)
		if err != nil {
			continue
		}
		return &serviceTarget{base: base, region: endpoint.Region, summaryIndex: matched}, "", matched
	}
	if region != "" {
		return nil, "region_not_available", matched
	}
	return nil, "no_public_endpoint", matched
}

func parseVersionDoc(body []byte) (string, bool) {
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(body, &doc); err != nil || doc == nil {
		return "", false
	}
	if raw, ok := doc["version"]; ok {
		if version, ok := decodeObject(raw); ok {
			value := versionValue(version)
			if value != "" {
				return value, true
			}
		}
	}
	if raw, ok := doc["versions"]; ok {
		var list []json.RawMessage
		if err := json.Unmarshal(raw, &list); err == nil && list != nil {
			if value, ok := pickVersionList(list); ok {
				return value, true
			}
		}
		if versions, ok := decodeObject(raw); ok {
			if values, ok := fieldArray(versions, "values"); ok {
				if value, ok := pickVersionList(values); ok {
					return value, true
				}
			}
		}
	}
	return "", false
}

func versionValue(m map[string]json.RawMessage) string {
	value, _ := fieldString(m, "version")
	if value == "" {
		value, _ = fieldString(m, "id")
	}
	if !isSafeToken(value) {
		return ""
	}
	return value
}

func pickVersionList(list []json.RawMessage) (string, bool) {
	first := ""
	for _, raw := range list {
		entry, ok := decodeObject(raw)
		if !ok {
			continue
		}
		value := versionValue(entry)
		if value == "" {
			continue
		}
		if first == "" {
			first = value
		}
		status, _ := fieldString(entry, "status")
		switch strings.ToLower(strings.TrimSpace(status)) {
		case "current", "stable", "supported":
			return value, true
		}
	}
	if first != "" {
		return first, true
	}
	return "", false
}

// --- pagination ----------------------------------------------------------------

func nonNilItems(items []json.RawMessage) []json.RawMessage {
	if items == nil {
		return []json.RawMessage{}
	}
	return items
}

func markerFromItem(raw json.RawMessage, keys []string) string {
	item, ok := decodeObject(raw)
	if !ok {
		return ""
	}
	for _, key := range keys {
		if value, ok := fieldString(item, key); ok {
			return value
		}
	}
	return ""
}

func listURLBuilder(base *url.URL, version, suffix string, limit int) func(marker string) string {
	return func(marker string) string {
		u := serviceURL(base, version, suffix)
		query := u.Query()
		query.Set("limit", strconv.Itoa(limit))
		if marker != "" {
			query.Set("marker", marker)
		}
		u.RawQuery = query.Encode()
		return u.String()
	}
}

func queryURLBuilder(base *url.URL, limit int) func(marker string) string {
	return func(marker string) string {
		u := *base
		query := u.Query()
		query.Set("limit", strconv.Itoa(limit))
		if marker != "" {
			query.Set("marker", marker)
		}
		u.RawQuery = query.Encode()
		return u.String()
	}
}

// nextPageHint inspects response pagination metadata. It reports whether an
// explicit pagination metadata block is present and whether it advertises a
// non-empty next link. The link URL is never followed or emitted; pagination
// keeps using the fixed allowlisted path with a marker from the last item.
func nextPageHint(doc map[string]json.RawMessage, field string) (bool, bool) {
	candidates := []string{"links", field + "_links"}
	if strings.HasSuffix(field, "s") {
		candidates = append(candidates, strings.TrimSuffix(field, "s")+"_links")
	}
	hasMetadata := false
	for _, key := range candidates {
		raw, ok := doc[key]
		if !ok || strings.TrimSpace(string(raw)) == "null" {
			continue
		}
		var links []json.RawMessage
		if err := json.Unmarshal(raw, &links); err == nil && links != nil {
			hasMetadata = true
			for _, linkRaw := range links {
				link, ok := decodeObject(linkRaw)
				if !ok {
					continue
				}
				rel, _ := fieldString(link, "rel")
				if !strings.EqualFold(strings.TrimSpace(rel), "next") {
					continue
				}
				if href, ok := fieldString(link, "href"); ok && href != "" {
					return true, true
				}
			}
			continue
		}
		if object, ok := decodeObject(raw); ok {
			hasMetadata = true
			if nextRaw, ok := object["next"]; ok && strings.TrimSpace(string(nextRaw)) != "" && strings.TrimSpace(string(nextRaw)) != "null" {
				return true, true
			}
		}
	}
	if raw, ok := doc["next"]; ok && strings.TrimSpace(string(raw)) != "" && strings.TrimSpace(string(raw)) != "null" {
		var nextURL string
		if err := json.Unmarshal(raw, &nextURL); err == nil && strings.TrimSpace(nextURL) != "" {
			return true, true
		}
		if object, ok := decodeObject(raw); ok && len(object) > 0 {
			return true, true
		}
	}
	return hasMetadata, false
}

// fetchAll performs bounded marker pagination over one allowlisted list path.
// Completion is recognised by an empty page or explicit pagination metadata
// without a next link, never by a short page alone: a server-capped limit may
// return a short page while more pages remain. If a page carries items and no
// next metadata is present, one more marker request is issued until an empty
// page proves the end; every extra page counts toward the maxPages bound.
func (r *run) fetchAll(ctx context.Context, makeURL func(marker string) string, field string, idKeys []string) ([]json.RawMessage, string, int, string) {
	var collected []json.RawMessage
	marker := ""
	httpStatus := 0
	for page := 0; page < r.maxPages; page++ {
		res := r.client.fetch(ctx, httpMethodGet, makeURL(marker))
		if !res.OK {
			if len(collected) == 0 {
				return nil, res.Status, res.HTTPStatus, res.Detail
			}
			return collected, res.Status, res.HTTPStatus, res.Detail
		}
		httpStatus = res.HTTPStatus
		var doc map[string]json.RawMessage
		if err := json.Unmarshal(res.Body, &doc); err != nil || doc == nil {
			if len(collected) == 0 {
				return nil, CapDegraded, res.HTTPStatus, "malformed_json"
			}
			return collected, CapDegraded, res.HTTPStatus, "malformed_json"
		}
		raw, ok := doc[field]
		if !ok || strings.TrimSpace(string(raw)) == "null" {
			if len(collected) == 0 {
				return nil, CapDegraded, res.HTTPStatus, "missing_field_" + field
			}
			return collected, CapDegraded, res.HTTPStatus, "missing_field_" + field
		}
		var pageItems []json.RawMessage
		if err := json.Unmarshal(raw, &pageItems); err != nil || pageItems == nil {
			if len(collected) == 0 {
				return nil, CapDegraded, res.HTTPStatus, "malformed_field_" + field
			}
			return collected, CapDegraded, res.HTTPStatus, "malformed_field_" + field
		}
		if len(pageItems) == 0 {
			// An explicitly empty page proves the end of the collection.
			return nonNilItems(collected), CapOK, httpStatus, ""
		}
		collected = append(collected, pageItems...)
		hasMetadata, hasNext := nextPageHint(doc, field)
		if page == r.maxPages-1 {
			return nonNilItems(collected), CapPartial, httpStatus, "pagination_truncated"
		}
		if hasMetadata && !hasNext {
			// Explicit pagination metadata with no next link is an authoritative end.
			return nonNilItems(collected), CapOK, httpStatus, ""
		}
		// hasNext or absent pagination metadata: never trust a short page alone;
		// continue with a marker from the last item until an empty page arrives.
		next := markerFromItem(pageItems[len(pageItems)-1], idKeys)
		if next == "" {
			return nonNilItems(collected), CapPartial, httpStatus, "pagination_marker_missing"
		}
		if next == marker {
			return nonNilItems(collected), CapPartial, httpStatus, "pagination_marker_repeated"
		}
		if len(next) > 256 {
			return nonNilItems(collected), CapPartial, httpStatus, "pagination_marker_invalid"
		}
		marker = next
	}
	return nonNilItems(collected), CapPartial, httpStatus, "pagination_truncated"
}

// --- collection orchestration --------------------------------------------------

func (r *run) collect(ctx context.Context, request capapi.Request) Inventory {
	observedAt := r.observedAt
	projectRef := refFor("openstack_project", r.projectID)
	cloudRef := refFor("openstack_cloud", r.projectID)
	static := StaticModel{
		ObservedAt: observedAt,
		CloudRef:   cloudRef,
		AuthScope:  "project_bound",
		ProjectRef: projectRef,
		Regions:    []string{},
		Services:   []ServiceSummary{},
		Versions:   []VersionSummary{},
	}
	dynamic := DynamicModel{ObservedAt: observedAt}
	inventory := Inventory{ObservedAt: observedAt, Mode: "read_only", ProjectRef: projectRef, Static: static, Dynamic: dynamic}

	request.Report(10, "openstack: reading service catalog")
	catalogRes := r.client.fetch(ctx, httpMethodGet, identityCatalogURL(r.endpoint).String())
	if !catalogRes.OK {
		r.record("catalog", catalogRes.Status, catalogRes.HTTPStatus, 0, catalogRes.Detail)
		return r.finish(inventory, false)
	}
	services, catalogDetail := parseCatalog(catalogRes.Body)
	if catalogDetail != "" {
		r.record("catalog", CapDegraded, catalogRes.HTTPStatus, 0, catalogDetail)
		return r.finish(inventory, false)
	}
	r.record("catalog", CapOK, catalogRes.HTTPStatus, len(services), "")
	summaries, regions := buildStaticServices(services)
	static.Regions = regions
	static.Services = summaries

	type kindSpec struct {
		kind    string
		version string
	}
	kinds := []kindSpec{
		{kind: "compute", version: "v2.1"},
		{kind: "network", version: "v2.0"},
		{kind: "load-balancer", version: "v2.0"},
		{kind: "masakari", version: "v1"},
	}
	targets := map[string]*serviceTarget{}
	reasons := map[string]string{}
	for _, spec := range kinds {
		target, reason, matched := selectTarget(services, spec.kind, r.input.Region)
		if target != nil {
			targets[spec.kind] = target
			static.Services[target.summaryIndex].SelectedRegion = target.region
		} else {
			reasons[spec.kind] = reason
			if matched >= 0 {
				static.Services[matched].VersionStatus = CapUnsupported
			}
		}
	}

	request.Report(20, "openstack: discovering API versions")
	discover := func(capName string, targetURL *url.URL, summaryIndex int, serviceType string) {
		res := r.client.fetch(ctx, httpMethodGet, targetURL.String())
		version := CapUnknown
		status := CapUnknown
		detail := "version_unknown"
		if res.OK {
			if parsed, ok := parseVersionDoc(res.Body); ok {
				version = parsed
				status = CapOK
				detail = ""
			}
		} else if res.Status == CapUnauthorized || res.Status == CapForbidden {
			status = res.Status
			detail = res.Detail
		}
		static.Versions = append(static.Versions, VersionSummary{ServiceType: serviceType, Version: version, Status: status, Detail: detail})
		if summaryIndex >= 0 && summaryIndex < len(static.Services) {
			static.Services[summaryIndex].APIVersion = version
			static.Services[summaryIndex].VersionStatus = status
		}
		r.record(capName, status, res.HTTPStatus, 0, detail)
	}
	identityIndex := -1
	for index := range static.Services {
		if static.Services[index].ServiceType == "identity" {
			identityIndex = index
			break
		}
	}
	discover("version.identity", identityVersionURL(r.endpoint), identityIndex, "identity")
	for _, spec := range kinds {
		target := targets[spec.kind]
		if target == nil {
			reason := reasons[spec.kind]
			static.Versions = append(static.Versions, VersionSummary{ServiceType: spec.kind, Version: CapUnknown, Status: CapUnsupported, Detail: reason})
			r.record("version."+spec.kind, CapUnsupported, 0, 0, reason)
			continue
		}
		discover("version."+spec.kind, serviceVersionURL(target.base, spec.version), target.summaryIndex, spec.kind)
	}

	cloudStatic := map[string]any{
		"cloud_ref":     cloudRef,
		"auth_scope":    "project_bound",
		"project_ref":   projectRef,
		"regions":       static.Regions,
		"service_count": len(static.Services),
	}
	r.addObject(Object{Type: "openstack_cloud", ID: cloudRef, Scope: ScopeStatic, Status: CapOK, ObservedAt: observedAt, Static: cloudStatic})
	for _, service := range static.Services {
		r.addObject(Object{Type: "openstack_service", ID: service.Ref, Scope: ScopeStatic, Status: service.Status, ObservedAt: observedAt, Static: service})
		r.addRelation("openstack_has_service", "openstack_cloud", "openstack_service", cloudRef, service.Ref)
	}

	request.Report(35, "openstack: collecting compute summaries")
	hvHosts := r.collectHypervisors(ctx, targets["compute"], reasons["compute"], cloudRef, &dynamic)
	r.collectInstances(ctx, targets["compute"], reasons["compute"], cloudRef, hvHosts, &dynamic)

	request.Report(55, "openstack: collecting network summaries")
	networkTarget := targets["network"]
	networkReason := reasons["network"]
	r.collectNetworkAgents(ctx, networkTarget, networkReason, cloudRef, &dynamic)
	networkRefs := r.collectNetworks(ctx, networkTarget, networkReason, cloudRef, &dynamic)
	r.collectPorts(ctx, networkTarget, networkReason, cloudRef, networkRefs, &dynamic)

	request.Report(75, "openstack: collecting load balancer summaries")
	r.collectLoadBalancers(ctx, targets["load-balancer"], reasons["load-balancer"], cloudRef, &dynamic)

	request.Report(85, "openstack: collecting masakari summaries")
	haHostRefs := r.collectMasakariHosts(ctx, targets["masakari"], reasons["masakari"], cloudRef, &dynamic)
	r.collectMasakariAlerts(ctx, targets["masakari"], reasons["masakari"], cloudRef, haHostRefs, &dynamic)

	request.Report(95, "openstack: assembling normalized inventory")
	inventory.Static = static
	inventory.Dynamic = dynamic
	return r.finish(inventory, true)
}

// --- compute collectors --------------------------------------------------------

func (r *run) collectHypervisors(ctx context.Context, target *serviceTarget, reason, cloudRef string, dynamic *DynamicModel) map[string]string {
	hvHosts := map[string]string{}
	if target == nil {
		r.record("compute.hypervisors", CapUnsupported, 0, 0, reason)
		return hvHosts
	}
	u := serviceURL(target.base, "v2.1", "/os-hypervisors/detail")
	res := r.client.fetch(ctx, httpMethodGet, u.String())
	if !res.OK {
		r.record("compute.hypervisors", res.Status, res.HTTPStatus, 0, res.Detail)
		return hvHosts
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(res.Body, &doc); err != nil || doc == nil {
		r.record("compute.hypervisors", CapDegraded, res.HTTPStatus, 0, "malformed_json")
		return hvHosts
	}
	raw, ok := doc["hypervisors"]
	if !ok || strings.TrimSpace(string(raw)) == "null" {
		r.record("compute.hypervisors", CapDegraded, res.HTTPStatus, 0, "missing_field_hypervisors")
		return hvHosts
	}
	var arr []json.RawMessage
	if err := json.Unmarshal(raw, &arr); err != nil || arr == nil {
		r.record("compute.hypervisors", CapDegraded, res.HTTPStatus, 0, "malformed_field_hypervisors")
		return hvHosts
	}
	dynamic.Hypervisors = make([]HypervisorSummary, 0, len(arr))
	itemMissing := false
	skipped := 0
	for _, itemRaw := range arr {
		m, ok := decodeObject(itemRaw)
		if !ok {
			skipped++
			continue
		}
		id, _ := fieldString(m, "id")
		hostname, hasHostname := fieldString(m, "hypervisor_hostname")
		identity := hostname
		if identity == "" {
			identity = id
		}
		if identity == "" {
			skipped++
			continue
		}
		ref := refFor("openstack_hypervisor", identity)
		summary := HypervisorSummary{Ref: ref, State: CapUnknown, AdminState: CapUnknown, HypervisorType: CapUnknown}
		var mf []string
		stateRaw, _ := fieldString(m, "state")
		if norm := normalizeEnum(stateRaw, hypervisorStates); norm != "" {
			summary.State = norm
		} else {
			mf = append(mf, "state")
		}
		adminRaw, _ := fieldString(m, "status")
		if norm := normalizeEnum(adminRaw, adminStates); norm != "" {
			summary.AdminState = norm
		} else {
			mf = append(mf, "status")
		}
		if hvType, ok := fieldString(m, "hypervisor_type"); ok && isSafeToken(hvType) {
			summary.HypervisorType = strings.ToLower(hvType)
		} else {
			mf = append(mf, "hypervisor_type")
		}
		if v, ok := fieldInt(m, "vcpus"); ok {
			summary.VCPUs = intPtr(v)
		} else {
			mf = append(mf, "vcpus")
		}
		if v, ok := fieldInt(m, "vcpus_used"); ok {
			summary.VCPUsUsed = intPtr(v)
		} else {
			mf = append(mf, "vcpus_used")
		}
		if v, ok := fieldInt(m, "memory_mb"); ok {
			summary.MemoryMB = intPtr(v)
		} else {
			mf = append(mf, "memory_mb")
		}
		if v, ok := fieldInt(m, "memory_mb_used"); ok {
			summary.MemoryMBUsed = intPtr(v)
		} else {
			mf = append(mf, "memory_mb_used")
		}
		if v, ok := fieldInt(m, "local_gb"); ok {
			summary.LocalGB = intPtr(v)
		} else {
			mf = append(mf, "local_gb")
		}
		if v, ok := fieldInt(m, "local_gb_used"); ok {
			summary.LocalGBUsed = intPtr(v)
		} else {
			mf = append(mf, "local_gb_used")
		}
		if v, ok := fieldInt(m, "running_vms"); ok {
			summary.RunningVMs = intPtr(v)
		} else {
			mf = append(mf, "running_vms")
		}
		summary.MissingFields = mf
		summary.FieldsStatus = fieldsStatusOf(mf)
		if len(mf) > 0 {
			itemMissing = true
		}
		dynamic.Hypervisors = append(dynamic.Hypervisors, summary)
		r.addObject(Object{Type: "openstack_hypervisor", ID: ref, Scope: ScopeDynamic, Status: summary.FieldsStatus, ObservedAt: r.observedAt, Dynamic: summary, MissingFields: mf})
		r.addRelation("openstack_owns", "openstack_cloud", "openstack_hypervisor", cloudRef, ref)
		if hasHostname {
			hvHosts[hostname] = ref
		}
	}
	status := CapOK
	detail := ""
	if itemMissing || skipped > 0 {
		status = CapPartial
		detail = "missing_fields"
		if skipped > 0 && !itemMissing {
			detail = "missing_identity"
		}
	}
	r.record("compute.hypervisors", status, res.HTTPStatus, len(dynamic.Hypervisors), detail)
	return hvHosts
}

func (r *run) collectInstances(ctx context.Context, target *serviceTarget, reason, cloudRef string, hvHosts map[string]string, dynamic *DynamicModel) {
	if target == nil {
		r.record("compute.instances", CapUnsupported, 0, 0, reason)
		return
	}
	items, status, httpStatus, detail := r.fetchAll(ctx, listURLBuilder(target.base, "v2.1", "/servers/detail", r.pageLimit), "servers", []string{"id"})
	if len(items) == 0 && status != CapOK {
		r.record("compute.instances", status, httpStatus, 0, detail)
		return
	}
	dynamic.Instances = make([]InstanceSummary, 0, len(items))
	itemMissing := false
	skipped := 0
	for _, itemRaw := range items {
		m, ok := decodeObject(itemRaw)
		if !ok {
			skipped++
			continue
		}
		id, ok := fieldString(m, "id")
		if !ok {
			skipped++
			continue
		}
		ref := refFor("openstack_instance", id)
		summary := InstanceSummary{Ref: ref, Status: CapUnknown, AvailabilityZone: CapUnknown}
		var mf []string
		statusRaw, _ := fieldString(m, "status")
		if norm := normalizeEnum(statusRaw, instanceStatuses); norm != "" {
			summary.Status = norm
		} else {
			mf = append(mf, "status")
		}
		hostRaw, hasHost := fieldString(m, "OS-EXT-SRV-ATTR:hypervisor_hostname")
		if hasHost {
			summary.HostRef = refFor("openstack_hypervisor", hostRaw)
		} else {
			mf = append(mf, "hypervisor_hostname")
		}
		if az, ok := fieldString(m, "OS-EXT-AZ:availability_zone"); ok && isSafeToken(az) {
			summary.AvailabilityZone = az
		} else {
			mf = append(mf, "availability_zone")
		}
		if flavor, ok := fieldObject(m, "flavor"); ok {
			if v, ok := fieldInt(flavor, "vcpus"); ok {
				summary.VCPUs = intPtr(v)
			} else {
				mf = append(mf, "flavor_vcpus")
			}
			if v, ok := fieldInt(flavor, "ram"); ok {
				summary.RAMMB = intPtr(v)
			} else {
				mf = append(mf, "flavor_ram_mb")
			}
			if v, ok := fieldInt(flavor, "disk"); ok {
				summary.DiskGB = intPtr(v)
			} else {
				mf = append(mf, "flavor_disk_gb")
			}
		} else {
			mf = append(mf, "flavor", "flavor_vcpus", "flavor_ram_mb", "flavor_disk_gb")
		}
		summary.MissingFields = mf
		summary.FieldsStatus = fieldsStatusOf(mf)
		if len(mf) > 0 {
			itemMissing = true
		}
		dynamic.Instances = append(dynamic.Instances, summary)
		r.addObject(Object{Type: "openstack_instance", ID: ref, Scope: ScopeDynamic, Status: summary.FieldsStatus, ObservedAt: r.observedAt, Dynamic: summary, MissingFields: mf})
		r.addRelation("openstack_owns", "openstack_cloud", "openstack_instance", cloudRef, ref)
		if hasHost {
			if hvRef, ok := hvHosts[hostRaw]; ok {
				r.addRelation("openstack_hosts", "openstack_hypervisor", "openstack_instance", hvRef, ref)
			}
		}
	}
	finalStatus := status
	finalDetail := detail
	if status == CapOK {
		if itemMissing {
			finalStatus = CapPartial
			finalDetail = "missing_fields"
		} else if skipped > 0 {
			finalStatus = CapPartial
			finalDetail = "missing_identity"
		}
	} else if (itemMissing || skipped > 0) && finalDetail == "" {
		finalDetail = "missing_fields"
	}
	r.record("compute.instances", finalStatus, httpStatus, len(dynamic.Instances), finalDetail)
}

// --- network collectors --------------------------------------------------------

func (r *run) collectNetworkAgents(ctx context.Context, target *serviceTarget, reason, cloudRef string, dynamic *DynamicModel) {
	if target == nil {
		r.record("network.agents", CapUnsupported, 0, 0, reason)
		return
	}
	items, status, httpStatus, detail := r.fetchAll(ctx, listURLBuilder(target.base, "v2.0", "/agents", r.pageLimit), "agents", []string{"id"})
	if len(items) == 0 && status != CapOK {
		r.record("network.agents", status, httpStatus, 0, detail)
		return
	}
	dynamic.NetworkAgents = make([]NetworkAgentSummary, 0, len(items))
	itemMissing := false
	skipped := 0
	for _, itemRaw := range items {
		m, ok := decodeObject(itemRaw)
		if !ok {
			skipped++
			continue
		}
		id, ok := fieldString(m, "id")
		if !ok {
			skipped++
			continue
		}
		ref := refFor("openstack_network_agent", id)
		summary := NetworkAgentSummary{Ref: ref, AgentType: CapUnknown}
		var mf []string
		if agentType, ok := fieldString(m, "agent_type"); ok && isSafeLabel(agentType) {
			summary.AgentType = strings.ToLower(agentType)
		} else {
			mf = append(mf, "agent_type")
		}
		if host, ok := fieldString(m, "host"); ok {
			summary.HostRef = refFor("openstack_agent_host", host)
		} else {
			mf = append(mf, "host")
		}
		if alive, ok := fieldBool(m, "alive"); ok {
			summary.Alive = boolPtr(alive)
		} else {
			mf = append(mf, "alive")
		}
		if admin, ok := fieldBool(m, "admin_state_up"); ok {
			summary.AdminStateUp = boolPtr(admin)
		} else {
			mf = append(mf, "admin_state_up")
		}
		summary.MissingFields = mf
		summary.FieldsStatus = fieldsStatusOf(mf)
		if len(mf) > 0 {
			itemMissing = true
		}
		dynamic.NetworkAgents = append(dynamic.NetworkAgents, summary)
		r.addObject(Object{Type: "openstack_network_agent", ID: ref, Scope: ScopeDynamic, Status: summary.FieldsStatus, ObservedAt: r.observedAt, Dynamic: summary, MissingFields: mf})
		r.addRelation("openstack_owns", "openstack_cloud", "openstack_network_agent", cloudRef, ref)
	}
	finalStatus := status
	finalDetail := detail
	if status == CapOK {
		if itemMissing {
			finalStatus = CapPartial
			finalDetail = "missing_fields"
		} else if skipped > 0 {
			finalStatus = CapPartial
			finalDetail = "missing_identity"
		}
	} else if (itemMissing || skipped > 0) && finalDetail == "" {
		finalDetail = "missing_fields"
	}
	r.record("network.agents", finalStatus, httpStatus, len(dynamic.NetworkAgents), finalDetail)
}

func (r *run) collectNetworks(ctx context.Context, target *serviceTarget, reason, cloudRef string, dynamic *DynamicModel) map[string]string {
	networkRefs := map[string]string{}
	if target == nil {
		r.record("network.networks", CapUnsupported, 0, 0, reason)
		return networkRefs
	}
	items, status, httpStatus, detail := r.fetchAll(ctx, listURLBuilder(target.base, "v2.0", "/networks", r.pageLimit), "networks", []string{"id"})
	if len(items) == 0 && status != CapOK {
		r.record("network.networks", status, httpStatus, 0, detail)
		return networkRefs
	}
	dynamic.Networks = make([]NetworkSummary, 0, len(items))
	itemMissing := false
	skipped := 0
	for _, itemRaw := range items {
		m, ok := decodeObject(itemRaw)
		if !ok {
			skipped++
			continue
		}
		id, ok := fieldString(m, "id")
		if !ok {
			skipped++
			continue
		}
		ref := refFor("openstack_network", id)
		summary := NetworkSummary{Ref: ref, Status: CapUnknown}
		var mf []string
		statusRaw, _ := fieldString(m, "status")
		if norm := normalizeEnum(statusRaw, networkStatuses); norm != "" {
			summary.Status = norm
		} else {
			mf = append(mf, "status")
		}
		if v, ok := fieldBool(m, "admin_state_up"); ok {
			summary.AdminStateUp = boolPtr(v)
		} else {
			mf = append(mf, "admin_state_up")
		}
		if v, ok := fieldBool(m, "shared"); ok {
			summary.Shared = boolPtr(v)
		} else {
			mf = append(mf, "shared")
		}
		if v, ok := fieldBool(m, "router:external"); ok {
			summary.External = boolPtr(v)
		} else {
			mf = append(mf, "external")
		}
		if v, ok := fieldInt(m, "mtu"); ok {
			summary.MTU = intPtr(v)
		} else {
			mf = append(mf, "mtu")
		}
		if subnets, ok := fieldArray(m, "subnets"); ok {
			count := len(subnets)
			summary.SubnetCount = intPtr(count)
		} else {
			mf = append(mf, "subnets")
		}
		summary.MissingFields = mf
		summary.FieldsStatus = fieldsStatusOf(mf)
		if len(mf) > 0 {
			itemMissing = true
		}
		dynamic.Networks = append(dynamic.Networks, summary)
		r.addObject(Object{Type: "openstack_network", ID: ref, Scope: ScopeDynamic, Status: summary.FieldsStatus, ObservedAt: r.observedAt, Dynamic: summary, MissingFields: mf})
		r.addRelation("openstack_owns", "openstack_cloud", "openstack_network", cloudRef, ref)
		networkRefs[id] = ref
	}
	finalStatus := status
	finalDetail := detail
	if status == CapOK {
		if itemMissing {
			finalStatus = CapPartial
			finalDetail = "missing_fields"
		} else if skipped > 0 {
			finalStatus = CapPartial
			finalDetail = "missing_identity"
		}
	} else if (itemMissing || skipped > 0) && finalDetail == "" {
		finalDetail = "missing_fields"
	}
	r.record("network.networks", finalStatus, httpStatus, len(dynamic.Networks), finalDetail)
	return networkRefs
}

func (r *run) collectPorts(ctx context.Context, target *serviceTarget, reason, cloudRef string, networkRefs map[string]string, dynamic *DynamicModel) {
	if target == nil {
		r.record("network.ports", CapUnsupported, 0, 0, reason)
		return
	}
	items, status, httpStatus, detail := r.fetchAll(ctx, listURLBuilder(target.base, "v2.0", "/ports", r.pageLimit), "ports", []string{"id"})
	if len(items) == 0 && status != CapOK {
		r.record("network.ports", status, httpStatus, 0, detail)
		return
	}
	dynamic.Ports = make([]PortSummary, 0, len(items))
	counts := &PortCounts{ByStatus: map[string]int{}, ByNetwork: map[string]int{}}
	itemMissing := false
	skipped := 0
	for _, itemRaw := range items {
		m, ok := decodeObject(itemRaw)
		if !ok {
			skipped++
			continue
		}
		id, ok := fieldString(m, "id")
		if !ok {
			skipped++
			continue
		}
		ref := refFor("openstack_port", id)
		summary := PortSummary{Ref: ref, Status: CapUnknown}
		var mf []string
		if networkID, ok := fieldString(m, "network_id"); ok {
			summary.NetworkRef = refFor("openstack_network", networkID)
		} else {
			mf = append(mf, "network_id")
		}
		statusRaw, _ := fieldString(m, "status")
		if norm := normalizeEnum(statusRaw, networkStatuses); norm != "" {
			summary.Status = norm
		} else {
			mf = append(mf, "status")
		}
		if admin, ok := fieldBool(m, "admin_state_up"); ok {
			summary.AdminStateUp = boolPtr(admin)
			if admin {
				counts.AdminUp++
			} else {
				counts.AdminDown++
			}
		} else {
			mf = append(mf, "admin_state_up")
		}
		if fixedIPs, ok := fieldArray(m, "fixed_ips"); ok {
			summary.FixedIPCount = intPtr(len(fixedIPs))
		} else {
			mf = append(mf, "fixed_ips")
		}
		if mac, ok := fieldString(m, "mac_address"); ok {
			hasMAC := mac != ""
			summary.HasMAC = boolPtr(hasMAC)
		} else {
			mf = append(mf, "mac_address")
		}
		if groups, ok := fieldArray(m, "security_groups"); ok {
			summary.SecurityGroupCount = intPtr(len(groups))
		} else {
			mf = append(mf, "security_groups")
		}
		summary.MissingFields = mf
		summary.FieldsStatus = fieldsStatusOf(mf)
		if len(mf) > 0 {
			itemMissing = true
		}
		counts.Total++
		counts.ByStatus[summary.Status]++
		if summary.NetworkRef != "" {
			counts.ByNetwork[summary.NetworkRef]++
		}
		dynamic.Ports = append(dynamic.Ports, summary)
		r.addObject(Object{Type: "openstack_port", ID: ref, Scope: ScopeDynamic, Status: summary.FieldsStatus, ObservedAt: r.observedAt, Dynamic: summary, MissingFields: mf})
		r.addRelation("openstack_owns", "openstack_cloud", "openstack_port", cloudRef, ref)
		if networkID, ok := fieldString(m, "network_id"); ok {
			if netRef, observed := networkRefs[networkID]; observed {
				r.addRelation("openstack_contains", "openstack_network", "openstack_port", netRef, ref)
			}
		}
	}
	dynamic.PortCounts = counts
	finalStatus := status
	finalDetail := detail
	if status == CapOK {
		if itemMissing {
			finalStatus = CapPartial
			finalDetail = "missing_fields"
		} else if skipped > 0 {
			finalStatus = CapPartial
			finalDetail = "missing_identity"
		}
	} else if (itemMissing || skipped > 0) && finalDetail == "" {
		finalDetail = "missing_fields"
	}
	r.record("network.ports", finalStatus, httpStatus, len(dynamic.Ports), finalDetail)
}

// --- load balancer collectors --------------------------------------------------

func (r *run) collectLoadBalancers(ctx context.Context, target *serviceTarget, reason, cloudRef string, dynamic *DynamicModel) {
	if target == nil {
		r.record("loadbalancer.loadbalancers", CapUnsupported, 0, 0, reason)
		return
	}
	items, status, httpStatus, detail := r.fetchAll(ctx, listURLBuilder(target.base, "v2.0", "/lbaas/loadbalancers", r.pageLimit), "loadbalancers", []string{"id"})
	if len(items) == 0 && status != CapOK {
		r.record("loadbalancer.loadbalancers", status, httpStatus, 0, detail)
		return
	}
	dynamic.LoadBalancers = make([]LoadBalancerSummary, 0, len(items))
	itemMissing := false
	skipped := 0
	for _, itemRaw := range items {
		m, ok := decodeObject(itemRaw)
		if !ok {
			skipped++
			continue
		}
		id, ok := fieldString(m, "id")
		if !ok {
			skipped++
			continue
		}
		ref := refFor("openstack_loadbalancer", id)
		summary := LoadBalancerSummary{Ref: ref, ProvisioningStatus: CapUnknown, OperatingStatus: CapUnknown}
		var mf []string
		provRaw, _ := fieldString(m, "provisioning_status")
		if norm := normalizeEnum(provRaw, lbProvisionStates); norm != "" {
			summary.ProvisioningStatus = norm
		} else {
			mf = append(mf, "provisioning_status")
		}
		operRaw, _ := fieldString(m, "operating_status")
		if norm := normalizeEnum(operRaw, lbOperateStates); norm != "" {
			summary.OperatingStatus = norm
		} else {
			mf = append(mf, "operating_status")
		}
		if v, ok := fieldBool(m, "admin_state_up"); ok {
			summary.AdminStateUp = boolPtr(v)
		} else {
			mf = append(mf, "admin_state_up")
		}
		if listeners, ok := fieldArray(m, "listeners"); ok {
			summary.ListenerCount = intPtr(len(listeners))
		} else {
			mf = append(mf, "listeners")
		}
		if pools, ok := fieldArray(m, "pools"); ok {
			summary.PoolCount = intPtr(len(pools))
		} else {
			mf = append(mf, "pools")
		}
		summary.MissingFields = mf
		summary.FieldsStatus = fieldsStatusOf(mf)
		if len(mf) > 0 {
			itemMissing = true
		}
		dynamic.LoadBalancers = append(dynamic.LoadBalancers, summary)
		r.addObject(Object{Type: "openstack_loadbalancer", ID: ref, Scope: ScopeDynamic, Status: summary.FieldsStatus, ObservedAt: r.observedAt, Dynamic: summary, MissingFields: mf})
		r.addRelation("openstack_owns", "openstack_cloud", "openstack_loadbalancer", cloudRef, ref)
	}
	finalStatus := status
	finalDetail := detail
	if status == CapOK {
		if itemMissing {
			finalStatus = CapPartial
			finalDetail = "missing_fields"
		} else if skipped > 0 {
			finalStatus = CapPartial
			finalDetail = "missing_identity"
		}
	} else if (itemMissing || skipped > 0) && finalDetail == "" {
		finalDetail = "missing_fields"
	}
	r.record("loadbalancer.loadbalancers", finalStatus, httpStatus, len(dynamic.LoadBalancers), finalDetail)
}

// --- masakari collectors -------------------------------------------------------

func (r *run) collectMasakariHosts(ctx context.Context, target *serviceTarget, reason, cloudRef string, dynamic *DynamicModel) map[string]string {
	haHosts := map[string]string{}
	if target == nil {
		r.record("masakari.hosts", CapUnsupported, 0, 0, reason)
		return haHosts
	}
	base := masakariURL(target.base, r.projectID, "hosts")
	items, status, httpStatus, detail := r.fetchAll(ctx, queryURLBuilder(base, r.pageLimit), "hosts", []string{"uuid", "id", "name"})
	if len(items) == 0 && status != CapOK {
		r.record("masakari.hosts", status, httpStatus, 0, detail)
		return haHosts
	}
	dynamic.HAHosts = make([]HAHostSummary, 0, len(items))
	itemMissing := false
	skipped := 0
	for _, itemRaw := range items {
		m, ok := decodeObject(itemRaw)
		if !ok {
			skipped++
			continue
		}
		uuid, hasUUID := fieldString(m, "uuid")
		name, hasName := fieldString(m, "name")
		identity := uuid
		if identity == "" {
			identity = name
		}
		if identity == "" {
			skipped++
			continue
		}
		ref := refFor("openstack_ha_host", identity)
		summary := HAHostSummary{Ref: ref, HostType: CapUnknown, Status: CapUnknown}
		var mf []string
		typeRaw, _ := fieldString(m, "type")
		if norm := normalizeEnum(typeRaw, haHostTypes); norm != "" {
			summary.HostType = norm
		} else {
			mf = append(mf, "type")
		}
		statusRaw, _ := fieldString(m, "status")
		if norm := normalizeEnum(statusRaw, haHostStates); norm != "" {
			summary.Status = norm
		} else {
			mf = append(mf, "status")
		}
		if v, ok := fieldBool(m, "on_maintenance"); ok {
			summary.OnMaintenance = boolPtr(v)
		} else {
			mf = append(mf, "on_maintenance")
		}
		if v, ok := fieldBool(m, "reserved"); ok {
			summary.Reserved = boolPtr(v)
		} else {
			mf = append(mf, "reserved")
		}
		if segment, ok := fieldString(m, "failover_segment_id"); ok {
			summary.SegmentRef = refFor("openstack_ha_segment", segment)
		} else {
			mf = append(mf, "failover_segment_id")
		}
		summary.MissingFields = mf
		summary.FieldsStatus = fieldsStatusOf(mf)
		if len(mf) > 0 {
			itemMissing = true
		}
		dynamic.HAHosts = append(dynamic.HAHosts, summary)
		r.addObject(Object{Type: "openstack_ha_host", ID: ref, Scope: ScopeDynamic, Status: summary.FieldsStatus, ObservedAt: r.observedAt, Dynamic: summary, MissingFields: mf})
		r.addRelation("openstack_owns", "openstack_cloud", "openstack_ha_host", cloudRef, ref)
		if hasUUID {
			haHosts[uuid] = ref
		}
		if hasName {
			haHosts[name] = ref
		}
	}
	finalStatus := status
	finalDetail := detail
	if status == CapOK {
		if itemMissing {
			finalStatus = CapPartial
			finalDetail = "missing_fields"
		} else if skipped > 0 {
			finalStatus = CapPartial
			finalDetail = "missing_identity"
		}
	} else if (itemMissing || skipped > 0) && finalDetail == "" {
		finalDetail = "missing_fields"
	}
	r.record("masakari.hosts", finalStatus, httpStatus, len(dynamic.HAHosts), finalDetail)
	return haHosts
}

func (r *run) collectMasakariAlerts(ctx context.Context, target *serviceTarget, reason, cloudRef string, haHosts map[string]string, dynamic *DynamicModel) {
	if target == nil {
		r.record("masakari.alerts", CapUnsupported, 0, 0, reason)
		return
	}
	base := masakariURL(target.base, r.projectID, "notifications")
	items, status, httpStatus, detail := r.fetchAll(ctx, queryURLBuilder(base, r.pageLimit), "notifications", []string{"id", "notification_id", "uuid"})
	if len(items) == 0 && status != CapOK {
		r.record("masakari.alerts", status, httpStatus, 0, detail)
		return
	}
	dynamic.HAAlerts = make([]HAAlertSummary, 0, len(items))
	itemMissing := false
	skipped := 0
	for _, itemRaw := range items {
		m, ok := decodeObject(itemRaw)
		if !ok {
			skipped++
			continue
		}
		identity := ""
		for _, key := range []string{"id", "notification_id", "uuid"} {
			if value, ok := fieldString(m, key); ok {
				identity = value
				break
			}
		}
		if identity == "" {
			skipped++
			continue
		}
		ref := refFor("openstack_ha_alert", identity)
		summary := HAAlertSummary{Ref: ref, AlertType: CapUnknown, State: CapUnknown}
		var mf []string
		typeRaw, _ := fieldString(m, "type")
		if norm := normalizeEnum(typeRaw, haAlertTypes); norm != "" {
			summary.AlertType = norm
		} else {
			mf = append(mf, "type")
		}
		statusRaw, _ := fieldString(m, "status")
		if statusRaw == "" {
			statusRaw, _ = fieldString(m, "state")
		}
		if norm := normalizeEnum(statusRaw, haAlertStates); norm != "" {
			summary.State = norm
		} else {
			mf = append(mf, "status")
		}
		hostRaw, _ := fieldString(m, "host")
		if hostRaw == "" {
			hostRaw, _ = fieldString(m, "hostname")
		}
		if hostRaw == "" {
			hostRaw, _ = fieldString(m, "host_id")
		}
		if hostRaw != "" {
			if observed, ok := haHosts[hostRaw]; ok {
				summary.HostRef = observed
			} else {
				summary.HostRef = refFor("openstack_ha_host", hostRaw)
			}
		}
		clusterRaw, _ := fieldString(m, "cluster")
		if clusterRaw == "" {
			clusterRaw, _ = fieldString(m, "cluster_id")
		}
		if clusterRaw != "" {
			summary.ClusterRef = refFor("openstack_ha_cluster", clusterRaw)
		}
		if progress, ok := fieldInt(m, "progress"); ok {
			summary.Progress = intPtr(progress)
		}
		if occurred, ok := fieldString(m, "created_at"); ok && isSafeToken(occurred) {
			summary.OccurredAt = occurred
		} else if occurred, ok := fieldString(m, "updated_at"); ok && isSafeToken(occurred) {
			summary.OccurredAt = occurred
		}
		summary.MissingFields = mf
		summary.FieldsStatus = fieldsStatusOf(mf)
		if len(mf) > 0 {
			itemMissing = true
		}
		dynamic.HAAlerts = append(dynamic.HAAlerts, summary)
		r.addObject(Object{Type: "openstack_ha_alert", ID: ref, Scope: ScopeDynamic, Status: summary.FieldsStatus, ObservedAt: r.observedAt, Dynamic: summary, MissingFields: mf})
		r.addRelation("openstack_owns", "openstack_cloud", "openstack_ha_alert", cloudRef, ref)
		if hostRaw != "" {
			if hostRef, observed := haHosts[hostRaw]; observed {
				r.addRelation("openstack_raises", "openstack_ha_host", "openstack_ha_alert", hostRef, ref)
			}
		}
	}
	finalStatus := status
	finalDetail := detail
	if status == CapOK {
		if itemMissing {
			finalStatus = CapPartial
			finalDetail = "missing_fields"
		} else if skipped > 0 {
			finalStatus = CapPartial
			finalDetail = "missing_identity"
		}
	} else if (itemMissing || skipped > 0) && finalDetail == "" {
		finalDetail = "missing_fields"
	}
	r.record("masakari.alerts", finalStatus, httpStatus, len(dynamic.HAAlerts), finalDetail)
}
