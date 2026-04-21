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
// Transaction-service — dispute pending count
// -----------------------------------------------------------------------

// GetDisputePendingCount returns the number of open/unresolved disputes.
//
// TODO(task-02): transaction-service does not yet expose
// GET /internal/disputes/pending-count. This is a stub that always returns
// (0, nil) so that the dashboard compiles and remains testable.
// Replace the body below with a real HTTP call once the upstream endpoint
// is available:
//
//	u := c.transactionURL + "/internal/disputes/pending-count"
//	var wrapper successWrapper[struct{ Count int64 `json:"count"` }]
//	if err := c.doGet(ctx, u, &wrapper); err != nil { return 0, err }
//	return wrapper.Data.Count, nil
func (c *InternalClient) GetDisputePendingCount(_ context.Context) (int64, error) {
	// STUB — see TODO above.
	return 0, nil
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

// -----------------------------------------------------------------------
// Sentinel errors
// -----------------------------------------------------------------------

// ErrVendorStateConflict is returned when a vendor management mutation is
// rejected by vendor-service because the vendor is not in the required state
// (upstream returns HTTP 409).
var ErrVendorStateConflict = fmt.Errorf("vendor state conflict")

// -----------------------------------------------------------------------
// Vendor management types
// -----------------------------------------------------------------------

// ListVendorsParams are the query parameters forwarded to GET /internal/vendors.
type ListVendorsParams struct {
	Page               int
	Limit              int
	Search             string
	VerificationStatus string
	Status             string
	Sort               string
	Order              string
}

// VendorListItem mirrors a single row from the vendor-service list response.
type VendorListItem struct {
	ID                 string     `json:"id"`
	Name               string     `json:"name"`
	Slug               string     `json:"slug"`
	OwnerEmail         string     `json:"owner_email"`
	VerificationStatus string     `json:"verification_status"`
	Status             string     `json:"status"`
	Rating             float64    `json:"rating"`
	ReviewCount        int        `json:"review_count"`
	CommissionRate     float64    `json:"commission_rate"`
	CreatedAt          string     `json:"created_at"`
	VerifiedAt         *string    `json:"verified_at"`
}

// VendorListPagination mirrors the pagination block from vendor-service.
type VendorListPagination struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// VendorListResult is what vendor-service wraps inside successWrapper.data for the list endpoint.
type VendorListResult struct {
	Data       []VendorListItem     `json:"data"`
	Pagination VendorListPagination `json:"pagination"`
}

// VendorFullDTO mirrors the full vendor detail from vendor-service.
type VendorFullDTO struct {
	ID                 string      `json:"id"`
	Name               string      `json:"name"`
	Slug               string      `json:"slug"`
	OwnerEmail         string      `json:"owner_email"`
	Description        string      `json:"description"`
	VerificationStatus string      `json:"verification_status"`
	Status             string      `json:"status"`
	Rating             float64     `json:"rating"`
	ReviewCount        int         `json:"review_count"`
	CommissionRate     float64     `json:"commission_rate"`
	VerificationNotes  *string     `json:"verification_notes"`
	VerifiedAt         *string     `json:"verified_at"`
	VerifiedByAdminID  *string     `json:"verified_by_admin_id"`
	Documents          interface{} `json:"documents"`
	CreatedAt          string      `json:"created_at"`
	UpdatedAt          string      `json:"updated_at"`
}

// VendorDocumentDTO is a placeholder for future vendor document objects.
// vendor-service currently returns an empty array for all vendors.
type VendorDocumentDTO struct {
	// TODO(M6): populated when vendor document storage is implemented.
}

// VendorSalesDTO mirrors the per-vendor sales aggregate from transaction-service.
type VendorSalesDTO struct {
	TotalSales string `json:"total_sales"`
	OrderCount int64  `json:"order_count"`
}

// -----------------------------------------------------------------------
// Vendor-service management endpoints
// -----------------------------------------------------------------------

// ListVendors fetches a paginated vendor list from vendor-service.
// Endpoint: GET /internal/vendors?page=...&limit=...&...
// vendor-service wraps the payload in {"success":true,"data":{"data":[...],"pagination":{...}}}.
func (c *InternalClient) ListVendors(ctx context.Context, p ListVendorsParams) (*VendorListResult, error) {
	q := url.Values{}
	q.Set("page", strconv.Itoa(p.Page))
	q.Set("limit", strconv.Itoa(p.Limit))
	if p.Search != "" {
		q.Set("search", p.Search)
	}
	if p.VerificationStatus != "" {
		q.Set("verification_status", p.VerificationStatus)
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
	rawURL := c.vendorURL + "/internal/vendors?" + q.Encode()

	var wrapper successWrapper[VendorListResult]
	if err := c.doGet(ctx, rawURL, &wrapper); err != nil {
		return nil, err
	}
	return &wrapper.Data, nil
}

// GetVendorFull fetches the full profile for a single vendor.
// Endpoint: GET /internal/vendors/:id/full
// vendor-service wraps the payload in {"success":true,"data":{...}}.
func (c *InternalClient) GetVendorFull(ctx context.Context, id string) (*VendorFullDTO, error) {
	rawURL := c.vendorURL + "/internal/vendors/" + url.PathEscape(id) + "/full"
	var wrapper successWrapper[VendorFullDTO]
	if err := c.doGet(ctx, rawURL, &wrapper); err != nil {
		return nil, err
	}
	return &wrapper.Data, nil
}

// GetVendorDocuments fetches the documents array for a single vendor.
// Endpoint: GET /internal/vendors/:id/documents
// vendor-service currently returns {"success":true,"data":{"documents":[]}} for all vendors.
func (c *InternalClient) GetVendorDocuments(ctx context.Context, id string) ([]VendorDocumentDTO, error) {
	rawURL := c.vendorURL + "/internal/vendors/" + url.PathEscape(id) + "/documents"
	var wrapper successWrapper[struct {
		Documents []VendorDocumentDTO `json:"documents"`
	}]
	if err := c.doGet(ctx, rawURL, &wrapper); err != nil {
		return nil, err
	}
	if wrapper.Data.Documents == nil {
		return []VendorDocumentDTO{}, nil
	}
	return wrapper.Data.Documents, nil
}

// ApproveVendor calls POST /internal/vendors/:id/approve on vendor-service.
// adminID is sent as X-Admin-Id header.
// Returns ErrVendorStateConflict when the vendor is not in 'pending' state (upstream 409).
func (c *InternalClient) ApproveVendor(ctx context.Context, adminID, id, notes string) error {
	rawURL := c.vendorURL + "/internal/vendors/" + url.PathEscape(id) + "/approve"
	body := map[string]string{"notes": notes}
	return c.doMutateWithAdminID(ctx, http.MethodPost, rawURL, adminID, body, nil)
}

// RejectVendor calls POST /internal/vendors/:id/reject on vendor-service.
// Returns ErrVendorStateConflict when the vendor is not in 'pending' state (upstream 409).
func (c *InternalClient) RejectVendor(ctx context.Context, adminID, id, reason string) error {
	rawURL := c.vendorURL + "/internal/vendors/" + url.PathEscape(id) + "/reject"
	body := map[string]string{"reason": reason}
	return c.doMutateWithAdminID(ctx, http.MethodPost, rawURL, adminID, body, nil)
}

// SuspendVendor calls POST /internal/vendors/:id/suspend on vendor-service.
// Returns ErrVendorStateConflict when the vendor is not in 'approved' state (upstream 409).
func (c *InternalClient) SuspendVendor(ctx context.Context, adminID, id, reason string) error {
	rawURL := c.vendorURL + "/internal/vendors/" + url.PathEscape(id) + "/suspend"
	body := map[string]string{"reason": reason}
	return c.doMutateWithAdminID(ctx, http.MethodPost, rawURL, adminID, body, nil)
}

// ActivateVendor calls POST /internal/vendors/:id/activate on vendor-service.
// Returns ErrVendorStateConflict when the vendor is not in 'suspended' state (upstream 409).
func (c *InternalClient) ActivateVendor(ctx context.Context, adminID, id string) error {
	rawURL := c.vendorURL + "/internal/vendors/" + url.PathEscape(id) + "/activate"
	return c.doMutateWithAdminID(ctx, http.MethodPost, rawURL, adminID, nil, nil)
}

// UpdateVendorCommission calls PUT /internal/vendors/:id/commission on vendor-service.
// adminID is sent as X-Admin-Id header.
func (c *InternalClient) UpdateVendorCommission(ctx context.Context, adminID, id string, rate float64) error {
	rawURL := c.vendorURL + "/internal/vendors/" + url.PathEscape(id) + "/commission"
	body := map[string]float64{"rate": rate}
	return c.doMutateWithAdminID(ctx, http.MethodPut, rawURL, adminID, body, nil)
}

// -----------------------------------------------------------------------
// Product-service — product counts per vendor
// -----------------------------------------------------------------------

// -----------------------------------------------------------------------
// Product moderation types
// -----------------------------------------------------------------------

// ProductModerationPagination mirrors the pagination block from product-service.
type ProductModerationPagination struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// ProductListItem mirrors a single product row from product-service moderation list.
type ProductListItem struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Slug             string   `json:"slug"`
	VendorID         string   `json:"vendor_id"`
	CategoryID       *string  `json:"category_id"`
	Price            float64  `json:"price"`
	Status           string   `json:"status"`
	ModerationStatus string   `json:"moderation_status"`
	IsFeatured       bool     `json:"is_featured"`
	IsActive         *bool    `json:"is_active"`
	CreatedAt        string   `json:"created_at"`
}

// ProductListResult holds the list + pagination from the product-service moderation endpoint.
type ProductListResult struct {
	Data       []ProductListItem           `json:"data"`
	Pagination ProductModerationPagination `json:"pagination"`
}

// ProductFullItem mirrors the full product record from product-service GET /internal/products/:id/admin.
type ProductFullItem struct {
	ID                  string   `json:"id"`
	Name                string   `json:"name"`
	Slug                string   `json:"slug"`
	VendorID            string   `json:"vendor_id"`
	CategoryID          *string  `json:"category_id"`
	SKU                 *string  `json:"sku"`
	Description         *string  `json:"description"`
	ShortDesc           *string  `json:"short_desc"`
	Price               float64  `json:"price"`
	ComparePrice        *float64 `json:"compare_price"`
	Currency            string   `json:"currency"`
	StockQuantity       int      `json:"stock_quantity"`
	StockStatus         string   `json:"stock_status"`
	Status              string   `json:"status"`
	ModerationStatus    string   `json:"moderation_status"`
	ModerationNotes     *string  `json:"moderation_notes"`
	ModeratedByAdminID  *string  `json:"moderated_by_admin_id"`
	ModeratedAt         *string  `json:"moderated_at"`
	IsFeatured          bool     `json:"is_featured"`
	IsActive            *bool    `json:"is_active"`
	Brand               *string  `json:"brand"`
	RatingAvg           float64  `json:"rating_avg"`
	TotalReviews        int      `json:"total_reviews"`
	TotalSold           int      `json:"total_sold"`
	CreatedAt           string   `json:"created_at"`
	UpdatedAt           string   `json:"updated_at"`
}

// -----------------------------------------------------------------------
// ErrProductStateConflict — returned on upstream HTTP 409 for product actions.
// -----------------------------------------------------------------------

// ErrProductStateConflict is returned when a product moderation mutation is
// rejected by product-service because the product is not in the required state
// (upstream returns HTTP 409).
var ErrProductStateConflict = fmt.Errorf("product state conflict")

// -----------------------------------------------------------------------
// Product moderation endpoints
// -----------------------------------------------------------------------

// ListProductsForModeration calls GET /internal/products/moderation on product-service.
// Returns a paginated list of products in the moderation queue.
func (c *InternalClient) ListProductsForModeration(ctx context.Context, adminID string, q url.Values) (*ProductListResult, error) {
	rawURL := c.productURL + "/internal/products/moderation"
	if len(q) > 0 {
		rawURL += "?" + q.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("X-Internal-Token", c.token)
	req.Header.Set("X-Admin-Id", adminID)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", rawURL, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body %s: %w", rawURL, err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: status %d: %s", rawURL, resp.StatusCode, truncate(body, 200))
	}

	var wrapper successWrapper[ProductListResult]
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("decode response %s: %w", rawURL, err)
	}
	return &wrapper.Data, nil
}

// GetProductForAdmin calls GET /internal/products/:id/admin on product-service.
// Returns the full product record including moderation fields.
func (c *InternalClient) GetProductForAdmin(ctx context.Context, adminID, id string) (*ProductFullItem, error) {
	rawURL := c.productURL + "/internal/products/" + url.PathEscape(id) + "/admin"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("X-Internal-Token", c.token)
	req.Header.Set("X-Admin-Id", adminID)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", rawURL, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body %s: %w", rawURL, err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: status %d: %s", rawURL, resp.StatusCode, truncate(body, 200))
	}

	var wrapper successWrapper[ProductFullItem]
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("decode response %s: %w", rawURL, err)
	}
	return &wrapper.Data, nil
}

// ModerateProduct calls POST /internal/products/:id/moderate on product-service.
// adminID is sent as X-Admin-Id header.
// Returns ErrProductStateConflict on HTTP 409.
func (c *InternalClient) ModerateProduct(ctx context.Context, adminID, id, action, notes string) (*ProductFullItem, error) {
	rawURL := c.productURL + "/internal/products/" + url.PathEscape(id) + "/moderate"
	body := map[string]string{"action": action, "notes": notes}

	var result successWrapper[ProductFullItem]
	if err := c.doMutateWithAdminIDAndDest(ctx, http.MethodPost, rawURL, adminID, body, &result); err != nil {
		return nil, err
	}
	return &result.Data, nil
}

// FeatureProduct calls POST /internal/products/:id/feature on product-service.
// adminID is sent as X-Admin-Id header.
func (c *InternalClient) FeatureProduct(ctx context.Context, adminID, id string, featured bool) (*ProductFullItem, error) {
	rawURL := c.productURL + "/internal/products/" + url.PathEscape(id) + "/feature"
	body := map[string]bool{"featured": featured}

	var result successWrapper[ProductFullItem]
	if err := c.doMutateWithAdminIDAndDest(ctx, http.MethodPost, rawURL, adminID, body, &result); err != nil {
		return nil, err
	}
	return &result.Data, nil
}

// doMutateWithAdminIDAndDest is like doMutateWithAdminID but always decodes the response.
// It maps HTTP 409 to ErrProductStateConflict.
func (c *InternalClient) doMutateWithAdminIDAndDest(ctx context.Context, method, rawURL, adminID string, body any, dest any) error {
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
	req.Header.Set("X-Admin-Id", adminID)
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

	if resp.StatusCode == http.StatusConflict {
		return fmt.Errorf("%w: %s %s: %s", ErrProductStateConflict, method, rawURL, truncate(respBody, 200))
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

// GetProductCountByVendor calls GET /internal/products/count-by-vendor?vendor_ids=...
// and returns a map of vendorID -> product count.
// product-service wraps the payload in {"success":true,"data":{"counts":{...}}}.
func (c *InternalClient) GetProductCountByVendor(ctx context.Context, vendorIDs []string) (map[string]int64, error) {
	if len(vendorIDs) == 0 {
		return map[string]int64{}, nil
	}
	rawURL := c.productURL + "/internal/products/count-by-vendor?vendor_ids=" +
		url.QueryEscape(strings.Join(vendorIDs, ","))

	var wrapper successWrapper[struct {
		Counts map[string]int64 `json:"counts"`
	}]
	if err := c.doGet(ctx, rawURL, &wrapper); err != nil {
		return nil, err
	}
	if wrapper.Data.Counts == nil {
		return map[string]int64{}, nil
	}
	return wrapper.Data.Counts, nil
}

// -----------------------------------------------------------------------
// Transaction-service — sales per vendor
// -----------------------------------------------------------------------

// GetSalesByVendor calls GET /internal/orders/sales-by-vendor?vendor_ids=...&from=...&to=...
// and returns a map of vendorID -> VendorSalesDTO.
// from and to are optional; pass nil to omit them.
func (c *InternalClient) GetSalesByVendor(ctx context.Context, vendorIDs []string, from, to *time.Time) (map[string]VendorSalesDTO, error) {
	if len(vendorIDs) == 0 {
		return map[string]VendorSalesDTO{}, nil
	}

	q := url.Values{}
	q.Set("vendor_ids", strings.Join(vendorIDs, ","))
	if from != nil {
		q.Set("from", from.UTC().Format(time.RFC3339))
	}
	if to != nil {
		q.Set("to", to.UTC().Format(time.RFC3339))
	}
	rawURL := c.transactionURL + "/internal/orders/sales-by-vendor?" + q.Encode()

	var resp struct {
		Sales map[string]VendorSalesDTO `json:"sales"`
	}
	if err := c.doGet(ctx, rawURL, &resp); err != nil {
		return nil, err
	}
	if resp.Sales == nil {
		return map[string]VendorSalesDTO{}, nil
	}
	return resp.Sales, nil
}

// -----------------------------------------------------------------------
// doMutateWithAdminID — POST/PUT with both X-Internal-Token and X-Admin-Id
// -----------------------------------------------------------------------

// doMutateWithAdminID is like doMutate but also sets X-Admin-Id header.
// It maps HTTP 409 responses from upstream to ErrVendorStateConflict.
func (c *InternalClient) doMutateWithAdminID(ctx context.Context, method, rawURL, adminID string, body any, dest any) error {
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
	req.Header.Set("X-Admin-Id", adminID)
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

	// Map 409 → sentinel so service layer can translate to HTTP 409 for the admin caller.
	if resp.StatusCode == http.StatusConflict {
		return fmt.Errorf("%w: %s %s: %s", ErrVendorStateConflict, method, rawURL, truncate(respBody, 200))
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

// -----------------------------------------------------------------------
// Sentinel errors for order / dispute state conflicts
// -----------------------------------------------------------------------

// ErrOrderStateConflict is returned when an order management mutation is
// rejected by transaction-service because the order is not in a valid state
// (upstream returns HTTP 409).
var ErrOrderStateConflict = fmt.Errorf("order state conflict")

// ErrDisputeAlreadyResolved is returned when a dispute resolve action is
// rejected by transaction-service because the dispute is already resolved
// (upstream returns HTTP 409).
var ErrDisputeAlreadyResolved = fmt.Errorf("dispute already resolved")

// -----------------------------------------------------------------------
// Admin order management types
// -----------------------------------------------------------------------

// AdminOrderListPagination mirrors the pagination block from transaction-service admin-list.
type AdminOrderListPagination struct {
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalPages int   `json:"total_pages"`
}

// AdminOrderListResult is the envelope from GET /internal/orders/admin-list.
type AdminOrderListResult struct {
	Data       []interface{}            `json:"data"`
	Pagination AdminOrderListPagination `json:"pagination"`
}

// AdminOrderListParams are the query parameters forwarded to GET /internal/orders/admin-list.
type AdminOrderListParams struct {
	Page          int
	Limit         int
	Status        string
	PaymentStatus string
	VendorID      string
	UserID        string
	StartDate     string
	EndDate       string
	Search        string
	MinAmount     string
	MaxAmount     string
}

// -----------------------------------------------------------------------
// Admin dispute management types
// -----------------------------------------------------------------------

// AdminDisputeListPagination mirrors the pagination block from transaction-service disputes list.
type AdminDisputeListPagination struct {
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalPages int   `json:"total_pages"`
}

// AdminDisputeListResult is the envelope from GET /internal/disputes.
type AdminDisputeListResult struct {
	Data       []interface{}              `json:"data"`
	Pagination AdminDisputeListPagination `json:"pagination"`
}

// AdminDisputeListParams are the query parameters forwarded to GET /internal/disputes.
type AdminDisputeListParams struct {
	Page    int
	Limit   int
	OrderID string
	UserID  string
	Status  string
	From    string
	To      string
}

// AdminDisputeRefundInput mirrors the optional refund block for dispute resolution.
type AdminDisputeRefundInput struct {
	Amount string `json:"amount"`
	Reason string `json:"reason"`
}

// -----------------------------------------------------------------------
// Admin order management endpoints
// -----------------------------------------------------------------------

// AdminListOrders calls GET /internal/orders/admin-list on transaction-service.
// Returns the raw list + pagination envelope.
func (c *InternalClient) AdminListOrders(ctx context.Context, p AdminOrderListParams) (*AdminOrderListResult, error) {
	q := url.Values{}
	q.Set("page", strconv.Itoa(p.Page))
	q.Set("limit", strconv.Itoa(p.Limit))
	if p.Status != "" {
		q.Set("status", p.Status)
	}
	if p.PaymentStatus != "" {
		q.Set("payment_status", p.PaymentStatus)
	}
	if p.VendorID != "" {
		q.Set("vendor_id", p.VendorID)
	}
	if p.UserID != "" {
		q.Set("user_id", p.UserID)
	}
	if p.StartDate != "" {
		q.Set("start_date", p.StartDate)
	}
	if p.EndDate != "" {
		q.Set("end_date", p.EndDate)
	}
	if p.Search != "" {
		q.Set("search", p.Search)
	}
	if p.MinAmount != "" {
		q.Set("min_amount", p.MinAmount)
	}
	if p.MaxAmount != "" {
		q.Set("max_amount", p.MaxAmount)
	}
	rawURL := c.transactionURL + "/internal/orders/admin-list?" + q.Encode()

	var result AdminOrderListResult
	if err := c.doGet(ctx, rawURL, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// AdminGetOrder calls GET /internal/orders/:id/admin-detail on transaction-service.
// Returns the raw order detail as interface{} (passed through to admin caller).
func (c *InternalClient) AdminGetOrder(ctx context.Context, adminID, id string) (interface{}, error) {
	rawURL := c.transactionURL + "/internal/orders/" + url.PathEscape(id) + "/admin-detail"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("X-Internal-Token", c.token)
	req.Header.Set("X-Admin-Id", adminID)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", rawURL, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body %s: %w", rawURL, err)
	}
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("not found: %s", id)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: status %d: %s", rawURL, resp.StatusCode, truncate(body, 200))
	}

	var wrapper struct {
		Data interface{} `json:"data"`
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("decode response %s: %w", rawURL, err)
	}
	return wrapper.Data, nil
}

// AdminOverrideOrderStatus calls PUT /internal/orders/:id/admin-status-override on transaction-service.
// Returns ErrOrderStateConflict on HTTP 409.
func (c *InternalClient) AdminOverrideOrderStatus(ctx context.Context, adminID, id, status, reason string, trackingNumber *string) error {
	rawURL := c.transactionURL + "/internal/orders/" + url.PathEscape(id) + "/admin-status-override"
	body := map[string]interface{}{
		"status":   status,
		"reason":   reason,
		"admin_id": adminID,
	}
	if trackingNumber != nil {
		body["tracking_number"] = *trackingNumber
	}
	return c.doMutateWithOrderConflict(ctx, http.MethodPut, rawURL, adminID, body, nil)
}

// AdminRefundOrder calls POST /internal/orders/:id/refund on transaction-service.
func (c *InternalClient) AdminRefundOrder(ctx context.Context, adminID, id, amount, reason string) (map[string]interface{}, error) {
	rawURL := c.transactionURL + "/internal/orders/" + url.PathEscape(id) + "/refund"
	body := map[string]string{
		"amount":   amount,
		"reason":   reason,
		"admin_id": adminID,
	}
	var result map[string]interface{}
	if err := c.doMutateWithOrderConflict(ctx, http.MethodPost, rawURL, adminID, body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// -----------------------------------------------------------------------
// Admin dispute management endpoints
// -----------------------------------------------------------------------

// AdminListDisputes calls GET /internal/disputes on transaction-service.
func (c *InternalClient) AdminListDisputes(ctx context.Context, p AdminDisputeListParams) (*AdminDisputeListResult, error) {
	q := url.Values{}
	q.Set("page", strconv.Itoa(p.Page))
	q.Set("limit", strconv.Itoa(p.Limit))
	if p.OrderID != "" {
		q.Set("order_id", p.OrderID)
	}
	if p.UserID != "" {
		q.Set("user_id", p.UserID)
	}
	if p.Status != "" {
		q.Set("status", p.Status)
	}
	if p.From != "" {
		q.Set("from", p.From)
	}
	if p.To != "" {
		q.Set("to", p.To)
	}
	rawURL := c.transactionURL + "/internal/disputes?" + q.Encode()

	var result AdminDisputeListResult
	if err := c.doGet(ctx, rawURL, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// AdminGetDispute calls GET /internal/disputes/:id on transaction-service.
func (c *InternalClient) AdminGetDispute(ctx context.Context, id string) (interface{}, error) {
	rawURL := c.transactionURL + "/internal/disputes/" + url.PathEscape(id)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("X-Internal-Token", c.token)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", rawURL, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body %s: %w", rawURL, err)
	}
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("not found: %s", id)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: status %d: %s", rawURL, resp.StatusCode, truncate(body, 200))
	}

	var wrapper struct {
		Data interface{} `json:"data"`
	}
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return nil, fmt.Errorf("decode response %s: %w", rawURL, err)
	}
	return wrapper.Data, nil
}

// AdminResolveDispute calls POST /internal/disputes/:id/resolve on transaction-service.
// Returns ErrDisputeAlreadyResolved on HTTP 409.
func (c *InternalClient) AdminResolveDispute(ctx context.Context, adminID, id, resolutionNotes string, refund *AdminDisputeRefundInput) (map[string]interface{}, error) {
	rawURL := c.transactionURL + "/internal/disputes/" + url.PathEscape(id) + "/resolve"
	body := map[string]interface{}{
		"resolution_notes": resolutionNotes,
		"admin_id":         adminID,
	}
	if refund != nil {
		body["refund"] = refund
	}

	var result map[string]interface{}
	if err := c.doMutateWithDisputeConflict(ctx, http.MethodPost, rawURL, adminID, body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// -----------------------------------------------------------------------
// doMutateWithOrderConflict / doMutateWithDisputeConflict
// -----------------------------------------------------------------------

// doMutateWithOrderConflict is like doMutate but maps HTTP 409 to ErrOrderStateConflict.
func (c *InternalClient) doMutateWithOrderConflict(ctx context.Context, method, rawURL, adminID string, body any, dest any) error {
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
	req.Header.Set("X-Admin-Id", adminID)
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

	if resp.StatusCode == http.StatusConflict {
		return fmt.Errorf("%w: %s %s: %s", ErrOrderStateConflict, method, rawURL, truncate(respBody, 200))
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

// -----------------------------------------------------------------------
// Transaction-service — report aggregate endpoints (M6 task 07)
// -----------------------------------------------------------------------

// ReportSalesAggregateParams holds query parameters for GET /internal/reports/sales-aggregate.
type ReportSalesAggregateParams struct {
	From        time.Time
	To          time.Time
	Granularity string  // day | week | month
	VendorID    string  // optional
	ProductIDs  []string // optional; comma-joined on the wire
}

// SalesAggregateResponse mirrors the raw JSON returned by transaction-service.
// Admin-service enriches product/vendor names after receiving this.
type SalesAggregateResponse struct {
	Summary struct {
		TotalRevenue      float64 `json:"total_revenue"`
		TotalOrders       int64   `json:"total_orders"`
		AverageOrderValue float64 `json:"average_order_value"`
		UniqueCustomers   int64   `json:"unique_customers"`
	} `json:"summary"`
	TimeSeries []struct {
		Bucket          string  `json:"bucket"`
		Revenue         float64 `json:"revenue"`
		Orders          int64   `json:"orders"`
		UniqueCustomers int64   `json:"unique_customers"`
	} `json:"time_series"`
	TopProducts []struct {
		ProductID string  `json:"product_id"`
		UnitsSold int64   `json:"units_sold"`
		Revenue   float64 `json:"revenue"`
	} `json:"top_products"`
	TopVendors []struct {
		VendorID string  `json:"vendor_id"`
		Revenue  float64 `json:"revenue"`
		Orders   int64   `json:"orders"`
	} `json:"top_vendors"`
}

// OrdersAggregateResponse mirrors the raw JSON returned by transaction-service.
type OrdersAggregateResponse struct {
	ByStatus []struct {
		Status     string  `json:"status"`
		Count      int64   `json:"count"`
		Percentage float64 `json:"percentage"`
	} `json:"by_status"`
	FulfillmentAvgHours float64 `json:"fulfillment_avg_hours"`
	CancellationRate    float64 `json:"cancellation_rate"`
	ReturnRate          float64 `json:"return_rate"`
	TimeSeries          []struct {
		Bucket    string `json:"bucket"`
		Created   int64  `json:"created"`
		Completed int64  `json:"completed"`
		Cancelled int64  `json:"cancelled"`
	} `json:"time_series"`
}

// FinancialAggregateResponse mirrors the raw JSON returned by transaction-service.
type FinancialAggregateResponse struct {
	GMV             float64 `json:"gmv"`
	CommissionFees  float64 `json:"commission_fees"`
	PaymentFees     float64 `json:"payment_fees"`
	PromotionCosts  float64 `json:"promotion_costs"`
	NetRevenue      float64 `json:"net_revenue"`
	PayoutsPending  struct {
		Count  int64   `json:"count"`
		Amount float64 `json:"amount"`
	} `json:"payouts_pending"`
	PayoutsCompleted struct {
		Count  int64   `json:"count"`
		Amount float64 `json:"amount"`
	} `json:"payouts_completed"`
	RefundAmount float64 `json:"refund_amount"`
	RefundCount  int64   `json:"refund_count"`
}

// GetSalesAggregate calls GET /internal/reports/sales-aggregate on transaction-service.
func (c *InternalClient) GetSalesAggregate(ctx context.Context, p ReportSalesAggregateParams) (*SalesAggregateResponse, error) {
	q := url.Values{}
	q.Set("from", p.From.UTC().Format(time.RFC3339))
	q.Set("to", p.To.UTC().Format(time.RFC3339))
	if p.Granularity != "" {
		q.Set("granularity", p.Granularity)
	}
	if p.VendorID != "" {
		q.Set("vendor_id", p.VendorID)
	}
	if len(p.ProductIDs) > 0 {
		q.Set("product_ids", strings.Join(p.ProductIDs, ","))
	}
	rawURL := c.transactionURL + "/internal/reports/sales-aggregate?" + q.Encode()

	var result SalesAggregateResponse
	if err := c.doGet(ctx, rawURL, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetOrdersAggregate calls GET /internal/reports/orders-aggregate on transaction-service.
func (c *InternalClient) GetOrdersAggregate(ctx context.Context, from, to time.Time, granularity, vendorID string) (*OrdersAggregateResponse, error) {
	q := url.Values{}
	q.Set("from", from.UTC().Format(time.RFC3339))
	q.Set("to", to.UTC().Format(time.RFC3339))
	if granularity != "" {
		q.Set("granularity", granularity)
	}
	if vendorID != "" {
		q.Set("vendor_id", vendorID)
	}
	rawURL := c.transactionURL + "/internal/reports/orders-aggregate?" + q.Encode()

	var result OrdersAggregateResponse
	if err := c.doGet(ctx, rawURL, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetFinancialAggregate calls GET /internal/reports/financial-aggregate on transaction-service.
func (c *InternalClient) GetFinancialAggregate(ctx context.Context, from, to time.Time, vendorID string) (*FinancialAggregateResponse, error) {
	q := url.Values{}
	q.Set("from", from.UTC().Format(time.RFC3339))
	q.Set("to", to.UTC().Format(time.RFC3339))
	if vendorID != "" {
		q.Set("vendor_id", vendorID)
	}
	rawURL := c.transactionURL + "/internal/reports/financial-aggregate?" + q.Encode()

	var result FinancialAggregateResponse
	if err := c.doGet(ctx, rawURL, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// -----------------------------------------------------------------------
// Product-service — category resolution for report enrichment (M6 task 07)
// -----------------------------------------------------------------------

// ProductCategoryItem mirrors the minimal product shape used for category resolution.
type ProductCategoryItem struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	CategoryID *string `json:"category_id"`
}

// GetProductsByIDs resolves product names/category IDs for a list of product UUIDs.
// Endpoint: GET /internal/products/batch?ids=uuid,uuid,...
// product-service wraps the payload in {"success":true,"data":{"products":[...]}}.
// If product-service does not support this endpoint yet, returns empty slice — caller must handle.
func (c *InternalClient) GetProductsByIDs(ctx context.Context, ids []string) ([]ProductCategoryItem, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rawURL := c.productURL + "/internal/products/batch?ids=" + url.QueryEscape(strings.Join(ids, ","))

	var wrapper successWrapper[struct {
		Products []ProductCategoryItem `json:"products"`
	}]
	if err := c.doGet(ctx, rawURL, &wrapper); err != nil {
		// Non-fatal: enrichment failure degrades gracefully (names stay empty).
		return nil, err
	}
	return wrapper.Data.Products, nil
}

// GetCategoryName resolves a category name by ID.
// Endpoint: GET /internal/categories/:id
// product-service wraps the payload in {"success":true,"data":{"id":...,"name":...}}.
func (c *InternalClient) GetCategoryName(ctx context.Context, categoryID string) (string, error) {
	rawURL := c.productURL + "/internal/categories/" + url.PathEscape(categoryID)
	var wrapper successWrapper[struct {
		Name string `json:"name"`
	}]
	if err := c.doGet(ctx, rawURL, &wrapper); err != nil {
		return "", err
	}
	return wrapper.Data.Name, nil
}

// -----------------------------------------------------------------------
// Task 08 — vendor performance, user cohort, coupon usage, retention cohort
// -----------------------------------------------------------------------

// VendorPerformanceRow mirrors one row from GET /internal/vendors/performance.
type VendorPerformanceRow struct {
	VendorID             string  `json:"vendor_id"`
	Name                 string  `json:"name"`
	AvgRating            float64 `json:"avg_rating"`
	AvgResponseTimeHours float64 `json:"avg_response_time_hours"` // always 0.0 until backing column exists
}

// VendorPerformancePagination mirrors the pagination block from vendor-service /performance.
type VendorPerformancePagination struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// VendorPerformanceResult is the envelope from GET /internal/vendors/performance.
type VendorPerformanceResult struct {
	Data       []VendorPerformanceRow      `json:"data"`
	Pagination VendorPerformancePagination `json:"pagination"`
}

// UserCohortActiveUsers mirrors the active_users block from GET /internal/users/cohort.
type UserCohortActiveUsers struct {
	DAU int64 `json:"dau"`
	WAU int64 `json:"wau"`
	MAU int64 `json:"mau"`
}

// UserCohortRegPoint mirrors one registration_series entry.
type UserCohortRegPoint struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

// UserCohortChannel mirrors one acquisition_channels entry.
type UserCohortChannel struct {
	Channel string `json:"channel"`
	Count   int64  `json:"count"`
}

// UserCohortSignupMonth mirrors one signup_months entry for cohort matrix enrichment.
type UserCohortSignupMonth struct {
	UserID      string `json:"user_id"`
	SignupMonth string `json:"signup_month"` // YYYY-MM
}

// UserCohortResult is the full payload from GET /internal/users/cohort.
type UserCohortResult struct {
	RegistrationSeries  []UserCohortRegPoint    `json:"registration_series"`
	ActiveUsers         UserCohortActiveUsers   `json:"active_users"`
	AcquisitionChannels []UserCohortChannel     `json:"acquisition_channels"`
	SignupMonths        []UserCohortSignupMonth  `json:"signup_months"`
}

// CouponUsageRow mirrors one row from GET /internal/coupons/usage-aggregate.
type CouponUsageRow struct {
	CouponID          string  `json:"coupon_id"`
	Code              string  `json:"code"`
	Name              string  `json:"name"`
	Redemptions       int64   `json:"redemptions"`
	DiscountTotal     float64 `json:"discount_total"`
	AttributedRevenue float64 `json:"attributed_revenue"`
}

// CouponUsageAggregateResult is the envelope from GET /internal/coupons/usage-aggregate.
type CouponUsageAggregateResult struct {
	Coupons []CouponUsageRow `json:"coupons"`
}

// UserOrderMonths mirrors one entry from GET /internal/orders/retention-cohort.
type UserOrderMonths struct {
	UserID      string   `json:"user_id"`
	OrderMonths []string `json:"order_months"` // YYYY-MM
}

// RetentionCohortResult is the envelope from GET /internal/orders/retention-cohort.
type RetentionCohortResult struct {
	Users []UserOrderMonths `json:"users"`
}

// FetchVendorPerformance calls GET /internal/vendors/performance on vendor-service.
// vendor-service wraps the payload in {"success":true,"data":{...}}.
func (c *InternalClient) FetchVendorPerformance(ctx context.Context, from, to time.Time, page, limit int, sort, order string) (*VendorPerformanceResult, error) {
	q := url.Values{}
	q.Set("from", from.UTC().Format(time.RFC3339))
	q.Set("to", to.UTC().Format(time.RFC3339))
	q.Set("page", strconv.Itoa(page))
	q.Set("limit", strconv.Itoa(limit))
	if sort != "" {
		q.Set("sort", sort)
	}
	if order != "" {
		q.Set("order", order)
	}
	rawURL := c.vendorURL + "/internal/vendors/performance?" + q.Encode()

	var wrapper successWrapper[VendorPerformanceResult]
	if err := c.doGet(ctx, rawURL, &wrapper); err != nil {
		return nil, err
	}
	return &wrapper.Data, nil
}

// FetchUserCohort calls GET /internal/users/cohort on user-service.
// user-service wraps the payload in {"success":true,"data":{...}}.
func (c *InternalClient) FetchUserCohort(ctx context.Context, from, to time.Time) (*UserCohortResult, error) {
	q := url.Values{}
	q.Set("from", from.UTC().Format(time.RFC3339))
	q.Set("to", to.UTC().Format(time.RFC3339))
	rawURL := c.userURL + "/internal/users/cohort?" + q.Encode()

	var wrapper successWrapper[UserCohortResult]
	if err := c.doGet(ctx, rawURL, &wrapper); err != nil {
		return nil, err
	}
	return &wrapper.Data, nil
}

// FetchCouponUsageAggregate calls GET /internal/coupons/usage-aggregate on transaction-service.
// transaction-service returns the payload directly (no wrapper).
func (c *InternalClient) FetchCouponUsageAggregate(ctx context.Context, from, to time.Time) (*CouponUsageAggregateResult, error) {
	q := url.Values{}
	q.Set("from", from.UTC().Format(time.RFC3339))
	q.Set("to", to.UTC().Format(time.RFC3339))
	rawURL := c.transactionURL + "/internal/coupons/usage-aggregate?" + q.Encode()

	var result CouponUsageAggregateResult
	if err := c.doGet(ctx, rawURL, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// FetchOrderRetentionCohort calls GET /internal/orders/retention-cohort on transaction-service.
// transaction-service returns the payload directly (no wrapper).
func (c *InternalClient) FetchOrderRetentionCohort(ctx context.Context, from, to time.Time) (*RetentionCohortResult, error) {
	q := url.Values{}
	q.Set("from", from.UTC().Format(time.RFC3339))
	q.Set("to", to.UTC().Format(time.RFC3339))
	rawURL := c.transactionURL + "/internal/orders/retention-cohort?" + q.Encode()

	var result RetentionCohortResult
	if err := c.doGet(ctx, rawURL, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetVendorNamesByIDs resolves vendor names for a list of vendor UUIDs.
// Endpoint: GET /internal/vendors/names?ids=uuid,uuid,...
// vendor-service wraps the payload in {"success":true,"data":{"names":{vendorID:name,...}}}.
func (c *InternalClient) GetVendorNamesByIDs(ctx context.Context, ids []string) (map[string]string, error) {
	if len(ids) == 0 {
		return map[string]string{}, nil
	}
	rawURL := c.vendorURL + "/internal/vendors/names?ids=" + url.QueryEscape(strings.Join(ids, ","))

	var wrapper successWrapper[struct {
		Names map[string]string `json:"names"`
	}]
	if err := c.doGet(ctx, rawURL, &wrapper); err != nil {
		return nil, err
	}
	if wrapper.Data.Names == nil {
		return map[string]string{}, nil
	}
	return wrapper.Data.Names, nil
}

// doMutateWithDisputeConflict is like doMutate but maps HTTP 409 to ErrDisputeAlreadyResolved.
func (c *InternalClient) doMutateWithDisputeConflict(ctx context.Context, method, rawURL, adminID string, body any, dest any) error {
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
	req.Header.Set("X-Admin-Id", adminID)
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

	if resp.StatusCode == http.StatusConflict {
		return fmt.Errorf("%w: %s %s: %s", ErrDisputeAlreadyResolved, method, rawURL, truncate(respBody, 200))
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
