package handler

// JWT middleware: auth-service hanya menerbitkan token; setiap layanan yang perlu
// identitas pengguna memverifikasi Bearer token dengan secret yang sama (JWT_ACCESS_SECRET).
// Kong di setup ini tidak mem-forward klaim ke upstream untuk product/search, jadi verifikasi
// tetap dilakukan di sini — sama konsepnya dengan vendor-service memakai pkg/jwt lokal.

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	appjwt "github.com/iqmalr/iqmalr-pedia/search-service/pkg/jwt"
)

const ctxUserID = "user_id"

func optionalUserMiddleware(secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		tok := appjwt.BearerToken(c.GetHeader("Authorization"))
		if tok == "" || len(secret) == 0 {
			c.Next()
			return
		}
		claims, err := appjwt.ValidateAccessToken(tok, secret)
		if err != nil {
			c.Next()
			return
		}
		uid, err := appjwt.SubjectUUID(claims)
		if err != nil {
			c.Next()
			return
		}
		c.Set(ctxUserID, uid)
		c.Next()
	}
}

func requireUserMiddleware(secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		tok := appjwt.BearerToken(c.GetHeader("Authorization"))
		if tok == "" {
			ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
			c.Abort()
			return
		}
		claims, err := appjwt.ValidateAccessToken(tok, secret)
		if err != nil {
			ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "invalid token")
			c.Abort()
			return
		}
		uid, err := appjwt.SubjectUUID(claims)
		if err != nil {
			ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "invalid token subject")
			c.Abort()
			return
		}
		c.Set(ctxUserID, uid)
		c.Next()
	}
}

func userIDFromContext(c *gin.Context) (uuid.UUID, bool) {
	v, ok := c.Get(ctxUserID)
	if !ok {
		return uuid.Nil, false
	}
	u, ok := v.(uuid.UUID)
	return u, ok
}
