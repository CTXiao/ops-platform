package access

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Service owns encryption, validation and project-scoped access configuration rules.
type Service struct {
	Repo                   Repository
	Cipher                 Cipher
	Now                    func() time.Time
	VerificationAuthorizer VerificationAuthorizer
}

func NewService(repo Repository, cipher Cipher) *Service {
	return &Service{Repo: repo, Cipher: cipher, Now: time.Now}
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func randomID(prefix string) string {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return prefix + "-" + fmt.Sprint(time.Now().UnixNano())
	}
	return prefix + "-" + hex.EncodeToString(buf)
}

func (s *Service) requireReady() error {
	if s == nil || s.Repo == nil {
		return errors.New("access storage is not configured")
	}
	if s.Cipher == nil {
		return errors.New("access cipher is not configured")
	}
	return nil
}

// ListRanges returns normalized project ranges in backend category order.
func (s *Service) ListRanges(ctx context.Context, projectID string) ([]Range, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	items, err := s.Repo.ListRanges(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []Range{}
	}
	SortRanges(items)
	return items, nil
}

// ReplaceRanges validates all pasted tokens and atomically replaces the project set.
func (s *Service) ReplaceRanges(ctx context.Context, projectID string, inputs []RangeInput, source SourceRef) ([]Range, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(projectID) == "" {
		return nil, errors.New("project_id is required")
	}
	seenCategory := map[string]bool{}
	normalized := make([]Range, 0)
	for _, item := range inputs {
		if !IsValidCategory(item.Category) {
			return nil, fmt.Errorf("unknown range category: %s", item.Category)
		}
		if seenCategory[item.Category] {
			return nil, fmt.Errorf("duplicate range category: %s", item.Category)
		}
		seenCategory[item.Category] = true
		parsed, tokenErrors := ParseRangeText(item.Category, item.Input)
		if len(tokenErrors) > 0 {
			return nil, &ParseError{Category: item.Category, Errors: tokenErrors}
		}
		for i := range parsed {
			parsed[i].ID = RangeID(projectID, parsed[i].Category, parsed[i].CIDR)
			parsed[i].ProjectID = projectID
			parsed[i].Source = source
			parsed[i].CreatedAt = s.now()
			parsed[i].UpdatedAt = parsed[i].CreatedAt
		}
		normalized = append(normalized, parsed...)
	}
	nextIDs := map[string]bool{}
	for _, item := range normalized {
		nextIDs[item.ID] = true
	}
	credentials, err := s.Repo.ListCredentials(ctx, projectID)
	if err != nil {
		return nil, err
	}
	for _, credential := range credentials {
		for _, rangeID := range credential.RangeIDs {
			if !nextIDs[rangeID] {
				return nil, fmt.Errorf("range %s is bound to credential %s; unbind it before removing", rangeID, credential.Name)
			}
		}
	}
	if err := s.Repo.ReplaceRanges(ctx, projectID, normalized); err != nil {
		return nil, err
	}
	SortRanges(normalized)
	return normalized, nil
}

// ListCredentials returns safe metadata views, omitting expired non-reusable discovered leases.
func (s *Service) ListCredentials(ctx context.Context, projectID string, types []CredentialType) ([]CredentialView, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	items, err := s.Repo.ListCredentials(ctx, projectID)
	if err != nil {
		return nil, err
	}
	typeMap := credentialTypeMap(types)
	now := s.now()
	out := make([]CredentialView, 0, len(items))
	for _, item := range items {
		if item.ExpiresAt != nil && !item.ExpiresAt.After(now) && item.Origin == OriginDiscovered && !item.Reusable {
			continue
		}
		out = append(out, viewOf(item, typeMap[item.TypeID], now))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func credentialTypeMap(types []CredentialType) map[string]CredentialType {
	out := make(map[string]CredentialType, len(types))
	for _, item := range types {
		out[item.ID] = item
	}
	return out
}

func viewOf(item Credential, decl CredentialType, now time.Time) CredentialView {
	public := make(map[string]string, len(item.PublicFields))
	for key, value := range item.PublicFields {
		public[key] = value
	}
	secretFields := make([]string, 0)
	for _, field := range decl.Fields {
		if field.Secret {
			secretFields = append(secretFields, field.Name)
		}
	}
	sort.Strings(secretFields)
	ranges := append([]string{}, item.RangeIDs...)
	sort.Strings(ranges)
	failureCategory := normalizeFailureForView(item.FailureCategory)
	readonlyStatus := EffectiveReadonlyStatus(item.ReadonlyStatus, item.ExpiresAt, now)
	expiryStatus := ExpiryStatusAt(item.ExpiresAt, now)
	return CredentialView{
		ID: item.ID, ProjectID: item.ProjectID, Name: item.Name, TypeID: item.TypeID,
		PublicFields: public, SecretFields: secretFields, HasSecret: len(item.Ciphertext) > 0,
		RangeIDs: ranges, Source: item.Source, Origin: item.Origin, Reusable: item.Reusable, Validated: item.Validated,
		MaterialRevision: item.MaterialRevision, ExpiresAt: item.ExpiresAt, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
		AuthProtocol:       normalizeProtocolForView(item.AuthProtocol, false),
		TransportProtocol:  normalizeProtocolForView(item.TransportProtocol, true),
		PermissionLevel:    normalizePermissionForView(item.PermissionLevel),
		Applicability:      safePublicCodes(item.Applicability, false),
		ReadonlyStatus:     readonlyStatus,
		LastVerifiedAt:     cloneTime(item.LastVerifiedAt),
		FailureCategory:    failureCategory,
		VerificationSource: cloneSourceRef(item.VerificationSource),
		Limitations:        safePublicCodes(item.Limitations, true),
		ExpiryStatus:       expiryStatus,
		AutoRetryAllowed:   AutoRetryAllowedFor(failureCategory),
		Remediation:        RemediationFor(failureCategory),
	}
}

// UpsertCredential creates or updates a manually supplied target credential.
func (s *Service) UpsertCredential(ctx context.Context, projectID, credentialID string, input CredentialInput, types []CredentialType, source SourceRef) (CredentialView, error) {
	if err := s.requireReady(); err != nil {
		return CredentialView{}, err
	}
	if strings.TrimSpace(projectID) == "" {
		return CredentialView{}, errors.New("project_id is required")
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return CredentialView{}, errors.New("credential name is required")
	}
	typeID := strings.TrimSpace(input.TypeID)
	decl, ok := credentialTypeMap(types)[typeID]
	if !ok {
		return CredentialView{}, fmt.Errorf("unknown credential type: %s", typeID)
	}
	now := s.now()
	var existing *Credential
	if strings.TrimSpace(credentialID) != "" {
		found, err := s.Repo.GetCredential(ctx, projectID, credentialID)
		if err != nil {
			return CredentialView{}, err
		}
		if found.Origin == OriginDiscovered {
			return CredentialView{}, errors.New("discovered credentials are managed by their discovering module and cannot be edited manually")
		}
		existing = found
	}
	secretValues := map[string]string{}
	publicValues := map[string]string{}
	if existing != nil && existing.TypeID == typeID {
		plain, err := s.Cipher.Decrypt(existing.Ciphertext)
		if err != nil {
			return CredentialView{}, err
		}
		if err := json.Unmarshal(plain, &secretValues); err != nil {
			return CredentialView{}, errors.New("stored credential payload is malformed")
		}
		for key, value := range existing.PublicFields {
			publicValues[key] = value
		}
	}
	originalSecrets := copyStringMap(secretValues)
	originalPublic := copyStringMap(publicValues)
	allowed := map[string]FieldDecl{}
	for _, field := range decl.Fields {
		allowed[field.Name] = field
	}
	for key := range input.Fields {
		if _, ok := allowed[key]; !ok {
			return CredentialView{}, fmt.Errorf("unknown field %q for credential type %s", key, typeID)
		}
	}
	for _, field := range decl.Fields {
		if value, supplied := input.Fields[field.Name]; supplied {
			if field.Secret {
				secretValues[field.Name] = value
			} else {
				publicValues[field.Name] = strings.TrimSpace(value)
			}
		}
		present := false
		if field.Secret {
			_, present = secretValues[field.Name]
		} else {
			_, present = publicValues[field.Name]
		}
		if field.Required && (!present || strings.TrimSpace(func() string {
			if field.Secret {
				return secretValues[field.Name]
			}
			return publicValues[field.Name]
		}()) == "") {
			return CredentialView{}, fmt.Errorf("credential field %s is required", field.Name)
		}
	}
	id := strings.TrimSpace(credentialID)
	rangeIDs, err := s.validateRangeIDs(ctx, projectID, input.RangeIDs)
	if err != nil {
		return CredentialView{}, err
	}
	if err := s.validateDedicatedBinding(ctx, projectID, id, typeID, rangeIDs); err != nil {
		return CredentialView{}, err
	}
	payload, err := json.Marshal(secretValues)
	if err != nil {
		return CredentialView{}, err
	}
	ciphertext, err := s.Cipher.Encrypt(payload)
	if err != nil {
		return CredentialView{}, err
	}
	if id == "" {
		id = randomID("cred")
	}
	createdAt := now
	origin := OriginManual
	credentialSource := source
	reusable, validated := true, true
	var expiresAt *time.Time
	if existing != nil {
		createdAt = existing.CreatedAt
		origin = existing.Origin
		credentialSource = existing.Source
		reusable, validated, expiresAt = existing.Reusable, existing.Validated, existing.ExpiresAt
	}
	materialRevision := 1
	if existing != nil {
		materialRevision = existing.MaterialRevision
		if materialRevision < 1 {
			materialRevision = 1
		}
		if existing.TypeID != typeID || !equalStringMap(secretValues, originalSecrets) || !equalStringMap(publicValues, originalPublic) {
			materialRevision++
		}
	}
	// Manual updates always reset verification to unverified; legacy Validated stays compatible but never implies read-only usability.
	value := Credential{ID: id, ProjectID: projectID, Name: name, TypeID: typeID, PublicFields: publicValues, Ciphertext: ciphertext, RangeIDs: rangeIDs, Source: credentialSource, Origin: origin, Reusable: reusable, Validated: validated, MaterialRevision: materialRevision, ExpiresAt: expiresAt, CreatedAt: createdAt, UpdatedAt: now, PermissionLevel: PermissionLevelUnknown, Applicability: []string{}, ReadonlyStatus: ReadonlyStatusUnverified, Limitations: []string{}}
	if err := s.Repo.UpsertCredential(ctx, value); err != nil {
		return CredentialView{}, err
	}
	return viewOf(value, decl, now), nil
}

func (s *Service) validateRangeIDs(ctx context.Context, projectID string, values []string) ([]string, error) {
	ranges, err := s.Repo.ListRanges(ctx, projectID)
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, item := range ranges {
		known[item.ID] = true
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, id := range values {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		if !known[id] {
			return nil, fmt.Errorf("range %s does not belong to project %s", id, projectID)
		}
		seen[id] = true
		out = append(out, id)
	}
	sort.Strings(out)
	return out, nil
}

// DeleteCredential removes a credential only from its owning project.
func (s *Service) DeleteCredential(ctx context.Context, projectID, id string) error {
	if err := s.requireReady(); err != nil {
		return err
	}
	if strings.TrimSpace(projectID) == "" || strings.TrimSpace(id) == "" {
		return errors.New("project_id and credential id are required")
	}
	return s.Repo.DeleteCredential(ctx, projectID, id)
}

// ResolvedCredential is the execution-boundary material together with the exact revision it came from.
type ResolvedCredential struct {
	ID               string
	TypeID           string
	MaterialRevision int
	Fields           map[string]string
}

// ResolveCredential decrypts one project-bound credential and returns the material revision from the same snapshot.
func (s *Service) ResolveCredential(ctx context.Context, projectID, id string, types []CredentialType) (ResolvedCredential, error) {
	if err := s.requireReady(); err != nil {
		return ResolvedCredential{}, err
	}
	item, err := s.Repo.GetCredential(ctx, projectID, id)
	if err != nil {
		return ResolvedCredential{}, err
	}
	now := s.now()
	if item.ExpiresAt != nil && !item.ExpiresAt.After(now) {
		return ResolvedCredential{}, errors.New("credential lease has expired")
	}
	if item.Origin == OriginDiscovered && !item.Validated {
		return ResolvedCredential{}, errors.New("discovered credential is not validated")
	}
	if _, ok := credentialTypeMap(types)[item.TypeID]; !ok {
		return ResolvedCredential{}, fmt.Errorf("unknown credential type: %s", item.TypeID)
	}
	plain, err := s.Cipher.Decrypt(item.Ciphertext)
	if err != nil {
		return ResolvedCredential{}, err
	}
	out := map[string]string{}
	if err := json.Unmarshal(plain, &out); err != nil {
		return ResolvedCredential{}, errors.New("stored credential payload is malformed")
	}
	for key, value := range item.PublicFields {
		out[key] = value
	}
	revision := item.MaterialRevision
	if revision < 1 {
		revision = 1
	}
	return ResolvedCredential{ID: item.ID, TypeID: item.TypeID, MaterialRevision: revision, Fields: out}, nil
}

// DecryptFields is the trusted boundary used by execution and planners.
func (s *Service) DecryptFields(ctx context.Context, projectID, id string, types []CredentialType) (map[string]string, error) {
	resolved, err := s.ResolveCredential(ctx, projectID, id, types)
	if err != nil {
		return nil, err
	}
	return resolved.Fields, nil
}

// RecordDiscovered stores a credential discovered by a running capability.
// The caller supplies only the discovery payload; source/project come from the runtime.
func (s *Service) RecordDiscovered(ctx context.Context, projectID string, input DiscoveredInput, source SourceRef, types []CredentialType) (CredentialView, error) {
	if err := s.requireReady(); err != nil {
		return CredentialView{}, err
	}
	if strings.TrimSpace(projectID) == "" {
		return CredentialView{}, errors.New("project_id is required")
	}
	if source.ModuleID == "" || len(source.ModulePath) == 0 {
		return CredentialView{}, errors.New("discovered credential requires a module source")
	}
	if !input.Reusable && input.ExpiresAt == nil {
		return CredentialView{}, errors.New("non-reusable discovered credentials require expires_at")
	}
	if input.ExpiresAt != nil && !input.ExpiresAt.After(s.now()) {
		return CredentialView{}, errors.New("discovered credential is already expired")
	}
	typeID := strings.TrimSpace(input.TypeID)
	decl, ok := credentialTypeMap(types)[typeID]
	if !ok {
		return CredentialView{}, fmt.Errorf("unknown credential type: %s", typeID)
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return CredentialView{}, errors.New("credential name is required")
	}
	allowed := map[string]FieldDecl{}
	for _, field := range decl.Fields {
		allowed[field.Name] = field
	}
	publicValues := map[string]string{}
	secretValues := map[string]string{}
	for key, value := range input.Fields {
		field, ok := allowed[key]
		if !ok {
			return CredentialView{}, fmt.Errorf("unknown field %q for credential type %s", key, typeID)
		}
		if field.Secret {
			secretValues[key] = value
		} else {
			publicValues[key] = value
		}
	}
	for _, field := range decl.Fields {
		var value string
		if field.Secret {
			value = secretValues[field.Name]
		} else {
			value = publicValues[field.Name]
		}
		if field.Required && strings.TrimSpace(value) == "" {
			return CredentialView{}, fmt.Errorf("credential field %s is required", field.Name)
		}
	}
	rangeIDs, err := s.validateRangeIDs(ctx, projectID, input.RangeIDs)
	if err != nil {
		return CredentialView{}, err
	}
	if err := s.validateDedicatedBinding(ctx, projectID, "", typeID, rangeIDs); err != nil {
		return CredentialView{}, err
	}
	payload, err := json.Marshal(secretValues)
	if err != nil {
		return CredentialView{}, err
	}
	ciphertext, err := s.Cipher.Encrypt(payload)
	if err != nil {
		return CredentialView{}, err
	}
	now := s.now()
	// Discovered credentials share the same verification model and always start unverified.
	value := Credential{ID: randomID("cred"), ProjectID: projectID, Name: name, TypeID: typeID, PublicFields: publicValues, Ciphertext: ciphertext, RangeIDs: rangeIDs, Source: source, Origin: OriginDiscovered, Reusable: input.Reusable, Validated: input.Validated, MaterialRevision: 1, ExpiresAt: input.ExpiresAt, CreatedAt: now, UpdatedAt: now, PermissionLevel: PermissionLevelUnknown, Applicability: []string{}, ReadonlyStatus: ReadonlyStatusUnverified, Limitations: []string{}}
	if err := s.Repo.UpsertCredential(ctx, value); err != nil {
		return CredentialView{}, err
	}
	return viewOf(value, decl, now), nil
}

func (s *Service) validateDedicatedBinding(ctx context.Context, projectID, credentialID, typeID string, rangeIDs []string) error {
	if len(rangeIDs) == 0 {
		return nil
	}
	wanted := map[string]bool{}
	for _, id := range rangeIDs {
		wanted[id] = true
	}
	items, err := s.Repo.ListCredentials(ctx, projectID)
	if err != nil {
		return err
	}
	for _, other := range items {
		if other.ID == credentialID || other.TypeID != typeID || (other.ExpiresAt != nil && !other.ExpiresAt.After(s.now())) {
			continue
		}
		for _, rangeID := range other.RangeIDs {
			if wanted[rangeID] {
				return fmt.Errorf("range %s is already bound to credential %s for type %s; use a dedicated range or account binding", rangeID, other.Name, typeID)
			}
		}
	}
	return nil
}

func copyStringMap(input map[string]string) map[string]string {
	out := make(map[string]string, len(input))
	for key, value := range input {
		out[key] = value
	}
	return out
}

func equalStringMap(left, right map[string]string) bool {
	if len(left) != len(right) {
		return false
	}
	for key, value := range left {
		if right[key] != value {
			return false
		}
	}
	return true
}

// SaveOnboardingPlan persists an opaque plan snapshot for a root run.
func (s *Service) SaveOnboardingPlan(ctx context.Context, runID, projectID string, payload []byte) error {
	if err := s.requireReady(); err != nil {
		return err
	}
	return s.Repo.SaveOnboardingPlan(ctx, runID, projectID, payload)
}

// GetOnboardingPlan loads a plan snapshot for a root run in the owning project.
func (s *Service) GetOnboardingPlan(ctx context.Context, runID, projectID string) ([]byte, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	return s.Repo.GetOnboardingPlan(ctx, runID, projectID)
}
