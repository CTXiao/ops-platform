package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

const (
	defaultPageLimit        = 200
	maxPageLimit            = 500
	defaultMaxPages         = 20
	maxMaxPages             = 100
	defaultMaxResponseBytes = 2 << 20
	maxResponseBytesLimit   = 16 << 20
	defaultTimeout          = 30 * time.Second
)

var safeIdentRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,127}$`)

// Option configures a Handler.
type Option func(*Handler)

// WithDoer injects the HTTP transport boundary (tests use a synthetic server).
func WithDoer(doer Doer) Option { return func(h *Handler) { h.Doer = doer } }

// WithClock injects the observation clock.
func WithClock(now func() time.Time) Option { return func(h *Handler) { h.Now = now } }

// WithPagination bounds page size and page count.
func WithPagination(pageLimit, maxPages int) Option {
	return func(h *Handler) {
		if pageLimit > 0 {
			h.PageLimit = pageLimit
		}
		if maxPages > 0 {
			h.MaxPages = maxPages
		}
	}
}

// WithMaxResponseBytes bounds each decoded response body.
func WithMaxResponseBytes(maxBytes int64) Option {
	return func(h *Handler) {
		if maxBytes > 0 {
			h.MaxResponseBytes = maxBytes
		}
	}
}

// WithDefaultTimeout sets the fallback overall timeout when Request.Timeout is zero.
func WithDefaultTimeout(timeout time.Duration) Option {
	return func(h *Handler) { h.DefaultTimeout = timeout }
}

// Handler implements the read-only OpenStack inventory and collect capabilities.
// There is deliberately no option that accepts a token or endpoint from
// unbound input: every request target and token comes from request.Credentials.
type Handler struct {
	Doer             Doer
	Now              func() time.Time
	PageLimit        int
	MaxPages         int
	MaxResponseBytes int64
	DefaultTimeout   time.Duration
}

// NewHandler builds a strict handler with safe read-only defaults.
func NewHandler(options ...Option) *Handler {
	h := &Handler{
		Doer:             NewHTTPDoer(),
		Now:              func() time.Time { return time.Now().UTC() },
		PageLimit:        defaultPageLimit,
		MaxPages:         defaultMaxPages,
		MaxResponseBytes: defaultMaxResponseBytes,
		DefaultTimeout:   defaultTimeout,
	}
	for _, option := range options {
		if option != nil {
			option(h)
		}
	}
	if h.Now == nil {
		h.Now = func() time.Time { return time.Now().UTC() }
	}
	if h.PageLimit <= 0 {
		h.PageLimit = defaultPageLimit
	}
	if h.PageLimit > maxPageLimit {
		h.PageLimit = maxPageLimit
	}
	if h.MaxPages <= 0 {
		h.MaxPages = defaultMaxPages
	}
	if h.MaxPages > maxMaxPages {
		h.MaxPages = maxMaxPages
	}
	if h.MaxResponseBytes <= 0 {
		h.MaxResponseBytes = defaultMaxResponseBytes
	}
	if h.MaxResponseBytes > maxResponseBytesLimit {
		h.MaxResponseBytes = maxResponseBytesLimit
	}
	if h.DefaultTimeout <= 0 {
		h.DefaultTimeout = defaultTimeout
	}
	return h
}

func decodeInput(raw json.RawMessage) (Input, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return Input{}, errors.New("openstack: input is required")
	}
	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	decoder.DisallowUnknownFields()
	var input Input
	if err := decoder.Decode(&input); err != nil {
		return Input{}, errors.New("openstack: invalid input")
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return Input{}, errors.New("openstack: invalid input")
	}
	input.CredentialID = strings.TrimSpace(input.CredentialID)
	input.ProjectID = strings.TrimSpace(input.ProjectID)
	input.Region = strings.TrimSpace(input.Region)
	if input.CredentialID == "" || !safeIdentRE.MatchString(input.CredentialID) {
		return Input{}, errors.New("openstack: credential_id is required")
	}
	if input.ProjectID != "" && !safeIdentRE.MatchString(input.ProjectID) {
		return Input{}, errors.New("openstack: invalid project_id")
	}
	if input.Region != "" && !safeIdentRE.MatchString(input.Region) {
		return Input{}, errors.New("openstack: invalid region")
	}
	return input, nil
}

type boundCredential struct {
	endpoint  *url.URL
	token     string
	projectID string
}

func contextFailure(err error) *InventoryError {
	if errors.Is(err, context.DeadlineExceeded) {
		return &InventoryError{Code: "timeout", cause: context.DeadlineExceeded}
	}
	return &InventoryError{Code: "cancelled", cause: context.Canceled}
}

// resolveBoundCredential is the only source of endpoint, token and project
// identity. All three must come from the project-bound credential material
// resolved at the execution boundary; input values are never used for them.
func resolveBoundCredential(ctx context.Context, request capapi.Request, input Input) (boundCredential, error) {
	if err := ctx.Err(); err != nil {
		return boundCredential{}, contextFailure(err)
	}
	if request.Credentials == nil || strings.TrimSpace(input.CredentialID) == "" {
		return boundCredential{}, &InventoryError{Code: "credential_binding_required", cause: ErrCredentialRequired}
	}
	material, err := request.Credentials.Resolve(ctx, input.CredentialID)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return boundCredential{}, contextFailure(ctxErr)
		}
		return boundCredential{}, &InventoryError{Code: "credential_unavailable", cause: ErrCredentialRequired}
	}
	endpointRaw := strings.TrimSpace(material.Fields["endpoint"])
	token := strings.TrimSpace(material.Fields["token"])
	projectID := strings.TrimSpace(material.Fields["project_id"])
	if endpointRaw == "" || token == "" || projectID == "" {
		return boundCredential{}, &InventoryError{Code: "credential_incomplete", cause: ErrCredentialRequired}
	}
	if !safeIdentRE.MatchString(projectID) {
		return boundCredential{}, &InventoryError{Code: "credential_invalid", cause: ErrCredentialRequired}
	}
	endpoint, err := parseBaseEndpoint(endpointRaw)
	if err != nil {
		return boundCredential{}, &InventoryError{Code: "credential_endpoint_invalid", cause: ErrCredentialRequired}
	}
	if input.ProjectID != "" && input.ProjectID != projectID {
		return boundCredential{}, &InventoryError{Code: "project_scope_mismatch", cause: ErrCredentialMismatch}
	}
	return boundCredential{endpoint: endpoint, token: token, projectID: projectID}, nil
}

func bindingFailureInventory(observedAt, code string) Inventory {
	status := CapUnauthorized
	switch code {
	case "project_scope_mismatch":
		status = CapForbidden
	case "credential_unavailable":
		status = CapUnavailable
	case "timeout":
		status = CapTimeout
	case "cancelled":
		status = CapUnavailable
	}
	state := CapabilityState{Name: "auth", Status: status, Detail: code, ObservedAt: observedAt}
	evidence := Evidence{
		ID:         "ev-openstack-auth",
		Capability: "auth",
		Source:     "openstack-readonly-http",
		ObservedAt: observedAt,
		Status:     status,
		Detail:     code,
	}
	return Inventory{
		ObservedAt: observedAt,
		Mode:       "read_only",
		Status:     StatusError,
		ProjectRef: "",
		Static: StaticModel{
			ObservedAt: observedAt,
			CloudRef:   "",
			AuthScope:  "unbound",
			ProjectRef: "",
			Regions:    []string{},
			Services:   []ServiceSummary{},
			Versions:   []VersionSummary{},
		},
		Dynamic:      DynamicModel{ObservedAt: observedAt},
		Objects:      []Object{},
		Relations:    []Relation{},
		Evidence:     []Evidence{evidence},
		Capabilities: []CapabilityState{state},
	}
}

// openstackFatalError maps fatal engine-level outcomes to a non-nil classified
// error while keeping the redacted inventory payload available. Explicit
// partial/degraded outcomes that are not auth/timeout/cancel fatal return nil.
func openstackFatalError(inventory Inventory, ctx context.Context) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return contextFailure(err)
		}
	}
	for _, state := range inventory.Capabilities {
		if state.Status == CapTimeout {
			return &InventoryError{Code: "timeout", cause: context.DeadlineExceeded}
		}
	}
	for _, state := range inventory.Capabilities {
		if state.Status == CapUnauthorized {
			return &InventoryError{Code: "unauthorized", cause: ErrUnauthorized}
		}
	}
	for _, state := range inventory.Capabilities {
		if state.Status == CapForbidden {
			return &InventoryError{Code: "forbidden", cause: ErrForbidden}
		}
	}
	if inventory.Status == StatusError {
		for _, state := range inventory.Capabilities {
			switch state.Status {
			case CapUnauthorized:
				return &InventoryError{Code: "unauthorized", cause: ErrUnauthorized}
			case CapForbidden:
				return &InventoryError{Code: "forbidden", cause: ErrForbidden}
			case CapTimeout:
				return &InventoryError{Code: "timeout", cause: context.DeadlineExceeded}
			case CapUnavailable:
				return &InventoryError{Code: "unavailable", cause: ErrUnavailable}
			case CapUnsupported:
				return &InventoryError{Code: "unsupported", cause: ErrUnsupported}
			case CapDegraded:
				return &InventoryError{Code: "malformed_response"}
			}
		}
		return &InventoryError{Code: "collection_failed"}
	}
	return nil
}

func inventoryErrorCode(err error) string {
	var inventoryErr *InventoryError
	if errors.As(err, &inventoryErr) && inventoryErr.Code != "" {
		return inventoryErr.Code
	}
	return "collection_failed"
}

// Handle executes one read-only OpenStack collection. Validation, credential
// binding, authentication failures, 401/403, timeouts and cancellation return
// a non-nil classified error; an explicitly partial/degraded inventory returns
// nil error. A redacted Output payload is retained alongside fatal errors.
func (h *Handler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	if h == nil {
		return capapi.Result{}, errors.New("openstack: handler is nil")
	}
	request.Report(1, "openstack: validating input")
	input, err := decodeInput(request.Input)
	if err != nil {
		result := capapi.Result{Summary: "openstack inventory status=error reason=invalid_input", Artifacts: []string{}}
		return result, &InventoryError{Code: "invalid_input"}
	}
	clock := h.Now
	if clock == nil {
		clock = func() time.Time { return time.Now().UTC() }
	}
	observedAt := clock().UTC().Format(time.RFC3339Nano)
	timeout := request.Timeout
	if timeout <= 0 {
		timeout = h.DefaultTimeout
	}
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	request.Report(5, "openstack: resolving project-bound read-only credential")
	bound, bindErr := resolveBoundCredential(ctx, request, input)
	if bindErr != nil {
		code := inventoryErrorCode(bindErr)
		inventory := bindingFailureInventory(observedAt, code)
		result := capapi.Result{Output: inventory, Summary: summarizeInventory(inventory), Artifacts: []string{}}
		request.Report(100, "openstack: collection unavailable")
		return result, bindErr
	}
	if h.Doer == nil {
		result := capapi.Result{Summary: "openstack inventory status=error reason=doer_unavailable", Artifacts: []string{}}
		return result, &InventoryError{Code: "doer_unavailable"}
	}
	pageLimit := h.PageLimit
	if pageLimit <= 0 {
		pageLimit = defaultPageLimit
	}
	if pageLimit > maxPageLimit {
		pageLimit = maxPageLimit
	}
	maxPages := h.MaxPages
	if maxPages <= 0 {
		maxPages = defaultMaxPages
	}
	if maxPages > maxMaxPages {
		maxPages = maxMaxPages
	}
	maxBytes := h.MaxResponseBytes
	if maxBytes <= 0 {
		maxBytes = defaultMaxResponseBytes
	}
	if maxBytes > maxResponseBytesLimit {
		maxBytes = maxResponseBytesLimit
	}

	r := &run{
		input:      input,
		projectID:  bound.projectID,
		endpoint:   bound.endpoint,
		client:     &readOnlyClient{doer: h.Doer, token: bound.token, projectID: bound.projectID, maxBytes: maxBytes},
		observedAt: observedAt,
		pageLimit:  pageLimit,
		maxPages:   maxPages,
		objects:    []Object{},
		relations:  []Relation{},
		evidence:   []Evidence{},
	}
	inventory := r.collect(ctx, request)
	request.Report(100, "openstack: collection finished")
	result := capapi.Result{Output: inventory, Summary: summarizeInventory(inventory), Artifacts: []string{}}
	if fatal := openstackFatalError(inventory, ctx); fatal != nil {
		return result, fatal
	}
	return result, nil
}

// httpMethodGet is used by collectors so every request construction path goes
// through the same read-only verb constant.
const httpMethodGet = http.MethodGet
