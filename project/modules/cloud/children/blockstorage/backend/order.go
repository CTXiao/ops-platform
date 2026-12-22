// Package backend implements the block storage order capability.
package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	capapi "ops-platform/platform/core/api/capabilities"
)

// CapabilityOrder is the block storage order capability ID.
const CapabilityOrder = "cloud.blockstorage.order"

// Client fetches one order document. Implementations must not put the token
// in the URL or in returned errors.
type Client interface {
	Get(ctx context.Context, endpoint, token string) ([]byte, error)
}

// HTTPClient calls the cloud order API with a bearer token.
type HTTPClient struct {
	Client *http.Client
}

func (c HTTPClient) Get(ctx context.Context, endpoint, token string) ([]byte, error) {
	client := c.Client
	if client == nil {
		client = http.DefaultClient
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("blockstorage: build request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("blockstorage: GET %s: %w", endpoint, err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("blockstorage: read %s: %w", endpoint, err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("blockstorage: GET %s: status %d", endpoint, response.StatusCode)
	}
	return body, nil
}

// Input selects one order.
type Input struct {
	OrderID string `json:"order_id"`
}

// Volume is one disk in the order.
type Volume struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	SizeGB int    `json:"size_gb"`
}

// Order is the normalized order summary.
type Order struct {
	OrderID     string    `json:"order_id"`
	Status      string    `json:"status"`
	VolumeCount int       `json:"volume_count"`
	Volumes     []Volume  `json:"volumes"`
	CollectedAt time.Time `json:"collected_at"`
}

// OrderHandler fetches and normalizes one block storage order.
type OrderHandler struct {
	Client Client
}

func NewOrderHandler(client Client) *OrderHandler {
	if client == nil {
		client = HTTPClient{}
	}
	return &OrderHandler{Client: client}
}

func (h *OrderHandler) Handle(ctx context.Context, request capapi.Request) (capapi.Result, error) {
	if h.Client == nil {
		return capapi.Result{}, fmt.Errorf("blockstorage order: client is nil")
	}
	base := strings.TrimSpace(os.Getenv("BLOCKSTORAGE_BASE_URL"))
	token := strings.TrimSpace(os.Getenv("BLOCKSTORAGE_TOKEN"))
	if base == "" {
		return capapi.Result{}, fmt.Errorf("blockstorage order: BLOCKSTORAGE_BASE_URL is required")
	}
	if token == "" {
		return capapi.Result{}, fmt.Errorf("blockstorage order: BLOCKSTORAGE_TOKEN is required")
	}
	if len(bytes.TrimSpace(request.Input)) == 0 {
		return capapi.Result{}, fmt.Errorf("blockstorage order: input is required")
	}
	var input Input
	if err := json.Unmarshal(request.Input, &input); err != nil {
		return capapi.Result{}, fmt.Errorf("blockstorage order: invalid input: %w", err)
	}
	input.OrderID = strings.TrimSpace(input.OrderID)
	if input.OrderID == "" {
		return capapi.Result{}, fmt.Errorf("blockstorage order: order_id is required")
	}
	endpoint, err := orderEndpoint(base, input.OrderID)
	if err != nil {
		return capapi.Result{}, err
	}
	if request.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, request.Timeout)
		defer cancel()
	}
	request.Report(10, "blockstorage order start")
	body, err := h.Client.Get(ctx, endpoint, token)
	if err != nil {
		return capapi.Result{}, fmt.Errorf("blockstorage order: %w", err)
	}
	request.Report(70, "blockstorage order fetched")
	var payload struct {
		OrderID string   `json:"order_id"`
		Status  string   `json:"status"`
		Count   *int     `json:"count"`
		Volumes []Volume `json:"volumes"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return capapi.Result{}, fmt.Errorf("blockstorage order: invalid response: %w", err)
	}
	orderID := strings.TrimSpace(payload.OrderID)
	if orderID == "" {
		orderID = input.OrderID
	}
	count := len(payload.Volumes)
	if payload.Count != nil {
		count = *payload.Count
	}
	order := Order{
		OrderID:     orderID,
		Status:      strings.TrimSpace(payload.Status),
		VolumeCount: count,
		Volumes:     payload.Volumes,
		CollectedAt: time.Now().UTC(),
	}
	request.Report(100, "blockstorage order done")
	summary := fmt.Sprintf("order %s status=%s volumes=%d", order.OrderID, order.Status, order.VolumeCount)
	return capapi.Result{Output: order, Summary: summary, Artifacts: []string{}}, nil
}

func orderEndpoint(base, orderID string) (string, error) {
	parsed, err := url.Parse(base)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return "", fmt.Errorf("blockstorage order: BLOCKSTORAGE_BASE_URL must be an http(s) URL")
	}
	return strings.TrimRight(base, "/") + "/api/orders/" + url.PathEscape(orderID), nil
}
