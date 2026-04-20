package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"gorm.io/gorm"
)

// CouponRepository loads coupon rows for cart discount logic.
type CouponRepository struct {
	db *gorm.DB
}

// NewCouponRepository constructs a CouponRepository backed by GORM.
func NewCouponRepository(db *gorm.DB) *CouponRepository {
	return &CouponRepository{db: db}
}

// FindByCode returns a non-deleted coupon by exact code match.
func (r *CouponRepository) FindByCode(ctx context.Context, code string) (*domain.Coupon, error) {
	var c domain.Coupon
	err := r.db.WithContext(ctx).Where("code = ?", code).First(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// FindByID returns a coupon by primary key.
func (r *CouponRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Coupon, error) {
	var c domain.Coupon
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&c).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// WithTx returns a repository bound to a transaction.
func (r *CouponRepository) WithTx(tx *gorm.DB) *CouponRepository {
	return &CouponRepository{db: tx}
}
