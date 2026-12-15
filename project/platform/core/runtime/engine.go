package runtime

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Engine is the in-process task registry and event fan-out.
// The SQLite adapter will persist the same model; it must not change the API.
type Engine struct {
	mu    sync.RWMutex
	tasks map[string]*Task
	subs  map[string]map[chan Event]struct{}
	repo  Repository
}

func NewEngine(repo ...Repository) *Engine {
	engine := &Engine{
		tasks: make(map[string]*Task),
		subs:  make(map[string]map[chan Event]struct{}),
	}
	if len(repo) > 0 {
		engine.repo = repo[0]
	}
	return engine
}

func (e *Engine) Create(ctx context.Context, taskType, title string) (*Task, error) {
	now := time.Now().UTC()
	task := &Task{
		ID:        fmt.Sprintf("task-%d", now.UnixNano()),
		Type:      taskType,
		Title:     title,
		Status:    StatusPending,
		CreatedAt: now,
		Nodes: []*Node{
			{
				ID:     "default",
				Title:  "任务执行",
				Status: StatusPending,
				Steps: []*Step{
					{ID: "prepare", Title: "准备", Status: StatusPending},
				},
			},
		},
	}
	if e.repo != nil {
		if err := e.repo.SaveTask(ctx, task); err != nil {
			return nil, fmt.Errorf("persist task: %w", err)
		}
	}
	e.mu.Lock()
	e.tasks[task.ID] = task
	e.mu.Unlock()
	e.Publish(Event{TaskID: task.ID, Status: StatusPending, Message: "task created", At: now})
	return task, nil
}

func (e *Engine) Get(ctx context.Context, id string) (*Task, bool) {
	e.mu.RLock()
	found, ok := e.tasks[id]
	e.mu.RUnlock()
	if ok {
		return found, true
	}
	if e.repo == nil {
		return nil, false
	}
	task, err := e.repo.GetTask(ctx, id)
	if err != nil {
		return nil, false
	}
	e.mu.Lock()
	e.tasks[id] = task
	e.mu.Unlock()
	return task, true
}

func (e *Engine) All() []*Task {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]*Task, 0, len(e.tasks))
	for _, task := range e.tasks {
		out = append(out, task)
	}
	return out
}

// Subscribe returns a read-only event channel and a cancel function.
func (e *Engine) Subscribe(taskID string) (<-chan Event, func(), error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, ok := e.tasks[taskID]; !ok {
		return nil, nil, fmt.Errorf("task %s not found", taskID)
	}
	ch := make(chan Event, 32)
	if e.subs[taskID] == nil {
		e.subs[taskID] = make(map[chan Event]struct{})
	}
	e.subs[taskID][ch] = struct{}{}
	cancel := func() {
		e.mu.Lock()
		delete(e.subs[taskID], ch)
		close(ch)
		e.mu.Unlock()
	}
	return ch, cancel, nil
}

// Publish is non-blocking: a slow SSE client loses events and must re-read the runtime.
func (e *Engine) Publish(event Event) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	for ch := range e.subs[event.TaskID] {
		select {
		case ch <- event:
		default:
		}
	}
}
