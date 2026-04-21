package middleware

import (
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	appjwt "github.com/iqmalr/iqmalr-pedia/vendor-service/pkg/jwt"
)

// RequireAuth validates the Bearer JWT and sets user_id, user_email, user_role in gin context.
func RequireAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := appjwt.BearerToken(c.GetHeader("Authorization"))
		if raw == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		claims, err := appjwt.ValidateAccessToken(raw, []byte(secret))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		userID, err := appjwt.SubjectUUID(claims)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid subject"})
			return
		}
		c.Set("user_id", userID)
		c.Set("user_email", claims.Email)
		c.Set("user_role", claims.Role)
		c.Next()
	}
}

// OptionalAuth tries to parse a Bearer JWT and sets user_id, user_email, user_role
// in the gin context if valid. If no token or invalid token, it continues without
// aborting — the handler can check for user_id presence to determine auth state.
func OptionalAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := appjwt.BearerToken(c.GetHeader("Authorization"))
		if raw == "" {
			c.Next()
			return
		}
		claims, err := appjwt.ValidateAccessToken(raw, []byte(secret))
		if err != nil {
			// Invalid token — continue as unauthenticated
			c.Next()
			return
		}
		userID, err := appjwt.SubjectUUID(claims)
		if err != nil {
			c.Next()
			return
		}
		c.Set("user_id", userID)
		c.Set("user_email", claims.Email)
		c.Set("user_role", claims.Role)
		c.Next()
	}
}

// RequireRole checks that user_role (set by RequireAuth) is one of the allowed roles.
// Returns 401 if the role is missing (unauthenticated), 403 if the role is present
// but not in the allowed list.
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("user_role")
		if role == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		if slices.Contains(roles, role) {
			c.Next()
			return
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
	}
}
