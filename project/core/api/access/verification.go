package access

import (
	"context"
	"errors"
	"strings"
	"time"
)

// VerificationObservation is the public, secret-free result reported by a trusted server-side execution boundary.
// It never carries raw errors, auth headers, passwords, tokens or ciphertext. Arbitrary caller input is rejected by enum/code validation.
type VerificationObservation struct {
	ProjectID         string    `json:"project_id"`
	CredentialID      string    `json:"credential_id"`
	Source            SourceRef `json:"source"`
	ExecutionID       string    `json:"execution_id"`
	ActionID          string    `json:"action_id"`
	ObservedAt        time.Time `json:"observed_at"`
	MaterialRevision  int       `json:"material_revision"`
	Success           bool      `json:"success"`
	Limitations       []string  `json:"limitations"`
	FailureCategory   string    `json:"failure_category"`
	AuthProtocol      string    `json:"auth_protocol"`
	TransportProtocol string    `json:"transport_protocol"`
	PermissionLevel   string    `json:"permission_level"`
	Applicability     []string  `json:"applicability"`
}

// VerificationAuthorizer is the fail-closed trust boundary for verification observations.
// Production wiring uses the API package's runtime-engine + registry authorizer; a nil authorizer rejects every write.
type VerificationAuthorizer interface {
	AuthorizeVerification(ctx context.Context, observation VerificationObservation) error
}

// VerificationUpdate is the narrow write model for verification metadata only.
// ExpectedMaterialRevision guards against a concurrent material reset; no ciphertext, name, range or revision is ever modified by this write.
type VerificationUpdate struct {
	AuthProtocol             string
	TransportProtocol        string
	PermissionLevel          string
	Applicability            []string
	ReadonlyStatus           string
	LastVerifiedAt           *time.Time
	FailureCategory          string
	VerificationSource       SourceRef
	Limitations              []string
	ExpectedMaterialRevision int
}

// VerificationRepository is an optional persistence extension for trusted verification results.
// Repository implementations that do not support verification remain source-compatible and fail closed when RecordVerification is called.
type VerificationRepository interface {
	UpdateCredentialVerification(ctx context.Context, projectID, credentialID string, update VerificationUpdate) error
}

// RecordVerification persists a trusted, secret-free read-only verification observation for one project-scoped credential.
// It has no public HTTP write route; callers must be server-side execution boundaries.
func (s *Service) RecordVerification(ctx context.Context, observation VerificationObservation) (CredentialView, error) {
	if err := s.requireReady(); err != nil {
		return CredentialView{}, err
	}
	if s.VerificationAuthorizer == nil {
		return CredentialView{}, errors.New("credential verification authorizer is not configured")
	}
	projectID := strings.TrimSpace(observation.ProjectID)
	credentialID := strings.TrimSpace(observation.CredentialID)
	executionID := strings.TrimSpace(observation.ExecutionID)
	actionID := strings.TrimSpace(observation.ActionID)
	if projectID == "" || credentialID == "" {
		return CredentialView{}, errors.New("project_id and credential_id are required")
	}
	if executionID == "" || actionID == "" {
		return CredentialView{}, errors.New("execution_id and action_id are required")
	}
	if observation.ObservedAt.IsZero() {
		return CredentialView{}, errors.New("observed_at is required")
	}
	now := s.now()
	observedAt := observation.ObservedAt.UTC()
	if observedAt.After(now) {
		return CredentialView{}, errors.New("observed_at must not be in the future")
	}
	if observation.MaterialRevision <= 0 {
		return CredentialView{}, errors.New("material_revision is required")
	}
	source, ok := trustedVerificationSource(observation.Source)
	if !ok {
		return CredentialView{}, errors.New("verification requires a trusted module and capability source")
	}
	failureCategory := strings.TrimSpace(observation.FailureCategory)
	if observation.Success {
		if failureCategory != "" {
			return CredentialView{}, errors.New("successful verification must not carry failure_category")
		}
	} else {
		if failureCategory == "" || !IsValidFailureCategory(failureCategory) {
			return CredentialView{}, errors.New("invalid failure_category")
		}
	}
	authProtocol, ok := normalizeOptionalAuthProtocol(observation.AuthProtocol)
	if !ok {
		return CredentialView{}, errors.New("invalid auth_protocol")
	}
	transportProtocol, ok := normalizeOptionalTransportProtocol(observation.TransportProtocol)
	if !ok {
		return CredentialView{}, errors.New("invalid transport_protocol")
	}
	permissionLevel, ok := normalizePermissionForWrite(observation.PermissionLevel)
	if !ok {
		return CredentialView{}, errors.New("invalid permission_level")
	}
	applicability, ok := normalizeApplicability(observation.Applicability)
	if !ok {
		return CredentialView{}, errors.New("invalid applicability")
	}
	limitations, ok := normalizeLimitations(observation.Limitations)
	if !ok {
		return CredentialView{}, errors.New("invalid limitations")
	}
	normalized := observation
	normalized.ProjectID, normalized.CredentialID = projectID, credentialID
	normalized.ExecutionID, normalized.ActionID = executionID, actionID
	normalized.ObservedAt = observedAt
	normalized.Source = source
	normalized.FailureCategory = failureCategory
	normalized.AuthProtocol, normalized.TransportProtocol = authProtocol, transportProtocol
	normalized.PermissionLevel = permissionLevel
	normalized.Applicability, normalized.Limitations = applicability, limitations
	if err := s.VerificationAuthorizer.AuthorizeVerification(ctx, normalized); err != nil {
		return CredentialView{}, err
	}
	item, err := s.Repo.GetCredential(ctx, projectID, credentialID)
	if err != nil {
		return CredentialView{}, err
	}
	if item == nil || item.ProjectID != projectID || item.ID != credentialID {
		return CredentialView{}, ErrNotFound
	}
	currentRevision := item.MaterialRevision
	if currentRevision < 1 {
		currentRevision = 1
	}
	// The observation must match the material generation captured when the execution resolved the credential.
	// A stale result from before a password/material reset is rejected and leaves the reset state untouched.
	if observation.MaterialRevision != currentRevision {
		return CredentialView{}, ErrConflict
	}
	updater, ok := s.Repo.(VerificationRepository)
	if !ok {
		return CredentialView{}, errors.New("credential verification persistence is not supported by this repository")
	}
	update := VerificationUpdate{
		AuthProtocol: authProtocol, TransportProtocol: transportProtocol, PermissionLevel: permissionLevel,
		Applicability: applicability, ReadonlyStatus: readonlyStatusForVerification(observation.Success, limitations),
		LastVerifiedAt: &observedAt, FailureCategory: failureCategory, VerificationSource: source,
		Limitations: limitations, ExpectedMaterialRevision: currentRevision,
	}
	if err := updater.UpdateCredentialVerification(ctx, projectID, credentialID, update); err != nil {
		return CredentialView{}, err
	}
	updated := *item
	applyVerificationToCredential(&updated, update)
	return viewOf(updated, CredentialType{}, now), nil
}

func applyVerificationToCredential(item *Credential, update VerificationUpdate) {
	item.AuthProtocol = update.AuthProtocol
	item.TransportProtocol = update.TransportProtocol
	item.PermissionLevel = update.PermissionLevel
	item.Applicability = cloneStrings(update.Applicability)
	item.ReadonlyStatus = update.ReadonlyStatus
	item.LastVerifiedAt = cloneTime(update.LastVerifiedAt)
	item.FailureCategory = update.FailureCategory
	item.VerificationSource = cloneSourceRef(update.VerificationSource)
	item.Limitations = cloneStrings(update.Limitations)
	item.AutoRetryAllowed = AutoRetryAllowedFor(update.FailureCategory)
}

func trustedVerificationSource(raw SourceRef) (SourceRef, bool) {
	source := cloneSourceRef(raw)
	source.ID = strings.TrimSpace(source.ID)
	source.Title = strings.TrimSpace(source.Title)
	source.ModuleID = strings.TrimSpace(source.ModuleID)
	source.CapabilityID = strings.TrimSpace(source.CapabilityID)
	source.FunctionID = strings.TrimSpace(source.FunctionID)
	source.Version = strings.TrimSpace(source.Version)
	if source.ModuleID == "" || source.CapabilityID == "" || len(source.ModulePath) == 0 {
		return SourceRef{}, false
	}
	path := make([]string, len(source.ModulePath))
	for index, part := range source.ModulePath {
		part = strings.TrimSpace(part)
		if part == "" {
			return SourceRef{}, false
		}
		path[index] = part
	}
	source.ModulePath = path
	if source.ID == "" {
		source.ID = source.ModuleID + ":" + source.CapabilityID
	}
	return source, true
}
