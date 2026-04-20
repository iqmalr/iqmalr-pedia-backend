# Task 01 — Bootstrap admin-service

## Goal
Create `services/admin-service/` following the standard Go service layout used
by auth/vendor/transaction services. Port **8090**.

## Deliverables
- `cmd/main.go`, `config/config.go`, `internal/{domain,dto,handler,repository,service,server}`
- `pkg/database`, `pkg/jwt`, `pkg/middleware`, `pkg/migrate` (copy patterns from auth-service)
- `migrations/000001_init.up.sql`, `migrations/000001_init.down.sql`
- `Dockerfile` (multi-stage, alpine, non-root)
- `.env.example`, `.dockerignore`

## DB tables (admin_db)
- `admin_users` (id, email, password_hash, name, role, is_active, last_login_at, created_at, updated_at)
- `admin_roles` (id, name, permissions JSONB, description) — seed: super_admin, admin, moderator, finance, support
- `admin_audit_logs` (id, admin_id, action, resource_type, resource_id, payload JSONB, ip, user_agent, created_at)

Schema managed via golang-migrate SQL files (`migrations/000001_init.up.sql`).
Roles are seeded by the SQL migration with fixed UUIDs (stable across environments).
Only the super_admin USER row is seeded in Go via `SeedService.SeedSuperAdmin()` on startup — bcrypt hashing must stay in Go.

## Middleware
- `RequireAdmin(jwtSecret)` — JWT validation, loads admin_user, attaches to ctx
- `RequirePermission(perm string)` — checks role permissions array, supports wildcard `users.*`
- `AuditMiddleware` — automatically logs every mutating request (POST/PUT/DELETE) into `admin_audit_logs`

## Routes
- `POST /api/v1/admin/auth/login` — admin login (separate from customer auth)
- `GET /health`, `/ready`

## Wiring
- Add admin-service to root `docker-compose.yml`
- Add Kong route `infrastructure/docker/kong/kong.yml` for `/api/v1/admin/*`
- Add `admin_db` to `infrastructure/docker/postgres/docker-entrypoint-initdb.d/`

## Acceptance
- `go build ./...` clean
- `docker-compose up admin-service` starts and `/ready` returns 200
- Login endpoint returns JWT for seeded super_admin
- Audit log row created on any mutating call
