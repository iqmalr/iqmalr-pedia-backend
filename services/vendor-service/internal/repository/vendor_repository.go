package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/domain"
	"gorm.io/gorm"
)

// VendorStatsResult holds aggregate vendor counts for a date range.
type VendorStatsResult struct {
	TotalVendors    int64
	NewVendors      int64
	ApprovedVendors int64
}

type VendorRepository struct {
	db *gorm.DB
}

func NewVendorRepository(db *gorm.DB) *VendorRepository {
	return &VendorRepository{db: db}
}

type ListFilters struct {
	Search string
	Status string
	Sort   string
	Order  string
	Offset int
	Limit  int
}

func (r *VendorRepository) Create(ctx context.Context, v *domain.VendorStore) error {
	return r.db.WithContext(ctx).Create(v).Error
}

func (r *VendorRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.VendorStore, error) {
	var v domain.VendorStore
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&v).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &v, nil
}

func (r *VendorRepository) GetBySlug(ctx context.Context, slug string) (*domain.VendorStore, error) {
	var v domain.VendorStore
	err := r.db.WithContext(ctx).Where("slug = ?", slug).First(&v).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &v, nil
}

func (r *VendorRepository) ExistsByOwnerID(ctx context.Context, ownerID uuid.UUID) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&domain.VendorStore{}).Where("owner_id = ?", ownerID).Count(&n).Error
	return n > 0, err
}

func (r *VendorRepository) SlugExists(ctx context.Context, slug string) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&domain.VendorStore{}).Where("slug = ?", slug).Count(&n).Error
	return n > 0, err
}

func (r *VendorRepository) List(ctx context.Context, f ListFilters) ([]domain.VendorStore, int64, error) {
	q := r.db.WithContext(ctx).Model(&domain.VendorStore{})

	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.Search != "" {
		pat := "%" + f.Search + "%"
		q = q.Where("name ILIKE ?", pat)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sortCol := f.Sort
	if sortCol == "" {
		sortCol = "created_at"
	}
	ord := f.Order
	if ord != "asc" && ord != "desc" {
		ord = "desc"
	}
	q = q.Order(sortCol + " " + ord)

	var rows []domain.VendorStore
	if err := q.Offset(f.Offset).Limit(f.Limit).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (r *VendorRepository) FindActiveMembership(ctx context.Context, vendorID, userID uuid.UUID) (*domain.VendorUser, error) {
	var u domain.VendorUser
	err := r.db.WithContext(ctx).
		Where("vendor_id = ? AND user_id = ? AND is_active = ?", vendorID, userID, true).
		First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *VendorRepository) UpdateLogoURL(ctx context.Context, vendorID uuid.UUID, url string) error {
	res := r.db.WithContext(ctx).Model(&domain.VendorStore{}).Where("id = ?", vendorID).Update("logo_url", url)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *VendorRepository) UpdateBannerURL(ctx context.Context, vendorID uuid.UUID, url string) error {
	res := r.db.WithContext(ctx).Model(&domain.VendorStore{}).Where("id = ?", vendorID).Update("banner_url", url)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// UpdateProfileFields hanya mengubah kolom yang ada di fields (parsial).
func (r *VendorRepository) UpdateProfileFields(ctx context.Context, id uuid.UUID, fields map[string]interface{}) error {
	if len(fields) == 0 {
		return nil
	}
	res := r.db.WithContext(ctx).Model(&domain.VendorStore{}).Where("id = ?", id).Updates(fields)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *VendorRepository) Save(ctx context.Context, v *domain.VendorStore) error {
	return r.db.WithContext(ctx).Save(v).Error
}

// GetStats returns aggregate vendor counts.
// total_vendors:    COUNT of all non-deleted vendors.
// new_vendors:      COUNT where created_at is within [from, to).
// approved_vendors: COUNT where status = 'active' (approved vendors are in active status).
func (r *VendorRepository) GetStats(ctx context.Context, from, to time.Time) (VendorStatsResult, error) {
	type row struct {
		TotalVendors    int64
		NewVendors      int64
		ApprovedVendors int64
	}
	var res row
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*)                                                          AS total_vendors,
			COUNT(*) FILTER (WHERE created_at >= ? AND created_at < ?)      AS new_vendors,
			COUNT(*) FILTER (WHERE status = 'active')                        AS approved_vendors
		FROM vendor_stores
		WHERE deleted_at IS NULL
	`, from, to).Scan(&res).Error
	if err != nil {
		return VendorStatsResult{}, err
	}
	return VendorStatsResult{
		TotalVendors:    res.TotalVendors,
		NewVendors:      res.NewVendors,
		ApprovedVendors: res.ApprovedVendors,
	}, nil
}

// GetPendingCount returns the number of vendors awaiting approval (status = 'pending').
func (r *VendorRepository) GetPendingCount(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*)
		FROM vendor_stores
		WHERE status = 'pending'
		  AND deleted_at IS NULL
	`).Scan(&count).Error
	return count, err
}
