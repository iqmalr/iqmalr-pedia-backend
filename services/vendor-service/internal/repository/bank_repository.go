package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/domain"
	"gorm.io/gorm"
)

type BankRepository struct {
	db *gorm.DB
}

func NewBankRepository(db *gorm.DB) *BankRepository {
	return &BankRepository{db: db}
}

func (r *BankRepository) ListByVendor(ctx context.Context, vendorID uuid.UUID) ([]domain.VendorBankAccount, error) {
	var rows []domain.VendorBankAccount
	err := r.db.WithContext(ctx).
		Where("vendor_id = ?", vendorID).
		Order("is_primary DESC, created_at ASC").
		Find(&rows).Error
	return rows, err
}

func (r *BankRepository) GetByID(ctx context.Context, vendorID, accountID uuid.UUID) (*domain.VendorBankAccount, error) {
	var a domain.VendorBankAccount
	err := r.db.WithContext(ctx).
		Where("vendor_id = ? AND id = ?", vendorID, accountID).
		First(&a).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &a, nil
}

func (r *BankRepository) Create(ctx context.Context, a *domain.VendorBankAccount) error {
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *BankRepository) UpdateFields(ctx context.Context, vendorID, accountID uuid.UUID, updates map[string]interface{}) error {
	res := r.db.WithContext(ctx).Model(&domain.VendorBankAccount{}).
		Where("vendor_id = ? AND id = ?", vendorID, accountID).
		Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *BankRepository) SoftDelete(ctx context.Context, vendorID, accountID uuid.UUID) error {
	res := r.db.WithContext(ctx).
		Where("vendor_id = ? AND id = ?", vendorID, accountID).
		Delete(&domain.VendorBankAccount{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *BankRepository) SetPrimary(ctx context.Context, vendorID, accountID uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&domain.VendorBankAccount{}).
			Where("vendor_id = ? AND id = ?", vendorID, accountID).
			Update("is_primary", true)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}
