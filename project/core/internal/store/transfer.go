package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	accessapi "ops-platform/platform/core/api/access"
	transferapi "ops-platform/platform/core/api/transfer"
	"ops-platform/platform/core/api/storage"
)

// ProjectIDForIdentity returns the deterministic project asset id used for a new project.
func (m *MemoryStore) ProjectIDForIdentity(identity string) string {
	return assetIDFor("", "project", strings.ToLower(strings.TrimSpace(identity)))
}

// ProjectIDForIdentity returns the deterministic project asset id used for a new project.
func (s *SQLiteStore) ProjectIDForIdentity(identity string) string {
	return assetIDFor("", "project", strings.ToLower(strings.TrimSpace(identity)))
}

// RecordTransferAudit records a secret-free transfer audit event.
func (m *MemoryStore) RecordTransferAudit(ctx context.Context, entry transferapi.AuditEntry) error {
	return m.RecordAudit(ctx, AuditEntry{Actor: entry.Actor, Action: entry.Action, ObjectType: entry.ObjectType, ObjectID: entry.ObjectID, Detail: entry.Detail, At: entry.At})
}

// RecordTransferAudit records a secret-free transfer audit event.
func (s *SQLiteStore) RecordTransferAudit(ctx context.Context, entry transferapi.AuditEntry) error {
	return s.RecordAudit(ctx, AuditEntry{Actor: entry.Actor, Action: entry.Action, ObjectType: entry.ObjectType, ObjectID: entry.ObjectID, Detail: entry.Detail, At: entry.At})
}

// CommitProjectTransfer atomically creates or overwrites a project and its access configuration.
func (m *MemoryStore) CommitProjectTransfer(_ context.Context, commit transferapi.Commit) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	asset, err := normalizeIdentity(commit.Project)
	if err != nil || asset.ObjectType != "project" || asset.IdentityKey == "" {
		if err == nil { err = errors.New("invalid project asset") }
		return err
	}
	now := time.Now().UTC()
	if asset.CreatedAt.IsZero() { asset.CreatedAt = now }
	if asset.UpdatedAt.IsZero() { asset.UpdatedAt = now }
	// Build complete temporary copies; commit them to the store only after every validation succeeds.
	assets := make(map[string]storage.Asset, len(m.assets)+1)
	for id, item := range m.assets { assets[id] = item }
	credentials := make(map[string]accessapi.Credential, len(m.credentials)+len(commit.Credentials))
	for id, item := range m.credentials { credentials[id] = item }
	ranges := make(map[string]accessapi.Range, len(m.ranges)+len(commit.Ranges))
	for id, item := range m.ranges { ranges[id] = item }
	targetID := strings.TrimSpace(commit.ExistingProjectID)
	if commit.Overwrite {
		current, ok := assets[targetID]
		if !ok || current.ObjectType != "project" { return errors.New("project not found for overwrite") }
		for id, item := range assets {
			if id != targetID && item.ObjectType == "project" && strings.EqualFold(item.IdentityKey, asset.IdentityKey) { return transferapi.ErrProjectConflict }
		}
		current.Name = asset.Name
		current.IdentityKey = asset.IdentityKey
		current.Labels = copyStrings(asset.Labels)
		current.UpdatedAt = now
		assets[targetID] = current
		asset = current
	} else {
		if existing, ok := assets[asset.ID]; ok && existing.ObjectType == "project" { return transferapi.ErrProjectConflict }
		for _, item := range assets {
			if item.ObjectType == "project" && strings.EqualFold(item.IdentityKey, asset.IdentityKey) { return transferapi.ErrProjectConflict }
		}
		targetID = asset.ID
		asset.ProjectID = targetID
		asset.Labels = copyStrings(asset.Labels)
		assets[asset.ID] = asset
	}
	for id, item := range credentials { if item.ProjectID == targetID { delete(credentials, id) } }
	for id, item := range ranges { if item.ProjectID == targetID { delete(ranges, id) } }
	for _, item := range commit.Ranges {
		if item.ProjectID != targetID { return errors.New("range project mismatch") }
		if _, exists := ranges[item.ID]; exists { return errors.New("duplicate range id") }
		copyItem := item
		copyItem.Source.ModulePath = append([]string(nil), item.Source.ModulePath...)
		ranges[item.ID] = copyItem
	}
	seenNames := map[string]bool{}
	for _, item := range commit.Credentials {
		if item.ProjectID != targetID { return errors.New("credential project mismatch") }
		if _, exists := credentials[item.ID]; exists { return errors.New("duplicate credential id") }
		if strings.TrimSpace(item.Name) == "" || seenNames[item.Name] { return fmt.Errorf("credential name %q already exists in project", item.Name) }
		seenNames[item.Name] = true
		credentials[item.ID] = cloneCredential(item)
	}
	audits := append([]AuditEntry(nil), m.audits...)
	if commit.Audit.Action != "" {
		entry := commit.Audit
		if entry.At.IsZero() { entry.At = now }
		audits = append(audits, AuditEntry{Actor: entry.Actor, Action: entry.Action, ObjectType: entry.ObjectType, ObjectID: entry.ObjectID, Detail: entry.Detail, At: entry.At})
	}
	m.assets = assets
	m.credentials = credentials
	m.ranges = ranges
	m.audits = audits
	return nil
}

// CommitProjectTransfer atomically creates or overwrites a project and its access configuration.
func (s *SQLiteStore) CommitProjectTransfer(ctx context.Context, commit transferapi.Commit) error {
	asset, err := normalizeIdentity(commit.Project)
	if err != nil || asset.ObjectType != "project" || asset.IdentityKey == "" {
		if err == nil { err = errors.New("invalid project asset") }
		return err
	}
	now := time.Now().UTC()
	if asset.CreatedAt.IsZero() { asset.CreatedAt = now }
	if asset.UpdatedAt.IsZero() { asset.UpdatedAt = now }
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil { return err }
	defer func() { _ = tx.Rollback() }()
	targetID := strings.TrimSpace(commit.ExistingProjectID)
	if commit.Overwrite {
		if targetID == "" { return errors.New("project not found for overwrite") }
		var objectType string
		if err := tx.QueryRowContext(ctx, `SELECT object_type FROM asset WHERE id = ?`, targetID).Scan(&objectType); err != nil {
			if errors.Is(err, sql.ErrNoRows) { return errors.New("project not found for overwrite") }
			return err
		}
		if objectType != "project" { return errors.New("project not found for overwrite") }
		var other string
		err := tx.QueryRowContext(ctx, `SELECT id FROM asset WHERE object_type = ? AND identity_key = ? AND id <> ?`, "project", asset.IdentityKey, targetID).Scan(&other)
		if err == nil { return transferapi.ErrProjectConflict }
		if !errors.Is(err, sql.ErrNoRows) { return err }
		labels, err := encodeLabels(asset.Labels)
		if err != nil { return err }
		if _, err := tx.ExecContext(ctx, `UPDATE asset SET name = ?, identity_key = ?, labels_json = ?, updated_at = ? WHERE id = ? AND object_type = ?`, asset.Name, asset.IdentityKey, labels, now.UTC().Format(time.RFC3339Nano), targetID, "project"); err != nil { return err }
		asset.ID = targetID
		asset.ProjectID = targetID
		if _, err := tx.ExecContext(ctx, `DELETE FROM access_credential WHERE project_id = ?`, targetID); err != nil { return err }
		if _, err := tx.ExecContext(ctx, `DELETE FROM access_range WHERE project_id = ?`, targetID); err != nil { return err }
	} else {
		if asset.ID == "" { return errors.New("project id is required") }
		var other string
		err := tx.QueryRowContext(ctx, `SELECT id FROM asset WHERE object_type = ? AND identity_key = ?`, "project", asset.IdentityKey).Scan(&other)
		if err == nil { return transferapi.ErrProjectConflict }
		if !errors.Is(err, sql.ErrNoRows) { return err }
		targetID = asset.ID
		asset.ProjectID = targetID
		labels, err := encodeLabels(asset.Labels)
		if err != nil { return err }
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO asset (id, project_id, object_type, name, identity_key, ip, cluster_id, namespace, pod_name, service_name, order_id, vendor, os, version, labels_json, last_execution_id, last_seen_at, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			asset.ID, nullable(asset.ProjectID), asset.ObjectType, asset.Name, nullable(asset.IdentityKey), nullable(asset.IP), nullable(asset.ClusterID), nullable(asset.Namespace), nullable(asset.PodName), nullable(asset.ServiceName), nullable(asset.OrderID), nullable(asset.Vendor), nullable(asset.OS), nullable(asset.Version), labels, nullable(asset.LastExecutionID), nullableFormat(asset.LastSeenAt), asset.CreatedAt.UTC().Format(time.RFC3339Nano), asset.UpdatedAt.UTC().Format(time.RFC3339Nano)); err != nil { return err }
	}
	for _, item := range commit.Ranges {
		if item.ProjectID != targetID { return errors.New("range project mismatch") }
		sourceJSON, err := json.Marshal(item.Source)
		if err != nil { return err }
		if _, err := tx.ExecContext(ctx, `INSERT INTO access_range (id, project_id, category, cidr, prefix_len, address_count, source_json, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, item.ID, item.ProjectID, item.Category, item.CIDR, item.PrefixLen, item.AddressCount, string(sourceJSON), item.CreatedAt.UTC().Format(time.RFC3339Nano), item.UpdatedAt.UTC().Format(time.RFC3339Nano)); err != nil { return err }
	}
	for _, item := range commit.Credentials {
		if item.ProjectID != targetID { return errors.New("credential project mismatch") }
		publicJSON, err := json.Marshal(item.PublicFields); if err != nil { return err }
		rangesJSON, err := json.Marshal(item.RangeIDs); if err != nil { return err }
		sourceJSON, err := json.Marshal(item.Source); if err != nil { return err }
		applicabilityJSON, err := marshalCredentialJSONList(item.Applicability); if err != nil { return err }
		limitationsJSON, err := marshalCredentialJSONList(item.Limitations); if err != nil { return err }
		verificationSourceJSON, err := json.Marshal(item.VerificationSource); if err != nil { return err }
		permission := item.PermissionLevel; if permission == "" { permission = accessapi.PermissionLevelUnknown }
		readonly := item.ReadonlyStatus; if readonly == "" { readonly = accessapi.ReadonlyStatusUnverified }
		revision := item.MaterialRevision; if revision < 1 { revision = 1 }
		if _, err := tx.ExecContext(ctx, `INSERT INTO access_credential (id, project_id, name, type_id, public_fields_json, ciphertext, range_ids_json, source_json, origin, reusable, validated, material_revision, expires_at, created_at, updated_at, auth_protocol, transport_protocol, permission_level, applicability_json, readonly_status, last_verified_at, failure_category, verification_source_json, limitations_json) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, item.ID, item.ProjectID, item.Name, item.TypeID, string(publicJSON), item.Ciphertext, string(rangesJSON), string(sourceJSON), item.Origin, boolInt(item.Reusable), boolInt(item.Validated), revision, nullableFormatPtr(item.ExpiresAt), item.CreatedAt.UTC().Format(time.RFC3339Nano), item.UpdatedAt.UTC().Format(time.RFC3339Nano), item.AuthProtocol, item.TransportProtocol, permission, applicabilityJSON, readonly, ts(item.LastVerifiedAt), item.FailureCategory, string(verificationSourceJSON), limitationsJSON); err != nil { return err }
	}
	if commit.Audit.Action != "" {
		at := commit.Audit.At; if at.IsZero() { at = now }
		id := fmt.Sprintf("audit-%d-%d", at.UTC().UnixNano(), auditSeq.Add(1))
		if _, err := tx.ExecContext(ctx, `INSERT INTO audit_log (id, actor, action, object_type, object_id, execution_id, detail_json, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, id, commit.Audit.Actor, commit.Audit.Action, commit.Audit.ObjectType, commit.Audit.ObjectID, nullable(""), commit.Audit.Detail, at.UTC().Format(time.RFC3339Nano)); err != nil { return err }
	}
	return tx.Commit()
}

var _ = sort.Strings
var _ = storage.Asset{}
var _ = accessapi.Credential{}
