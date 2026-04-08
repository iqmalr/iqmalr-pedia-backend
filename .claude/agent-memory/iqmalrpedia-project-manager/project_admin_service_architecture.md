---
name: admin-service Architecture Pattern
description: admin-service is a thin BFF+reporting aggregator at port 8090 — it owns admin_db but reads all domain data via internal REST from other services
type: project
---

admin-service (port 8090, admin_db) is a thin BFF + reporting layer — no domain business logic moves into it. It aggregates from existing services via internal REST calls protected by `X-Internal-Token` header (env: `INTERNAL_API_TOKEN`).

**Why:** Keeps domain ownership in the originating services; admin-service only needs read aggregation and action proxying.

**How to apply:** When planning tasks for admin-service, always add corresponding `/internal/*` endpoint tasks on the upstream services (user-service, vendor-service, product-service, transaction-service). These are blocking dependencies.

**Internal endpoints required per upstream service (as of M6):**
- transaction-service: `/internal/orders/stats`, `/internal/orders/revenue-series`, `/internal/orders/admin-list`, `/internal/orders/:id/admin-status-override`, `/internal/orders/:id/refund`, `/internal/orders/count-by-user`, `/internal/disputes`, `/internal/disputes/:id/resolve`, `/internal/reports/sales-aggregate`, `/internal/coupons/usage-aggregate`
- user-service: `/internal/users/stats`, `/internal/users` (list), `/internal/users/:id/full`, `/internal/users/:id/ban`, `/internal/users/:id/unban`, `/internal/users/cohort`
- vendor-service: `/internal/vendors/stats`, `/internal/vendors/pending-count`, `/internal/vendors?status=pending`, `/internal/vendors/:id/documents`, `/internal/vendors/:id/approve`, `/internal/vendors/:id/reject`, `/internal/vendors/:id/suspend`, `/internal/vendors/:id/commission`, `/internal/vendors/performance`
- product-service: `/internal/products/low-stock-count`, `/internal/products/moderation`, `/internal/products/:id/moderate`, `/internal/products/:id/feature`

**admin_db tables:** admin_users, admin_roles (JSONB permissions), admin_audit_logs
**Migrations:** 000001–000004 (golang-migrate SQL, no AutoMigrate)
**Super admin user:** seeded in Go via SeedService.SeedSuperAdmin() — NOT in SQL (bcrypt must stay in Go)
**Roles seeded in SQL:** super_admin, admin, moderator, finance, support (fixed UUIDs for stability)
