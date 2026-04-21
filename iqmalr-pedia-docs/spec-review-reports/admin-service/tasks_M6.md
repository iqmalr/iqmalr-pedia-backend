# Spec Review Tasks — admin-service / M6

**Prepared by:** @project-manager
**Requested by:** @orchestrator
**Assigned to:** @spec-reviewer
**Service:** `admin-service`
**Milestone:** `M6 — Admin & Reporting`
**Status:** PENDING REVIEW

---

## ⚠️ Clarification Needed

The following spec documents do **not exist** in the repository and were not found after searching `iqmalr-pedia-docs/api-contracts/` and `iqmalr-pedia-docs/database-schema/`:

| Missing Document | Expected Path | Impact |
|---|---|---|
| admin-service API contract | `iqmalr-pedia-docs/api-contracts/<N>-admin-service-api.md` | No formal contract to diff implementation against; task specs in `prompt/M6/` serve as substitute |
| admin-service DB schema | `iqmalr-pedia-docs/database-schema/<N>-admin-database.md` | DB tables defined only in task spec `prompt/M6/01-admin-service-bootstrap.md`; no canonical schema doc |

**Decision for this review:** The 10 task files under `prompt/M6/` are treated as the authoritative specification for endpoints, permissions, payloads, and schema — consistent with how the implementer was briefed. The PRD (`M6-admin-reporting.md`) supplements with feature requirements and acceptance criteria.

---

## 1. Documents to Read

| Document | Path |
|---|---|
| Architecture Overview | `iqmalr-pedia-docs/00-architecture-overview.md` |
| M6 PRD | `iqmalr-pedia-docs/prd-milestones/M6-admin-reporting.md` |
| M6 Task Overview | `prompt/M6/00-overview.md` |
| Task 01 — Bootstrap | `prompt/M6/01-admin-service-bootstrap.md` |
| Task 02 — Dashboard & Metrics | `prompt/M6/02-dashboard-and-metrics.md` |
| Task 03 — User Management | `prompt/M6/03-user-management.md` |
| Task 04 — Vendor Management | `prompt/M6/04-vendor-management.md` |
| Task 05 — Product Moderation | `prompt/M6/05-product-moderation.md` |
| Task 06 — Order Management | `prompt/M6/06-order-management.md` |
| Task 07 — Sales & Financial Reports | `prompt/M6/07-reports-sales-financial.md` |
| Task 08 — Vendor & Customer Reports | `prompt/M6/08-reports-vendor-customer.md` |
| Task 09 — Export & Cache Layer | `prompt/M6/09-export-and-caching.md` |
| Task 10 — Admin Users & RBAC | `prompt/M6/10-admin-users-and-rbac.md` |
| Project Conventions | `CLAUDE.md` |
| Implementation (routes) | `services/admin-service/internal/handler/routes.go` |
| Implementation (service dir) | `services/admin-service/` |

---

## 2. API Endpoints to Review

All endpoints are taken from the task spec files. Cross-reference against `services/admin-service/internal/handler/routes.go`.

### 2a — Auth & Health (Task 01)

| # | Method | Path | Permission | Notes |
|---|---|---|---|---|
| 1 | POST | `/api/v1/admin/auth/login` | Public (no auth) | Returns JWT; verify response shape and bcrypt validation |
| 2 | GET | `/health` | Public | Must return 200 `{"status":"ok"}` |
| 3 | GET | `/ready` | Public | Must return 503 when DB unreachable |

### 2b — Dashboard & Metrics (Task 02)

| # | Method | Path | Permission | Notes |
|---|---|---|---|---|
| 4 | GET | `/api/v1/admin/dashboard` | `dashboard.view` | Payload: today KPIs + trends + alerts_count; Redis cache TTL 60s |
| 5 | GET | `/api/v1/admin/metrics` | `dashboard.view` | Real-time, uncached |
| 6 | GET | `/api/v1/admin/alerts` | `dashboard.view` | Active alerts list |

### 2c — User Management (Task 03)

| # | Method | Path | Permission | Notes |
|---|---|---|---|---|
| 7 | GET | `/api/v1/admin/users` | `users.view` | Query params: page, limit, search, role, status, sort, order |
| 8 | GET | `/api/v1/admin/users/:id` | `users.view` | Response must include order_count from transaction-service |
| 9 | PUT | `/api/v1/admin/users/:id` | `users.update` | Audit log with payload diff |
| 10 | POST | `/api/v1/admin/users/:id/ban` | `users.ban` | Must set status=banned; audit logged |
| 11 | POST | `/api/v1/admin/users/:id/unban` | `users.ban` | Restores access; audit logged |

### 2d — Vendor Management (Task 04)

| # | Method | Path | Permission | Notes |
|---|---|---|---|---|
| 12 | GET | `/api/v1/admin/vendors` | `vendors.view` | List with joined product_count, total_sales |
| 13 | GET | `/api/v1/admin/vendors/pending` | `vendors.verify` | Only verification_status=pending |
| 14 | GET | `/api/v1/admin/vendors/:id` | `vendors.view` | Full vendor detail |
| 15 | PUT | `/api/v1/admin/vendors/:id` | `vendors.update` | Task spec notes this is intentionally omitted pending upstream — verify omission is documented |
| 16 | POST | `/api/v1/admin/vendors/:id/approve` | `vendors.verify` | Sets approved_at, approved_by_admin_id; emits `vendor.approved` |
| 17 | POST | `/api/v1/admin/vendors/:id/reject` | `vendors.verify` | Emits `vendor.rejected` with reason |
| 18 | POST | `/api/v1/admin/vendors/:id/suspend` | `vendors.suspend` | Emits `vendor.suspended` with reason |
| 19 | POST | `/api/v1/admin/vendors/:id/activate` | `vendors.suspend` | Restores vendor |
| 20 | PUT | `/api/v1/admin/vendors/:id/commission` | `vendors.update` | Updates commission rate |

### 2e — Product Moderation (Task 05)

| # | Method | Path | Permission | Notes |
|---|---|---|---|---|
| 21 | GET | `/api/v1/admin/products` | `products.view` | General product list |
| 22 | GET | `/api/v1/admin/products/moderation-queue` | `products.moderate` | Route must be registered BEFORE `/:id` |
| 23 | GET | `/api/v1/admin/products/:id` | `products.view` | Single product detail |
| 24 | POST | `/api/v1/admin/products/:id/approve` | `products.moderate` | Sets is_active=true, reindexes via event |
| 25 | POST | `/api/v1/admin/products/:id/reject` | `products.moderate` | With reason |
| 26 | POST | `/api/v1/admin/products/:id/request-changes` | `products.moderate` | With notes |
| 27 | POST | `/api/v1/admin/products/:id/takedown` | `products.moderate` | Sets is_active=false, emits `product.taken_down` |
| 28 | POST | `/api/v1/admin/products/:id/feature` | `products.update` | Sets is_featured flag |

### 2f — Order Management & Disputes (Task 06)

| # | Method | Path | Permission | Notes |
|---|---|---|---|---|
| 29 | GET | `/api/v1/admin/orders` | `orders.view` | Filters: status, payment_status, vendor_id, user_id, date range, order_number, min/max_amount |
| 30 | GET | `/api/v1/admin/orders/:id` | `orders.view` | Full order detail |
| 31 | PUT | `/api/v1/admin/orders/:id/status` | `orders.update` | Bypasses normal status guards; inserts history entry with changed_by_type=admin |
| 32 | POST | `/api/v1/admin/orders/:id/refund` | `orders.refund` | Triggers Stripe refund + sets payment_status=refunded |
| 33 | GET | `/api/v1/admin/disputes` | `disputes.view` | List disputes |
| 34 | GET | `/api/v1/admin/disputes/:id` | `disputes.view` | Dispute detail |
| 35 | POST | `/api/v1/admin/disputes/:id/resolve` | `disputes.resolve` | Closes dispute; optionally triggers refund |

### 2g — Sales & Financial Reports (Task 07)

| # | Method | Path | Permission | Notes |
|---|---|---|---|---|
| 36 | GET | `/api/v1/admin/reports/sales` | `reports.view` | Params: from, to (required), granularity, vendor_id, category_id, compare_previous |
| 37 | GET | `/api/v1/admin/reports/orders` | `reports.view` | Order status breakdown, fulfillment, cancellation rate |
| 38 | GET | `/api/v1/admin/reports/financial` | `reports.financial` | GMV, platform_revenue breakdown, payouts, refunds, net_revenue |

### 2h — Vendor, Customer & Promotion Reports (Task 08)

| # | Method | Path | Permission | Notes |
|---|---|---|---|---|
| 39 | GET | `/api/v1/admin/reports/vendors` | `reports.view` | Per-vendor row; sortable; 50/page |
| 40 | GET | `/api/v1/admin/reports/customers` | `reports.view` | Registrations, DAU/WAU/MAU, segments, CLV, cohort matrix |
| 41 | GET | `/api/v1/admin/reports/promotions` | `reports.view` | Per-coupon redemptions, ROI calculation |

### 2i — Export (Task 09)

| # | Method | Path | Permission | Notes |
|---|---|---|---|---|
| 42 | GET | `/api/v1/admin/reports/export` | `reports.view` (financial gate inside handler) | Params: type (sales|orders|financial|vendors|customers|promotions), format (csv|xlsx); streams response |

### 2j — Admin Users & RBAC (Task 10)

| # | Method | Path | Permission | Additional Guard | Notes |
|---|---|---|---|---|---|
| 43 | GET | `/api/v1/admin/admin-users` | `admin_users.view` | `super_admin` role | List admin users |
| 44 | POST | `/api/v1/admin/admin-users` | `admin_users.create` | `super_admin` role | Create admin user |
| 45 | GET | `/api/v1/admin/admin-users/:id` | `admin_users.view` | `super_admin` role | Get admin user detail |
| 46 | PUT | `/api/v1/admin/admin-users/:id` | `admin_users.update` | `super_admin` role | Update admin user |
| 47 | POST | `/api/v1/admin/admin-users/:id/reset-password` | `admin_users.update` | `super_admin` role | bcrypt cost 12; emits `admin.password_reset` |
| 48 | POST | `/api/v1/admin/admin-users/:id/deactivate` | `admin_users.update` | `super_admin` role | Deactivated user cannot login |
| 49 | GET | `/api/v1/admin/admin-users/:id/audit-log` | `admin_users.view` | `super_admin` role | Params: from, to, action, page, limit |
| 50 | GET | `/api/v1/admin/roles` | `admin_users.view` | `super_admin` role | Lists seeded roles |

**Total endpoints to review: 50**

---

## 3. PRD Requirements to Validate

| # | Requirement | Source |
|---|---|---|
| R-01 | Dashboard shows today's revenue, orders, new_users, new_vendors | PRD US-001, Task 02 |
| R-02 | Dashboard shows revenue trend (7d/30d), order volume trend, user growth trend | PRD US-001, Task 02 |
| R-03 | Dashboard shows alert counts: pending verifications, unresolved disputes, low stock products | PRD US-001, Task 02 |
| R-04 | Dashboard loads within 2 seconds on cached path | PRD §2.2, Task 02 |
| R-05 | Admin can list, view, edit, ban, and unban platform users | PRD US-002, Task 03 |
| R-06 | Ban operation sets status=banned; banned user cannot login (auth-service must enforce) | PRD US-002, Task 03 |
| R-07 | User list exposes: name, email, role, status, registered_at, last_active_at, order_count | PRD US-002, Task 03 |
| R-08 | Admin can list, approve, reject, suspend, and activate vendors | PRD US-003, Task 04 |
| R-09 | Pending vendor queue is filterable separately | PRD US-003, Task 04 |
| R-10 | Vendor approval sets approved_at and approved_by_admin_id | PRD US-003, Task 04 |
| R-11 | Vendor approve/reject/suspend emits RabbitMQ event to notification-service | PRD US-003, Task 04 |
| R-12 | Product moderation queue surfaces new_approval, reported, and policy_violation items | PRD US-004, Task 05 |
| R-13 | Admin can approve, reject, request changes, takedown, and feature products | PRD US-004, Task 05 |
| R-14 | Takedown sets is_active=false immediately and emits `product.taken_down` | PRD US-004, Task 05 |
| R-15 | Admin can filter orders by status, date, vendor_id, user_id, order_number, amount range | PRD US-005, Task 06 |
| R-16 | Admin can override order status with reason (bypasses normal state guards) | PRD US-005, Task 06 |
| R-17 | Admin can process refunds; Stripe refund triggered and payment_status=refunded set | PRD US-005, Task 06 |
| R-18 | Dispute resolution closes dispute and optionally triggers refund | PRD US-005, Task 06 |
| R-19 | Sales report covers: total_revenue, total_orders, AOV, by_category, top_products (10), top_vendors (10), time_series | PRD US-006, Task 07 |
| R-20 | Sales report supports compare_previous with delta percentages | PRD US-006, Task 07 |
| R-21 | Vendor report shows: total_sales, order_count, cancellation_rate, return_rate, avg_rating, fulfillment_time, commission_earned | PRD US-007, Task 08 |
| R-22 | Financial report shows GMV, commission_fees, payment_fees, promotion_costs, pending/completed payouts, refund totals, net_revenue | PRD US-008, Task 07 |
| R-23 | Customer report shows: new registrations, DAU/WAU/MAU, segments, repeat_purchase_rate, CLV, cohort retention matrix (6 months), acquisition channels | PRD US-009, Task 08 |
| R-24 | Promotion report shows per-coupon: redemptions, discount_total, attributed_revenue, ROI% | PRD US-009, Task 08 |
| R-25 | Export supports formats: csv and xlsx | PRD US-006 (export option), Task 09 |
| R-26 | Export streams response (Content-Disposition: attachment); no OOM for 50k rows | Task 09 |
| R-27 | Export is audit-logged with row_count and filters | Task 09 |
| R-28 | Super admin can create admin users and assign roles (super_admin, admin, moderator, finance, support) | PRD US-011, Task 10 |
| R-29 | Non-super-admin gets 403 on admin-user management endpoints | PRD US-011, Task 10 |
| R-30 | Deactivated admin cannot login | PRD US-011, Task 10 |
| R-31 | Password reset: bcrypt cost 12, min 12 chars, letter+digit+symbol; emits `admin.password_reset` event | PRD US-011, Task 10 |
| R-32 | Every mutating request (POST/PUT/DELETE) is recorded in admin_audit_logs | PRD §2.2 (100% audit), Task 01 |
| R-33 | Report generation completes < 30s for 90-day window | PRD §2.2, Task 07 |
| R-34 | Report cache uses Redis; TTL 3600s; bypass with ?nocache=1 (reports.financial permission required) | PRD §5.3, Task 07 |
| R-35 | Shipping reports are intentionally SKIPPED (no FedEx account — descoped per Task 00-overview) | Task 00-overview |

**Total PRD requirements to validate: 35**

---

## 4. Database Schema Items to Check

Tables are specified in `prompt/M6/01-admin-service-bootstrap.md`. No canonical schema doc exists (flagged above).

| # | Item | Expected | Notes |
|---|---|---|---|
| S-01 | Migration: `000001_init.up.sql` | Creates `admin_users`, `admin_roles`, `admin_audit_logs` | Verify `.up.sql` and `.down.sql` both exist |
| S-02 | Table: `admin_users` | Columns: id, email, password_hash, name, role, is_active, last_login_at, created_at, updated_at | Check nullable constraints and index on email |
| S-03 | Table: `admin_roles` | Columns: id, name, permissions JSONB, description | Verify JSONB type for permissions |
| S-04 | Table: `admin_audit_logs` | Columns: id, admin_id, action, resource_type, resource_id, payload JSONB, ip, user_agent, created_at | No updated_at (append-only) |
| S-05 | Seed: 5 roles in migration | super_admin, admin, moderator, finance, support with fixed UUIDs | Stable across environments |
| S-06 | Seed: super_admin user row | Created in Go by `SeedService.SeedSuperAdmin()` on startup — NOT in SQL | bcrypt must be in Go, not SQL |
| S-07 | Migration: `000002_order_dispute_permissions.up.sql` | Adds dispute-related permissions to roles | Verify `.down.sql` exists |
| S-08 | Migration: `000003_report_permissions.up.sql` | Adds reports.financial and reports.* permissions | Verify `.down.sql` exists |
| S-09 | Migration: `000004_admin_users_permissions.up.sql` | Adds admin_users.view / .create / .update permissions | Verify `.down.sql` exists |
| S-10 | Migration numbering | Sequential: 000001–000004 | No gaps; golang-migrate format |
| S-11 | Permission wildcard support | `users.*` matches `users.view`, `users.update`, `users.ban` — implemented in `HasPermission()` helper | Check edge case: `reports.*` must match `reports.financial` |
| S-12 | Role permission matrix matches Task 10 spec | super_admin:["*"], admin:[...], moderator:[...], finance:[...], support:[...] | Validate seeded JSON against task 10 matrix |

**Total schema items to check: 12**

---

## 5. Architecture Rules to Verify

| # | Rule | Where to Check |
|---|---|---|
| A-01 | No direct cross-service DB query — admin-service must call other services via internal REST only | All files in `internal/service/`, `internal/client/` |
| A-02 | Internal REST calls use `X-Internal-Token` shared secret header (env `INTERNAL_API_TOKEN`) | `internal/client/internal_client.go`, `pkg/middleware/require_internal.go` |
| A-03 | Dashboard data sourced from: transaction-service `/internal/orders/stats`, user-service `/internal/users/stats`, vendor-service `/internal/vendors/stats`, product-service `/internal/products/low-stock-count` | `internal/service/dashboard_service.go` |
| A-04 | Order management proxies transaction-service `/internal/orders/admin-list` and `/internal/orders/:id/admin-status-override` | `internal/service/order_admin_service.go` |
| A-05 | Dispute table is defined in transaction-service, not admin_db — admin-service reads/writes via internal REST | `internal/service/dispute_admin_service.go` |
| A-06 | RabbitMQ events emitted for: vendor.approved, vendor.rejected, vendor.suspended, product.taken_down, admin.password_reset | Verify producer calls exist in relevant service files |
| A-07 | Redis cache used for dashboard (TTL 60s) and reports (TTL 3600s) — no direct ClickHouse (deferred M8) | `internal/cache/`, `internal/service/dashboard_service.go`, `internal/service/report_service.go` |
| A-08 | admin-service operates on its own `admin_db`; does not share DB with other services | `config/config.go`, `pkg/database/database.go` |
| A-09 | Kong route covers `/api/v1/admin/*` — verify entry in `infrastructure/docker/kong/kong.yml` | `infrastructure/docker/kong/kong.yml` |
| A-10 | admin-service added to root `docker-compose.yml` | `docker-compose.yml` |
| A-11 | `admin_db` init script added to postgres initdb directory | `infrastructure/docker/postgres/docker-entrypoint-initdb.d/` |

**Total architecture rules to verify: 11**

---

## 6. Convention Checklist (CLAUDE.md)

| # | Convention | What to Check |
|---|---|---|
| C-01 | Folder structure matches `services/<name>/` pattern | Verify: `cmd/main.go`, `config/config.go`, `internal/{domain,dto,handler,repository,service,server}`, `migrations/`, `pkg/` all present |
| C-02 | No GORM AutoMigrate — golang-migrate SQL files only | `cmd/main.go` or `pkg/migrate/migrate.go`; no `db.AutoMigrate()` calls anywhere |
| C-03 | Service and repository interfaces defined | `internal/service/interfaces.go` and each `internal/repository/*.go` — verify `interface` declarations exist |
| C-04 | Migration file naming: `NNNNNN_description.up.sql` / `.down.sql` | Check all 8 migration files (000001–000004, up and down) |
| C-05 | File naming: `snake_case.go` | Spot check handler, service, repository files |
| C-06 | Struct/interface naming: `PascalCase` | Spot check domain structs in `internal/domain/` |
| C-07 | Config via struct only — no hardcoded values | `config/config.go`; grep for hardcoded ports, secrets, DB DSNs outside config |
| C-08 | Error handling follows auth/vendor-service pattern | `internal/handler/response.go` and all handlers — consistent HTTP status codes, no internal error leakage |
| C-09 | Dockerfile is multi-stage, alpine base, non-root user | `services/admin-service/Dockerfile` |
| C-10 | `.env.example` present with all required env vars | `services/admin-service/.env.example` — check INTERNAL_API_TOKEN, JWT_SECRET, DB_URL, REDIS_URL are listed |
| C-11 | Admin middleware uses `internal/middleware/` (internal package) AND `pkg/middleware/` (shared pkg) — both present per implementation | Verify no duplication in logic; understand which layer is authoritative |
| C-12 | Cache package defines interface `Cache` with Get/Set/Delete as specified in Task 09 | `internal/cache/cache.go` — verify interface matches spec exactly |
| C-13 | Export package exists with CSV streamer, XLSX streamer, streamer interface | `internal/export/` — verify `streamer.go` (interface), `csv_streamer.go`, `xlsx_streamer.go`, `columns.go` |
| C-14 | Commit messages use conventional commits format: `feat/fix/chore/refactor/docs/test` with `(scope)` | Git log on `feat/admin-reporting` branch |

**Total convention items to check: 14**

---

## 7. Acceptance Criteria for @spec-reviewer

Review is considered complete when:

- [ ] All 50 endpoints in section 2 are validated (registered in routes, handler exists, permission is correct)
- [ ] All 35 PRD requirements in section 3 are checked against implementation
- [ ] All 12 schema items in section 4 are verified (migrations exist, columns match, seed logic correct)
- [ ] All 11 architecture rules in section 5 are confirmed (no cross-DB, internal REST used, events emitted)
- [ ] All 14 convention items in section 6 are checked
- [ ] Missing API contract and DB schema doc gaps (flagged in Clarification Needed section) are noted in the review report
- [ ] Compliance report saved to `iqmalr-pedia-docs/spec-review-reports/admin-service/M6_<date>.md`
- [ ] Index at `iqmalr-pedia-docs/spec-review-reports/README.md` is updated

### Known Scope Decisions (do NOT flag as deviations)

The following items are intentionally out of scope per `prompt/M6/00-overview.md` — do not flag as failures:

| Item | Decision |
|---|---|
| Shipping reports | Skipped — no FedEx account; descoped in M6 |
| `PUT /api/v1/admin/vendors/:id` (generic update) | Omitted pending vendor-service upstream endpoint; documented in `routes.go` comments |
| ClickHouse analytics | Deferred to M8; Postgres + Redis used instead |
| Custom report builder / scheduled reports | Deferred to M8 |
| Admin frontend (Next.js :3002) | Backend tasks only; frontend out of scope |
