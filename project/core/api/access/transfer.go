package access

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// ManualCredentialExport is the decrypted manual credential material used only by backend migration.
type ManualCredentialExport struct {
	TypeID       string
	PublicFields map[string]string
	SecretFields map[string]string
	RangeIDs     []string
}

// NewCredentialID returns a backend-generated opaque credential identifier.
func NewCredentialID() string { return randomID("cred") }

// ExportManualCredentials decrypts manual credentials for a backend-encrypted transfer package.
// Discovered credentials are module-managed and never exported.
func (s *Service) ExportManualCredentials(ctx context.Context, projectID string, types []CredentialType) ([]ManualCredentialExport, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(projectID) == "" {
		return nil, errors.New("project_id is required")
	}
	items, err := s.Repo.ListCredentials(ctx, projectID)
	if err != nil {
		return nil, err
	}
	typeMap := credentialTypeMap(types)
	out := make([]ManualCredentialExport, 0)
	for _, item := range items {
		if item.Origin != OriginManual {
			continue
		}
		decl, ok := typeMap[item.TypeID]
		if !ok {
			return nil, fmt.Errorf("unknown credential type: %s", item.TypeID)
		}
		secretValues := map[string]string{}
		if len(item.Ciphertext) > 0 {
			plain, decryptErr := s.Cipher.Decrypt(item.Ciphertext)
			if decryptErr != nil {
				return nil, decryptErr
			}
			if len(strings.TrimSpace(string(plain))) > 0 {
				if err := json.Unmarshal(plain, &secretValues); err != nil {
					return nil, errors.New("stored credential payload is malformed")
				}
			}
		}
		public := map[string]string{}
		secret := map[string]string{}
		for _, field := range decl.Fields {
			if field.Secret {
				if value, exists := secretValues[field.Name]; exists {
					secret[field.Name] = value
				}
			} else if value, exists := item.PublicFields[field.Name]; exists {
				public[field.Name] = value
			}
		}
		ranges := append([]string{}, item.RangeIDs...)
		sort.Strings(ranges)
		out = append(out, ManualCredentialExport{TypeID: item.TypeID, PublicFields: public, SecretFields: secret, RangeIDs: ranges})
	}
	sort.SliceStable(out, func(i, j int) bool {
		return fmt.Sprint(out[i].TypeID, out[i].PublicFields, out[i].RangeIDs) < fmt.Sprint(out[j].TypeID, out[j].PublicFields, out[j].RangeIDs)
	})
	return out, nil
}

// BuildImportedCredential validates imported material against backend declarations and encrypts it
// with the local cipher without writing to storage. The caller commits atomically.
func (s *Service) BuildImportedCredential(ctx context.Context, projectID, credentialID, typeID string, publicFields, secretFields map[string]string, rangeIDs []string, types []CredentialType, source SourceRef) (Credential, error) {
	if err := s.requireReady(); err != nil {
		return Credential{}, err
	}
	if strings.TrimSpace(projectID) == "" || strings.TrimSpace(credentialID) == "" {
		return Credential{}, errors.New("project_id and credential_id are required")
	}
	typeID = strings.TrimSpace(typeID)
	decl, ok := credentialTypeMap(types)[typeID]
	if !ok {
		return Credential{}, fmt.Errorf("unknown credential type: %s", typeID)
	}
	allowed := map[string]FieldDecl{}
	for _, field := range decl.Fields {
		allowed[field.Name] = field
	}
	for key := range publicFields {
		field, exists := allowed[key]
		if !exists || field.Secret {
			return Credential{}, fmt.Errorf("unknown field %q for credential type %s", key, typeID)
		}
	}
	for key := range secretFields {
		field, exists := allowed[key]
		if !exists || !field.Secret {
			return Credential{}, fmt.Errorf("unknown field %q for credential type %s", key, typeID)
		}
	}
	publicValues := map[string]string{}
	secretValues := map[string]string{}
	for _, field := range decl.Fields {
		if field.Secret {
			value := secretFields[field.Name]
			if field.Required && strings.TrimSpace(value) == "" {
				return Credential{}, fmt.Errorf("credential field %s is required", field.Name)
			}
			secretValues[field.Name] = value
		} else {
			value := strings.TrimSpace(publicFields[field.Name])
			if field.Required && value == "" {
				return Credential{}, fmt.Errorf("credential field %s is required", field.Name)
			}
			publicValues[field.Name] = value
		}
	}
	payload, err := json.Marshal(secretValues)
	if err != nil {
		return Credential{}, err
	}
	ciphertext, err := s.Cipher.Encrypt(payload)
	if err != nil {
		return Credential{}, err
	}
	ranges := make([]string, 0, len(rangeIDs))
	seen := map[string]bool{}
	for _, id := range rangeIDs {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		ranges = append(ranges, id)
	}
	sort.Strings(ranges)
	now := s.now()
	return Credential{
		ID: credentialID, ProjectID: projectID, Name: typeID + "-" + credentialID, TypeID: typeID,
		PublicFields: publicValues, Ciphertext: ciphertext, RangeIDs: ranges, Source: source,
		Origin: OriginManual, Reusable: true, Validated: true, MaterialRevision: 1,
		CreatedAt: now, UpdatedAt: now, PermissionLevel: PermissionLevelUnknown,
		Applicability: []string{}, ReadonlyStatus: ReadonlyStatusUnverified, Limitations: []string{},
	}, nil
}
