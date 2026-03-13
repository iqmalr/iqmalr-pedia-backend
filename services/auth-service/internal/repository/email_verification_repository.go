package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type EmailVerificationRepository struct {
	pool *pgxpool.Pool
}

func NewEmailVerificationRepository(pool *pgxpool.Pool) *EmailVerificationRepository {
	return &EmailVerificationRepository{pool: pool}
}

func (r *EmailVerificationRepository) Create(ctx context.Context, t *domain.EmailVerificationToken) error {
	query := `
		INSERT INTO email_verification_tokens (id, user_id, token_hash, email, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
	`
	_, err := r.pool.Exec(ctx, query, t.ID, t.UserID, t.TokenHash, t.Email, t.ExpiresAt)
	return err
}

func (r *EmailVerificationRepository) GetByTokenHash(ctx context.Context, tokenHash string) (*domain.EmailVerificationToken, error) {
	query := `
		SELECT id, user_id, token_hash, email, expires_at, used_at, used_ip_address, created_at
		FROM email_verification_tokens
		WHERE token_hash = $1 AND used_at IS NULL
	`
	var t domain.EmailVerificationToken
	err := r.pool.QueryRow(ctx, query, tokenHash).Scan(
		&t.ID, &t.UserID, &t.TokenHash, &t.Email, &t.ExpiresAt, &t.UsedAt, &t.UsedIPAddress, &t.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *EmailVerificationRepository) MarkUsed(ctx context.Context, id uuid.UUID, ipAddress *string) error {
	query := `UPDATE email_verification_tokens SET used_at = $1, used_ip_address = $2 WHERE id = $3`
	_, err := r.pool.Exec(ctx, query, time.Now(), ipAddress, id)
	return err
}

func (r *EmailVerificationRepository) DeleteByUserID(ctx context.Context, userID uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM email_verification_tokens WHERE user_id = $1`, userID)
	return err
}

func (r *EmailVerificationRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM email_verification_tokens WHERE id = $1`, id)
	return err
}

// IsErrNoRows helps callers check for not found
func IsErrNoRows(err error) bool {
	return err != nil && (err == pgx.ErrNoRows)
}
