package access_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	coreapi "ops-platform/platform/core/api"
	accessapi "ops-platform/platform/core/api/access"
	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
	"ops-platform/platform/core/internal/secretbox"
	"ops-platform/platform/core/internal/store"
)

const (
	fixtureProjectID       = "project-synthetic-a"
	fixtureOtherProjectID  = "project-synthetic-b"
	fixtureTargetAddress   = "192.0.2.10"
	fixtureSecondAddress   = "192.0.2.11"
	fixtureUsername        = "fixture-user"
	fixturePassword        = "fixture-synthetic-password-value"
	fixtureRotatedPassword = "fixture-synthetic-rotated-value"
	fixtureRawMarker       = "SYNTHETIC_RAW_SECRET_MARKER_9f41"
)

type testClock struct{ now time.Time }

func (c *testClock) Now() time.Time { return c.now }

// testVerificationAuthorizer is the controlled fake used by pure service unit tests; production wiring uses the runtime-backed authorizer.
type testVerificationAuthorizer struct{}

func (testVerificationAuthorizer) AuthorizeVerification(context.Context, accessapi.VerificationObservation) error {
	return nil
}

type testAccessFixture struct {
	memory         *store.MemoryStore
	service        *accessapi.Service
	box            *secretbox.Box
	types          []accessapi.CredentialType
	configSource   accessapi.SourceRef
	verifierSource accessapi.SourceRef
	clock          *testClock
	rangeID        string
}

func testCredentialTypes() []accessapi.CredentialType {
	return []accessapi.CredentialType{{ID: "os", Title: "Synthetic OS", Fields: []accessapi.FieldDecl{
		{Name: "username", Required: true},
		{Name: "password", Secret: true, Required: true},
		{Name: "port"},
	}}}
}

func newTestAccessFixture(t *testing.T, now time.Time) *testAccessFixture {
	t.Helper()
	memory := store.NewMemoryStore()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	box, err := secretbox.New(key)
	if err != nil {
		t.Fatal(err)
	}
	clock := &testClock{now: now.UTC()}
	service := accessapi.NewService(memory, box)
	service.Now = clock.Now
	service.VerificationAuthorizer = testVerificationAuthorizer{}
	f := &testAccessFixture{
		memory: memory, service: service, box: box, types: testCredentialTypes(), clock: clock,
		configSource:   accessapi.SourceRef{ID: "system.access.config", Title: "Synthetic Config", ModuleID: "system", ModulePath: []string{"system"}, CapabilityID: "system.access.config", Version: "1.0.0"},
		verifierSource: accessapi.SourceRef{ID: "synthetic.verify:synthetic.verify.readonly", Title: "Synthetic Readonly Verifier", ModuleID: "synthetic.verify", ModulePath: []string{"synthetic", "synthetic.verify"}, CapabilityID: "synthetic.verify.readonly", Version: "1.0.0"},
	}
	ranges, err := service.ReplaceRanges(context.Background(), fixtureProjectID, []accessapi.RangeInput{{Category: "physical_os", Input: fixtureTargetAddress}}, f.configSource)
	if err != nil || len(ranges) != 1 {
		t.Fatalf("ranges = %+v err=%v", ranges, err)
	}
	f.rangeID = ranges[0].ID
	return f
}

func (f *testAccessFixture) createCredential(t *testing.T, projectID, name, password string, rangeIDs []string) accessapi.CredentialView {
	t.Helper()
	view, err := f.service.UpsertCredential(context.Background(), projectID, "", accessapi.CredentialInput{
		Name: name, TypeID: "os", Fields: map[string]string{"username": fixtureUsername, "password": password}, RangeIDs: rangeIDs,
	}, f.types, f.configSource)
	if err != nil {
		t.Fatalf("create credential: %v", err)
	}
	return view
}

func fixtureObservation(projectID, credentialID string, observedAt time.Time) accessapi.VerificationObservation {
	return accessapi.VerificationObservation{
		ProjectID: projectID, CredentialID: credentialID,
		Source:      accessapi.SourceRef{ID: "synthetic.verify:synthetic.verify.readonly", Title: "Synthetic Readonly Verifier", ModuleID: "synthetic.verify", ModulePath: []string{"synthetic", "synthetic.verify"}, CapabilityID: "synthetic.verify.readonly", Version: "1.0.0"},
		ExecutionID: "exec-synthetic-readonly", ActionID: "action-synthetic-readonly", ObservedAt: observedAt,
		MaterialRevision: 1,
		Success:          true, AuthProtocol: "password", TransportProtocol: "ssh", PermissionLevel: "readonly",
		Applicability: []string{"module:synthetic.verify", "protocol:ssh", "range:rng-fixture"},
	}
}

func (f *testAccessFixture) viewByID(t *testing.T, projectID, credentialID string) (accessapi.CredentialView, bool) {
	t.Helper()
	views, err := f.service.ListCredentials(context.Background(), projectID, f.types)
	if err != nil {
		t.Fatal(err)
	}
	for _, view := range views {
		if view.ID == credentialID {
			return view, true
		}
	}
	return accessapi.CredentialView{}, false
}

func TestManualAndDiscoveredCredentialsStartUnverified(t *testing.T) {
	base := time.Date(2032, 1, 2, 3, 4, 5, 0, time.UTC)
	f := newTestAccessFixture(t, base)
	manual := f.createCredential(t, fixtureProjectID, "fixture-manual", fixturePassword, []string{f.rangeID})
	if manual.ReadonlyStatus != accessapi.ReadonlyStatusUnverified || manual.PermissionLevel != accessapi.PermissionLevelUnknown {
		t.Fatalf("manual initial view = %+v", manual)
	}
	if manual.ExpiryStatus != accessapi.ExpiryStatusNotApplicable || manual.AutoRetryAllowed || manual.Remediation != "" || manual.LastVerifiedAt != nil || manual.FailureCategory != "" || manual.VerificationSource.ID != "" || len(manual.Applicability) != 0 || len(manual.Limitations) != 0 {
		t.Fatalf("manual initial readiness = %+v", manual)
	}
	if !manual.Validated || !manual.HasSecret {
		t.Fatalf("legacy flags = %+v", manual)
	}
	stored, err := f.memory.GetCredential(context.Background(), fixtureProjectID, manual.ID)
	if err != nil || stored.ReadonlyStatus != accessapi.ReadonlyStatusUnverified || stored.PermissionLevel != accessapi.PermissionLevelUnknown || !stored.Validated {
		t.Fatalf("stored manual = %+v err=%v", stored, err)
	}
	expires := base.Add(time.Hour)
	discovered, err := f.service.RecordDiscovered(context.Background(), fixtureProjectID, accessapi.DiscoveredInput{
		Name: "fixture-discovered", TypeID: "os", Fields: map[string]string{"username": fixtureUsername, "password": "fixture-synthetic-discovered-secret"},
		Reusable: true, Validated: true, ExpiresAt: &expires,
	}, f.verifierSource, f.types)
	if err != nil {
		t.Fatalf("record discovered: %v", err)
	}
	if discovered.ReadonlyStatus != accessapi.ReadonlyStatusUnverified || discovered.ExpiryStatus != accessapi.ExpiryStatusValid || !discovered.Validated {
		t.Fatalf("discovered initial view = %+v", discovered)
	}
	view, ok := f.viewByID(t, fixtureProjectID, discovered.ID)
	if !ok || view.ReadonlyStatus != accessapi.ReadonlyStatusUnverified || view.ExpiryStatus != accessapi.ExpiryStatusValid || view.PermissionLevel != accessapi.PermissionLevelUnknown || view.AutoRetryAllowed {
		t.Fatalf("discovered listed view = %+v ok=%v", view, ok)
	}
}

func TestRecordVerificationPersistsFTPTransportDistinctFromSFTP(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2032, 1, 2, 3, 4, 5, 0, time.UTC)
	f := newTestAccessFixture(t, base)
	created := f.createCredential(t, fixtureProjectID, "fixture-ftp-transport", fixturePassword, []string{f.rangeID})
	if accessapi.TransportProtocolFTP != "ftp" || accessapi.TransportProtocolFTP == accessapi.TransportProtocolSFTP {
		t.Fatalf("FTP transport constant = %q, want distinct ftp", accessapi.TransportProtocolFTP)
	}
	obs := fixtureObservation(fixtureProjectID, created.ID, base)
	obs.TransportProtocol = "FTP"
	view, err := f.service.RecordVerification(ctx, obs)
	if err != nil {
		t.Fatalf("record ftp observation: %v", err)
	}
	if view.TransportProtocol != "ftp" || view.TransportProtocol == accessapi.TransportProtocolSFTP {
		t.Fatalf("FTP verification projected transport %q, want distinct ftp", view.TransportProtocol)
	}
	stored, err := f.memory.GetCredential(ctx, fixtureProjectID, created.ID)
	if err != nil || stored.TransportProtocol != "ftp" || stored.TransportProtocol == accessapi.TransportProtocolSFTP {
		t.Fatalf("FTP stored transport = %q err=%v, want ftp not sftp", stored.TransportProtocol, err)
	}
	listed, ok := f.viewByID(t, fixtureProjectID, created.ID)
	if !ok || listed.TransportProtocol != accessapi.TransportProtocolFTP || listed.TransportProtocol == accessapi.TransportProtocolSFTP {
		t.Fatalf("FTP listed view = %+v ok=%v", listed, ok)
	}
	obs = fixtureObservation(fixtureProjectID, created.ID, base)
	obs.TransportProtocol = "SFTP"
	view, err = f.service.RecordVerification(ctx, obs)
	if err != nil {
		t.Fatalf("record sftp observation: %v", err)
	}
	if view.TransportProtocol != "sftp" || view.TransportProtocol == accessapi.TransportProtocolFTP {
		t.Fatalf("SFTP verification projected transport %q, want sftp", view.TransportProtocol)
	}
	stored, err = f.memory.GetCredential(ctx, fixtureProjectID, created.ID)
	if err != nil || stored.TransportProtocol != "sftp" || stored.TransportProtocol == accessapi.TransportProtocolFTP {
		t.Fatalf("SFTP stored transport = %q err=%v, want sftp", stored.TransportProtocol, err)
	}
}

func TestRecordVerificationStateMachineCoversEveryFailureCategory(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2032, 1, 2, 3, 4, 5, 0, time.UTC)
	f := newTestAccessFixture(t, base)
	created := f.createCredential(t, fixtureProjectID, "fixture-state-machine", fixturePassword, []string{f.rangeID})

	// unverified -> readonly_usable
	obs := fixtureObservation(fixtureProjectID, created.ID, base)
	view, err := f.service.RecordVerification(ctx, obs)
	if err != nil {
		t.Fatalf("record usable: %v", err)
	}
	if view.ReadonlyStatus != accessapi.ReadonlyStatusUsable || view.ExpiryStatus != accessapi.ExpiryStatusNotApplicable || view.AutoRetryAllowed || view.Remediation != "" {
		t.Fatalf("usable view = %+v", view)
	}
	if view.AuthProtocol != accessapi.AuthProtocolPassword || view.TransportProtocol != accessapi.TransportProtocolSSH || view.PermissionLevel != accessapi.PermissionLevelReadonly {
		t.Fatalf("protocol/permission projection = %+v", view)
	}
	if !reflect.DeepEqual(view.Applicability, []string{"module:synthetic.verify", "protocol:ssh", "range:rng-fixture"}) {
		t.Fatalf("applicability = %v", view.Applicability)
	}
	if view.LastVerifiedAt == nil || !view.LastVerifiedAt.Equal(base) || view.VerificationSource.ModuleID != "synthetic.verify" || view.VerificationSource.CapabilityID != "synthetic.verify.readonly" || !reflect.DeepEqual(view.VerificationSource.ModulePath, []string{"synthetic", "synthetic.verify"}) {
		t.Fatalf("verification source/time = %+v %v", view.VerificationSource, view.LastVerifiedAt)
	}
	if view.FailureCategory != "" || len(view.Limitations) != 0 {
		t.Fatalf("usable failure/limitations = %+v", view)
	}
	stored, err := f.memory.GetCredential(ctx, fixtureProjectID, created.ID)
	if err != nil || stored.ReadonlyStatus != accessapi.ReadonlyStatusUsable || stored.AuthProtocol != "password" || stored.TransportProtocol != "ssh" || stored.PermissionLevel != "readonly" || stored.LastVerifiedAt == nil || !stored.LastVerifiedAt.Equal(base) || stored.VerificationSource.CapabilityID != "synthetic.verify.readonly" || len(stored.Applicability) != 3 {
		t.Fatalf("stored usable = %+v err=%v", stored, err)
	}

	// readonly_usable -> degraded (success with limitations)
	clock := base.Add(time.Second)
	f.clock.now = clock
	obs = fixtureObservation(fixtureProjectID, created.ID, clock)
	obs.Limitations = []string{"read_partial", "READ_PARTIAL"}
	view, err = f.service.RecordVerification(ctx, obs)
	if err != nil {
		t.Fatalf("record degraded: %v", err)
	}
	if view.ReadonlyStatus != accessapi.ReadonlyStatusDegraded || !reflect.DeepEqual(view.Limitations, []string{"read_partial"}) || view.AutoRetryAllowed || view.FailureCategory != "" || view.Remediation != "" {
		t.Fatalf("degraded view = %+v", view)
	}

	// degraded -> unavailable for every failure category, with only timeout_unreachable retryable.
	for index, category := range accessapi.FailureCategories() {
		clock = base.Add(time.Duration(index+2) * time.Second)
		f.clock.now = clock
		obs = fixtureObservation(fixtureProjectID, created.ID, clock)
		obs.Success = false
		obs.FailureCategory = category
		obs.PermissionLevel = "unknown"
		obs.TransportProtocol = "tls"
		view, err = f.service.RecordVerification(ctx, obs)
		if err != nil {
			t.Fatalf("record failure %s: %v", category, err)
		}
		wantRetry := category == accessapi.FailureCategoryTimeoutUnreachable
		if view.ReadonlyStatus != accessapi.ReadonlyStatusUnavailable || view.FailureCategory != category || view.AutoRetryAllowed != wantRetry {
			t.Fatalf("failure %s view = %+v", category, view)
		}
		if view.Remediation != accessapi.RemediationFor(category) || view.Remediation == "" {
			t.Fatalf("failure %s remediation = %q", category, view.Remediation)
		}
		if view.LastVerifiedAt == nil || !view.LastVerifiedAt.Equal(clock) || view.VerificationSource.ModuleID != "synthetic.verify" {
			t.Fatalf("failure %s source/time = %+v %v", category, view.VerificationSource, view.LastVerifiedAt)
		}
		if view.PermissionLevel != accessapi.PermissionLevelUnknown || view.TransportProtocol != accessapi.TransportProtocolTLS {
			t.Fatalf("failure %s profile = %+v", category, view)
		}
		stored, err = f.memory.GetCredential(ctx, fixtureProjectID, created.ID)
		if err != nil || stored.ReadonlyStatus != accessapi.ReadonlyStatusUnavailable || stored.FailureCategory != category || stored.AutoRetryAllowed != wantRetry {
			t.Fatalf("stored failure %s = %+v err=%v", category, stored, err)
		}
		// Reading the projection must never auto-retry or auto-restore readiness.
		projected, ok := f.viewByID(t, fixtureProjectID, created.ID)
		if !ok || projected.ReadonlyStatus != accessapi.ReadonlyStatusUnavailable || projected.FailureCategory != category || projected.AutoRetryAllowed != wantRetry {
			t.Fatalf("projected failure %s = %+v ok=%v", category, projected, ok)
		}
	}

	// unavailable -> explicit re-verification -> readonly_usable clears failure classification.
	clock = base.Add(30 * time.Second)
	f.clock.now = clock
	obs = fixtureObservation(fixtureProjectID, created.ID, clock)
	obs.Applicability = []string{"module:synthetic.verify", "protocol:ssh"}
	view, err = f.service.RecordVerification(ctx, obs)
	if err != nil {
		t.Fatalf("reverify success: %v", err)
	}
	if view.ReadonlyStatus != accessapi.ReadonlyStatusUsable || view.FailureCategory != "" || view.AutoRetryAllowed || view.Remediation != "" || len(view.Limitations) != 0 {
		t.Fatalf("reverified view = %+v", view)
	}
	if view.LastVerifiedAt == nil || !view.LastVerifiedAt.Equal(clock) || len(view.Applicability) != 2 {
		t.Fatalf("reverified metadata = %+v", view)
	}
	stored, err = f.memory.GetCredential(ctx, fixtureProjectID, created.ID)
	if err != nil || stored.ReadonlyStatus != accessapi.ReadonlyStatusUsable || stored.FailureCategory != "" || stored.AutoRetryAllowed {
		t.Fatalf("stored reverified = %+v err=%v", stored, err)
	}
}

func TestRecordVerificationRejectsUntrustedOrIllegalInputWithoutLeakingRawText(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2032, 1, 2, 3, 4, 5, 0, time.UTC)
	f := newTestAccessFixture(t, base)
	created := f.createCredential(t, fixtureProjectID, "fixture-validation", fixturePassword, []string{f.rangeID})
	obs := fixtureObservation(fixtureProjectID, created.ID, base)
	if _, err := f.service.RecordVerification(ctx, obs); err != nil {
		t.Fatalf("seed usable: %v", err)
	}
	before, err := f.memory.GetCredential(ctx, fixtureProjectID, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	// Move the clock forward so the baseline observation stays valid while rejected attempts cannot mutate state.
	f.clock.now = base.Add(time.Hour)
	type testCase struct {
		name   string
		mutate func(*accessapi.VerificationObservation)
	}
	cases := []testCase{
		{"missing project", func(o *accessapi.VerificationObservation) { o.ProjectID = "" }},
		{"missing credential", func(o *accessapi.VerificationObservation) { o.CredentialID = " " }},
		{"missing execution", func(o *accessapi.VerificationObservation) { o.ExecutionID = "" }},
		{"missing action", func(o *accessapi.VerificationObservation) { o.ActionID = "" }},
		{"zero observed time", func(o *accessapi.VerificationObservation) { o.ObservedAt = time.Time{} }},
		{"future observed time", func(o *accessapi.VerificationObservation) { o.ObservedAt = f.clock.now.Add(time.Second) }},
		{"zero material revision", func(o *accessapi.VerificationObservation) { o.MaterialRevision = 0 }},
		{"negative material revision", func(o *accessapi.VerificationObservation) { o.MaterialRevision = -1 }},
		{"source missing module", func(o *accessapi.VerificationObservation) { o.Source.ModuleID = "" }},
		{"source missing capability", func(o *accessapi.VerificationObservation) { o.Source.CapabilityID = "" }},
		{"source missing path", func(o *accessapi.VerificationObservation) { o.Source.ModulePath = nil }},
		{"source blank path segment", func(o *accessapi.VerificationObservation) { o.Source.ModulePath = []string{"synthetic", " "} }},
		{"success carrying failure category", func(o *accessapi.VerificationObservation) { o.FailureCategory = accessapi.FailureCategoryAuthFailed }},
		{"failure without category", func(o *accessapi.VerificationObservation) { o.Success = false; o.FailureCategory = "" }},
		{"failure raw category", func(o *accessapi.VerificationObservation) { o.Success = false; o.FailureCategory = fixtureRawMarker }},
		{"raw permission level", func(o *accessapi.VerificationObservation) { o.PermissionLevel = "Bearer " + fixtureRawMarker }},
		{"raw auth protocol", func(o *accessapi.VerificationObservation) {
			o.AuthProtocol = "Authorization: Bearer " + fixtureRawMarker
		}},
		{"raw transport protocol", func(o *accessapi.VerificationObservation) { o.TransportProtocol = "SSH-2.0-" + fixtureRawMarker }},
		{"raw limitation error", func(o *accessapi.VerificationObservation) {
			o.Limitations = []string{"403 forbidden " + fixtureRawMarker}
		}},
		{"raw applicability error", func(o *accessapi.VerificationObservation) {
			o.Applicability = []string{"raw error " + fixtureRawMarker}
		}},
		{"applicability tries to bind another project", func(o *accessapi.VerificationObservation) { o.Applicability = []string{"project:project-synthetic-b"} }},
	}
	for _, tc := range cases {
		candidate := fixtureObservation(fixtureProjectID, created.ID, base.Add(30*time.Second))
		tc.mutate(&candidate)
		if _, err := f.service.RecordVerification(ctx, candidate); err == nil {
			t.Fatalf("%s: invalid observation was accepted", tc.name)
		} else {
			message := err.Error()
			for _, forbidden := range []string{fixtureRawMarker, fixturePassword, "Authorization", "Bearer "} {
				if strings.Contains(message, forbidden) {
					t.Fatalf("%s: error leaked raw input %q: %s", tc.name, forbidden, message)
				}
			}
		}
		after, err := f.memory.GetCredential(ctx, fixtureProjectID, created.ID)
		if err != nil {
			t.Fatal(err)
		}
		if after.ReadonlyStatus != before.ReadonlyStatus || after.FailureCategory != before.FailureCategory || after.AuthProtocol != before.AuthProtocol || after.TransportProtocol != before.TransportProtocol || after.PermissionLevel != before.PermissionLevel || !reflect.DeepEqual(after.Limitations, before.Limitations) || !reflect.DeepEqual(after.Applicability, before.Applicability) || !bytes.Equal(after.Ciphertext, before.Ciphertext) {
			t.Fatalf("%s: rejected observation mutated credential", tc.name)
		}
	}
}

func TestRecordVerificationIsProjectIsolatedAndOptionalInterfaceFailsClosed(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2032, 1, 2, 3, 4, 5, 0, time.UTC)
	f := newTestAccessFixture(t, base)
	first := f.createCredential(t, fixtureProjectID, "fixture-project-a", fixturePassword, []string{f.rangeID})
	rangesB, err := f.service.ReplaceRanges(ctx, fixtureOtherProjectID, []accessapi.RangeInput{{Category: "physical_os", Input: fixtureTargetAddress}}, f.configSource)
	if err != nil || len(rangesB) != 1 {
		t.Fatalf("rangesB = %+v err=%v", rangesB, err)
	}
	second := f.createCredential(t, fixtureOtherProjectID, "fixture-project-b", "fixture-other-project-password", []string{rangesB[0].ID})
	if _, err := f.service.RecordVerification(ctx, fixtureObservation(fixtureProjectID, second.ID, base)); !errors.Is(err, accessapi.ErrNotFound) {
		t.Fatalf("cross-project verification err = %v, want ErrNotFound", err)
	}
	if _, err := f.service.RecordVerification(ctx, fixtureObservation(fixtureOtherProjectID, first.ID, base)); !errors.Is(err, accessapi.ErrNotFound) {
		t.Fatalf("cross-project verification err = %v, want ErrNotFound", err)
	}
	if _, ok := f.viewByID(t, fixtureProjectID, second.ID); ok {
		t.Fatal("project B credential listed in project A")
	}
	if _, ok := f.viewByID(t, fixtureOtherProjectID, first.ID); ok {
		t.Fatal("project A credential listed in project B")
	}
	view, ok := f.viewByID(t, fixtureProjectID, first.ID)
	if !ok || view.ReadonlyStatus != accessapi.ReadonlyStatusUnverified {
		t.Fatalf("rejected cross-project writes changed project A: %+v ok=%v", view, ok)
	}
	viewB, ok := f.viewByID(t, fixtureOtherProjectID, second.ID)
	if !ok || viewB.ReadonlyStatus != accessapi.ReadonlyStatusUnverified {
		t.Fatalf("rejected cross-project writes changed project B: %+v ok=%v", viewB, ok)
	}
	// A legacy Repository implementation without the optional verification extension must fail explicitly, not fall back to a full upsert.
	type repositoryOnly struct{ accessapi.Repository }
	limited := accessapi.NewService(repositoryOnly{Repository: f.memory}, f.box)
	limited.Now = f.clock.Now
	limited.VerificationAuthorizer = testVerificationAuthorizer{}
	if _, err := limited.RecordVerification(ctx, fixtureObservation(fixtureProjectID, first.ID, base)); err == nil || !strings.Contains(err.Error(), "not supported") {
		t.Fatalf("repository without verification support err = %v", err)
	}
	stored, err := f.memory.GetCredential(ctx, fixtureProjectID, first.ID)
	if err != nil || stored.ReadonlyStatus != accessapi.ReadonlyStatusUnverified {
		t.Fatalf("unsupported repository changed credential: %+v err=%v", stored, err)
	}
}

func TestManualUpdateResetsVerificationButKeepsLegacyValidatedFlag(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2032, 1, 2, 3, 4, 5, 0, time.UTC)
	f := newTestAccessFixture(t, base)
	created := f.createCredential(t, fixtureProjectID, "fixture-reset", fixturePassword, []string{f.rangeID})
	if _, err := f.service.RecordVerification(ctx, fixtureObservation(fixtureProjectID, created.ID, base)); err != nil {
		t.Fatalf("verify before reset: %v", err)
	}
	before, err := f.memory.GetCredential(ctx, fixtureProjectID, created.ID)
	if err != nil || before.MaterialRevision != 1 || before.ReadonlyStatus != accessapi.ReadonlyStatusUsable {
		t.Fatalf("before reset = %+v err=%v", before, err)
	}
	updated, err := f.service.UpsertCredential(ctx, fixtureProjectID, created.ID, accessapi.CredentialInput{
		Name: "fixture-reset", TypeID: "os", Fields: map[string]string{"username": fixtureUsername, "password": fixtureRotatedPassword}, RangeIDs: []string{f.rangeID},
	}, f.types, f.configSource)
	if err != nil {
		t.Fatalf("manual update: %v", err)
	}
	if updated.ReadonlyStatus != accessapi.ReadonlyStatusUnverified || updated.PermissionLevel != accessapi.PermissionLevelUnknown || updated.AuthProtocol != "" || updated.TransportProtocol != "" || len(updated.Applicability) != 0 || updated.LastVerifiedAt != nil || updated.FailureCategory != "" || updated.VerificationSource.ID != "" || len(updated.VerificationSource.ModulePath) != 0 || len(updated.Limitations) != 0 || updated.AutoRetryAllowed || updated.Remediation != "" {
		t.Fatalf("manual update did not reset verification metadata: %+v", updated)
	}
	if !updated.Validated || updated.MaterialRevision != 2 {
		t.Fatalf("legacy validated/material revision = %+v", updated)
	}
	after, err := f.memory.GetCredential(ctx, fixtureProjectID, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.ReadonlyStatus != accessapi.ReadonlyStatusUnverified || after.PermissionLevel != accessapi.PermissionLevelUnknown || after.LastVerifiedAt != nil || after.FailureCategory != "" || after.VerificationSource.ID != "" || after.AuthProtocol != "" || after.TransportProtocol != "" || len(after.Applicability) != 0 || len(after.Limitations) != 0 || !after.Validated || after.MaterialRevision != 2 {
		t.Fatalf("stored reset row = %+v", after)
	}
	if bytes.Equal(before.Ciphertext, after.Ciphertext) || bytes.Contains(after.Ciphertext, []byte(fixtureRotatedPassword)) {
		t.Fatal("manual update must re-encrypt new material and never store plaintext")
	}
	fields, err := f.service.DecryptFields(ctx, fixtureProjectID, created.ID, f.types)
	if err != nil || fields["password"] != fixtureRotatedPassword {
		t.Fatalf("decrypted rotated fields = %v err=%v", fields, err)
	}
	// Re-verification is explicit and works after the reset.
	currentObservation := fixtureObservation(fixtureProjectID, created.ID, base)
	currentObservation.MaterialRevision = updated.MaterialRevision
	view, err := f.service.RecordVerification(ctx, currentObservation)
	if err != nil || view.ReadonlyStatus != accessapi.ReadonlyStatusUsable {
		t.Fatalf("reverify after reset = %+v err=%v", view, err)
	}
	// A binding-only manual update is still a manual update and resets readiness again.
	ranges, err := f.service.ReplaceRanges(ctx, fixtureProjectID, []accessapi.RangeInput{{Category: "physical_os", Input: fixtureTargetAddress + " " + fixtureSecondAddress}}, f.configSource)
	if err != nil || len(ranges) != 2 {
		t.Fatalf("expanded ranges = %+v err=%v", ranges, err)
	}
	bound, err := f.service.UpsertCredential(ctx, fixtureProjectID, created.ID, accessapi.CredentialInput{
		Name: "fixture-reset", TypeID: "os", Fields: map[string]string{"username": fixtureUsername, "password": fixtureRotatedPassword}, RangeIDs: []string{ranges[0].ID, ranges[1].ID},
	}, f.types, f.configSource)
	if err != nil {
		t.Fatalf("binding update: %v", err)
	}
	if bound.MaterialRevision != 2 || bound.ReadonlyStatus != accessapi.ReadonlyStatusUnverified || bound.LastVerifiedAt != nil || bound.VerificationSource.ID != "" || !bound.Validated {
		t.Fatalf("binding update readiness = %+v", bound)
	}
}

func TestStaleExecutionRevisionCannotMarkResetCredentialUsable(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2032, 1, 2, 3, 4, 5, 0, time.UTC)
	f := newTestAccessFixture(t, base)
	created := f.createCredential(t, fixtureProjectID, "fixture-stale-revision", fixturePassword, []string{f.rangeID})
	oldExecutionObservation := fixtureObservation(fixtureProjectID, created.ID, base)
	if _, err := f.service.RecordVerification(ctx, oldExecutionObservation); err != nil {
		t.Fatalf("initial verification: %v", err)
	}
	updated, err := f.service.UpsertCredential(ctx, fixtureProjectID, created.ID, accessapi.CredentialInput{
		Name: "fixture-stale-revision", TypeID: "os", Fields: map[string]string{"username": fixtureUsername, "password": fixtureRotatedPassword}, RangeIDs: []string{f.rangeID},
	}, f.types, f.configSource)
	if err != nil || updated.MaterialRevision != 2 || updated.ReadonlyStatus != accessapi.ReadonlyStatusUnverified {
		t.Fatalf("manual reset = %+v err=%v", updated, err)
	}
	resetRow, err := f.memory.GetCredential(ctx, fixtureProjectID, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	// The old execution started with revision 1 and later finishes; it must not overwrite the revision 2 reset.
	f.clock.now = base.Add(time.Second)
	oldExecutionObservation.ObservedAt = f.clock.now
	if _, err := f.service.RecordVerification(ctx, oldExecutionObservation); !errors.Is(err, accessapi.ErrConflict) {
		t.Fatalf("stale revision err = %v, want ErrConflict", err)
	}
	afterStale, err := f.memory.GetCredential(ctx, fixtureProjectID, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if afterStale.ReadonlyStatus != accessapi.ReadonlyStatusUnverified || afterStale.PermissionLevel != accessapi.PermissionLevelUnknown || afterStale.LastVerifiedAt != nil || afterStale.FailureCategory != "" || afterStale.VerificationSource.ID != "" || afterStale.MaterialRevision != 2 || !bytes.Equal(afterStale.Ciphertext, resetRow.Ciphertext) || !reflect.DeepEqual(afterStale.Applicability, []string{}) || !reflect.DeepEqual(afterStale.Limitations, []string{}) {
		t.Fatalf("stale result changed reset credential: %+v", afterStale)
	}
	// A fresh execution that resolved revision 2 can explicitly verify the new material.
	fresh := fixtureObservation(fixtureProjectID, created.ID, f.clock.now)
	fresh.MaterialRevision = updated.MaterialRevision
	view, err := f.service.RecordVerification(ctx, fresh)
	if err != nil || view.ReadonlyStatus != accessapi.ReadonlyStatusUsable || view.MaterialRevision != 2 {
		t.Fatalf("fresh revision verification = %+v err=%v", view, err)
	}
	// Even after a new success, an old execution result remains rejected.
	if _, err := f.service.RecordVerification(ctx, oldExecutionObservation); !errors.Is(err, accessapi.ErrConflict) {
		t.Fatalf("late stale revision err = %v, want ErrConflict", err)
	}
	afterFresh, err := f.memory.GetCredential(ctx, fixtureProjectID, created.ID)
	if err != nil || afterFresh.ReadonlyStatus != accessapi.ReadonlyStatusUsable || afterFresh.MaterialRevision != 2 || !bytes.Equal(afterFresh.Ciphertext, resetRow.Ciphertext) {
		t.Fatalf("late stale result changed fresh verification: %+v err=%v", afterFresh, err)
	}
}

func TestRecordVerificationRejectsWhenAuthorizerNotConfigured(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2032, 1, 2, 3, 4, 5, 0, time.UTC)
	f := newTestAccessFixture(t, base)
	created := f.createCredential(t, fixtureProjectID, "fixture-no-authorizer", fixturePassword, []string{f.rangeID})
	f.service.VerificationAuthorizer = nil
	if _, err := f.service.RecordVerification(ctx, fixtureObservation(fixtureProjectID, created.ID, base)); err == nil || !strings.Contains(err.Error(), "authorizer is not configured") {
		t.Fatalf("unconfigured authorizer err = %v", err)
	}
	stored, err := f.memory.GetCredential(ctx, fixtureProjectID, created.ID)
	if err != nil || stored.ReadonlyStatus != accessapi.ReadonlyStatusUnverified || stored.LastVerifiedAt != nil || stored.VerificationSource.ID != "" {
		t.Fatalf("unconfigured authorizer mutated credential: %+v err=%v", stored, err)
	}
}
func TestExpiredLeaseOverridesViewAndBlocksDecrypt(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2032, 1, 2, 3, 4, 5, 0, time.UTC)
	f := newTestAccessFixture(t, base)
	expires := base.Add(time.Hour)
	secret := "fixture-synthetic-discovered-secret"
	discovered, err := f.service.RecordDiscovered(ctx, fixtureProjectID, accessapi.DiscoveredInput{
		Name: "fixture-expiring", TypeID: "os", Fields: map[string]string{"username": fixtureUsername, "password": secret},
		Reusable: true, Validated: true, ExpiresAt: &expires,
	}, f.verifierSource, f.types)
	if err != nil {
		t.Fatalf("record discovered: %v", err)
	}
	view, err := f.service.RecordVerification(ctx, fixtureObservation(fixtureProjectID, discovered.ID, base))
	if err != nil || view.ReadonlyStatus != accessapi.ReadonlyStatusUsable || view.ExpiryStatus != accessapi.ExpiryStatusValid {
		t.Fatalf("verified discovered view = %+v err=%v", view, err)
	}
	fields, err := f.service.DecryptFields(ctx, fixtureProjectID, discovered.ID, f.types)
	if err != nil || fields["password"] != secret {
		t.Fatalf("valid lease decrypt = %v err=%v", fields, err)
	}
	// Advance server time beyond the lease; the stored last status may remain usable but public projection and decrypt must not.
	f.clock.now = base.Add(2 * time.Hour)
	projected, ok := f.viewByID(t, fixtureProjectID, discovered.ID)
	if !ok || projected.ReadonlyStatus != accessapi.ReadonlyStatusUnavailable || projected.ExpiryStatus != accessapi.ExpiryStatusExpired || projected.AutoRetryAllowed {
		t.Fatalf("expired projection = %+v ok=%v", projected, ok)
	}
	if _, err := f.service.DecryptFields(ctx, fixtureProjectID, discovered.ID, f.types); err == nil || !strings.Contains(err.Error(), "expired") {
		t.Fatalf("expired decrypt err = %v", err)
	} else if strings.Contains(err.Error(), secret) {
		t.Fatal("expired decrypt error leaked secret")
	}
	stored, err := f.memory.GetCredential(ctx, fixtureProjectID, discovered.ID)
	if err != nil || stored.ReadonlyStatus != accessapi.ReadonlyStatusUsable {
		t.Fatalf("stored last known status = %+v err=%v", stored, err)
	}
	// Even a later observation cannot make an expired lease publicly usable.
	view, err = f.service.RecordVerification(ctx, fixtureObservation(fixtureProjectID, discovered.ID, f.clock.now))
	if err != nil {
		t.Fatalf("record on expired lease: %v", err)
	}
	if view.ReadonlyStatus != accessapi.ReadonlyStatusUnavailable || view.ExpiryStatus != accessapi.ExpiryStatusExpired || view.AutoRetryAllowed {
		t.Fatalf("expired post-verification view = %+v", view)
	}
	projected, ok = f.viewByID(t, fixtureProjectID, discovered.ID)
	if !ok || projected.ReadonlyStatus != accessapi.ReadonlyStatusUnavailable || projected.ExpiryStatus != accessapi.ExpiryStatusExpired {
		t.Fatalf("expired listed view = %+v ok=%v", projected, ok)
	}
	if _, err := f.service.DecryptFields(ctx, fixtureProjectID, discovered.ID, f.types); err == nil {
		t.Fatal("expired lease decrypted after observation")
	}
}

// Synthetic module executor used only by tests: it performs no password change, account switch or target expansion.
type syntheticOutcome struct {
	success     bool
	limitations []string
	failure     string
	transport   string
	permission  string
}

type syntheticLookup struct {
	id      string
	handler capapi.Handler
}

func (l syntheticLookup) Lookup(capabilityID string) (capapi.Handler, bool) {
	if capabilityID == l.id {
		return l.handler, true
	}
	return nil, false
}

func testVerificationRegistry() *registry.Registry {
	parent := "synthetic"
	return &registry.Registry{
		Nodes: map[string]*registry.Node{
			"system": {ID: "system", Kind: "service", Title: "System", Version: "1.0.0", Extension: map[string]any{"access": map[string]any{"credential_types": []any{
				map[string]any{"id": "os", "title": "Synthetic OS", "fields": []any{
					map[string]any{"name": "username", "required": true},
					map[string]any{"name": "password", "secret": true, "required": true},
				}},
			}}}},
			"synthetic": {ID: "synthetic", Kind: "group", Title: "Synthetic", Version: "1.0.0"},
			"synthetic.verify": {ID: "synthetic.verify", Kind: "service", Title: "Synthetic Readonly Verifier", Version: "1.0.0", Parent: &parent,
				Features: []registry.Feature{{ID: "synthetic.verify.readonly", Title: "Synthetic Readonly Verification"}}},
		},
		Capabilities: map[string]*registry.Feature{"synthetic.verify.readonly": {ID: "synthetic.verify.readonly"}},
		Functions:    map[string]*registry.FunctionRef{},
	}
}

type countingResolver struct {
	inner runtime.CredentialResolver
	calls int
	ids   []string
}

func (c *countingResolver) ResolveCredential(ctx context.Context, projectID, credentialID string) (capapi.CredentialMaterial, error) {
	c.calls++
	c.ids = append(c.ids, credentialID)
	return c.inner.ResolveCredential(ctx, projectID, credentialID)
}

type syntheticVerificationHandler struct {
	credentialID string
	outcome      syntheticOutcome
	calls        int
}

func (h *syntheticVerificationHandler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	h.calls++
	if request.Verification == nil {
		return capapi.Result{}, errors.New("synthetic executor requires a verification sink")
	}
	if request.Credentials == nil {
		return capapi.Result{}, errors.New("synthetic executor requires a credential resolver")
	}
	// Decrypt only the designated credential at the execution boundary, like a real read-only module.
	material, err := request.Credentials.Resolve(ctx, h.credentialID)
	if err != nil {
		return capapi.Result{}, err
	}
	if material.ID != h.credentialID || material.MaterialRevision <= 0 {
		return capapi.Result{}, errors.New("synthetic executor resolved unexpected credential metadata")
	}
	// The capability submits only the safe outcome; project/source/execution/action/time are stamped by runtime.
	outcome := capapi.VerificationOutcome{
		CredentialID: material.ID, MaterialRevision: material.MaterialRevision,
		Success: h.outcome.success, Limitations: h.outcome.limitations, FailureCategory: h.outcome.failure,
		AuthProtocol: "password", TransportProtocol: h.outcome.transport, PermissionLevel: h.outcome.permission,
		Applicability: []string{"module:synthetic.verify", "protocol:" + h.outcome.transport},
	}
	if err := request.Verification.RecordVerification(ctx, outcome); err != nil {
		return capapi.Result{}, err
	}
	return capapi.Result{Summary: "synthetic read-only verification completed", Output: map[string]any{"synthetic": true}}, nil
}

func assertVerificationPreservesMaterial(t *testing.T, before, after accessapi.Credential) {
	t.Helper()
	if before.ID != after.ID || before.ProjectID != after.ProjectID || before.Name != after.Name || before.TypeID != after.TypeID ||
		!reflect.DeepEqual(before.PublicFields, after.PublicFields) || !bytes.Equal(before.Ciphertext, after.Ciphertext) ||
		!reflect.DeepEqual(before.RangeIDs, after.RangeIDs) || !reflect.DeepEqual(before.Source, after.Source) ||
		before.Origin != after.Origin || before.Reusable != after.Reusable || before.Validated != after.Validated ||
		before.MaterialRevision != after.MaterialRevision || before.ExpiresAt != nil || after.ExpiresAt != nil ||
		!before.CreatedAt.Equal(after.CreatedAt) || !before.UpdatedAt.Equal(after.UpdatedAt) {
		t.Fatalf("verification changed credential material/binding: before=%+v after=%+v", before, after)
	}
}

func TestSyntheticModuleExecutorRecordsOutcomesWithoutPasswordOrAccountChanges(t *testing.T) {
	ctx := context.Background()
	base := time.Date(2032, 1, 2, 3, 4, 5, 0, time.UTC)
	f := newTestAccessFixture(t, base)
	target := f.createCredential(t, fixtureProjectID, "fixture-executor-target", fixturePassword, []string{f.rangeID})
	otherAccount := f.createCredential(t, fixtureProjectID, "fixture-executor-other-account", "fixture-other-account-password", nil)
	otherProject := f.createCredential(t, fixtureOtherProjectID, "fixture-executor-other-project", "fixture-other-project-password", nil)
	beforeTarget, err := f.memory.GetCredential(ctx, fixtureProjectID, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	beforeOther, err := f.memory.GetCredential(ctx, fixtureProjectID, otherAccount.ID)
	if err != nil {
		t.Fatal(err)
	}
	beforeProject, err := f.memory.GetCredential(ctx, fixtureOtherProjectID, otherProject.ID)
	if err != nil {
		t.Fatal(err)
	}
	beforeCount, err := f.memory.ListCredentials(ctx, fixtureProjectID)
	if err != nil || len(beforeCount) != 2 {
		t.Fatalf("project credentials before = %d err=%v", len(beforeCount), err)
	}
	type scenario struct {
		name        string
		outcome     syntheticOutcome
		wantStatus  string
		wantFailure string
		wantRetry   bool
	}
	scenarios := []scenario{
		{"success read-only", syntheticOutcome{success: true, transport: "ssh", permission: "readonly"}, accessapi.ReadonlyStatusUsable, "", false},
		{"success with limitation", syntheticOutcome{success: true, transport: "ssh", permission: "readonly", limitations: []string{"read_only_subset"}}, accessapi.ReadonlyStatusDegraded, "", false},
		{"403 permission denied", syntheticOutcome{failure: accessapi.FailureCategoryPermissionDenied, transport: "https", permission: "unknown"}, accessapi.ReadonlyStatusUnavailable, accessapi.FailureCategoryPermissionDenied, false},
		{"password expired", syntheticOutcome{failure: accessapi.FailureCategoryPasswordExpired, transport: "ssh", permission: "unknown"}, accessapi.ReadonlyStatusUnavailable, accessapi.FailureCategoryPasswordExpired, false},
		{"authentication rejected", syntheticOutcome{failure: accessapi.FailureCategoryAuthFailed, transport: "ssh", permission: "unknown"}, accessapi.ReadonlyStatusUnavailable, accessapi.FailureCategoryAuthFailed, false},
		{"ssh transport incompatible", syntheticOutcome{failure: accessapi.FailureCategoryTransportIncompatible, transport: "ssh", permission: "unknown"}, accessapi.ReadonlyStatusUnavailable, accessapi.FailureCategoryTransportIncompatible, false},
		{"tls transport incompatible", syntheticOutcome{failure: accessapi.FailureCategoryTransportIncompatible, transport: "tls", permission: "unknown"}, accessapi.ReadonlyStatusUnavailable, accessapi.FailureCategoryTransportIncompatible, false},
		{"timeout unreachable", syntheticOutcome{failure: accessapi.FailureCategoryTimeoutUnreachable, transport: "tcp", permission: "unknown"}, accessapi.ReadonlyStatusUnavailable, accessapi.FailureCategoryTimeoutUnreachable, true},
		{"server defect", syntheticOutcome{failure: accessapi.FailureCategoryServerDefect, transport: "https", permission: "unknown"}, accessapi.ReadonlyStatusUnavailable, accessapi.FailureCategoryServerDefect, false},
		{"unsupported field", syntheticOutcome{failure: accessapi.FailureCategoryUnsupported, transport: "https", permission: "unknown"}, accessapi.ReadonlyStatusUnavailable, accessapi.FailureCategoryUnsupported, false},
		{"unknown failure", syntheticOutcome{failure: accessapi.FailureCategoryUnknown, transport: "https", permission: "unknown"}, accessapi.ReadonlyStatusUnavailable, accessapi.FailureCategoryUnknown, false},
	}
	reg := testVerificationRegistry()
	engine := runtime.NewEngine(f.memory)
	f.service.VerificationAuthorizer = coreapi.NewAccessVerificationAuthorizer(engine, reg)
	counting := &countingResolver{inner: coreapi.NewAccessCredentialResolver(f.service, reg)}
	engine.SetCredentialResolver(counting)
	engine.SetVerificationRecorder(coreapi.NewAccessVerificationRecorder(f.service, reg))
	for index, item := range scenarios {
		clock := base.Add(time.Duration(index+1) * time.Second)
		f.clock.now = clock
		handler := &syntheticVerificationHandler{credentialID: target.ID, outcome: item.outcome}
		engine.SetHandlers(syntheticLookup{id: "synthetic.verify.readonly", handler: handler})
		execution, err := engine.CreateExecution(ctx, runtime.CreateOptions{Type: "collection", Title: "synthetic verify " + item.name, ProjectID: fixtureProjectID})
		if err != nil {
			t.Fatalf("%s: create execution: %v", item.name, err)
		}
		actionID := execution.Stages[0].Tasks[0].Actions[0].ID
		runStarted := time.Now().UTC()
		if _, err := engine.RunActionWithResult(ctx, runtime.ActionRequest{ExecutionID: execution.ID, ActionID: actionID, ModuleID: "synthetic.verify", CapabilityID: "synthetic.verify.readonly", Input: json.RawMessage(`{}`)}); err != nil {
			t.Fatalf("%s: run synthetic executor: %v", item.name, err)
		}
		if handler.calls != 1 {
			t.Fatalf("%s: handler calls = %d, want exactly one (no automatic retry)", item.name, handler.calls)
		}
		view, ok := f.viewByID(t, fixtureProjectID, target.ID)
		if !ok {
			t.Fatalf("%s: target credential missing", item.name)
		}
		if view.ReadonlyStatus != item.wantStatus || view.FailureCategory != item.wantFailure || view.AutoRetryAllowed != item.wantRetry {
			t.Fatalf("%s: view status=%q failure=%q retry=%v, want %q/%q/%v", item.name, view.ReadonlyStatus, view.FailureCategory, view.AutoRetryAllowed, item.wantStatus, item.wantFailure, item.wantRetry)
		}
		if item.wantFailure == "" {
			if view.Remediation != "" || view.VerificationSource.CapabilityID != "synthetic.verify.readonly" {
				t.Fatalf("%s: success view = %+v", item.name, view)
			}
		} else if view.Remediation != accessapi.RemediationFor(item.wantFailure) || view.VerificationSource.ModuleID != "synthetic.verify" || view.VerificationSource.CapabilityID != "synthetic.verify.readonly" {
			t.Fatalf("%s: failure projection = %+v", item.name, view)
		}
		if view.TransportProtocol != item.outcome.transport || view.AuthProtocol != accessapi.AuthProtocolPassword || !reflect.DeepEqual(view.Applicability, []string{"module:synthetic.verify", "protocol:" + item.outcome.transport}) {
			t.Fatalf("%s: protocol/applicability projection = %+v", item.name, view)
		}
		if item.wantStatus == accessapi.ReadonlyStatusDegraded {
			if !reflect.DeepEqual(view.Limitations, []string{"read_only_subset"}) {
				t.Fatalf("%s: limitations = %v", item.name, view.Limitations)
			}
		}
		if view.LastVerifiedAt == nil || view.LastVerifiedAt.Before(runStarted.Add(-time.Second)) || view.LastVerifiedAt.After(time.Now().UTC().Add(time.Second)) {
			t.Fatalf("%s: last verified = %v outside runtime-stamped window after %v", item.name, view.LastVerifiedAt, runStarted)
		}
		if view.VerificationSource.ID != "synthetic.verify:synthetic.verify.readonly" || !reflect.DeepEqual(view.VerificationSource.ModulePath, []string{"synthetic", "synthetic.verify"}) || view.VerificationSource.Title != "Synthetic Readonly Verifier" || view.VerificationSource.Version != "1.0.0" {
			t.Fatalf("%s: runtime-stamped source = %+v", item.name, view.VerificationSource)
		}
		// The timeout hint must stay a hint only: still exactly one call and unchanged credential material.
		if item.wantRetry && handler.calls != 1 {
			t.Fatalf("%s: timeout hint triggered automatic retry", item.name)
		}
	}
	if counting.calls != len(scenarios) {
		t.Fatalf("resolver calls = %d, want one per scenario", counting.calls)
	}
	for _, id := range counting.ids {
		if id != target.ID {
			t.Fatalf("synthetic executor resolved unexpected credential id %q", id)
		}
	}
	if len(counting.ids) != len(scenarios) {
		t.Fatal("resolver saw an unexpected number of credential ids")
	}
	afterTarget, err := f.memory.GetCredential(ctx, fixtureProjectID, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	assertVerificationPreservesMaterial(t, *beforeTarget, *afterTarget)
	afterOther, err := f.memory.GetCredential(ctx, fixtureProjectID, otherAccount.ID)
	if err != nil || !reflect.DeepEqual(beforeOther, afterOther) {
		t.Fatalf("other account in same project changed: before=%+v after=%+v err=%v", beforeOther, afterOther, err)
	}
	afterProject, err := f.memory.GetCredential(ctx, fixtureOtherProjectID, otherProject.ID)
	if err != nil || !reflect.DeepEqual(beforeProject, afterProject) {
		t.Fatalf("other project credential changed: before=%+v after=%+v err=%v", beforeProject, afterProject, err)
	}
	afterCount, err := f.memory.ListCredentials(ctx, fixtureProjectID)
	if err != nil || len(afterCount) != 2 {
		t.Fatalf("project credential count changed: %d err=%v", len(afterCount), err)
	}
	fields, err := f.service.DecryptFields(ctx, fixtureProjectID, target.ID, f.types)
	if err != nil || fields["username"] != fixtureUsername || fields["password"] != fixturePassword {
		t.Fatalf("synthetic executor changed credential material: %v err=%v", fields, err)
	}
	if bytes.Contains(afterTarget.Ciphertext, []byte(fixturePassword)) {
		t.Fatal("ciphertext contains synthetic plaintext")
	}
}
