// Package client provides HTTP client wrappers for calling internal endpoints
// exposed by other IqmalrPedia services. All requests carry the shared
// X-Internal-Token header and have a 5-second per-call timeout.
package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// -----------------------------------------------------------------------
// Response shapes — mirrors the exact JSON returned by each upstream.
// -----------------------------------------------------------------------

// OrderStats is returned by GET /internal/orders/stats (transaction-service).
// transaction-service returns raw JSON (no wrapper).
type OrderStats struct {
	TotalOrders  int64  `json:"total_orders"`
	TotalRevenue string `json:"total_revenue"`
	PaidOrders   int64  `json:"paid_orders"`
}

// RevenuePoint is one element inside the "series" array returned by
// GET /internal/orders/revenue-series (transaction-service).
type RevenuePoint struct {
	Date    string `json:"date"`
	Revenue string `json:"revenue"`
	Orders  int64  `json:"orders"`
}

// UserStats is returned inside the "data" wrapper by
// GET /internal/users/stats (user-service).
type UserStats struct {
	TotalUsers  int64 `json:"total_users"`
	NewUsers    int64 `json:"new_users"`
	ActiveUsers int64 `json:"active_users"`
}

// VendorStats is returned inside the "data" wrapper by
// GET /internal/vendors/stats (vendor-service).
type VendorStats struct {
	TotalVendors    int64 `json:"total_vendors"`
	NewVendors      int64 `json:"new_vendors"`
	ApprovedVendors int64 `json:"approved_vendors"`
}

// -----------------------------------------------------------------------
// Generic success-wrapper for user/vendor/product responses.
// -----------------------------------------------------------------------

type successWrapper[T any] struct {
	Success bool `json:"success"`
	Data    T    `json:"data"`
}

// -----------------------------------------------------------------------
// Client
// -----------------------------------------------------------------------

// InternalClient calls internal aggregate endpoints exposed by other services.
type InternalClient struct {
	http          *http.Client
	token         string
	transactionURL string
	userURL        string
	vendorURL      string
	productURL     string
}

// New creates an InternalClient.
// All URL arguments should be base URLs without trailing slashes,
// e.g. "http://transaction-service:8086".
func New(transactionURL, userURL, vendorURL, productURL, token string) *InternalClient {
	return &InternalClient{
		http:           &http.Client{Timeout: 5 * time.Second},
		token:          token,
		transactionURL: transactionURL,
		userURL:        userURL,
		vendorURL:      vendorURL,
		productURL:     productURL,
	}
}

// -----------------------------------------------------------------------
// Helper
// -----------------------------------------------------------------------

// doGet executes a GET request with the internal token header.
// It decodes the response body into dest.
func (c *InternalClient) doGet(ctx context.Context, rawURL string, dest any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("X-Internal-Token", c.token)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("GET %s: %w", rawURL, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read body %s: %w", rawURL, err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: status %d: %s", rawURL, resp.StatusCode, truncate(body, 200))
	}

	if err := json.Unmarshal(body, dest); err != nil {
		return fmt.Errorf("decode response %s: %w", rawURL, err)
	}
	return nil
}

func truncate(b []byte, n int) string {
	if len(b) <= n {
		return string(b)
	}
	return string(b[:n]) + "…"
}

// -----------------------------------------------------------------------
// Transaction-service endpoints
// -----------------------------------------------------------------------

// GetOrderStats fetches aggregate order stats for the given time window.
// Endpoint: GET /internal/orders/stats?from=RFC3339&to=RFC3339
func (c *InternalClient) GetOrderStats(ctx context.Context, from, to time.Time) (*OrderStats, error) {
	u := c.transactionURL + "/internal/orders/stats?" + timeQuery(from, to)
	var stats OrderStats
	if err := c.doGet(ctx, u, &stats); err != nil {
		return nil, err
	}
	return &stats, nil
}

// GetOrderRevenueSeries fetches the daily revenue series for the given window.
// Endpoint: GET /internal/orders/revenue-series?from=RFC3339&to=RFC3339&bucket=day
func (c *InternalClient) GetOrderRevenueSeries(ctx context.Context, from, to time.Time) ([]RevenuePoint, error) {
	u := c.transactionURL + "/internal/orders/revenue-series?" + timeQuery(from, to) + "&bucket=day"
	var wrapper struct {
		Series []RevenuePoint `json:"series"`
	}
	if err := c.doGet(ctx, u, &wrapper); err != nil {
		return nil, err
	}
	return wrapper.Series, nil
}

// -----------------------------------------------------------------------
// User-service endpoints
// -----------------------------------------------------------------------

// GetUserStats fetches aggregate user stats for the given time window.
// Endpoint: GET /internal/users/stats?from=RFC3339&to=RFC3339
// user-service wraps the payload in {"success": true, "data": {...}}.
func (c *InternalClient) GetUserStats(ctx context.Context, from, to time.Time) (*UserStats, error) {
	u := c.userURL + "/internal/users/stats?" + timeQuery(from, to)
	var wrapper successWrapper[UserStats]
	if err := c.doGet(ctx, u, &wrapper); err != nil {
		return nil, err
	}
	return &wrapper.Data, nil
}

// -----------------------------------------------------------------------
// Vendor-service endpoints
// -----------------------------------------------------------------------

// GetVendorStats fetches aggregate vendor stats for the given time window.
// Endpoint: GET /internal/vendors/stats?from=RFC3339&to=RFC3339
// vendor-service wraps the payload in {"success": true, "data": {...}}.
func (c *InternalClient) GetVendorStats(ctx context.Context, from, to time.Time) (*VendorStats, error) {
	u := c.vendorURL + "/internal/vendors/stats?" + timeQuery(from, to)
	var wrapper successWrapper[VendorStats]
	if err := c.doGet(ctx, u, &wrapper); err != nil {
		return nil, err
	}
	return &wrapper.Data, nil
}

// GetVendorPendingCount fetches the number of vendors awaiting verification.
// Endpoint: GET /internal/vendors/pending-count
// vendor-service wraps the payload in {"success": true, "data": {"count": N}}.
func (c *InternalClient) GetVendorPendingCount(ctx context.Context) (int64, error) {
	u := c.vendorURL + "/internal/vendors/pending-count"
	var wrapper successWrapper[struct {
		Count int64 `json:"count"`
	}]
	if err := c.doGet(ctx, u, &wrapper); err != nil {
		return 0, err
	}
	return wrapper.Data.Count, nil
}

// -----------------------------------------------------------------------
// Product-service endpoints
// -----------------------------------------------------------------------

// GetLowStockCount fetches the number of products below the stock threshold.
// Endpoint: GET /internal/products/low-stock-count?threshold=N
// product-service wraps the payload in {"success": true, "data": {"count": N}}.
func (c *InternalClient) GetLowStockCount(ctx context.Context, threshold int) (int64, error) {
	u := c.productURL + "/internal/products/low-stock-count?threshold=" + url.QueryEscape(strconv.Itoa(threshold))
	var wrapper successWrapper[struct {
		Count int64 `json:"count"`
	}]
	if err := c.doGet(ctx, u, &wrapper); err != nil {
		return 0, err
	}
	return wrapper.Data.Count, nil
}

// -----------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------

// timeQuery builds "from=RFC3339&to=RFC3339" query string.
func timeQuery(from, to time.Time) string {
	return "from=" + url.QueryEscape(from.UTC().Format(time.RFC3339)) +
		"&to=" + url.QueryEscape(to.UTC().Format(time.RFC3339))
}
