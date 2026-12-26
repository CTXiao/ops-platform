package backend

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	pathpkg "path"
	"regexp"
	"strings"
	"time"
)

// HTTPDoer is the injectable single-request HTTP surface used by RedfishClient.
type HTTPDoer interface {
	Do(request *http.Request) (*http.Response, error)
}

// RedfishLimits bounds every inventory run. Zero values use the defaults.
type RedfishLimits struct {
	Timeout          time.Duration
	TotalTimeout     time.Duration
	MaxResponseBytes int64
	MaxMembers       int
	MaxPages         int
	MaxRequests      int
}

const (
	defaultRedfishTimeout          = 10 * time.Second
	defaultRedfishTotalTimeout     = 60 * time.Second
	defaultRedfishMaxResponseBytes = int64(2 << 20)
	defaultRedfishMaxMembers       = 128
	defaultRedfishMaxPages         = 8
	defaultRedfishMaxRequests      = 256
)

func (l RedfishLimits) withDefaults() RedfishLimits {
	if l.Timeout <= 0 {
		l.Timeout = defaultRedfishTimeout
	}
	if l.TotalTimeout <= 0 {
		l.TotalTimeout = defaultRedfishTotalTimeout
	}
	if l.MaxResponseBytes <= 0 {
		l.MaxResponseBytes = defaultRedfishMaxResponseBytes
	}
	if l.MaxMembers <= 0 {
		l.MaxMembers = defaultRedfishMaxMembers
	}
	if l.MaxPages <= 0 {
		l.MaxPages = defaultRedfishMaxPages
	}
	if l.MaxRequests <= 0 {
		l.MaxRequests = defaultRedfishMaxRequests
	}
	return l
}

// RedfishClientOptions configures one target-scoped client. Header is the
// in-memory only authorization boundary (for example a Basic header resolved
// from request.Credentials); it is never serialized, logged or placed in output.
// No inline password, token or username field exists on this type.
type RedfishClientOptions struct {
	BaseURL   string
	TLS       *RedfishTLSConfig
	Header    http.Header
	Doer      HTTPDoer
	Transport http.RoundTripper
	Limits    RedfishLimits
}

// RedfishClient is a GET-only, same-origin, path-whitelisted Redfish client.
type RedfishClient struct {
	base        *url.URL
	origin      string
	serviceRoot string
	rootPath    string
	doer        HTTPDoer
	header      http.Header
	limits      RedfishLimits
	requests    int
}

var (
	errRedfishMethodNotAllowed    = errors.New("redfish: only GET requests are permitted")
	errRedfishPinnedCertMismatch  = errors.New("redfish: server certificate does not match the pinned certificate")
	errRedfishFingerprintMismatch = errors.New("redfish: server certificate fingerprint does not match the pin")
	errRedfishNoPeerCertificate   = errors.New("redfish: TLS peer presented no certificate")
)

// redfishAllowedPatterns is the explicit read-only whitelist relative to the
// Redfish service root. Action/target/session/account/task paths are absent on
// purpose. IDs are single path segments; validated links never contain dot
// segments, encoded separators or backslashes.
var redfishAllowedPatterns = []*regexp.Regexp{
	regexp.MustCompile(`^/(Managers|Systems|Chassis)$`),
	regexp.MustCompile(`^/Managers/[^/]+$`),
	regexp.MustCompile(`^/Managers/[^/]+/(EthernetInterfaces|NetworkProtocol|SerialInterfaces|LogServices)$`),
	regexp.MustCompile(`^/Managers/[^/]+/(EthernetInterfaces|SerialInterfaces|LogServices)/[^/]+$`),
	regexp.MustCompile(`^/Systems/[^/]+$`),
	regexp.MustCompile(`^/Systems/[^/]+/(Processors|Memory|Storage|EthernetInterfaces|NetworkInterfaces|SimpleStorage|Bios|LogServices)$`),
	regexp.MustCompile(`^/Systems/[^/]+/(Processors|Memory|Storage|SimpleStorage|EthernetInterfaces|NetworkInterfaces|LogServices)/[^/]+$`),
	regexp.MustCompile(`^/Systems/[^/]+/Storage/[^/]+/Drives/[^/]+$`),
	regexp.MustCompile(`^/Chassis/[^/]+$`),
	regexp.MustCompile(`^/Chassis/[^/]+/(Power|Thermal|Sensors|NetworkAdapters|PCIeDevices|Drives|LogServices)$`),
	regexp.MustCompile(`^/Chassis/[^/]+/(Power|Thermal|Sensors|NetworkAdapters|PCIeDevices|Drives|LogServices)/[^/]+$`),
	regexp.MustCompile(`^/UpdateService$`),
	regexp.MustCompile(`^/UpdateService/(FirmwareInventory|SoftwareInventory)$`),
	regexp.MustCompile(`^/UpdateService/(FirmwareInventory|SoftwareInventory)/[^/]+$`),
}

func redfishOrigin(u *url.URL) string   { return u.Scheme + "://" + u.Host }
func redfishRootPath(u *url.URL) string { return strings.TrimRight(u.Path, "/") }

// resolveRedfishBaseURL accepts an explicit HTTPS base URL or a target host
// (or URL). It rejects userinfo, query strings, fragments, plaintext HTTP and
// ambiguous encoded or dot-segment paths. An empty path means /redfish/v1.
func resolveRedfishBaseURL(baseURL, target string) (*url.URL, error) {
	raw := strings.TrimSpace(baseURL)
	if raw == "" {
		trimmedTarget := strings.TrimSpace(target)
		if trimmedTarget == "" {
			return nil, errors.New("redfish: base_url or target is required")
		}
		if strings.Contains(trimmedTarget, "://") {
			raw = trimmedTarget
		} else {
			raw = "https://" + trimmedTarget
		}
	}
	if raw == "" || strings.ContainsAny(raw, " \t\r\n\\") {
		return nil, errors.New("redfish: invalid base URL")
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed == nil || parsed.Opaque != "" || parsed.User != nil || parsed.RawPath != "" {
		return nil, errors.New("redfish: invalid base URL")
	}
	if !strings.EqualFold(parsed.Scheme, "https") || parsed.Host == "" || parsed.Hostname() == "" {
		return nil, errors.New("redfish: base URL must be an absolute HTTPS URL")
	}
	if parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" || parsed.RawFragment != "" {
		return nil, errors.New("redfish: base URL must not contain query or fragment")
	}
	rawPath := parsed.Path
	if rawPath == "" || rawPath == "/" {
		rawPath = "/redfish/v1"
	} else {
		if strings.Contains(rawPath, "%") || strings.Contains(rawPath, "//") {
			return nil, errors.New("redfish: invalid base URL path")
		}
		trimmed := strings.TrimRight(rawPath, "/")
		if trimmed == "" {
			return nil, errors.New("redfish: invalid base URL path")
		}
		for _, segment := range strings.Split(trimmed, "/") {
			if segment == "." || segment == ".." {
				return nil, errors.New("redfish: invalid base URL path")
			}
		}
		if pathpkg.Clean(trimmed) != trimmed {
			return nil, errors.New("redfish: invalid base URL path")
		}
		rawPath = trimmed
	}
	return &url.URL{Scheme: "https", Host: parsed.Host, Path: rawPath}, nil
}

// NewRedfishClient validates the target and builds the strict TLS, GET-only
// transport. TLS compatibility only applies to this one target/client.
func NewRedfishClient(options RedfishClientOptions) (*RedfishClient, error) {
	base, err := resolveRedfishBaseURL(options.BaseURL, "")
	if err != nil {
		return nil, newRedfishError(RedfishCodeInvalidInput, "", 0, "redfish base_url/target is invalid or not HTTPS", nil)
	}
	tlsConfig, tlsErr := buildRedfishTLSConfig(base, options.TLS)
	if tlsErr != nil {
		return nil, newRedfishError(RedfishCodeInvalidInput, "", 0, "redfish TLS configuration is invalid", nil)
	}
	header := make(http.Header)
	for key, values := range options.Header {
		for _, value := range values {
			header.Add(key, value)
		}
	}
	noRedirect := func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	var doer HTTPDoer
	switch {
	case options.Doer != nil:
		doer = getOnlyDoer{next: options.Doer}
	case options.Transport != nil:
		doer = &http.Client{Transport: getOnlyRoundTripper{next: options.Transport}, CheckRedirect: noRedirect}
	default:
		transport, ok := http.DefaultTransport.(*http.Transport)
		if !ok {
			return nil, newRedfishError(RedfishCodeInvalidInput, "", 0, "redfish default transport is unavailable", nil)
		}
		cloned := transport.Clone()
		cloned.TLSClientConfig = tlsConfig
		cloned.ForceAttemptHTTP2 = false
		doer = &http.Client{Transport: getOnlyRoundTripper{next: cloned}, CheckRedirect: noRedirect}
	}
	root := redfishRootPath(base)
	return &RedfishClient{
		base:        base,
		origin:      redfishOrigin(base),
		serviceRoot: root,
		rootPath:    root + "/",
		doer:        doer,
		header:      header,
		limits:      options.Limits.withDefaults(),
	}, nil
}

func buildRedfishTLSConfig(base *url.URL, input *RedfishTLSConfig) (*tls.Config, error) {
	config := &tls.Config{
		MinVersion: tls.VersionTLS12,
		ServerName: base.Hostname(),
	}
	if config.ServerName == "" {
		return nil, errors.New("redfish: TLS server name is empty")
	}
	if input == nil {
		return config, nil
	}
	if serverName := strings.TrimSpace(input.ServerName); serverName != "" {
		if strings.ContainsAny(serverName, " \t\r\n/:\\") {
			return nil, errors.New("redfish: invalid TLS server name")
		}
		config.ServerName = serverName
	}
	switch strings.ToLower(strings.TrimSpace(input.MinVersion)) {
	case "", "1.2":
		config.MinVersion = tls.VersionTLS12
	case "1.3":
		config.MinVersion = tls.VersionTLS13
	case "1.0":
		// Explicit per-target legacy compatibility for old BMC firmware.
		config.MinVersion = tls.VersionTLS10
	case "1.1":
		config.MinVersion = tls.VersionTLS11
	default:
		return nil, errors.New("redfish: unsupported TLS minimum version")
	}

	var caPool *x509.CertPool
	if strings.TrimSpace(input.CAPEM) != "" {
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM([]byte(input.CAPEM)) {
			return nil, errors.New("redfish: invalid CA PEM")
		}
		caPool = pool
	}

	var pinnedCerts []*x509.Certificate
	if strings.TrimSpace(input.PinnedCertPEM) != "" {
		pems := []byte(input.PinnedCertPEM)
		for {
			block, rest := pem.Decode(pems)
			if block == nil {
				break
			}
			pems = rest
			if block.Type != "CERTIFICATE" {
				continue
			}
			cert, parseErr := x509.ParseCertificate(block.Bytes)
			if parseErr != nil {
				return nil, errors.New("redfish: invalid pinned certificate PEM")
			}
			pinnedCerts = append(pinnedCerts, cert)
		}
		if len(pinnedCerts) == 0 {
			return nil, errors.New("redfish: pinned certificate PEM contains no certificate")
		}
	}

	var fingerprintPins [][]byte
	for _, rawPin := range input.PinnedCertSHA256 {
		cleaned := strings.ToLower(strings.TrimSpace(rawPin))
		cleaned = strings.NewReplacer(":", "", " ", "", "-", "").Replace(cleaned)
		if cleaned == "" {
			continue
		}
		decoded, decodeErr := hex.DecodeString(cleaned)
		if decodeErr != nil || len(decoded) != sha256.Size {
			return nil, errors.New("redfish: invalid certificate SHA-256 pin")
		}
		fingerprintPins = append(fingerprintPins, decoded)
	}

	// Pinned leaf certificates act as the trust anchor only for this client,
	// and the leaf must match one pinned certificate byte-for-byte. When an
	// explicit CA is also supplied it remains the chain anchor and the leaf is
	// additionally pinned. Certificate verification is never disabled.
	switch {
	case caPool != nil:
		config.RootCAs = caPool
	case len(pinnedCerts) > 0:
		pool := x509.NewCertPool()
		for _, cert := range pinnedCerts {
			pool.AddCert(cert)
		}
		config.RootCAs = pool
	}

	var verify func(tls.ConnectionState) error
	if len(pinnedCerts) > 0 {
		pins := pinnedCerts
		verify = func(state tls.ConnectionState) error {
			if len(state.PeerCertificates) == 0 {
				return errRedfishNoPeerCertificate
			}
			leaf := state.PeerCertificates[0].Raw
			for _, pinned := range pins {
				if bytes.Equal(leaf, pinned.Raw) {
					return nil
				}
			}
			return errRedfishPinnedCertMismatch
		}
	}
	if len(fingerprintPins) > 0 {
		previous := verify
		pins := fingerprintPins
		verify = func(state tls.ConnectionState) error {
			if previous != nil {
				if err := previous(state); err != nil {
					return err
				}
			}
			if len(state.PeerCertificates) == 0 {
				return errRedfishNoPeerCertificate
			}
			sum := sha256.Sum256(state.PeerCertificates[0].Raw)
			for _, pin := range pins {
				if bytes.Equal(sum[:], pin) {
					return nil
				}
			}
			return errRedfishFingerprintMismatch
		}
	}
	if verify != nil {
		config.VerifyConnection = verify
	}
	return config, nil
}

type getOnlyDoer struct{ next HTTPDoer }

func (g getOnlyDoer) Do(request *http.Request) (*http.Response, error) {
	if request == nil || request.Method != http.MethodGet {
		return nil, errRedfishMethodNotAllowed
	}
	return g.next.Do(request)
}

type getOnlyRoundTripper struct{ next http.RoundTripper }

func (g getOnlyRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	if request == nil || request.Method != http.MethodGet {
		return nil, errRedfishMethodNotAllowed
	}
	return g.next.RoundTrip(request)
}

type redfishResolvedLink struct {
	resourcePath string
	requestURL   string
}

func redfishPathAllowed(serviceRoot, canonicalPath string) bool {
	if canonicalPath == serviceRoot {
		return true
	}
	if !strings.HasPrefix(canonicalPath, serviceRoot+"/") {
		return false
	}
	suffix := strings.TrimPrefix(canonicalPath, serviceRoot)
	for _, pattern := range redfishAllowedPatterns {
		if pattern.MatchString(suffix) {
			return true
		}
	}
	return false
}

// resolveLink validates a same-origin, whitelisted GET link. Rejection errors
// deliberately carry no raw link so attacker-controlled text never reaches
// issues, evidence or error strings.
func (c *RedfishClient) resolveLink(link string) (redfishResolvedLink, *RedfishError) {
	link = strings.TrimSpace(link)
	if link == "" {
		return redfishResolvedLink{}, newRedfishError(RedfishCodeLinkNotAllowed, "", 0, "redfish link is empty", nil)
	}
	if len(link) > 2048 || strings.ContainsAny(link, " \t\r\n\\#") || strings.Contains(link, "\x00") {
		return redfishResolvedLink{}, newRedfishError(RedfishCodeLinkNotAllowed, "", 0, "redfish link is malformed", nil)
	}
	lowered := strings.ToLower(link)
	if strings.Contains(lowered, "%2f") || strings.Contains(lowered, "%5c") || strings.Contains(lowered, "%2e") {
		return redfishResolvedLink{}, newRedfishError(RedfishCodeLinkNotAllowed, "", 0, "redfish link uses an encoded separator", nil)
	}
	parsed, err := url.Parse(link)
	if err != nil || parsed == nil || parsed.Opaque != "" {
		return redfishResolvedLink{}, newRedfishError(RedfishCodeLinkNotAllowed, "", 0, "redfish link is malformed", nil)
	}
	if parsed.User != nil || parsed.Fragment != "" || parsed.RawFragment != "" {
		return redfishResolvedLink{}, newRedfishError(RedfishCodeLinkNotAllowed, "", 0, "redfish link contains userinfo or fragment", nil)
	}
	if parsed.Scheme != "" || parsed.Host != "" {
		if parsed.Scheme != "https" || !strings.EqualFold(parsed.Host, c.base.Host) {
			return redfishResolvedLink{}, newRedfishError(RedfishCodeOriginNotAllowed, "", 0, "redfish link is not same-origin", nil)
		}
	} else if !strings.HasPrefix(link, "/") {
		return redfishResolvedLink{}, newRedfishError(RedfishCodeLinkNotAllowed, "", 0, "redfish link is not an absolute path", nil)
	}
	requestPath := parsed.Path
	if requestPath == "" || !strings.HasPrefix(requestPath, "/") || strings.Contains(requestPath, "//") || strings.ContainsAny(requestPath, "\\\x00") {
		return redfishResolvedLink{}, newRedfishError(RedfishCodeLinkNotAllowed, "", 0, "redfish link path is malformed", nil)
	}
	trimmed := strings.TrimRight(requestPath, "/")
	if trimmed == "" {
		trimmed = "/"
	}
	clean := pathpkg.Clean(requestPath)
	if clean != trimmed {
		return redfishResolvedLink{}, newRedfishError(RedfishCodeLinkNotAllowed, "", 0, "redfish link path contains traversal or dot segments", nil)
	}
	if !redfishPathAllowed(c.serviceRoot, clean) {
		return redfishResolvedLink{}, newRedfishError(RedfishCodePathNotAllowed, "", 0, "redfish link path is not in the read-only whitelist", nil)
	}
	requestURL := c.origin + requestPath
	if parsed.RawQuery != "" {
		requestURL += "?" + parsed.RawQuery
	}
	return redfishResolvedLink{resourcePath: clean, requestURL: requestURL}, nil
}

// get issues exactly one GET for a validated link, with per-request timeout,
// bounded body read and sanitized classification of every failure mode.
func (c *RedfishClient) get(ctx context.Context, link string) (string, []byte, *RedfishError) {
	resolved, linkErr := c.resolveLink(link)
	if linkErr != nil {
		return "", nil, linkErr
	}
	resource := resolved.resourcePath
	if c.requests >= c.limits.MaxRequests {
		return resource, nil, newRedfishError(RedfishCodeLimitExceeded, resource, 0, "redfish request budget exceeded", nil)
	}
	c.requests++
	requestCtx, cancel := context.WithTimeout(ctx, c.limits.Timeout)
	defer cancel()
	request, err := http.NewRequestWithContext(requestCtx, http.MethodGet, resolved.requestURL, nil)
	if err != nil {
		return resource, nil, newRedfishError(RedfishCodeLinkNotAllowed, "", 0, "redfish request URL is invalid", nil)
	}
	request.Header = c.header.Clone()
	if request.Header == nil {
		request.Header = make(http.Header)
	}
	if request.Header.Get("Accept") == "" {
		request.Header.Set("Accept", "application/json")
	}
	if request.Header.Get("User-Agent") == "" {
		request.Header.Set("User-Agent", "ops-platform-redfish-readonly/1.0")
	}
	response, err := c.doer.Do(request)
	if err != nil {
		return resource, nil, classifyRedfishTransportError(ctx, requestCtx, resource, err)
	}
	if response == nil || response.Body == nil {
		return resource, nil, newRedfishError(RedfishCodeTransport, resource, 0, "redfish transport returned no response", nil)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		code, message := redfishHTTPError(response.StatusCode)
		return resource, nil, newRedfishError(code, resource, response.StatusCode, message, nil)
	}
	body, readErr := io.ReadAll(io.LimitReader(response.Body, c.limits.MaxResponseBytes+1))
	if readErr != nil {
		return resource, nil, classifyRedfishTransportError(ctx, requestCtx, resource, readErr)
	}
	if int64(len(body)) > c.limits.MaxResponseBytes {
		return resource, nil, newRedfishError(RedfishCodeResponseTooLarge, resource, response.StatusCode, "redfish response exceeded the size limit", nil)
	}
	return resource, body, nil
}

func redfishHTTPError(status int) (string, string) {
	switch status {
	case http.StatusUnauthorized:
		return RedfishCodeUnauthorized, "BMC rejected the credential (HTTP 401)"
	case http.StatusForbidden:
		return RedfishCodeForbidden, "BMC denied access to the resource (HTTP 403)"
	case http.StatusNotFound:
		return RedfishCodeNotFound, "resource was not found on the BMC (HTTP 404)"
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther, http.StatusTemporaryRedirect, http.StatusPermanentRedirect, http.StatusMultipleChoices, http.StatusNotModified:
		return RedfishCodeRedirectBlocked, "redirect was not followed by the GET-only client"
	}
	switch {
	case status >= 500:
		return RedfishCodeServerError, "BMC returned a server error (HTTP 5xx)"
	case status >= 400:
		return RedfishCodeClientError, "BMC rejected the request (HTTP 4xx)"
	case status >= 300:
		return RedfishCodeRedirectBlocked, "redirect was not followed by the GET-only client"
	default:
		return RedfishCodeTransport, "unexpected HTTP status from BMC"
	}
}

func classifyRedfishTransportError(parent, request context.Context, resource string, err error) *RedfishError {
	if errors.Is(err, errRedfishPinnedCertMismatch) || errors.Is(err, errRedfishFingerprintMismatch) || errors.Is(err, errRedfishNoPeerCertificate) {
		return newRedfishError(RedfishCodeTLS, resource, 0, "TLS certificate does not match the configured pin", nil)
	}
	var verificationErr *tls.CertificateVerificationError
	if errors.As(err, &verificationErr) {
		return newRedfishError(RedfishCodeTLS, resource, 0, "TLS certificate verification failed", nil)
	}
	var unknownAuthority x509.UnknownAuthorityError
	if errors.As(err, &unknownAuthority) {
		return newRedfishError(RedfishCodeTLS, resource, 0, "TLS certificate is not trusted", nil)
	}
	var hostnameErr x509.HostnameError
	if errors.As(err, &hostnameErr) {
		return newRedfishError(RedfishCodeTLS, resource, 0, "TLS certificate does not match the target host", nil)
	}
	var invalidCert x509.CertificateInvalidError
	if errors.As(err, &invalidCert) {
		return newRedfishError(RedfishCodeTLS, resource, 0, "TLS certificate is invalid", nil)
	}
	var recordErr tls.RecordHeaderError
	if errors.As(err, &recordErr) {
		return newRedfishError(RedfishCodeTLS, resource, 0, "TLS handshake failed", nil)
	}
	var alertErr tls.AlertError
	if errors.As(err, &alertErr) {
		return newRedfishError(RedfishCodeTLS, resource, 0, "TLS handshake failed", nil)
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(request.Err(), context.DeadlineExceeded) || errors.Is(parent.Err(), context.DeadlineExceeded) {
		return newRedfishError(RedfishCodeTimeout, resource, 0, "redfish request timed out", context.DeadlineExceeded)
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return newRedfishError(RedfishCodeTimeout, resource, 0, "redfish request timed out", context.DeadlineExceeded)
	}
	if errors.Is(err, context.Canceled) || errors.Is(request.Err(), context.Canceled) || errors.Is(parent.Err(), context.Canceled) {
		return newRedfishError(RedfishCodeCanceled, resource, 0, "redfish request was canceled", context.Canceled)
	}
	if errors.Is(err, errRedfishMethodNotAllowed) {
		return newRedfishError(RedfishCodeTransport, resource, 0, "non-GET request rejected", nil)
	}
	return newRedfishError(RedfishCodeTransport, resource, 0, "redfish transport request failed", nil)
}
