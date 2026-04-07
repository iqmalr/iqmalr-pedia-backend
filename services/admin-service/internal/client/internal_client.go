// Package client provides HTTP client wrappers for calling internal endpoints
// exposed by other IqmalrPedia services. All requests carry the shared
// X-Internal-Token header and have a 5-second per-call timeout.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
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
// User management types
// -----------------------------------------------------------------------

// UserListParams are the query parameters forwarded to GET /internal/users.
type UserListParams struct {
	Page   int
	Limit  int
	Search string
	Role   string
	Status string
	Sort   string
	Order  string
}

// UserListItem mirrors a single row from the user-service list response.
type UserListItem struct {
	ID           string  `json:"id"`
	Name         *string `json:"name"`
	Email        *string `json:"email"`
	Role         string  `json:"role"`
	Status       string  `json:"status"`
	RegisteredAt string  `json:"registered_at"`
	LastActiveAt *string `json:"last_active_at"`
}

// UserListPagination mirrors the pagination block returned by user-service.
type UserListPagination struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// UserListResult is what user-service wraps inside successWrapper.data for the list endpoint.
type UserListResult struct {
	Data       []UserListItem     `json:"data"`
	Pagination UserListPagination `json:"pagination"`
}

// UserFullDTO mirrors the full profile passthrough from user-service.
// The shape is dictated by repository.FullUserProfile in user-service.
type UserFullDTO struct {
	ID           string        `json:"id"`
	Name         *string       `json:"name"`
	Email        *string       `json:"email"`
	Phone        *string       `json:"phone"`
	Role         string        `json:"role"`
	Status       string        `json:"status"`
	BannedAt     *string       `json:"banned_at"`
	BannedReason *string       `json:"banned_reason"`
	RegisteredAt string        `json:"registered_at"`
	LastActiveAt *string       `json:"last_active_at"`
	Addresses    []interface{} `json:"addresses"`
	ActivityLog  []interface{} `json:"activity_log"`
}

// -----------------------------------------------------------------------
// User-service management endpoints
// -----------------------------------------------------------------------

// ListUsers fetches a paginated user list from user-service.
// Endpoint: GET /internal/users?page=...&limit=...&...
// user-service wraps the payload in {"success":true,"data":{"data":[...],"pagination":{...}}}.
func (c *InternalClient) ListUsers(ctx context.Context, p UserListParams) (*UserListResult, error) {
	q := url.Values{}
	q.Set("page", strconv.Itoa(p.Page))
	q.Set("limit", strconv.Itoa(p.Limit))
	if p.Search != "" {
		q.Set("search", p.Search)
	}
	if p.Role != "" {
		q.Set("role", p.Role)
	}
	if p.Status != "" {
		q.Set("status", p.Status)
	}
	if p.Sort != "" {
		q.Set("sort", p.Sort)
	}
	if p.Order != "" {
		q.Set("order", p.Order)
	}
	rawURL := c.userURL + "/internal/users?" + q.Encode()

	var wrapper successWrapper[UserListResult]
	if err := c.doGet(ctx, rawURL, &wrapper); err != nil {
		return nil, err
	}
	return &wrapper.Data, nil
}

// GetUserFull fetches the full profile for a single user.
// Endpoint: GET /internal/users/:id/full
// user-service wraps the payload in {"success":true,"data":{...}}.
func (c *InternalClient) GetUserFull(ctx context.Context, id string) (*UserFullDTO, error) {
	rawURL := c.userURL + "/internal/users/" + url.PathEscape(id) + "/full"
	var wrapper successWrapper[UserFullDTO]
	if err := c.doGet(ctx, rawURL, &wrapper); err != nil {
		return nil, err
	}
	return &wrapper.Data, nil
}

// BanUser calls POST /internal/users/:id/ban on user-service.
func (c *InternalClient) BanUser(ctx context.Context, id, reason string) error {
	rawURL := c.userURL + "/internal/users/" + url.PathEscape(id) + "/ban"
	body := map[string]string{"reason": reason}
	return c.doPost(ctx, rawURL, body, nil)
}

// UnbanUser calls POST /internal/users/:id/unban on user-service.
func (c *InternalClient) UnbanUser(ctx context.Context, id string) error {
	rawURL := c.userURL + "/internal/users/" + url.PathEscape(id) + "/unban"
	return c.doPost(ctx, rawURL, nil, nil)
}

// UpdateUser calls PUT /internal/users/:id on user-service with the given field map.
func (c *InternalClient) UpdateUser(ctx context.Context, id string, fields map[string]any) error {
	rawURL := c.userURL + "/internal/users/" + url.PathEscape(id)
	return c.doPut(ctx, rawURL, fields, nil)
}

// -----------------------------------------------------------------------
// Transaction-service — order counts per user
// -----------------------------------------------------------------------

// GetOrderCountsByUser calls GET /internal/orders/count-by-user?user_ids=...
// and returns a map of userID -> order count.
// Endpoint already exists from task 02.
func (c *InternalClient) GetOrderCountsByUser(ctx context.Context, userIDs []string) (map[string]int64, error) {
	if len(userIDs) == 0 {
		return map[string]int64{}, nil
	}
	rawURL := c.transactionURL + "/internal/orders/count-by-user?user_ids=" +
		url.QueryEscape(strings.Join(userIDs, ","))

	var resp struct {
		Counts map[string]int64 `json:"counts"`
	}
	if err := c.doGet(ctx, rawURL, &resp); err != nil {
		return nil, err
	}
	if resp.Counts == nil {
		return map[string]int64{}, nil
	}
	return resp.Counts, nil
}

// -----------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------

// doPost executes a POST request with the internal token header.
// body is JSON-encoded if non-nil. dest is decoded from the response if non-nil.
func (c *InternalClient) doPost(ctx context.Context, rawURL string, body any, dest any) error {
	return c.doMutate(ctx, http.MethodPost, rawURL, body, dest)
}

// doPut executes a PUT request with the internal token header.
func (c *InternalClient) doPut(ctx context.Context, rawURL string, body any, dest any) error {
	return c.doMutate(ctx, http.MethodPut, rawURL, body, dest)
}

// doMutate is the shared implementation for POST/PUT.
func (c *InternalClient) doMutate(ctx context.Context, method, rawURL string, body any, dest any) error {
	var reqBody *bytes.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal body %s: %w", rawURL, err)
		}
		reqBody = bytes.NewReader(b)
	} else {
		reqBody = bytes.NewReader([]byte{})
	}

	req, err := http.NewRequestWithContext(ctx, method, rawURL, reqBody)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("X-Internal-Token", c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%s %s: %w", method, rawURL, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read body %s: %w", rawURL, err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%s %s: status %d: %s", method, rawURL, resp.StatusCode, truncate(respBody, 200))
	}

	if dest != nil {
		if err := json.Unmarshal(respBody, dest); err != nil {
			return fmt.Errorf("decode response %s: %w", rawURL, err)
		}
	}
	return nil
}

// timeQuery builds "from=RFC3339&to=RFC3339" query string.
func timeQuery(from, to time.Time) string {
	return "from=" + url.QueryEscape(from.UTC().Format(time.RFC3339)) +
		"&to=" + url.QueryEscape(to.UTC().Format(time.RFC3339))
}
