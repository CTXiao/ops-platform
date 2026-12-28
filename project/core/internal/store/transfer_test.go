package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	accessapi "ops-platform/platform/core/api/access"
	"ops-platform/platform/core/api/storage"
	transferapi "ops-platform/platform/core/api/transfer"
)

func TestSQLiteProjectTransferCommitAtomicAndOverwrite(t *testing.T) {
	ctx := context.Background()
	sqlStore, err := NewSQLite(filepath.Join(t.TempDir(), "transfer.db"))
	if err != nil { t.Fatal(err) }
	defer func() { _ = sqlStore.Close() }()
	if err := sqlStore.Migrate(ctx, "schema/001_init.sql"); err != nil { t.Fatal(err) }
	now := time.Now().UTC()
	if err := sqlStore.UpsertObjectType(ctx, storage.ObjectType{Name: "project", DisplayName: "Project", Source: "test", CreatedAt: now}); err != nil { t.Fatal(err) }
	source := accessapi.SourceRef{ID: "system.access.config", ModuleID: "system", ModulePath: []string{"system"}}
	projectID := sqlStore.ProjectIDForIdentity("SQL-XFER")
	if projectID == "" { t.Fatal("missing deterministic project id") }
	rangeID := accessapi.RangeID(projectID, "network_device", "10.10.0.1/32")
	ranges := []accessapi.Range{{ID: rangeID, ProjectID: projectID, Category: "network_device", CIDR: "10.10.0.1/32", PrefixLen: 32, AddressCount: 1, Source: source, CreatedAt: now, UpdatedAt: now}}
	cred := accessapi.Credential{ID: "cred-sql-transfer", ProjectID: projectID, Name: "os-cred-sql-transfer", TypeID: "os", PublicFields: map[string]string{"username": "root"}, Ciphertext: []byte("ciphertext-marker"), RangeIDs: []string{rangeID}, Source: source, Origin: accessapi.OriginManual, Reusable: true, Validated: true, MaterialRevision: 1, CreatedAt: now, UpdatedAt: now, PermissionLevel: accessapi.PermissionLevelUnknown, ReadonlyStatus: accessapi.ReadonlyStatusUnverified, Applicability: []string{}, Limitations: []string{}}
	asset := storage.Asset{ID: projectID, ProjectID: projectID, ObjectType: "project", IdentityKey: "sql-xfer", Name: "SQL 迁移", Labels: map[string]string{"owner": "ops", "customer": "cust"}, CreatedAt: now, UpdatedAt: now}
	if err := sqlStore.CommitProjectTransfer(ctx, transferapi.Commit{Project: asset, Ranges: ranges, Credentials: []accessapi.Credential{cred}, Audit: transferapi.AuditEntry{Actor: "api", Action: "project.import", ObjectType: "project", ObjectID: projectID, Detail: "{}", At: now}}); err != nil { t.Fatalf("commit new: %v", err) }
	got, err := sqlStore.GetAsset(ctx, projectID)
	if err != nil || got.Name != "SQL 迁移" || got.IdentityKey != "sql-xfer" { t.Fatalf("asset=%+v err=%v", got, err) }
	gotRanges, err := sqlStore.ListRanges(ctx, projectID)
	if err != nil || len(gotRanges) != 1 || gotRanges[0].CIDR != "10.10.0.1/32" { t.Fatalf("ranges=%+v err=%v", gotRanges, err) }
	gotCreds, err := sqlStore.ListCredentials(ctx, projectID)
	if err != nil || len(gotCreds) != 1 || string(gotCreds[0].Ciphertext) != "ciphertext-marker" { t.Fatalf("creds=%+v err=%v", gotCreds, err) }
	// A failure in the transaction must roll back the project row, ranges, and credentials.
	badID := sqlStore.ProjectIDForIdentity("SQL-BAD")
	badRangeID := accessapi.RangeID(badID, "network_device", "10.20.0.1/32")
	badAsset := storage.Asset{ID: badID, ProjectID: badID, ObjectType: "project", IdentityKey: "sql-bad", Name: "Bad", Labels: map[string]string{}, CreatedAt: now, UpdatedAt: now}
	badRange := accessapi.Range{ID: badRangeID, ProjectID: badID, Category: "network_device", CIDR: "10.20.0.1/32", PrefixLen: 32, AddressCount: 1, Source: source, CreatedAt: now, UpdatedAt: now}
	badCredA := cred; badCredA.ProjectID = badID; badCredA.Name = "a"; badCredA.RangeIDs = []string{badRangeID}
	badCredB := cred; badCredB.ProjectID = badID; badCredB.Name = "b"; badCredB.RangeIDs = []string{badRangeID}
	if err := sqlStore.CommitProjectTransfer(ctx, transferapi.Commit{Project: badAsset, Ranges: []accessapi.Range{badRange}, Credentials: []accessapi.Credential{badCredA, badCredB}}); err == nil { t.Fatal("expected duplicate-key failure") }
	if _, err := sqlStore.GetAsset(ctx, badID); err == nil { t.Fatal("failed transfer left project row") }
	if rows, _ := sqlStore.ListRanges(ctx, badID); len(rows) != 0 { t.Fatalf("failed transfer left ranges: %+v", rows) }
	if rows, _ := sqlStore.ListCredentials(ctx, badID); len(rows) != 0 { t.Fatalf("failed transfer left credentials: %+v", rows) }
	// Overwrite keeps the existing project id and replaces ranges/manual credentials.
	newRangeID := accessapi.RangeID(projectID, "physical_os", "10.30.0.0/24")
	newRange := accessapi.Range{ID: newRangeID, ProjectID: projectID, Category: "physical_os", CIDR: "10.30.0.0/24", PrefixLen: 24, AddressCount: 256, Source: source, CreatedAt: now, UpdatedAt: now}
	newCred := cred; newCred.ID = "cred-sql-transfer-2"; newCred.Name = "os-cred-sql-transfer-2"; newCred.RangeIDs = []string{newRangeID}; newCred.Ciphertext = []byte("ciphertext-new")
	asset.Name = "SQL 覆盖"; asset.Labels = map[string]string{"owner": "ops2", "customer": "cust2"}; asset.UpdatedAt = now.Add(time.Minute)
	if err := sqlStore.CommitProjectTransfer(ctx, transferapi.Commit{Overwrite: true, ExistingProjectID: projectID, Project: asset, Ranges: []accessapi.Range{newRange}, Credentials: []accessapi.Credential{newCred}, Audit: transferapi.AuditEntry{Actor: "api", Action: "project.import_overwrite", ObjectType: "project", ObjectID: projectID, Detail: "{}", At: now}}); err != nil { t.Fatalf("overwrite: %v", err) }
	got, _ = sqlStore.GetAsset(ctx, projectID)
	if got.Name != "SQL 覆盖" || got.Labels["owner"] != "ops2" { t.Fatalf("overwrite asset=%+v", got) }
	gotRanges, _ = sqlStore.ListRanges(ctx, projectID)
	if len(gotRanges) != 1 || gotRanges[0].CIDR != "10.30.0.0/24" { t.Fatalf("overwrite ranges=%+v", gotRanges) }
	gotCreds, _ = sqlStore.ListCredentials(ctx, projectID)
	if len(gotCreds) != 1 || gotCreds[0].ID != "cred-sql-transfer-2" || string(gotCreds[0].Ciphertext) != "ciphertext-new" { t.Fatalf("overwrite creds=%+v", gotCreds) }
}

func TestMemoryProjectTransferCommitRollsBackOnValidationFailure(t *testing.T) {
	ctx := context.Background()
	memory := NewMemoryStore()
	now := time.Now().UTC()
	source := accessapi.SourceRef{ID: "system.access.config", ModuleID: "system", ModulePath: []string{"system"}}
	projectID := memory.ProjectIDForIdentity("MEM-XFER")
	asset := storage.Asset{ID: projectID, ProjectID: projectID, ObjectType: "project", IdentityKey: "mem-xfer", Name: "Memory 迁移", Labels: map[string]string{"owner": "ops"}, CreatedAt: now, UpdatedAt: now}
	rangeID := accessapi.RangeID(projectID, "network_device", "10.0.0.1/32")
	rangeItem := accessapi.Range{ID: rangeID, ProjectID: projectID, Category: "network_device", CIDR: "10.0.0.1/32", PrefixLen: 32, AddressCount: 1, Source: source, CreatedAt: now, UpdatedAt: now}
	cred := accessapi.Credential{ID: "cred-memory", ProjectID: projectID, Name: "os-cred-memory", TypeID: "os", PublicFields: map[string]string{"username": "root"}, Ciphertext: []byte("cipher"), RangeIDs: []string{rangeID}, Source: source, Origin: accessapi.OriginManual, Reusable: true, Validated: true, MaterialRevision: 1, CreatedAt: now, UpdatedAt: now, PermissionLevel: accessapi.PermissionLevelUnknown, ReadonlyStatus: accessapi.ReadonlyStatusUnverified, Applicability: []string{}, Limitations: []string{}}
	if err := memory.CommitProjectTransfer(ctx, transferapi.Commit{Project: asset, Ranges: []accessapi.Range{rangeItem}, Credentials: []accessapi.Credential{cred}}); err != nil { t.Fatal(err) }
	// Failing overwrite must keep the original project, ranges, credentials and audits intact.
	badAsset := asset
	badAsset.Name = "Should Not Apply"
	badAsset.UpdatedAt = now.Add(time.Minute)
	badRange := rangeItem
	badRange.ProjectID = "other-project"
	if err := memory.CommitProjectTransfer(ctx, transferapi.Commit{Overwrite: true, ExistingProjectID: projectID, Project: badAsset, Ranges: []accessapi.Range{badRange}, Credentials: []accessapi.Credential{cred}}); err == nil { t.Fatal("expected validation error") }
	got, err := memory.GetAsset(ctx, projectID)
	if err != nil || got.Name != "Memory 迁移" { t.Fatalf("overwrite failure mutated asset: %+v err=%v", got, err) }
	gotRanges, _ := memory.ListRanges(ctx, projectID)
	if len(gotRanges) != 1 || gotRanges[0].CIDR != "10.0.0.1/32" { t.Fatalf("overwrite failure mutated ranges: %+v", gotRanges) }
	gotCreds, _ := memory.ListCredentials(ctx, projectID)
	if len(gotCreds) != 1 || gotCreds[0].ID != "cred-memory" { t.Fatalf("overwrite failure mutated credentials: %+v", gotCreds) }
	// Failing new project commit must leave no partial asset/ranges/credentials.
	badID := memory.ProjectIDForIdentity("MEM-BAD")
	badNewAsset := storage.Asset{ID: badID, ProjectID: badID, ObjectType: "project", IdentityKey: "mem-bad", Name: "Bad New", Labels: map[string]string{}, CreatedAt: now, UpdatedAt: now}
	badNewRange := accessapi.Range{ID: accessapi.RangeID(badID, "network_device", "10.1.0.1/32"), ProjectID: badID, Category: "network_device", CIDR: "10.1.0.1/32", PrefixLen: 32, AddressCount: 1, Source: source, CreatedAt: now, UpdatedAt: now}
	c1 := cred; c1.ID = "bad-1"; c1.ProjectID = badID; c1.Name = "same-name"; c1.RangeIDs = []string{badNewRange.ID}
	c2 := cred; c2.ID = "bad-2"; c2.ProjectID = badID; c2.Name = "same-name"; c2.RangeIDs = []string{badNewRange.ID}
	if err := memory.CommitProjectTransfer(ctx, transferapi.Commit{Project: badNewAsset, Ranges: []accessapi.Range{badNewRange}, Credentials: []accessapi.Credential{c1, c2}}); err == nil { t.Fatal("expected duplicate credential name failure") }
	if _, err := memory.GetAsset(ctx, badID); err == nil { t.Fatal("failed new commit left project asset") }
	if got, _ := memory.ListRanges(ctx, badID); len(got) != 0 { t.Fatalf("failed new commit left ranges: %+v", got) }
	if got, _ := memory.ListCredentials(ctx, badID); len(got) != 0 { t.Fatalf("failed new commit left credentials: %+v", got) }
}
