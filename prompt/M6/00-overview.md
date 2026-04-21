# M6 — Admin & Reporting — Task Overview

Source PRD: `iqmalr-pedia-docs/prd-milestones/M6-admin-reporting.md`

## Constraint
**Shipping-service is SKIPPED** (no FedEx account). All shipping-related items
in M6 are descoped:
- ❌ Shipping reports (PRD §3.1)
- ❌ Shipping settings page (PRD US-010)
- ❌ Courier performance analytics
- Order data continues to expose `shipping_address` / `shipping_method` fields
  already stored by transaction-service — no live courier integration.

## Approach
M6 introduces a new **admin-service** (Go, port 8090) that aggregates data
from existing services via internal REST + read-only DB views. No new business
logic moves into admin-service — it is a thin BFF + reporting layer.

Frontend (Next.js admin app on :3002) is out of scope for these backend tasks.

## Task Files
1. `01-admin-service-bootstrap.md` — scaffold service, DB, RBAC, audit log
2. `02-dashboard-and-metrics.md` — KPIs, alerts, real-time metrics
3. `03-user-management.md` — list/get/update/ban
4. `04-vendor-management.md` — verify/approve/suspend
5. `05-product-moderation.md` — moderation queue + actions
6. `06-order-management.md` — admin view, status override, dispute hooks
7. `07-reports-sales-financial.md` — sales, financial, GMV
8. `08-reports-vendor-customer.md` — vendor performance, customer cohorts
9. `09-export-and-caching.md` — CSV/Excel export, Redis cache layer
10. `10-admin-users-and-rbac.md` — admin user CRUD, role/permission matrix

## Execution order
1 → (2,3,4,5,6 in parallel) → (7,8) → 9 → 10

## Out of scope (deferred to M8)
- ClickHouse analytics DB (use Postgres + Redis cache for now)
- Custom report builder
- Scheduled reports
- Advanced BI/ML
