package backend

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Doer is the injectable HTTP transport boundary. Production uses a client
// with redirect following disabled; tests inject synthetic handlers.
type Doer interface {
	Do(req *http.Request) (*http.Response, error)
}

// NewHTTPDoer returns a read-only friendly HTTP client that never follows
// redirects and carries no implicit credentials or cookies.
func NewHTTPDoer() Doer {
	return &http.Client{
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

type fetchResult struct {
	OK         bool
	Status     string
	HTTPStatus int
	Detail     string
	Body       []byte
}

type readOnlyClient struct {
	doer      Doer
	token     string
	projectID string
	maxBytes  int64
}

var allowedQueryKeys = map[string]bool{"limit": true, "marker": true}

// validateReadOnlyRequest is the final client-side guard. It only allows
// GET/HEAD, fixed query keys, no embedded URL credentials and the exact
// server-bound project header. Cross-project headers fail closed.
func validateReadOnlyRequest(req *http.Request, projectID string) error {
	if req == nil || req.URL == nil {
		return errors.New("invalid request")
	}
	if req.Method != http.MethodGet && req.Method != http.MethodHead {
		return errors.New("method not allowed")
	}
	if req.Body != nil {
		return errors.New("request body not allowed")
	}
	if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
		return errors.New("scheme not allowed")
	}
	if req.URL.Host == "" || req.URL.User != nil || req.URL.Fragment != "" {
		return errors.New("invalid target")
	}
	for key := range req.URL.Query() {
		if !allowedQueryKeys[key] {
			return errors.New("query key not allowed")
		}
	}
	for key := range req.Header {
		lower := strings.ToLower(key)
		if lower == "x-auth-all-projects" || lower == "x-openstack-all-projects" || lower == "x-all-projects" || lower == "all-projects" || lower == "all-tenants" {
			return errors.New("cross-project header not allowed")
		}
	}
	if req.Header.Get("X-Project-Id") != projectID {
		return errors.New("project header mismatch")
	}
	return nil
}

func (c *readOnlyClient) fetch(ctx context.Context, method, target string) fetchResult {
	if method != http.MethodGet && method != http.MethodHead {
		return fetchResult{Status: CapForbidden, Detail: "method_not_allowed"}
	}
	if ctx == nil {
		ctx = context.Background()
	}
	req, err := http.NewRequestWithContext(ctx, method, target, nil)
	if err != nil {
		return fetchResult{Status: CapUnsupported, Detail: "invalid_request"}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Project-Id", c.projectID)
	if c.token != "" {
		req.Header.Set("X-Auth-Token", c.token)
	}
	if err := validateReadOnlyRequest(req, c.projectID); err != nil {
		return fetchResult{Status: CapForbidden, Detail: "request_not_allowed"}
	}
	resp, err := c.doer.Do(req)
	if err != nil {
		return transportFailure(ctx, err)
	}
	if resp == nil {
		return fetchResult{Status: CapUnavailable, Detail: "empty_response"}
	}
	if resp.Body != nil {
		defer resp.Body.Close()
	}
	code := resp.StatusCode
	if code < 200 || code >= 300 {
		return fetchResult{Status: classifyHTTPStatus(code), HTTPStatus: code, Detail: "http_" + strconv.Itoa(code)}
	}
	if resp.Body == nil {
		return fetchResult{OK: true, Status: CapOK, HTTPStatus: code, Body: []byte{}}
	}
	limit := c.maxBytes
	if limit <= 0 {
		limit = defaultMaxResponseBytes
	}
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if readErr != nil {
		res := transportFailure(ctx, readErr)
		res.HTTPStatus = code
		return res
	}
	if int64(len(body)) > limit {
		return fetchResult{Status: CapDegraded, HTTPStatus: code, Detail: "response_too_large"}
	}
	return fetchResult{OK: true, Status: CapOK, HTTPStatus: code, Body: body}
}

func classifyHTTPStatus(code int) string {
	switch {
	case code == http.StatusUnauthorized:
		return CapUnauthorized
	case code == http.StatusForbidden:
		return CapForbidden
	case code == http.StatusNotFound || code == http.StatusMethodNotAllowed:
		return CapUnsupported
	case code == http.StatusRequestTimeout || code == http.StatusGatewayTimeout:
		return CapTimeout
	case code == http.StatusTooManyRequests:
		return CapUnavailable
	case code >= 300 && code < 400:
		return CapUnsupported
	case code >= 500:
		return CapUnavailable
	case code >= 400:
		return CapUnsupported
	default:
		return CapDegraded
	}
}

func transportFailure(ctx context.Context, err error) fetchResult {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fetchResult{Status: CapTimeout, Detail: "timeout"}
	}
	var netTimeout interface{ Timeout() bool }
	if errors.As(err, &netTimeout) && netTimeout.Timeout() {
		return fetchResult{Status: CapTimeout, Detail: "timeout"}
	}
	if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
		return fetchResult{Status: CapUnavailable, Detail: "cancelled"}
	}
	return fetchResult{Status: CapUnavailable, Detail: "transport_error"}
}

func parseBaseEndpoint(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("openstack: invalid endpoint reference")
	}
	copyURL := *u
	copyURL.Path = strings.TrimRight(copyURL.Path, "/")
	copyURL.RawPath = ""
	copyURL.RawQuery = ""
	copyURL.Fragment = ""
	return &copyURL, nil
}

func identityCatalogURL(endpoint *url.URL) *url.URL {
	u := *endpoint
	p := strings.TrimRight(u.Path, "/")
	if strings.HasSuffix(p, "/v3") {
		p += "/auth/catalog"
	} else {
		p += "/v3/auth/catalog"
	}
	u.Path = p
	u.RawPath = ""
	u.RawQuery = ""
	return &u
}

func identityVersionURL(endpoint *url.URL) *url.URL {
	u := *endpoint
	p := strings.TrimRight(u.Path, "/")
	if !strings.HasSuffix(p, "/v3") {
		p += "/v3"
	}
	u.Path = p
	u.RawPath = ""
	u.RawQuery = ""
	return &u
}

// serviceURL builds a fixed allowlisted service path. It never takes a path
// from user input; only well-known version segments and suffixes are appended.
func serviceURL(base *url.URL, version, suffix string) *url.URL {
	u := *base
	p := strings.TrimRight(u.Path, "/")
	marker := "/" + version
	switch {
	case strings.HasSuffix(p, marker):
		p += suffix
	case strings.Contains(p, marker+"/"):
		p += suffix
	default:
		p += marker + suffix
	}
	u.Path = p
	u.RawPath = ""
	u.RawQuery = ""
	u.Fragment = ""
	return &u
}

func serviceVersionURL(base *url.URL, version string) *url.URL {
	u := *base
	p := strings.TrimRight(u.Path, "/")
	marker := "/" + version
	if strings.HasSuffix(p, marker) {
		p = strings.TrimSuffix(p, marker)
	} else if idx := strings.Index(p, marker+"/"); idx >= 0 {
		p = p[:idx]
	}
	u.Path = p + "/"
	u.RawPath = ""
	u.RawQuery = ""
	u.Fragment = ""
	return &u
}

func masakariURL(base *url.URL, projectID, resource string) *url.URL {
	u := *base
	p := strings.TrimRight(u.Path, "/")
	escaped := url.PathEscape(projectID)
	switch {
	case strings.HasSuffix(p, "/v1"):
		p += "/" + escaped + "/" + resource
	case strings.Contains(p, "/v1/"):
		p += "/" + resource
	default:
		p += "/v1/" + escaped + "/" + resource
	}
	u.Path = p
	u.RawPath = ""
	u.RawQuery = ""
	u.Fragment = ""
	return &u
}
