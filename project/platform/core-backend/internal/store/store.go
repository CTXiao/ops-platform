package store

import (
	"context"
	"sync"

	"ops-platform/platform/core-backend/internal/task"
)

// Store is the persistence boundary. The first production adapter will be SQLite;
// the schema is in platform/db/schema/001_init.sql. MemoryStore keeps the skeleton
// runnable without a third-party driver.
type Store interface {
	SaveTask(ctx context.Context, value *task.Task) error
	GetTask(ctx context.Context, id string) (*task.Task, error)
	Close() error
}

type MemoryStore struct {
	mu    sync.RWMutex
	tasks map[string]*task.Task
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{tasks: make(map[string]*task.Task)}
}

func (m *MemoryStore) SaveTask(_ context.Context, value *task.Task) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tasks[value.ID] = value
	return nil
}

func (m *MemoryStore) GetTask(_ context.Context, id string) (*task.Task, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.tasks[id], nil
}

func (m *MemoryStore) Close() error { return nil }
