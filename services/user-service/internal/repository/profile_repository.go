package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/domain"
	"gorm.io/gorm"
)

// ListUsersFilter holds filter/pagination params for the admin list endpoint.
type ListUsersFilter struct {
	Page   int
	Limit  int
	Search string // ILIKE match on full_name OR email
	Role   string
	Status string
	Sort   string // created_at | email | name
	Order  string // asc | desc
}

// FullUserProfile is the read-model returned by GetFullProfile.
// activity_log is intentionally empty (no activity_log table yet — TODO: add when table exists).
type FullUserProfile struct {
	ID           uuid.UUID        `json:"id"`
	Name         *string          `json:"name"`
	Email        *string          `json:"email"`
	Phone        *string          `json:"phone"`
	Role         string           `json:"role"`
	Status       string           `json:"status"`
	BannedAt     *time.Time       `json:"banned_at"`
	BannedReason *string          `json:"banned_reason"`
	RegisteredAt time.Time        `json:"registered_at"`
	LastActiveAt *time.Time       `json:"last_active_at"`
	Addresses    []domain.Address `json:"addresses"`
	ActivityLog  []interface{}    `json:"activity_log"` // TODO: populate when activity_log table is added
}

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

// CheckActive returns the status of a user and whether the record was found.
// Designed for high-frequency calls (auth-service login check) — SELECT 1 column by PK.
func (r *ProfileRepository) CheckActive(ctx context.Context, id uuid.UUID) (status string, found bool, err error) {
	type row struct{ Status string }
	var res row
	dbErr := r.db.WithContext(ctx).
		Model(&domain.Profile{}).
		Select("status").
		Where("id = ?", id).
		First(&res).Error
	if dbErr != nil {
		if errors.Is(dbErr, gorm.ErrRecordNotFound) {
			return "", false, nil
		}
		return "", false, dbErr
	}
	return res.Status, true, nil
}

// ListWithFilters returns a page of profiles matching the supplied filters.
// Only columns needed for the list view are SELECTed to keep the result set narrow.
func (r *ProfileRepository) ListWithFilters(ctx context.Context, f ListUsersFilter) ([]domain.Profile, int64, error) {
	q := r.db.WithContext(ctx).Model(&domain.Profile{})

	if f.Search != "" {
		like := "%" + strings.ToLower(f.Search) + "%"
		q = q.Where("LOWER(full_name) LIKE ? OR LOWER(email) LIKE ?", like, like)
	}
	if f.Role != "" {
		q = q.Where("role = ?", f.Role)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Build ORDER BY
	sortCol := "created_at"
	switch f.Sort {
	case "email":
		sortCol = "email"
	case "name":
		sortCol = "full_name"
	}
	direction := "asc"
	if strings.ToLower(f.Order) == "desc" {
		direction = "desc"
	}

	limit := f.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	page := f.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	var profiles []domain.Profile
	err := q.
		Order(sortCol + " " + direction).
		Limit(limit).
		Offset(offset).
		Find(&profiles).Error
	if err != nil {
		return nil, 0, err
	}
	return profiles, total, nil
}

// GetFullProfile returns the full profile joined with addresses for the given user.
// activity_log is NOT joined here — the caller populates it as an empty slice
// (TODO: join when an activity_log table is created).
func (r *ProfileRepository) GetFullProfile(ctx context.Context, id uuid.UUID) (*FullUserProfile, error) {
	var p domain.Profile
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&p).Error; err != nil {
		return nil, err
	}

	var addrs []domain.Address
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND deleted_at IS NULL", id).
		Order("is_default DESC, created_at ASC").
		Find(&addrs).Error; err != nil {
		return nil, err
	}

	for i := range addrs {
		addrs[i].FullAddress = addrs[i].FullAddressString()
	}

	full := &FullUserProfile{
		ID:           p.ID,
		Name:         p.FullName,
		Email:        p.Email,
		Phone:        p.Phone,
		Role:         p.Role,
		Status:       p.Status,
		BannedAt:     p.BannedAt,
		BannedReason: p.BannedReason,
		RegisteredAt: p.CreatedAt,
		LastActiveAt: p.LastLoginAt,
		Addresses:    addrs,
		ActivityLog:  []interface{}{}, // TODO: populate when activity_log table exists
	}
	return full, nil
}

// Ban sets status='banned', banned_at=NOW(), banned_reason=reason for the given user.
// It is idempotent: if the user is already banned the record is still updated with the new reason/timestamp.
func (r *ProfileRepository) Ban(ctx context.Context, id uuid.UUID, reason string) error {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).
		Model(&domain.Profile{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":        "banned",
			"banned_at":     now,
			"banned_reason": reason,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// Unban sets status='active', banned_at=NULL, banned_reason=NULL for the given user.
// It is idempotent: calling it on an already-active user is a no-op (RowsAffected may be 0 without error).
// gorm.Expr("NULL") is used for the nullable columns because GORM's map path skips nil values.
func (r *ProfileRepository) Unban(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).
		Model(&domain.Profile{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":        "active",
			"banned_at":     gorm.Expr("NULL"),
			"banned_reason": gorm.Expr("NULL"),
		})
	if res.Error != nil {
		return res.Error
	}
	// RowsAffected == 0 means user not found; we distinguish to return 404 at the handler layer.
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// UpdatePartial applies a partial update using only the keys present in `fields`.
// Zero values ARE written because the map path in GORM skips the zero-value guard.
// Allowed caller-supplied keys: full_name, phone, role.
func (r *ProfileRepository) UpdatePartial(ctx context.Context, id uuid.UUID, fields map[string]interface{}) error {
	if len(fields) == 0 {
		return nil
	}
	res := r.db.WithContext(ctx).
		Model(&domain.Profile{}).
		Where("id = ?", id).
		Updates(fields)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// -----------------------------------------------------------------------
// Cohort types used by the /internal/users/cohort endpoint (task 08).
// -----------------------------------------------------------------------

// UserRegistrationPoint holds a single day-bucket and its new-user count.
type UserRegistrationPoint struct {
	Date  string `json:"date"` // YYYY-MM-DD
	Count int64  `json:"count"`
}

// ActiveUserCounts holds DAU/WAU/MAU computed from last_login_at.
// dau and wau both use a 7-day look-back window (see comment below).
type ActiveUserCounts struct {
	// DAU: users with last_login_at within the last 7 days at query time.
	// NOTE: window is 7 days rather than 1 day because most platforms do not
	// record a new last_login_at for every single daily login; 7d gives a
	// more meaningful "daily active" proxy.  wau uses the same 7-day window.
	DAU int64 `json:"dau"`
	// WAU: users with last_login_at within the last 7 days at query time.
	WAU int64 `json:"wau"`
	// MAU: users with last_login_at within the last 30 days at query time.
	MAU int64 `json:"mau"`
}

// SignupMonthRow holds a user_id and the year-month they signed up (YYYY-MM).
// Used by admin-service for cohort retention matrix enrichment.
type SignupMonthRow struct {
	UserID      string `json:"user_id"`
	SignupMonth string `json:"signup_month"` // YYYY-MM
}

// CohortResult is the full payload for GET /internal/users/cohort.
type CohortResult struct {
	RegistrationSeries  []UserRegistrationPoint `json:"registration_series"`
	ActiveUsers         ActiveUserCounts        `json:"active_users"`
	AcquisitionChannels []AcquisitionChannel    `json:"acquisition_channels"`
	SignupMonths        []SignupMonthRow         `json:"signup_months"`
}

// AcquisitionChannel holds a channel label and its user count.
type AcquisitionChannel struct {
	Channel string `json:"channel"`
	Count   int64  `json:"count"`
}

// GetCohort returns cohort analytics for the given [from, to) window.
// registration_series: day-by-day new signups within the window.
// active_users: DAU/WAU/MAU computed from last_login_at at query time.
// acquisition_channels: stub — no referrer column; always returns [{channel:"direct",count:total_users}].
// signup_months: per-user signup month for the last 6 months (relative to `to`).
func (r *ProfileRepository) GetCohort(ctx context.Context, from, to time.Time) (*CohortResult, error) {
	now := time.Now().UTC()
	window7d := now.AddDate(0, 0, -7)
	window30d := now.AddDate(0, 0, -30)
	sixMonthsAgo := to.AddDate(0, -6, 0)

	// ── Registration series (day buckets) ─────────────────────────────────
	type regRow struct {
		Date  string
		Count int64
	}
	var regRows []regRow
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			TO_CHAR(DATE_TRUNC('day', created_at), 'YYYY-MM-DD') AS date,
			COUNT(*) AS count
		FROM user_profiles
		WHERE created_at >= ? AND created_at < ?
		GROUP BY DATE_TRUNC('day', created_at)
		ORDER BY DATE_TRUNC('day', created_at)
	`, from, to).Scan(&regRows).Error; err != nil {
		return nil, err
	}
	series := make([]UserRegistrationPoint, 0, len(regRows))
	for _, rw := range regRows {
		series = append(series, UserRegistrationPoint{Date: rw.Date, Count: rw.Count})
	}

	// ── Active users: DAU/WAU/MAU ─────────────────────────────────────────
	type activeRow struct {
		DAU int64
		WAU int64
		MAU int64
	}
	var active activeRow
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) FILTER (WHERE last_login_at IS NOT NULL AND last_login_at >= ?) AS dau,
			COUNT(*) FILTER (WHERE last_login_at IS NOT NULL AND last_login_at >= ?) AS wau,
			COUNT(*) FILTER (WHERE last_login_at IS NOT NULL AND last_login_at >= ?) AS mau
		FROM user_profiles
	`, window7d, window7d, window30d).Scan(&active).Error; err != nil {
		return nil, err
	}

	// ── Acquisition channels — stub (no referrer column) ──────────────────
	// TODO(M6): populate from users.referrer when column is added.
	var totalUsers int64
	if err := r.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM user_profiles`).Scan(&totalUsers).Error; err != nil {
		return nil, err
	}
	channels := []AcquisitionChannel{
		{Channel: "direct", Count: totalUsers},
	}

	// ── Signup months (last 6 months relative to `to`) ────────────────────
	type signupRow struct {
		UserID      string
		SignupMonth string
	}
	var signupRows []signupRow
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			id::text                                            AS user_id,
			TO_CHAR(DATE_TRUNC('month', created_at), 'YYYY-MM') AS signup_month
		FROM user_profiles
		WHERE created_at >= ? AND created_at < ?
	`, sixMonthsAgo, to).Scan(&signupRows).Error; err != nil {
		return nil, err
	}
	signupMonths := make([]SignupMonthRow, 0, len(signupRows))
	for _, rw := range signupRows {
		signupMonths = append(signupMonths, SignupMonthRow{UserID: rw.UserID, SignupMonth: rw.SignupMonth})
	}

	return &CohortResult{
		RegistrationSeries:  series,
		ActiveUsers:         ActiveUserCounts{DAU: active.DAU, WAU: active.WAU, MAU: active.MAU},
		AcquisitionChannels: channels,
		SignupMonths:        signupMonths,
	}, nil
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
