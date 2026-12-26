package access

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestReadonlyFailureCategoriesMapToPolicyHints(t *testing.T) {
	categories := FailureCategories()
	if len(categories) != 8 {
		t.Fatalf("failure categories = %v, want 8 fixed values", categories)
	}
	seenRemediation := map[string]bool{}
	for _, category := range categories {
		if !IsValidFailureCategory(category) {
			t.Fatalf("category %q rejected", category)
		}
		hint := RemediationFor(category)
		if hint == "" {
			t.Fatalf("category %q has no remediation hint", category)
		}
		if seenRemediation[hint] {
			t.Fatalf("category %q reuses remediation hint %q", category, hint)
		}
		seenRemediation[hint] = true
		wantRetry := category == FailureCategoryTimeoutUnreachable
		if got := AutoRetryAllowedFor(category); got != wantRetry {
			t.Fatalf("AutoRetryAllowedFor(%q) = %v, want %v", category, got, wantRetry)
		}
	}
	if AutoRetryAllowedFor("raw synthetic-secret") || IsValidFailureCategory("raw synthetic-secret") {
		t.Fatal("arbitrary failure category must be rejected")
	}
	if RemediationFor("raw synthetic-secret") != "" {
		t.Fatal("invalid failure category must not derive a hint")
	}
}

func TestReadonlyEnumsAndProtocolWhitelistRejectArbitraryText(t *testing.T) {
	for _, status := range []string{ReadonlyStatusUnverified, ReadonlyStatusUsable, ReadonlyStatusDegraded, ReadonlyStatusUnavailable} {
		if !IsValidReadonlyStatus(status) {
			t.Fatalf("readonly status %q rejected", status)
		}
	}
	for _, bad := range []string{"", "usable", "readonly", "raw synthetic-secret"} {
		if IsValidReadonlyStatus(bad) {
			t.Fatalf("readonly status %q accepted", bad)
		}
	}
	for _, level := range []string{PermissionLevelReadonly, PermissionLevelOperator, PermissionLevelAdmin, PermissionLevelUnknown} {
		if !IsValidPermissionLevel(level) {
			t.Fatalf("permission level %q rejected", level)
		}
	}
	if IsValidPermissionLevel("root") || IsValidPermissionLevel("synthetic-secret") {
		t.Fatal("arbitrary permission level accepted")
	}
	if got, ok := NormalizeAuthProtocol("Password"); !ok || got != AuthProtocolPassword {
		t.Fatalf("password auth normalized to %q ok=%v", got, ok)
	}
	if got, ok := NormalizeAuthProtocol("publickey"); !ok || got != AuthProtocolPublicKey {
		t.Fatalf("publickey auth normalized to %q ok=%v", got, ok)
	}
	if got, ok := NormalizeTransportProtocol("SSH"); !ok || got != TransportProtocolSSH {
		t.Fatalf("ssh transport normalized to %q ok=%v", got, ok)
	}
	if got, ok := NormalizeTransportProtocol("tls"); !ok || got != TransportProtocolTLS {
		t.Fatalf("tls transport normalized to %q ok=%v", got, ok)
	}
	if got, ok := NormalizeTransportProtocol("FTP"); !ok || got != TransportProtocolFTP || got == TransportProtocolSFTP {
		t.Fatalf("ftp transport normalized to %q ok=%v, must stay distinct from sftp", got, ok)
	}
	if got, ok := NormalizeTransportProtocol("sftp"); !ok || got != TransportProtocolSFTP {
		t.Fatalf("sftp transport normalized to %q ok=%v", got, ok)
	}
	for _, bad := range []string{"", "raw synthetic-secret", "Authorization: Bearer synthetic-token", "made-up-protocol"} {
		if _, ok := NormalizeAuthProtocol(bad); ok {
			t.Fatalf("auth protocol %q accepted", bad)
		}
		if _, ok := NormalizeTransportProtocol(bad); ok {
			t.Fatalf("transport protocol %q accepted", bad)
		}
	}
}

func TestFTPTransportMetadataIsNormalizedAndProjectedAsFTPNotSFTP(t *testing.T) {
	if TransportProtocolFTP != "ftp" {
		t.Fatalf("TransportProtocolFTP = %q, want ftp", TransportProtocolFTP)
	}
	if TransportProtocolFTP == TransportProtocolSFTP {
		t.Fatal("ftp and sftp must be distinct transport protocol identifiers")
	}
	for _, input := range []string{"ftp", "FTP", " ftp "} {
		got, ok := NormalizeTransportProtocol(input)
		if !ok || got != TransportProtocolFTP || got == TransportProtocolSFTP {
			t.Fatalf("NormalizeTransportProtocol(%q) = %q ok=%v, want distinct ftp", input, got, ok)
		}
		if !IsValidTransportProtocol(input) {
			t.Fatalf("IsValidTransportProtocol(%q) = false", input)
		}
	}
	gotSFTP, ok := NormalizeTransportProtocol("SFTP")
	if !ok || gotSFTP != TransportProtocolSFTP || gotSFTP == TransportProtocolFTP {
		t.Fatalf("sftp transport normalized to %q ok=%v", gotSFTP, ok)
	}
	now := time.Date(2031, 4, 5, 6, 7, 8, 0, time.UTC)
	item := Credential{
		ID: "cred-ftp", ProjectID: "project-synthetic", Name: "fixture-ftp", TypeID: "os",
		TransportProtocol: "FTP", AuthProtocol: AuthProtocolPassword, PermissionLevel: PermissionLevelReadonly,
		ReadonlyStatus: ReadonlyStatusUsable, Applicability: []string{"protocol:ftp"},
	}
	view := viewOf(item, CredentialType{ID: "os"}, now)
	if view.TransportProtocol != TransportProtocolFTP || view.TransportProtocol == TransportProtocolSFTP {
		t.Fatalf("FTP metadata projected as %q, want ftp not sftp", view.TransportProtocol)
	}
	if len(view.Applicability) != 1 || view.Applicability[0] != "protocol:ftp" {
		t.Fatalf("FTP applicability projection = %v", view.Applicability)
	}
	raw, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"transport_protocol":"ftp"`) || strings.Contains(string(raw), `"transport_protocol":"sftp"`) {
		t.Fatalf("FTP view JSON was not projected as ftp: %s", raw)
	}
	sftpItem := item
	sftpItem.TransportProtocol = "sftp"
	sftpView := viewOf(sftpItem, CredentialType{ID: "os"}, now)
	if sftpView.TransportProtocol != TransportProtocolSFTP || sftpView.TransportProtocol == TransportProtocolFTP {
		t.Fatalf("SFTP metadata projected as %q, want sftp", sftpView.TransportProtocol)
	}
}

func TestDerivedExpiryStatusAndExpiredOverride(t *testing.T) {
	now := time.Date(2031, 4, 5, 6, 7, 8, 0, time.UTC)
	future := now.Add(time.Minute)
	expired := now.Add(-time.Minute)
	if got := ExpiryStatusAt(nil, now); got != ExpiryStatusNotApplicable {
		t.Fatalf("nil expiry status = %q", got)
	}
	if got := ExpiryStatusAt(&future, now); got != ExpiryStatusValid {
		t.Fatalf("future expiry status = %q", got)
	}
	if got := ExpiryStatusAt(&now, now); got != ExpiryStatusExpired {
		t.Fatalf("boundary expiry status = %q", got)
	}
	if got := EffectiveReadonlyStatus(ReadonlyStatusUsable, &future, now); got != ReadonlyStatusUsable {
		t.Fatalf("unexpired usable projected as %q", got)
	}
	if got := EffectiveReadonlyStatus(ReadonlyStatusUsable, &now, now); got != ReadonlyStatusUnavailable {
		t.Fatalf("boundary expired usable projected as %q", got)
	}
	if got := EffectiveReadonlyStatus(ReadonlyStatusDegraded, &expired, now); got != ReadonlyStatusUnavailable {
		t.Fatalf("expired degraded projected as %q", got)
	}
	if got := EffectiveReadonlyStatus(ReadonlyStatusUnverified, &future, now); got != ReadonlyStatusUnverified {
		t.Fatalf("unverified projection = %q", got)
	}
	if got := EffectiveReadonlyStatus("raw synthetic-secret", &future, now); got != ReadonlyStatusUnverified {
		t.Fatalf("invalid stored status must fail closed to unverified, got %q", got)
	}
}

func TestVerificationOutcomeStatusMapping(t *testing.T) {
	if got := readonlyStatusForVerification(true, nil); got != ReadonlyStatusUsable {
		t.Fatalf("success without limitations = %q", got)
	}
	if got := readonlyStatusForVerification(true, []string{"read_partial"}); got != ReadonlyStatusDegraded {
		t.Fatalf("success with limitations = %q", got)
	}
	for _, category := range FailureCategories() {
		if got := readonlyStatusForVerification(false, nil); got != ReadonlyStatusUnavailable {
			t.Fatalf("failure %q = %q", category, got)
		}
	}
}

func TestApplicabilityAndLimitationsAreSanitizedPublicCodes(t *testing.T) {
	applicability, ok := normalizeApplicability([]string{"module:synthetic.verify", "protocol:ssh", "range:rng-fixture", "module:synthetic.verify"})
	if !ok || len(applicability) != 3 || applicability[0] != "module:synthetic.verify" || applicability[1] != "protocol:ssh" || applicability[2] != "range:rng-fixture" {
		t.Fatalf("applicability = %v ok=%v", applicability, ok)
	}
	for _, bad := range [][]string{{"project:other-project"}, {"raw error synthetic-secret"}, {"Authorization=Bearer"}, {""}} {
		if _, ok := normalizeApplicability(bad); ok {
			t.Fatalf("applicability %v accepted", bad)
		}
	}
	limitations, ok := normalizeLimitations([]string{"READ_PARTIAL", "read_partial", "protocol_fallback"})
	if !ok || len(limitations) != 2 || limitations[0] != "protocol_fallback" || limitations[1] != "read_partial" {
		t.Fatalf("limitations = %v ok=%v", limitations, ok)
	}
	for _, bad := range [][]string{{"raw error synthetic-secret"}, {"token: synthetic-secret"}, {""}} {
		if _, ok := normalizeLimitations(bad); ok {
			t.Fatalf("limitations %v accepted", bad)
		}
	}
}

func TestCredentialViewProjectionHidesSecretAndSanitizesMetadata(t *testing.T) {
	now := time.Date(2031, 4, 5, 6, 7, 8, 0, time.UTC)
	verifiedAt := now.Add(-time.Minute)
	expiresAt := now.Add(time.Hour)
	secretValue := "fixture-secret-value-xyz"
	cipherMarker := "SYNTHETIC_CIPHERTEXT_MARKER"
	rawErrorMarker := "raw error synthetic-secret"
	item := Credential{
		ID: "cred-fixture", ProjectID: "project-synthetic", Name: "fixture-os", TypeID: "os",
		PublicFields: map[string]string{"username": "fixture-user"},
		Ciphertext:   []byte(cipherMarker), RangeIDs: []string{"rng-fixture"},
		Source: SourceRef{ID: "system.access.config", ModuleID: "system", ModulePath: []string{"system"}},
		Origin: OriginManual, Reusable: true, Validated: true, MaterialRevision: 2,
		ExpiresAt: &expiresAt, CreatedAt: now, UpdatedAt: now,
		AuthProtocol: "Password", TransportProtocol: "SSH", PermissionLevel: "admin",
		Applicability:  []string{"module:synthetic.verify", "project:other-project", rawErrorMarker},
		ReadonlyStatus: ReadonlyStatusDegraded, LastVerifiedAt: &verifiedAt,
		FailureCategory:    rawErrorMarker,
		VerificationSource: SourceRef{ID: "synthetic.verify:cap", Title: "Synthetic", ModuleID: "synthetic.verify", ModulePath: []string{"synthetic", "synthetic.verify"}, CapabilityID: "cap.readonly", Version: "1.0.0"},
		Limitations:        []string{"read_partial", rawErrorMarker},
	}
	decl := CredentialType{ID: "os", Fields: []FieldDecl{{Name: "username"}, {Name: "password", Secret: true}}}
	view := viewOf(item, decl, now)
	if view.ReadonlyStatus != ReadonlyStatusDegraded || view.ExpiryStatus != ExpiryStatusValid || view.PermissionLevel != PermissionLevelAdmin {
		t.Fatalf("view status = %+v", view)
	}
	if view.AuthProtocol != AuthProtocolPassword || view.TransportProtocol != TransportProtocolSSH {
		t.Fatalf("protocol projection = %q/%q", view.AuthProtocol, view.TransportProtocol)
	}
	if len(view.Applicability) != 1 || view.Applicability[0] != "module:synthetic.verify" {
		t.Fatalf("applicability projection = %v", view.Applicability)
	}
	if len(view.Limitations) != 1 || view.Limitations[0] != "read_partial" {
		t.Fatalf("limitations projection = %v", view.Limitations)
	}
	if view.FailureCategory != FailureCategoryUnknown || view.Remediation != RemediationFor(FailureCategoryUnknown) || view.AutoRetryAllowed {
		t.Fatalf("failure projection = %q remediation=%q auto=%v", view.FailureCategory, view.Remediation, view.AutoRetryAllowed)
	}
	if view.Source.ModulePath == nil || view.VerificationSource.ModulePath == nil {
		t.Fatal("module paths must be cloned as non-nil lists")
	}
	if view.LastVerifiedAt == &verifiedAt || view.LastVerifiedAt == nil || !view.LastVerifiedAt.Equal(verifiedAt) {
		t.Fatal("last verified timestamp was not cloned")
	}
	raw, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, forbidden := range []string{secretValue, cipherMarker, rawErrorMarker, "ciphertext", "SYNTHETIC_CIPHERTEXT"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("view JSON leaked %q: %s", forbidden, text)
		}
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"auth_protocol", "transport_protocol", "permission_level", "applicability", "readonly_status", "last_verified_at", "failure_category", "verification_source", "limitations", "expiry_status", "auto_retry_allowed", "remediation", "has_secret"} {
		if _, ok := decoded[key]; !ok {
			t.Fatalf("view JSON missing %q: %s", key, text)
		}
	}
	if _, ok := decoded["ciphertext"]; ok {
		t.Fatalf("view JSON must not expose ciphertext: %s", text)
	}
	// Expired stored usable status must project as unavailable and expired.
	expired := now.Add(-time.Second)
	item.ExpiresAt = &expired
	item.ReadonlyStatus = ReadonlyStatusUsable
	item.FailureCategory = ""
	item.Limitations = nil
	expiredView := viewOf(item, decl, now)
	if expiredView.ReadonlyStatus != ReadonlyStatusUnavailable || expiredView.ExpiryStatus != ExpiryStatusExpired || expiredView.AutoRetryAllowed {
		t.Fatalf("expired view = %+v", expiredView)
	}
	// Zero metadata projects as fail-closed defaults with non-null lists.
	item.ExpiresAt = nil
	item.ReadonlyStatus = ""
	item.PermissionLevel = ""
	item.AuthProtocol = ""
	item.TransportProtocol = ""
	item.LastVerifiedAt = nil
	item.FailureCategory = ""
	item.Applicability = nil
	item.VerificationSource = SourceRef{}
	emptyView := viewOf(item, decl, now)
	if emptyView.ReadonlyStatus != ReadonlyStatusUnverified || emptyView.PermissionLevel != PermissionLevelUnknown || emptyView.ExpiryStatus != ExpiryStatusNotApplicable || emptyView.AuthProtocol != "" || emptyView.TransportProtocol != "" || emptyView.AutoRetryAllowed {
		t.Fatalf("empty projection = %+v", emptyView)
	}
	emptyRaw, _ := json.Marshal(emptyView)
	if !strings.Contains(string(emptyRaw), `"applicability":[]`) || !strings.Contains(string(emptyRaw), `"limitations":[]`) {
		t.Fatalf("empty lists should project as JSON arrays: %s", emptyRaw)
	}
}
