// Package storage is the public object-model contract used by modules and
// workflows. Implementations live in core/internal/store.
package storage

import (
	"context"
	"errors"
	"time"
)

// ErrNotFound is returned when a type, asset or association does not exist.
var ErrNotFound = errors.New("storage: not found")

// ObjectType is a registered kind of managed object.
type ObjectType struct {
	Name        string    `json:"name"`
	DisplayName string    `json:"display_name"`
	ModuleID    string    `json:"module_id"`
	Source      string    `json:"source"`
	CreatedAt   time.Time `json:"created_at"`
}

// Asset is one concrete managed object instance.
type Asset struct {
	ID              string            `json:"id"`
	ProjectID       string            `json:"project_id,omitempty"`
	ObjectType      string            `json:"object_type"`
	Name            string            `json:"name"`
	IdentityKey     string            `json:"identity_key"`
	IP              string            `json:"ip"`
	ClusterID       string            `json:"cluster_id"`
	Namespace       string            `json:"namespace"`
	PodName         string            `json:"pod_name"`
	ServiceName     string            `json:"service_name"`
	OrderID         string            `json:"order_id"`
	Vendor          string            `json:"vendor"`
	OS              string            `json:"os"`
	Version         string            `json:"version"`
	Labels          map[string]string `json:"labels"`
	LastExecutionID string            `json:"last_execution_id"`
	LastSeenAt      time.Time         `json:"last_seen_at"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

// Association is the single relation model between two assets. Every
// association must carry execution_id or audit_id as its audit anchor.
type Association struct {
	ID          string         `json:"id"`
	SourceID    string         `json:"source_id"`
	TargetID    string         `json:"target_id"`
	Kind        string         `json:"kind"`
	Evidence    map[string]any `json:"evidence"`
	ExecutionID string         `json:"execution_id"`
	ActionID    string         `json:"action_id"`
	AuditID     string         `json:"audit_id"`
	CreatedAt   time.Time      `json:"created_at"`
}

// Store is the object-model persistence boundary. UpsertAsset is idempotent by
// (object_type, identity_key) when IdentityKey is set; the store keeps the
// existing id and only refreshes the record.
type Store interface {
	UpsertObjectType(ctx context.Context, value ObjectType) error
	GetObjectType(ctx context.Context, name string) (*ObjectType, error)
	ListObjectTypes(ctx context.Context) ([]ObjectType, error)
	DeleteObjectType(ctx context.Context, name string) error
	UpsertAsset(ctx context.Context, value Asset) error
	GetAsset(ctx context.Context, id string) (*Asset, error)
	ListAssets(ctx context.Context, objectType string) ([]Asset, error)
	DeleteAsset(ctx context.Context, id string) error
	UpsertAssociation(ctx context.Context, value Association) error
	GetAssociation(ctx context.Context, id string) (*Association, error)
	ListAssociations(ctx context.Context, assetID string) ([]Association, error)
	DeleteAssociation(ctx context.Context, id string) error
}
