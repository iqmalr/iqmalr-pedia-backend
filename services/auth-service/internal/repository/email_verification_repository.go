package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/domain"
	"gorm.io/gorm"
)

type EmailVerificationRepository struct {
	db *gorm.DB
}

func NewEmailVerificationRepository(db *gorm.DB) *EmailVerificationRepository {
	return &EmailVerificationRepository{db: db}
}

func (r *EmailVerificationRepository) Create(ctx context.Context, t *domain.EmailVerificationToken) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *EmailVerificationRepository) GetByTokenHash(ctx context.Context, tokenHash string) (*domain.EmailVerificationToken, error) {
	var t domain.EmailVerificationToken
	err := r.db.WithContext(ctx).
		Where("token_hash = ? AND used_at IS NULL", tokenHash).
		First(&t).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *EmailVerificationRepository) MarkUsed(ctx context.Context, id uuid.UUID, ipAddress *string) error {
	return r.db.WithContext(ctx).Model(&domain.EmailVerificationToken{}).Where("id = ?", id).Updates(map[string]interface{}{
		"used_at":           time.Now(),
		"used_ip_address": ipAddress,
	}).Error
}

func (r *EmailVerificationRepository) DeleteByUserID(ctx context.Context, userID uuid.UUID) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&domain.EmailVerificationToken{}).Error
}

func (r *EmailVerificationRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&domain.EmailVerificationToken{}).Error
}
