package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// RequirePermission returns a middleware that checks whether the authenticated
// admin has the given permission. It reads the admin_permissions slice that
// RequireAdmin already stored in the gin context.
//
// Wildcard rules (matching task 10 spec):
//   - "*"         matches everything
//   - "prefix.*"  matches "prefix.anything"
//   - exact       matches only the literal string
func RequirePermission(perm string) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, exists := c.Get(CtxAdminPermissions)
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   gin.H{"code": "FORBIDDEN", "message": "Permission denied"},
			})
			return
		}
		permissions, ok := raw.([]string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   gin.H{"code": "FORBIDDEN", "message": "Permission denied"},
			})
			return
		}
		if !hasPermission(permissions, perm) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   gin.H{
					"code":    "FORBIDDEN",
					"message": "You do not have permission: " + perm,
				},
			})
			return
		}
		c.Next()
	}
}

// hasPermission checks whether the required permission is granted by any entry
// in the permissions slice. See task 10 spec for the wildcard rules.
func hasPermission(permissions []string, required string) bool {
	for _, p := range permissions {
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
