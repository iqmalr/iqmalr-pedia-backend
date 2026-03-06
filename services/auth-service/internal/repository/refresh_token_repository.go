package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RefreshTokenRepository struct {
	pool *pgxpool.Pool
}

func NewRefreshTokenRepository(pool *pgxpool.Pool) *RefreshTokenRepository {
	return &RefreshTokenRepository{pool: pool}
}

func (r *RefreshTokenRepository) Create(ctx context.Context, rt *domain.RefreshToken) error {
	query := `
		INSERT INTO refresh_tokens (id, user_id, token_hash, device_name, device_type, ip_address, user_agent, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
	`
	_, err := r.pool.Exec(ctx, query,
		rt.ID, rt.UserID, rt.TokenHash, rt.DeviceName, rt.DeviceType, rt.IPAddress, rt.UserAgent, rt.ExpiresAt,
	)
	return err
}

func (r *RefreshTokenRepository) GetByTokenHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error) {
	query := `
		SELECT id, user_id, token_hash, device_name, device_type, ip_address, user_agent, expires_at, is_revoked, revoked_at, revoked_reason, created_at
		FROM refresh_tokens
		WHERE token_hash = $1 AND is_revoked = FALSE AND expires_at > NOW()
	`
	var rt domain.RefreshToken
	err := r.pool.QueryRow(ctx, query, tokenHash).Scan(
		&rt.ID, &rt.UserID, &rt.TokenHash, &rt.DeviceName, &rt.DeviceType, &rt.IPAddress, &rt.UserAgent,
		&rt.ExpiresAt, &rt.IsRevoked, &rt.RevokedAt, &rt.RevokedReason, &rt.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &rt, nil
}

func (r *RefreshTokenRepository) RevokeByID(ctx context.Context, id uuid.UUID, reason string) error {
	query := `UPDATE refresh_tokens SET is_revoked = TRUE, revoked_at = NOW(), revoked_reason = $2 WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id, reason)
	return err
}

func (r *RefreshTokenRepository) RevokeAllForUser(ctx context.Context, userID uuid.UUID, reason string) error {
	query := `UPDATE refresh_tokens SET is_revoked = TRUE, revoked_at = NOW(), revoked_reason = $2 WHERE user_id = $1`
	_, err := r.pool.Exec(ctx, query, userID, reason)
	return err
}
