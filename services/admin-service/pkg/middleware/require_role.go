package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequireRole returns a middleware that enforces the authenticated admin has the
// given role name. It reads the CtxAdminRole value set by RequireAdmin.
//
// On mismatch the request is aborted with 403 and the same error envelope used
// by RequirePermission.
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, exists := c.Get(CtxAdminRole)
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   gin.H{"code": "FORBIDDEN", "message": "Permission denied"},
			})
			return
		}
		roleName, ok := raw.(string)
		if !ok || roleName != role {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"success": false,
				"error": gin.H{
					"code":    "FORBIDDEN",
					"message": "This action requires the role: " + role,
				},
			})
			return
		}
		c.Next()
	}
}
