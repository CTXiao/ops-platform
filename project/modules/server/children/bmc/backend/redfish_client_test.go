package backend

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
)

func TestRedfishBaseURLValidationRequiresHTTPSAndCleanTarget(t *testing.T) {
	valid := []struct {
		name         string
		baseURL      string
		target       string
		wantOrigin   string
		wantRootPath string
	}{
		{name: "explicit origin defaults to redfish v1", baseURL: "https://bmc.example.invalid", wantOrigin: "https://bmc.example.invalid", wantRootPath: "/redfish/v1"},
		{name: "explicit trailing slash is normalized", baseURL: "https://bmc.example.invalid/redfish/v1/", wantOrigin: "https://bmc.example.invalid", wantRootPath: "/redfish/v1"},
		{name: "custom prefix is scoped to this target", baseURL: "https://bmc.example.invalid:8443/custom/redfish", wantOrigin: "https://bmc.example.invalid:8443", wantRootPath: "/custom/redfish"},
		{name: "target host builds HTTPS origin", target: "192.0.2.50:8443", wantOrigin: "https://192.0.2.50:8443", wantRootPath: "/redfish/v1"},
		{name: "target URL is accepted", target: "https://bmc.example.invalid/redfish/v1", wantOrigin: "https://bmc.example.invalid", wantRootPath: "/redfish/v1"},
	}
	for _, testCase := range valid {
		t.Run(testCase.name, func(t *testing.T) {
			resolved, err := resolveRedfishBaseURL(testCase.baseURL, testCase.target)
			if err != nil {
				t.Fatalf("resolveRedfishBaseURL: %v", err)
			}
			if redfishOrigin(resolved) != testCase.wantOrigin || redfishRootPath(resolved) != testCase.wantRootPath {
				t.Fatalf("resolved = %s %s, want %s %s", redfishOrigin(resolved), redfishRootPath(resolved), testCase.wantOrigin, testCase.wantRootPath)
			}
		})
	}
	rejected := []struct {
		name    string
		baseURL string
		target  string
	}{
		{name: "missing both", baseURL: "", target: ""},
		{name: "plaintext HTTP", baseURL: "http://bmc.example.invalid"},
		{name: "userinfo in URL", baseURL: "https://user:TOPSECRET-PASSWORD@bmc.example.invalid/redfish/v1"},
		{name: "query in URL", baseURL: "https://bmc.example.invalid/redfish/v1?token=TOPSECRET-TOKEN"},
		{name: "fragment in URL", baseURL: "https://bmc.example.invalid/redfish/v1#fragment"},
		{name: "encoded path", baseURL: "https://bmc.example.invalid/redfish%2fv1"},
		{name: "dot segment in path", baseURL: "https://bmc.example.invalid/redfish/v1/../admin"},
		{name: "target plaintext HTTP", target: "http://bmc.example.invalid"},
		{name: "target userinfo", target: "user:TOPSECRET-PASSWORD@bmc.example.invalid"},
	}
	for _, testCase := range rejected {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := resolveRedfishBaseURL(testCase.baseURL, testCase.target)
			if err == nil {
				t.Fatal("expected URL rejection")
			}
			redfishAssertNoLeak(t, "base URL error", err.Error(), "TOPSECRET-PASSWORD", "TOPSECRET-TOKEN")
		})
	}
}

func TestRedfishResolveLinkWhitelistAndSameOrigin(t *testing.T) {
	client, err := NewRedfishClient(RedfishClientOptions{BaseURL: "https://bmc.example.invalid"})
	if err != nil {
		t.Fatalf("NewRedfishClient: %v", err)
	}
	valid := []struct {
		link             string
		wantResourcePath string
		wantRequestURL   string
	}{
		{link: "/redfish/v1/", wantResourcePath: "/redfish/v1", wantRequestURL: "https://bmc.example.invalid/redfish/v1/"},
		{link: "/redfish/v1", wantResourcePath: "/redfish/v1", wantRequestURL: "https://bmc.example.invalid/redfish/v1"},
		{link: "/redfish/v1/Managers/1", wantResourcePath: "/redfish/v1/Managers/1", wantRequestURL: "https://bmc.example.invalid/redfish/v1/Managers/1"},
		{link: "/redfish/v1/Systems/1/Storage/RAID.0/Drives/D0", wantResourcePath: "/redfish/v1/Systems/1/Storage/RAID.0/Drives/D0", wantRequestURL: "https://bmc.example.invalid/redfish/v1/Systems/1/Storage/RAID.0/Drives/D0"},
		{link: "/redfish/v1/UpdateService/FirmwareInventory/FW1", wantResourcePath: "/redfish/v1/UpdateService/FirmwareInventory/FW1", wantRequestURL: "https://bmc.example.invalid/redfish/v1/UpdateService/FirmwareInventory/FW1"},
		{link: "https://bmc.example.invalid/redfish/v1/Chassis/1/Power", wantResourcePath: "/redfish/v1/Chassis/1/Power", wantRequestURL: "https://bmc.example.invalid/redfish/v1/Chassis/1/Power"},
		{link: "/redfish/v1/Systems?$skip=1", wantResourcePath: "/redfish/v1/Systems", wantRequestURL: "https://bmc.example.invalid/redfish/v1/Systems?$skip=1"},
	}
	for _, testCase := range valid {
		resolved, rerr := client.resolveLink(testCase.link)
		if rerr != nil {
			t.Fatalf("resolveLink(%q) error: %v", testCase.link, rerr)
		}
		if resolved.resourcePath != testCase.wantResourcePath || resolved.requestURL != testCase.wantRequestURL {
			t.Fatalf("resolveLink(%q) = %q/%q, want %q/%q", testCase.link, resolved.resourcePath, resolved.requestURL, testCase.wantResourcePath, testCase.wantRequestURL)
		}
	}
	rejected := []struct {
		name     string
		link     string
		wantCode string
		secret   string
	}{
		{name: "manager action", link: "/redfish/v1/Managers/1/Actions/Manager.Reset", wantCode: RedfishCodePathNotAllowed},
		{name: "system action", link: "/redfish/v1/Systems/1/Actions/ComputerSystem.Reset", wantCode: RedfishCodePathNotAllowed},
		{name: "update service action", link: "/redfish/v1/UpdateService/Actions/UpdateService.SimpleUpdate", wantCode: RedfishCodePathNotAllowed},
		{name: "service root action", link: "/redfish/v1/Actions/ServiceRoot.Reset", wantCode: RedfishCodePathNotAllowed},
		{name: "session service", link: "/redfish/v1/SessionService/Sessions", wantCode: RedfishCodePathNotAllowed},
		{name: "account service", link: "/redfish/v1/AccountService/Accounts", wantCode: RedfishCodePathNotAllowed},
		{name: "task service", link: "/redfish/v1/TaskService/Tasks", wantCode: RedfishCodePathNotAllowed},
		{name: "dot traversal", link: "/redfish/v1/Systems/1/../Managers/1", wantCode: RedfishCodeLinkNotAllowed},
		{name: "encoded dot traversal", link: "/redfish/v1/Systems/1/%2e%2e/Managers/1", wantCode: RedfishCodeLinkNotAllowed},
		{name: "encoded slash", link: "/redfish/v1/Systems/1/%2fManagers", wantCode: RedfishCodeLinkNotAllowed},
		{name: "double slash", link: "/redfish/v1/Systems/1//Processors", wantCode: RedfishCodeLinkNotAllowed},
		{name: "protocol relative other host", link: "//evil.example.invalid/redfish/v1/", wantCode: RedfishCodeOriginNotAllowed},
		{name: "absolute other host", link: "https://evil.example.invalid/redfish/v1/Systems/1", wantCode: RedfishCodeOriginNotAllowed},
		{name: "host suffix confusion", link: "https://bmc.example.invalid.evil.example/redfish/v1/", wantCode: RedfishCodeOriginNotAllowed},
		{name: "plaintext same host", link: "http://bmc.example.invalid/redfish/v1/Systems/1", wantCode: RedfishCodeOriginNotAllowed},
		{name: "userinfo is never echoed", link: "https://user:TOPSECRET-LINK-PASSWORD@bmc.example.invalid/redfish/v1/", wantCode: RedfishCodeLinkNotAllowed, secret: "TOPSECRET-LINK-PASSWORD"},
		{name: "relative path without slash", link: "redfish/v1/Systems/1", wantCode: RedfishCodeLinkNotAllowed},
		{name: "empty link", link: "", wantCode: RedfishCodeLinkNotAllowed},
		{name: "fragment", link: "/redfish/v1/Systems/1#fragment", wantCode: RedfishCodeLinkNotAllowed},
		{name: "backslash", link: "/redfish/v1/Systems/1\\..\\Managers", wantCode: RedfishCodeLinkNotAllowed},
	}
	for _, testCase := range rejected {
		t.Run(testCase.name, func(t *testing.T) {
			resolved, rerr := client.resolveLink(testCase.link)
			if rerr == nil {
				t.Fatalf("link %q was unexpectedly allowed as %+v", testCase.link, resolved)
			}
			if rerr.Code != testCase.wantCode {
				t.Fatalf("code = %q, want %q (%v)", rerr.Code, testCase.wantCode, rerr)
			}
			if rerr.Resource != "" {
				t.Fatalf("rejection error echoed a resource/link: %q", rerr.Resource)
			}
			secrets := []string{"TOPSECRET-LINK-PASSWORD"}
			if testCase.secret != "" {
				secrets = append(secrets, testCase.secret)
			}
			redfishAssertNoLeak(t, "link rejection", rerr.Error(), secrets...)
			if testCase.wantCode == RedfishCodePathNotAllowed || testCase.wantCode == RedfishCodeOriginNotAllowed {
				if strings.Contains(rerr.Error(), testCase.link) {
					t.Fatalf("link rejection echoed raw link: %v", rerr)
				}
			}
		})
	}
}

func TestRedfishTLSConfigStrictByDefaultAndTargetScoped(t *testing.T) {
	base, err := resolveRedfishBaseURL("https://bmc.example.invalid", "")
	if err != nil {
		t.Fatalf("resolve base: %v", err)
	}
	defaultConfig, err := buildRedfishTLSConfig(base, nil)
	if err != nil {
		t.Fatalf("default TLS config: %v", err)
	}
	if defaultConfig.MinVersion != tls.VersionTLS12 || defaultConfig.InsecureSkipVerify {
		t.Fatalf("default TLS config is not strict: min=%d insecure=%t", defaultConfig.MinVersion, defaultConfig.InsecureSkipVerify)
	}
	if defaultConfig.RootCAs != nil || defaultConfig.VerifyConnection != nil {
		t.Fatalf("default TLS config should use system roots without overrides")
	}
	if defaultConfig.ServerName != "bmc.example.invalid" {
		t.Fatalf("default server name = %q", defaultConfig.ServerName)
	}

	legacyConfig, err := buildRedfishTLSConfig(base, &RedfishTLSConfig{MinVersion: "1.0"})
	if err != nil {
		t.Fatalf("legacy TLS config: %v", err)
	}
	if legacyConfig.MinVersion != tls.VersionTLS10 || legacyConfig.InsecureSkipVerify {
		t.Fatalf("legacy TLS config = min %d insecure %t", legacyConfig.MinVersion, legacyConfig.InsecureSkipVerify)
	}
	if legacyConfig.RootCAs != nil || legacyConfig.VerifyConnection != nil {
		t.Fatal("legacy min_version must not disable certificate or hostname verification")
	}
	// The explicit legacy setting is scoped to that one config only; a fresh
	// target config remains strict.
	otherConfig, err := buildRedfishTLSConfig(base, nil)
	if err != nil {
		t.Fatalf("fresh TLS config: %v", err)
	}
	if otherConfig.MinVersion != tls.VersionTLS12 || otherConfig.InsecureSkipVerify {
		t.Fatalf("legacy min_version leaked to another target: %+v", otherConfig)
	}

	certPEM := redfishGenerateUnrelatedCertPEM(t)
	caConfig, err := buildRedfishTLSConfig(base, &RedfishTLSConfig{CAPEM: certPEM})
	if err != nil {
		t.Fatalf("CA TLS config: %v", err)
	}
	if caConfig.RootCAs == nil || caConfig.InsecureSkipVerify {
		t.Fatalf("CA TLS config did not install a scoped root pool strictly: insecure=%t", caConfig.InsecureSkipVerify)
	}
	pinConfig, err := buildRedfishTLSConfig(base, &RedfishTLSConfig{PinnedCertPEM: certPEM})
	if err != nil {
		t.Fatalf("pinned cert config: %v", err)
	}
	if pinConfig.RootCAs == nil || pinConfig.VerifyConnection == nil || pinConfig.InsecureSkipVerify {
		t.Fatalf("pinned cert config is incomplete: %+v", pinConfig)
	}
	fingerprint := strings.ToUpper(hex.EncodeToString(makeFingerprintForTest(certPEM)))
	formattedFingerprint := fingerprint[0:2] + ":" + fingerprint[2:]
	fingerprintConfig, err := buildRedfishTLSConfig(base, &RedfishTLSConfig{PinnedCertSHA256: []string{formattedFingerprint}})
	if err != nil {
		t.Fatalf("fingerprint pin config: %v", err)
	}
	if fingerprintConfig.VerifyConnection == nil || fingerprintConfig.InsecureSkipVerify {
		t.Fatal("fingerprint pin must be an additional strict verification step")
	}
	invalidConfigs := []*RedfishTLSConfig{
		{MinVersion: "ssl3"},
		{MinVersion: "1.4"},
		{CAPEM: "not a certificate"},
		{PinnedCertPEM: "not a certificate"},
		{PinnedCertSHA256: []string{"abcd"}},
		{ServerName: "bad/name"},
	}
	for index, invalid := range invalidConfigs {
		if _, err := buildRedfishTLSConfig(base, invalid); err == nil {
			t.Fatalf("invalid TLS config #%d was accepted", index)
		}
	}
}

func makeFingerprintForTest(certPEM string) []byte {
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil {
		return nil
	}
	if _, err := x509.ParseCertificate(block.Bytes); err != nil {
		return nil
	}
	sum := sha256.Sum256(block.Bytes)
	return sum[:]
}

type redfishRecordingDoer struct {
	mu      sync.Mutex
	methods []string
	urls    []string
	headers []string
}

func (d *redfishRecordingDoer) Do(request *http.Request) (*http.Response, error) {
	d.mu.Lock()
	d.methods = append(d.methods, request.Method)
	d.urls = append(d.urls, request.URL.String())
	d.headers = append(d.headers, request.Header.Get("Authorization"))
	d.mu.Unlock()
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader("{\"@odata.id\":\"/redfish/v1/\",\"Id\":\"Synthetic\"}")),
		Request:    request,
	}, nil
}

type redfishRecordingRoundTripper struct {
	mu      sync.Mutex
	methods []string
}

func (r *redfishRecordingRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	r.mu.Lock()
	r.methods = append(r.methods, request.Method)
	r.mu.Unlock()
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader("{\"Members\":[]}")),
		Request:    request,
	}, nil
}

func TestRedfishGetOnlyWrappersAndInjectedHTTPBoundary(t *testing.T) {
	inMemoryHeader := "Basic synthetic-in-memory-only-header"
	doer := &redfishRecordingDoer{}
	client, err := NewRedfishClient(RedfishClientOptions{
		BaseURL: "https://bmc.example.invalid",
		Header:  http.Header{"Authorization": {inMemoryHeader}},
		Doer:    doer,
	})
	if err != nil {
		t.Fatalf("NewRedfishClient with Doer: %v", err)
	}
	resource, body, rerr := client.get(context.Background(), "/redfish/v1/Managers/1")
	if rerr != nil {
		t.Fatalf("client.get: %v", rerr)
	}
	if resource != "/redfish/v1/Managers/1" || !strings.Contains(string(body), "Synthetic") {
		t.Fatalf("get result = %q/%s", resource, body)
	}
	doer.mu.Lock()
	if len(doer.methods) != 1 || doer.methods[0] != http.MethodGet {
		t.Fatalf("injected Doer methods = %v, want one GET", doer.methods)
	}
	if doer.urls[0] != "https://bmc.example.invalid/redfish/v1/Managers/1" {
		t.Fatalf("injected Doer URL = %q", doer.urls[0])
	}
	if doer.headers[0] != inMemoryHeader {
		t.Fatalf("injected in-memory Authorization header was not passed through")
	}
	doer.mu.Unlock()

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		request, err := http.NewRequest(method, "https://bmc.example.invalid/redfish/v1/Actions/Synthetic.Reset", nil)
		if err != nil {
			t.Fatalf("build %s request: %v", method, err)
		}
		if _, err := client.doer.Do(request); !errors.Is(err, errRedfishMethodNotAllowed) {
			t.Fatalf("%s through client.doer error = %v, want GET-only rejection", method, err)
		}
		rtRequest, _ := http.NewRequest(method, "https://bmc.example.invalid/redfish/v1/Systems/1", nil)
		if _, err := (getOnlyRoundTripper{next: &redfishRecordingRoundTripper{}}).RoundTrip(rtRequest); !errors.Is(err, errRedfishMethodNotAllowed) {
			t.Fatalf("%s through getOnlyRoundTripper error = %v, want GET-only rejection", method, err)
		}
	}
	doer.mu.Lock()
	if len(doer.methods) != 1 {
		t.Fatalf("rejected methods reached injected Doer: %v", doer.methods)
	}
	doer.mu.Unlock()

	transport := &redfishRecordingRoundTripper{}
	transportClient, err := NewRedfishClient(RedfishClientOptions{
		BaseURL:   "https://bmc.example.invalid",
		Transport: transport,
	})
	if err != nil {
		t.Fatalf("NewRedfishClient with Transport: %v", err)
	}
	if _, _, rerr := transportClient.get(context.Background(), "/redfish/v1/Managers"); rerr != nil {
		t.Fatalf("transport client.get: %v", rerr)
	}
	postRequest, _ := http.NewRequest(http.MethodPost, "https://bmc.example.invalid/redfish/v1/Actions/Synthetic.Reset", nil)
	if _, err := transportClient.doer.Do(postRequest); !errors.Is(err, errRedfishMethodNotAllowed) {
		t.Fatalf("POST through transport client = %v, want GET-only rejection", err)
	}
	transport.mu.Lock()
	if len(transport.methods) != 1 || transport.methods[0] != http.MethodGet {
		t.Fatalf("injected Transport methods = %v, want one GET", transport.methods)
	}
	transport.mu.Unlock()
}
