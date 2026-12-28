package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	accessapi "ops-platform/platform/core/api/access"
	apierrors "ops-platform/platform/core/api/errors"
	"ops-platform/platform/core/api/storage"
	transferapi "ops-platform/platform/core/api/transfer"
)

// TransferStore is the backend-owned persistence contract for project configuration imports.
type TransferStore interface {
	ProjectIDForIdentity(identity string) string
	CommitProjectTransfer(ctx context.Context, commit transferapi.Commit) error
	RecordTransferAudit(ctx context.Context, entry transferapi.AuditEntry) error
}

type transferStore = TransferStore

type exportProjectRequest struct {
	Passphrase string `json:"passphrase"`
}

func transferSafeName(value string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(value)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else if r == ' ' || r == '.' {
			b.WriteRune('-')
		}
	}
	out := b.String()
	if out == "" { out = "project" }
	if len(out) > 48 { out = out[:48] }
	return out
}

func (s *Server) exportProjectTransfer(w http.ResponseWriter, r *http.Request) {
	projectID, ok := s.validateProjectContext(w, r.Context(), r.PathValue("id"))
	if !ok { return }
	if s.Access == nil || s.Storage == nil || s.Transfer == nil {
		writeError(w, apierrors.Internal, "project transfer is not configured")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var request exportProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, apierrors.InvalidBody, "invalid JSON body")
		return
	}
	if err := transferapi.ValidatePassphrase(request.Passphrase); err != nil {
		writeError(w, apierrors.ProjectTransferInvalid, err.Error())
		return
	}
	ctx := r.Context()
	project, err := s.Storage.GetAsset(ctx, projectID)
	if err != nil || project.ObjectType != "project" {
		writeError(w, apierrors.ProjectNotFound, "project not found")
		return
	}
	ranges, err := s.Access.ListRanges(ctx, projectID)
	if err != nil { writeError(w, apierrors.Internal, "project export failed"); return }
	manual, err := s.Access.ExportManualCredentials(ctx, projectID, s.credentialTypes())
	if err != nil { writeError(w, apierrors.ProjectTransferInvalid, "project export failed"); return }
	payload := transferapi.Payload{
		SchemaVersion: transferapi.SchemaVersion, PlatformVersion: s.Version, ExportedAt: time.Now().UTC(),
		Project: transferapi.ProjectInfo{Name: project.Name, Code: project.IdentityKey, Owner: project.Labels["owner"], Customer: project.Labels["customer"]},
		Ranges: make([]transferapi.RangePayload, 0, len(ranges)), Credentials: make([]transferapi.CredentialPayload, 0, len(manual)),
	}
	rangeKey := map[string]string{}
	for index, item := range ranges {
		key := fmt.Sprintf("r%d", index+1)
		rangeKey[item.ID] = key
		payload.Ranges = append(payload.Ranges, transferapi.RangePayload{Key: key, Category: item.Category, CIDR: item.CIDR})
	}
	for index, item := range manual {
		keys := make([]string, 0, len(item.RangeIDs))
		for _, rangeID := range item.RangeIDs {
			key, exists := rangeKey[rangeID]
			if !exists { writeError(w, apierrors.ProjectTransferInvalid, "project export failed"); return }
			keys = append(keys, key)
		}
		payload.Credentials = append(payload.Credentials, transferapi.CredentialPayload{Key: fmt.Sprintf("c%d", index+1), TypeID: item.TypeID, PublicFields: item.PublicFields, SecretFields: item.SecretFields, RangeKeys: keys})
	}
	data, err := transferapi.Encrypt(payload, request.Passphrase)
	if err != nil {
		if errors.Is(err, transferapi.ErrPackageTooLarge) { writeError(w, apierrors.ProjectTransferInvalid, "transfer package exceeds limits") } else { writeError(w, apierrors.Internal, "project export failed") }
		return
	}
	detail, _ := json.Marshal(map[string]any{"project_id": projectID, "ranges": len(payload.Ranges), "manual_credentials": len(payload.Credentials)})
	if err := s.Transfer.RecordTransferAudit(ctx, transferapi.AuditEntry{Actor: "api", Action: "project.export", ObjectType: "project", ObjectID: projectID, Detail: string(detail), At: time.Now().UTC()}); err != nil {
		writeError(w, apierrors.Internal, "project export failed")
		return
	}
	filename := "ops-project-" + transferSafeName(project.IdentityKey) + "-" + time.Now().UTC().Format("20060102T150405Z") + ".opsproj"
	w.Header().Set("Content-Type", "application/vnd.ops-platform.project-transfer+json")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+filename+"\"")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (s *Server) transferConflictReport(ctx context.Context, existing *storage.Asset, payload transferapi.Payload) (map[string]any, error) {
	ranges, err := s.Access.ListRanges(ctx, existing.ID)
	if err != nil { return nil, err }
	credentials, err := s.Access.Repo.ListCredentials(ctx, existing.ID)
	if err != nil { return nil, err }
	manual, discovered := 0, 0
	for _, item := range credentials {
		if item.Origin == accessapi.OriginDiscovered { discovered += 1 } else { manual += 1 }
	}
	return map[string]any{
		"existing": map[string]any{"id": existing.ID, "name": existing.Name, "code": existing.IdentityKey, "ranges": len(ranges), "manual_credentials": manual, "discovered_credentials": discovered},
		"incoming": map[string]any{"name": strings.TrimSpace(payload.Project.Name), "code": strings.ToLower(strings.TrimSpace(payload.Project.Code)), "ranges": len(payload.Ranges), "manual_credentials": len(payload.Credentials)},
		"replaces": map[string]any{"ranges": len(ranges), "manual_credentials": manual, "discovered_credentials": discovered},
	}, nil
}

func (s *Server) importProjectTransfer(w http.ResponseWriter, r *http.Request) {
	if s.Access == nil || s.Storage == nil || s.Transfer == nil {
		writeError(w, apierrors.Internal, "project transfer is not configured")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, transferapi.MaxPackageBytes+(2<<20))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		writeError(w, apierrors.InvalidBody, "invalid transfer upload")
		return
	}
	if r.MultipartForm != nil { defer r.MultipartForm.RemoveAll() }
	file, _, err := r.FormFile("file")
	if err != nil { writeError(w, apierrors.InvalidBody, "transfer package is required"); return }
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, transferapi.MaxPackageBytes+1))
	if err != nil || len(data) > transferapi.MaxPackageBytes {
		writeError(w, apierrors.ProjectTransferInvalid, "invalid transfer package")
		return
	}
	passphrase := r.FormValue("passphrase")
	overwriteValue := strings.ToLower(strings.TrimSpace(r.FormValue("overwrite")))
	overwrite := overwriteValue == "true" || overwriteValue == "1"
	payload, err := transferapi.Decrypt(data, passphrase)
	if err != nil { writeError(w, apierrors.ProjectTransferInvalid, err.Error()); return }
	name := strings.TrimSpace(payload.Project.Name)
	code := strings.TrimSpace(payload.Project.Code)
	owner := strings.TrimSpace(payload.Project.Owner)
	customer := strings.TrimSpace(payload.Project.Customer)
	if name == "" || code == "" || len([]rune(name)) > 256 || len([]rune(code)) > 128 || len([]rune(owner)) > 256 || len([]rune(customer)) > 256 {
		writeError(w, apierrors.ProjectTransferInvalid, "invalid project metadata")
		return
	}
	identity := strings.ToLower(code)
	ctx := r.Context()
	projects, err := s.Storage.ListAssets(ctx, "project")
	if err != nil { writeError(w, apierrors.Internal, "project import failed"); return }
	var existing *storage.Asset
	for index := range projects {
		if strings.EqualFold(strings.TrimSpace(projects[index].IdentityKey), identity) {
			item := projects[index]
			existing = &item
			break
		}
	}
	if existing != nil && !overwrite {
		report, reportErr := s.transferConflictReport(ctx, existing, payload)
		if reportErr != nil { writeError(w, apierrors.Internal, "project import failed"); return }
		writeJSON(w, http.StatusConflict, map[string]any{"error": "project already exists; confirm overwrite", "code": apierrors.ProjectConflict, "conflict": report})
		return
	}
	targetID := ""
	if existing != nil { targetID = existing.ID } else { targetID = s.Transfer.ProjectIDForIdentity(identity) }
	if strings.TrimSpace(targetID) == "" { writeError(w, apierrors.Internal, "project import failed"); return }
	now := time.Now().UTC()
	source := s.configSource()
	ranges := make([]accessapi.Range, 0, len(payload.Ranges))
	rangeKeyToID := map[string]string{}
	seenRange := map[string]bool{}
	for _, item := range payload.Ranges {
		key := strings.TrimSpace(item.Key)
		if key == "" || rangeKeyToID[key] != "" { writeError(w, apierrors.ProjectTransferInvalid, "invalid range entry"); return }
		category := strings.TrimSpace(item.Category)
		if !accessapi.IsValidCategory(category) { writeError(w, apierrors.ProjectTransferInvalid, "invalid range category"); return }
		parsed, tokenErrors := accessapi.ParseRangeText(category, strings.TrimSpace(item.CIDR))
		if len(tokenErrors) > 0 || len(parsed) != 1 { writeError(w, apierrors.ProjectTransferInvalid, "invalid range entry"); return }
		rg := parsed[0]
		if seenRange[category+"|"+rg.CIDR] { writeError(w, apierrors.ProjectTransferInvalid, "duplicate range entry"); return }
		seenRange[category+"|"+rg.CIDR] = true
		rg.ID = accessapi.RangeID(targetID, category, rg.CIDR)
		rg.ProjectID = targetID
		rg.Source = source
		rg.CreatedAt = now
		rg.UpdatedAt = now
		rangeKeyToID[key] = rg.ID
		ranges = append(ranges, rg)
	}
	types := s.credentialTypes()
	credentials := make([]accessapi.Credential, 0, len(payload.Credentials))
	seenCredential := map[string]bool{}
	dedicated := map[string]string{}
	for _, item := range payload.Credentials {
		key := strings.TrimSpace(item.Key)
		if key == "" || seenCredential[key] { writeError(w, apierrors.ProjectTransferInvalid, "invalid credential entry"); return }
		seenCredential[key] = true
		typeID := strings.TrimSpace(item.TypeID)
		if typeID == "" { writeError(w, apierrors.ProjectTransferInvalid, "invalid credential entry"); return }
		rangeIDs := make([]string, 0, len(item.RangeKeys))
		for _, rangeKey := range item.RangeKeys {
			id, exists := rangeKeyToID[rangeKey]
			if !exists { writeError(w, apierrors.ProjectTransferInvalid, "invalid credential binding"); return }
			bindingKey := typeID + "|" + id
			if previous, exists := dedicated[bindingKey]; exists && previous != key { writeError(w, apierrors.ProjectTransferInvalid, "duplicate range binding"); return }
			dedicated[bindingKey] = key
			rangeIDs = append(rangeIDs, id)
		}
		credential, buildErr := s.Access.BuildImportedCredential(ctx, targetID, accessapi.NewCredentialID(), typeID, item.PublicFields, item.SecretFields, rangeIDs, types, source)
		if buildErr != nil { writeError(w, apierrors.ProjectTransferInvalid, "invalid credential entry"); return }
		credentials = append(credentials, credential)
	}
	asset := storage.Asset{
		ID: targetID, ProjectID: targetID, ObjectType: "project", IdentityKey: identity, Name: name,
		Labels: map[string]string{"owner": owner, "customer": customer}, CreatedAt: now, UpdatedAt: now,
	}
	if existing != nil { asset.CreatedAt = existing.CreatedAt }
	action := "project.import"
	if existing != nil { action = "project.import_overwrite" }
	detail, _ := json.Marshal(map[string]any{"project_id": targetID, "ranges": len(ranges), "manual_credentials": len(credentials), "overwritten": existing != nil})
	commit := transferapi.Commit{
		Overwrite: existing != nil, ExistingProjectID: targetID, Project: asset, Ranges: ranges, Credentials: credentials,
		Audit: transferapi.AuditEntry{Actor: "api", Action: action, ObjectType: "project", ObjectID: targetID, Detail: string(detail), At: now},
	}
	if err := s.Transfer.CommitProjectTransfer(ctx, commit); err != nil {
		if errors.Is(err, transferapi.ErrProjectConflict) { writeError(w, apierrors.ProjectConflict, "project already exists; confirm overwrite") } else { writeError(w, apierrors.Internal, "project import failed") }
		return
	}
	status := http.StatusCreated
	if existing != nil { status = http.StatusOK }
	writeJSON(w, status, map[string]any{"project": map[string]any{"id": targetID, "name": name, "identity_key": identity}, "overwritten": existing != nil, "ranges": len(ranges), "credentials": len(credentials)})
}
