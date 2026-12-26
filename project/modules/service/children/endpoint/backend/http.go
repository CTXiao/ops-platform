package backend

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Doer is the single-hop HTTP execution boundary. Injected Doer implementations
// must not follow redirects; the handler performs its own bounded same-host loop.
type Doer interface {
	Do(request *http.Request) (*http.Response, error)
}

// HTTPOptions configures the strict read-only HTTP(S) fingerprint client.
type HTTPOptions struct {
	Doer         Doer
	Transport    http.RoundTripper
	RootCAs      *x509.CertPool
	PinSHA256    string
	Timeout      time.Duration
	MaxBodyBytes int64
	MaxHeaders   int
	MaxRedirects int
}

// HeaderSummary is the whitelisted response header summary.
type HeaderSummary struct {
	Server                 string `json:"server,omitempty"`
	ContentType            string `json:"content_type,omitempty"`
	PoweredBy              string `json:"powered_by,omitempty"`
	WWWAuthenticatePresent bool   `json:"www_authenticate_present"`
}

// SecurityHeaders records presence only, never header values.
type SecurityHeaders struct {
	HSTS                bool `json:"hsts_present"`
	CSP                 bool `json:"csp_present"`
	XFrameOptions       bool `json:"x_frame_options_present"`
	XContentTypeOptions bool `json:"x_content_type_options_present"`
	ReferrerPolicy      bool `json:"referrer_policy_present"`
	PermissionsPolicy   bool `json:"permissions_policy_present"`
}

// PageSignals records boolean login/SSO/MFA/front-end signals and observed framework markers.
type PageSignals struct {
	LoginForm          bool     `json:"login_form"`
	LoginPage          bool     `json:"login_page"`
	SSO                bool     `json:"sso"`
	MFA                bool     `json:"mfa"`
	FrontendFrameworks []string `json:"frontend_frameworks,omitempty"`
}

// RedirectSummary is a sanitized redirect step (no host, query or fragment).
type RedirectSummary struct {
	Status   int    `json:"status"`
	Path     string `json:"path"`
	SameHost bool   `json:"same_host"`
}

// TLSInfo records observed negotiated TLS parameters.
type TLSInfo struct {
	Enabled     bool   `json:"enabled"`
	Version     string `json:"version,omitempty"`
	CipherSuite string `json:"cipher_suite,omitempty"`
}

// HTTPFingerprint is the normalized read-only HTTP(S) fingerprint.
type HTTPFingerprint struct {
	Method           string            `json:"method"`
	StatusCode       int               `json:"status_code"`
	Headers          HeaderSummary     `json:"headers"`
	SecurityHeaders  SecurityHeaders   `json:"security_headers"`
	Signals          PageSignals       `json:"signals"`
	Redirects        []RedirectSummary `json:"redirects"`
	TLS              *TLSInfo          `json:"tls,omitempty"`
	JSONError        bool              `json:"json_error"`
	MalformedJSON    bool              `json:"malformed_json,omitempty"`
	BodyTruncated    bool              `json:"body_truncated,omitempty"`
	HeadersTruncated bool              `json:"headers_truncated,omitempty"`
	BodyBytesRead    int               `json:"body_bytes_read"`
}

func parsePin(raw string) ([]byte, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	lower := strings.ToLower(raw)
	lower = strings.TrimPrefix(lower, "sha256:")
	lower = strings.ReplaceAll(lower, ":", "")
	lower = strings.ReplaceAll(lower, " ", "")
	decoded, err := hex.DecodeString(lower)
	if err != nil || len(decoded) != sha256.Size {
		return nil, errors.New("invalid certificate pin")
	}
	return decoded, nil
}

func (p HTTPProbeParts) ref() string { return HostRef(p.Host) }

// HTTPProbeParts are the normalized target coordinates used internally only.
type HTTPProbeParts struct {
	Host   string
	Port   int
	Scheme string
	Path   string
}

func parseHTTPTarget(input Input, mode string) (HTTPProbeParts, string) {
	raw := strings.TrimSpace(input.Target)
	if raw == "" {
		return HTTPProbeParts{}, "missing_field"
	}
	scheme := strings.ToLower(strings.TrimSpace(input.Scheme))
	if strings.Contains(raw, "://") {
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Host == "" || parsed.Hostname() == "" {
			return HTTPProbeParts{Scheme: scheme}, "invalid_target"
		}
		if parsed.User != nil {
			return HTTPProbeParts{Scheme: strings.ToLower(parsed.Scheme)}, "credentials_not_allowed"
		}
		scheme = strings.ToLower(parsed.Scheme)
		host := parsed.Hostname()
		portText := parsed.Port()
		port, reason := normalizePort(portText, scheme, mode)
		if reason != "" {
			return HTTPProbeParts{Host: host, Scheme: scheme}, reason
		}
		path := parsed.Path
		if mode == "http" && input.Path != "" {
			path = input.Path
		}
		if mode == "nacos" {
			path = "/nacos/v1/console/server/state"
		} else if path == "" {
			path = "/"
		}
		if mode == "http" {
			if !validHTTPPath(path) {
				return HTTPProbeParts{Host: host, Port: port, Scheme: scheme}, "invalid_path"
			}
		}
		return HTTPProbeParts{Host: host, Port: port, Scheme: scheme, Path: path}, ""
	}
	if scheme == "" {
		scheme = "http"
	}
	parsed, err := url.Parse(scheme + "://" + raw)
	if err != nil || parsed.Host == "" || parsed.Hostname() == "" {
		return HTTPProbeParts{Scheme: scheme}, "invalid_target"
	}
	if parsed.User != nil {
		return HTTPProbeParts{Scheme: scheme}, "credentials_not_allowed"
	}
	host := parsed.Hostname()
	port, reason := normalizePort(parsed.Port(), scheme, mode)
	if reason != "" {
		return HTTPProbeParts{Host: host, Scheme: scheme}, reason
	}
	path := parsed.Path
	if mode == "http" && input.Path != "" {
		path = input.Path
	}
	if mode == "nacos" {
		path = "/nacos/v1/console/server/state"
	} else if path == "" {
		path = "/"
	}
	if mode == "http" && !validHTTPPath(path) {
		return HTTPProbeParts{Host: host, Port: port, Scheme: scheme}, "invalid_path"
	}
	return HTTPProbeParts{Host: host, Port: port, Scheme: scheme, Path: path}, ""
}

func normalizePort(rawPort, scheme, mode string) (int, string) {
	if rawPort != "" {
		port, err := strconv.Atoi(rawPort)
		if err != nil || port <= 0 || port > 65535 {
			return 0, "invalid_port"
		}
		return port, ""
	}
	if mode == "nacos" {
		return 8848, ""
	}
	if scheme == "https" {
		return 443, ""
	}
	return 80, ""
}

func validHTTPPath(path string) bool {
	if path == "" || !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || len(path) > 256 {
		return false
	}
	if strings.ContainsAny(path, "?#\\") {
		return false
	}
	for _, r := range path {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func baseHTTPOutcome(mode string, parts HTTPProbeParts, health, reason string) probeOutcome {
	protocol := parts.Scheme
	if protocol == "" {
		if mode == "ftp" {
			protocol = "ftp"
		} else {
			protocol = "unknown"
		}
	}
	ref := ""
	if parts.Host != "" {
		ref = HostRef(parts.Host)
	} else {
		ref = "target-" + shortHash(mode+"|missing")
	}
	return probeOutcome{
		Mode: mode, Protocol: protocol, Port: parts.Port, TargetRef: ref,
		Health: health, Reason: reason, Reachable: false, Fingerprint: map[string]any{},
	}
}

func probeHTTP(ctx context.Context, input Input, opts HTTPOptions) probeOutcome {
	return probeHTTPKind(ctx, "http", input, opts, nil)
}

type nacosBodyParser func(body []byte) (fingerprint map[string]any, missing []string, malformed bool)

func probeNacos(ctx context.Context, input Input, opts HTTPOptions) probeOutcome {
	return probeHTTPKind(ctx, "nacos", input, opts, parseNacosStateForProbe)
}

func probeHTTPKind(ctx context.Context, mode string, input Input, opts HTTPOptions, nacosParser nacosBodyParser) probeOutcome {
	parts, parseReason := parseHTTPTarget(input, mode)
	if parseReason != "" {
		health := HealthUnknown
		switch parseReason {
		case "credentials_not_allowed", "scheme_not_allowed", "invalid_path", "invalid_port", "invalid_target":
			health = HealthUnsupported
		}
		return baseHTTPOutcome(mode, parts, health, parseReason)
	}
	method := strings.ToUpper(strings.TrimSpace(input.Method))
	if mode == "nacos" {
		if method != "" && method != http.MethodGet {
			return baseHTTPOutcome(mode, parts, HealthUnsupported, "method_not_allowed")
		}
		method = http.MethodGet
	} else {
		if method == "" {
			method = "GET"
		}
		if method != http.MethodGet && method != http.MethodHead {
			return baseHTTPOutcome(mode, parts, HealthUnsupported, "method_not_allowed")
		}
	}
	if parts.Scheme != "http" && parts.Scheme != "https" {
		return baseHTTPOutcome(mode, parts, HealthUnsupported, "scheme_not_allowed")
	}
	pin, err := parsePin(opts.PinSHA256)
	if err != nil {
		return baseHTTPOutcome(mode, parts, HealthUnknown, "invalid_cert_pin")
	}
	if len(pin) > 0 && parts.Scheme != "https" {
		return baseHTTPOutcome(mode, parts, HealthIncompatible, "tls_required_for_pin")
	}
	rootPool := opts.RootCAs
	if strings.TrimSpace(input.CA_PEM) != "" {
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM([]byte(input.CA_PEM)) {
			return baseHTTPOutcome(mode, parts, HealthUnknown, "invalid_ca")
		}
		rootPool = pool
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var doer Doer
	if opts.Doer != nil {
		doer = opts.Doer
	} else {
		var transport http.RoundTripper
		if opts.Transport != nil {
			transport = opts.Transport
		} else {
			tlsConfig := &tls.Config{
				MinVersion:         tls.VersionTLS12,
				RootCAs:            rootPool,
				InsecureSkipVerify: false,
			}
			if len(pin) > 0 {
				tlsConfig.VerifyConnection = func(state tls.ConnectionState) error {
					if len(state.PeerCertificates) == 0 {
						return errCertPinMismatch
					}
					sum := sha256.Sum256(state.PeerCertificates[0].Raw)
					if subtle.ConstantTimeCompare(sum[:], pin) != 1 {
						return errCertPinMismatch
					}
					return nil
				}
			}
			tr := &http.Transport{
				Proxy:                  nil,
				DialContext:            (&net.Dialer{Timeout: timeout, KeepAlive: 30 * time.Second}).DialContext,
				ForceAttemptHTTP2:      true,
				MaxIdleConns:           4,
				MaxIdleConnsPerHost:    2,
				IdleConnTimeout:        30 * time.Second,
				TLSHandshakeTimeout:    timeout,
				ResponseHeaderTimeout:  timeout,
				ExpectContinueTimeout:  time.Second,
				TLSClientConfig:        tlsConfig,
				MaxResponseHeaderBytes: 64 << 10,
			}
			transport = tr
			defer tr.CloseIdleConnections()
		}
		doer = &http.Client{
			Transport: transport,
			Jar:       nil,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
		if closer, ok := transport.(interface{ CloseIdleConnections() }); ok {
			defer closer.CloseIdleConnections()
		}
	}

	base := &url.URL{Scheme: parts.Scheme, Host: net.JoinHostPort(parts.Host, strconv.Itoa(parts.Port)), Path: parts.Path}
	maxRedirects := opts.MaxRedirects
	if maxRedirects <= 0 {
		maxRedirects = 3
	}
	if maxRedirects > 10 {
		maxRedirects = 10
	}
	maxBody := opts.MaxBodyBytes
	if maxBody <= 0 {
		maxBody = 64 << 10
	}
	if maxBody > 4<<20 {
		maxBody = 4 << 20
	}
	maxHeaders := opts.MaxHeaders
	if maxHeaders <= 0 {
		maxHeaders = 64
	}
	current := *base
	redirects := []RedirectSummary{}
	seen := map[string]bool{current.String(): true}
	for hop := 0; ; hop++ {
		if err := ctx.Err(); err != nil {
			outcome := baseHTTPOutcome(mode, parts, HealthTimeout, "timeout")
			outcome.Fingerprint = map[string]any{"http": HTTPFingerprint{Method: method, Redirects: redirects}}
			return outcome
		}
		req, reqErr := http.NewRequestWithContext(ctx, method, current.String(), nil)
		if reqErr != nil {
			return baseHTTPOutcome(mode, parts, HealthUnknown, "invalid_target")
		}
		req.Header.Set("User-Agent", "ops-platform-readonly-probe/1.0")
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/json;q=0.9,*/*;q=0.1")
		req.Header.Set("Accept-Encoding", "identity")
		resp, doErr := doer.Do(req)
		if doErr != nil {
			health, reason := classifyHTTPError(ctx, doErr)
			return baseHTTPOutcome(mode, parts, health, reason)
		}
		if len(pin) > 0 {
			if resp.TLS == nil || len(resp.TLS.PeerCertificates) == 0 || subtle.ConstantTimeCompare(sha256Sum(resp.TLS.PeerCertificates[0].Raw), pin) != 1 {
				resp.Body.Close()
				return baseHTTPOutcome(mode, parts, HealthIncompatible, "tls_pin_mismatch")
			}
		}
		if isRedirectStatus(resp.StatusCode) {
			location := resp.Header.Get("Location")
			if location != "" {
				nextURL, parseErr := current.Parse(location)
				if parseErr != nil {
					resp.Body.Close()
					outcome := baseHTTPOutcome(mode, parts, HealthDegraded, "invalid_redirect")
					outcome.Reachable = true
					outcome.Fingerprint = map[string]any{"http": HTTPFingerprint{Method: method, StatusCode: resp.StatusCode, Headers: summarizeHeaders(resp.Header), SecurityHeaders: summarizeSecurityHeaders(resp.Header), Redirects: redirects, TLS: tlsInfo(resp.TLS), BodyTruncated: false}}
					return outcome
				}
				nextScheme := strings.ToLower(nextURL.Scheme)
				sameHost := sameRedirectHost(&current, nextURL)
				redirects = append(redirects, RedirectSummary{Status: resp.StatusCode, Path: sanitizeRedirectPath(nextURL.Path), SameHost: sameHost})
				stopReason := ""
				switch {
				case nextScheme != "http" && nextScheme != "https":
					stopReason = "redirect_scheme_not_allowed"
				case !sameHost:
					if isSSOLocation(nextURL.Path, location) {
						stopReason = "sso_redirect"
					} else {
						stopReason = "cross_host_redirect"
					}
				case current.Scheme == "https" && nextScheme == "http":
					stopReason = "redirect_scheme_downgrade"
				case hop+1 > maxRedirects:
					stopReason = "too_many_redirects"
				case seen[nextURL.String()]:
					stopReason = "redirect_loop"
				}
				if stopReason != "" {
					resp.Body.Close()
					health, reason := HealthDegraded, stopReason
					if stopReason == "sso_redirect" {
						health = HealthAuthRequired
					}
					outcome := baseHTTPOutcome(mode, parts, health, reason)
					outcome.Reachable = true
					outcome.Fingerprint = map[string]any{"http": HTTPFingerprint{
						Method: method, StatusCode: resp.StatusCode,
						Headers: summarizeHeaders(resp.Header), SecurityHeaders: summarizeSecurityHeaders(resp.Header),
						Redirects: redirects, TLS: tlsInfo(resp.TLS), JSONError: false,
					}}
					return outcome
				}
				_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
				resp.Body.Close()
				seen[nextURL.String()] = true
				current = *nextURL
				if resp.StatusCode == http.StatusSeeOther {
					method = http.MethodGet
				}
				continue
			}
		}

		fingerprint := HTTPFingerprint{
			Method:          method,
			StatusCode:      resp.StatusCode,
			Headers:         summarizeHeaders(resp.Header),
			SecurityHeaders: summarizeSecurityHeaders(resp.Header),
			Redirects:       redirects,
			TLS:             tlsInfo(resp.TLS),
		}
		headersTruncated := len(resp.Header) > maxHeaders
		var body []byte
		var bodyReadErr error
		if method != http.MethodHead {
			limited := io.LimitReader(resp.Body, maxBody+1)
			body, bodyReadErr = io.ReadAll(limited)
			if int64(len(body)) > maxBody {
				fingerprint.BodyTruncated = true
				body = body[:maxBody]
			}
		}
		resp.Body.Close()
		fingerprint.HeadersTruncated = headersTruncated
		fingerprint.BodyBytesRead = len(body)
		if bodyReadErr != nil {
			health, reason := HealthDegraded, "body_read_failed"
			if errors.Is(bodyReadErr, context.DeadlineExceeded) || ctx.Err() == context.DeadlineExceeded {
				health, reason = HealthTimeout, "timeout"
			}
			outcome := baseHTTPOutcome(mode, parts, health, reason)
			outcome.Reachable = true
			outcome.Fingerprint = map[string]any{"http": fingerprint}
			return outcome
		}
		if mode == "nacos" {
			outcome := baseHTTPOutcome(mode, parts, HealthReachable, "nacos_state_ok")
			outcome.Reachable = true
			outcome.Fingerprint = map[string]any{"http": fingerprint}
			if fingerprint.BodyTruncated {
				outcome.Health, outcome.Reason = HealthDegraded, "response_truncated"
				outcome.Fingerprint["nacos"] = map[string]any{"product": "nacos", "status_code": resp.StatusCode, "truncated": true}
				outcome.DegradedReasons = appendUniqueReasons(outcome.DegradedReasons, "response_truncated")
				return outcome
			}
			health, reason := classifyHTTPResponse(resp.StatusCode, fingerprint.Headers, PageSignals{}, false, false)
			if resp.StatusCode >= 200 && resp.StatusCode < 300 && nacosParser != nil {
				nacosView, missing, malformed := nacosParser(body)
				outcome.Fingerprint = map[string]any{"nacos": nacosView}
				switch {
				case malformed:
					health, reason = HealthIncompatible, "malformed_nacos_state"
				case len(missing) > 0:
					health, reason = HealthDegraded, "missing_field"
					outcome.DegradedReasons = appendUniqueReasons(outcome.DegradedReasons, "missing_field")
				default:
					health, reason = HealthReachable, "nacos_state_ok"
				}
			}
			outcome.Health, outcome.Reason = health, reason
			if fingerprint.BodyTruncated {
				outcome.DegradedReasons = appendUniqueReasons(outcome.DegradedReasons, "body_truncated")
			}
			if fingerprint.HeadersTruncated {
				outcome.DegradedReasons = appendUniqueReasons(outcome.DegradedReasons, "headers_truncated")
			}
			return outcome
		}
		if strings.Contains(strings.ToLower(fingerprint.Headers.ContentType), "json") || looksLikeJSON(body) {
			jsonErr, malformed := detectJSONError(body)
			fingerprint.JSONError = jsonErr
			fingerprint.MalformedJSON = malformed
		}
		fingerprint.Signals = detectHTTPSignals(fingerprint.Headers.ContentType, body)
		health, reason := classifyHTTPResponse(resp.StatusCode, fingerprint.Headers, fingerprint.Signals, fingerprint.JSONError, fingerprint.MalformedJSON)
		outcome := baseHTTPOutcome(mode, parts, health, reason)
		outcome.Reachable = true
		outcome.Fingerprint = map[string]any{"http": fingerprint}
		if fingerprint.BodyTruncated {
			outcome.DegradedReasons = appendUniqueReasons(outcome.DegradedReasons, "body_truncated")
		}
		if fingerprint.HeadersTruncated {
			outcome.DegradedReasons = appendUniqueReasons(outcome.DegradedReasons, "headers_truncated")
		}
		return outcome
	}
}

func sha256Sum(raw []byte) []byte {
	sum := sha256.Sum256(raw)
	return sum[:]
}

func sameRedirectHost(current, next *url.URL) bool {
	if !strings.EqualFold(current.Hostname(), next.Hostname()) {
		return false
	}
	return effectiveURLPort(current) == effectiveURLPort(next)
}

func effectiveURLPort(value *url.URL) string {
	if port := value.Port(); port != "" {
		return port
	}
	if strings.EqualFold(value.Scheme, "https") {
		return "443"
	}
	return "80"
}

func isRedirectStatus(status int) bool {
	switch status {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther, http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		return true
	default:
		return false
	}
}

func sanitizeRedirectPath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return "/"
	}
	path = strings.SplitN(path, "?", 2)[0]
	path = strings.SplitN(path, "#", 2)[0]
	var builder strings.Builder
	for _, r := range path {
		if r < 0x20 || r == 0x7f {
			continue
		}
		builder.WriteRune(r)
		if builder.Len() >= 160 {
			break
		}
	}
	if builder.Len() == 0 || builder.String()[0] != '/' {
		return "/" + builder.String()
	}
	return builder.String()
}

func isSSOLocation(path, rawLocation string) bool {
	lower := strings.ToLower(path + " " + rawLocation)
	for _, marker := range []string{"sso", "/login", "/oauth", "/oidc", "/saml", "/cas", "auth", "keycloak"} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

func summarizeHeaders(header http.Header) HeaderSummary {
	summary := HeaderSummary{
		Server:                 sanitizeOneLine(header.Get("Server"), 100),
		ContentType:            sanitizeMediaType(header.Get("Content-Type")),
		PoweredBy:              sanitizeOneLine(header.Get("X-Powered-By"), 80),
		WWWAuthenticatePresent: header.Get("WWW-Authenticate") != "",
	}
	return summary
}

func headerPresent(header http.Header, name string) bool {
	_, ok := header[http.CanonicalHeaderKey(name)]
	return ok
}

func summarizeSecurityHeaders(header http.Header) SecurityHeaders {
	return SecurityHeaders{
		HSTS:                headerPresent(header, "Strict-Transport-Security"),
		CSP:                 headerPresent(header, "Content-Security-Policy"),
		XFrameOptions:       headerPresent(header, "X-Frame-Options"),
		XContentTypeOptions: headerPresent(header, "X-Content-Type-Options"),
		ReferrerPolicy:      headerPresent(header, "Referrer-Policy"),
		PermissionsPolicy:   headerPresent(header, "Permissions-Policy"),
	}
}

func tlsInfo(state *tls.ConnectionState) *TLSInfo {
	if state == nil {
		return nil
	}
	return &TLSInfo{Enabled: true, Version: tls.VersionName(state.Version), CipherSuite: tls.CipherSuiteName(state.CipherSuite)}
}

func classifyHTTPError(ctx context.Context, err error) (string, string) {
	switch {
	case errors.Is(err, errCertPinMismatch):
		return HealthIncompatible, "tls_pin_mismatch"
	case errors.Is(err, errTimeout), errors.Is(err, context.DeadlineExceeded), errors.Is(ctx.Err(), context.DeadlineExceeded):
		return HealthTimeout, "timeout"
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return HealthTimeout, "timeout"
	}
	if errors.Is(err, context.Canceled) {
		return HealthTimeout, "timeout"
	}
	var unknownAuthority x509.UnknownAuthorityError
	var hostnameErr x509.HostnameError
	var certInvalid x509.CertificateInvalidError
	if errors.As(err, &unknownAuthority) || errors.As(err, &hostnameErr) || errors.As(err, &certInvalid) {
		return HealthIncompatible, "tls_verification_failed"
	}
	var recordErr tls.RecordHeaderError
	if errors.As(err, &recordErr) {
		return HealthIncompatible, "tls_handshake_failed"
	}
	lower := strings.ToLower(err.Error())
	switch {
	case strings.Contains(lower, "x509:") || strings.Contains(lower, "tls: "):
		return HealthIncompatible, "tls_handshake_failed"
	case strings.Contains(lower, "malformed http"):
		return HealthIncompatible, "malformed_http_response"
	default:
		return HealthUnreachable, "connect_failed"
	}
}

func classifyHTTPResponse(status int, headers HeaderSummary, signals PageSignals, jsonError, malformedJSON bool) (string, string) {
	switch {
	case status == http.StatusUnauthorized:
		return HealthAuthRequired, "http_401"
	case status == http.StatusForbidden:
		return HealthAuthRequired, "http_403"
	case status == http.StatusProxyAuthRequired:
		return HealthAuthRequired, "http_407"
	case status == http.StatusMethodNotAllowed:
		return HealthIncompatible, "http_405"
	case status >= 500:
		return HealthDegraded, "http_server_error"
	case status == http.StatusNotFound:
		return HealthDegraded, "http_not_found"
	case status == http.StatusTooManyRequests:
		return HealthDegraded, "rate_limited"
	case status >= 400:
		return HealthDegraded, "http_client_error"
	case status >= 300:
		if signals.LoginForm {
			return HealthAuthRequired, "login_form"
		}
		if signals.SSO {
			return HealthAuthRequired, "sso_signal"
		}
		return HealthDegraded, "http_redirect_unfollowed"
	case status >= 100 && status < 200:
		return HealthDegraded, "http_informational"
	case signals.LoginForm:
		return HealthAuthRequired, "login_form"
	case signals.LoginPage:
		return HealthAuthRequired, "login_page"
	case signals.SSO:
		return HealthAuthRequired, "sso_signal"
	case signals.MFA:
		return HealthAuthRequired, "mfa_challenge"
	case headers.WWWAuthenticatePresent:
		return HealthAuthRequired, "www_authenticate"
	case jsonError:
		return HealthDegraded, "json_error_response"
	case malformedJSON:
		return HealthDegraded, "malformed_json_response"
	default:
		return HealthReachable, "http_ok"
	}
}

func looksLikeJSON(body []byte) bool {
	trimmed := strings.TrimSpace(string(body))
	return strings.HasPrefix(trimmed, "{")
}

func detectJSONError(body []byte) (bool, bool) {
	var object map[string]any
	if err := json.Unmarshal(body, &object); err != nil {
		return false, true
	}
	if value, ok := object["error"]; ok && truthy(value) {
		return true, false
	}
	if value, ok := object["errors"]; ok && truthy(value) {
		return true, false
	}
	if value, ok := object["success"]; ok {
		if flag, isBool := value.(bool); isBool && !flag {
			return true, false
		}
	}
	if value, ok := object["ok"]; ok {
		if flag, isBool := value.(bool); isBool && !flag {
			return true, false
		}
	}
	if value, ok := object["status"]; ok {
		if text, isString := value.(string); isString {
			switch strings.ToLower(strings.TrimSpace(text)) {
			case "error", "fail", "failed":
				return true, false
			}
		}
	}
	for _, key := range []string{"code", "statusCode", "status_code"} {
		if value, ok := object[key]; ok {
			if number, isNumber := value.(float64); isNumber && number >= 400 {
				return true, false
			}
		}
	}
	return false, false
}

func truthy(value any) bool {
	switch typed := value.(type) {
	case nil:
		return false
	case bool:
		return typed
	case string:
		return strings.TrimSpace(typed) != ""
	case float64:
		return typed != 0
	case []any:
		return len(typed) > 0
	case map[string]any:
		return len(typed) > 0
	default:
		return true
	}
}

func detectHTTPSignals(contentType string, body []byte) PageSignals {
	signals := PageSignals{}
	lower := strings.ToLower(string(body))
	isHTML := strings.Contains(contentType, "html") || strings.Contains(lower, "<html") || strings.Contains(lower, "<!doctype html") || strings.Contains(lower, "<form")
	if !isHTML {
		return signals
	}
	containsAny := func(markers ...string) bool {
		for _, marker := range markers {
			if strings.Contains(lower, marker) {
				return true
			}
		}
		return false
	}
	signals.LoginForm = containsAny(`type="password"`, `type='password'`, "type=password", `name="password"`, `id="password"`)
	signals.LoginPage = signals.LoginForm || containsAny("login", "sign in", "signin", "登录", "登入")
	signals.SSO = containsAny("single sign-on", "single sign on", "sso", "saml", "oauth", "oidc", "keycloak", "cas login", "单点登录")
	signals.MFA = containsAny("mfa", "multi-factor", "multi factor", "two-factor", "two factor", "2fa", "totp", "one-time password", "动态口令", "双因素", "验证码")
	frameworkMarkers := []struct {
		name    string
		markers []string
	}{
		{"vue", []string{"data-v-", "__vue__", "vue.runtime", "vue.min.js", "vue.global", "vue.js"}},
		{"react", []string{"data-reactroot", "react-dom", "react.production.min.js", "__react", "_reactrootcontainer"}},
		{"angular", []string{"ng-version=", "ng-app", "angular.min.js", "angular.js"}},
		{"jquery", []string{"jquery.min.js", "jquery.js", "jquery-"}},
		{"nextjs", []string{"__next_data__", "/_next/static/"}},
		{"bootstrap", []string{"bootstrap.min.css", "bootstrap.min.js", "bootstrap.css"}},
	}
	for _, framework := range frameworkMarkers {
		if containsAny(framework.markers...) {
			signals.FrontendFrameworks = append(signals.FrontendFrameworks, framework.name)
		}
	}
	return signals
}
