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
)

type storedPlan struct {
	projectID string
	payload   []byte
}

// ListCredentials implements access.Repository for the in-memory adapter.
func (m *MemoryStore) ListCredentials(_ context.Context, projectID string) ([]accessapi.Credential, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]accessapi.Credential, 0)
	for _, item := range m.credentials {
		if item.ProjectID == projectID {
			out = append(out, cloneCredential(item))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func cloneCredential(item accessapi.Credential) accessapi.Credential {
	out := item
	out.PublicFields = copyStrings(item.PublicFields)
	out.Ciphertext = append([]byte(nil), item.Ciphertext...)
	out.RangeIDs = append([]string(nil), item.RangeIDs...)
	out.Source.ModulePath = append([]string(nil), item.Source.ModulePath...)
	out.Applicability = append([]string{}, item.Applicability...)
	out.Limitations = append([]string{}, item.Limitations...)
	out.VerificationSource = cloneVerificationSource(item.VerificationSource)
	if out.Applicability == nil {
		out.Applicability = []string{}
	}
	if out.Limitations == nil {
		out.Limitations = []string{}
	}
	if item.ExpiresAt != nil {
		value := *item.ExpiresAt
		out.ExpiresAt = &value
	}
	if item.LastVerifiedAt != nil {
		value := *item.LastVerifiedAt
		out.LastVerifiedAt = &value
	}
	out.ExpiryStatus = accessapi.ExpiryStatusAt(out.ExpiresAt, time.Now().UTC())
	out.AutoRetryAllowed = accessapi.AutoRetryAllowedFor(out.FailureCategory)
	return out
}

func cloneVerificationSource(source accessapi.SourceRef) accessapi.SourceRef {
	out := source
	out.ModulePath = append([]string{}, source.ModulePath...)
	return out
}

func applyVerificationUpdate(item *accessapi.Credential, update accessapi.VerificationUpdate) {
	item.AuthProtocol = update.AuthProtocol
	item.TransportProtocol = update.TransportProtocol
	item.PermissionLevel = update.PermissionLevel
	item.Applicability = append([]string{}, update.Applicability...)
	if item.Applicability == nil {
		item.Applicability = []string{}
	}
	item.ReadonlyStatus = update.ReadonlyStatus
	if update.LastVerifiedAt != nil {
		value := *update.LastVerifiedAt
		item.LastVerifiedAt = &value
	} else {
		item.LastVerifiedAt = nil
	}
	item.FailureCategory = update.FailureCategory
	item.VerificationSource = cloneVerificationSource(update.VerificationSource)
	item.Limitations = append([]string{}, update.Limitations...)
	if item.Limitations == nil {
		item.Limitations = []string{}
	}
	item.AutoRetryAllowed = accessapi.AutoRetryAllowedFor(update.FailureCategory)
}

func copyStrings(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

// GetCredential returns one project-scoped credential.
func (m *MemoryStore) GetCredential(_ context.Context, projectID, id string) (*accessapi.Credential, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.credentials[id]
	if !ok || item.ProjectID != projectID {
		return nil, accessapi.ErrNotFound
	}
	clone := cloneCredential(item)
	return &clone, nil
}

// UpsertCredential stores one credential and enforces project/name uniqueness.
func (m *MemoryStore) UpsertCredential(_ context.Context, value accessapi.Credential) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, item := range m.credentials {
		if id != value.ID && item.ProjectID == value.ProjectID && item.Name == value.Name {
			return fmt.Errorf("credential name %q already exists in project", value.Name)
		}
	}
	m.credentials[value.ID] = cloneCredential(value)
	return nil
}

// DeleteCredential removes one credential from its owning project.
func (m *MemoryStore) DeleteCredential(_ context.Context, projectID, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, ok := m.credentials[id]
	if !ok || item.ProjectID != projectID {
		return accessapi.ErrNotFound
	}
	delete(m.credentials, id)
	return nil
}

// UpdateCredentialVerification writes only verification metadata for one project-scoped credential.
func (m *MemoryStore) UpdateCredentialVerification(_ context.Context, projectID, credentialID string, update accessapi.VerificationUpdate) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, ok := m.credentials[credentialID]
	if !ok || item.ProjectID != projectID {
		return accessapi.ErrNotFound
	}
	if update.ExpectedMaterialRevision > 0 && item.MaterialRevision != update.ExpectedMaterialRevision {
		return accessapi.ErrConflict
	}
	if update.PermissionLevel == "" {
		update.PermissionLevel = accessapi.PermissionLevelUnknown
	}
	if update.ReadonlyStatus == "" {
		update.ReadonlyStatus = accessapi.ReadonlyStatusUnverified
	}
	applyVerificationUpdate(&item, update)
	item.ExpiryStatus = accessapi.ExpiryStatusAt(item.ExpiresAt, time.Now().UTC())
	m.credentials[credentialID] = item
	return nil
}

// ListRanges returns all normalized ranges for a project.
func (m *MemoryStore) ListRanges(_ context.Context, projectID string) ([]accessapi.Range, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]accessapi.Range, 0)
	for _, item := range m.ranges {
		if item.ProjectID == projectID {
			copyItem := item
			copyItem.Source.ModulePath = append([]string(nil), item.Source.ModulePath...)
			out = append(out, copyItem)
		}
	}
	accessapi.SortRanges(out)
	return out, nil
}

// ReplaceRanges atomically replaces the ranges of one project.
func (m *MemoryStore) ReplaceRanges(_ context.Context, projectID string, items []accessapi.Range) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, item := range m.ranges {
		if item.ProjectID == projectID {
			delete(m.ranges, id)
		}
	}
	for _, item := range items {
		if item.ProjectID != projectID {
			return errors.New("range project mismatch")
		}
		copyItem := item
		copyItem.Source.ModulePath = append([]string(nil), item.Source.ModulePath...)
		m.ranges[item.ID] = copyItem
	}
	return nil
}

// SQLite adapter methods.

// credentialSelectColumns keeps the scan order shared by ListCredentials and GetCredential.
// New verification columns are COALESCEd so legacy databases backfilled with TEXT keep safe defaults.
const credentialSelectColumns = `id, project_id, name, type_id, public_fields_json, ciphertext, range_ids_json, source_json, origin, reusable, validated, COALESCE(material_revision, 1), COALESCE(expires_at, ''), created_at, updated_at, COALESCE(auth_protocol, ''), COALESCE(transport_protocol, ''), COALESCE(permission_level, 'unknown'), COALESCE(applicability_json, '[]'), COALESCE(readonly_status, 'unverified'), COALESCE(last_verified_at, ''), COALESCE(failure_category, ''), COALESCE(verification_source_json, '{}'), COALESCE(limitations_json, '[]')`

func (s *SQLiteStore) ListCredentials(ctx context.Context, projectID string) ([]accessapi.Credential, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+credentialSelectColumns+` FROM access_credential WHERE project_id = ? ORDER BY name, id`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]accessapi.Credential, 0)
	for rows.Next() {
		item, err := scanCredential(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *item)
	}
	return out, rows.Err()
}

func scanCredential(scanner interface{ Scan(...any) error }) (*accessapi.Credential, error) {
	var item accessapi.Credential
	var publicJSON, rangesJSON, sourceJSON, origin, expiresAt, createdAt, updatedAt string
	var authProtocol, transportProtocol, permissionLevel, applicabilityJSON, readonlyStatus, lastVerifiedAt, failureCategory, verificationSourceJSON, limitationsJSON string
	var reusable, validated int
	if err := scanner.Scan(&item.ID, &item.ProjectID, &item.Name, &item.TypeID, &publicJSON, &item.Ciphertext, &rangesJSON, &sourceJSON, &origin, &reusable, &validated, &item.MaterialRevision, &expiresAt, &createdAt, &updatedAt, &authProtocol, &transportProtocol, &permissionLevel, &applicabilityJSON, &readonlyStatus, &lastVerifiedAt, &failureCategory, &verificationSourceJSON, &limitationsJSON); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(publicJSON), &item.PublicFields); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(rangesJSON), &item.RangeIDs); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(sourceJSON), &item.Source); err != nil {
		return nil, err
	}
	item.Origin, item.Reusable, item.Validated = origin, reusable == 1, validated == 1
	item.AuthProtocol, item.TransportProtocol = authProtocol, transportProtocol
	item.PermissionLevel, item.ReadonlyStatus, item.FailureCategory = permissionLevel, readonlyStatus, failureCategory
	if strings.TrimSpace(item.PermissionLevel) == "" {
		item.PermissionLevel = accessapi.PermissionLevelUnknown
	}
	if strings.TrimSpace(item.ReadonlyStatus) == "" {
		item.ReadonlyStatus = accessapi.ReadonlyStatusUnverified
	}
	item.Applicability = []string{}
	if strings.TrimSpace(applicabilityJSON) != "" && strings.TrimSpace(applicabilityJSON) != "null" {
		if err := json.Unmarshal([]byte(applicabilityJSON), &item.Applicability); err != nil {
			return nil, err
		}
		if item.Applicability == nil {
			item.Applicability = []string{}
		}
	}
	item.Limitations = []string{}
	if strings.TrimSpace(limitationsJSON) != "" && strings.TrimSpace(limitationsJSON) != "null" {
		if err := json.Unmarshal([]byte(limitationsJSON), &item.Limitations); err != nil {
			return nil, err
		}
		if item.Limitations == nil {
			item.Limitations = []string{}
		}
	}
	if strings.TrimSpace(verificationSourceJSON) != "" && strings.TrimSpace(verificationSourceJSON) != "null" && strings.TrimSpace(verificationSourceJSON) != "{}" {
		if err := json.Unmarshal([]byte(verificationSourceJSON), &item.VerificationSource); err != nil {
			return nil, err
		}
	}
	if expiresAt != "" {
		parsed, err := time.Parse(time.RFC3339Nano, expiresAt)
		if err != nil {
			return nil, err
		}
		item.ExpiresAt = &parsed
	}
	if lastVerifiedAt != "" {
		parsed, err := time.Parse(time.RFC3339Nano, lastVerifiedAt)
		if err != nil {
			return nil, err
		}
		item.LastVerifiedAt = &parsed
	}
	item.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdAt)
	item.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedAt)
	item.ExpiryStatus = accessapi.ExpiryStatusAt(item.ExpiresAt, time.Now().UTC())
	item.AutoRetryAllowed = accessapi.AutoRetryAllowedFor(item.FailureCategory)
	return &item, nil
}

func (s *SQLiteStore) GetCredential(ctx context.Context, projectID, id string) (*accessapi.Credential, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+credentialSelectColumns+` FROM access_credential WHERE project_id = ? AND id = ?`, projectID, id)
	item, err := scanCredential(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, accessapi.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return item, nil
}

func marshalCredentialJSONList(values []string) (string, error) {
	if values == nil {
		values = []string{}
	}
	raw, err := json.Marshal(values)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func (s *SQLiteStore) UpsertCredential(ctx context.Context, value accessapi.Credential) error {
	publicJSON, err := json.Marshal(value.PublicFields)
	if err != nil {
		return err
	}
	rangesJSON, err := json.Marshal(value.RangeIDs)
	if err != nil {
		return err
	}
	sourceJSON, err := json.Marshal(value.Source)
	if err != nil {
		return err
	}
	applicabilityJSON, err := marshalCredentialJSONList(value.Applicability)
	if err != nil {
		return err
	}
	limitationsJSON, err := marshalCredentialJSONList(value.Limitations)
	if err != nil {
		return err
	}
	verificationSourceJSON, err := json.Marshal(value.VerificationSource)
	if err != nil {
		return err
	}
	if value.PermissionLevel == "" {
		value.PermissionLevel = accessapi.PermissionLevelUnknown
	}
	if value.ReadonlyStatus == "" {
		value.ReadonlyStatus = accessapi.ReadonlyStatusUnverified
	}
	if value.MaterialRevision < 1 {
		value.MaterialRevision = 1
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO access_credential (id, project_id, name, type_id, public_fields_json, ciphertext, range_ids_json, source_json, origin, reusable, validated, material_revision, expires_at, created_at, updated_at, auth_protocol, transport_protocol, permission_level, applicability_json, readonly_status, last_verified_at, failure_category, verification_source_json, limitations_json) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT(id) DO UPDATE SET name=excluded.name, type_id=excluded.type_id, public_fields_json=excluded.public_fields_json, ciphertext=excluded.ciphertext, range_ids_json=excluded.range_ids_json, source_json=excluded.source_json, origin=excluded.origin, reusable=excluded.reusable, validated=excluded.validated, material_revision=excluded.material_revision, expires_at=excluded.expires_at, updated_at=excluded.updated_at, auth_protocol=excluded.auth_protocol, transport_protocol=excluded.transport_protocol, permission_level=excluded.permission_level, applicability_json=excluded.applicability_json, readonly_status=excluded.readonly_status, last_verified_at=excluded.last_verified_at, failure_category=excluded.failure_category, verification_source_json=excluded.verification_source_json, limitations_json=excluded.limitations_json`, value.ID, value.ProjectID, value.Name, value.TypeID, string(publicJSON), value.Ciphertext, string(rangesJSON), string(sourceJSON), value.Origin, boolInt(value.Reusable), boolInt(value.Validated), value.MaterialRevision, nullableFormatPtr(value.ExpiresAt), value.CreatedAt.UTC().Format(time.RFC3339Nano), value.UpdatedAt.UTC().Format(time.RFC3339Nano), value.AuthProtocol, value.TransportProtocol, value.PermissionLevel, applicabilityJSON, value.ReadonlyStatus, ts(value.LastVerifiedAt), value.FailureCategory, string(verificationSourceJSON), limitationsJSON)
	return err
}

// UpdateCredentialVerification updates only verification metadata. Ciphertext, material_revision, name and range bindings are never modified.
func (s *SQLiteStore) UpdateCredentialVerification(ctx context.Context, projectID, credentialID string, update accessapi.VerificationUpdate) error {
	if update.PermissionLevel == "" {
		update.PermissionLevel = accessapi.PermissionLevelUnknown
	}
	if update.ReadonlyStatus == "" {
		update.ReadonlyStatus = accessapi.ReadonlyStatusUnverified
	}
	applicabilityJSON, err := marshalCredentialJSONList(update.Applicability)
	if err != nil {
		return err
	}
	limitationsJSON, err := marshalCredentialJSONList(update.Limitations)
	if err != nil {
		return err
	}
	verificationSourceJSON, err := json.Marshal(update.VerificationSource)
	if err != nil {
		return err
	}
	query := `UPDATE access_credential SET auth_protocol = ?, transport_protocol = ?, permission_level = ?, applicability_json = ?, readonly_status = ?, last_verified_at = ?, failure_category = ?, verification_source_json = ?, limitations_json = ? WHERE project_id = ? AND id = ?`
	args := []any{update.AuthProtocol, update.TransportProtocol, update.PermissionLevel, applicabilityJSON, update.ReadonlyStatus, ts(update.LastVerifiedAt), update.FailureCategory, string(verificationSourceJSON), limitationsJSON, projectID, credentialID}
	if update.ExpectedMaterialRevision > 0 {
		query += ` AND COALESCE(material_revision, 1) = ?`
		args = append(args, update.ExpectedMaterialRevision)
	}
	result, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows > 0 {
		return nil
	}
	var revision int
	lookupErr := s.db.QueryRowContext(ctx, `SELECT COALESCE(material_revision, 1) FROM access_credential WHERE project_id = ? AND id = ?`, projectID, credentialID).Scan(&revision)
	if errors.Is(lookupErr, sql.ErrNoRows) {
		return accessapi.ErrNotFound
	}
	if lookupErr != nil {
		return lookupErr
	}
	return accessapi.ErrConflict
}

func (s *SQLiteStore) DeleteCredential(ctx context.Context, projectID, id string) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM access_credential WHERE project_id = ? AND id = ?`, projectID, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return accessapi.ErrNotFound
	}
	return nil
}

func (s *SQLiteStore) ListRanges(ctx context.Context, projectID string) ([]accessapi.Range, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, project_id, category, cidr, prefix_len, address_count, source_json, created_at, updated_at FROM access_range WHERE project_id = ? ORDER BY category, cidr`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]accessapi.Range, 0)
	for rows.Next() {
		var item accessapi.Range
		var sourceJSON, createdAt, updatedAt string
		if err := rows.Scan(&item.ID, &item.ProjectID, &item.Category, &item.CIDR, &item.PrefixLen, &item.AddressCount, &sourceJSON, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(sourceJSON), &item.Source); err != nil {
			return nil, err
		}
		item.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdAt)
		item.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedAt)
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	accessapi.SortRanges(out)
	return out, nil
}

func (s *SQLiteStore) ReplaceRanges(ctx context.Context, projectID string, items []accessapi.Range) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM access_range WHERE project_id = ?`, projectID); err != nil {
		return err
	}
	for _, item := range items {
		if item.ProjectID != projectID {
			return errors.New("range project mismatch")
		}
		sourceJSON, err := json.Marshal(item.Source)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO access_range (id, project_id, category, cidr, prefix_len, address_count, source_json, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, item.ID, item.ProjectID, item.Category, item.CIDR, item.PrefixLen, item.AddressCount, string(sourceJSON), item.CreatedAt.UTC().Format(time.RFC3339Nano), item.UpdatedAt.UTC().Format(time.RFC3339Nano))
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

// SaveOnboardingPlan stores a plan snapshot keyed by root execution id.
func (m *MemoryStore) SaveOnboardingPlan(_ context.Context, runID, projectID string, payload []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onboardingPlans[runID] = storedPlan{projectID: projectID, payload: append([]byte(nil), payload...)}
	return nil
}

// GetOnboardingPlan loads a plan snapshot in its owning project.
func (m *MemoryStore) GetOnboardingPlan(_ context.Context, runID, projectID string) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.onboardingPlans[runID]
	if !ok || item.projectID != projectID {
		return nil, accessapi.ErrNotFound
	}
	return append([]byte(nil), item.payload...), nil
}

// SaveOnboardingPlan stores a plan snapshot in SQLite.
func (s *SQLiteStore) SaveOnboardingPlan(ctx context.Context, runID, projectID string, payload []byte) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO onboarding_plan (run_id, project_id, plan_json, created_at) VALUES (?, ?, ?, ?) ON CONFLICT(run_id) DO UPDATE SET project_id=excluded.project_id, plan_json=excluded.plan_json, created_at=excluded.created_at`, runID, projectID, string(payload), time.Now().UTC().Format(time.RFC3339Nano))
	return err
}

// GetOnboardingPlan loads a plan snapshot from SQLite by owning project.
func (s *SQLiteStore) GetOnboardingPlan(ctx context.Context, runID, projectID string) ([]byte, error) {
	var payload string
	err := s.db.QueryRowContext(ctx, `SELECT plan_json FROM onboarding_plan WHERE run_id = ? AND project_id = ?`, runID, projectID).Scan(&payload)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, accessapi.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return []byte(payload), nil
}
