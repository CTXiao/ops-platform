package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"ops-platform/platform/core/api/storage"
)

// assetIDFor derives a stable id from the registered identity so repeated
// collection updates the same row instead of creating a new one.
func assetIDFor(projectID, objectType, identity string) string {
	key := objectType + "|" + identity
	if projectID != "" {
		key = projectID + "|" + key
	}
	sum := sha256.Sum256([]byte(key))
	return "asset-" + hex.EncodeToString(sum[:8])
}

func normalizeIdentity(value storage.Asset) (storage.Asset, error) {
	value.IdentityKey = strings.ToLower(strings.TrimSpace(value.IdentityKey))
	if value.IdentityKey == "" {
		if strings.TrimSpace(value.ID) == "" {
			return value, errors.New("asset requires id or identity_key")
		}
		return value, nil
	}
	if strings.TrimSpace(value.ID) == "" {
		value.ID = assetIDFor(value.ProjectID, value.ObjectType, value.IdentityKey)
	}
	return value, nil
}

var _ storage.Store = (*MemoryStore)(nil)
var _ storage.Store = (*SQLiteStore)(nil)

func validateAssociation(value storage.Association) error {
	if strings.TrimSpace(value.ExecutionID) == "" && strings.TrimSpace(value.AuditID) == "" {
		return errors.New("association requires execution_id or audit_id")
	}
	return nil
}

func encodeMap(value map[string]any) (string, error) {
	if value == nil {
		return "{}", nil
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func encodeLabels(value map[string]string) (string, error) {
	labels := value
	if labels == nil {
		labels = map[string]string{}
	}
	raw, err := json.Marshal(labels)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func (m *MemoryStore) UpsertObjectType(_ context.Context, value storage.ObjectType) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.objectTypes[value.Name] = value
	return nil
}

func (m *MemoryStore) GetObjectType(_ context.Context, name string) (*storage.ObjectType, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.objectTypes[name]
	if !ok {
		return nil, storage.ErrNotFound
	}
	return &value, nil
}

func (m *MemoryStore) ListObjectTypes(_ context.Context) ([]storage.ObjectType, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	names := make([]string, 0, len(m.objectTypes))
	for name := range m.objectTypes {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]storage.ObjectType, 0, len(names))
	for _, name := range names {
		out = append(out, m.objectTypes[name])
	}
	return out, nil
}

func (m *MemoryStore) DeleteObjectType(_ context.Context, name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, asset := range m.assets {
		if asset.ObjectType == name {
			return fmt.Errorf("object type %q is in use", name)
		}
	}
	delete(m.objectTypes, name)
	return nil
}

func (m *MemoryStore) UpsertAsset(_ context.Context, value storage.Asset) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.objectTypes[value.ObjectType]; !ok {
		return fmt.Errorf("unknown object type %q", value.ObjectType)
	}
	value, err := normalizeIdentity(value)
	if err != nil {
		return err
	}
	for id, existing := range m.assets {
		if existing.ObjectType != value.ObjectType || value.IdentityKey == "" || existing.IdentityKey != value.IdentityKey {
			continue
		}
		if value.ObjectType != "project" && existing.ProjectID != value.ProjectID {
			continue
		}
		value.ID = id
		value.CreatedAt = existing.CreatedAt
		if value.ProjectID == "" {
			value.ProjectID = existing.ProjectID
		}
		break
	}
	if value.ProjectID == "" && value.ObjectType == "project" {
		value.ProjectID = value.ID
	}
	m.assets[value.ID] = value
	return nil
}

func (m *MemoryStore) GetAsset(_ context.Context, id string) (*storage.Asset, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.assets[id]
	if !ok {
		return nil, storage.ErrNotFound
	}
	return &value, nil
}

func (m *MemoryStore) ListAssets(_ context.Context, objectType string) ([]storage.Asset, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ids := make([]string, 0, len(m.assets))
	for id, asset := range m.assets {
		if objectType == "" || asset.ObjectType == objectType {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	out := make([]storage.Asset, 0, len(ids))
	for _, id := range ids {
		out = append(out, m.assets[id])
	}
	return out, nil
}

func (m *MemoryStore) DeleteAsset(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.assets, id)
	for associationID, association := range m.associations {
		if association.SourceID == id || association.TargetID == id {
			delete(m.associations, associationID)
		}
	}
	return nil
}

func (m *MemoryStore) UpsertAssociation(_ context.Context, value storage.Association) error {
	if err := validateAssociation(value); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.assets[value.SourceID]; !ok {
		return fmt.Errorf("unknown source asset %q", value.SourceID)
	}
	if _, ok := m.assets[value.TargetID]; !ok {
		return fmt.Errorf("unknown target asset %q", value.TargetID)
	}
	for id, association := range m.associations {
		if id != value.ID && association.SourceID == value.SourceID && association.TargetID == value.TargetID && association.Kind == value.Kind {
			return fmt.Errorf("association already exists")
		}
	}
	m.associations[value.ID] = value
	return nil
}

func (m *MemoryStore) GetAssociation(_ context.Context, id string) (*storage.Association, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.associations[id]
	if !ok {
		return nil, storage.ErrNotFound
	}
	return &value, nil
}

func (m *MemoryStore) ListAssociations(_ context.Context, assetID string) ([]storage.Association, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ids := make([]string, 0, len(m.associations))
	for id, association := range m.associations {
		if assetID == "" || association.SourceID == assetID || association.TargetID == assetID {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	out := make([]storage.Association, 0, len(ids))
	for _, id := range ids {
		out = append(out, m.associations[id])
	}
	return out, nil
}

func (m *MemoryStore) DeleteAssociation(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.associations, id)
	return nil
}

func (s *SQLiteStore) UpsertObjectType(ctx context.Context, value storage.ObjectType) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO object_type (name, display_name, module_id, source, created_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET
			display_name=excluded.display_name, module_id=excluded.module_id, source=excluded.source
	`, value.Name, value.DisplayName, nullable(value.ModuleID), value.Source, value.CreatedAt.UTC().Format(time.RFC3339Nano))
	return err
}

func (s *SQLiteStore) GetObjectType(ctx context.Context, name string) (*storage.ObjectType, error) {
	var value storage.ObjectType
	var moduleID sql.NullString
	var createdAt string
	err := s.db.QueryRowContext(ctx, `SELECT name, display_name, module_id, source, created_at FROM object_type WHERE name = ?`, name).
		Scan(&value.Name, &value.DisplayName, &moduleID, &value.Source, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, storage.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	value.ModuleID = moduleID.String
	if parsed, parseErr := time.Parse(time.RFC3339Nano, createdAt); parseErr == nil {
		value.CreatedAt = parsed
	}
	return &value, nil
}

func (s *SQLiteStore) ListObjectTypes(ctx context.Context) ([]storage.ObjectType, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT name FROM object_type ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]storage.ObjectType, 0, len(names))
	for _, name := range names {
		value, err := s.GetObjectType(ctx, name)
		if err != nil {
			return nil, err
		}
		out = append(out, *value)
	}
	return out, nil
}

func (s *SQLiteStore) DeleteObjectType(ctx context.Context, name string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM object_type WHERE name = ?`, name)
	return err
}

func (s *SQLiteStore) UpsertAsset(ctx context.Context, value storage.Asset) error {
	value, err := normalizeIdentity(value)
	if err != nil {
		return err
	}
	if value.IdentityKey != "" {
		var existing, existingProject string
		var lookupErr error
		if value.ObjectType == "project" {
			lookupErr = s.db.QueryRowContext(ctx,
				`SELECT id, COALESCE(project_id, '') FROM asset WHERE object_type = ? AND identity_key = ?`,
				value.ObjectType, value.IdentityKey).Scan(&existing, &existingProject)
		} else {
			lookupErr = s.db.QueryRowContext(ctx,
				`SELECT id, COALESCE(project_id, '') FROM asset WHERE object_type = ? AND identity_key = ? AND COALESCE(project_id, '') = ?`,
				value.ObjectType, value.IdentityKey, value.ProjectID).Scan(&existing, &existingProject)
		}
		switch {
		case lookupErr == nil:
			value.ID = existing
			if value.ProjectID == "" {
				value.ProjectID = existingProject
			}
		case !errors.Is(lookupErr, sql.ErrNoRows):
			return lookupErr
		}
	}
	if value.ProjectID == "" && value.ObjectType == "project" {
		value.ProjectID = value.ID
	}
	labels, err := encodeLabels(value.Labels)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO asset (id, project_id, object_type, name, identity_key, ip, cluster_id, namespace, pod_name, service_name, order_id, vendor, os, version, labels_json, last_execution_id, last_seen_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			project_id=COALESCE(excluded.project_id, asset.project_id),
			object_type=excluded.object_type, name=excluded.name, identity_key=excluded.identity_key,
			ip=excluded.ip, cluster_id=excluded.cluster_id,
			namespace=excluded.namespace, pod_name=excluded.pod_name, service_name=excluded.service_name,
			order_id=excluded.order_id, vendor=excluded.vendor, os=excluded.os, version=excluded.version,
			labels_json=excluded.labels_json, last_execution_id=excluded.last_execution_id,
			last_seen_at=excluded.last_seen_at, updated_at=excluded.updated_at
	`, value.ID, nullable(value.ProjectID), value.ObjectType, value.Name, nullable(value.IdentityKey),
		nullable(value.IP), nullable(value.ClusterID), nullable(value.Namespace),
		nullable(value.PodName), nullable(value.ServiceName), nullable(value.OrderID), nullable(value.Vendor),
		nullable(value.OS), nullable(value.Version), labels, nullable(value.LastExecutionID),
		nullableFormat(value.LastSeenAt), value.CreatedAt.UTC().Format(time.RFC3339Nano),
		value.UpdatedAt.UTC().Format(time.RFC3339Nano))
	return err
}

func (s *SQLiteStore) GetAsset(ctx context.Context, id string) (*storage.Asset, error) {
	var value storage.Asset
	var labelsJSON string
	var createdAt, updatedAt string
	var projectID, identityKey, ip, clusterID, namespace, podName, serviceName, orderID, vendor, osVersion, version sql.NullString
	var lastExecutionID, lastSeenAt sql.NullString
	err := s.db.QueryRowContext(ctx, `
		SELECT id, project_id, object_type, name, identity_key, ip, cluster_id, namespace, pod_name, service_name, order_id, vendor, os, version, labels_json, last_execution_id, last_seen_at, created_at, updated_at
		FROM asset WHERE id = ?`, id).
		Scan(&value.ID, &projectID, &value.ObjectType, &value.Name, &identityKey, &ip, &clusterID, &namespace, &podName, &serviceName, &orderID, &vendor, &osVersion, &version, &labelsJSON, &lastExecutionID, &lastSeenAt, &createdAt, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, storage.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	value.ProjectID = projectID.String
	value.IdentityKey = identityKey.String
	value.IP, value.ClusterID, value.Namespace = ip.String, clusterID.String, namespace.String
	value.PodName, value.ServiceName, value.OrderID = podName.String, serviceName.String, orderID.String
	value.Vendor, value.OS, value.Version = vendor.String, osVersion.String, version.String
	value.LastExecutionID = lastExecutionID.String
	if err := json.Unmarshal([]byte(labelsJSON), &value.Labels); err != nil {
		return nil, err
	}
	if parsed, parseErr := time.Parse(time.RFC3339Nano, lastSeenAt.String); parseErr == nil {
		value.LastSeenAt = parsed
	}
	if parsed, parseErr := time.Parse(time.RFC3339Nano, createdAt); parseErr == nil {
		value.CreatedAt = parsed
	}
	if parsed, parseErr := time.Parse(time.RFC3339Nano, updatedAt); parseErr == nil {
		value.UpdatedAt = parsed
	}
	return &value, nil
}

func (s *SQLiteStore) ListAssets(ctx context.Context, objectType string) ([]storage.Asset, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM asset WHERE (? = '' OR object_type = ?) ORDER BY id`, objectType, objectType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]storage.Asset, 0, len(ids))
	for _, id := range ids {
		value, err := s.GetAsset(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, *value)
	}
	return out, nil
}

func (s *SQLiteStore) DeleteAsset(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM asset WHERE id = ?`, id)
	return err
}

func (s *SQLiteStore) UpsertAssociation(ctx context.Context, value storage.Association) error {
	if err := validateAssociation(value); err != nil {
		return err
	}
	evidence, err := encodeMap(value.Evidence)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO association (id, source_id, target_id, kind, evidence_json, execution_id, action_id, audit_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			source_id=excluded.source_id, target_id=excluded.target_id, kind=excluded.kind,
			evidence_json=excluded.evidence_json, execution_id=excluded.execution_id,
			action_id=excluded.action_id, audit_id=excluded.audit_id
	`, value.ID, value.SourceID, value.TargetID, value.Kind, evidence,
		nullable(value.ExecutionID), nullable(value.ActionID), nullable(value.AuditID),
		value.CreatedAt.UTC().Format(time.RFC3339Nano))
	return err
}

func (s *SQLiteStore) GetAssociation(ctx context.Context, id string) (*storage.Association, error) {
	var value storage.Association
	var evidenceJSON string
	var createdAt string
	var executionID, actionID, auditID sql.NullString
	err := s.db.QueryRowContext(ctx, `
		SELECT id, source_id, target_id, kind, evidence_json, execution_id, action_id, audit_id, created_at
		FROM association WHERE id = ?`, id).
		Scan(&value.ID, &value.SourceID, &value.TargetID, &value.Kind, &evidenceJSON, &executionID, &actionID, &auditID, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, storage.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	value.ExecutionID, value.ActionID, value.AuditID = executionID.String, actionID.String, auditID.String
	if err := json.Unmarshal([]byte(evidenceJSON), &value.Evidence); err != nil {
		return nil, err
	}
	if parsed, parseErr := time.Parse(time.RFC3339Nano, createdAt); parseErr == nil {
		value.CreatedAt = parsed
	}
	return &value, nil
}

func (s *SQLiteStore) ListAssociations(ctx context.Context, assetID string) ([]storage.Association, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id FROM association WHERE (? = '' OR source_id = ? OR target_id = ?) ORDER BY id`,
		assetID, assetID, assetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]storage.Association, 0, len(ids))
	for _, id := range ids {
		value, err := s.GetAssociation(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, *value)
	}
	return out, nil
}

func (s *SQLiteStore) DeleteAssociation(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM association WHERE id = ?`, id)
	return err
}
