---
name: Admin Service Bootstrap Decisions
description: Architectural decisions and gotchas from the admin-service M6 task 01 bootstrap
type: project
---

Admin-service (M6) was bootstrapped at `services/admin-service/` as a fully standalone service.

**Module path:** `github.com/iqmalr/iqmalr-pedia/admin-service` (set by auto-scaffolder, not the `-backend` variant used by transaction-service).

**Key decisions:**
- ADMIN_JWT_SECRET is separate from auth-service JWT secrets — never shared.
- Admin identities live in `admin_db`, fully separate from `auth_db`.
- `password_hash` is the correct column name (GORM tag `gorm:"column:password_hash"`). Migration uses `password_hash` NOT `password`.
- `admin_audit_logs.admin_id` is nullable (`*uuid.UUID`) to allow logging failed login attempts with no identity.
- Schema bootstrap uses **golang-migrate** (not GORM AutoMigrate). Runner is `pkg/migrate/migrate.go`; migration files in `migrations/`. `config.MigrateDSN()` returns the `postgres://` URL golang-migrate needs.
- The SQL migration seeds 5 roles with fixed UUIDs (`00000000-0000-0000-0000-00000000000[1-5]`). `role_seeder.go` was deleted — roles are no longer seeded in Go.
- Super-admin USER row is seeded in Go via `SeedService.SeedSuperAdmin()` on startup (bcrypt hashing stays in application code). The SQL migration does NOT insert the super_admin user.
- `AdminRoleRepository` interface has no `Create` method — it was removed when the Go seeder was deleted.
- Role permissions in migration match task 10 RBAC matrix exactly.

**Middleware split:** canonical middleware lives in `pkg/middleware/` (AdminUserRepoForMiddleware, AuditLogRepo interfaces in `interfaces.go`). An older `internal/middleware/` was also scaffolded by the auto-tool — it is unused dead code for now; do not consolidate unless refactoring.

**`go build ./...` and `go vet ./...` pass as of 2026-04-07 (after golang-migrate revert).**

**How to apply:** When adding new routes (tasks 02-10), mount them under the `protected` group in `handler/routes.go` which already has `RequireAdmin` + `AuditMiddleware`. Use `middleware.RequirePermission("perm.name")` inline for per-endpoint authorization.
