package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequireInternalToken validates that the request carries the shared
// X-Internal-Token header. This middleware is used by internal service-to-service
// endpoints that must not be reachable via the public Kong gateway.
//
// The constructor is registered here so future tasks can mount it on internal
// route groups. No routes use it in task 01.
func RequireInternalToken(token string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if token == "" {
			// If INTERNAL_API_TOKEN is not configured, deny all internal calls.
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"success": false,
				"error":   gin.H{"code": "INTERNAL_TOKEN_NOT_CONFIGURED", "message": "Internal API token not configured"},
			})
			return
		}
		if c.GetHeader("X-Internal-Token") != token {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   gin.H{"code": "INVALID_INTERNAL_TOKEN", "message": "Invalid or missing X-Internal-Token"},
			})
			return
		}
		c.Next()
	}
}
