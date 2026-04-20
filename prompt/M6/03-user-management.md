# Task 03 — User Management

## Endpoints (admin-service proxies user-service)
| Method | Path | Permission |
|---|---|---|
| GET | /api/v1/admin/users | users.view |
| GET | /api/v1/admin/users/:id | users.view |
| PUT | /api/v1/admin/users/:id | users.update |
| POST | /api/v1/admin/users/:id/ban | users.ban |
| POST | /api/v1/admin/users/:id/unban | users.ban |

## Query params (list)
- page, limit, search (name/email), role, status, sort, order

## Response (list item)
id, name, email, role, status, registered_at, last_active_at, order_count

`order_count` joined from transaction-service `/internal/orders/count-by-user`.

## user-service additions
- `GET /internal/users` (list with filters, pagination)
- `GET /internal/users/:id/full` (profile + addresses + activity log)
- `POST /internal/users/:id/ban` { reason } — sets status=banned, banned_at, banned_reason
- `POST /internal/users/:id/unban`

## Audit
- Every ban/unban/update logs to `admin_audit_logs` with payload diff

## Acceptance
- Banned user cannot login (auth-service must check status field)
- Unban restores access
- Audit log entries visible via direct DB query
