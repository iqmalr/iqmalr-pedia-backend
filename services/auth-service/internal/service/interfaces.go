package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/auth-service/pkg/jwt"
)

// UserRepository mendefinisikan operasi data user untuk keperluan testing/mock.
type UserRepository interface {
	Create(ctx context.Context, u *domain.User) error
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	GetByGoogleID(ctx context.Context, googleID string) (*domain.User, error)
	UpdateLastLogin(ctx context.Context, id uuid.UUID) error
	UpdateVerified(ctx context.Context, id uuid.UUID, verified bool) error
	UpdateGoogleID(ctx context.Context, userID uuid.UUID, googleID string) error
}

// EmailVerificationRepository untuk token verifikasi email.
type EmailVerificationRepository interface {
	Create(ctx context.Context, t *domain.EmailVerificationToken) error
	GetByTokenHash(ctx context.Context, tokenHash string) (*domain.EmailVerificationToken, error)
	MarkUsed(ctx context.Context, id uuid.UUID, ipAddress *string) error
	DeleteByUserID(ctx context.Context, userID uuid.UUID) error
	DeleteByID(ctx context.Context, id uuid.UUID) error
}

// RefreshTokenRepository mendefinisikan operasi refresh token untuk keperluan testing/mock.
type RefreshTokenRepository interface {
	Create(ctx context.Context, rt *domain.RefreshToken) error
	GetByTokenHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error)
	RevokeByID(ctx context.Context, id uuid.UUID, reason string) error
}

// JWTManager mendefinisikan operasi JWT (create/validate) untuk keperluan testing/mock.
type JWTManager interface {
	CreateAccessToken(userID uuid.UUID, email, role string) (string, time.Time, error)
	CreateRefreshToken(userID uuid.UUID) (string, time.Time, error)
	ValidateAccessToken(tokenString string) (*jwt.AccessClaims, error)
	ValidateRefreshToken(tokenString string) (*jwt.RefreshClaims, error)
	AccessExpirySeconds() int64
}
