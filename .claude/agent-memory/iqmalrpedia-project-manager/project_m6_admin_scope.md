---
name: M6 Admin Service — Scope Decisions and Doc Gaps
description: Key scope constraints, intentional omissions, and missing spec docs discovered during M6 spec review task preparation
type: project
---

M6 admin-service (port 8090) canonical spec docs are now filed:
- API contract: `iqmalr-pedia-docs/api-contracts/13-admin-service-api.md` (47 endpoints)
- DB schema: `iqmalr-pedia-docs/database-schema/14-admin-database.md` (3 tables, 4 migrations)
- `01-database-schema-overview.md` updated to include admin_db in the service list

**Why:** Docs were previously missing; backfilled from routes.go + DTOs + migration files as source of truth.

**How to apply:** Use 13-admin-service-api.md and 14-admin-database.md as the source of truth for admin-service spec reviews and planning going forward. The prompt/M6/ task files remain useful for implementation rationale but the api-contracts/ and database-schema/ docs are now the canonical reference.

**Intentional scope omissions (do NOT plan or flag as missing):**
- Shipping reports — skipped (no FedEx account), documented in task 00-overview
- `PUT /api/v1/admin/vendors/:id` generic update — omitted pending upstream vendor-service endpoint; noted in routes.go comment
- ClickHouse analytics — deferred to M8; Postgres + Redis cache used instead
- Custom report builder / scheduled reports — deferred to M8
- Admin frontend (Next.js :3002) — backend tasks only for M6

**Key infra wiring tasks added by M6 (verify these in any infra review):**
- admin-service entry in root `docker-compose.yml`
- Kong route `/api/v1/admin/*` in `infrastructure/docker/kong/kong.yml`
- `admin_db` init script in `infrastructure/docker/postgres/docker-entrypoint-initdb.d/`
