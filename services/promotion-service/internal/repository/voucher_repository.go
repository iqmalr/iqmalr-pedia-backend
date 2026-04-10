package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/domain"
	"gorm.io/gorm"
)

// VoucherRepository defines persistence operations for user vouchers.
type VoucherRepository interface {
	Create(ctx context.Context, v *domain.Voucher) error
	CreateBatch(ctx context.Context, vouchers []domain.Voucher) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Voucher, error)
	FindByCode(ctx context.Context, code string) (*domain.Voucher, error)
	FindByUser(ctx context.Context, userID uuid.UUID) (available, used, expired []domain.Voucher, err error)
	MarkUsed(ctx context.Context, voucherID uuid.UUID, orderID uuid.UUID) error
	Update(ctx context.Context, v *domain.Voucher) error
}

type voucherRepository struct {
	db *gorm.DB
}

// NewVoucherRepository returns a VoucherRepository backed by the given *gorm.DB.
func NewVoucherRepository(db *gorm.DB) VoucherRepository {
	return &voucherRepository{db: db}
}

func (r *voucherRepository) Create(ctx context.Context, v *domain.Voucher) error {
	return r.db.WithContext(ctx).Create(v).Error
}

// CreateBatch inserts multiple voucher rows in a single statement.
func (r *voucherRepository) CreateBatch(ctx context.Context, vouchers []domain.Voucher) error {
	if len(vouchers) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&vouchers).Error
}

func (r *voucherRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Voucher, error) {
	var v domain.Voucher
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&v).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &v, nil
}

func (r *voucherRepository) FindByCode(ctx context.Context, code string) (*domain.Voucher, error) {
	var v domain.Voucher
	err := r.db.WithContext(ctx).Where("code = ?", code).First(&v).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &v, nil
}

// FindByUser returns a user's vouchers split into three categorized slices.
// available: status='active' and not yet expired.
// used:      status='used'.
// expired:   status='expired' or (status='active' and end_date < now).
func (r *voucherRepository) FindByUser(ctx context.Context, userID uuid.UUID) (available, used, expired []domain.Voucher, err error) {
	now := time.Now().UTC()

	var allVouchers []domain.Voucher
	if err = r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&allVouchers).Error; err != nil {
		return nil, nil, nil, err
	}

	for _, v := range allVouchers {
		switch {
		case v.Status == "used":
			used = append(used, v)
		case v.Status == "expired" || (v.Status == "active" && v.EndDate.Before(now)):
			expired = append(expired, v)
		default:
			// status = 'active' and not expired
			available = append(available, v)
		}
	}
	return available, used, expired, nil
}

// MarkUsed sets a voucher's status to 'used', records the order ID, and timestamps
// the usage — only when the voucher is currently 'active'.
func (r *voucherRepository) MarkUsed(ctx context.Context, voucherID uuid.UUID, orderID uuid.UUID) error {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).Exec(`
		UPDATE vouchers
		SET status     = 'used',
		    order_id   = ?,
		    used_at    = ?,
		    updated_at = ?
		WHERE id     = ?
		  AND status = 'active'
	`, orderID, now, now, voucherID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *voucherRepository) Update(ctx context.Context, v *domain.Voucher) error {
	return r.db.WithContext(ctx).Save(v).Error
}
