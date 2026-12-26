package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Wire shapes (only the fields needed for normalization are decoded). Unknown
// response fields, including Actions and @Redfish.ActionInfo, are ignored.

type redfishLink struct {
	ODataID string `json:"@odata.id"`
}

type redfishStatusJSON struct {
	State  string `json:"State"`
	Health string `json:"Health"`
}

type redfishCollection struct {
	Members  []redfishLink `json:"Members"`
	NextLink string        `json:"Members@odata.nextLink"`
}

type redfishServiceRoot struct {
	RedfishVersion string      `json:"RedfishVersion"`
	Managers       redfishLink `json:"Managers"`
	Systems        redfishLink `json:"Systems"`
	Chassis        redfishLink `json:"Chassis"`
	UpdateService  redfishLink `json:"UpdateService"`
}

type redfishManagerLinks struct {
	ManagerForServers []redfishLink `json:"ManagerForServers"`
	ManagerForChassis []redfishLink `json:"ManagerForChassis"`
}

type redfishManagerDetail struct {
	ID              string              `json:"Id"`
	Name            string              `json:"Name"`
	Manufacturer    string              `json:"Manufacturer"`
	Model           string              `json:"Model"`
	FirmwareVersion string              `json:"FirmwareVersion"`
	ManagerType     string              `json:"ManagerType"`
	Status          redfishStatusJSON   `json:"Status"`
	LogServices     redfishLink         `json:"LogServices"`
	Links           redfishManagerLinks `json:"Links"`
}

type redfishProcessorSummaryJSON struct {
	Count        *int64             `json:"Count"`
	Model        string             `json:"Model"`
	TotalCores   *int64             `json:"TotalCores"`
	TotalThreads *int64             `json:"TotalThreads"`
	Status       *redfishStatusJSON `json:"Status"`
}

type redfishMemorySummaryJSON struct {
	TotalSystemMemoryGiB *float64           `json:"TotalSystemMemoryGiB"`
	Status               *redfishStatusJSON `json:"Status"`
}

type redfishSystemLinks struct {
	ManagedBy []redfishLink `json:"ManagedBy"`
}

type redfishSystemDetail struct {
	ID                 string                      `json:"Id"`
	Name               string                      `json:"Name"`
	Manufacturer       string                      `json:"Manufacturer"`
	Model              string                      `json:"Model"`
	BiosVersion        string                      `json:"BiosVersion"`
	PowerState         string                      `json:"PowerState"`
	Status             redfishStatusJSON           `json:"Status"`
	ProcessorSummary   redfishProcessorSummaryJSON `json:"ProcessorSummary"`
	MemorySummary      redfishMemorySummaryJSON    `json:"MemorySummary"`
	Processors         redfishLink                 `json:"Processors"`
	Memory             redfishLink                 `json:"Memory"`
	Storage            redfishLink                 `json:"Storage"`
	EthernetInterfaces redfishLink                 `json:"EthernetInterfaces"`
	PCIeDevices        json.RawMessage             `json:"PCIeDevices"`
	LogServices        redfishLink                 `json:"LogServices"`
	Links              redfishSystemLinks          `json:"Links"`
}

type redfishChassisLinks struct {
	ComputerSystems []redfishLink `json:"ComputerSystems"`
	ManagedBy       []redfishLink `json:"ManagedBy"`
	Contains        []redfishLink `json:"Contains"`
}

type redfishChassisDetail struct {
	ID              string              `json:"Id"`
	Name            string              `json:"Name"`
	ChassisType     string              `json:"ChassisType"`
	Manufacturer    string              `json:"Manufacturer"`
	Model           string              `json:"Model"`
	PowerState      string              `json:"PowerState"`
	Status          redfishStatusJSON   `json:"Status"`
	Power           redfishLink         `json:"Power"`
	Thermal         redfishLink         `json:"Thermal"`
	Sensors         redfishLink         `json:"Sensors"`
	NetworkAdapters redfishLink         `json:"NetworkAdapters"`
	PCIeDevices     json.RawMessage     `json:"PCIeDevices"`
	LogServices     redfishLink         `json:"LogServices"`
	Links           redfishChassisLinks `json:"Links"`
}

type redfishProcessorDetail struct {
	ID           string            `json:"Id"`
	Socket       string            `json:"Socket"`
	Model        string            `json:"Model"`
	Manufacturer string            `json:"Manufacturer"`
	TotalCores   *int64            `json:"TotalCores"`
	TotalThreads *int64            `json:"TotalThreads"`
	MaxSpeedMHz  *int64            `json:"MaxSpeedMHz"`
	Status       redfishStatusJSON `json:"Status"`
}

type redfishMemoryDetail struct {
	ID                string            `json:"Id"`
	Manufacturer      string            `json:"Manufacturer"`
	MemoryDeviceType  string            `json:"MemoryDeviceType"`
	CapacityMiB       *int64            `json:"CapacityMiB"`
	OperatingSpeedMhz *int64            `json:"OperatingSpeedMhz"`
	RankCount         *int64            `json:"RankCount"`
	Status            redfishStatusJSON `json:"Status"`
}

type redfishStorageControllerDetail struct {
	MemberID        string            `json:"MemberId"`
	Name            string            `json:"Name"`
	Manufacturer    string            `json:"Manufacturer"`
	Model           string            `json:"Model"`
	FirmwareVersion string            `json:"FirmwareVersion"`
	Status          redfishStatusJSON `json:"Status"`
}

type redfishStorageDetail struct {
	ID                 string                           `json:"Id"`
	Name               string                           `json:"Name"`
	Status             redfishStatusJSON                `json:"Status"`
	StorageControllers []redfishStorageControllerDetail `json:"StorageControllers"`
	Drives             []redfishLink                    `json:"Drives"`
}

type redfishDriveDetail struct {
	ID            string            `json:"Id"`
	Name          string            `json:"Name"`
	Manufacturer  string            `json:"Manufacturer"`
	Model         string            `json:"Model"`
	MediaType     string            `json:"MediaType"`
	Protocol      string            `json:"Protocol"`
	CapacityBytes *int64            `json:"CapacityBytes"`
	Status        redfishStatusJSON `json:"Status"`
}

type redfishEthernetInterfaceDetail struct {
	ID         string            `json:"Id"`
	Name       string            `json:"Name"`
	LinkStatus string            `json:"LinkStatus"`
	SpeedMbps  *int64            `json:"SpeedMbps"`
	Status     redfishStatusJSON `json:"Status"`
}

type redfishNetworkAdapterDetail struct {
	ID           string            `json:"Id"`
	Name         string            `json:"Name"`
	Manufacturer string            `json:"Manufacturer"`
	Model        string            `json:"Model"`
	Status       redfishStatusJSON `json:"Status"`
}

type redfishPCIeInterfaceDetail struct {
	MaxPCIeType string `json:"MaxPCIeType"`
	MaxLanes    *int64 `json:"MaxLanes"`
}

type redfishPCIeDeviceDetail struct {
	ID            string                      `json:"Id"`
	Name          string                      `json:"Name"`
	Manufacturer  string                      `json:"Manufacturer"`
	Model         string                      `json:"Model"`
	DeviceType    string                      `json:"DeviceType"`
	PCIeInterface *redfishPCIeInterfaceDetail `json:"PCIeInterface"`
	Status        redfishStatusJSON           `json:"Status"`
}

type redfishSensorDetail struct {
	ID           string            `json:"Id"`
	Name         string            `json:"Name"`
	ReadingType  string            `json:"ReadingType"`
	ReadingUnits string            `json:"ReadingUnits"`
	Reading      *float64          `json:"Reading"`
	Status       redfishStatusJSON `json:"Status"`
}

type redfishPowerLimitJSON struct {
	LimitInWatts *float64 `json:"LimitInWatts"`
}

type redfishPowerControlJSON struct {
	MemberID           string                 `json:"MemberId"`
	Name               string                 `json:"Name"`
	PowerConsumedWatts *float64               `json:"PowerConsumedWatts"`
	PowerCapacityWatts *float64               `json:"PowerCapacityWatts"`
	PowerLimit         *redfishPowerLimitJSON `json:"PowerLimit"`
	Status             redfishStatusJSON      `json:"Status"`
}

type redfishPowerSupplyJSON struct {
	MemberID             string            `json:"MemberId"`
	Name                 string            `json:"Name"`
	Manufacturer         string            `json:"Manufacturer"`
	Model                string            `json:"Model"`
	FirmwareVersion      string            `json:"FirmwareVersion"`
	PowerSupplyType      string            `json:"PowerSupplyType"`
	CapacityWatts        *float64          `json:"CapacityWatts"`
	LastPowerOutputWatts *float64          `json:"LastPowerOutputWatts"`
	Status               redfishStatusJSON `json:"Status"`
}

type redfishPowerDetail struct {
	ID            string                    `json:"Id"`
	Name          string                    `json:"Name"`
	PowerControl  []redfishPowerControlJSON `json:"PowerControl"`
	PowerSupplies []redfishPowerSupplyJSON  `json:"PowerSupplies"`
}

type redfishTemperatureJSON struct {
	MemberID       string            `json:"MemberId"`
	Name           string            `json:"Name"`
	ReadingCelsius *float64          `json:"ReadingCelsius"`
	Status         redfishStatusJSON `json:"Status"`
}

type redfishFanJSON struct {
	MemberID     string            `json:"MemberId"`
	Name         string            `json:"Name"`
	Reading      *float64          `json:"Reading"`
	ReadingUnits string            `json:"ReadingUnits"`
	Status       redfishStatusJSON `json:"Status"`
}

type redfishThermalDetail struct {
	ID           string                   `json:"Id"`
	Name         string                   `json:"Name"`
	Temperatures []redfishTemperatureJSON `json:"Temperatures"`
	Fans         []redfishFanJSON         `json:"Fans"`
}

type redfishUpdateServiceDetail struct {
	ID                string      `json:"Id"`
	Name              string      `json:"Name"`
	FirmwareInventory redfishLink `json:"FirmwareInventory"`
}

type redfishFirmwareDetail struct {
	ID          string            `json:"Id"`
	Name        string            `json:"Name"`
	Version     string            `json:"Version"`
	Updateable  *bool             `json:"Updateable"`
	Status      redfishStatusJSON `json:"Status"`
	RelatedItem json.RawMessage   `json:"RelatedItem"`
	Links       json.RawMessage   `json:"Links"`
	Managers    json.RawMessage   `json:"Managers"`
}

type pendingRelation struct {
	sourcePath string
	targetPath string
	kind       string
	basis      string
}

type redfishCollector struct {
	client       *RedfishClient
	inv          *RedfishInventory
	now          string
	byPath       map[string]string
	seenObjects  map[string]bool
	relationSeen map[string]bool
	memberLinks  map[string]bool
	pending      []pendingRelation
	managerPaths []string
	firstErr     *RedfishError
	evidenceSeq  int
}

func (c *RedfishClient) targetURL() string { return c.origin + c.rootPath }

func collectRedfish(ctx context.Context, client *RedfishClient, now time.Time) (*RedfishInventory, *RedfishError) {
	collector := &redfishCollector{
		client:       client,
		inv:          newRedfishInventory(client.targetURL(), now),
		now:          now.UTC().Format(time.RFC3339),
		byPath:       map[string]string{},
		seenObjects:  map[string]bool{},
		relationSeen: map[string]bool{},
		memberLinks:  map[string]bool{},
	}
	if client.limits.TotalTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, client.limits.TotalTimeout)
		defer cancel()
	}
	var root redfishServiceRoot
	if _, ok := collector.getJSON(ctx, client.rootPath, &root); !ok {
		collector.inv.Status = RedfishStatusFailed
		return collector.inv, collector.firstErrOr(RedfishCodeTransport, "redfish service root could not be read")
	}
	collector.inv.RedfishVersion = unknownString(root.RedfishVersion)
	collector.collectManagers(ctx, root)
	collector.collectSystems(ctx, root)
	collector.collectChassis(ctx, root)
	collector.collectFirmware(ctx, root)
	collector.resolvePending()
	collector.finalizeStatus()
	if err := ctx.Err(); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return collector.inv, newRedfishError(RedfishCodeTimeout, client.serviceRoot, 0, "redfish collection timed out", context.DeadlineExceeded)
		}
		if errors.Is(err, context.Canceled) {
			return collector.inv, newRedfishError(RedfishCodeCanceled, client.serviceRoot, 0, "redfish collection was canceled", context.Canceled)
		}
	}
	if len(collector.inv.Objects) == 0 {
		collector.inv.Status = RedfishStatusFailed
		return collector.inv, collector.firstErrOr(RedfishCodeNotSupported, "no Redfish inventory objects were observed")
	}
	return collector.inv, nil
}

func (c *redfishCollector) firstErrOr(code, message string) *RedfishError {
	if c.firstErr != nil {
		return c.firstErr
	}
	return newRedfishError(code, c.client.serviceRoot, 0, message, nil)
}

func (c *redfishCollector) getJSON(ctx context.Context, link string, dst any) (string, bool) {
	path, body, rerr := c.client.get(ctx, link)
	if rerr != nil {
		c.recordFailed(rerr)
		return path, false
	}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		parseErr := newRedfishError(RedfishCodeParse, path, 0, "redfish response was not a JSON object", nil)
		c.recordFailed(parseErr)
		return path, false
	}
	if err := json.Unmarshal(trimmed, dst); err != nil {
		parseErr := newRedfishError(RedfishCodeParse, path, 0, "redfish response was malformed JSON for the expected resource", nil)
		c.recordFailed(parseErr)
		return path, false
	}
	c.recordObserved(path)
	return path, true
}

func (c *redfishCollector) recordObserved(resource string) {
	c.addEvidence(resource, "observed", "", 0)
}

func (c *redfishCollector) recordFailed(err *RedfishError) {
	if err == nil {
		return
	}
	if c.firstErr == nil {
		c.firstErr = err
	}
	c.inv.Issues = append(c.inv.Issues, RedfishIssue{Code: err.Code, Resource: err.Resource, HTTPStatus: err.Status, Message: err.Message})
	resource := err.Resource
	if resource == "" {
		resource = "<rejected>"
	}
	c.addEvidence(resource, "failed", err.Code, err.Status)
}

func (c *redfishCollector) addIssue(err *RedfishError) {
	if err == nil {
		return
	}
	if c.firstErr == nil {
		c.firstErr = err
	}
	c.inv.Issues = append(c.inv.Issues, RedfishIssue{Code: err.Code, Resource: err.Resource, HTTPStatus: err.Status, Message: err.Message})
}

func (c *redfishCollector) addEvidence(resource, outcome, code string, status int) {
	c.evidenceSeq++
	c.inv.Evidence = append(c.inv.Evidence, RedfishEvidence{
		ID:                fmt.Sprintf("redfish-evidence-%03d", c.evidenceSeq),
		Target:            c.inv.Target,
		Resource:          resource,
		Outcome:           outcome,
		Code:              code,
		HTTPStatus:        status,
		ObservedAt:        c.now,
		RawResponseStored: false,
	})
}

// collectMembers follows bounded Members pages and returns member links after
// validating their origin and read-only path. It never inspects Actions.
func (c *redfishCollector) collectMembers(ctx context.Context, collectionLink string) []string {
	collectionLink = strings.TrimSpace(collectionLink)
	members := make([]string, 0)
	if collectionLink == "" {
		return members
	}
	seenMembers := map[string]bool{}
	seenPages := map[string]bool{}
	pages := 0
	current := collectionLink
	for current != "" {
		resolved, rerr := c.client.resolveLink(current)
		if rerr != nil {
			c.addIssue(rerr)
			return members
		}
		pageKey := resolved.requestURL
		if seenPages[pageKey] {
			c.addIssue(newRedfishError(RedfishCodeLimitExceeded, resolved.resourcePath, 0, "redfish pagination loop detected", nil))
			return members
		}
		seenPages[pageKey] = true
		if pages >= c.client.limits.MaxPages {
			c.addIssue(newRedfishError(RedfishCodeLimitExceeded, resolved.resourcePath, 0, "redfish pagination page limit exceeded", nil))
			return members
		}
		pages++
		var page redfishCollection
		if _, ok := c.getJSON(ctx, current, &page); !ok {
			return members
		}
		for _, member := range page.Members {
			raw := strings.TrimSpace(member.ODataID)
			if raw == "" {
				c.addIssue(newRedfishError(RedfishCodeLinkNotAllowed, "", 0, "redfish collection member is missing @odata.id", nil))
				continue
			}
			memberResolved, memberErr := c.client.resolveLink(raw)
			if memberErr != nil {
				c.addIssue(memberErr)
				continue
			}
			if seenMembers[memberResolved.resourcePath] {
				continue
			}
			if len(members) >= c.client.limits.MaxMembers {
				c.addIssue(newRedfishError(RedfishCodeLimitExceeded, resolved.resourcePath, 0, "redfish collection member limit exceeded", nil))
				return members
			}
			seenMembers[memberResolved.resourcePath] = true
			members = append(members, raw)
		}
		next := strings.TrimSpace(page.NextLink)
		if next == "" {
			break
		}
		current = next
	}
	return members
}

func (c *redfishCollector) collectManagers(ctx context.Context, root redfishServiceRoot) {
	link := strings.TrimSpace(root.Managers.ODataID)
	if link == "" {
		c.addIssue(newRedfishError(RedfishCodeNotSupported, c.client.serviceRoot, 0, "service root did not expose Managers", nil))
		return
	}
	before := len(c.inv.Issues)
	members := c.collectMembers(ctx, link)
	if len(members) == 0 && len(c.inv.Issues) == before {
		c.addIssue(newRedfishError(RedfishCodeNotSupported, c.client.serviceRoot+"/Managers", 0, "Managers collection has no members", nil))
	}
	for _, member := range members {
		var detail redfishManagerDetail
		path, ok := c.getJSON(ctx, member, &detail)
		if !ok {
			continue
		}
		c.normalizeManager(path, detail)
	}
}

func (c *redfishCollector) collectSystems(ctx context.Context, root redfishServiceRoot) {
	link := strings.TrimSpace(root.Systems.ODataID)
	if link == "" {
		c.addIssue(newRedfishError(RedfishCodeNotSupported, c.client.serviceRoot, 0, "service root did not expose Systems", nil))
		return
	}
	before := len(c.inv.Issues)
	members := c.collectMembers(ctx, link)
	if len(members) == 0 && len(c.inv.Issues) == before {
		c.addIssue(newRedfishError(RedfishCodeNotSupported, c.client.serviceRoot+"/Systems", 0, "Systems collection has no members", nil))
	}
	for _, member := range members {
		var detail redfishSystemDetail
		path, ok := c.getJSON(ctx, member, &detail)
		if !ok {
			continue
		}
		c.normalizeSystem(path, detail)
		c.collectSystemSubresources(ctx, path, detail)
	}
}

func (c *redfishCollector) collectChassis(ctx context.Context, root redfishServiceRoot) {
	link := strings.TrimSpace(root.Chassis.ODataID)
	if link == "" {
		c.addIssue(newRedfishError(RedfishCodeNotSupported, c.client.serviceRoot, 0, "service root did not expose Chassis", nil))
		return
	}
	before := len(c.inv.Issues)
	members := c.collectMembers(ctx, link)
	if len(members) == 0 && len(c.inv.Issues) == before {
		c.addIssue(newRedfishError(RedfishCodeNotSupported, c.client.serviceRoot+"/Chassis", 0, "Chassis collection has no members", nil))
	}
	for _, member := range members {
		var detail redfishChassisDetail
		path, ok := c.getJSON(ctx, member, &detail)
		if !ok {
			continue
		}
		c.normalizeChassis(path, detail)
		c.collectChassisSubresources(ctx, path, detail)
	}
}

func (c *redfishCollector) collectFirmware(ctx context.Context, root redfishServiceRoot) {
	link := strings.TrimSpace(root.UpdateService.ODataID)
	if link == "" {
		c.addIssue(newRedfishError(RedfishCodeNotSupported, c.client.serviceRoot, 0, "service root did not expose UpdateService", nil))
		return
	}
	var update redfishUpdateServiceDetail
	updatePath, ok := c.getJSON(ctx, link, &update)
	if !ok {
		return
	}
	firmwareLink := strings.TrimSpace(update.FirmwareInventory.ODataID)
	if firmwareLink == "" {
		c.addIssue(newRedfishError(RedfishCodeNotSupported, updatePath, 0, "UpdateService did not expose FirmwareInventory", nil))
		return
	}
	before := len(c.inv.Issues)
	members := c.collectMembers(ctx, firmwareLink)
	if len(members) == 0 && len(c.inv.Issues) == before {
		c.addIssue(newRedfishError(RedfishCodeNotSupported, updatePath, 0, "FirmwareInventory has no members", nil))
	}
	for _, member := range members {
		var detail redfishFirmwareDetail
		path, ok := c.getJSON(ctx, member, &detail)
		if !ok {
			continue
		}
		c.normalizeFirmware(path, detail)
	}
}

func parseRedfishLinkList(raw json.RawMessage) ([]redfishLink, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return nil, nil
	}
	switch trimmed[0] {
	case '[':
		var links []redfishLink
		if err := json.Unmarshal(trimmed, &links); err != nil {
			return nil, err
		}
		return links, nil
	case '{':
		var link redfishLink
		if err := json.Unmarshal(trimmed, &link); err != nil {
			return nil, err
		}
		if strings.TrimSpace(link.ODataID) == "" {
			return nil, errors.New("link object has no @odata.id")
		}
		return []redfishLink{link}, nil
	default:
		return nil, errors.New("link value is neither an object nor an array")
	}
}

type redfishFirmwareReference struct {
	link  string
	field string
}

// redfishFirmwareReferences extracts only explicit link values from ownership
// metadata fields (RelatedItem, Links, Managers). It never infers ownership
// from collection membership, names, ordering or manager count.
func redfishFirmwareReferences(field string, raw json.RawMessage) []redfishFirmwareReference {
	trimmed := bytes.TrimSpace(raw)
	references := make([]redfishFirmwareReference, 0)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return references
	}
	var value any
	if err := json.Unmarshal(trimmed, &value); err != nil {
		return references
	}
	add := func(candidate string) {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			return
		}
		if strings.HasPrefix(candidate, "/") || strings.Contains(candidate, "://") {
			references = append(references, redfishFirmwareReference{link: candidate, field: field})
		}
	}
	var walk func(any)
	walk = func(node any) {
		switch typed := node.(type) {
		case map[string]any:
			keys := make([]string, 0, len(typed))
			for key := range typed {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			for _, key := range keys {
				child := typed[key]
				if key == "@odata.id" {
					if candidate, ok := child.(string); ok {
						add(candidate)
					}
					continue
				}
				walk(child)
			}
		case []any:
			for _, child := range typed {
				walk(child)
			}
		case string:
			add(typed)
		}
	}
	walk(value)
	return references
}

func (c *redfishCollector) allowedLinks(links []redfishLink) []string {
	out := make([]string, 0, len(links))
	for _, link := range links {
		raw := strings.TrimSpace(link.ODataID)
		if raw == "" {
			continue
		}
		resolved, rerr := c.client.resolveLink(raw)
		if rerr != nil {
			c.addIssue(rerr)
			continue
		}
		out = append(out, resolved.resourcePath)
	}
	return out
}

func (c *redfishCollector) allowedLink(link redfishLink) string {
	links := c.allowedLinks([]redfishLink{link})
	if len(links) == 0 {
		return ""
	}
	return links[0]
}

func (c *redfishCollector) addPending(sourcePath, targetPath, kind, basis string) {
	if sourcePath == "" || targetPath == "" || sourcePath == targetPath {
		return
	}
	c.pending = append(c.pending, pendingRelation{sourcePath: sourcePath, targetPath: targetPath, kind: kind, basis: basis})
}

func (c *redfishCollector) addRelation(sourceID, targetID, kind, basis string) {
	if sourceID == "" || targetID == "" || sourceID == targetID {
		return
	}
	key := sourceID + "|" + targetID + "|" + kind
	if c.relationSeen[key] {
		return
	}
	c.relationSeen[key] = true
	c.inv.Relations = append(c.inv.Relations, RedfishRelation{Source: sourceID, Target: targetID, Kind: kind, Basis: basis})
}

func (c *redfishCollector) resolvePending() {
	for _, pending := range c.pending {
		sourceID := c.byPath[pending.sourcePath]
		targetID := c.byPath[pending.targetPath]
		if sourceID == "" || targetID == "" {
			continue
		}
		c.addRelation(sourceID, targetID, pending.kind, pending.basis)
	}
}

func (c *redfishCollector) addObject(kind, source, name string, missing []string, semantics map[string]string, attributes any) string {
	id := kind + ":" + source
	if c.seenObjects[id] {
		return id
	}
	c.seenObjects[id] = true
	status := RedfishStatusComplete
	if len(missing) > 0 {
		status = RedfishStatusPartial
	}
	object := RedfishObject{
		ID:             id,
		Type:           kind,
		Name:           unknownString(name),
		Source:         source,
		Observation:    observationFromSemantics(semantics),
		Status:         status,
		MissingFields:  missing,
		FieldSemantics: semantics,
		Attributes:     attributes,
	}
	c.inv.Objects = append(c.inv.Objects, object)
	if source != "" {
		if _, exists := c.byPath[source]; !exists {
			c.byPath[source] = id
		}
	}
	return id
}

func (c *redfishCollector) finalizeStatus() {
	if len(c.inv.Objects) == 0 {
		c.inv.Status = RedfishStatusFailed
		return
	}
	status := RedfishStatusComplete
	if c.inv.RedfishVersion == "unknown" || len(c.inv.Issues) > 0 {
		status = RedfishStatusPartial
	}
	for _, object := range c.inv.Objects {
		if object.Status != RedfishStatusComplete {
			status = RedfishStatusPartial
			break
		}
	}
	c.inv.Status = status
}

func observationFromSemantics(semantics map[string]string) string {
	hasStatic, hasRuntime := false, false
	for _, value := range semantics {
		switch value {
		case "static":
			hasStatic = true
		case "runtime":
			hasRuntime = true
		default:
			hasStatic = true
			hasRuntime = true
		}
	}
	switch {
	case hasStatic && hasRuntime:
		return "mixed"
	case hasRuntime:
		return "runtime"
	default:
		return "static"
	}
}

func unknownString(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "unknown"
	}
	return trimmed
}

func observeString(value string, field string, missing *[]string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		*missing = append(*missing, field)
		return "unknown"
	}
	return trimmed
}

func observeInt(value *int64, field string, missing *[]string) KnownInt {
	if value == nil {
		*missing = append(*missing, field)
		return KnownInt{}
	}
	return KnownInt{Value: *value, Known: true}
}

func observeFloat(value *float64, field string, missing *[]string) KnownFloat {
	if value == nil {
		*missing = append(*missing, field)
		return KnownFloat{}
	}
	return KnownFloat{Value: *value, Known: true}
}

func observeBool(value *bool, field string, missing *[]string) KnownBool {
	if value == nil {
		*missing = append(*missing, field)
		return KnownBool{}
	}
	return KnownBool{Value: *value, Known: true}
}

func observeStatus(status redfishStatusJSON, prefix string, missing *[]string) RedfishStatus {
	state := strings.TrimSpace(status.State)
	health := strings.TrimSpace(status.Health)
	if state == "" {
		*missing = append(*missing, prefix+"state")
		state = "unknown"
	}
	if health == "" {
		*missing = append(*missing, prefix+"health")
		health = "unknown"
	}
	return RedfishStatus{State: state, Health: health}
}
