package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const HeaderInternalSecret = "X-Internal-Secret"

// InternalServiceAuth enforces a shared secret for service-to-service routes.
// If secret is empty, requests are allowed (local development only).
func InternalServiceAuth(secret string) gin.HandlerFunc {
	want := strings.TrimSpace(secret)
	return func(c *gin.Context) {
		if want == "" {
			c.Next()
			return
		}
		got := strings.TrimSpace(c.GetHeader(HeaderInternalSecret))
		if got != want {
			ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or missing internal service credentials")
			c.Abort()
			return
		}
		c.Next()
	}
}
