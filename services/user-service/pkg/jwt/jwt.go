package jwt

import (
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

// AccessClaims for validating tokens issued by Auth Service.
type AccessClaims struct {
	jwt.RegisteredClaims
	Email string `json:"email"`
	Role  string `json:"role"`
}

// ValidateAccessToken parses and validates token, returns subject (user ID string).
func ValidateAccessToken(tokenString string, secret []byte) (subject string, err error) {
	token, err := jwt.ParseWithClaims(tokenString, &AccessClaims{}, func(token *jwt.Token) (interface{}, error) {
		return secret, nil
	})
	if err != nil {
		return "", err
	}
	claims, ok := token.Claims.(*AccessClaims)
	if !ok || !token.Valid {
		return "", fmt.Errorf("invalid token")
	}
	return claims.Subject, nil
}
