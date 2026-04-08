---
name: Internal Stats Endpoints & Dashboard Layer (M6 task 02)
description: /internal/* stats endpoints in 4 services + admin-service dashboard/metrics/alerts layer; DashboardClient interface; nocache bypass; dispute stub
type: project
---

M6 task 02 added internal stats endpoints to transaction-service, user-service, vendor-service, and product-service. The admin-service dashboard/metrics/alerts layer was also completed in this session.

**Why:** Admin-service (M6) needs to aggregate stats across services. These endpoints are protected by `X-Internal-Token` header middleware.

**Middleware:** `RequireInternalToken(token string)` in `pkg/middleware/require_internal.go` for all four services. Config key is `INTERNAL_API_TOKEN` in each service's config struct (`Internal.APIToken`).

**user-service quirk:** Already had `InternalConfig.ServiceSecret` (for `X-Internal-Secret` on existing `/internal/users/email/:email`). Added `APIToken` field alongside it. `RegisterRoutes` signature changed to accept both secrets plus `*UserInternalHandler`. Two separate route groups under `/internal` — one for `X-Internal-Secret`, one for `X-Internal-Token`.

**product-service active products:** No `is_active` boolean column. Use `status = 'active'` (enum `product_status`) with `deleted_at IS NULL` for GORM soft-delete.

**transaction-service order statuses:** No `OrderStatusPaid` constant — domain uses `PaymentStatus` for paid tracking. Active order statuses for revenue stats: confirmed, processing, shipped, delivered, completed. `paid_orders` uses `payment_status = 'paid'` FILTER clause.

**user-service active users:** `last_login_at` column added via migration `000003_add_last_login_at`. Column is nullable; `active_users` returns 0 until auth-service login events populate it.

**vendor-service approved_vendors:** Maps to `status = 'active'` (not a separate `approved` column; approval sets status to active).

**Migration numbering:**
- transaction-service: starts at 000001 (no prior migrations, uses AutoMigrate)
- user-service: 000003 (was at 000002)
- vendor-service: 000005 (was at 000004)
- product-service: 000007 (was at 000006)

**Admin-service dashboard layer (completed this session):**
- `internal/client/dashboard_iface.go` — `DashboardClient` interface covering 7 methods; `*InternalClient` satisfies it at compile time.
- `InternalClient.GetDisputePendingCount` is a STUB returning `(0, nil)`. Real endpoint `GET /internal/disputes/pending-count` is missing from transaction-service. TODO comment inside both `dashboard_iface.go` and `internal_client.go`.
- `dashboardService` uses `client.DashboardClient` interface (not concrete `*InternalClient`) — enables mock in tests.
- `DashboardService.GetDashboard` signature changed to `GetDashboard(ctx, bypassCache bool)`. Handler reads `?nocache=1` and passes `bypassCache=true`.
- Tests in `internal/service/dashboard_service_test.go` — 12 cases, all pass.

**How to apply:** When adding more internal stats endpoints, follow the same pattern: add repo method, create `internal_handler.go` in service's handler package, register on `/internal` group behind `RequireInternalToken`. When wiring dispute pending count, implement `GET /internal/disputes/pending-count` in transaction-service, remove the stub from `GetDisputePendingCount` in `internal_client.go`.
