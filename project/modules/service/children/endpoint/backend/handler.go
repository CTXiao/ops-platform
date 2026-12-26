package backend

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

// Option configures an endpoint inspection Handler.
type Option func(*Handler)

// WithHTTPDoer injects a single-hop Doer for tests or controlled adapters.
func WithHTTPDoer(doer Doer) Option { return func(h *Handler) { h.httpDoer = doer } }

// WithHTTPTransport injects an http.RoundTripper for tests or controlled TLS.
func WithHTTPTransport(transport http.RoundTripper) Option {
	return func(h *Handler) { h.httpTransport = transport }
}

// WithHTTPRootCAs sets per-handler explicit trust roots for TLS verification.
func WithHTTPRootCAs(pool *x509.CertPool) Option { return func(h *Handler) { h.rootCAs = pool } }

// WithFTPRunner injects a synthetic or custom FTP runner.
func WithFTPRunner(runner FTPRunner) Option { return func(h *Handler) { h.ftpRunner = runner } }

// WithNow injects the clock used when observed_at is absent.
func WithNow(now func() time.Time) Option {
	return func(h *Handler) {
		if now != nil {
			h.now = now
		}
	}
}

// WithTimeout bounds one inspection call.
func WithTimeout(timeout time.Duration) Option {
	return func(h *Handler) {
		if timeout > 0 {
			h.timeout = timeout
		}
	}
}

// WithHTTPBodyLimit bounds the observed response body bytes.
func WithHTTPBodyLimit(bytes int64) Option {
	return func(h *Handler) {
		if bytes > 0 {
			h.maxBody = bytes
		}
	}
}

// WithHTTPMaxHeaders bounds the observed response header count.
func WithHTTPMaxHeaders(count int) Option {
	return func(h *Handler) {
		if count > 0 {
			h.maxHeaders = count
		}
	}
}

// WithHTTPMaxRedirects bounds same-host redirect hops.
func WithHTTPMaxRedirects(count int) Option {
	return func(h *Handler) {
		if count > 0 {
			h.maxRedirects = count
		}
	}
}

// Handler executes the service endpoint read-only inspection capability.
type Handler struct {
	httpDoer      Doer
	httpTransport http.RoundTripper
	rootCAs       *x509.CertPool
	ftpRunner     FTPRunner
	now           func() time.Time
	timeout       time.Duration
	maxBody       int64
	maxHeaders    int
	maxRedirects  int
}

// NewHandler creates a handler with strict HTTP(S) and FTP defaults.
func NewHandler(options ...Option) *Handler {
	h := &Handler{
		ftpRunner:    &TCPFTPRunner{Timeout: 5 * time.Second},
		now:          func() time.Time { return time.Now().UTC() },
		timeout:      5 * time.Second,
		maxBody:      64 << 10,
		maxHeaders:   64,
		maxRedirects: 3,
	}
	for _, option := range options {
		option(h)
	}
	return h
}

// Handle executes one HTTP(S), FTP or Nacos read-only probe. All failures are
// explicit health/capability classifications; raw errors never enter output.
func (h *Handler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	rawInput := strings.TrimSpace(string(request.Input))
	if rawInput == "" {
		return capapi.Result{}, errors.New("service endpoint: input is required")
	}
	var input Input
	if err := json.Unmarshal([]byte(rawInput), &input); err != nil {
		return capapi.Result{}, errors.New("service endpoint: invalid input")
	}
	mode := strings.ToLower(strings.TrimSpace(input.Mode))
	observedAt, observedOK := h.resolveObservedAt(input.ObservedAt)
	switch mode {
	case "http", "ftp", "nacos":
	default:
		output := InspectOutput{
			Mode:             "unknown",
			ObservedAt:       observedAt,
			Objects:          []Object{},
			Relations:        []Relation{},
			Evidence:         []Evidence{},
			CapabilityStatus: CapabilityStatus{Capability: CapabilityInspect, Status: "unavailable", Reason: "unsupported_mode"},
		}
		if mode == "" {
			output.CapabilityStatus.Reason = "missing_field"
		}
		return capapi.Result{Output: output, Summary: "service endpoint " + mode + " unavailable/" + output.CapabilityStatus.Reason}, nil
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
	var outcome probeOutcome
	switch mode {
	case "http", "nacos":
		httpOpts := HTTPOptions{
			Doer:         h.httpDoer,
			Transport:    h.httpTransport,
			RootCAs:      h.rootCAs,
			PinSHA256:    input.CertPinSHA256,
			Timeout:      timeout,
			MaxBodyBytes: h.maxBody,
			MaxHeaders:   h.maxHeaders,
			MaxRedirects: h.maxRedirects,
		}
		if mode == "http" {
			outcome = probeHTTP(bounded, input, httpOpts)
		} else {
			outcome = probeNacos(bounded, input, httpOpts)
		}
	case "ftp":
		outcome = probeFTP(bounded, input, h.ftpRunner)
	}
	output := h.finalize(input, observedAt, outcome)
	if !observedOK {
		if output.CapabilityStatus.Status == "ok" {
			output.CapabilityStatus.Status = "degraded"
			output.CapabilityStatus.Reason = "invalid_observed_at"
		}
		output.CapabilityStatus.Reasons = appendUniqueReasons(output.CapabilityStatus.Reasons, "invalid_observed_at")
	}
	reason := output.CapabilityStatus.Reason
	if reason == "" {
		reason = "none"
	}
	summary := "service endpoint " + mode + " " + outcome.Health + " " + output.CapabilityStatus.Status + "/" + reason
	return capapi.Result{Output: output, Summary: summary}, nil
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

func (h *Handler) finalize(input Input, observedAt string, outcome probeOutcome) InspectOutput {
	output := InspectOutput{
		Mode:             outcome.Mode,
		ObservedAt:       observedAt,
		Objects:          []Object{},
		Relations:        []Relation{},
		Evidence:         []Evidence{},
		CapabilityStatus: CapabilityStatus{Capability: CapabilityInspect},
	}
	status := "ok"
	reason := ""
	reasons := append([]string(nil), outcome.DegradedReasons...)
	switch outcome.Health {
	case HealthDegraded:
		status = "degraded"
		reason = outcome.Reason
		reasons = appendUniqueReasons(reasons, outcome.Reason)
	case HealthIncompatible, HealthTimeout, HealthUnreachable, HealthUnsupported:
		status = "unavailable"
		reason = outcome.Reason
		reasons = appendUniqueReasons(reasons, outcome.Reason)
	case HealthUnknown:
		status = "degraded"
		reason = outcome.Reason
		reasons = appendUniqueReasons(reasons, outcome.Reason)
	}
	if len(outcome.DegradedReasons) > 0 && status == "ok" {
		status = "degraded"
		if reason == "" {
			reason = outcome.DegradedReasons[0]
		}
	}
	sourceRef := strings.TrimSpace(input.SourceRef)
	if sourceRef != "" && !validSourceRef(sourceRef) {
		if status == "ok" {
			status = "degraded"
		}
		reasons = appendUniqueReasons(reasons, "invalid_source_ref")
		if reason == "" {
			reason = "invalid_source_ref"
		}
	}
	output.CapabilityStatus.Status = status
	output.CapabilityStatus.Reason = reason
	if len(reasons) > 0 {
		output.CapabilityStatus.Reasons = reasons
	}

	objectID := "service-endpoint:" + outcome.TargetRef + ":" + outcome.Protocol + ":" + strconv.Itoa(outcome.Port)
	labels := map[string]string{
		"target_ref":  outcome.TargetRef,
		"mode":        outcome.Mode,
		"protocol":    outcome.Protocol,
		"observed_at": observedAt,
	}
	if outcome.Port > 0 {
		labels["port"] = strconv.Itoa(outcome.Port)
	}
	attributes := map[string]any{
		"reachable":   outcome.Reachable,
		"health":      outcome.Health,
		"reason":      outcome.Reason,
		"observed_at": observedAt,
		"fingerprint": outcome.Fingerprint,
	}
	for key, value := range outcome.ExtraAttributes {
		attributes[key] = value
	}
	object := Object{
		ID:          objectID,
		Type:        "service_endpoint",
		Name:        "service-endpoint-" + outcome.TargetRef + "-" + outcome.Protocol + "-" + strconv.Itoa(outcome.Port),
		IdentityKey: objectID,
		Labels:      labels,
		Attributes:  attributes,
	}
	output.Objects = append(output.Objects, object)

	fields := map[string]any{
		"mode":        outcome.Mode,
		"protocol":    outcome.Protocol,
		"health":      outcome.Health,
		"reason":      outcome.Reason,
		"reachable":   outcome.Reachable,
		"fingerprint": outcome.Fingerprint,
	}
	if outcome.Port > 0 {
		fields["port"] = outcome.Port
	}
	payload, err := json.Marshal(fields)
	if err != nil {
		payload = []byte("{}")
	}
	evidenceID := "ev-" + shortHash(CapabilityInspect+"|"+objectID+"|"+string(payload))
	output.Evidence = append(output.Evidence, Evidence{
		ID:         evidenceID,
		Capability: CapabilityInspect,
		TargetRef:  outcome.TargetRef,
		Command:    evidenceCommand(outcome),
		ObservedAt: observedAt,
		Fields:     fields,
	})
	if validSourceRef(sourceRef) {
		key := "service_has_endpoint|" + sourceRef + "|" + objectID
		output.Relations = append(output.Relations, Relation{
			ID:           "rel-" + shortHash(key),
			SourceID:     sourceRef,
			TargetID:     objectID,
			Kind:         "service_has_endpoint",
			EvidenceRefs: []string{evidenceID},
		})
	}
	return output
}

func evidenceCommand(outcome probeOutcome) string {
	switch outcome.Mode {
	case "http":
		if fingerprint, ok := outcome.Fingerprint["http"].(HTTPFingerprint); ok && fingerprint.Method != "" {
			return "HTTP " + fingerprint.Method
		}
		return "HTTP GET/HEAD"
	case "ftp":
		return "FTP banner+FEAT/SYST"
	case "nacos":
		return "GET " + NacosStatePath
	default:
		return "readonly probe"
	}
}
