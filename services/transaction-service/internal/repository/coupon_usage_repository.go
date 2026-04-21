package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"gorm.io/gorm"
)

// CouponUsageRepository persists coupon redemption logs.
type CouponUsageRepository interface {
	Create(ctx context.Context, usage *domain.CouponUsage) error
	// FindByCouponAndUser returns all valid usages for a coupon+user combination.
	FindByCouponAndUser(ctx context.Context, couponID, userID uuid.UUID) ([]domain.CouponUsage, error)
	// FindByOrderID returns the single coupon usage row for a given order (nil if none exists).
	FindByOrderID(ctx context.Context, orderID uuid.UUID) (*domain.CouponUsage, error)
	// Invalidate marks a usage row as invalid with a reason and timestamp.
	Invalidate(ctx context.Context, id uuid.UUID, reason string) error
	// WithTx returns a repository scoped to the provided GORM transaction.
	WithTx(tx *gorm.DB) CouponUsageRepository
}

type couponUsageRepository struct {
	db *gorm.DB
}

// NewCouponUsageRepository constructs a CouponUsageRepository backed by GORM.
func NewCouponUsageRepository(db *gorm.DB) CouponUsageRepository {
	return &couponUsageRepository{db: db}
}

func (r *couponUsageRepository) Create(ctx context.Context, usage *domain.CouponUsage) error {
	return r.db.WithContext(ctx).Create(usage).Error
}

// FindByCouponAndUser returns valid usage rows for the given coupon and user.
func (r *couponUsageRepository) FindByCouponAndUser(ctx context.Context, couponID, userID uuid.UUID) ([]domain.CouponUsage, error) {
	var rows []domain.CouponUsage
	err := r.db.WithContext(ctx).
		Where("coupon_id = ? AND user_id = ? AND is_valid = true", couponID, userID).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// FindByOrderID returns the single coupon usage for an order, or nil if not found.
func (r *couponUsageRepository) FindByOrderID(ctx context.Context, orderID uuid.UUID) (*domain.CouponUsage, error) {
	var usage domain.CouponUsage
	err := r.db.WithContext(ctx).
		Where("order_id = ?", orderID).
		First(&usage).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &usage, nil
}

// Invalidate marks the usage as invalid and records the reason and timestamp.
func (r *couponUsageRepository) Invalidate(ctx context.Context, id uuid.UUID, reason string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).
		Model(&domain.CouponUsage{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"is_valid":            false,
			"invalidated_at":      now,
			"invalidation_reason": reason,
		}).Error
}

// WithTx returns a repository bound to the given GORM transaction.
func (r *couponUsageRepository) WithTx(tx *gorm.DB) CouponUsageRepository {
	return &couponUsageRepository{db: tx}
}
