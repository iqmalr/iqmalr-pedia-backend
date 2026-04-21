package domain

import "strings"

// HasPermission reports whether the given role grants the required permission.
//
// Wildcard rules (per task 10 spec):
//   - "*"        — matches any permission
//   - "prefix.*" — matches any permission with that prefix (e.g. "orders.*" matches "orders.refund")
//   - exact      — matches only the literal string
func HasPermission(role AdminRole, required string) bool {
	for _, p := range role.Permissions {
		if p == "*" || p == required {
			return true
		}
		if strings.HasSuffix(p, ".*") {
			prefix := strings.TrimSuffix(p, "*")
			if strings.HasPrefix(required, prefix) {
				return true
			}
		}
	}
	return false
}
