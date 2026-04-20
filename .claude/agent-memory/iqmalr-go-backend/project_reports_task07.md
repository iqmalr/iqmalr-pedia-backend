---
name: Sales & Financial Reports (M6 Task 07)
description: Key decisions and patterns from M6 task 07 — sales, orders, and financial report endpoints
type: project
---

M6 task 07 implemented three report endpoints across transaction-service (aggregates) and admin-service (enrichment + caching).

**Why:** Admin needs sales, orders, and financial dashboards with time-series, top-N lists, and optional period-over-period comparison.

**Key decisions:**

- **category_id filter**: transaction-service has no category_id column on orders. Decision: accept `product_ids` as an optional filter instead. If caller passes `category_id`, return 400 with a message explaining the caller must resolve category→product_ids via product-service first. This is enforced at both the transaction-service handler AND the admin-service handler.
- **vendor tier**: vendor-service exposes no tier concept. `by_vendor_tier` returns `[]` with a TODO comment in `report_service.go`.
- **Revenue statuses**: `revenueStatuses = []string{"paid", "delivered", "completed"}` defined once in `report_repository.go`; used by all SQL queries.
- **net_revenue formula**: `commission_fees + payment_fees - promotion_costs - refunds.total_amount` — documented in a code comment in `report_repository.go` and `report_dto.go`.
- **Cache key**: `admin:report:<type>:<sha1hex>` — sha1 of sorted key=value pairs. TTL 3600s. Implemented in `report_service.go::cacheKey()`.
- **Cache bypass**: `nocache=1` is only honoured when `canBypassCache=true` (caller has `reports.financial` permission). `reports.view` does NOT grant bypass.
- **compare_previous**: fully implemented for sales (revenue+orders deltas). Orders report has a TODO for delta shape. Financial compare_previous fetches prior window but TODO note for DTO extension.
- **Enrichment**: product names via `GetProductsByIDs` (new client method, calls `/internal/products/batch`); vendor names via `GetVendorNamesByIDs` (new client method, calls `/internal/vendors/names`). Both degrade gracefully on upstream error (empty names).

**Migration numbering:**
- transaction-service: `000004_report_indexes` — composite indexes for vendor/created_at/status queries.
- admin-service: `000003_report_permissions` — `reports.view` + `reports.financial` added to admin and finance roles.

**New files:**
- `transaction-service/internal/repository/report_repository.go` — ReportRepository interface + impl
- `transaction-service/internal/handler/internal_report_handler.go` — 3 internal GET endpoints
- `transaction-service/migrations/000004_report_indexes.up/down.sql`
- `admin-service/internal/dto/report_dto.go` — all 3 report DTO shapes
- `admin-service/internal/service/report_service.go` — ReportService interface + impl
- `admin-service/internal/handler/report_handler.go` — 3 handler methods
- `admin-service/migrations/000003_report_permissions.up/down.sql`

**Modified files:**
- `transaction-service/internal/handler/routes.go` — added `internalReport *InternalReportHandler` param + 3 routes
- `transaction-service/cmd/main.go` — wires `NewReportRepository` + `NewInternalReportHandler`
- `admin-service/internal/client/internal_client.go` — 3 new client methods + enrichment methods + response types
- `admin-service/internal/handler/routes.go` — added `reportHandler *ReportHandler` param + 3 routes
- `admin-service/cmd/main.go` — wires `NewReportService` + `NewReportHandler`

**How to apply:** For future report types, add a method to ReportService interface and a new handler method; register in routes.go. Cache key convention: `admin:report:<type>:<hash>`.

**Interface refactor (task 07 revisit):**
- `reportService.internalClient` changed from `*client.InternalClient` to `client.SalesReportClient` interface.
- New file: `admin-service/internal/client/sales_report_iface.go` — `SalesReportClient` interface with 9 methods (all methods called by `reportService`); compile-time assertion `var _ SalesReportClient = (*InternalClient)(nil)`.
- `NewReportService` now accepts `client.SalesReportClient`; callers pass `*client.InternalClient` as before (no change to `cmd/main.go`).
- New file: `admin-service/internal/service/report_service_test.go` — 35 tests; `mockSalesReportClient` + `altSalesAggMock` + `altFinancialAggMock` for sequenced calls; reuses `mockAuditRepo` and `stubCache` from existing test files in package. All 121 service tests pass.
- Pattern: all "per-call-sequence" mocks embed `mockSalesReportClient` and override the specific method; use `errOnCall int` (`-1` = never error).
