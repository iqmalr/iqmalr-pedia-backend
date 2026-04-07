package repository

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/domain"
	"gorm.io/gorm"
)

// UserStatsResult holds aggregate user counts for a date range.
type UserStatsResult struct {
	TotalUsers  int64
	NewUsers    int64
	ActiveUsers int64
}

type ProfileRepository struct {
	db *gorm.DB
}

func NewProfileRepository(db *gorm.DB) *ProfileRepository {
	return &ProfileRepository{db: db}
}

func (r *ProfileRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Profile, error) {
	var p domain.Profile
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// GetByEmailLower returns a profile where stored email matches case-insensitively (email must be non-null).
func (r *ProfileRepository) GetByEmailLower(ctx context.Context, email string) (*domain.Profile, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return nil, gorm.ErrRecordNotFound
	}
	var p domain.Profile
	err := r.db.WithContext(ctx).
		Where("email IS NOT NULL AND LOWER(TRIM(email)) = ?", email).
		First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProfileRepository) Create(ctx context.Context, p *domain.Profile) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *ProfileRepository) Update(ctx context.Context, id uuid.UUID, fullName, avatarURL, email *string) error {
	updates := map[string]interface{}{}
	if fullName != nil {
		updates["full_name"] = *fullName
	}
	if avatarURL != nil {
		updates["avatar_url"] = *avatarURL
	}
	if email != nil {
		updates["email"] = *email
	}
	if len(updates) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Model(&domain.Profile{}).Where("id = ?", id).Updates(updates).Error
}

// GetStats returns aggregate user counts.
// total_users:  COUNT of all profiles.
// new_users:    COUNT where created_at is within [from, to).
// active_users: COUNT where last_login_at >= now-30d (0 if column is unpopulated).
func (r *ProfileRepository) GetStats(ctx context.Context, from, to time.Time) (UserStatsResult, error) {
	type row struct {
		TotalUsers  int64
		NewUsers    int64
		ActiveUsers int64
	}
	active30DaysAgo := time.Now().UTC().AddDate(0, 0, -30)
	var res row
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*)                                                              AS total_users,
			COUNT(*) FILTER (WHERE created_at >= ? AND created_at < ?)          AS new_users,
			COUNT(*) FILTER (WHERE last_login_at IS NOT NULL AND last_login_at >= ?) AS active_users
		FROM user_profiles
	`, from, to, active30DaysAgo).Scan(&res).Error
	if err != nil {
		return UserStatsResult{}, err
	}
	return UserStatsResult{
		TotalUsers:  res.TotalUsers,
		NewUsers:    res.NewUsers,
		ActiveUsers: res.ActiveUsers,
	}, nil
}
