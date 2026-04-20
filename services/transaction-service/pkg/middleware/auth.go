package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	appjwt "github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/jwt"
	appresponse "github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/response"
)

// Context keys for cart identity (user and/or guest session).
const (
	CtxUserID    = "cart_user_id"
	CtxSessionID = "cart_session_id"
	CtxRole      = "jwt_role"
)

// RequireCartIdentity ensures the request has either a valid Bearer user or X-Session-ID for guests.
// When Bearer is present and valid, user ID is set; session header is optional for logged-in users.
func RequireCartIdentity(jwtSecret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		tok := appjwt.BearerToken(c.GetHeader("Authorization"))
		if tok != "" && len(jwtSecret) > 0 {
			claims, err := appjwt.ValidateAccessToken(tok, jwtSecret)
			if err == nil {
				if uid, err := appjwt.SubjectUUID(claims); err == nil {
					c.Set(CtxUserID, uid)
					c.Set(CtxRole, strings.TrimSpace(claims.Role))
					c.Next()
					return
				}
			}
			appresponse.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired token", nil)
			c.Abort()
			return
		}
		sid := strings.TrimSpace(c.GetHeader("X-Session-ID"))
		if sid == "" {
			appresponse.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication or X-Session-ID required", nil)
			c.Abort()
			return
		}
		c.Set(CtxSessionID, sid)
		c.Next()
	}
}

// RequireUser ensures a valid Bearer token and sets user ID (used for merge and flows that need a user).
func RequireUser(jwtSecret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		tok := appjwt.BearerToken(c.GetHeader("Authorization"))
		if tok == "" {
			appresponse.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
			c.Abort()
			return
		}
		claims, err := appjwt.ValidateAccessToken(tok, jwtSecret)
		if err != nil {
			appresponse.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "invalid token", nil)
			c.Abort()
			return
		}
		uid, err := appjwt.SubjectUUID(claims)
		if err != nil {
			appresponse.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "invalid token subject", nil)
			c.Abort()
			return
		}
		c.Set(CtxUserID, uid)
		c.Set(CtxRole, strings.TrimSpace(claims.Role))
		c.Next()
	}
}

// AuthRequired is an alias for RequireUser (Bearer JWT only, no guest session).
func AuthRequired(jwtSecret []byte) gin.HandlerFunc {
	return RequireUser(jwtSecret)
}

// UserIDFromContext returns the authenticated user ID if middleware set it.
func UserIDFromContext(c *gin.Context) (uuid.UUID, bool) {
	v, ok := c.Get(CtxUserID)
	if !ok {
		return uuid.Nil, false
	}
	u, ok := v.(uuid.UUID)
	return u, ok
}

// SessionIDFromContext returns the guest session ID if set.
func SessionIDFromContext(c *gin.Context) (string, bool) {
	v, ok := c.Get(CtxSessionID)
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

// RoleFromContext returns the JWT role claim if RequireUser/RequireCartIdentity set it.
func RoleFromContext(c *gin.Context) string {
	v, ok := c.Get(CtxRole)
	if !ok {
		return ""
	}
	s, _ := v.(string)
	return s
}
