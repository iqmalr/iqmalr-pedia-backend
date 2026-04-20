package repository

import (
	"context"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
	"gorm.io/gorm"

	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
)

// CheckoutRepository persists checkout_sessions.
type CheckoutRepository interface {
	Create(ctx context.Context, session *domain.CheckoutSession) error
	FindByID(ctx context.Context, id string) (*domain.CheckoutSession, error)
	FindByCartID(ctx context.Context, cartID string) (*domain.CheckoutSession, error)
	// FindExpiredActive returns active sessions whose expires_at is in the past.
	FindExpiredActive(ctx context.Context) ([]domain.CheckoutSession, error)
	UpdateShippingAddress(ctx context.Context, id string, address datatypes.JSON) error
	UpdateShippingMethod(ctx context.Context, id string, method string, cost decimal.Decimal) error
	UpdatePromo(ctx context.Context, id string, code string, discount decimal.Decimal) error
	RemovePromo(ctx context.Context, id string) error
	UpdateVendorVouchers(ctx context.Context, id string, vouchers datatypes.JSON, totalDiscount decimal.Decimal) error
	MarkAsConverted(ctx context.Context, id string) error
	MarkAsExpired(ctx context.Context, id string) error
}

type checkoutGormRepo struct {
	db *gorm.DB
}

// NewCheckoutRepository constructs a CheckoutRepository.
func NewCheckoutRepository(db *gorm.DB) CheckoutRepository {
	return &checkoutGormRepo{db: db}
}

func (r *checkoutGormRepo) Create(ctx context.Context, session *domain.CheckoutSession) error {
	return r.db.WithContext(ctx).Create(session).Error
}

func (r *checkoutGormRepo) FindByID(ctx context.Context, id string) (*domain.CheckoutSession, error) {
	uid, err := parseUUID(id)
	if err != nil {
		return nil, err
	}
	var s domain.CheckoutSession
	err = r.db.WithContext(ctx).Where("id = ?", uid).First(&s).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *checkoutGormRepo) FindByCartID(ctx context.Context, cartID string) (*domain.CheckoutSession, error) {
	cid, err := parseUUID(cartID)
	if err != nil {
		return nil, err
	}
	var s domain.CheckoutSession
	err = r.db.WithContext(ctx).
		Where("cart_id = ? AND status = ?", cid, domain.CheckoutStatusActive).
		Order("created_at DESC").
		First(&s).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *checkoutGormRepo) UpdateShippingAddress(ctx context.Context, id string, address datatypes.JSON) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&domain.CheckoutSession{}).
		Where("id = ?", uid).
		Updates(map[string]interface{}{
			"shipping_address": address,
			"updated_at":       time.Now().UTC(),
		}).Error
}

func (r *checkoutGormRepo) UpdateShippingMethod(ctx context.Context, id string, method string, cost decimal.Decimal) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	m := strings.TrimSpace(method)
	return r.db.WithContext(ctx).Model(&domain.CheckoutSession{}).
		Where("id = ?", uid).
		Updates(map[string]interface{}{
			"shipping_method": m,
			"shipping_cost":   cost,
			"updated_at":      time.Now().UTC(),
		}).Error
}

func (r *checkoutGormRepo) UpdatePromo(ctx context.Context, id string, code string, discount decimal.Decimal) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	c := strings.TrimSpace(code)
	return r.db.WithContext(ctx).Model(&domain.CheckoutSession{}).
		Where("id = ?", uid).
		Updates(map[string]interface{}{
			"promo_code":      c,
			"discount_amount": discount,
			"updated_at":      time.Now().UTC(),
		}).Error
}

func (r *checkoutGormRepo) RemovePromo(ctx context.Context, id string) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&domain.CheckoutSession{}).
		Where("id = ?", uid).
		Updates(map[string]interface{}{
			"promo_code":      nil,
			"discount_amount": decimal.Zero,
			"updated_at":      time.Now().UTC(),
		}).Error
}

func (r *checkoutGormRepo) UpdateVendorVouchers(ctx context.Context, id string, vouchers datatypes.JSON, totalDiscount decimal.Decimal) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&domain.CheckoutSession{}).
		Where("id = ?", uid).
		Updates(map[string]interface{}{
			"vendor_vouchers": vouchers,
			"discount_amount": totalDiscount,
			"updated_at":      time.Now().UTC(),
		}).Error
}

func (r *checkoutGormRepo) MarkAsConverted(ctx context.Context, id string) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&domain.CheckoutSession{}).
		Where("id = ?", uid).
		Updates(map[string]interface{}{
			"status":     string(domain.CheckoutStatusConverted),
			"updated_at": time.Now().UTC(),
		}).Error
}

func (r *checkoutGormRepo) MarkAsExpired(ctx context.Context, id string) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&domain.CheckoutSession{}).
		Where("id = ?", uid).
		Updates(map[string]interface{}{
			"status":     string(domain.CheckoutStatusExpired),
			"updated_at": time.Now().UTC(),
		}).Error
}

// FindExpiredActive returns all active checkout sessions that have passed their expires_at time.
func (r *checkoutGormRepo) FindExpiredActive(ctx context.Context) ([]domain.CheckoutSession, error) {
	var rows []domain.CheckoutSession
	err := r.db.WithContext(ctx).
		Where("status = ? AND expires_at < NOW()", string(domain.CheckoutStatusActive)).
		Find(&rows).Error
	return rows, err
}
