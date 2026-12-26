package store

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	accessapi "ops-platform/platform/core/api/access"
	"ops-platform/platform/core/internal/secretbox"
)

func newAccessReadinessBox(t *testing.T) *secretbox.Box {
	t.Helper()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	box, err := secretbox.New(key)
	if err != nil {
		t.Fatal(err)
	}
	return box
}

type storeVerificationAuthorizer struct{}

func (storeVerificationAuthorizer) AuthorizeVerification(context.Context, accessapi.VerificationObservation) error {
	return nil
}

func TestMigrateLegacyAccessCredentialBackfillsReadinessColumnsAndKeepsDecryption(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "legacy-access.db")
	sqlStore, err := NewSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sqlStore.Close() }()
	// Old table shape before the readiness columns existed: validated=1 on an old row must never imply read-only usability.
	legacySchema := `CREATE TABLE access_credential (
		id TEXT PRIMARY KEY,
		project_id TEXT NOT NULL,
		name TEXT NOT NULL,
		type_id TEXT NOT NULL,
		public_fields_json TEXT NOT NULL,
		ciphertext BLOB NOT NULL,
		range_ids_json TEXT NOT NULL,
		source_json TEXT NOT NULL,
		origin TEXT NOT NULL,
		reusable INTEGER NOT NULL DEFAULT 1,
		validated INTEGER NOT NULL DEFAULT 1,
		material_revision INTEGER NOT NULL DEFAULT 1,
		expires_at TEXT,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		UNIQUE (project_id, name)
	)`
	if _, err := sqlStore.db.ExecContext(ctx, legacySchema); err != nil {
		t.Fatal(err)
	}
	box := newAccessReadinessBox(t)
	legacyPassword := "fixture-legacy-synthetic-secret"
	ciphertext, err := box.Encrypt([]byte(`{"username":"fixture-user","password":"` + legacyPassword + `"}`))
	if err != nil {
		t.Fatal(err)
	}
	base := time.Date(2033, 2, 3, 4, 5, 6, 0, time.UTC)
	if _, err := sqlStore.db.ExecContext(ctx, `INSERT INTO access_credential (id, project_id, name, type_id, public_fields_json, ciphertext, range_ids_json, source_json, origin, reusable, validated, material_revision, expires_at, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"cred-legacy", "p-legacy", "fixture-legacy-os", "os", `{"username":"fixture-user"}`, ciphertext, `["rng-legacy"]`,
		`{"id":"system.access.config","title":"Synthetic Config","module_id":"system","module_path":["system"],"version":"1.0.0"}`,
		accessapi.OriginManual, 1, 1, 2, nil, base.Format(time.RFC3339Nano), base.Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	if err := sqlStore.Migrate(ctx, "schema/001_init.sql"); err != nil {
		t.Fatalf("Migrate legacy db: %v", err)
	}
	rows, err := sqlStore.db.QueryContext(ctx, `PRAGMA table_info(access_credential)`)
	if err != nil {
		t.Fatal(err)
	}
	columns := map[string]string{}
	for rows.Next() {
		var cid, notNull, pk int
		var name, dataType string
		var defaultValue sql.NullString
		if err := rows.Scan(&cid, &name, &dataType, &notNull, &defaultValue, &pk); err != nil {
			_ = rows.Close()
			t.Fatal(err)
		}
		columns[name] = dataType
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		t.Fatal(err)
	}
	_ = rows.Close()
	for _, column := range []string{"auth_protocol", "transport_protocol", "permission_level", "applicability_json", "readonly_status", "last_verified_at", "failure_category", "verification_source_json", "limitations_json"} {
		if got := columns[column]; got != "TEXT" {
			t.Fatalf("legacy ALTER column %s type = %q, want TEXT", column, got)
		}
	}
	got, err := sqlStore.GetCredential(ctx, "p-legacy", "cred-legacy")
	if err != nil {
		t.Fatalf("GetCredential after migration: %v", err)
	}
	if !bytes.Equal(got.Ciphertext, ciphertext) {
		t.Fatal("migration changed stored ciphertext")
	}
	if !got.Validated || got.MaterialRevision != 2 || got.Name != "fixture-legacy-os" || !reflect.DeepEqual(got.RangeIDs, []string{"rng-legacy"}) {
		t.Fatalf("legacy public fields changed: %+v", got)
	}
	if got.PermissionLevel != accessapi.PermissionLevelUnknown || got.ReadonlyStatus != accessapi.ReadonlyStatusUnverified || got.FailureCategory != "" || got.AuthProtocol != "" || got.TransportProtocol != "" || got.LastVerifiedAt != nil || got.VerificationSource.ID != "" || len(got.VerificationSource.ModulePath) != 0 || got.VerificationSource.ModuleID != "" {
		t.Fatalf("legacy readiness defaults = %+v", got)
	}
	if got.Applicability == nil || got.Limitations == nil || len(got.Applicability) != 0 || len(got.Limitations) != 0 {
		t.Fatalf("legacy list defaults = %#v %#v", got.Applicability, got.Limitations)
	}
	if err := sqlStore.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := NewSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reopened.Close() }()
	if err := reopened.Migrate(ctx, "schema/001_init.sql"); err != nil {
		t.Fatalf("second Migrate: %v", err)
	}
	service := accessapi.NewService(reopened, box)
	service.Now = func() time.Time { return base }
	types := []accessapi.CredentialType{{ID: "os", Title: "Synthetic OS", Fields: []accessapi.FieldDecl{{Name: "username", Required: true}, {Name: "password", Secret: true, Required: true}}}}
	views, err := service.ListCredentials(ctx, "p-legacy", types)
	if err != nil || len(views) != 1 {
		t.Fatalf("legacy views = %+v err=%v", views, err)
	}
	view := views[0]
	if view.ReadonlyStatus != accessapi.ReadonlyStatusUnverified || view.PermissionLevel != accessapi.PermissionLevelUnknown || view.ExpiryStatus != accessapi.ExpiryStatusNotApplicable || view.AutoRetryAllowed || view.Remediation != "" || !view.Validated || !view.HasSecret {
		t.Fatalf("legacy projected view = %+v", view)
	}
	if view.FailureCategory != "" || view.AuthProtocol != "" || view.TransportProtocol != "" || len(view.Applicability) != 0 || len(view.Limitations) != 0 || view.LastVerifiedAt != nil || view.VerificationSource.ID != "" {
		t.Fatalf("legacy projected metadata = %+v", view)
	}
	fields, err := service.DecryptFields(ctx, "p-legacy", "cred-legacy", types)
	if err != nil || fields["username"] != "fixture-user" || fields["password"] != legacyPassword {
		t.Fatalf("legacy decrypt = %v err=%v", fields, err)
	}
}

type storedCredentialMaterialSnapshot struct {
	ciphertext, publicFields, rangesJSON, sourceJSON, origin, typeID, name string
	materialRevision, reusable, validated                                  int
	expiresAt, createdAt, updatedAt                                        string
}

func snapshotStoredCredentialMaterial(t *testing.T, store *SQLiteStore, projectID, id string) storedCredentialMaterialSnapshot {
	t.Helper()
	var snapshot storedCredentialMaterialSnapshot
	var ciphertext []byte
	if err := store.db.QueryRow(`SELECT ciphertext, public_fields_json, range_ids_json, source_json, origin, type_id, name, material_revision, reusable, validated, COALESCE(expires_at, ''), created_at, updated_at FROM access_credential WHERE project_id = ? AND id = ?`, projectID, id).Scan(&ciphertext, &snapshot.publicFields, &snapshot.rangesJSON, &snapshot.sourceJSON, &snapshot.origin, &snapshot.typeID, &snapshot.name, &snapshot.materialRevision, &snapshot.reusable, &snapshot.validated, &snapshot.expiresAt, &snapshot.createdAt, &snapshot.updatedAt); err != nil {
		t.Fatal(err)
	}
	snapshot.ciphertext = string(ciphertext)
	return snapshot
}

func TestSQLiteAccessReadinessRoundTripAndNarrowVerificationUpdate(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "readiness.db")
	sqlStore, err := NewSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := sqlStore.Migrate(ctx, "schema/001_init.sql"); err != nil {
		_ = sqlStore.Close()
		t.Fatal(err)
	}
	box := newAccessReadinessBox(t)
	base := time.Date(2033, 2, 3, 4, 5, 6, 0, time.UTC)
	expiresAt := base.Add(2 * time.Hour)
	verifiedAt := base.Add(-time.Minute)
	configSource := accessapi.SourceRef{ID: "system.access.config", Title: "Synthetic Config", ModuleID: "system", ModulePath: []string{"system"}}
	verifierSource := accessapi.SourceRef{ID: "synthetic.verify:readonly", Title: "Synthetic Verifier", ModuleID: "synthetic.verify", ModulePath: []string{"synthetic", "synthetic.verify"}, CapabilityID: "readonly", Version: "1.0.0"}
	ciphertext := []byte("synthetic-encrypted-fixture-bytes-not-a-real-secret")
	value := accessapi.Credential{
		ID: "cred-ready", ProjectID: "p-ready-a", Name: "fixture-ready-os", TypeID: "os",
		PublicFields: map[string]string{"username": "fixture-user"}, Ciphertext: ciphertext,
		RangeIDs: []string{"rng-fixture-a", "rng-fixture-b"}, Source: configSource,
		Origin: accessapi.OriginManual, Reusable: true, Validated: true, MaterialRevision: 3,
		ExpiresAt: &expiresAt, CreatedAt: base, UpdatedAt: base,
		AuthProtocol: accessapi.AuthProtocolPassword, TransportProtocol: accessapi.TransportProtocolSSH,
		PermissionLevel: accessapi.PermissionLevelReadonly,
		Applicability:   []string{"module:synthetic.verify", "protocol:ssh"},
		ReadonlyStatus:  accessapi.ReadonlyStatusDegraded, LastVerifiedAt: &verifiedAt,
		FailureCategory: "", VerificationSource: verifierSource, Limitations: []string{"read_only_subset"},
	}
	if err := sqlStore.UpsertCredential(ctx, value); err != nil {
		t.Fatal(err)
	}
	checkRoundTrip := func(store *SQLiteStore, stage string) {
		t.Helper()
		got, err := store.GetCredential(ctx, "p-ready-a", "cred-ready")
		if err != nil {
			t.Fatalf("%s: GetCredential: %v", stage, err)
		}
		if got.AuthProtocol != value.AuthProtocol || got.TransportProtocol != value.TransportProtocol || got.PermissionLevel != value.PermissionLevel || got.ReadonlyStatus != value.ReadonlyStatus || got.FailureCategory != value.FailureCategory {
			t.Fatalf("%s: scalar readiness roundtrip = %+v", stage, got)
		}
		if !reflect.DeepEqual(got.Applicability, value.Applicability) || !reflect.DeepEqual(got.Limitations, value.Limitations) || !reflect.DeepEqual(got.VerificationSource, value.VerificationSource) {
			t.Fatalf("%s: list/source readiness roundtrip = %+v", stage, got)
		}
		if got.LastVerifiedAt == nil || !got.LastVerifiedAt.Equal(verifiedAt) || got.ExpiresAt == nil || !got.ExpiresAt.Equal(expiresAt) {
			t.Fatalf("%s: timestamps roundtrip = %+v", stage, got)
		}
		if !bytes.Equal(got.Ciphertext, ciphertext) || got.MaterialRevision != 3 || got.Name != value.Name || !reflect.DeepEqual(got.RangeIDs, value.RangeIDs) || !reflect.DeepEqual(got.PublicFields, value.PublicFields) || got.TypeID != "os" || !got.Validated || !got.Reusable || got.Origin != accessapi.OriginManual {
			t.Fatalf("%s: material roundtrip = %+v", stage, got)
		}
		if got.VerificationSource.ModulePath == nil || got.Applicability == nil || got.Limitations == nil {
			t.Fatalf("%s: lists/paths should not be nil", stage)
		}
		if got.ExpiryStatus != accessapi.ExpiryStatusValid || got.AutoRetryAllowed {
			t.Fatalf("%s: derived store fields = expiry %q auto %v", stage, got.ExpiryStatus, got.AutoRetryAllowed)
		}
	}
	checkRoundTrip(sqlStore, "initial")
	if _, err := sqlStore.GetCredential(ctx, "p-ready-b", "cred-ready"); !errors.Is(err, accessapi.ErrNotFound) {
		t.Fatalf("cross-project get err = %v", err)
	}
	otherProject, err := sqlStore.ListCredentials(ctx, "p-ready-b")
	if err != nil || len(otherProject) != 0 {
		t.Fatalf("cross-project list = %+v err=%v", otherProject, err)
	}
	if err := sqlStore.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := NewSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reopened.Close() }()
	if err := reopened.Migrate(ctx, "schema/001_init.sql"); err != nil {
		t.Fatalf("second Migrate: %v", err)
	}
	checkRoundTrip(reopened, "reopened")
	beforeMaterial := snapshotStoredCredentialMaterial(t, reopened, "p-ready-a", "cred-ready")
	service := accessapi.NewService(reopened, box)
	service.Now = func() time.Time { return base.Add(30 * time.Minute) }
	service.VerificationAuthorizer = storeVerificationAuthorizer{}
	types := []accessapi.CredentialType{{ID: "os", Title: "Synthetic OS", Fields: []accessapi.FieldDecl{{Name: "username", Required: true}, {Name: "password", Secret: true, Required: true}}}}
	view, err := service.RecordVerification(ctx, accessapi.VerificationObservation{
		ProjectID: "p-ready-a", CredentialID: "cred-ready",
		Source:      accessapi.SourceRef{ID: "synthetic.verify:readonly", Title: "Synthetic Verifier", ModuleID: "synthetic.verify", ModulePath: []string{"synthetic", "synthetic.verify"}, CapabilityID: "readonly", Version: "1.0.0"},
		ExecutionID: "exec-ready", ActionID: "action-ready", ObservedAt: base.Add(10 * time.Minute),
		MaterialRevision: 3,
		Success:          false, FailureCategory: accessapi.FailureCategoryTimeoutUnreachable,
		AuthProtocol: "password", TransportProtocol: "tls", PermissionLevel: "unknown",
		Applicability: []string{"module:synthetic.verify", "protocol:tls"}, Limitations: []string{"read_partial"},
	})
	if err != nil {
		t.Fatalf("RecordVerification: %v", err)
	}
	if view.ReadonlyStatus != accessapi.ReadonlyStatusUnavailable || view.FailureCategory != accessapi.FailureCategoryTimeoutUnreachable || !view.AutoRetryAllowed || view.PermissionLevel != accessapi.PermissionLevelUnknown || view.TransportProtocol != accessapi.TransportProtocolTLS || view.ExpiryStatus != accessapi.ExpiryStatusValid || view.Remediation != accessapi.RemediationFor(accessapi.FailureCategoryTimeoutUnreachable) {
		t.Fatalf("verification view = %+v", view)
	}
	if view.LastVerifiedAt == nil || !view.LastVerifiedAt.Equal(base.Add(10*time.Minute)) || !reflect.DeepEqual(view.Applicability, []string{"module:synthetic.verify", "protocol:tls"}) || !reflect.DeepEqual(view.Limitations, []string{"read_partial"}) {
		t.Fatalf("verification metadata = %+v", view)
	}
	afterMaterial := snapshotStoredCredentialMaterial(t, reopened, "p-ready-a", "cred-ready")
	if !reflect.DeepEqual(beforeMaterial, afterMaterial) {
		t.Fatalf("verification update changed material SQL columns: before=%+v after=%+v", beforeMaterial, afterMaterial)
	}
	stored, err := reopened.GetCredential(ctx, "p-ready-a", "cred-ready")
	if err != nil {
		t.Fatal(err)
	}
	if stored.ReadonlyStatus != accessapi.ReadonlyStatusUnavailable || stored.FailureCategory != accessapi.FailureCategoryTimeoutUnreachable || !stored.AutoRetryAllowed || stored.AuthProtocol != accessapi.AuthProtocolPassword || stored.TransportProtocol != accessapi.TransportProtocolTLS || stored.PermissionLevel != accessapi.PermissionLevelUnknown || !reflect.DeepEqual(stored.Applicability, []string{"module:synthetic.verify", "protocol:tls"}) || !reflect.DeepEqual(stored.Limitations, []string{"read_partial"}) || stored.LastVerifiedAt == nil || !stored.LastVerifiedAt.Equal(base.Add(10*time.Minute)) {
		t.Fatalf("stored verification fields = %+v", stored)
	}
	if stored.MaterialRevision != 3 || !bytes.Equal(stored.Ciphertext, ciphertext) || stored.Name != "fixture-ready-os" || !reflect.DeepEqual(stored.RangeIDs, []string{"rng-fixture-a", "rng-fixture-b"}) {
		t.Fatalf("verification update changed credential identity/material: %+v", stored)
	}
	views, err := service.ListCredentials(ctx, "p-ready-a", types)
	if err != nil || len(views) != 1 || views[0].ReadonlyStatus != accessapi.ReadonlyStatusUnavailable || !views[0].AutoRetryAllowed || views[0].Remediation == "" {
		t.Fatalf("listed view after verification = %+v err=%v", views, err)
	}
	if _, err := service.RecordVerification(ctx, accessapi.VerificationObservation{ProjectID: "p-ready-b", CredentialID: "cred-ready", Source: accessapi.SourceRef{ModuleID: "synthetic.verify", ModulePath: []string{"synthetic", "synthetic.verify"}, CapabilityID: "readonly"}, ExecutionID: "exec-other", ActionID: "action-other", ObservedAt: base.Add(10 * time.Minute), MaterialRevision: 3, Success: true}); !errors.Is(err, accessapi.ErrNotFound) {
		t.Fatalf("cross-project verification err = %v", err)
	}
	if again := snapshotStoredCredentialMaterial(t, reopened, "p-ready-a", "cred-ready"); !reflect.DeepEqual(beforeMaterial, again) {
		t.Fatal("cross-project verification attempt mutated material")
	}
	// Narrow store write with a stale revision must fail with ErrConflict and leave every column unchanged.
	snapshotBeforeConflict, err := reopened.GetCredential(ctx, "p-ready-a", "cred-ready")
	if err != nil {
		t.Fatal(err)
	}
	conflict := accessapi.VerificationUpdate{AuthProtocol: "password", TransportProtocol: "ssh", PermissionLevel: "readonly", Applicability: []string{"module:synthetic.verify"}, ReadonlyStatus: accessapi.ReadonlyStatusUsable, LastVerifiedAt: &base, FailureCategory: "", VerificationSource: verifierSource, Limitations: []string{}, ExpectedMaterialRevision: 2}
	if err := reopened.UpdateCredentialVerification(ctx, "p-ready-a", "cred-ready", conflict); !errors.Is(err, accessapi.ErrConflict) {
		t.Fatalf("stale revision err = %v, want ErrConflict", err)
	}
	if err := reopened.UpdateCredentialVerification(ctx, "p-ready-b", "cred-ready", conflict); !errors.Is(err, accessapi.ErrNotFound) {
		t.Fatalf("wrong project update err = %v, want ErrNotFound", err)
	}
	snapshotAfterConflict, err := reopened.GetCredential(ctx, "p-ready-a", "cred-ready")
	if err != nil || !reflect.DeepEqual(snapshotBeforeConflict, snapshotAfterConflict) {
		t.Fatalf("rejected narrow updates changed credential: before=%+v after=%+v err=%v", snapshotBeforeConflict, snapshotAfterConflict, err)
	}
}

func TestMemoryAccessReadinessFieldsAreDeepCopiedAndVerificationUpdateIsNarrow(t *testing.T) {
	ctx := context.Background()
	var _ accessapi.VerificationRepository = (*MemoryStore)(nil)
	var _ accessapi.VerificationRepository = (*SQLiteStore)(nil)
	memory := NewMemoryStore()
	base := time.Date(2033, 2, 3, 4, 5, 6, 0, time.UTC)
	verifiedAt := base.Add(-time.Minute)
	originalVerifiedAt := verifiedAt
	configSource := accessapi.SourceRef{ID: "system.access.config", ModuleID: "system", ModulePath: []string{"system"}}
	verifierSource := accessapi.SourceRef{ID: "synthetic.verify:readonly", ModuleID: "synthetic.verify", ModulePath: []string{"synthetic", "synthetic.verify"}, CapabilityID: "readonly"}
	expectedVerifierSource := verifierSource
	expectedVerifierSource.ModulePath = append([]string{}, verifierSource.ModulePath...)
	value := accessapi.Credential{
		ID: "cred-memory", ProjectID: "p-memory", Name: "fixture-memory-os", TypeID: "os",
		PublicFields: map[string]string{"username": "fixture-user"}, Ciphertext: []byte("synthetic-memory-ciphertext"),
		RangeIDs: []string{"rng-memory-a"}, Source: configSource, Origin: accessapi.OriginManual, Reusable: true, Validated: true, MaterialRevision: 4,
		CreatedAt: base, UpdatedAt: base, AuthProtocol: accessapi.AuthProtocolPassword, TransportProtocol: accessapi.TransportProtocolSSH,
		PermissionLevel: accessapi.PermissionLevelReadonly, Applicability: []string{"module:synthetic.verify", "protocol:ssh"},
		ReadonlyStatus: accessapi.ReadonlyStatusDegraded, LastVerifiedAt: &verifiedAt, FailureCategory: "", VerificationSource: verifierSource, Limitations: []string{"read_only_subset"},
	}
	if err := memory.UpsertCredential(ctx, value); err != nil {
		t.Fatal(err)
	}
	// Mutating the original after Upsert must not leak into stored slices, source paths, ciphertext or timestamps.
	value.Applicability[0] = "mutated"
	value.Limitations[0] = "mutated"
	value.VerificationSource.ModulePath[0] = "mutated"
	value.Source.ModulePath[0] = "mutated"
	value.RangeIDs[0] = "mutated"
	value.Ciphertext[0] = 'X'
	value.PublicFields["username"] = "mutated"
	*value.LastVerifiedAt = base.Add(time.Hour)
	got, err := memory.GetCredential(ctx, "p-memory", "cred-memory")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Applicability, []string{"module:synthetic.verify", "protocol:ssh"}) || !reflect.DeepEqual(got.Limitations, []string{"read_only_subset"}) || !reflect.DeepEqual(got.VerificationSource.ModulePath, []string{"synthetic", "synthetic.verify"}) || !reflect.DeepEqual(got.RangeIDs, []string{"rng-memory-a"}) || string(got.Ciphertext) != "synthetic-memory-ciphertext" || got.PublicFields["username"] != "fixture-user" || got.LastVerifiedAt == nil || !got.LastVerifiedAt.Equal(originalVerifiedAt) || got.Source.ModulePath[0] != "system" {
		t.Fatalf("Upsert/Get did not deep copy readiness fields: %+v", got)
	}
	// Mutating a returned value must not mutate storage.
	got.Applicability[0] = "mutated-again"
	got.Limitations[0] = "mutated-again"
	got.VerificationSource.ModulePath[0] = "mutated-again"
	got.Ciphertext[0] = 'Y'
	*got.LastVerifiedAt = base.Add(2 * time.Hour)
	again, err := memory.GetCredential(ctx, "p-memory", "cred-memory")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(again.Applicability, []string{"module:synthetic.verify", "protocol:ssh"}) || !reflect.DeepEqual(again.Limitations, []string{"read_only_subset"}) || !reflect.DeepEqual(again.VerificationSource.ModulePath, []string{"synthetic", "synthetic.verify"}) || string(again.Ciphertext) != "synthetic-memory-ciphertext" || again.LastVerifiedAt == nil || !again.LastVerifiedAt.Equal(originalVerifiedAt) {
		t.Fatalf("Get returned aliased slices or pointers: %+v", again)
	}
	listed, err := memory.ListCredentials(ctx, "p-memory")
	if err != nil || len(listed) != 1 || !reflect.DeepEqual(listed[0].Applicability, []string{"module:synthetic.verify", "protocol:ssh"}) || listed[0].AuthProtocol != accessapi.AuthProtocolPassword || listed[0].TransportProtocol != accessapi.TransportProtocolSSH || listed[0].PermissionLevel != accessapi.PermissionLevelReadonly || listed[0].ReadonlyStatus != accessapi.ReadonlyStatusDegraded || listed[0].LastVerifiedAt == nil || !listed[0].LastVerifiedAt.Equal(originalVerifiedAt) || !reflect.DeepEqual(listed[0].VerificationSource, expectedVerifierSource) || !reflect.DeepEqual(listed[0].Limitations, []string{"read_only_subset"}) {
		t.Fatalf("memory list readiness = %+v err=%v", listed, err)
	}
	newVerifiedAt := base.Add(5 * time.Minute)
	update := accessapi.VerificationUpdate{AuthProtocol: "password", TransportProtocol: "tls", PermissionLevel: "operator", Applicability: []string{"module:synthetic.verify", "protocol:tls"}, ReadonlyStatus: accessapi.ReadonlyStatusUnavailable, LastVerifiedAt: &newVerifiedAt, FailureCategory: accessapi.FailureCategoryPermissionDenied, VerificationSource: expectedVerifierSource, Limitations: []string{"read_partial"}, ExpectedMaterialRevision: 4}
	if err := memory.UpdateCredentialVerification(ctx, "p-memory", "cred-memory", update); err != nil {
		t.Fatal(err)
	}
	updated, err := memory.GetCredential(ctx, "p-memory", "cred-memory")
	if err != nil {
		t.Fatal(err)
	}
	if updated.ReadonlyStatus != accessapi.ReadonlyStatusUnavailable || updated.FailureCategory != accessapi.FailureCategoryPermissionDenied || updated.AutoRetryAllowed || updated.AuthProtocol != accessapi.AuthProtocolPassword || updated.TransportProtocol != accessapi.TransportProtocolTLS || updated.PermissionLevel != accessapi.PermissionLevelOperator || !reflect.DeepEqual(updated.Applicability, []string{"module:synthetic.verify", "protocol:tls"}) || !reflect.DeepEqual(updated.Limitations, []string{"read_partial"}) || updated.LastVerifiedAt == nil || !updated.LastVerifiedAt.Equal(newVerifiedAt) {
		t.Fatalf("updated verification metadata = %+v", updated)
	}
	if string(updated.Ciphertext) != "synthetic-memory-ciphertext" || updated.Name != "fixture-memory-os" || updated.MaterialRevision != 4 || !reflect.DeepEqual(updated.RangeIDs, []string{"rng-memory-a"}) || !updated.CreatedAt.Equal(base) || !updated.UpdatedAt.Equal(base) || updated.Validated != true || updated.Reusable != true || updated.PublicFields["username"] != "fixture-user" {
		t.Fatalf("narrow verification update changed material/binding: %+v", updated)
	}
	conflict := update
	conflict.ExpectedMaterialRevision = 3
	conflict.ReadonlyStatus = accessapi.ReadonlyStatusUsable
	if err := memory.UpdateCredentialVerification(ctx, "p-memory", "cred-memory", conflict); !errors.Is(err, accessapi.ErrConflict) {
		t.Fatalf("stale revision err = %v, want ErrConflict", err)
	}
	if err := memory.UpdateCredentialVerification(ctx, "p-other", "cred-memory", update); !errors.Is(err, accessapi.ErrNotFound) {
		t.Fatalf("wrong project err = %v, want ErrNotFound", err)
	}
	afterRejected, err := memory.GetCredential(ctx, "p-memory", "cred-memory")
	if err != nil || !reflect.DeepEqual(updated, afterRejected) {
		t.Fatalf("rejected narrow updates changed stored credential: before=%+v after=%+v err=%v", updated, afterRejected, err)
	}
}
