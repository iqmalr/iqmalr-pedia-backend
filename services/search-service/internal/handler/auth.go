package handler

import (
	"net/http"
	"strings"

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

func parseBoolQuery(s string) *bool {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return nil
	}
	if s == "true" || s == "1" {
		b := true
		return &b
	}
	if s == "false" || s == "0" {
		b := false
		return &b
	}
	return nil
}
