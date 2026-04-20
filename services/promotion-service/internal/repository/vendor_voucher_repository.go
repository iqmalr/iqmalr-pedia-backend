package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/domain"
	"gorm.io/gorm"
)

// VendorVoucherFilter holds filtering parameters for vendor voucher list queries.
type VendorVoucherFilter struct {
	VendorID  uuid.UUID
	Page      int
	Limit     int
	Status    string
	Search    string
	SortBy    string
	SortOrder string
}

// VendorVoucherRepository defines all persistence operations for vendor vouchers.
type VendorVoucherRepository interface {
	Create(ctx context.Context, v *domain.VendorVoucher) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.VendorVoucher, error)
	FindByCode(ctx context.Context, code string) (*domain.VendorVoucher, error)
	List(ctx context.Context, filter VendorVoucherFilter) ([]domain.VendorVoucher, int64, error)
	ListPublicByVendorSlug(ctx context.Context, vendorID uuid.UUID, page, limit int) ([]domain.VendorVoucher, int64, error)
	Update(ctx context.Context, v *domain.VendorVoucher) error
	Delete(ctx context.Context, id uuid.UUID) error
	ReplaceProducts(ctx context.Context, voucherID uuid.UUID, productIDs []uuid.UUID) error
	GetProductIDs(ctx context.Context, voucherID uuid.UUID) ([]uuid.UUID, error)
}

// VendorVoucherUsageRepository defines persistence operations for usage tracking.
type VendorVoucherUsageRepository interface {
	Create(ctx context.Context, u *domain.VendorVoucherUsage) error
	CountByUserAndVoucher(ctx context.Context, userID, voucherID uuid.UUID) (int64, error)
	DeleteByOrderAndVoucher(ctx context.Context, orderID, voucherID uuid.UUID) error
	GetStatsByVoucher(ctx context.Context, voucherID uuid.UUID) (totalUsage int, totalDiscount float64, avgDiscount float64, totalOrderValue float64, avgOrderValue float64, uniqueUsers int, err error)
	GetDailyStats(ctx context.Context, voucherID uuid.UUID, start, end time.Time) ([]DailyStat, error)
}

// --- VendorVoucherRepository implementation ---

type vendorVoucherRepository struct {
	db *gorm.DB
}

func NewVendorVoucherRepository(db *gorm.DB) VendorVoucherRepository {
	return &vendorVoucherRepository{db: db}
}

func (r *vendorVoucherRepository) Create(ctx context.Context, v *domain.VendorVoucher) error {
	return r.db.WithContext(ctx).Create(v).Error
}

func (r *vendorVoucherRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.VendorVoucher, error) {
	var v domain.VendorVoucher
	err := r.db.WithContext(ctx).Preload("Products").Where("id = ?", id).First(&v).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &v, nil
}

func (r *vendorVoucherRepository) FindByCode(ctx context.Context, code string) (*domain.VendorVoucher, error) {
	var v domain.VendorVoucher
	err := r.db.WithContext(ctx).Preload("Products").Where("code = ?", code).First(&v).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &v, nil
}

func (r *vendorVoucherRepository) List(ctx context.Context, filter VendorVoucherFilter) ([]domain.VendorVoucher, int64, error) {
	q := r.db.WithContext(ctx).Model(&domain.VendorVoucher{}).Where("vendor_id = ?", filter.VendorID)

	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}
	if filter.Search != "" {
		pat := "%" + filter.Search + "%"
		q = q.Where("name ILIKE ? OR code ILIKE ?", pat, pat)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sortCol := filter.SortBy
	if sortCol == "" {
		sortCol = "created_at"
	}
	sortDir := filter.SortOrder
	if sortDir != "asc" {
		sortDir = "desc"
	}
	q = q.Order(sortCol + " " + sortDir)

	page := filter.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Limit
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	var vouchers []domain.VendorVoucher
	if err := q.Offset(offset).Limit(limit).Find(&vouchers).Error; err != nil {
		return nil, 0, err
	}
	return vouchers, total, nil
}

func (r *vendorVoucherRepository) ListPublicByVendorSlug(ctx context.Context, vendorID uuid.UUID, page, limit int) ([]domain.VendorVoucher, int64, error) {
	now := time.Now().UTC()
	q := r.db.WithContext(ctx).Model(&domain.VendorVoucher{}).
		Where("vendor_id = ? AND is_public = TRUE AND status = 'active' AND start_date <= ? AND end_date > ? AND (usage_limit IS NULL OR usage_count < usage_limit)", vendorID, now, now)

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 50 {
		limit = 10
	}
	offset := (page - 1) * limit

	var vouchers []domain.VendorVoucher
	if err := q.Order("end_date ASC").Offset(offset).Limit(limit).Find(&vouchers).Error; err != nil {
		return nil, 0, err
	}
	return vouchers, total, nil
}

func (r *vendorVoucherRepository) Update(ctx context.Context, v *domain.VendorVoucher) error {
	return r.db.WithContext(ctx).Save(v).Error
}

func (r *vendorVoucherRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&domain.VendorVoucher{}).Where("id = ?", id).
		Updates(map[string]any{"status": "disabled", "updated_at": time.Now().UTC()}).Error
}

func (r *vendorVoucherRepository) ReplaceProducts(ctx context.Context, voucherID uuid.UUID, productIDs []uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("voucher_id = ?", voucherID).Delete(&domain.VendorVoucherProduct{}).Error; err != nil {
			return err
		}
		for _, pid := range productIDs {
			p := domain.VendorVoucherProduct{
				ID:        uuid.New(),
				VoucherID: voucherID,
				ProductID: pid,
				CreatedAt: time.Now().UTC(),
			}
			if err := tx.Create(&p).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *vendorVoucherRepository) GetProductIDs(ctx context.Context, voucherID uuid.UUID) ([]uuid.UUID, error) {
	var products []domain.VendorVoucherProduct
	if err := r.db.WithContext(ctx).Where("voucher_id = ?", voucherID).Find(&products).Error; err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(products))
	for i, p := range products {
		ids[i] = p.ProductID
	}
	return ids, nil
}

// --- VendorVoucherUsageRepository implementation ---

type vendorVoucherUsageRepository struct {
	db *gorm.DB
}

func NewVendorVoucherUsageRepository(db *gorm.DB) VendorVoucherUsageRepository {
	return &vendorVoucherUsageRepository{db: db}
}

func (r *vendorVoucherUsageRepository) Create(ctx context.Context, u *domain.VendorVoucherUsage) error {
	return r.db.WithContext(ctx).Create(u).Error
}

func (r *vendorVoucherUsageRepository) CountByUserAndVoucher(ctx context.Context, userID, voucherID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&domain.VendorVoucherUsage{}).
		Where("user_id = ? AND voucher_id = ?", userID, voucherID).
		Count(&count).Error
	return count, err
}

func (r *vendorVoucherUsageRepository) DeleteByOrderAndVoucher(ctx context.Context, orderID, voucherID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Where("order_id = ? AND voucher_id = ?", orderID, voucherID).
		Delete(&domain.VendorVoucherUsage{}).Error
}

func (r *vendorVoucherUsageRepository) GetStatsByVoucher(ctx context.Context, voucherID uuid.UUID) (totalUsage int, totalDiscount float64, avgDiscount float64, totalOrderValue float64, avgOrderValue float64, uniqueUsers int, err error) {
	type row struct {
		TotalUsage      int
		TotalDiscount   float64
		AvgDiscount     float64
		TotalOrderValue float64
		AvgOrderValue   float64
		UniqueUsers     int
	}
	var res row
	dbErr := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*)                             AS total_usage,
			COALESCE(SUM(discount_amount), 0)    AS total_discount,
			COALESCE(AVG(discount_amount), 0)    AS avg_discount,
			COALESCE(SUM(order_value), 0)        AS total_order_value,
			COALESCE(AVG(order_value), 0)        AS avg_order_value,
			COUNT(DISTINCT user_id)              AS unique_users
		FROM vendor_voucher_usages
		WHERE voucher_id = ?
	`, voucherID).Scan(&res).Error
	if dbErr != nil {
		return 0, 0, 0, 0, 0, 0, dbErr
	}
	return res.TotalUsage, res.TotalDiscount, res.AvgDiscount, res.TotalOrderValue, res.AvgOrderValue, res.UniqueUsers, nil
}

func (r *vendorVoucherUsageRepository) GetDailyStats(ctx context.Context, voucherID uuid.UUID, start, end time.Time) ([]DailyStat, error) {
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
		FROM vendor_voucher_usages
		WHERE voucher_id = ?
		  AND used_at >= ?
		  AND used_at < ?
		GROUP BY date
		ORDER BY date ASC
	`, voucherID, start, end.Add(24*time.Hour)).Scan(&rows).Error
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
