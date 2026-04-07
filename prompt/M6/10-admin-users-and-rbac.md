# Task 10 — Admin Users & RBAC

## Endpoints
| Method | Path | Permission |
|---|---|---|
| GET | /api/v1/admin/admin-users | admin_users.view |
| POST | /api/v1/admin/admin-users | admin_users.create |
| GET | /api/v1/admin/admin-users/:id | admin_users.view |
| PUT | /api/v1/admin/admin-users/:id | admin_users.update |
| POST | /api/v1/admin/admin-users/:id/reset-password | admin_users.update |
| POST | /api/v1/admin/admin-users/:id/deactivate | admin_users.update |
| GET | /api/v1/admin/admin-users/:id/audit-log | admin_users.view |
| GET | /api/v1/admin/roles | admin_users.view |

All require role = `super_admin`.

## Role permission matrix (seed in migration)
```
super_admin: ["*"]
admin:       ["users.*","vendors.*","products.*","orders.*","promotions.*","reports.view","settings.view","dashboard.view"]
moderator:   ["vendors.view","vendors.verify","products.view","products.moderate","orders.view","reports.view","dashboard.view"]
finance:     ["orders.view","reports.*","payouts.*","dashboard.view"]
support:     ["users.view","orders.view","orders.update","disputes.*","reports.view","dashboard.view"]
```

Wildcard expansion: `users.*` matches `users.view`, `users.update`, `users.ban`.

## Permission check helper
```go
func HasPermission(role Role, required string) bool {
    for _, p := range role.Permissions {
        if p == "*" || p == required { return true }
        if strings.HasSuffix(p, ".*") && strings.HasPrefix(required, strings.TrimSuffix(p, "*")) {
            return true
        }
    }
    return false
}
```

## Audit log endpoint
`GET /api/v1/admin/admin-users/:id/audit-log?from=&to=&action=&page=&limit=`
Returns paginated entries from `admin_audit_logs`.

## Password rules
- bcrypt cost 12
- Min 12 chars, must include letter+digit+symbol
- Reset triggers email via notification-service event `admin.password_reset`

## Acceptance
- Super admin can create admin user with any role
- Non-super-admin gets 403 on these endpoints
- Permission check correctly handles wildcards
- Deactivated admin cannot login
- Audit log query returns user-scoped entries
