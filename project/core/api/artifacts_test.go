package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ops-platform/platform/core/internal/registry"
	"ops-platform/platform/core/internal/runtime"
)

type fakeArtifactReader struct {
	items []ArtifactInfo
}

func (f fakeArtifactReader) ListArtifactsByExecution(context.Context, string) ([]ArtifactInfo, error) {
	return f.items, nil
}

func (f fakeArtifactReader) GetArtifact(_ context.Context, id string) (*ArtifactInfo, error) {
	for index := range f.items {
		if f.items[index].ID == id {
			value := f.items[index]
			return &value, nil
		}
	}
	return nil, ErrArtifactNotFound
}

func TestArtifactEndpoints(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.log")
	if err := os.WriteFile(path, []byte("raw output"), 0o644); err != nil {
		t.Fatalf("write artifact: %v", err)
	}
	reader := fakeArtifactReader{items: []ArtifactInfo{{
		ID: "a1", ExecutionID: "exec-1", Kind: "raw", Name: "mc", Bytes: 10, Path: path,
	}}}
	reg := &registry.Registry{Nodes: map[string]*registry.Node{}, Capabilities: map[string]*registry.Feature{}}
	handler := NewRouter(runtime.NewEngine(), reg, t.TempDir(), AuthConfig{Bypass: true}, WithArtifacts(reader))

	list := httptest.NewRecorder()
	handler.ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/api/v1/executions/exec-1/artifacts", nil))
	if list.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", list.Code, list.Body.String())
	}
	if body := list.Body.String(); !strings.Contains(body, "\"a1\"") || !strings.Contains(body, "\"mc\"") {
		t.Fatalf("unexpected list: %s", body)
	}

	download := httptest.NewRecorder()
	handler.ServeHTTP(download, httptest.NewRequest(http.MethodGet, "/api/v1/artifacts/a1", nil))
	if download.Code != http.StatusOK || download.Body.String() != "raw output" {
		t.Fatalf("download = %d %q", download.Code, download.Body.String())
	}

	missing := httptest.NewRecorder()
	handler.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/api/v1/artifacts/ghost", nil))
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing status = %d", missing.Code)
	}
	if body := missing.Body.String(); !strings.Contains(body, "artifact.not_found") {
		t.Fatalf("missing body = %s", body)
	}
}
