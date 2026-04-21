package middleware

import (
	"github.com/gin-gonic/gin"
)

// RequireInternalToken enforces a shared secret for internal service-to-service routes.
// The caller must send the header X-Internal-Token with the configured token value.
// If token is empty the middleware is bypassed (local development convenience).
func RequireInternalToken(token string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if token == "" || c.GetHeader("X-Internal-Token") != token {
			c.AbortWithStatusJSON(401, gin.H{"error": "unauthorized"})
			return
		}
		c.Next()
	}
}
