package backend

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

// CapabilityRedfishInventory is the native read-only Redfish inventory capability.
const CapabilityRedfishInventory = "server.bmc.redfish.inventory"

// FunctionRedfishCollect is the callable function implemented by the Redfish capability.
const FunctionRedfishCollect = "server.bmc.redfish.collect"

// Redfish issue / error classification codes. They are deliberately coarse and
// stable so callers can tell authentication, permission, protocol, TLS and
// parsing failures apart without ever receiving response bodies or credentials.
const (
	RedfishCodeInvalidInput     = "invalid_input"
	RedfishCodeCredentialError  = "credential_error"
	RedfishCodeUnauthorized     = "unauthorized"
	RedfishCodeForbidden        = "forbidden"
	RedfishCodeNotFound         = "not_found"
	RedfishCodeClientError      = "client_error"
	RedfishCodeServerError      = "server_error"
	RedfishCodeTLS              = "tls_error"
	RedfishCodeTimeout          = "timeout"
	RedfishCodeCanceled         = "canceled"
	RedfishCodeParse            = "parse_error"
	RedfishCodeNotSupported     = "not_supported"
	RedfishCodeLinkNotAllowed   = "link_not_allowed"
	RedfishCodeOriginNotAllowed = "origin_not_allowed"
	RedfishCodePathNotAllowed   = "path_not_allowed"
	RedfishCodeRedirectBlocked  = "redirect_blocked"
	RedfishCodeResponseTooLarge = "response_too_large"
	RedfishCodeLimitExceeded    = "limit_exceeded"
	RedfishCodeTransport        = "transport_error"
)

// Inventory completeness status values.
const (
	RedfishStatusComplete = "complete"
	RedfishStatusPartial  = "partial"
	RedfishStatusFailed   = "failed"
)

// KnownInt is an integer observed in a Redfish response. A missing or null
// value is serialized as the explicit string "unknown" and is never zero-filled.
type KnownInt struct {
	Value int64
	Known bool
}

func (k KnownInt) MarshalJSON() ([]byte, error) {
	if !k.Known {
		return []byte("\"unknown\""), nil
	}
	return []byte(strconv.FormatInt(k.Value, 10)), nil
}

func (k *KnownInt) UnmarshalJSON(raw []byte) error {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "null" || trimmed == "\"unknown\"" {
		*k = KnownInt{}
		return nil
	}
	var value int64
	if err := json.Unmarshal(raw, &value); err != nil {
		return errors.New("expected integer or unknown")
	}
	*k = KnownInt{Value: value, Known: true}
	return nil
}

// KnownFloat is a decimal observation with the same explicit unknown semantics as KnownInt.
type KnownFloat struct {
	Value float64
	Known bool
}

func (k KnownFloat) MarshalJSON() ([]byte, error) {
	if !k.Known {
		return []byte("\"unknown\""), nil
	}
	return []byte(strconv.FormatFloat(k.Value, 'f', -1, 64)), nil
}

func (k *KnownFloat) UnmarshalJSON(raw []byte) error {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "null" || trimmed == "\"unknown\"" {
		*k = KnownFloat{}
		return nil
	}
	var value float64
	if err := json.Unmarshal(raw, &value); err != nil {
		return errors.New("expected number or unknown")
	}
	*k = KnownFloat{Value: value, Known: true}
	return nil
}

// KnownBool is a boolean observation with the same explicit unknown semantics.
type KnownBool struct {
	Value bool
	Known bool
}

func (k KnownBool) MarshalJSON() ([]byte, error) {
	if !k.Known {
		return []byte("\"unknown\""), nil
	}
	if k.Value {
		return []byte("true"), nil
	}
	return []byte("false"), nil
}

func (k *KnownBool) UnmarshalJSON(raw []byte) error {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "null" || trimmed == "\"unknown\"" {
		*k = KnownBool{}
		return nil
	}
	var value bool
	if err := json.Unmarshal(raw, &value); err != nil {
		return errors.New("expected boolean or unknown")
	}
	*k = KnownBool{Value: value, Known: true}
	return nil
}

// RedfishStatus is the hardware status block normalized from Redfish Status.
type RedfishStatus struct {
	State  string `json:"state"`
	Health string `json:"health"`
}

// RedfishError is a classified, sanitized Redfish error. Error() never includes
// request headers, credential material, response bodies or raw transport errors.
type RedfishError struct {
	Code     string `json:"code"`
	Resource string `json:"resource,omitempty"`
	Status   int    `json:"http_status,omitempty"`
	Message  string `json:"message"`
	cause    error
}

func (e *RedfishError) Error() string {
	if e == nil {
		return "redfish: <nil>"
	}
	message := "redfish: code=" + e.Code
	if e.Status != 0 {
		message += " http_status=" + strconv.Itoa(e.Status)
	}
	if e.Resource != "" {
		message += " resource=" + e.Resource
	}
	if e.Message != "" {
		message += ": " + e.Message
	}
	return message
}

func (e *RedfishError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

func newRedfishError(code, resource string, status int, message string, cause error) *RedfishError {
	return &RedfishError{Code: code, Resource: resource, Status: status, Message: message, cause: cause}
}

// RedfishIssue is the sanitized representation of a failed sub-observation.
type RedfishIssue struct {
	Code       string `json:"code"`
	Resource   string `json:"resource,omitempty"`
	HTTPStatus int    `json:"http_status,omitempty"`
	Message    string `json:"message"`
}

// RedfishInventory is the normalized, bounded output of one Redfish collection.
type RedfishInventory struct {
	SchemaVersion  string            `json:"schema_version"`
	Target         string            `json:"target"`
	Status         string            `json:"status"`
	RedfishVersion string            `json:"redfish_version"`
	ObservedAt     string            `json:"observed_at"`
	Objects        []RedfishObject   `json:"objects"`
	Relations      []RedfishRelation `json:"relations"`
	Evidence       []RedfishEvidence `json:"evidence"`
	Issues         []RedfishIssue    `json:"issues"`
}

// RedfishObject is one normalized model object. FieldSemantics labels each
// top-level attribute as static, runtime or mixed observation semantics.
type RedfishObject struct {
	ID             string            `json:"id"`
	Type           string            `json:"type"`
	Name           string            `json:"name"`
	Source         string            `json:"source"`
	Observation    string            `json:"observation"`
	Status         string            `json:"status"`
	MissingFields  []string          `json:"missing_fields,omitempty"`
	FieldSemantics map[string]string `json:"field_semantics"`
	Attributes     any               `json:"attributes"`
}

// RedfishRelation is an observation-supported edge between two normalized objects.
type RedfishRelation struct {
	Source string `json:"source"`
	Target string `json:"target"`
	Kind   string `json:"kind"`
	Basis  string `json:"basis"`
}

// RedfishEvidence records that a whitelisted resource was observed. Raw
// response bodies, headers and credentials are never stored in evidence.
type RedfishEvidence struct {
	ID                string `json:"id"`
	Target            string `json:"target"`
	Resource          string `json:"resource"`
	Outcome           string `json:"outcome"`
	Code              string `json:"code,omitempty"`
	HTTPStatus        int    `json:"http_status,omitempty"`
	ObservedAt        string `json:"observed_at"`
	RawResponseStored bool   `json:"raw_response_stored"`
}

// Normalized attributes by object type. Missing scalar values are either the
// string "unknown" or the explicit unknown form of KnownInt/KnownFloat/KnownBool.

type RedfishManager struct {
	ID                string        `json:"id"`
	Name              string        `json:"name"`
	Manufacturer      string        `json:"manufacturer"`
	Model             string        `json:"model"`
	FirmwareVersion   string        `json:"firmware_version"`
	ManagerType       string        `json:"manager_type"`
	Status            RedfishStatus `json:"status"`
	ManagerForServers []string      `json:"manager_for_servers"`
	ManagerForChassis []string      `json:"manager_for_chassis"`
	LogServices       []string      `json:"log_services"`
}

type RedfishProcessorSummary struct {
	Count         KnownInt `json:"count"`
	Model         string   `json:"model"`
	TotalCores    KnownInt `json:"total_cores"`
	TotalThreads  KnownInt `json:"total_threads"`
	Health        string   `json:"health"`
	Completeness  string   `json:"completeness"`
	MissingFields []string `json:"missing_fields,omitempty"`
}

type RedfishMemorySummary struct {
	TotalSystemMemoryGiB KnownFloat `json:"total_system_memory_gib"`
	Health               string     `json:"health"`
	Completeness         string     `json:"completeness"`
	MissingFields        []string   `json:"missing_fields,omitempty"`
}

type RedfishSystem struct {
	ID                    string                  `json:"id"`
	Name                  string                  `json:"name"`
	Manufacturer          string                  `json:"manufacturer"`
	Model                 string                  `json:"model"`
	BIOSVersion           string                  `json:"bios_version"`
	PowerState            string                  `json:"power_state"`
	Status                RedfishStatus           `json:"status"`
	ProcessorSummary      RedfishProcessorSummary `json:"processor_summary"`
	MemorySummary         RedfishMemorySummary    `json:"memory_summary"`
	ProcessorsRef         string                  `json:"processors_ref,omitempty"`
	MemoryRef             string                  `json:"memory_ref,omitempty"`
	StorageRef            string                  `json:"storage_ref,omitempty"`
	EthernetInterfacesRef string                  `json:"ethernet_interfaces_ref,omitempty"`
	LogServices           []string                `json:"log_services,omitempty"`
}

type RedfishChassisMemberLinks struct {
	ComputerSystems []string `json:"computer_systems"`
	ManagedBy       []string `json:"managed_by"`
	Contains        []string `json:"contains"`
}

type RedfishChassis struct {
	ID                 string                    `json:"id"`
	Name               string                    `json:"name"`
	ChassisType        string                    `json:"chassis_type"`
	Manufacturer       string                    `json:"manufacturer"`
	Model              string                    `json:"model"`
	PowerState         string                    `json:"power_state"`
	Status             RedfishStatus             `json:"status"`
	MemberLinks        RedfishChassisMemberLinks `json:"member_links"`
	PowerRef           string                    `json:"power_ref,omitempty"`
	ThermalRef         string                    `json:"thermal_ref,omitempty"`
	SensorsRef         string                    `json:"sensors_ref,omitempty"`
	NetworkAdaptersRef string                    `json:"network_adapters_ref,omitempty"`
	PCIeDevicesRef     string                    `json:"pcie_devices_ref,omitempty"`
	LogServices        []string                  `json:"log_services,omitempty"`
}

type RedfishFirmware struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Version     string        `json:"version"`
	Updateable  KnownBool     `json:"updateable"`
	Status      RedfishStatus `json:"status"`
	Ownership   string        `json:"ownership"`
	ManagerRefs []string      `json:"manager_refs"`
}

type RedfishProcessor struct {
	ID           string        `json:"id"`
	Socket       string        `json:"socket"`
	Model        string        `json:"model"`
	Manufacturer string        `json:"manufacturer"`
	TotalCores   KnownInt      `json:"total_cores"`
	TotalThreads KnownInt      `json:"total_threads"`
	MaxSpeedMHz  KnownInt      `json:"max_speed_mhz"`
	Status       RedfishStatus `json:"status"`
}

type RedfishMemory struct {
	ID                string        `json:"id"`
	Manufacturer      string        `json:"manufacturer"`
	MemoryDeviceType  string        `json:"memory_device_type"`
	CapacityMiB       KnownInt      `json:"capacity_mib"`
	OperatingSpeedMHz KnownInt      `json:"operating_speed_mhz"`
	RankCount         KnownInt      `json:"rank_count"`
	Status            RedfishStatus `json:"status"`
}

type RedfishStorageController struct {
	MemberID        string        `json:"member_id"`
	Name            string        `json:"name"`
	Manufacturer    string        `json:"manufacturer"`
	Model           string        `json:"model"`
	FirmwareVersion string        `json:"firmware_version"`
	Status          RedfishStatus `json:"status"`
}

type RedfishStorage struct {
	ID          string                     `json:"id"`
	Name        string                     `json:"name"`
	Status      RedfishStatus              `json:"status"`
	Controllers []RedfishStorageController `json:"controllers"`
	DriveRefs   []string                   `json:"drive_refs"`
}

type RedfishDrive struct {
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	Manufacturer  string        `json:"manufacturer"`
	Model         string        `json:"model"`
	MediaType     string        `json:"media_type"`
	Protocol      string        `json:"protocol"`
	CapacityBytes KnownInt      `json:"capacity_bytes"`
	Status        RedfishStatus `json:"status"`
}

type RedfishEthernetInterface struct {
	ID         string        `json:"id"`
	Name       string        `json:"name"`
	LinkStatus string        `json:"link_status"`
	SpeedMbps  KnownInt      `json:"speed_mbps"`
	Status     RedfishStatus `json:"status"`
}

type RedfishNetworkAdapter struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	Manufacturer string        `json:"manufacturer"`
	Model        string        `json:"model"`
	Status       RedfishStatus `json:"status"`
}

type RedfishPCIeDevice struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	Manufacturer string        `json:"manufacturer"`
	Model        string        `json:"model"`
	DeviceType   string        `json:"device_type"`
	MaxPCIeType  string        `json:"max_pcie_type"`
	MaxLanes     KnownInt      `json:"max_lanes"`
	Status       RedfishStatus `json:"status"`
}

type RedfishSensor struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	ReadingType  string        `json:"reading_type"`
	ReadingUnits string        `json:"reading_units"`
	Reading      KnownFloat    `json:"reading"`
	Status       RedfishStatus `json:"status"`
}

type RedfishPowerControl struct {
	MemberID           string        `json:"member_id"`
	Name               string        `json:"name"`
	PowerConsumedWatts KnownFloat    `json:"power_consumed_watts"`
	PowerCapacityWatts KnownFloat    `json:"power_capacity_watts"`
	PowerLimitInWatts  KnownFloat    `json:"power_limit_in_watts"`
	Status             RedfishStatus `json:"status"`
}

type RedfishPower struct {
	ID            string                `json:"id"`
	Name          string                `json:"name"`
	PowerControls []RedfishPowerControl `json:"power_controls"`
}

type RedfishPowerSupply struct {
	ID                   string        `json:"id"`
	MemberID             string        `json:"member_id"`
	Name                 string        `json:"name"`
	Manufacturer         string        `json:"manufacturer"`
	Model                string        `json:"model"`
	FirmwareVersion      string        `json:"firmware_version"`
	PowerSupplyType      string        `json:"power_supply_type"`
	CapacityWatts        KnownFloat    `json:"capacity_watts"`
	LastPowerOutputWatts KnownFloat    `json:"last_power_output_watts"`
	Status               RedfishStatus `json:"status"`
}

type RedfishTemperature struct {
	MemberID       string        `json:"member_id"`
	Name           string        `json:"name"`
	ReadingCelsius KnownFloat    `json:"reading_celsius"`
	Status         RedfishStatus `json:"status"`
}

type RedfishFan struct {
	MemberID     string        `json:"member_id"`
	Name         string        `json:"name"`
	Reading      KnownFloat    `json:"reading"`
	ReadingUnits string        `json:"reading_units"`
	Status       RedfishStatus `json:"status"`
}

type RedfishThermal struct {
	ID           string               `json:"id"`
	Name         string               `json:"name"`
	Temperatures []RedfishTemperature `json:"temperatures"`
	Fans         []RedfishFan         `json:"fans"`
}

// RedfishTLSConfig is the explicit per-target TLS compatibility configuration.
// InsecureSkipVerify is intentionally absent: there is no way to disable
// certificate verification through input.
type RedfishTLSConfig struct {
	CAPEM            string   `json:"ca_pem,omitempty"`
	PinnedCertPEM    string   `json:"pinned_cert_pem,omitempty"`
	PinnedCertSHA256 []string `json:"pinned_cert_sha256,omitempty"`
	MinVersion       string   `json:"min_version,omitempty"`
	ServerName       string   `json:"server_name,omitempty"`
}

// RedfishInput is the strict capability input. Inline usernames, passwords,
// tokens or Authorization headers are unknown fields and are rejected.
type RedfishInput struct {
	BaseURL      string            `json:"base_url,omitempty"`
	Target       string            `json:"target,omitempty"`
	CredentialID string            `json:"credential_id,omitempty"`
	TLS          *RedfishTLSConfig `json:"tls,omitempty"`
}

// RedfishHandler resolves boundary credentials and runs one bounded inventory.
// Doer and Transport are injectable for synthetic tests; production uses the
// strict default HTTPS transport built from the target's TLS configuration.
type RedfishHandler struct {
	Doer      HTTPDoer
	Transport http.RoundTripper
	Limits    RedfishLimits
	Now       func() time.Time
}

// NewRedfishHandler returns the production handler.
func NewRedfishHandler() *RedfishHandler { return &RedfishHandler{} }

func (h *RedfishHandler) now() time.Time {
	if h != nil && h.Now != nil {
		return h.Now().UTC()
	}
	return time.Now().UTC()
}

func (h *RedfishHandler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	request.Report(5, "validating redfish input")
	input, inputErr := decodeRedfishInput(request.Input)
	if inputErr != nil {
		message := "redfish input is invalid or contains unsupported fields"
		return redfishFailureResult("", h.now(), RedfishCodeInvalidInput, message), newRedfishError(RedfishCodeInvalidInput, "", 0, message, nil)
	}
	base, baseErr := resolveRedfishBaseURL(input.BaseURL, input.Target)
	if baseErr != nil {
		message := "redfish base_url/target is invalid or not HTTPS"
		return redfishFailureResult("", h.now(), RedfishCodeInvalidInput, message), newRedfishError(RedfishCodeInvalidInput, "", 0, message, nil)
	}
	target := redfishOrigin(base) + redfishRootPath(base) + "/"

	header := make(http.Header)
	credentialID := strings.TrimSpace(input.CredentialID)
	if credentialID != "" {
		if request.Credentials == nil {
			message := "credential resolver is unavailable"
			return redfishFailureResult(target, h.now(), RedfishCodeCredentialError, message), newRedfishError(RedfishCodeCredentialError, "", 0, message, nil)
		}
		material, resolveErr := request.Credentials.Resolve(ctx, credentialID)
		if resolveErr != nil {
			message := "credential resolution failed"
			return redfishFailureResult(target, h.now(), RedfishCodeCredentialError, message), newRedfishError(RedfishCodeCredentialError, "", 0, message, nil)
		}
		username := strings.TrimSpace(material.Fields["username"])
		password := material.Fields["password"]
		if username == "" || password == "" {
			message := "credential must provide username and password"
			return redfishFailureResult(target, h.now(), RedfishCodeCredentialError, message), newRedfishError(RedfishCodeCredentialError, "", 0, message, nil)
		}
		token := base64.StdEncoding.EncodeToString([]byte(username + ":" + password))
		header.Set("Authorization", "Basic "+token)
	}

	client, err := NewRedfishClient(RedfishClientOptions{
		BaseURL:   base.String(),
		TLS:       input.TLS,
		Header:    header,
		Doer:      h.Doer,
		Transport: h.Transport,
		Limits:    h.Limits,
	})
	if err != nil {
		redfishErr, ok := err.(*RedfishError)
		if !ok {
			redfishErr = newRedfishError(RedfishCodeInvalidInput, "", 0, "redfish client configuration is invalid", nil)
		}
		code := redfishErr.Code
		if code == "" {
			code = RedfishCodeInvalidInput
		}
		return redfishFailureResult(target, h.now(), code, redfishErr.Message), redfishErr
	}

	if request.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, request.Timeout)
		defer cancel()
	}
	request.Report(20, "collecting redfish read-only inventory")
	inventory, collectErr := collectRedfish(ctx, client, h.now())
	request.Report(100, "redfish read-only inventory normalized")
	if inventory == nil {
		inventory = newRedfishInventory(target, h.now())
		inventory.Status = RedfishStatusFailed
	}
	summary := fmt.Sprintf("redfish %s: status=%s objects=%d relations=%d issues=%d", inventory.Target, inventory.Status, len(inventory.Objects), len(inventory.Relations), len(inventory.Issues))
	if collectErr != nil {
		return capapi.Result{Output: inventory, Summary: "redfish failed: " + collectErr.Code}, collectErr
	}
	return capapi.Result{Output: inventory, Summary: summary}, nil
}

func failedRedfishInventory(target string, now time.Time, issue RedfishIssue) *RedfishInventory {
	inventory := newRedfishInventory(target, now)
	inventory.Status = RedfishStatusFailed
	inventory.Issues = append(inventory.Issues, issue)
	return inventory
}

func redfishFailureResult(target string, now time.Time, code, message string) capapi.Result {
	inventory := failedRedfishInventory(target, now, RedfishIssue{Code: code, Message: message})
	return capapi.Result{Output: inventory, Summary: "redfish failed: " + code}
}

func decodeRedfishInput(raw json.RawMessage) (RedfishInput, error) {
	var input RedfishInput
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		trimmed = []byte("{}")
	}
	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return RedfishInput{}, errors.New("invalid redfish input")
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return RedfishInput{}, errors.New("invalid redfish input")
	}
	return input, nil
}

func newRedfishInventory(target string, now time.Time) *RedfishInventory {
	return &RedfishInventory{
		SchemaVersion:  "1.0",
		Target:         target,
		Status:         RedfishStatusFailed,
		RedfishVersion: "unknown",
		ObservedAt:     now.UTC().Format(time.RFC3339),
		Objects:        make([]RedfishObject, 0),
		Relations:      make([]RedfishRelation, 0),
		Evidence:       make([]RedfishEvidence, 0),
		Issues:         make([]RedfishIssue, 0),
	}
}
