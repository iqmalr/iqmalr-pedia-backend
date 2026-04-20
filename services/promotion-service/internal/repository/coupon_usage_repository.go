package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/domain"
	"gorm.io/gorm"
)

// DailyStat holds aggregated redemption data for a single calendar day.
type DailyStat struct {
	Date        string
	Redemptions int
	Discount    float64
}

// UsageAggregate holds per-coupon aggregated usage data for a date range.
type UsageAggregate struct {
	CouponID      uuid.UUID
	Code          string
	Name          string
	Redemptions   int
	UniqueUsers   int
	DiscountTotal float64
	OrderRevenue  float64
}

// CouponUsageRepository defines persistence operations for coupon usage records.
type CouponUsageRepository interface {
	Create(ctx context.Context, u *domain.CouponUsage) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.CouponUsage, error)
	FindByOrderAndCoupon(ctx context.Context, orderID uuid.UUID, couponID uuid.UUID) (*domain.CouponUsage, error)
	CountByUserAndCoupon(ctx context.Context, userID uuid.UUID, couponID uuid.UUID) (int64, error)
	DeleteByOrderAndCoupon(ctx context.Context, orderID uuid.UUID, couponID uuid.UUID) error
	GetStatsByCoupon(ctx context.Context, couponID uuid.UUID) (totalRedemptions int, totalDiscount float64, avgDiscount float64, uniqueUsers int, err error)
	GetDailyStats(ctx context.Context, couponID uuid.UUID, start, end time.Time) ([]DailyStat, error)
	GetUsageAggregate(ctx context.Context, start, end time.Time) ([]UsageAggregate, error)
}

type couponUsageRepository struct {
	db *gorm.DB
}

// NewCouponUsageRepository returns a CouponUsageRepository backed by the given *gorm.DB.
func NewCouponUsageRepository(db *gorm.DB) CouponUsageRepository {
	return &couponUsageRepository{db: db}
}

func (r *couponUsageRepository) Create(ctx context.Context, u *domain.CouponUsage) error {
	return r.db.WithContext(ctx).Create(u).Error
}

func (r *couponUsageRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.CouponUsage, error) {
	var u domain.CouponUsage
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *couponUsageRepository) FindByOrderAndCoupon(ctx context.Context, orderID uuid.UUID, couponID uuid.UUID) (*domain.CouponUsage, error) {
	var u domain.CouponUsage
	err := r.db.WithContext(ctx).
		Where("order_id = ? AND coupon_id = ?", orderID, couponID).
		First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *couponUsageRepository) CountByUserAndCoupon(ctx context.Context, userID uuid.UUID, couponID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&domain.CouponUsage{}).
		Where("user_id = ? AND coupon_id = ?", userID, couponID).
		Count(&count).Error
	return count, err
}

func (r *couponUsageRepository) DeleteByOrderAndCoupon(ctx context.Context, orderID uuid.UUID, couponID uuid.UUID) error {
	res := r.db.WithContext(ctx).
		Where("order_id = ? AND coupon_id = ?", orderID, couponID).
		Delete(&domain.CouponUsage{})
	return res.Error
}

// GetStatsByCoupon returns aggregate stats for a given coupon across all usages.
func (r *couponUsageRepository) GetStatsByCoupon(ctx context.Context, couponID uuid.UUID) (totalRedemptions int, totalDiscount float64, avgDiscount float64, uniqueUsers int, err error) {
	type row struct {
		TotalRedemptions int
		TotalDiscount    float64
		AvgDiscount      float64
		UniqueUsers      int
	}
	var res row
	dbErr := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*)                             AS total_redemptions,
			COALESCE(SUM(discount_amount), 0)    AS total_discount,
			COALESCE(AVG(discount_amount), 0)    AS avg_discount,
			COUNT(DISTINCT user_id)              AS unique_users
		FROM coupon_usages
		WHERE coupon_id = ?
	`, couponID).Scan(&res).Error
	if dbErr != nil {
		return 0, 0, 0, 0, dbErr
	}
	return res.TotalRedemptions, res.TotalDiscount, res.AvgDiscount, res.UniqueUsers, nil
}

// GetDailyStats returns per-day redemption counts and discount totals for a coupon
// within the inclusive [start, end] date range.
func (r *couponUsageRepository) GetDailyStats(ctx context.Context, couponID uuid.UUID, start, end time.Time) ([]DailyStat, error) {
	type rawRow struct {
		Date        string
		Redemptions int
		Discount    float64
	}
	var rows []rawRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			TO_CHAR(used_at AT TIME ZONE 'UTC', 'YYYY-MM-DD') AS date,
			COUNT(*)                                           AS redemptions,
			COALESCE(SUM(discount_amount), 0)                 AS discount
		FROM coupon_usages
		WHERE coupon_id = ?
		  AND used_at >= ?
		  AND used_at < ?
		GROUP BY date
		ORDER BY date ASC
	`, couponID, start, end.Add(24*time.Hour)).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	stats := make([]DailyStat, 0, len(rows))
	for _, r := range rows {
		stats = append(stats, DailyStat{
			Date:        r.Date,
			Redemptions: r.Redemptions,
			Discount:    r.Discount,
		})
	}
	return stats, nil
}

// GetUsageAggregate returns per-coupon aggregated usage within [start, end).
func (r *couponUsageRepository) GetUsageAggregate(ctx context.Context, start, end time.Time) ([]UsageAggregate, error) {
	type rawRow struct {
		CouponID      uuid.UUID `gorm:"column:coupon_id"`
		Code          string    `gorm:"column:code"`
		Name          string    `gorm:"column:name"`
		Redemptions   int       `gorm:"column:redemptions"`
		UniqueUsers   int       `gorm:"column:unique_users"`
		DiscountTotal float64   `gorm:"column:discount_total"`
		OrderRevenue  float64   `gorm:"column:order_revenue"`
	}
	var rows []rawRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			cu.coupon_id,
			c.code,
			c.name,
			COUNT(*)                             AS redemptions,
			COUNT(DISTINCT cu.user_id)           AS unique_users,
			COALESCE(SUM(cu.discount_amount), 0) AS discount_total,
			COALESCE(SUM(cu.order_value), 0)     AS order_revenue
		FROM coupon_usages cu
		JOIN coupons c ON c.id = cu.coupon_id
		WHERE cu.used_at >= ?
		  AND cu.used_at < ?
		GROUP BY cu.coupon_id, c.code, c.name
		ORDER BY discount_total DESC
	`, start, end).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	aggs := make([]UsageAggregate, 0, len(rows))
	for _, r := range rows {
		aggs = append(aggs, UsageAggregate{
			CouponID:      r.CouponID,
			Code:          r.Code,
			Name:          r.Name,
			Redemptions:   r.Redemptions,
			UniqueUsers:   r.UniqueUsers,
			DiscountTotal: r.DiscountTotal,
			OrderRevenue:  r.OrderRevenue,
		})
	}
	return aggs, nil
}
