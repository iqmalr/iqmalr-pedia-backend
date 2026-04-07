---
name: Internal Stats Endpoints (M6 task 02)
description: Key facts about the /internal/* stats endpoints added to four services for admin-service consumption
type: project
---

M6 task 02 added internal stats endpoints to transaction-service, user-service, vendor-service, and product-service.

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

**How to apply:** When adding more internal stats endpoints, follow the same pattern: add repo method, create `internal_handler.go` in service's handler package, register on `/internal` group behind `RequireInternalToken`.
