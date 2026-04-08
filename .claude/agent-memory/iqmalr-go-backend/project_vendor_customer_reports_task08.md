---
name: Vendor & Customer Reports (M6 Task 08)
description: Key decisions and patterns from M6 task 08 — vendor, customer, and promotion report endpoints
type: project
---

M6 task 08 added vendor, customer, and promotion report endpoints across all four services.

**Why:** Admin needs vendor performance, customer cohort retention, and promotion ROI dashboards.

**Migration state after task 08:**
- vendor-service: no new migration (no schema changes; GetPerformance queries existing columns only)
- user-service: no new migration (GetCohort queries existing user_profiles columns)
- transaction-service: no new migration (GetCouponUsageAggregate and GetRetentionCohort query existing tables)
- admin-service: no new migration (no new permissions needed; reports.view already covers the 3 new endpoints)

**Retention cohort cross-service split:**
- transaction-service `/internal/orders/retention-cohort?from&to` → `{users:[{user_id, order_months:[YYYY-MM,...]}]}`
- user-service `/internal/users/cohort?from&to` → includes `signup_months:[{user_id, signup_month}]` for last 6 months
- admin-service joins the two locally in `buildRetentionMatrix()` in `report_service.go`

**Key stubs / TODOs:**
- `avg_response_time_hours`: always 0.0 in vendor-service; no backing column
- `acquisition_channels`: stub in user-service; no `referrer` column; always `[{channel:"direct", count:total_users}]`
- customer `segments` (new/returning/vip): all count=0; requires efficient batch user order count query
- `repeat_purchase_rate`: 0.0; requires per-user order count aggregation
- `current_balance`: commission_earned - total_payouts (simple subtraction; no withdrawal reconciliation)

**active_users semantics (documented in code and DTO comment):**
- DAU = WAU = last_login_at within 7 days (not 1 day; 7d window is more meaningful proxy)
- MAU = last_login_at within 30 days

**Fan-out pattern (VendorReport):**
- `errgroup.WithContext` with 10s deadline
- 3 upstream calls per vendor (sales, orders, financial aggregates with vendor_id filter)
- Per-vendor errors are logged as warnings, not propagated (partial data is better than total failure)
- Protected by `sync.Mutex` for the shared `rows` slice

**ROI formula (enforced in report_service.go, NOT in transaction-service):**
- `roi_pct = (attributed_revenue - discount_total) / discount_total * 100`
- Guard: if discount_total == 0, roi_pct = 0.0

**New files:**
- `transaction-service/internal/handler/internal_cohort_handler.go` — 2 endpoints
- (all other additions were to existing files)

**Modified files:**
- `vendor-service/internal/repository/vendor_repository.go` — GetPerformance + VendorPerformanceRow/Filter types
- `vendor-service/internal/handler/internal_handler.go` — GetVendorPerformance handler + interface extension
- `vendor-service/internal/handler/routes.go` — /vendors/performance route
- `user-service/internal/repository/profile_repository.go` — GetCohort + cohort result types
- `user-service/internal/handler/internal_handler.go` — GetUserCohort handler + interface extension
- `user-service/internal/handler/routes.go` — /users/cohort route
- `transaction-service/internal/repository/report_repository.go` — GetCouponUsageAggregate + GetRetentionCohort + new types on ReportRepository interface
- `transaction-service/internal/handler/routes.go` — cohort handler param + 2 routes
- `transaction-service/cmd/main.go` — wire internalCohortHandler
- `admin-service/internal/client/internal_client.go` — 4 new client methods + 9 new response types
- `admin-service/internal/dto/report_dto.go` — VendorReport, CustomerReport, PromotionReport DTOs
- `admin-service/internal/service/report_service.go` — 3 new service methods + buildRetentionMatrix helper
- `admin-service/internal/handler/report_handler.go` — 3 new handler methods
- `admin-service/internal/handler/routes.go` — 3 new routes

**mockable client interface:** All three task-08 methods (`FetchVendorPerformance`, `FetchUserCohort`, `FetchCouponUsageAggregate`) are covered by the existing `SalesReportClient` interface in `sales_report_iface.go`. No new interface file was needed.

**Test coverage added (report_service_test.go, lines 800+):**
- VendorReport: 10 tests — happy path, pagination defaults/clamp/total-pages, validation, upstream fatal error, three degraded-upstream variants (sales/orders/financial), cache hit, empty list
- CustomerReport: 8 tests — happy path, cohort matrix spot-check, nil retention cohort degrades gracefully, CLV divide-by-zero guard, sales-agg failure, user-cohort fatal error, cache hit, validation
- buildRetentionMatrix: 6 unit tests — empty input, nil retention raw, all-ordered, single-user precision, multiple independent cohorts, invalid signup month format
- PromotionReport: 7 tests — happy path (ROI=900%, ROI=1900%), divide-by-zero guard, empty list, upstream error, cache hit, validation, negative ROI

All 37 tests PASS. `go build ./...` and `go vet ./...` clean.

**How to apply:** Retention matrix is in `buildRetentionMatrix()`. Cache key convention unchanged: `admin:report:<type>:<sha1>`.
