package backend

import (
	"context"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

type fakeEndpointRegistry struct{ ids []string }

func (f *fakeEndpointRegistry) Register(id string, _ capapi.Handler) error {
	f.ids = append(f.ids, id)
	return nil
}

func fixedEndpointHandler(options ...Option) *Handler {
	base := []Option{WithNow(func() time.Time { return time.Date(2026, 12, 26, 1, 0, 0, 0, time.UTC) })}
	return NewHandler(append(base, options...)...)
}

func endpointOutput(t *testing.T, result capapi.Result) InspectOutput {
	t.Helper()
	output, ok := result.Output.(InspectOutput)
	if !ok {
		t.Fatalf("unexpected output type %T", result.Output)
	}
	return output
}

func endpointJSON(t *testing.T, result capapi.Result) string {
	t.Helper()
	encoded, err := json.Marshal(result.Output)
	if err != nil {
		t.Fatalf("marshal output: %v", err)
	}
	return string(encoded)
}

func endpointObject(t *testing.T, output InspectOutput) Object {
	t.Helper()
	if len(output.Objects) != 1 {
		t.Fatalf("objects = %d: %+v", len(output.Objects), output.Objects)
	}
	if output.Objects[0].Type != "service_endpoint" {
		t.Fatalf("object type = %q", output.Objects[0].Type)
	}
	return output.Objects[0]
}

func fingerprintSection(t *testing.T, object Object, section string) map[string]any {
	t.Helper()
	encoded, err := json.Marshal(object.Attributes["fingerprint"])
	if err != nil {
		t.Fatalf("marshal fingerprint: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("unmarshal fingerprint: %v", err)
	}
	value, ok := decoded[section].(map[string]any)
	if !ok {
		t.Fatalf("fingerprint section %q missing in %s", section, encoded)
	}
	return value
}

func handleEndpoint(t *testing.T, handler *Handler, input map[string]any) (capapi.Result, InspectOutput, Object) {
	t.Helper()
	raw, err := json.Marshal(input)
	if err != nil {
		t.Fatalf("marshal input: %v", err)
	}
	result, err := handler.Handle(context.Background(), capapi.Request{ExecutionID: "exec-endpoint", Input: raw})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	output := endpointOutput(t, result)
	object := endpointObject(t, output)
	return result, output, object
}

func TestRegisterEndpointInspectCapability(t *testing.T) {
	registry := &fakeEndpointRegistry{}
	if err := Register(capapi.Deps{}, registry); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if len(registry.ids) != 1 || registry.ids[0] != CapabilityInspect {
		t.Fatalf("registered = %v", registry.ids)
	}
}

func TestHTTPLoginPageFingerprintAndRedaction(t *testing.T) {
	var requests atomic.Int32
	var sawCookie, sawAuthorization atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		if request.Method != http.MethodGet {
			t.Errorf("unexpected method %s", request.Method)
		}
		if request.Header.Get("Cookie") != "" {
			sawCookie.Store(true)
		}
		if request.Header.Get("Authorization") != "" {
			sawAuthorization.Store(true)
		}
		writer.Header().Set("Server", "SyntheticPortal/9.9")
		writer.Header().Set("X-Powered-By", "SyntheticPortal")
		writer.Header().Set("Content-Type", "text/html; charset=utf-8")
		writer.Header().Set("Set-Cookie", "session=super-secret-cookie-value; HttpOnly")
		writer.Header().Set("X-Auth-Token", "secret-token-value")
		writer.Header().Set("Strict-Transport-Security", "max-age=123")
		writer.Header().Set("Content-Security-Policy", "default-src 'self'")
		writer.Header().Set("X-Frame-Options", "DENY")
		writer.Header().Set("X-Content-Type-Options", "nosniff")
		writer.Header().Set("Referrer-Policy", "no-referrer")
		writer.Header().Set("Permissions-Policy", "geolocation=()")
		_, _ = io.WriteString(writer, `<!doctype html><html><head><title>登录</title>`+
			`<script src="/static/react-dom.production.min.js"></script><script src="/static/vue.min.js"></script></head>`+
			`<body><form><input type="password" name="password"><button>Login</button>`+
			`<a href="/sso/login">单点登录</a><span>验证码</span></form><div data-v-123></div></body></html>`)
	}))
	defer server.Close()
	result, output, object := handleEndpoint(t, fixedEndpointHandler(), map[string]any{
		"mode": "http", "target": server.URL, "source_ref": "server:asset-1",
	})
	if output.CapabilityStatus.Status != "ok" || output.CapabilityStatus.Reason != "" {
		t.Fatalf("capability = %+v", output.CapabilityStatus)
	}
	if output.Mode != "http" || object.Labels["mode"] != "http" || object.Labels["protocol"] != "http" || object.Labels["port"] == "" || object.Labels["observed_at"] != "2026-12-26T01:00:00Z" {
		t.Fatalf("static labels = %+v", object.Labels)
	}
	if object.Attributes["health"] != HealthAuthRequired || object.Attributes["reason"] != "login_form" || object.Attributes["reachable"] != true {
		t.Fatalf("attributes = %+v", object.Attributes)
	}
	fp := fingerprintSection(t, object, "http")
	headers, _ := fp["headers"].(map[string]any)
	if headers["server"] != "SyntheticPortal/9.9" || headers["content_type"] != "text/html" || headers["powered_by"] != "SyntheticPortal" {
		t.Fatalf("headers = %+v", headers)
	}
	sec, _ := fp["security_headers"].(map[string]any)
	for _, key := range []string{"hsts_present", "csp_present", "x_frame_options_present", "x_content_type_options_present", "referrer_policy_present", "permissions_policy_present"} {
		if sec[key] != true {
			t.Fatalf("security header %s = %v", key, sec[key])
		}
	}
	signals, _ := fp["signals"].(map[string]any)
	if signals["login_form"] != true || signals["login_page"] != true || signals["sso"] != true || signals["mfa"] != true {
		t.Fatalf("signals = %+v", signals)
	}
	frameworks, _ := signals["frontend_frameworks"].([]any)
	joined := fmt.Sprint(frameworks)
	if !strings.Contains(joined, "vue") || !strings.Contains(joined, "react") {
		t.Fatalf("frameworks = %v", frameworks)
	}
	if requests.Load() != 1 || sawCookie.Load() || sawAuthorization.Load() {
		t.Fatalf("request guards failed: requests=%d cookie=%t auth=%t", requests.Load(), sawCookie.Load(), sawAuthorization.Load())
	}
	if len(output.Relations) != 1 || output.Relations[0].Kind != "service_has_endpoint" || output.Relations[0].SourceID != "server:asset-1" {
		t.Fatalf("relations = %+v", output.Relations)
	}
	if len(output.Evidence) != 1 || output.Evidence[0].Command != "HTTP GET" {
		t.Fatalf("evidence = %+v", output.Evidence)
	}
	rendered := endpointJSON(t, result)
	for _, forbidden := range []string{"127.0.0.1", server.URL, "super-secret-cookie-value", "secret-token-value", "secret", "<html", "<form", "单点登录", "Set-Cookie"} {
		if forbidden == "secret" && strings.Contains(rendered, "secret") {
			// no field should use the bare word secret; keep this strict.
			t.Fatalf("output leaked %q: %s", forbidden, rendered)
		}
		if forbidden != "secret" && strings.Contains(rendered, forbidden) {
			t.Fatalf("output leaked %q: %s", forbidden, rendered)
		}
	}
	if strings.Contains(endpointJSON(t, result), "super-secret-cookie-value") || strings.Contains(result.Summary, "super-secret-cookie-value") {
		t.Fatalf("summary leaked cookie")
	}
}

func TestHTTPReadonlyOKAndHEAD(t *testing.T) {
	var lastMethod atomic.Value
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		lastMethod.Store(request.Method)
		writer.Header().Set("Server", "synthetic-web/1.0")
		writer.Header().Set("Content-Type", "text/html")
		writer.Header().Set("Set-Cookie", "sid=should-not-be-stored")
		if request.Method == http.MethodGet {
			_, _ = io.WriteString(writer, "<html><body>service is healthy</body></html>")
		}
	}))
	defer server.Close()
	_, output, object := handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": server.URL})
	if object.Attributes["health"] != HealthReachable || object.Attributes["reason"] != "http_ok" || output.CapabilityStatus.Status != "ok" {
		t.Fatalf("GET result = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	fp := fingerprintSection(t, object, "http")
	if fp["status_code"] != float64(200) || fp["method"] != "GET" || fp["tls"] != nil {
		t.Fatalf("GET fingerprint = %+v", fp)
	}
	headers, _ := fp["headers"].(map[string]any)
	if headers["server"] != "synthetic-web/1.0" {
		t.Fatalf("headers = %+v", headers)
	}
	if strings.Contains(endpointJSON(t, capapi.Result{Output: output}), "should-not-be-stored") {
		t.Fatalf("cookie leaked")
	}
	_, output, object = handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": server.URL, "method": "HEAD"})
	if object.Attributes["health"] != HealthReachable || object.Attributes["reason"] != "http_ok" || lastMethod.Load() != http.MethodHead {
		t.Fatalf("HEAD result = %+v method=%v", object.Attributes, lastMethod.Load())
	}
	fp = fingerprintSection(t, object, "http")
	if fp["method"] != "HEAD" || fp["body_bytes_read"] != float64(0) {
		t.Fatalf("HEAD fingerprint = %+v", fp)
	}
	if requests.Load() != 2 {
		t.Fatalf("requests = %d", requests.Load())
	}
}

func TestHTTPMethodWhitelistSendsNoWriteRequests(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		_, _ = io.WriteString(writer, "ok")
	}))
	defer server.Close()
	for _, method := range []string{"POST", "PUT", "PATCH", "DELETE", "OPTIONS", "TRACE", "CONNECT", "PROPFIND", "JUNK"} {
		result, output, object := handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": server.URL, "method": method})
		if object.Attributes["health"] != HealthUnsupported || object.Attributes["reason"] != "method_not_allowed" {
			t.Fatalf("method %s attributes = %+v", method, object.Attributes)
		}
		if object.Attributes["reachable"] != false || output.CapabilityStatus.Status != "unavailable" || output.CapabilityStatus.Reason != "method_not_allowed" {
			t.Fatalf("method %s capability = %+v attrs=%+v", method, output.CapabilityStatus, object.Attributes)
		}
		if strings.Contains(endpointJSON(t, result), server.URL) {
			t.Fatalf("method %s leaked target URL", method)
		}
	}
	if requests.Load() != 0 {
		t.Fatalf("write/unapproved methods must not reach the server, requests=%d", requests.Load())
	}
}

func TestHTTPSSORedirectCrossHostNotFollowed(t *testing.T) {
	var otherHits atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		otherHits.Add(1)
		_, _ = io.WriteString(writer, "<html><form><input type=password></form></html>")
	}))
	defer other.Close()
	var entryHits atomic.Int32
	mode := "sso"
	entry := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		entryHits.Add(1)
		writer.Header().Set("Set-Cookie", "redirect-cookie=super-secret")
		if mode == "sso" {
			writer.Header().Set("Location", other.URL+"/sso/login?token=super-secret-redirect-token#frag")
		} else {
			writer.Header().Set("Location", other.URL+"/landing?token=super-secret-redirect-token")
		}
		writer.WriteHeader(http.StatusFound)
	}))
	defer entry.Close()
	result, output, object := handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": entry.URL})
	if object.Attributes["health"] != HealthAuthRequired || object.Attributes["reason"] != "sso_redirect" || object.Attributes["reachable"] != true || output.CapabilityStatus.Status != "ok" {
		t.Fatalf("SSO attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	fp := fingerprintSection(t, object, "http")
	redirects, _ := fp["redirects"].([]any)
	if len(redirects) != 1 {
		t.Fatalf("redirects = %+v", redirects)
	}
	first, _ := redirects[0].(map[string]any)
	if first["status"] != float64(302) || first["path"] != "/sso/login" || first["same_host"] != false {
		t.Fatalf("redirect summary = %+v", first)
	}
	if entryHits.Load() != 1 || otherHits.Load() != 0 {
		t.Fatalf("redirect followed across host: entry=%d other=%d", entryHits.Load(), otherHits.Load())
	}
	rendered := endpointJSON(t, result)
	for _, forbidden := range []string{"127.0.0.1", other.URL, entry.URL, "super-secret-redirect-token", "?token", "#frag", "redirect-cookie", "Location"} {
		if strings.Contains(rendered, forbidden) {
			t.Fatalf("SSO output leaked %q: %s", forbidden, rendered)
		}
	}

	mode = "plain"
	_, output, object = handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": entry.URL})
	if object.Attributes["health"] != HealthDegraded || object.Attributes["reason"] != "cross_host_redirect" || output.CapabilityStatus.Status != "degraded" {
		t.Fatalf("cross-host attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	if otherHits.Load() != 0 {
		t.Fatalf("cross-host redirect must never be requested, other hits=%d", otherHits.Load())
	}
}

func TestHTTPSameHostRedirectLoopAndLimits(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/":
			http.Redirect(writer, request, "/login", http.StatusFound)
		case "/login":
			writer.Header().Set("Content-Type", "text/html")
			_, _ = io.WriteString(writer, `<html><body><form><input type="password"></form></body></html>`)
		case "/loop":
			http.Redirect(writer, request, "/loop", http.StatusFound)
		case "/chain":
			http.Redirect(writer, request, "/chain2", http.StatusFound)
		case "/chain2":
			http.Redirect(writer, request, "/chain3", http.StatusFound)
		case "/chain3":
			_, _ = io.WriteString(writer, "ok")
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()
	result, output, object := handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": server.URL})
	if object.Attributes["health"] != HealthAuthRequired || object.Attributes["reason"] != "login_form" || output.CapabilityStatus.Status != "ok" {
		t.Fatalf("same-host attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	fp := fingerprintSection(t, object, "http")
	redirects, _ := fp["redirects"].([]any)
	if len(redirects) != 1 {
		t.Fatalf("same-host redirects = %+v", redirects)
	}
	step, _ := redirects[0].(map[string]any)
	if step["path"] != "/login" || step["same_host"] != true {
		t.Fatalf("same-host step = %+v", step)
	}
	if strings.Contains(endpointJSON(t, result), server.URL) || strings.Contains(endpointJSON(t, result), "127.0.0.1") {
		t.Fatalf("same-host output leaked URL")
	}

	_, output, object = handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": server.URL + "/loop"})
	if object.Attributes["health"] != HealthDegraded || object.Attributes["reason"] != "redirect_loop" || output.CapabilityStatus.Status != "degraded" {
		t.Fatalf("loop attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}

	_, output, object = handleEndpoint(t, fixedEndpointHandler(WithHTTPMaxRedirects(1)), map[string]any{"mode": "http", "target": server.URL + "/chain"})
	if object.Attributes["health"] != HealthDegraded || object.Attributes["reason"] != "too_many_redirects" || output.CapabilityStatus.Status != "degraded" {
		t.Fatalf("limit attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	fp = fingerprintSection(t, object, "http")
	redirects, _ = fp["redirects"].([]any)
	if len(redirects) != 2 {
		t.Fatalf("bounded redirects = %+v", redirects)
	}
}

func TestHTTPJSONErrorAndMalformedClassification(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		writer.Header().Set("Set-Cookie", "json-cookie=super-secret-json-cookie")
		switch request.URL.Path {
		case "/jsonerr":
			_, _ = io.WriteString(writer, `{"error":"secret-business-detail","code":500}`)
		case "/jsonok":
			_, _ = io.WriteString(writer, `{"code":200,"data":{"login":true}}`)
		case "/badjson":
			_, _ = io.WriteString(writer, `{"broken":`)
		case "/500":
			writer.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(writer, `{"error":"db down secret"}`)
		case "/401":
			writer.Header().Set("WWW-Authenticate", "Bearer realm=secret-realm")
			writer.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(writer, `{"error":"unauthorized secret"}`)
		}
	}))
	defer server.Close()
	result, output, object := handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": server.URL + "/jsonerr"})
	if object.Attributes["health"] != HealthDegraded || object.Attributes["reason"] != "json_error_response" || output.CapabilityStatus.Status != "degraded" {
		t.Fatalf("json error attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	fp := fingerprintSection(t, object, "http")
	if fp["json_error"] != true {
		t.Fatalf("json_error = %v", fp["json_error"])
	}
	rendered := endpointJSON(t, result)
	for _, forbidden := range []string{"secret-business-detail", "json-cookie", "super-secret-json-cookie", "WWW-Authenticate", rawBodyMarker()} {
		if forbidden != "" && strings.Contains(rendered, forbidden) {
			t.Fatalf("json error output leaked %q: %s", forbidden, rendered)
		}
	}

	_, output, object = handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": server.URL + "/jsonok"})
	if object.Attributes["health"] != HealthReachable || object.Attributes["reason"] != "http_ok" || output.CapabilityStatus.Status != "ok" {
		t.Fatalf("json ok attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	fp = fingerprintSection(t, object, "http")
	signals, _ := fp["signals"].(map[string]any)
	if signals["login_form"] != false || signals["login_page"] != false {
		t.Fatalf("JSON must not be treated as an HTML login page: %+v", signals)
	}

	_, output, object = handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": server.URL + "/badjson"})
	if object.Attributes["health"] != HealthDegraded || object.Attributes["reason"] != "malformed_json_response" || output.CapabilityStatus.Status != "degraded" {
		t.Fatalf("bad json attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	fp = fingerprintSection(t, object, "http")
	if fp["malformed_json"] != true {
		t.Fatalf("malformed_json = %v", fp["malformed_json"])
	}

	_, output, object = handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": server.URL + "/500"})
	if object.Attributes["health"] != HealthDegraded || object.Attributes["reason"] != "http_server_error" || output.CapabilityStatus.Status != "degraded" {
		t.Fatalf("500 attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	if strings.Contains(endpointJSON(t, capapi.Result{Output: output}), "db down secret") {
		t.Fatalf("500 body leaked")
	}

	_, output, object = handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": server.URL + "/401"})
	if object.Attributes["health"] != HealthAuthRequired || object.Attributes["reason"] != "http_401" || output.CapabilityStatus.Status != "ok" {
		t.Fatalf("401 attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	if strings.Contains(endpointJSON(t, capapi.Result{Output: output}), "secret-realm") || strings.Contains(endpointJSON(t, capapi.Result{Output: output}), "unauthorized secret") {
		t.Fatalf("401 leaked auth header or body")
	}
}

func rawBodyMarker() string { return "\"error\":" }

type trackingTransport struct {
	base   http.RoundTripper
	closed atomic.Int32
}

func (t *trackingTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if t.base == nil {
		t.base = http.DefaultTransport
	}
	return t.base.RoundTrip(request)
}

func (t *trackingTransport) CloseIdleConnections() { t.closed.Add(1) }

func TestHTTPTimeoutUnreachableMalformedAndResourceRelease(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		select {
		case <-request.Context().Done():
		case <-time.After(300 * time.Millisecond):
		}
		_, _ = io.WriteString(writer, "late")
	}))
	defer slow.Close()
	started := time.Now()
	result, output, object := handleEndpoint(t, fixedEndpointHandler(WithTimeout(40*time.Millisecond)), map[string]any{"mode": "http", "target": slow.URL})
	elapsed := time.Since(started)
	if object.Attributes["health"] != HealthTimeout || object.Attributes["reason"] != "timeout" || object.Attributes["reachable"] != false {
		t.Fatalf("timeout attributes = %+v", object.Attributes)
	}
	if output.CapabilityStatus.Status != "unavailable" || output.CapabilityStatus.Reason != "timeout" {
		t.Fatalf("timeout capability = %+v", output.CapabilityStatus)
	}
	if elapsed > 250*time.Millisecond {
		t.Fatalf("timeout was not bounded: %v", elapsed)
	}
	if strings.Contains(endpointJSON(t, result), "127.0.0.1") || strings.Contains(endpointJSON(t, result), slow.URL) {
		t.Fatalf("timeout output leaked address")
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	closedAddr := listener.Addr().String()
	_ = listener.Close()
	result, output, object = handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": "http://" + closedAddr + "/"})
	if object.Attributes["health"] != HealthUnreachable || object.Attributes["reason"] != "connect_failed" || output.CapabilityStatus.Status != "unavailable" || output.CapabilityStatus.Reason != "connect_failed" {
		t.Fatalf("unreachable attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	if strings.Contains(endpointJSON(t, result), closedAddr) || strings.Contains(endpointJSON(t, result), "127.0.0.1") {
		t.Fatalf("unreachable output leaked address")
	}

	rawListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("raw listen: %v", err)
	}
	defer rawListener.Close()
	go func() {
		conn, acceptErr := rawListener.Accept()
		if acceptErr != nil {
			return
		}
		defer conn.Close()
		_, _ = conn.Write([]byte("not-http-garbage\r\n\r\n"))
	}()
	result, output, object = handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": "http://" + rawListener.Addr().String() + "/"})
	if object.Attributes["health"] != HealthIncompatible || object.Attributes["reason"] != "malformed_http_response" || output.CapabilityStatus.Status != "unavailable" {
		t.Fatalf("malformed attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	if strings.Contains(endpointJSON(t, result), "not-http-garbage") {
		t.Fatalf("malformed raw response leaked")
	}

	okServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		_, _ = io.WriteString(writer, "<html><body>ok</body></html>")
	}))
	defer okServer.Close()
	transport := &trackingTransport{base: http.DefaultTransport}
	_, output, object = handleEndpoint(t, fixedEndpointHandler(WithHTTPTransport(transport)), map[string]any{"mode": "http", "target": okServer.URL})
	if object.Attributes["health"] != HealthReachable || output.CapabilityStatus.Status != "ok" {
		t.Fatalf("injected transport attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	if transport.closed.Load() < 1 {
		t.Fatalf("idle connections were not released: %d", transport.closed.Load())
	}
}

func TestHTTPBodyAndHeaderLimits(t *testing.T) {
	bigBody := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(writer, "<html><body>"+strings.Repeat("x", 5000)+"<input type=\"password\"></body></html>")
	}))
	defer bigBody.Close()
	result, output, object := handleEndpoint(t, fixedEndpointHandler(WithHTTPBodyLimit(64)), map[string]any{"mode": "http", "target": bigBody.URL})
	fp := fingerprintSection(t, object, "http")
	if fp["body_truncated"] != true || fp["body_bytes_read"] != float64(64) {
		t.Fatalf("body limit fingerprint = %+v", fp)
	}
	if object.Attributes["health"] != HealthReachable || output.CapabilityStatus.Status != "degraded" || output.CapabilityStatus.Reason != "body_truncated" {
		t.Fatalf("body limit attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	if strings.Contains(endpointJSON(t, result), strings.Repeat("x", 100)) || strings.Contains(endpointJSON(t, result), "password") {
		t.Fatalf("truncated body content leaked")
	}

	manyHeaders := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "text/plain")
		writer.Header().Set("X-Synthetic-1", "a")
		writer.Header().Set("X-Synthetic-2", "b")
		writer.Header().Set("X-Synthetic-3", "c")
		writer.Header().Set("X-Synthetic-Secret", "header-secret-value")
		_, _ = io.WriteString(writer, "ok")
	}))
	defer manyHeaders.Close()
	result, output, object = handleEndpoint(t, fixedEndpointHandler(WithHTTPMaxHeaders(2)), map[string]any{"mode": "http", "target": manyHeaders.URL})
	fp = fingerprintSection(t, object, "http")
	if fp["headers_truncated"] != true {
		t.Fatalf("headers limit fingerprint = %+v", fp)
	}
	if object.Attributes["health"] != HealthReachable || output.CapabilityStatus.Status != "degraded" || output.CapabilityStatus.Reason != "headers_truncated" {
		t.Fatalf("headers limit attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	if strings.Contains(endpointJSON(t, result), "header-secret-value") || strings.Contains(endpointJSON(t, result), "X-Synthetic-Secret") {
		t.Fatalf("non-whitelisted header leaked")
	}
}

func TestHTTPTLSStrictExplicitCAAndPinning(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		writer.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(writer, "<html><body>secure ok</body></html>")
	}))
	defer server.Close()
	cert := server.Certificate()
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	caPEM := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw}))
	pin := hex.EncodeToString(sha256Sum(cert.Raw))

	// Default handler must verify against system trust and refuse the self-signed server.
	result, output, object := handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": server.URL})
	if object.Attributes["health"] != HealthIncompatible || object.Attributes["reason"] != "tls_verification_failed" || output.CapabilityStatus.Status != "unavailable" {
		t.Fatalf("self-signed attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	if strings.Contains(endpointJSON(t, result), "127.0.0.1") {
		t.Fatalf("TLS failure leaked address")
	}

	_, output, object = handleEndpoint(t, fixedEndpointHandler(WithHTTPRootCAs(pool)), map[string]any{"mode": "http", "target": server.URL})
	if object.Attributes["health"] != HealthReachable || object.Attributes["reason"] != "http_ok" || output.CapabilityStatus.Status != "ok" {
		t.Fatalf("explicit root attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	fp := fingerprintSection(t, object, "http")
	tlsInfo, _ := fp["tls"].(map[string]any)
	if tlsInfo["enabled"] != true || tlsInfo["version"] == "" || tlsInfo["cipher_suite"] == "" {
		t.Fatalf("TLS info = %+v", tlsInfo)
	}
	if object.Labels["protocol"] != "https" || object.Labels["port"] == "" {
		t.Fatalf("TLS labels = %+v", object.Labels)
	}

	_, output, object = handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": server.URL, "ca_pem": caPEM})
	if object.Attributes["health"] != HealthReachable || output.CapabilityStatus.Status != "ok" {
		t.Fatalf("input CA attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}

	_, output, object = handleEndpoint(t, fixedEndpointHandler(WithHTTPRootCAs(pool)), map[string]any{"mode": "http", "target": server.URL, "cert_pin_sha256": pin})
	if object.Attributes["health"] != HealthReachable || output.CapabilityStatus.Status != "ok" {
		t.Fatalf("pin match attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}

	_, output, object = handleEndpoint(t, fixedEndpointHandler(WithHTTPRootCAs(pool)), map[string]any{"mode": "http", "target": server.URL, "cert_pin_sha256": strings.Repeat("0", 64)})
	if object.Attributes["health"] != HealthIncompatible || object.Attributes["reason"] != "tls_pin_mismatch" || output.CapabilityStatus.Status != "unavailable" {
		t.Fatalf("pin mismatch attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}

	before := requests.Load()
	_, output, object = handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": "http://insecure.fixture.invalid/", "cert_pin_sha256": pin})
	if object.Attributes["health"] != HealthIncompatible || object.Attributes["reason"] != "tls_required_for_pin" || output.CapabilityStatus.Status != "unavailable" {
		t.Fatalf("pin on http attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	_, output, object = handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": "https://tls-invalid.fixture.invalid/", "cert_pin_sha256": "not-a-pin"})
	if object.Attributes["health"] != HealthUnknown || object.Attributes["reason"] != "invalid_cert_pin" || output.CapabilityStatus.Status != "degraded" {
		t.Fatalf("invalid pin attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	_, output, object = handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": "https://tls-invalid.fixture.invalid/", "ca_pem": "not-a-certificate"})
	if object.Labels["mode"] != "http" || object.Labels["protocol"] != "https" {
		t.Fatalf("labels = %+v", object.Labels)
	}
	if object.Attributes["reason"] != "invalid_ca" || output.CapabilityStatus.Status != "degraded" {
		t.Fatalf("invalid CA attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	if requests.Load() != before {
		t.Fatalf("pre-request validation failures must not reach the server: before=%d after=%d", before, requests.Load())
	}
}

type injectedDoer struct {
	calls   int
	handler func(*http.Request) (*http.Response, error)
}

func (d *injectedDoer) Do(request *http.Request) (*http.Response, error) {
	d.calls++
	return d.handler(request)
}

func syntheticHTTPResponse(status int, location, body string) *http.Response {
	header := http.Header{}
	header.Set("Content-Type", "text/html")
	header.Set("Server", "InjectedSynthetic/1.0")
	header.Set("Set-Cookie", "injected=super-secret-cookie")
	if location != "" {
		header.Set("Location", location)
	}
	return &http.Response{StatusCode: status, Status: fmt.Sprintf("%d", status), Header: header, Body: io.NopCloser(strings.NewReader(body)), Request: &http.Request{}}
}

func TestHTTPInjectedDoerAndRedirectGuard(t *testing.T) {
	doer := &injectedDoer{handler: func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			t.Fatalf("non-read method %s", request.Method)
		}
		if request.Header.Get("Cookie") != "" || request.Header.Get("Authorization") != "" {
			t.Fatalf("credentials attached to probe request")
		}
		if strings.Contains(request.URL.Host, "user:pass@") {
			t.Fatalf("userinfo in probe URL")
		}
		return syntheticHTTPResponse(200, "", "<html><body>ok</body></html>"), nil
	}}
	result, output, object := handleEndpoint(t, fixedEndpointHandler(WithHTTPDoer(doer)), map[string]any{
		"mode": "http", "target": "https://injected.fixture.invalid/portal?token=super-secret-query#frag",
	})
	if object.Attributes["health"] != HealthReachable || output.CapabilityStatus.Status != "ok" || doer.calls != 1 {
		t.Fatalf("injected attributes = %+v cap=%+v calls=%d", object.Attributes, output.CapabilityStatus, doer.calls)
	}
	rendered := endpointJSON(t, result)
	for _, forbidden := range []string{"injected.fixture.invalid", "super-secret-query", "token=", "super-secret-cookie"} {
		if strings.Contains(rendered, forbidden) {
			t.Fatalf("injected output leaked %q: %s", forbidden, rendered)
		}
	}

	doer = &injectedDoer{handler: func(request *http.Request) (*http.Response, error) {
		return syntheticHTTPResponse(302, "https://other.fixture.invalid/sso/login?token=secret-redirect-token", ""), nil
	}}
	result, output, object = handleEndpoint(t, fixedEndpointHandler(WithHTTPDoer(doer)), map[string]any{"mode": "http", "target": "https://entry.fixture.invalid/"})
	if object.Attributes["health"] != HealthAuthRequired || object.Attributes["reason"] != "sso_redirect" || doer.calls != 1 {
		t.Fatalf("injected redirect attributes = %+v calls=%d", object.Attributes, doer.calls)
	}
	if strings.Contains(endpointJSON(t, result), "other.fixture.invalid") || strings.Contains(endpointJSON(t, result), "secret-redirect-token") {
		t.Fatalf("injected redirect output leaked host or token")
	}

	doer = &injectedDoer{handler: func(request *http.Request) (*http.Response, error) {
		return nil, context.DeadlineExceeded
	}}
	_, output, object = handleEndpoint(t, fixedEndpointHandler(WithHTTPDoer(doer)), map[string]any{"mode": "http", "target": "https://timeout.fixture.invalid/"})
	if object.Attributes["health"] != HealthTimeout || output.CapabilityStatus.Status != "unavailable" {
		t.Fatalf("injected timeout attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}

	// Userinfo in an explicit URL is rejected before any request is sent.
	doer = &injectedDoer{handler: func(request *http.Request) (*http.Response, error) {
		t.Fatalf("request must not be sent when URL contains credentials")
		return nil, nil
	}}
	_, output, object = handleEndpoint(t, fixedEndpointHandler(WithHTTPDoer(doer)), map[string]any{"mode": "http", "target": "https://synthetic-user:synthetic-pass@cred.fixture.invalid/"})
	if object.Attributes["health"] != HealthUnsupported || object.Attributes["reason"] != "credentials_not_allowed" || output.CapabilityStatus.Status != "unavailable" || doer.calls != 0 {
		t.Fatalf("userinfo attributes = %+v cap=%+v calls=%d", object.Attributes, output.CapabilityStatus, doer.calls)
	}

	// Invalid path and scheme are rejected without a request.
	for _, input := range []map[string]any{
		{"mode": "http", "target": "plain.fixture.invalid", "scheme": "ftp"},
		{"mode": "http", "target": "https://path.fixture.invalid/", "path": "//evil"},
		{"mode": "http", "target": "https://path2.fixture.invalid/", "path": "/x?token=secret"},
	} {
		before := doer.calls
		_, output, object = handleEndpoint(t, fixedEndpointHandler(WithHTTPDoer(doer)), input)
		if object.Attributes["health"] != HealthUnsupported || output.CapabilityStatus.Status != "unavailable" {
			t.Fatalf("invalid probe input attributes = %+v cap=%+v input=%+v", object.Attributes, output.CapabilityStatus, input)
		}
		if doer.calls != before {
			t.Fatalf("invalid probe input reached network: %+v", input)
		}
	}
}
