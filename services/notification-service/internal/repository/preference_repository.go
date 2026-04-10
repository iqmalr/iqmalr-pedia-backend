package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// PreferenceRepository defines read/write operations on the notification_preferences table.
type PreferenceRepository interface {
	// GetByUserID returns the preference record for the user, creating a default one if absent.
	GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.NotificationPreference, error)
	// Upsert inserts or updates the preference record keyed on user_id.
	Upsert(ctx context.Context, p *domain.NotificationPreference) error
}

type preferenceRepository struct {
	db *gorm.DB
}

// NewPreferenceRepository constructs a GORM-backed PreferenceRepository.
func NewPreferenceRepository(db *gorm.DB) PreferenceRepository {
	return &preferenceRepository{db: db}
}

func (r *preferenceRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.NotificationPreference, error) {
	var p domain.NotificationPreference
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		First(&p).Error
	if err == gorm.ErrRecordNotFound {
		// Create default preference record on first access.
		p = domain.NotificationPreference{
			ID:     uuid.New(),
			UserID: userID,
		}
		if err := r.db.WithContext(ctx).Create(&p).Error; err != nil {
			return nil, fmt.Errorf("preference create default: %w", err)
		}
		return &p, nil
	}
	if err != nil {
		return nil, fmt.Errorf("preference getByUserID: %w", err)
	}
	return &p, nil
}

func (r *preferenceRepository) Upsert(ctx context.Context, p *domain.NotificationPreference) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "user_id"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"order_updates", "payment_updates", "shipping_updates",
				"promotions", "reviews", "system", "account", "vendor",
				"quiet_hours_enabled", "quiet_hours_start", "quiet_hours_end",
				"quiet_hours_timezone", "updated_at",
			}),
		}).
		Create(p).Error
	if err != nil {
		return fmt.Errorf("preference upsert: %w", err)
	}
	return nil
}
