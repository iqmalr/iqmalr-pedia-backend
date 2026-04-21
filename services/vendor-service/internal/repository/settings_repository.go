package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/domain"
	"gorm.io/gorm"
)

type SettingsRepository struct {
	db *gorm.DB
}

func NewSettingsRepository(db *gorm.DB) *SettingsRepository {
	return &SettingsRepository{db: db}
}

func (r *SettingsRepository) ListByVendor(ctx context.Context, vendorID uuid.UUID) ([]domain.VendorSetting, error) {
	var rows []domain.VendorSetting
	err := r.db.WithContext(ctx).
		Where("vendor_id = ?", vendorID).
		Order("setting_key ASC").
		Find(&rows).Error
	return rows, err
}

func (r *SettingsRepository) GetByKey(ctx context.Context, vendorID uuid.UUID, key string) (*domain.VendorSetting, error) {
	var s domain.VendorSetting
	err := r.db.WithContext(ctx).
		Where("vendor_id = ? AND setting_key = ?", vendorID, key).
		First(&s).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &s, nil
}

// SaveSettingValue membuat atau memperbarui nilai JSONB untuk satu key.
func (r *SettingsRepository) SaveSettingValue(ctx context.Context, row *domain.VendorSetting) error {
	existing, err := r.GetByKey(ctx, row.VendorID, row.SettingKey)
	if err != nil {
		return err
	}
	if existing == nil {
		return r.db.WithContext(ctx).Create(row).Error
	}
	return r.db.WithContext(ctx).Model(&domain.VendorSetting{}).
		Where("id = ?", existing.ID).
		Updates(map[string]interface{}{
			"setting_value": row.SettingValue,
			"description":   row.Description,
			"updated_at":    row.UpdatedAt,
		}).Error
}
