package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/admin-service/pkg/jwt"
)

// RequireAdmin middleware validates JWT and attaches admin_id to context
func RequireAdmin(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header"})
			c.Abort()
			return
		}

		jwtMgr := jwt.NewManager(jwtSecret, 0) // expiry not used for validation
		claims, err := jwtMgr.ValidateToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		adminID, err := uuid.Parse(claims.AdminID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid admin id in token"})
			c.Abort()
			return
		}

		c.Set("admin_id", adminID)
		c.Set("admin_claims", claims)
		c.Next()
	}
}
