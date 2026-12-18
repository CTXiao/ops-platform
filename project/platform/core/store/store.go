package store

import (
	"context"
	"sync"

	"ops-platform/platform/core/runtime"
)

// Store is the persistence boundary. SQLiteStore is the production adapter
// (schema in core/store/schema/001_init.sql); MemoryStore is for tests/fallback.
type Store interface {
	SaveTask(ctx context.Context, value *runtime.Task) error
	GetTask(ctx context.Context, id string) (*runtime.Task, error)
	Close() error
}

type MemoryStore struct {
	mu     sync.RWMutex
	tasks  map[string]*runtime.Task
	audits []AuditEntry
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{tasks: make(map[string]*runtime.Task)}
}

func (m *MemoryStore) SaveTask(_ context.Context, value *runtime.Task) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tasks[value.ID] = value
	return nil
}

func (m *MemoryStore) GetTask(_ context.Context, id string) (*runtime.Task, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.tasks[id], nil
}

func (m *MemoryStore) Close() error { return nil }
