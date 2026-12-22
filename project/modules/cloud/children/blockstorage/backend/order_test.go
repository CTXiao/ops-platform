package backend

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

type fakeClient struct {
	endpoint string
	token    string
	body     []byte
	err      error
}

func (f *fakeClient) Get(_ context.Context, endpoint, token string) ([]byte, error) {
	f.endpoint = endpoint
	f.token = token
	if f.err != nil {
		return nil, f.err
	}
	return f.body, nil
}

func TestOrderHandlerParsesAndEscapes(t *testing.T) {
	t.Setenv("BLOCKSTORAGE_BASE_URL", "https://cloud.example")
	t.Setenv("BLOCKSTORAGE_TOKEN", "tok-secret")
	client := &fakeClient{body: []byte(`{
		"order_id": "A/B 1",
		"status": "active",
		"volumes": [
			{"id": "v1", "status": "in-use", "size_gb": 10},
			{"id": "v2", "status": "available", "size_gb": 20}
		]
	}`)}
	handler := NewOrderHandler(client)
	var progress []int
	result, err := handler.Handle(context.Background(), capapi.Request{
		Input:    json.RawMessage(`{"order_id":"A/B 1"}`),
		Timeout:  5 * time.Second,
		Progress: func(percent int, _ string) { progress = append(progress, percent) },
	})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	order, ok := result.Output.(Order)
	if !ok || order.OrderID != "A/B 1" || order.Status != "active" || order.VolumeCount != 2 || len(order.Volumes) != 2 {
		t.Fatalf("output = %#v", result.Output)
	}
	if client.endpoint != "https://cloud.example/api/orders/A%2FB%201" {
		t.Fatalf("endpoint = %q", client.endpoint)
	}
	if client.token != "tok-secret" {
		t.Fatalf("token = %q", client.token)
	}
	if strings.Contains(result.Summary, "tok-secret") {
		t.Fatalf("token leaked into summary: %q", result.Summary)
	}
	if len(progress) != 3 || progress[0] != 10 || progress[2] != 100 {
		t.Fatalf("progress = %v", progress)
	}
}

func TestOrderHandlerRequiresEnvironment(t *testing.T) {
	t.Setenv("BLOCKSTORAGE_BASE_URL", "")
	t.Setenv("BLOCKSTORAGE_TOKEN", "tok")
	_, err := NewOrderHandler(&fakeClient{}).Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"order_id":"1"}`)})
	if err == nil || !strings.Contains(err.Error(), "BLOCKSTORAGE_BASE_URL") {
		t.Fatalf("want base URL error, got %v", err)
	}
	t.Setenv("BLOCKSTORAGE_BASE_URL", "https://cloud.example")
	t.Setenv("BLOCKSTORAGE_TOKEN", "")
	_, err = NewOrderHandler(&fakeClient{}).Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"order_id":"1"}`)})
	if err == nil || !strings.Contains(err.Error(), "BLOCKSTORAGE_TOKEN") {
		t.Fatalf("want token error, got %v", err)
	}
}

func TestOrderHandlerRejectsBadBaseURL(t *testing.T) {
	t.Setenv("BLOCKSTORAGE_BASE_URL", "ftp://cloud.example")
	t.Setenv("BLOCKSTORAGE_TOKEN", "tok")
	_, err := NewOrderHandler(&fakeClient{}).Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"order_id":"1"}`)})
	if err == nil || !strings.Contains(err.Error(), "http(s)") {
		t.Fatalf("want URL error, got %v", err)
	}
}

func TestOrderHandlerDoesNotLeakTokenInErrors(t *testing.T) {
	t.Setenv("BLOCKSTORAGE_BASE_URL", "https://cloud.example")
	t.Setenv("BLOCKSTORAGE_TOKEN", "tok-secret")
	client := &fakeClient{err: errors.New("upstream unavailable")}
	_, err := NewOrderHandler(client).Handle(context.Background(), capapi.Request{Input: json.RawMessage(`{"order_id":"1"}`)})
	if err == nil || strings.Contains(err.Error(), "tok-secret") {
		t.Fatalf("error leaked token or missing: %v", err)
	}
}

func TestHTTPClientSendsBearerAndHandlesStatus(t *testing.T) {
	var seen string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	defer server.Close()
	body, err := (HTTPClient{Client: server.Client()}).Get(context.Background(), server.URL+"/api/orders/1", "tok")
	if err != nil || string(body) != `{"status":"ok"}` {
		t.Fatalf("Get = %q, %v", body, err)
	}
	if seen != "Bearer tok" {
		t.Fatalf("authorization = %q", seen)
	}
	errServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer errServer.Close()
	if _, err := (HTTPClient{Client: errServer.Client()}).Get(context.Background(), errServer.URL, "tok"); err == nil || !strings.Contains(err.Error(), "502") {
		t.Fatalf("want status error, got %v", err)
	}
}

type recordingRegistry struct{ ids []string }

func (r *recordingRegistry) Register(id string, _ capapi.Handler) error {
	r.ids = append(r.ids, id)
	return nil
}

func TestRegisterBlockStorageOrder(t *testing.T) {
	registry := &recordingRegistry{}
	if err := Register(capapi.Deps{}, registry); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if len(registry.ids) != 1 || registry.ids[0] != "cloud.blockstorage.order" {
		t.Fatalf("ids = %v", registry.ids)
	}
}
