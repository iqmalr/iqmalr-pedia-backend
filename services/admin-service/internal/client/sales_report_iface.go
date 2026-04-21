// Package client provides HTTP client wrappers for calling internal endpoints
// exposed by other IqmalrPedia services.
package client

import (
	"context"
	"time"
)

// SalesReportClient is the subset of InternalClient methods consumed by
// ReportService. Declaring it as an interface allows the service to be
// unit-tested with a mock without spinning up real upstream services.
//
// Methods are grouped by upstream service:
//   - transaction-service: GetSalesAggregate, GetOrdersAggregate,
//     GetFinancialAggregate, FetchCouponUsageAggregate, FetchOrderRetentionCohort
//   - product-service:     GetProductsByIDs
//   - vendor-service:      GetVendorNamesByIDs, FetchVendorPerformance
//   - user-service:        FetchUserCohort
type SalesReportClient interface {
	// ── transaction-service ────────────────────────────────────────────────

	// GetSalesAggregate calls GET /internal/reports/sales-aggregate.
	//
	// TODO(upstream): transaction-service does not yet expose this endpoint.
	// Expected path: GET /internal/reports/sales-aggregate?from=RFC3339&to=RFC3339
	//   &granularity=day|week|month&vendor_id=...&product_ids=uuid,uuid,...
	// Expected response: SalesAggregateResponse (no success wrapper).
	// Replace the stub in internal_client.go once the endpoint is implemented.
	GetSalesAggregate(ctx context.Context, p ReportSalesAggregateParams) (*SalesAggregateResponse, error)

	// GetOrdersAggregate calls GET /internal/reports/orders-aggregate.
	//
	// TODO(upstream): transaction-service does not yet expose this endpoint.
	// Expected path: GET /internal/reports/orders-aggregate?from=RFC3339&to=RFC3339
	//   &granularity=day|week|month&vendor_id=...
	// Expected response: OrdersAggregateResponse (no success wrapper).
	// Replace the stub in internal_client.go once the endpoint is implemented.
	GetOrdersAggregate(ctx context.Context, from, to time.Time, granularity, vendorID string) (*OrdersAggregateResponse, error)

	// GetFinancialAggregate calls GET /internal/reports/financial-aggregate.
	//
	// TODO(upstream): transaction-service does not yet expose this endpoint.
	// Expected path: GET /internal/reports/financial-aggregate?from=RFC3339&to=RFC3339
	//   &vendor_id=...
	// Expected response: FinancialAggregateResponse (no success wrapper).
	// Replace the stub in internal_client.go once the endpoint is implemented.
	GetFinancialAggregate(ctx context.Context, from, to time.Time, vendorID string) (*FinancialAggregateResponse, error)

	// FetchCouponUsageAggregate calls GET /internal/coupons/usage-aggregate.
	//
	// TODO(upstream): transaction-service does not yet expose this endpoint.
	// Expected path: GET /internal/coupons/usage-aggregate?from=RFC3339&to=RFC3339
	// Expected response: CouponUsageAggregateResult (no success wrapper).
	FetchCouponUsageAggregate(ctx context.Context, from, to time.Time) (*CouponUsageAggregateResult, error)

	// FetchOrderRetentionCohort calls GET /internal/orders/retention-cohort.
	//
	// TODO(upstream): transaction-service does not yet expose this endpoint.
	// Expected path: GET /internal/orders/retention-cohort?from=RFC3339&to=RFC3339
	// Expected response: RetentionCohortResult (no success wrapper).
	FetchOrderRetentionCohort(ctx context.Context, from, to time.Time) (*RetentionCohortResult, error)

	// ── product-service ────────────────────────────────────────────────────

	// GetProductsByIDs resolves product names for a list of product UUIDs.
	// Endpoint: GET /internal/products/batch?ids=uuid,uuid,...
	// product-service wraps the payload in {"success":true,"data":{"products":[...]}}.
	//
	// TODO(upstream): product-service does not yet expose GET /internal/products/batch.
	// On error admin-service degrades gracefully (product names stay empty).
	GetProductsByIDs(ctx context.Context, ids []string) ([]ProductCategoryItem, error)

	// ── vendor-service ─────────────────────────────────────────────────────

	// GetVendorNamesByIDs resolves vendor names for a list of vendor UUIDs.
	// Endpoint: GET /internal/vendors/names?ids=uuid,uuid,...
	// vendor-service wraps the payload in {"success":true,"data":{"names":{...}}}.
	//
	// TODO(upstream): vendor-service does not yet expose GET /internal/vendors/names.
	// On error admin-service degrades gracefully (vendor names stay empty).
	GetVendorNamesByIDs(ctx context.Context, ids []string) (map[string]string, error)

	// FetchVendorPerformance calls GET /internal/vendors/performance.
	// vendor-service wraps the payload in {"success":true,"data":{...}}.
	//
	// TODO(upstream): vendor-service does not yet expose GET /internal/vendors/performance.
	// Used by VendorReport fan-out (task 08) and is therefore included in this interface
	// to keep the mock surface minimal and self-contained.
	FetchVendorPerformance(ctx context.Context, from, to time.Time, page, limit int, sort, order string) (*VendorPerformanceResult, error)

	// ── user-service ───────────────────────────────────────────────────────

	// FetchUserCohort calls GET /internal/users/cohort on user-service.
	// user-service wraps the payload in {"success":true,"data":{...}}.
	//
	// TODO(upstream): user-service does not yet expose GET /internal/users/cohort.
	// Used by CustomerReport (task 08).
	FetchUserCohort(ctx context.Context, from, to time.Time) (*UserCohortResult, error)
}

// compile-time assertion: *InternalClient must satisfy SalesReportClient.
var _ SalesReportClient = (*InternalClient)(nil)
