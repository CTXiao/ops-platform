package backend

import (
	"bufio"
	"context"
	"encoding/json"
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

type ftpCall struct {
	target   string
	commands []string
}

type fakeFTPRunner struct {
	calls  []ftpCall
	result FTPProbeResult
	err    error
}

func (f *fakeFTPRunner) Probe(_ context.Context, target string, commands []string) (FTPProbeResult, error) {
	f.calls = append(f.calls, ftpCall{target: target, commands: append([]string(nil), commands...)})
	return f.result, f.err
}

func assertFTPOnlyReadOnlyCommands(t *testing.T, runner *fakeFTPRunner) {
	t.Helper()
	if len(runner.calls) != 1 {
		t.Fatalf("runner calls = %d", len(runner.calls))
	}
	commands := runner.calls[0].commands
	if len(commands) != 2 || commands[0] != "FEAT" || commands[1] != "SYST" {
		t.Fatalf("FTP commands = %v", commands)
	}
	for _, command := range commands {
		if err := ValidateFTPCommand(command); err != nil {
			t.Fatalf("non-whitelisted FTP command %q: %v", command, err)
		}
		switch strings.ToUpper(command) {
		case "USER", "PASS", "ACCT", "LIST", "NLST", "MLSD", "RETR", "STOR", "DELE", "APPE", "RNFR", "RNTO", "MKD", "RMD", "SITE":
			t.Fatalf("forbidden FTP command %q", command)
		}
	}
}

func TestFTPTcpWrappersDefectAndReadOnlyWhitelist(t *testing.T) {
	runner := &fakeFTPRunner{result: FTPProbeResult{Banner: FTPReply{Code: 500, Lines: []string{mkRaw("500 OOPS: tcp_wrappers is set to YES but no tcp_wrappers support")}}}}
	result, output, object := handleEndpoint(t, fixedEndpointHandler(WithFTPRunner(runner)), map[string]any{
		"mode": "ftp", "target": "ftp-defect.fixture.invalid:21",
	})
	if object.Attributes["health"] != HealthServiceDefect || object.Attributes["reason"] != "tcp_wrappers_defect" || object.Attributes["reachable"] != true {
		t.Fatalf("defect attributes = %+v", object.Attributes)
	}
	if output.CapabilityStatus.Status != "ok" {
		t.Fatalf("defect capability = %+v", output.CapabilityStatus)
	}
	assertFTPOnlyReadOnlyCommands(t, runner)
	if runner.calls[0].target != "ftp-defect.fixture.invalid:21" {
		t.Fatalf("FTP target = %q", runner.calls[0].target)
	}
	fp := fingerprintSection(t, object, "ftp")
	if fp["banner_code"] != float64(500) || fp["defect_code"] != "tcp_wrappers" {
		t.Fatalf("FTP defect fingerprint = %+v", fp)
	}
	rendered := endpointJSON(t, result)
	for _, forbidden := range []string{"OOPS", "no tcp_wrappers support", "ftp-defect.fixture.invalid", "500 OOPS"} {
		if strings.Contains(rendered, forbidden) {
			t.Fatalf("FTP defect output leaked raw banner %q: %s", forbidden, rendered)
		}
	}
}

func TestFTPReachableAuthMalformedAndErrors(t *testing.T) {
	runner := &fakeFTPRunner{result: FTPProbeResult{
		Banner: FTPReply{Code: 220, Lines: []string{mkRaw("220 Synthetic FTP ready")}},
		Replies: []FTPReply{
			{Command: "FEAT", Code: 211, Lines: []string{mkRaw("211-Features:"), mkRaw(" UTF8"), mkRaw(" PASV"), mkRaw(" AUTH TLS"), mkRaw("211 End")}},
			{Command: "SYST", Code: 215, Lines: []string{mkRaw("215 UNIX Type: L8")}},
		},
	}}
	result, output, object := handleEndpoint(t, fixedEndpointHandler(WithFTPRunner(runner)), map[string]any{
		"mode": "ftp", "target": "ftp-ready.fixture.invalid:2121",
	})
	if object.Attributes["health"] != HealthReachable || object.Attributes["reason"] != "ftp_ready" || output.CapabilityStatus.Status != "ok" {
		t.Fatalf("reachable attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	fp := fingerprintSection(t, object, "ftp")
	if fp["banner_code"] != float64(220) || fp["feat_code"] != float64(211) || fp["syst_code"] != float64(215) || fp["feat_supported"] != true || fp["tls_supported"] != true {
		t.Fatalf("reachable fingerprint = %+v", fp)
	}
	features, _ := fp["features"].([]any)
	if len(features) < 3 || !strings.Contains(strings.Join(toStringSlice(features), ","), "AUTH TLS") || !strings.Contains(strings.Join(toStringSlice(features), ","), "UTF8") {
		t.Fatalf("features = %v", features)
	}
	if object.Labels["mode"] != "ftp" || object.Labels["protocol"] != "ftp" || object.Labels["port"] != "2121" {
		t.Fatalf("FTP labels = %+v", object.Labels)
	}
	assertFTPOnlyReadOnlyCommands(t, runner)
	rendered := endpointJSON(t, result)
	for _, forbidden := range []string{"Synthetic FTP ready", "UNIX Type", "211-Features", "ftp-ready.fixture.invalid"} {
		if strings.Contains(rendered, forbidden) {
			t.Fatalf("FTP output leaked raw text %q: %s", forbidden, rendered)
		}
	}

	runner = &fakeFTPRunner{result: FTPProbeResult{
		Banner:  FTPReply{Code: 220, Lines: []string{mkRaw("220 Synthetic FTP ready")}},
		Replies: []FTPReply{{Command: "FEAT", Code: 530, Lines: []string{mkRaw("530 Please login with USER and PASS")}}},
	}}
	result, output, object = handleEndpoint(t, fixedEndpointHandler(WithFTPRunner(runner)), map[string]any{"mode": "ftp", "target": "ftp-login.fixture.invalid:21"})
	if object.Attributes["health"] != HealthAuthRequired || object.Attributes["reason"] != "ftp_login_required" || output.CapabilityStatus.Status != "ok" {
		t.Fatalf("FTP auth attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	assertFTPOnlyReadOnlyCommands(t, runner)
	rendered = endpointJSON(t, result)
	for _, forbidden := range []string{"USER", "PASS", "Please login"} {
		if strings.Contains(rendered, forbidden) {
			t.Fatalf("FTP auth output leaked raw text %q: %s", forbidden, rendered)
		}
	}

	runner = &fakeFTPRunner{result: FTPProbeResult{Banner: FTPReply{Code: 421, Lines: []string{mkRaw("421 Service not available")}}}}
	_, output, object = handleEndpoint(t, fixedEndpointHandler(WithFTPRunner(runner)), map[string]any{"mode": "ftp", "target": "ftp-refused.fixture.invalid:21"})
	if object.Attributes["health"] != HealthServiceDefect || object.Attributes["reason"] != "ftp_server_error" || output.CapabilityStatus.Status != "ok" {
		t.Fatalf("FTP 421 attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}

	runner = &fakeFTPRunner{result: FTPProbeResult{Banner: FTPReply{Code: 0, Lines: []string{mkRaw("malformed banner")}}}}
	_, output, object = handleEndpoint(t, fixedEndpointHandler(WithFTPRunner(runner)), map[string]any{"mode": "ftp", "target": "ftp-malformed.fixture.invalid:21"})
	if object.Attributes["health"] != HealthIncompatible || object.Attributes["reason"] != "malformed_ftp_banner" || output.CapabilityStatus.Status != "unavailable" {
		t.Fatalf("FTP malformed attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}

	cases := []struct {
		err    error
		health string
		reason string
	}{
		{errTimeout, HealthTimeout, "timeout"},
		{errUnreachable, HealthUnreachable, "connect_failed"},
		{errMalformed, HealthIncompatible, "malformed_ftp_banner"},
	}
	for _, tc := range cases {
		runner = &fakeFTPRunner{err: tc.err}
		result, output, object = handleEndpoint(t, fixedEndpointHandler(WithFTPRunner(runner)), map[string]any{"mode": "ftp", "target": "ftp-error.fixture.invalid:21"})
		if object.Attributes["health"] != tc.health || object.Attributes["reason"] != tc.reason || object.Attributes["reachable"] != false {
			t.Fatalf("FTP error %v attributes = %+v", tc.err, object.Attributes)
		}
		if output.CapabilityStatus.Status != "unavailable" || output.CapabilityStatus.Reason != tc.reason {
			t.Fatalf("FTP error %v capability = %+v", tc.err, output.CapabilityStatus)
		}
		for _, forbidden := range []string{"ftp-error.fixture.invalid", "probe timeout", "probe unreachable", "probe malformed"} {
			if strings.Contains(endpointJSON(t, result), forbidden) {
				t.Fatalf("FTP error output leaked %q", forbidden)
			}
		}
	}

	for _, command := range []string{"FEAT", "SYST", "feat", "syst"} {
		if err := ValidateFTPCommand(command); err != nil {
			t.Fatalf("allowed FTP command %q rejected: %v", command, err)
		}
	}
	for _, command := range []string{"USER", "PASS", "ACCT", "LIST", "NLST", "MLSD", "RETR", "STOR", "DELE", "APPE", "RNFR", "RNTO", "MKD", "RMD", "SITE", "HELP", ""} {
		if err := ValidateFTPCommand(command); err == nil {
			t.Fatalf("forbidden FTP command %q was accepted", command)
		}
	}
}

func toStringSlice(values []any) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		out = append(out, strings.TrimSpace(value.(string)))
	}
	return out
}

func mkRaw(text string) string { return text }

func TestFTPSyntheticTCPRunnerOnlyBannerAndReadOnlyCommands(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer listener.Close()
	received := make(chan []string, 1)
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			received <- nil
			return
		}
		defer conn.Close()
		reader := bufio.NewReader(conn)
		_, _ = conn.Write([]byte("220 Synthetic FTP ready\r\n"))
		var lines []string
		for {
			line, readErr := reader.ReadString('\n')
			if readErr != nil {
				break
			}
			line = strings.TrimSpace(line)
			lines = append(lines, line)
			switch line {
			case "FEAT":
				_, _ = conn.Write([]byte("211-Features:\r\n UTF8\r\n PASV\r\n AUTH TLS\r\n211 End\r\n"))
			case "SYST":
				_, _ = conn.Write([]byte("215 UNIX Type: L8\r\n"))
			default:
				_, _ = conn.Write([]byte("500 unknown command\r\n"))
			}
			if len(lines) >= 2 {
				break
			}
		}
		received <- lines
	}()
	handler := fixedEndpointHandler(WithFTPRunner(&TCPFTPRunner{Timeout: 2 * time.Second}))
	target := listener.Addr().String()
	result, output, object := handleEndpoint(t, handler, map[string]any{"mode": "ftp", "target": target})
	lines := <-received
	if object.Attributes["health"] != HealthReachable || object.Attributes["reason"] != "ftp_ready" || output.CapabilityStatus.Status != "ok" {
		t.Fatalf("TCP FTP attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	if len(lines) != 2 || lines[0] != "FEAT" || lines[1] != "SYST" {
		t.Fatalf("TCP FTP commands = %v", lines)
	}
	joined := strings.Join(lines, " ")
	for _, forbidden := range []string{"USER", "PASS", "LIST", "RETR", "STOR"} {
		if strings.Contains(joined, forbidden) {
			t.Fatalf("TCP FTP sent forbidden command: %v", lines)
		}
	}
	fp := fingerprintSection(t, object, "ftp")
	if fp["feat_code"] != float64(211) || fp["syst_code"] != float64(215) || fp["tls_supported"] != true {
		t.Fatalf("TCP FTP fingerprint = %+v", fp)
	}
	if strings.Contains(endpointJSON(t, result), target) || strings.Contains(endpointJSON(t, result), "Synthetic FTP ready") {
		t.Fatalf("TCP FTP output leaked raw target or banner")
	}
}

func TestNacosStateProbeRedactionAndFixedPath(t *testing.T) {
	var requests, badMethod, badPath, badQuery, sawCookie, sawAuth atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		if request.Method != http.MethodGet {
			badMethod.Add(1)
		}
		if request.URL.Path != NacosStatePath {
			badPath.Add(1)
		}
		if request.URL.RawQuery != "" {
			badQuery.Add(1)
		}
		if request.Header.Get("Cookie") != "" {
			sawCookie.Add(1)
		}
		if request.Header.Get("Authorization") != "" {
			sawAuth.Add(1)
		}
		writer.Header().Set("Content-Type", "application/json")
		writer.Header().Set("Set-Cookie", "nacos-session=super-secret-nacos-cookie")
		_, _ = io.WriteString(writer, `{"version":"2.4.1","startup_mode":"cluster","auth_enabled":true,"extra_secret":"do-not-store-this","config":"secret-config"}`)
	}))
	defer server.Close()
	result, output, object := handleEndpoint(t, fixedEndpointHandler(), map[string]any{
		"mode": "nacos", "target": server.URL + "/?token=super-secret-query", "path": "/nacos/v1/cs/configs", "method": "GET", "source_ref": "server:asset-1",
	})
	if output.Mode != "nacos" || object.Labels["mode"] != "nacos" || object.Labels["protocol"] != "http" || object.Labels["port"] == "" {
		t.Fatalf("nacos static labels = %+v mode=%q", object.Labels, output.Mode)
	}
	if object.Attributes["health"] != HealthReachable || object.Attributes["reason"] != "nacos_state_ok" || object.Attributes["reachable"] != true || output.CapabilityStatus.Status != "ok" {
		t.Fatalf("nacos attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	fp := fingerprintSection(t, object, "nacos")
	if fp["product"] != "nacos" || fp["version"] != "2.4.1" || fp["startup_mode"] != "cluster" || fp["auth_enabled"] != true {
		t.Fatalf("nacos fingerprint = %+v", fp)
	}
	if _, present := fp["missing_fields"]; present {
		t.Fatalf("complete state must not have missing_fields: %+v", fp)
	}
	if len(output.Relations) != 1 || output.Relations[0].Kind != "service_has_endpoint" || output.Relations[0].SourceID != "server:asset-1" || output.Relations[0].TargetID != object.ID {
		t.Fatalf("nacos relations = %+v", output.Relations)
	}
	if len(output.Evidence) != 1 || output.Evidence[0].Command != "GET "+NacosStatePath {
		t.Fatalf("nacos evidence = %+v", output.Evidence)
	}
	if requests.Load() != 1 || badMethod.Load() != 0 || badPath.Load() != 0 || badQuery.Load() != 0 || sawCookie.Load() != 0 || sawAuth.Load() != 0 {
		t.Fatalf("nacos request guard failed: requests=%d method=%d path=%d query=%d cookie=%d auth=%d", requests.Load(), badMethod.Load(), badPath.Load(), badQuery.Load(), sawCookie.Load(), sawAuth.Load())
	}
	rendered := endpointJSON(t, result)
	for _, forbidden := range []string{"127.0.0.1", server.URL, "extra_secret", "do-not-store-this", "secret-config", "super-secret-query", "super-secret-nacos-cookie", "nacos-session", "token="} {
		if strings.Contains(rendered, forbidden) {
			t.Fatalf("nacos output leaked %q: %s", forbidden, rendered)
		}
	}
}

func TestNacosMissingFieldsMalformedAuthRequiredAndRejectedMethods(t *testing.T) {
	handlerFor := func(body string, status int) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			writer.Header().Set("Content-Type", "application/json")
			writer.WriteHeader(status)
			_, _ = io.WriteString(writer, body)
		}))
	}
	server := handlerFor(`{"auth_enabled":true}`, 200)
	result, output, object := handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "nacos", "target": server.URL})
	if object.Attributes["health"] != HealthDegraded || object.Attributes["reason"] != "missing_field" || output.CapabilityStatus.Status != "degraded" || output.CapabilityStatus.Reason != "missing_field" {
		t.Fatalf("nacos missing attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	fp := fingerprintSection(t, object, "nacos")
	if fp["auth_enabled"] != true {
		t.Fatalf("observed auth_enabled must be retained: %+v", fp)
	}
	if _, present := fp["version"]; present {
		t.Fatalf("missing version must not be faked: %+v", fp)
	}
	if _, present := fp["startup_mode"]; present {
		t.Fatalf("missing startup_mode must not be faked: %+v", fp)
	}
	missing, _ := fp["missing_fields"].([]any)
	if len(missing) != 2 {
		t.Fatalf("missing_fields = %+v", fp["missing_fields"])
	}
	server.Close()

	server = handlerFor("not-json-at-all-secret-body", 200)
	result, output, object = handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "nacos", "target": server.URL})
	if object.Attributes["health"] != HealthIncompatible || object.Attributes["reason"] != "malformed_nacos_state" || output.CapabilityStatus.Status != "unavailable" {
		t.Fatalf("nacos malformed attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	if strings.Contains(endpointJSON(t, result), "not-json-at-all-secret-body") {
		t.Fatalf("nacos malformed body leaked")
	}
	server.Close()

	server = handlerFor(`{"error":"unauthorized secret body"}`, 401)
	result, output, object = handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "nacos", "target": server.URL})
	if object.Attributes["health"] != HealthAuthRequired || object.Attributes["reason"] != "http_401" || output.CapabilityStatus.Status != "ok" {
		t.Fatalf("nacos 401 attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	if strings.Contains(endpointJSON(t, result), "unauthorized secret body") {
		t.Fatalf("nacos 401 body leaked")
	}
	server.Close()

	var requests atomic.Int32
	server = httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		_, _ = io.WriteString(writer, `{"version":"2.4.1","startup_mode":"standalone","auth_enabled":false}`)
	}))
	defer server.Close()
	_, output, object = handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "nacos", "target": server.URL, "method": "POST"})
	if object.Attributes["health"] != HealthUnsupported || object.Attributes["reason"] != "method_not_allowed" || output.CapabilityStatus.Status != "unavailable" || requests.Load() != 0 {
		t.Fatalf("nacos POST attributes = %+v cap=%+v requests=%d", object.Attributes, output.CapabilityStatus, requests.Load())
	}
	_, output, object = handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "nacos", "target": "http://synthetic-user:synthetic-pass@nacos.fixture.invalid:8848/"})
	if object.Attributes["health"] != HealthUnsupported || object.Attributes["reason"] != "credentials_not_allowed" || output.CapabilityStatus.Status != "unavailable" || requests.Load() != 0 {
		t.Fatalf("nacos userinfo attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	if strings.Contains(endpointJSON(t, capapi.Result{Output: output}), "synthetic-pass") {
		t.Fatalf("nacos userinfo leaked credential")
	}
}

func TestEndpointUnsupportedModeMissingTargetAndInvalidSourceRef(t *testing.T) {
	result, err := fixedEndpointHandler().Handle(context.Background(), capapi.Request{Input: []byte(`{"mode":"redis","target":"synthetic.fixture.invalid:6379"}`)})
	if err != nil {
		t.Fatalf("unsupported mode Handle: %v", err)
	}
	output := result.Output.(InspectOutput)
	if output.CapabilityStatus.Status != "unavailable" || output.CapabilityStatus.Reason != "unsupported_mode" || len(output.Objects) != 0 || output.Mode != "unknown" {
		t.Fatalf("unsupported mode output = %+v", output)
	}
	result, err = fixedEndpointHandler().Handle(context.Background(), capapi.Request{Input: []byte(`{"mode":"","target":"synthetic.fixture.invalid"}`)})
	if err != nil {
		t.Fatalf("missing mode Handle: %v", err)
	}
	output = result.Output.(InspectOutput)
	if output.CapabilityStatus.Status != "unavailable" || output.CapabilityStatus.Reason != "missing_field" {
		t.Fatalf("missing mode capability = %+v", output.CapabilityStatus)
	}

	_, output, object := handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": ""})
	if object.Attributes["health"] != HealthUnknown || object.Attributes["reason"] != "missing_field" || object.Attributes["reachable"] != false || output.CapabilityStatus.Status != "degraded" || output.CapabilityStatus.Reason != "missing_field" {
		t.Fatalf("missing target attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	if object.Labels["mode"] != "http" {
		t.Fatalf("missing target labels = %+v", object.Labels)
	}
	_, output, object = handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "ftp", "target": ""})
	if object.Attributes["health"] != HealthUnknown || object.Attributes["reason"] != "missing_field" || output.CapabilityStatus.Status != "degraded" {
		t.Fatalf("FTP missing target attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	if _, hasPort := object.Labels["port"]; hasPort {
		t.Fatalf("unknown FTP port must not be emitted: %+v", object.Labels)
	}

	_, output, object = handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": "plain.fixture.invalid", "scheme": "ftp"})
	if object.Attributes["health"] != HealthUnsupported || object.Attributes["reason"] != "scheme_not_allowed" || output.CapabilityStatus.Status != "unavailable" {
		t.Fatalf("scheme attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}
	_, output, object = handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": "ftp://plain.fixture.invalid/"})
	if object.Attributes["health"] != HealthUnsupported || object.Attributes["reason"] != "scheme_not_allowed" || output.CapabilityStatus.Status != "unavailable" {
		t.Fatalf("target scheme attributes = %+v cap=%+v", object.Attributes, output.CapabilityStatus)
	}

	_, output, object = handleEndpoint(t, fixedEndpointHandler(), map[string]any{"mode": "http", "target": "", "source_ref": "bad ref with spaces"})
	if output.CapabilityStatus.Status != "degraded" || !containsReason(output.CapabilityStatus.Reasons, "invalid_source_ref") || len(output.Relations) != 0 {
		t.Fatalf("invalid source ref capability = %+v relations=%+v", output.CapabilityStatus, output.Relations)
	}

	raw, _ := json.Marshal(map[string]any{"mode": "http", "target": "https://synthetic-user:synthetic-pass@cred.fixture.invalid/"})
	result, err = fixedEndpointHandler().Handle(context.Background(), capapi.Request{Input: raw})
	if err != nil {
		t.Fatalf("userinfo Handle: %v", err)
	}
	output = result.Output.(InspectOutput)
	if output.CapabilityStatus.Status != "unavailable" || output.CapabilityStatus.Reason != "credentials_not_allowed" {
		t.Fatalf("userinfo capability = %+v", output.CapabilityStatus)
	}
	if strings.Contains(endpointJSON(t, result), "synthetic-pass") || strings.Contains(endpointJSON(t, result), "synthetic-user") {
		t.Fatalf("userinfo output leaked credentials")
	}
}

func containsReason(reasons []string, want string) bool {
	for _, reason := range reasons {
		if reason == want {
			return true
		}
	}
	return false
}

func TestEndpointInputValidationErrorsAreSanitized(t *testing.T) {
	_, err := fixedEndpointHandler().Handle(context.Background(), capapi.Request{Input: []byte("{not-json")})
	if err == nil || strings.Contains(err.Error(), "not-json") {
		t.Fatalf("invalid input error = %v", err)
	}
	_, err = fixedEndpointHandler().Handle(context.Background(), capapi.Request{})
	if err == nil {
		t.Fatalf("empty input must error")
	}
}
