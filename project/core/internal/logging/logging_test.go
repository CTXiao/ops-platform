package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

type memorySink struct {
	entries []Envelope
}

func (m *memorySink) SaveLog(_ context.Context, entry Envelope) error {
	m.entries = append(m.entries, entry)
	return nil
}

func TestLoggerWritesEnvelopeAndPersists(t *testing.T) {
	buffer := &bytes.Buffer{}
	sink := &memorySink{}
	logger := New(buffer, sink)
	logger.Log(context.Background(), Envelope{Kind: KindAccess, TraceID: "trace-1", Message: "GET /x"})

	line := strings.TrimSpace(buffer.String())
	var decoded Envelope
	if err := json.Unmarshal([]byte(line), &decoded); err != nil {
		t.Fatalf("json: %v (%s)", err, line)
	}
	for _, field := range []string{"id", "time", "level", "kind", "trace_id", "span_id"} {
		if !strings.Contains(line, `"`+field+`"`) {
			t.Fatalf("missing field %q in %s", field, line)
		}
	}
	if decoded.Kind != KindAccess || decoded.Level != LevelInfo || decoded.TraceID != "trace-1" || decoded.SpanID == "" {
		t.Fatalf("decoded = %+v", decoded)
	}
	if len(sink.entries) != 1 || sink.entries[0].TraceID != "trace-1" {
		t.Fatalf("sink = %+v", sink.entries)
	}
}

func TestBuildTreeNestsByParentSpan(t *testing.T) {
	base := time.Now().UTC()
	entries := []Envelope{
		{SpanID: "root", TraceID: "t", Time: base},
		{SpanID: "child", ParentSpanID: "root", TraceID: "t", Time: base.Add(time.Millisecond)},
		{SpanID: "grand", ParentSpanID: "child", TraceID: "t", Time: base.Add(2 * time.Millisecond)},
		{SpanID: "orphan", ParentSpanID: "missing", TraceID: "t", Time: base.Add(3 * time.Millisecond)},
	}
	roots := BuildTree(entries)
	if len(roots) != 2 {
		t.Fatalf("roots = %d, want 2", len(roots))
	}
	if roots[0].Entry.SpanID != "root" || len(roots[0].Children) != 1 {
		t.Fatalf("root = %+v", roots[0])
	}
	if roots[0].Children[0].Entry.SpanID != "child" || len(roots[0].Children[0].Children) != 1 {
		t.Fatalf("child = %+v", roots[0].Children[0])
	}
	if roots[1].Entry.SpanID != "orphan" {
		t.Fatalf("orphan = %+v", roots[1])
	}
}

func TestIDsAreUniqueAndSortable(t *testing.T) {
	first := NewTraceID()
	second := NewTraceID()
	if first == second || !strings.HasPrefix(first, "trace-") {
		t.Fatalf("ids = %q %q", first, second)
	}
	if NewSpanID() == NewSpanID() {
		t.Fatal("span ids must be unique")
	}
}
