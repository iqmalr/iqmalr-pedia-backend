---
name: Admin Users & RBAC
description: M6 task 10 — admin user CRUD, RBAC, HasPermission domain function, and test coverage for admin_user_service, admin_user_handler, and middleware
type: project
---

Task 10 was largely pre-implemented by prior tasks. The following was the state at start and what was added.

**Already present before task 10:**
- `internal/domain/admin_user.go`, `admin_role.go`, `admin_audit_log.go` — complete domain models
- `internal/repository/admin_user_repository.go`, `admin_role_repository.go`, `admin_audit_log_repository.go` — full GORM implementations
- `internal/service/admin_user_service.go` — all 6 methods (List, Get, Create, Update, ResetPassword, Deactivate, ListAuditLog) + password validators
- `internal/handler/admin_user_handler.go` (7 endpoints) + `admin_role_handler.go` (1 endpoint)
- Routes wired in `handler/routes.go` with `RequireRole("super_admin")` + `RequirePermission` guards
- Middleware: `pkg/middleware/require_role.go`, `require_permission.go` (hasPermission with wildcard support)
- Migration 000001 seeds all 5 built-in roles (super_admin, admin, moderator, finance, support) with correct permission matrices
- Migration 000004 adds explicit admin_users.* permissions to super_admin role

**Added in task 10:**
- `internal/domain/rbac.go` — `HasPermission(role AdminRole, required string) bool` domain helper matching task spec signature exactly
- `internal/domain/rbac_test.go` — 25 table-driven tests covering wildcard, exact, prefix, nil, role matrix spot-checks
- `internal/service/admin_user_service_test.go` — ~45 tests for all 6 service methods + validateStrongPassword + generateTempPassword
- `internal/handler/admin_user_handler_test.go` — ~35 tests for all 7 handler endpoints: happy path, 400 validation, 404 not-found, 500 internal, UUID parse errors
- `pkg/middleware/middleware_test.go` — ~25 tests for RequireRole, RequirePermission, hasPermission (internal), and combined role+permission gate

**Upstream gap:**
- Password reset event `admin.password_reset` to notification-service is stubbed with a TODO in `admin_user_service.go:ResetPassword`. Notification-service does not exist yet (⏳ Pending).

**Why:** All required acceptance criteria were satisfied by prior tasks. Task 10's contribution was the domain `HasPermission` helper and comprehensive test coverage.

**How to apply:** Migration numbering for admin-service is at 000004. Next migration would be 000005. The role permission matrix is seeded in 000001 and augmented by 000002–000004.
