package store

import (
	"context"
	"fmt"
	"sync"

	accessapi "ops-platform/platform/core/api/access"
	"ops-platform/platform/core/api/landing"
	"ops-platform/platform/core/api/storage"
	"ops-platform/platform/core/internal/logging"
	"ops-platform/platform/core/internal/runtime"
)

// Store is the persistence boundary. SQLiteStore is the production adapter
// (schema in core/internal/store/schema/001_init.sql); MemoryStore is for tests/fallback.
type Store interface {
	SaveExecution(ctx context.Context, value *runtime.Execution) error
	GetExecution(ctx context.Context, id string) (*runtime.Execution, error)
	SaveEvent(ctx context.Context, event runtime.Event) error
	SaveArtifact(ctx context.Context, artifact Artifact) error
	Close() error
}

type MemoryStore struct {
	mu              sync.RWMutex
	executions      map[string]*runtime.Execution
	events          []runtime.Event
	artifacts       []Artifact
	audits          []AuditEntry
	logs            []logging.Envelope
	objectTypes     map[string]storage.ObjectType
	assets          map[string]storage.Asset
	associations    map[string]storage.Association
	evidence        []landing.Evidence
	candidates      map[string]landing.Candidate
	credentials     map[string]accessapi.Credential
	ranges          map[string]accessapi.Range
	onboardingPlans map[string]storedPlan
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		executions:      make(map[string]*runtime.Execution),
		objectTypes:     make(map[string]storage.ObjectType),
		assets:          make(map[string]storage.Asset),
		associations:    make(map[string]storage.Association),
		candidates:      make(map[string]landing.Candidate),
		credentials:     make(map[string]accessapi.Credential),
		ranges:          make(map[string]accessapi.Range),
		onboardingPlans: make(map[string]storedPlan),
	}
}

func (m *MemoryStore) SaveExecution(_ context.Context, value *runtime.Execution) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.executions[value.ID] = value
	return nil
}

func (m *MemoryStore) GetExecution(_ context.Context, id string) (*runtime.Execution, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if execution, ok := m.executions[id]; ok {
		return execution, nil
	}
	return nil, fmt.Errorf("execution %s not found", id)
}

func (m *MemoryStore) SaveEvent(_ context.Context, event runtime.Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, event)
	return nil
}

// Events returns a copy of recorded events, oldest first.
func (m *MemoryStore) Events() []runtime.Event {
	m.mu.RLock()
	defer m.mu.RUnlock()
	events := make([]runtime.Event, len(m.events))
	copy(events, m.events)
	return events
}

func (m *MemoryStore) Close() error { return nil }
