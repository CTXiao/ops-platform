package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ops-platform/platform/core/store"
)

func newConfig(sink store.AuditSink) AuthConfig {
	return AuthConfig{WriteGroups: []string{"ops-write"}, Audit: sink}
}

func newRequest(method, path string, headers map[string]string) *http.Request {
	req := httptest.NewRequest(method, path, nil)
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	return req
}

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

func TestAnonymousRejectedAndAudited(t *testing.T) {
	sink := store.NewMemoryStore()
	rec := httptest.NewRecorder()
	newConfig(sink).Wrap(okHandler()).ServeHTTP(rec, newRequest(http.MethodGet, "/api/v1/capabilities", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", rec.Code)
	}
	entries := sink.Audits()
	if len(entries) != 1 {
		t.Fatalf("want 1 audit entry, got %d", len(entries))
	}
	if entries[0].Actor != "anonymous" || entries[0].ObjectID != "/api/v1/capabilities" {
		t.Fatalf("unexpected audit entry: %+v", entries[0])
	}
	var detail map[string]any
	if err := json.Unmarshal([]byte(entries[0].Detail), &detail); err != nil {
		t.Fatalf("detail json: %v", err)
	}
	if status, _ := detail["status"].(float64); status != 401 {
		t.Fatalf("detail status: %v", detail["status"])
	}
}

func TestReadAllowedForAuthenticatedUser(t *testing.T) {
	sink := store.NewMemoryStore()
	rec := httptest.NewRecorder()
	newConfig(sink).Wrap(okHandler()).ServeHTTP(rec, newRequest(http.MethodGet, "/api/v1/tasks/task-1", map[string]string{"X-Forwarded-User": "alice"}))
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
	if len(sink.Audits()) != 0 {
		t.Fatalf("allowed read must not be audited: %+v", sink.Audits())
	}
}

func TestWriteForbiddenWithoutGroup(t *testing.T) {
	sink := store.NewMemoryStore()
	rec := httptest.NewRecorder()
	headers := map[string]string{"X-Forwarded-User": "bob", "X-Forwarded-Groups": "ops-read"}
	newConfig(sink).Wrap(okHandler()).ServeHTTP(rec, newRequest(http.MethodPost, "/api/v1/tasks", headers))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("want 403, got %d", rec.Code)
	}
	entries := sink.Audits()
	if len(entries) != 1 || entries[0].Actor != "bob" {
		t.Fatalf("want audit entry for bob, got %+v", entries)
	}
}

func TestWriteAllowedWithGroup(t *testing.T) {
	sink := store.NewMemoryStore()
	rec := httptest.NewRecorder()
	headers := map[string]string{"X-Forwarded-User": "carol", "X-Forwarded-Groups": "ops-read, ops-write"}
	newConfig(sink).Wrap(okHandler()).ServeHTTP(rec, newRequest(http.MethodPost, "/api/v1/tasks", headers))
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
	if len(sink.Audits()) != 0 {
		t.Fatalf("allowed write must not be audited: %+v", sink.Audits())
	}
}

func TestHealthzIsPublic(t *testing.T) {
	sink := store.NewMemoryStore()
	rec := httptest.NewRecorder()
	newConfig(sink).Wrap(okHandler()).ServeHTTP(rec, newRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200 for public health probe, got %d", rec.Code)
	}
}

func TestBypassSkipsAuthorization(t *testing.T) {
	rec := httptest.NewRecorder()
	AuthConfig{Bypass: true}.Wrap(okHandler()).ServeHTTP(rec, newRequest(http.MethodPost, "/api/v1/tasks", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("bypass want 200, got %d", rec.Code)
	}
}

func TestZeroConfigFailsClosed(t *testing.T) {
	rec := httptest.NewRecorder()
	headers := map[string]string{"X-Forwarded-User": "dave", "X-Forwarded-Groups": "ops-admin"}
	AuthConfig{}.Wrap(okHandler()).ServeHTTP(rec, newRequest(http.MethodPost, "/api/v1/tasks", headers))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("zero config must deny writes, got %d", rec.Code)
	}
}

func TestCustomHeaders(t *testing.T) {
	rec := httptest.NewRecorder()
	config := AuthConfig{UserHeader: "X-Auth-User", GroupsHeader: "X-Auth-Groups", WriteGroups: []string{"writers"}}
	headers := map[string]string{"X-Auth-User": "erin", "X-Auth-Groups": "writers"}
	config.Wrap(okHandler()).ServeHTTP(rec, newRequest(http.MethodPost, "/api/v1/tasks", headers))
	if rec.Code != http.StatusOK {
		t.Fatalf("custom headers want 200, got %d", rec.Code)
	}
}
