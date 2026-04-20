package repository

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// PaymentRepository persists payment rows.
type PaymentRepository interface {
	WithTx(tx *gorm.DB) PaymentRepository
	Create(ctx context.Context, payment *domain.Payment) error
	FindByID(ctx context.Context, id string) (*domain.Payment, error)
	FindLatestByOrderID(ctx context.Context, orderID string) (*domain.Payment, error)
	FindByProviderPaymentID(ctx context.Context, providerID string) (*domain.Payment, error)
	// FindExpiredPending returns up to limit pending payment rows whose expired_at is in the past,
	// ordered by expired_at ASC. Each returned Payment has its Order preloaded.
	FindExpiredPending(ctx context.Context, limit int) ([]domain.Payment, error)
	UpdateStatus(ctx context.Context, id string, status domain.PaymentStatus) error
	UpdatePaid(ctx context.Context, id string, providerPaymentID string) error
	UpdateCallbackData(ctx context.Context, id string, callbackData datatypes.JSON) error
	UpdateFailure(ctx context.Context, id string, reason, code string) error
	NextPaymentSequence(ctx context.Context, day time.Time) (int, error)
}

type paymentGormRepo struct {
	db *gorm.DB
}

// NewPaymentRepository constructs a PaymentRepository.
func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &paymentGormRepo{db: db}
}

func (r *paymentGormRepo) WithTx(tx *gorm.DB) PaymentRepository {
	if tx == nil {
		return r
	}
	return &paymentGormRepo{db: tx}
}

func (r *paymentGormRepo) Create(ctx context.Context, payment *domain.Payment) error {
	return r.db.WithContext(ctx).Create(payment).Error
}

func (r *paymentGormRepo) FindByID(ctx context.Context, id string) (*domain.Payment, error) {
	uid, err := parseUUID(id)
	if err != nil {
		return nil, err
	}
	var p domain.Payment
	err = r.db.WithContext(ctx).Preload("Order").Where("id = ?", uid).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *paymentGormRepo) FindLatestByOrderID(ctx context.Context, orderID string) (*domain.Payment, error) {
	oid, err := parseUUID(orderID)
	if err != nil {
		return nil, err
	}
	var p domain.Payment
	err = r.db.WithContext(ctx).
		Where("order_id = ? AND type = ?", oid, domain.PaymentRecordTypePayment).
		Order("created_at DESC").
		First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *paymentGormRepo) FindByProviderPaymentID(ctx context.Context, providerID string) (*domain.Payment, error) {
	id := strings.TrimSpace(providerID)
	if id == "" {
		return nil, gorm.ErrRecordNotFound
	}
	var p domain.Payment
	err := r.db.WithContext(ctx).
		Where("provider_payment_id = ?", id).
		Preload("Order").
		First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *paymentGormRepo) UpdateStatus(ctx context.Context, id string, status domain.PaymentStatus) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&domain.Payment{}).
		Where("id = ?", uid).
		Updates(map[string]interface{}{
			"status":     string(status),
			"updated_at": time.Now().UTC(),
		}).Error
}

func (r *paymentGormRepo) UpdatePaid(ctx context.Context, id string, providerPaymentID string) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	updates := map[string]interface{}{
		"status":     string(domain.PaymentStatusPaid),
		"paid_at":    now,
		"updated_at": now,
	}
	if strings.TrimSpace(providerPaymentID) != "" {
		updates["provider_payment_id"] = strings.TrimSpace(providerPaymentID)
	}
	return r.db.WithContext(ctx).Model(&domain.Payment{}).
		Where("id = ?", uid).
		Updates(updates).Error
}

func (r *paymentGormRepo) UpdateCallbackData(ctx context.Context, id string, callbackData datatypes.JSON) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&domain.Payment{}).
		Where("id = ?", uid).
		Updates(map[string]interface{}{
			"callback_data":        callbackData,
			"callback_received_at": now,
			"updated_at":           now,
		}).Error
}

func (r *paymentGormRepo) UpdateFailure(ctx context.Context, id string, reason, code string) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&domain.Payment{}).
		Where("id = ?", uid).
		Updates(map[string]interface{}{
			"status":          string(domain.PaymentStatusFailed),
			"failure_reason":  reason,
			"failure_code":    code,
			"updated_at":      now,
		}).Error
}

// FindExpiredPending returns pending payments whose expired_at has passed, ordered oldest-first.
// Each row has its associated Order preloaded for use in cancellation logic.
func (r *paymentGormRepo) FindExpiredPending(ctx context.Context, limit int) ([]domain.Payment, error) {
	if limit <= 0 {
		limit = 100
	}
	var rows []domain.Payment
	err := r.db.WithContext(ctx).
		Where("status = ? AND expired_at IS NOT NULL AND expired_at < NOW()", string(domain.PaymentStatusPending)).
		Order("expired_at ASC").
		Limit(limit).
		Preload("Order").
		Find(&rows).Error
	return rows, err
}

func (r *paymentGormRepo) NextPaymentSequence(ctx context.Context, day time.Time) (int, error) {
	prefix := "PAY-" + day.UTC().Format("20060102") + "-"
	var lastRows []domain.Payment
	err := r.db.WithContext(ctx).Model(&domain.Payment{}).
		Where("payment_number LIKE ?", prefix+"%").
		Order("payment_number DESC").
		Limit(1).
		Find(&lastRows).Error
	if err != nil {
		return 0, err
	}
	if len(lastRows) == 0 {
		return 1, nil
	}
	last := lastRows[0].PaymentNumber
	if last == "" {
		return 1, nil
	}
	parts := strings.Split(last, "-")
	if len(parts) != 3 {
		return 1, nil
	}
	seq, err := strconv.Atoi(parts[2])
	if err != nil || seq < 0 {
		return 1, nil
	}
	if seq >= 9999 {
		return 9999, fmt.Errorf("payment sequence exhausted for day")
	}
	return seq + 1, nil
}
