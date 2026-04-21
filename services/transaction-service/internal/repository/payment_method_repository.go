package repository

import (
	"context"
	"strings"

	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"gorm.io/gorm"
)

// PaymentMethodRepository reads payment_methods master data.
type PaymentMethodRepository interface {
	FindActive(ctx context.Context) ([]domain.PaymentMethod, error)
	FindByCode(ctx context.Context, code string) (*domain.PaymentMethod, error)
	FindByType(ctx context.Context, typeStr string) ([]domain.PaymentMethod, error)
}

type paymentMethodGormRepo struct {
	db *gorm.DB
}

// NewPaymentMethodRepository constructs a PaymentMethodRepository.
func NewPaymentMethodRepository(db *gorm.DB) PaymentMethodRepository {
	return &paymentMethodGormRepo{db: db}
}

func (r *paymentMethodGormRepo) FindActive(ctx context.Context) ([]domain.PaymentMethod, error) {
	var rows []domain.PaymentMethod
	err := r.db.WithContext(ctx).
		Where("is_active = ?", true).
		Order("sort_order ASC, code ASC").
		Find(&rows).Error
	return rows, err
}

func (r *paymentMethodGormRepo) FindByCode(ctx context.Context, code string) (*domain.PaymentMethod, error) {
	c := strings.TrimSpace(strings.ToLower(code))
	if c == "" {
		return nil, gorm.ErrRecordNotFound
	}
	var m domain.PaymentMethod
	err := r.db.WithContext(ctx).Where("LOWER(code) = ?", c).First(&m).Error
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *paymentMethodGormRepo) FindByType(ctx context.Context, typeStr string) ([]domain.PaymentMethod, error) {
	t := strings.TrimSpace(typeStr)
	if t == "" {
		return nil, nil
	}
	var rows []domain.PaymentMethod
	err := r.db.WithContext(ctx).
		Where("type = ? AND is_active = ?", t, true).
		Order("sort_order ASC").
		Find(&rows).Error
	return rows, err
}
