package repository

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/dto"
	"gorm.io/gorm"
)

// WithdrawalRepository persists withdrawals.
type WithdrawalRepository interface {
	Create(ctx context.Context, w *domain.Withdrawal) error
	FindByID(ctx context.Context, id string) (*domain.Withdrawal, error)
	FindByVendorID(ctx context.Context, vendorID string, query dto.ListWithdrawalsQuery) ([]domain.Withdrawal, int64, error)
	UpdateFields(ctx context.Context, id string, updates map[string]interface{}) error
	NextWithdrawalSequence(ctx context.Context, day time.Time) (int, error)
}

type withdrawalGormRepo struct {
	db *gorm.DB
}

// NewWithdrawalRepository constructs a WithdrawalRepository.
func NewWithdrawalRepository(db *gorm.DB) WithdrawalRepository {
	return &withdrawalGormRepo{db: db}
}

func (r *withdrawalGormRepo) Create(ctx context.Context, w *domain.Withdrawal) error {
	return r.db.WithContext(ctx).Create(w).Error
}

func (r *withdrawalGormRepo) FindByID(ctx context.Context, id string) (*domain.Withdrawal, error) {
	uid, err := parseUUID(id)
	if err != nil {
		return nil, err
	}
	var w domain.Withdrawal
	err = r.db.WithContext(ctx).Where("id = ?", uid).First(&w).Error
	if err != nil {
		return nil, err
	}
	return &w, nil
}

func (r *withdrawalGormRepo) FindByVendorID(ctx context.Context, vendorID string, query dto.ListWithdrawalsQuery) ([]domain.Withdrawal, int64, error) {
	vid, err := parseVendorUUID(vendorID)
	if err != nil {
		return nil, 0, err
	}
	page := query.Page
	if page < 1 {
		page = 1
	}
	limit := query.Limit
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	q := r.db.WithContext(ctx).Model(&domain.Withdrawal{}).Where("vendor_id = ?", vid)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []domain.Withdrawal
	err = r.db.WithContext(ctx).
		Where("vendor_id = ?", vid).
		Order("created_at DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&rows).Error
	return rows, total, err
}

func (r *withdrawalGormRepo) UpdateFields(ctx context.Context, id string, updates map[string]interface{}) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	if updates == nil {
		return nil
	}
	updates["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Model(&domain.Withdrawal{}).
		Where("id = ?", uid).
		Updates(updates).Error
}

func (r *withdrawalGormRepo) NextWithdrawalSequence(ctx context.Context, day time.Time) (int, error) {
	prefix := "WDR-" + day.UTC().Format("20060102") + "-"
	var lastRows []domain.Withdrawal
	err := r.db.WithContext(ctx).Model(&domain.Withdrawal{}).
		Where("withdrawal_number LIKE ?", prefix+"%").
		Order("withdrawal_number DESC").
		Limit(1).
		Find(&lastRows).Error
	if err != nil {
		return 0, err
	}
	if len(lastRows) == 0 {
		return 1, nil
	}
	last := lastRows[0].WithdrawalNumber
	parts := strings.Split(last, "-")
	if len(parts) != 3 {
		return 1, nil
	}
	seq, err := strconv.Atoi(parts[2])
	if err != nil || seq < 0 {
		return 1, nil
	}
	if seq >= 9999 {
		return 9999, fmt.Errorf("withdrawal sequence exhausted for day")
	}
	return seq + 1, nil
}
