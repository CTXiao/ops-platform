package api

import (
	"context"
	"fmt"

	accessapi "ops-platform/platform/core/api/access"
	capapi "ops-platform/platform/core/api/capabilities"
	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
)

type accessSecretRecorder struct {
	service *accessapi.Service
	server  *Server
}

// NewAccessSecretRecorder bridges runtime-discovered credentials to the encrypted store.
func NewAccessSecretRecorder(service *accessapi.Service, tree *registry.Registry) runtime.SecretRecorder {
	return &accessSecretRecorder{service: service, server: &Server{Registry: tree}}
}

func (r *accessSecretRecorder) SecretFieldNames(typeID string) []string {
	return declaredSecretFields(r.server.credentialTypes(), typeID)
}

func declaredSecretFields(types []accessapi.CredentialType, typeID string) []string {
	for _, declaration := range types {
		if declaration.ID != typeID {
			continue
		}
		out := make([]string, 0)
		for _, field := range declaration.Fields {
			if field.Secret {
				out = append(out, field.Name)
			}
		}
		return out
	}
	return nil
}

func (r *accessSecretRecorder) RecordDiscoveredSecret(ctx context.Context, projectID, moduleID, capabilityID string, value capapi.DiscoveredCredential) (string, error) {
	if r == nil || r.service == nil {
		return "", fmt.Errorf("access secret recorder is not configured")
	}
	if r.server == nil || r.server.Registry == nil {
		return "", fmt.Errorf("registry is not configured")
	}
	if r.server.nodeByID(moduleID) == nil {
		return "", fmt.Errorf("source module is not in the registry: %s", moduleID)
	}
	source := r.server.sourceForModule(moduleID, capabilityID, "")
	view, err := r.service.RecordDiscovered(ctx, projectID, accessapi.DiscoveredInput{
		Name: value.Name, TypeID: value.TypeID, Fields: value.Fields, RangeIDs: value.RangeIDs,
		Reusable: value.Reusable, Validated: value.Validated, ExpiresAt: value.ExpiresAt,
	}, source, r.server.credentialTypes())
	if err != nil {
		return "", err
	}
	return view.ID, nil
}

type accessCredentialResolver struct {
	service *accessapi.Service
	server  *Server
}

// NewAccessCredentialResolver returns the execution-only target credential reader.
func NewAccessCredentialResolver(service *accessapi.Service, tree *registry.Registry) runtime.CredentialResolver {
	return &accessCredentialResolver{service: service, server: &Server{Registry: tree}}
}

func (r *accessCredentialResolver) ResolveCredential(ctx context.Context, projectID, credentialID string) (capapi.CredentialMaterial, error) {
	if r == nil || r.service == nil {
		return capapi.CredentialMaterial{}, fmt.Errorf("access credential resolver is not configured")
	}
	item, err := r.service.Repo.GetCredential(ctx, projectID, credentialID)
	if err != nil {
		return capapi.CredentialMaterial{}, err
	}
	fields, err := r.service.DecryptFields(ctx, projectID, credentialID, r.server.credentialTypes())
	if err != nil {
		return capapi.CredentialMaterial{}, err
	}
	return capapi.CredentialMaterial{ID: item.ID, TypeID: item.TypeID, Fields: fields, SecretFields: declaredSecretFields(r.server.credentialTypes(), item.TypeID)}, nil
}
