package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// DeviceTokenRepository defines read/write operations on the device_tokens table.
type DeviceTokenRepository interface {
	// Upsert inserts a new device token or, if the token string already exists,
	// increments registration_count and updates device/app metadata.
	Upsert(ctx context.Context, dt *domain.DeviceToken) error
	// FindActiveByUserID returns all active device tokens for a user.
	FindActiveByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.DeviceToken, error)
	// FindByDeviceID finds an active token by the client-provided deviceId string.
	FindByDeviceID(ctx context.Context, userID uuid.UUID, deviceID string) (*domain.DeviceToken, error)
	// Deactivate marks a token as inactive (soft-deactivation by deviceId string).
	Deactivate(ctx context.Context, userID uuid.UUID, deviceID string) error
}

type deviceTokenRepository struct {
	db *gorm.DB
}

// NewDeviceTokenRepository constructs a GORM-backed DeviceTokenRepository.
func NewDeviceTokenRepository(db *gorm.DB) DeviceTokenRepository {
	return &deviceTokenRepository{db: db}
}

func (r *deviceTokenRepository) Upsert(ctx context.Context, dt *domain.DeviceToken) error {
	if dt.ID == uuid.Nil {
		dt.ID = uuid.New()
	}
	// ON CONFLICT on token: bump registration_count and refresh metadata.
	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "token"}},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"user_id":            dt.UserID,
				"platform":           dt.Platform,
				"device_name":        dt.DeviceName,
				"device_id":          dt.DeviceID,
				"device_model":       dt.DeviceModel,
				"app_version":        dt.AppVersion,
				"app_build":          dt.AppBuild,
				"os_version":         dt.OSVersion,
				"is_active":          true,
				"registration_count": gorm.Expr("device_tokens.registration_count + 1"),
				"updated_at":         gorm.Expr("NOW()"),
			}),
		}).
		Create(dt).Error
	if err != nil {
		return fmt.Errorf("deviceToken upsert: %w", err)
	}
	return nil
}

func (r *deviceTokenRepository) FindActiveByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.DeviceToken, error) {
	var tokens []*domain.DeviceToken
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND is_active = TRUE", userID).
		Order("last_used_at DESC NULLS LAST").
		Find(&tokens).Error
	if err != nil {
		return nil, fmt.Errorf("deviceToken findActive: %w", err)
	}
	return tokens, nil
}

func (r *deviceTokenRepository) FindByDeviceID(ctx context.Context, userID uuid.UUID, deviceID string) (*domain.DeviceToken, error) {
	var dt domain.DeviceToken
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND device_id = ? AND is_active = TRUE", userID, deviceID).
		First(&dt).Error
	if err != nil {
		return nil, fmt.Errorf("deviceToken findByDeviceID: %w", err)
	}
	return &dt, nil
}

func (r *deviceTokenRepository) Deactivate(ctx context.Context, userID uuid.UUID, deviceID string) error {
	result := r.db.WithContext(ctx).
		Model(&domain.DeviceToken{}).
		Where("user_id = ? AND device_id = ?", userID, deviceID).
		Update("is_active", false)
	if result.Error != nil {
		return fmt.Errorf("deviceToken deactivate: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("device token not found for user")
	}
	return nil
}
