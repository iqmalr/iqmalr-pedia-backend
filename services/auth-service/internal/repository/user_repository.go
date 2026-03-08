package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) Create(ctx context.Context, u *domain.User) error {
	query := `
		INSERT INTO users (id, email, password, role, is_verified, is_active, full_name, google_id, login_count, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), NOW())
	`
	_, err := r.pool.Exec(ctx, query,
		u.ID, u.Email, u.PasswordHash, string(u.Role), u.IsVerified, u.IsActive, u.FullName, u.GoogleID, u.LoginCount,
	)
	return err
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := `
		SELECT id, email, password, role, is_verified, is_active, full_name, google_id, last_login_at, login_count, created_at, updated_at
		FROM users WHERE email = $1 AND deleted_at IS NULL
	`
	var u domain.User
	err := r.pool.QueryRow(ctx, query, email).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.IsVerified, &u.IsActive, &u.FullName, &u.GoogleID,
		&u.LastLoginAt, &u.LoginCount, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	query := `
		SELECT id, email, password, role, is_verified, is_active, full_name, google_id, last_login_at, login_count, created_at, updated_at
		FROM users WHERE id = $1 AND deleted_at IS NULL
	`
	var u domain.User
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.IsVerified, &u.IsActive, &u.FullName, &u.GoogleID,
		&u.LastLoginAt, &u.LoginCount, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE users SET last_login_at = NOW(), login_count = login_count + 1, updated_at = NOW() WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}

func (r *UserRepository) UpdateVerified(ctx context.Context, id uuid.UUID, verified bool) error {
	query := `UPDATE users SET is_verified = $1, updated_at = NOW() WHERE id = $2`
	_, err := r.pool.Exec(ctx, query, verified, id)
	return err
}

func (r *UserRepository) GetByGoogleID(ctx context.Context, googleID string) (*domain.User, error) {
	query := `
		SELECT id, email, password, role, is_verified, is_active, full_name, google_id, last_login_at, login_count, created_at, updated_at
		FROM users WHERE google_id = $1 AND deleted_at IS NULL
	`
	var u domain.User
	err := r.pool.QueryRow(ctx, query, googleID).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.IsVerified, &u.IsActive, &u.FullName, &u.GoogleID,
		&u.LastLoginAt, &u.LoginCount, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) UpdateGoogleID(ctx context.Context, userID uuid.UUID, googleID string) error {
	query := `UPDATE users SET google_id = $1, updated_at = NOW() WHERE id = $2`
	_, err := r.pool.Exec(ctx, query, googleID, userID)
	return err
}
