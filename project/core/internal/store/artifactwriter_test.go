package store

import (
	"context"
	"os"
	"strings"
	"testing"

	capapi "ops-platform/platform/core/api/capabilities"
)

func TestArtifactWriterStoresFileAndRecord(t *testing.T) {
	memory := NewMemoryStore()
	root := t.TempDir()
	writer := &ArtifactWriter{Root: root, Store: memory}
	id, err := writer.WriteArtifact(context.Background(), capapi.ArtifactRecord{
		ExecutionID: "exec-1",
		ActionID:    "action-1",
		Name:        "sdr",
		Content:     []byte("sensor line\n"),
	})
	if err != nil {
		t.Fatalf("WriteArtifact: %v", err)
	}
	if id == "" {
		t.Fatal("artifact id is empty")
	}
	artifacts := memory.Artifacts()
	if len(artifacts) != 1 {
		t.Fatalf("artifacts = %d", len(artifacts))
	}
	if artifacts[0].Bytes != 12 || artifacts[0].Kind != "raw" {
		t.Fatalf("unexpected artifact: %+v", artifacts[0])
	}
	raw, err := os.ReadFile(artifacts[0].Path)
	if err != nil {
		t.Fatalf("read artifact: %v", err)
	}
	if strings.TrimSpace(string(raw)) != "sensor line" {
		t.Fatalf("content = %q", raw)
	}
	if !strings.HasPrefix(artifacts[0].Path, root) {
		t.Fatalf("path = %q", artifacts[0].Path)
	}
}
