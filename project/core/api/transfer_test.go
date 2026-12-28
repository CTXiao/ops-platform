package api

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	accessapi "ops-platform/platform/core/api/access"
	"ops-platform/platform/core/api/storage"
	transferapi "ops-platform/platform/core/api/transfer"
	"ops-platform/platform/core/internal/runtime"
	"ops-platform/platform/core/internal/secretbox"
	"ops-platform/platform/core/internal/store"
)

type transferTestEnv struct {
	handler http.Handler
	memory  *store.MemoryStore
	service *accessapi.Service
}

func newTransferTestEnv(t *testing.T) *transferTestEnv {
	t.Helper()
	memory := store.NewMemoryStore()
	for _, item := range []storage.ObjectType{{Name: "project", DisplayName: "Project", CreatedAt: time.Now().UTC()}, {Name: "server", DisplayName: "Server", CreatedAt: time.Now().UTC()}} {
		if err := memory.UpsertObjectType(context.Background(), item); err != nil { t.Fatal(err) }
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil { t.Fatal(err) }
	box, err := secretbox.New(key)
	if err != nil { t.Fatal(err) }
	service := accessapi.NewService(memory, box)
	engine := runtime.NewEngine(memory)
	handler := NewRouter(engine, accessTestRegistry(), t.TempDir(), AuthConfig{Bypass: true}, WithStorage(memory), WithLanding(memory), WithAccess(service), WithTransfer(memory))
	return &transferTestEnv{handler: handler, memory: memory, service: service}
}

func transferTestTypes() []accessapi.CredentialType {
	return []accessapi.CredentialType{
		{ID: "network_device", Title: "网络设备", Fields: []accessapi.FieldDecl{{Name: "username", Required: true}, {Name: "password", Secret: true, Required: true}}},
		{ID: "os", Title: "操作系统", Fields: []accessapi.FieldDecl{{Name: "username", Required: true}, {Name: "password", Secret: true, Required: true}, {Name: "port"}}},
	}
}

func transferConfigSource() accessapi.SourceRef {
	return accessapi.SourceRef{ID: "system.access.config", Title: "项目接入配置", ModuleID: "system", ModulePath: []string{"system"}}
}

func seedTransferProject(t *testing.T, env *transferTestEnv, name, code string) (string, []accessapi.Range, []accessapi.Credential) {
	t.Helper()
	ctx := context.Background()
	rec, payload := accessRequest(t, env.handler, http.MethodPost, "/api/v1/projects", map[string]any{"name": name, "code": code, "owner": "ops", "customer": "cust"})
	if rec.Code != http.StatusCreated { t.Fatalf("create project status=%d body=%s", rec.Code, rec.Body.String()) }
	project, _ := payload["project"].(map[string]any)
	projectID, _ := project["id"].(string)
	if projectID == "" { t.Fatalf("missing project id: %s", rec.Body.String()) }
	if _, err := env.service.ReplaceRanges(ctx, projectID, []accessapi.RangeInput{{Category: "network_device", Input: "10.10.0.1"}, {Category: "physical_os", Input: "10.20.0.0/24"}}, transferConfigSource()); err != nil { t.Fatalf("seed ranges: %v", err) }
	ranges, err := env.service.ListRanges(ctx, projectID)
	if err != nil { t.Fatal(err) }
	var netRange, osRange string
	for _, item := range ranges { if item.Category == "network_device" { netRange = item.ID }; if item.Category == "physical_os" { osRange = item.ID } }
	if netRange == "" || osRange == "" { t.Fatalf("range ids missing: %+v", ranges) }
	ctx = context.Background()
	netCred, err := env.service.UpsertCredential(ctx, projectID, "", accessapi.CredentialInput{TypeID: "network_device", Fields: map[string]string{"username": "netops", "password": "Secret-Transfer-Net-1"}, RangeIDs: []string{netRange}}, transferTestTypes(), transferConfigSource())
	if err != nil { t.Fatalf("create net credential: %v", err) }
	osCred, err := env.service.UpsertCredential(ctx, projectID, "", accessapi.CredentialInput{TypeID: "os", Fields: map[string]string{"username": "root", "password": "Secret-Transfer-OS-2", "port": "2222"}, RangeIDs: []string{osRange}}, transferTestTypes(), transferConfigSource())
	if err != nil { t.Fatalf("create os credential: %v", err) }
	raw, err := env.memory.ListCredentials(ctx, projectID)
	if err != nil { t.Fatal(err) }
	stored := make([]accessapi.Credential, 0, len(raw))
	for _, item := range raw { if item.ID == netCred.ID || item.ID == osCred.ID { stored = append(stored, item) } }
	return projectID, ranges, stored
}

func exportTransferPackage(t *testing.T, handler http.Handler, projectID, passphrase string) []byte {
	t.Helper()
	raw, _ := json.Marshal(map[string]any{"passphrase": passphrase})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+projectID+"/exports", bytes.NewReader(raw)))
	if rec.Code != http.StatusOK { t.Fatalf("export status=%d body=%s", rec.Code, rec.Body.String()) }
	return append([]byte(nil), rec.Body.Bytes()...)
}

func importTransferPackage(t *testing.T, handler http.Handler, data []byte, passphrase string, overwrite bool) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	_ = writer.WriteField("passphrase", passphrase)
	if overwrite { _ = writer.WriteField("overwrite", "true") } else { _ = writer.WriteField("overwrite", "false") }
	part, err := writer.CreateFormFile("file", "project.opsproj")
	if err != nil { t.Fatal(err) }
	_, _ = part.Write(data)
	_ = writer.Close()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/projects/imports", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	handler.ServeHTTP(rec, req)
	payload := map[string]any{}
	_ = json.Unmarshal(rec.Body.Bytes(), &payload)
	return rec, payload
}

func TestProjectTransferRoundTripAcrossInstancesAndConflictOverwrite(t *testing.T) {
	source := newTransferTestEnv(t)
	projectID, ranges, stored := seedTransferProject(t, source, "迁移项目甲", "XFER-A")
	ctx := context.Background()
	expires := time.Now().UTC().Add(24 * time.Hour)
	if _, err := source.service.RecordDiscovered(ctx, projectID, accessapi.DiscoveredInput{Name: "disc-secret", TypeID: "os", Fields: map[string]string{"username": "disc", "password": "disc-secret-value"}, Reusable: true, Validated: true, ExpiresAt: &expires}, accessapi.SourceRef{ID: "module.discovery", ModuleID: "system", ModulePath: []string{"system"}}, transferTestTypes()); err != nil { t.Fatalf("seed discovered: %v", err) }
	passphrase := "correct-horse-battery"
	packageBytes := exportTransferPackage(t, source.handler, projectID, passphrase)
	for _, forbidden := range []string{"迁移项目甲", "Secret-Transfer-Net-1", "Secret-Transfer-OS-2", "netops", "10.10.0.1", "disc-secret-value"} {
		if strings.Contains(string(packageBytes), forbidden) { t.Fatalf("package leaked plaintext %q", forbidden) }
	}
	foundAudit := false
	for _, entry := range source.memory.Audits() { if entry.Action == "project.export" && entry.ObjectID == projectID && !strings.Contains(entry.Detail, "Secret-Transfer") { foundAudit = true } }
	if !foundAudit { t.Fatalf("export audit missing or unsafe: %+v", source.memory.Audits()) }
	target := newTransferTestEnv(t)
	rec, payload := importTransferPackage(t, target.handler, packageBytes, passphrase, false)
	if rec.Code != http.StatusCreated { t.Fatalf("import status=%d body=%s", rec.Code, rec.Body.String()) }
	project, _ := payload["project"].(map[string]any)
	newID, _ := project["id"].(string)
	if newID == "" { t.Fatalf("imported project id invalid: %s", rec.Body.String()) }
	asset, err := target.memory.GetAsset(ctx, newID)
	if err != nil { t.Fatal(err) }
	if asset.Name != "迁移项目甲" || asset.IdentityKey != "xfer-a" || asset.Labels["owner"] != "ops" || asset.Labels["customer"] != "cust" { t.Fatalf("imported asset mismatch: %+v", asset) }
	importedRanges, err := target.service.ListRanges(ctx, newID)
	if err != nil || len(importedRanges) != len(ranges) { t.Fatalf("ranges mismatch: %+v err=%v", importedRanges, err) }
	importedCreds, err := target.memory.ListCredentials(ctx, newID)
	if err != nil || len(importedCreds) != len(stored) { t.Fatalf("credential count mismatch: %d vs %d err=%v", len(importedCreds), len(stored), err) }
	byType := map[string]accessapi.Credential{}
	for _, item := range importedCreds { if _, dup := byType[item.TypeID]; dup { t.Fatalf("duplicate type imported") }; byType[item.TypeID] = item }
	if byType["network_device"].Name == "" || byType["network_device"].Name == "disc-secret" { t.Fatalf("internal name not generated") }
	if _, err := target.service.ResolveCredential(ctx, newID, byType["network_device"].ID, transferTestTypes()); err != nil { t.Fatalf("resolve network credential: %v", err) }
	resolved, err := target.service.ResolveCredential(ctx, newID, byType["os"].ID, transferTestTypes())
	if err != nil { t.Fatalf("resolve os credential: %v", err) }
	if resolved.Fields["username"] != "root" || resolved.Fields["password"] != "Secret-Transfer-OS-2" || resolved.Fields["port"] != "2222" { t.Fatalf("resolved imported fields mismatch: %+v", resolved.Fields) }
	for _, item := range importedCreds { if item.Origin != accessapi.OriginManual { t.Fatalf("discovered credential imported: %+v", item) } }
	// Conflict must be reported without writing.
	beforeCreds, _ := target.memory.ListCredentials(ctx, newID)
	rec, payload = importTransferPackage(t, target.handler, packageBytes, passphrase, false)
	if rec.Code != http.StatusConflict || payload["code"] != "project.conflict" { t.Fatalf("conflict status=%d payload=%v", rec.Code, payload) }
	conflict, _ := payload["conflict"].(map[string]any)
	if conflict == nil { t.Fatalf("conflict report missing: %s", rec.Body.String()) }
	existing, _ := conflict["existing"].(map[string]any)
	if existing["id"] != newID || existing["ranges"].(float64) != 2 || existing["manual_credentials"].(float64) != 2 { t.Fatalf("conflict report mismatch: %v", conflict) }
	afterCreds, _ := target.memory.ListCredentials(ctx, newID)
	if len(beforeCreds) != len(afterCreds) { t.Fatalf("conflict modified credentials") }
	// Overwrite must keep project id, replace ranges/manual credentials, drop discovered, keep other assets.
	if _, err := target.service.RecordDiscovered(ctx, newID, accessapi.DiscoveredInput{Name: "disc-existing", TypeID: "os", Fields: map[string]string{"username": "disc", "password": "disc-password"}, Reusable: true, Validated: true, ExpiresAt: &expires}, accessapi.SourceRef{ID: "module.discovery", ModuleID: "system", ModulePath: []string{"system"}}, transferTestTypes()); err != nil { t.Fatal(err) }
	other := storage.Asset{ID: "asset-keep", ProjectID: newID, ObjectType: "server", IdentityKey: "keep-server", Name: "keep", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	if err := target.memory.UpsertAsset(ctx, other); err != nil { t.Fatal(err) }
	payload2, err := transferapi.Decrypt(packageBytes, passphrase)
	if err != nil { t.Fatal(err) }
	payload2.Project.Name = "迁移项目乙"
	payload2.Project.Customer = "cust2"
	payload2.Ranges = payload2.Ranges[:1]
	payload2.Credentials = payload2.Credentials[:1]
	package2, err := transferapi.Encrypt(payload2, passphrase)
	if err != nil { t.Fatal(err) }
	rec, payload = importTransferPackage(t, target.handler, package2, passphrase, true)
	if rec.Code != http.StatusOK { t.Fatalf("overwrite status=%d body=%s", rec.Code, rec.Body.String()) }
	if payload["overwritten"] != true || payload["project"].(map[string]any)["id"] != newID { t.Fatalf("overwrite result mismatch: %v", payload) }
	asset, _ = target.memory.GetAsset(ctx, newID)
	if asset.Name != "迁移项目乙" || asset.Labels["customer"] != "cust2" { t.Fatalf("overwrite metadata mismatch: %+v", asset) }
	afterRanges, _ := target.service.ListRanges(ctx, newID)
	if len(afterRanges) != 1 { t.Fatalf("overwrite range count = %d", len(afterRanges)) }
	afterCreds, _ = target.memory.ListCredentials(ctx, newID)
	if len(afterCreds) != 1 || afterCreds[0].Origin != accessapi.OriginManual { t.Fatalf("overwrite credentials = %+v", afterCreds) }
	if _, err := target.memory.GetAsset(ctx, "asset-keep"); err != nil { t.Fatalf("overwrite removed unrelated object: %v", err) }
	foundOverwriteAudit := false
	for _, entry := range target.memory.Audits() { if entry.Action == "project.import_overwrite" && entry.ObjectID == newID { foundOverwriteAudit = true } }
	if !foundOverwriteAudit { t.Fatalf("overwrite audit missing") }
}

func TestProjectTransferRejectsBadPassphraseTamperAndInvalidContentAtomically(t *testing.T) {
	source := newTransferTestEnv(t)
	projectID, _, _ := seedTransferProject(t, source, "迁移项目丙", "XFER-B")
	passphrase := "correct-horse-battery"
	packageBytes := exportTransferPackage(t, source.handler, projectID, passphrase)
	target := newTransferTestEnv(t)
	// Wrong passphrase.
	rec, payload := importTransferPackage(t, target.handler, packageBytes, "wrong-passphrase", false)
	if rec.Code != http.StatusUnprocessableEntity || payload["code"] != "project.transfer_invalid" { t.Fatalf("wrong passphrase status=%d body=%s", rec.Code, rec.Body.String()) }
	// Tampered ciphertext.
	var envelope map[string]any
	_ = json.Unmarshal(packageBytes, &envelope)
	cipher, _ := envelope["ciphertext"].(string)
	if len(cipher) < 4 { t.Fatal("missing ciphertext") }
	cipher = cipher[:len(cipher)-4] + (func() string { if strings.HasSuffix(cipher, "AAAA") { return "BBBB" }; return "AAAA" })()
	envelope["ciphertext"] = cipher
	tampered, _ := json.Marshal(envelope)
	rec, payload = importTransferPackage(t, target.handler, tampered, passphrase, false)
	if rec.Code != http.StatusUnprocessableEntity { t.Fatalf("tampered status=%d body=%s", rec.Code, rec.Body.String()) }
	// Semantic invalid content (invalid credential type) is rejected before any write.
	plain, err := transferapi.Decrypt(packageBytes, passphrase)
	if err != nil { t.Fatal(err) }
	plain.Project.Code = "XFER-INVALID"
	plain.Credentials[0].TypeID = "no-such-type"
	invalid, err := transferapi.Encrypt(plain, passphrase)
	if err != nil { t.Fatal(err) }
	rec, payload = importTransferPackage(t, target.handler, invalid, passphrase, false)
	if rec.Code != http.StatusUnprocessableEntity || payload["code"] != "project.transfer_invalid" { t.Fatalf("invalid content status=%d body=%s", rec.Code, rec.Body.String()) }
	projects := []storage.Asset{}
	assets, _ := target.memory.ListAssets(ctx0(), "project")
	projects = append(projects, assets...)
	if len(projects) != 0 { t.Fatalf("failed imports left projects: %+v", projects) }
	// Unsupported schema version envelope.
	plain.Project.Code = "XFER-V2"
	plain.Credentials = nil
	plain.Ranges = nil
	badEnvelope, _ := json.Marshal(map[string]any{"format": transferapi.Format, "schema_version": "9.9", "kdf": transferapi.KDFName, "iterations": transferapi.KDFIterations, "salt": "AAAA", "cipher": transferapi.CipherName, "nonce": "AAAA", "ciphertext": "AAAA"})
	rec, _ = importTransferPackage(t, target.handler, badEnvelope, passphrase, false)
	if rec.Code != http.StatusUnprocessableEntity { t.Fatalf("bad schema status=%d body=%s", rec.Code, rec.Body.String()) }
}

func ctx0() context.Context { return context.Background() }

func TestProjectTransferRejectsInvalidFieldsRangesBindingsAndOversizedWithZeroWrites(t *testing.T) {
	source := newTransferTestEnv(t)
	projectID, _, _ := seedTransferProject(t, source, "迁移项目负例", "XFER-NEG")
	passphrase := "correct-horse-battery"
	packageBytes := exportTransferPackage(t, source.handler, projectID, passphrase)
	target := newTransferTestEnv(t)
	cases := []struct {
		name   string
		mutate func(*transferapi.Payload)
	}{
		{name: "missing required field", mutate: func(p *transferapi.Payload) {
			for index := range p.Credentials {
				if p.Credentials[index].TypeID == "network_device" { delete(p.Credentials[index].SecretFields, "password") }
			}
		}},
		{name: "invalid range", mutate: func(p *transferapi.Payload) { p.Ranges[0].CIDR = "999.999.1.1/40" }},
		{name: "invalid explicit binding", mutate: func(p *transferapi.Payload) {
			for index := range p.Credentials {
				if len(p.Credentials[index].RangeKeys) > 0 { p.Credentials[index].RangeKeys = []string{"missing-range-key"}; break }
			}
		}},
		{name: "duplicate dedicated binding", mutate: func(p *transferapi.Payload) {
			var base transferapi.CredentialPayload
			found := false
			for _, item := range p.Credentials {
				if item.TypeID == "network_device" && len(item.RangeKeys) > 0 { base = item; found = true; break }
			}
			if !found { base = p.Credentials[0] }
			duplicate := base
			duplicate.Key = "dup-" + base.Key
			p.Credentials = append(p.Credentials, duplicate)
		}},
	}
	for index, tc := range cases {
		payload, err := transferapi.Decrypt(packageBytes, passphrase)
		if err != nil { t.Fatal(err) }
		tc.mutate(&payload)
		payload.Project.Code = fmt.Sprintf("XFER-NEG-%d", index)
		data, err := transferapi.Encrypt(payload, passphrase)
		if err != nil { t.Fatalf("%s encrypt: %v", tc.name, err) }
		rec, body := importTransferPackage(t, target.handler, data, passphrase, false)
		if rec.Code != http.StatusUnprocessableEntity || body["code"] != "project.transfer_invalid" { t.Fatalf("%s status=%d body=%s", tc.name, rec.Code, rec.Body.String()) }
	}
	oversized := make([]byte, transferapi.MaxPackageBytes+1)
	rec, body := importTransferPackage(t, target.handler, oversized, passphrase, false)
	if rec.Code != http.StatusUnprocessableEntity || body["code"] != "project.transfer_invalid" { t.Fatalf("oversized package status=%d body=%s", rec.Code, rec.Body.String()) }
	assets, err := target.memory.ListAssets(context.Background(), "project")
	if err != nil { t.Fatal(err) }
	if len(assets) != 0 { t.Fatalf("failed imports left projects: %+v", assets) }
}

func TestProjectExportRejectsOversizedProject(t *testing.T) {
	env := newTransferTestEnv(t)
	projectID, _, _ := seedTransferProject(t, env, "迁移项目超限", "XFER-LIMIT")
	now := time.Now().UTC()
	source := transferConfigSource()
	ranges := make([]accessapi.Range, transferapi.MaxRanges+1)
	for index := range ranges {
		cidr := fmt.Sprintf("10.%d.%d.1/32", (index/250)%250, index%250)
		ranges[index] = accessapi.Range{ID: accessapi.RangeID(projectID, "physical_os", cidr), ProjectID: projectID, Category: "physical_os", CIDR: cidr, PrefixLen: 32, AddressCount: 1, Source: source, CreatedAt: now, UpdatedAt: now}
	}
	if err := env.memory.ReplaceRanges(context.Background(), projectID, ranges); err != nil { t.Fatal(err) }
	raw, _ := json.Marshal(map[string]any{"passphrase": "correct-horse-battery"})
	rec := httptest.NewRecorder()
	env.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+projectID+"/exports", bytes.NewReader(raw)))
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "project.transfer_invalid") { t.Fatalf("oversized export status=%d body=%s", rec.Code, rec.Body.String()) }
}
