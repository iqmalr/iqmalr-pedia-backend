---
name: Export & Cache Layer (M6 Task 09)
description: Key decisions from M6 task 09 — CSV/XLSX export endpoint, Cache interface extension, vendor list caching
type: project
---

M6 task 09 added the export endpoint, XLSX streaming, and vendor list caching.

**Why:** Admins need downloadable reports and vendor list caching to reduce upstream fan-out load.

**New files:**
- `admin-service/internal/export/streamer.go` — Streamer interface + XLSXTempFileThreshold=10_000
- `admin-service/internal/export/csv_streamer.go` — CSVStreamer (stdlib encoding/csv, streaming)
- `admin-service/internal/export/xlsx_streamer.go` — XLSXStreamer (excelize/v2, temp-file for >10k rows)
- `admin-service/internal/export/columns.go` — per-type row builders (SalesRows, OrdersRows, FinancialRows, VendorRows, CustomerRows, PromotionRows)
- `admin-service/internal/service/export_service.go` — ExportService interface + impl

**Modified files:**
- `cache/cache.go` — added DeleteByPrefix(ctx, pattern) to Cache interface
- `cache/redis_cache.go` — iterative SCAN+DEL impl (COUNT 100 batches)
- `cache/noop_cache.go` — no-op DeleteByPrefix
- `service/vendor_admin_service.go` — added cache field, vendorListCacheKey (sha1 of JSON-marshalled req), ListVendors cache check+set, invalidateVendorListCache called in all 5 mutations (warn-on-fail)
- `handler/report_handler.go` — GetReportExport handler; NewReportHandler now takes (ReportService, ExportService)
- `handler/routes.go` — GET /reports/export with reports.view guard
- `cmd/main.go` — exportSvc wired; appCache passed to NewVendorAdminService

**Cache key convention:**
- `admin:vendor:list:<sha1>` TTL 300s (key derived from JSON-marshalled ListVendorsRequest)

**Judgment calls:**
- `PromotionReportDTO.Coupons` field confirmed (not CouponRows) — field is `Coupons []PromotionCouponRowDTO`
- `VendorReportResponse.Data` field confirmed (not Rows) — PM task spec said "Rows" but actual DTO field is `Data`
- Customer cohort export: dynamic columns derived from max observed offset across all CohortRetention map values
- Financial export: single data row (not multi-row); all PayoutSummary/RefundSummary fields are flat columns
- Sales time-series rows omit unique_customers (not available at granularity level); summary block appended after blank row
- ExportService uses `canBypassCache=false` for financial exports (bypass is only for interactive use)
- Row count in audit payload counts non-blank rows minus 1 (header); multi-section reports may over-count header rows slightly — acceptable approximation

**Dependency added:** github.com/xuri/excelize/v2 v2.10.1

**Tests added (Task 09 completion):**
- `internal/service/export_service_test.go` — 24 tests: all 6 report types, audit log behavior, filename determinism, error propagation, cache bypass semantics, row count, format parity CSV vs XLSX, helper functions
- `internal/handler/export_handler_test.go` — 23 tests: type/format/from/to validation, financial permission gate (exact/wildcard/prefix), CSV content-type+disposition, XLSX content-type+disposition, upstream error 502, validation error 400, callerHasPermission helper (5 cases), empty rows
- `internal/cache/cache_test.go` — 21 tests: NoopCache (get/set/delete/deleteByPrefix all no-ops), Cache contract (get/set/delete/deleteByPrefix via stubCache), TTL storage per key convention (dashboard=60s, report=3600s, vendor-list=300s), cache invalidation, bypass pattern

**Upstream gaps (TODO(upstream)):**
- No /internal/coupons/usage-aggregate endpoint in promotion-service yet (FetchCouponUsageAggregate stub)
- No /internal/orders/retention-cohort endpoint in transaction-service yet (FetchOrderRetentionCohort stub)
- No /internal/users/cohort endpoint in user-service yet (FetchUserCohort stub)

**How to apply:** Pattern for future export types: add builder in columns.go, add case in export_service.go, extend validTypes map in handler. Tests use separate audit repos for report-svc and export-svc to avoid double-counting audit entries.
