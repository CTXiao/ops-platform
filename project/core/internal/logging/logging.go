// Package logging defines the single log envelope and trace tree shared by
// access logs, execution logs and system logs.
package logging

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// Levels are the only accepted levels.
const (
	LevelDebug = "debug"
	LevelInfo  = "info"
	LevelWarn  = "warn"
	LevelError = "error"
)

// Kinds are the only accepted log kinds.
const (
	KindAccess    = "access"
	KindExecution = "execution"
	KindSystem    = "system"
	KindAudit     = "audit"
)

// Envelope is the single log record shape. Every kind uses the same fields;
// unused fields stay empty instead of introducing a second model.
type Envelope struct {
	ID           string         `json:"id"`
	Time         time.Time      `json:"time"`
	Level        string         `json:"level"`
	Kind         string         `json:"kind"`
	TraceID      string         `json:"trace_id"`
	SpanID       string         `json:"span_id"`
	ParentSpanID string         `json:"parent_span_id,omitempty"`
	Module       string         `json:"module,omitempty"`
	Capability   string         `json:"capability,omitempty"`
	ExecutionID  string         `json:"execution_id,omitempty"`
	ObjectType   string         `json:"object_type,omitempty"`
	ObjectID     string         `json:"object_id,omitempty"`
	StageID      string         `json:"stage_id,omitempty"`
	TaskID       string         `json:"task_id,omitempty"`
	ActionID     string         `json:"action_id,omitempty"`
	Actor        string         `json:"actor,omitempty"`
	RemoteIP     string         `json:"remote_ip,omitempty"`
	UserAgent    string         `json:"user_agent,omitempty"`
	Message      string         `json:"message,omitempty"`
	Attrs        map[string]any `json:"attrs,omitempty"`
	DurationMS   int64          `json:"duration_ms,omitempty"`
	ErrorCode    string         `json:"error_code,omitempty"`
	ErrorMessage string         `json:"error_message,omitempty"`
}

// Sink persists entries; the SQLite store implements it.
type Sink interface {
	SaveLog(ctx context.Context, entry Envelope) error
}

// Node is one envelope plus its children, used to return a trace as a tree.
type Node struct {
	Entry    Envelope `json:"entry"`
	Children []*Node  `json:"children,omitempty"`
}

var seq atomic.Uint64

// NewTraceID returns a sortable trace id.
func NewTraceID() string {
	return fmt.Sprintf("trace-%d-%d", time.Now().UTC().UnixNano(), seq.Add(1))
}

// NewSpanID returns a unique span id.
func NewSpanID() string {
	return fmt.Sprintf("span-%d-%d", time.Now().UTC().UnixNano(), seq.Add(1))
}

// Logger writes JSON lines to a writer and persists to a sink when configured.
type Logger struct {
	mu   sync.Mutex
	out  io.Writer
	sink Sink
}

func New(out io.Writer, sink Sink) *Logger {
	return &Logger{out: out, sink: sink}
}

// Log fills id/time defaults, writes one JSON line and stores the entry.
func (l *Logger) Log(ctx context.Context, entry Envelope) {
	if entry.Time.IsZero() {
		entry.Time = time.Now().UTC()
	}
	if entry.ID == "" {
		entry.ID = NewSpanID()
	}
	if entry.Level == "" {
		entry.Level = LevelInfo
	}
	if entry.Kind == "" {
		entry.Kind = KindSystem
	}
	if entry.TraceID == "" {
		entry.TraceID = NewTraceID()
	}
	if entry.SpanID == "" {
		entry.SpanID = NewSpanID()
	}
	if l == nil {
		return
	}
	if l.sink != nil {
		_ = l.sink.SaveLog(ctx, entry)
	}
	if l.out == nil {
		return
	}
	raw, err := json.Marshal(entry)
	if err != nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	_, _ = l.out.Write(append(raw, '\n'))
}

// BuildTree turns a flat trace into a tree; orphans attach to the root list.
func BuildTree(entries []Envelope) []*Node {
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].Time.Before(entries[j].Time) })
	nodes := make(map[string]*Node, len(entries))
	for index := range entries {
		nodes[entries[index].SpanID] = &Node{Entry: entries[index]}
	}
	var roots []*Node
	for index := range entries {
		entry := entries[index]
		node := nodes[entry.SpanID]
		parent, ok := nodes[entry.ParentSpanID]
		if entry.ParentSpanID == "" || !ok || parent == node {
			roots = append(roots, node)
			continue
		}
		parent.Children = append(parent.Children, node)
	}
	return roots
}
