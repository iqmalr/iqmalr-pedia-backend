package jwt

import (
	"fmt"
	"strings"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type AccessClaims struct {
	jwtlib.RegisteredClaims
	Email string `json:"email"`
	Role  string `json:"role"`
}

func BearerToken(authHeader string) string {
	if authHeader == "" {
		return ""
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}

func ValidateAccessToken(tokenString string, secret []byte) (*AccessClaims, error) {
	token, err := jwtlib.ParseWithClaims(tokenString, &AccessClaims{}, func(token *jwtlib.Token) (interface{}, error) {
		return secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*AccessClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid access token")
	}
	return claims, nil
}

func SubjectUUID(c *AccessClaims) (uuid.UUID, error) {
	if c.Subject == "" {
		return uuid.Nil, fmt.Errorf("empty subject")
	}
	return uuid.Parse(c.Subject)
}
