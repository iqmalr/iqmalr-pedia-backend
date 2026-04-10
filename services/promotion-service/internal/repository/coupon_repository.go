package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/domain"
	"gorm.io/gorm"
)

// CouponFilter holds pagination and filtering parameters for coupon list queries.
type CouponFilter struct {
	Page      int
	Limit     int
	Status    string
	Type      string
	Search    string
	StartDate *time.Time
	EndDate   *time.Time
	Sort      string
}

// CouponRepository defines all persistence operations for coupons.
type CouponRepository interface {
	Create(ctx context.Context, c *domain.Coupon) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Coupon, error)
	FindByCode(ctx context.Context, code string) (*domain.Coupon, error)
	List(ctx context.Context, filter CouponFilter) ([]domain.Coupon, int64, error)
	Update(ctx context.Context, c *domain.Coupon) error
	Delete(ctx context.Context, id uuid.UUID) error
	CountByStatus(ctx context.Context) (active, scheduled, expired, inactive int, err error)
}

type couponRepository struct {
	db *gorm.DB
}

// NewCouponRepository returns a CouponRepository backed by the given *gorm.DB.
func NewCouponRepository(db *gorm.DB) CouponRepository {
	return &couponRepository{db: db}
}

func (r *couponRepository) Create(ctx context.Context, c *domain.Coupon) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *couponRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Coupon, error) {
	var c domain.Coupon
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&c).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (r *couponRepository) FindByCode(ctx context.Context, code string) (*domain.Coupon, error) {
	var c domain.Coupon
	err := r.db.WithContext(ctx).Where("code = ?", code).First(&c).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (r *couponRepository) List(ctx context.Context, filter CouponFilter) ([]domain.Coupon, int64, error) {
	q := r.db.WithContext(ctx).Model(&domain.Coupon{})

	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}
	if filter.Type != "" {
		q = q.Where("type = ?", filter.Type)
	}
	if filter.Search != "" {
		pat := "%" + filter.Search + "%"
		q = q.Where("name ILIKE ? OR code ILIKE ?", pat, pat)
	}
	if filter.StartDate != nil {
		q = q.Where("start_date >= ?", filter.StartDate)
	}
	if filter.EndDate != nil {
		q = q.Where("end_date <= ?", filter.EndDate)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sortCol := filter.Sort
	if sortCol == "" {
		sortCol = "created_at DESC"
	}
	q = q.Order(sortCol)

	page := filter.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Limit
	if limit < 1 {
		limit = 20
	}
	offset := (page - 1) * limit

	var coupons []domain.Coupon
	if err := q.Offset(offset).Limit(limit).Find(&coupons).Error; err != nil {
		return nil, 0, err
	}
	return coupons, total, nil
}

func (r *couponRepository) Update(ctx context.Context, c *domain.Coupon) error {
	return r.db.WithContext(ctx).Save(c).Error
}

// Delete performs a GORM soft delete (sets deleted_at) on the coupon.
func (r *couponRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&domain.Coupon{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// CountByStatus returns counts grouped by status for the list summary widget.
func (r *couponRepository) CountByStatus(ctx context.Context) (active, scheduled, expired, inactive int, err error) {
	type row struct {
		Active    int
		Scheduled int
		Expired   int
		Inactive  int
	}
	var res row
	dbErr := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) FILTER (WHERE status = 'active')    AS active,
			COUNT(*) FILTER (WHERE status = 'scheduled') AS scheduled,
			COUNT(*) FILTER (WHERE status = 'expired')   AS expired,
			COUNT(*) FILTER (WHERE status = 'inactive')  AS inactive
		FROM coupons
		WHERE deleted_at IS NULL
	`).Scan(&res).Error
	if dbErr != nil {
		return 0, 0, 0, 0, dbErr
	}
	return res.Active, res.Scheduled, res.Expired, res.Inactive, nil
}
