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
// approved_vendors: COUNT where verification_status = 'approved'.
func (r *VendorRepository) GetStats(ctx context.Context, from, to time.Time) (VendorStatsResult, error) {
	type row struct {
		TotalVendors    int64
		NewVendors      int64
		ApprovedVendors int64
	}
	var res row
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*)                                                               AS total_vendors,
			COUNT(*) FILTER (WHERE created_at >= ? AND created_at < ?)           AS new_vendors,
			COUNT(*) FILTER (WHERE verification_status = 'approved')              AS approved_vendors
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

// GetPendingCount returns the number of vendors awaiting approval (verification_status = 'pending').
func (r *VendorRepository) GetPendingCount(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*)
		FROM vendor_stores
		WHERE verification_status = 'pending'
		  AND deleted_at IS NULL
	`).Scan(&count).Error
	return count, err
}

// ErrVendorStateConflict is returned when a state-transition guard fails (rows-affected = 0).
var ErrVendorStateConflict = errors.New("vendor is not in the required state for this operation")

// ErrVendorNotFound is returned when a vendor record does not exist (or is soft-deleted).
var ErrVendorNotFound = errors.New("vendor not found")

// ListVendorsFilter holds all filter/sort/pagination params for the admin vendor list.
type ListVendorsFilter struct {
	Search             string
	VerificationStatus string
	Status             string
	Sort               string
	Order              string
	Offset             int
	Limit              int
}

// CheckActive returns the current verification_status and whether the vendor is
// considered active (verification_status='approved' AND deleted_at IS NULL).
// found=false when no row matches.
func (r *VendorRepository) CheckActive(ctx context.Context, id uuid.UUID) (verificationStatus string, isActive bool, found bool, err error) {
	type row struct {
		VerificationStatus string
		DeletedAt          *time.Time
	}
	var res row
	dbErr := r.db.WithContext(ctx).Raw(`
		SELECT verification_status, deleted_at
		FROM vendor_stores
		WHERE id = ?
	`, id).Scan(&res).Error
	if dbErr != nil {
		return "", false, false, dbErr
	}
	// GORM Scan into a raw struct returns zero-value when no row matches; detect via empty status.
	if res.VerificationStatus == "" {
		return "", false, false, nil
	}
	active := res.VerificationStatus == "approved" && res.DeletedAt == nil
	return res.VerificationStatus, active, true, nil
}

// ListWithFilters returns vendors matching the admin-level filter criteria.
func (r *VendorRepository) ListWithFilters(ctx context.Context, f ListVendorsFilter) ([]domain.VendorStore, int64, error) {
	q := r.db.WithContext(ctx).Model(&domain.VendorStore{})

	if f.VerificationStatus != "" {
		q = q.Where("verification_status = ?", f.VerificationStatus)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.Search != "" {
		pat := "%" + f.Search + "%"
		q = q.Where("name ILIKE ? OR contact_email ILIKE ?", pat, pat)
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

	var rows []domain.VendorStore
	if err := q.Order(sortCol + " " + ord).Offset(f.Offset).Limit(f.Limit).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// VendorPerformanceRow holds per-vendor performance metrics for the admin report.
type VendorPerformanceRow struct {
	VendorID            string  `json:"vendor_id"`
	Name                string  `json:"name"`
	AvgRating           float64 `json:"avg_rating"`
	AvgResponseTimeHours float64 `json:"avg_response_time_hours"` // TODO(M6): no backing column yet; always 0
}

// VendorPerformanceFilter holds filter, sort, and pagination parameters.
type VendorPerformanceFilter struct {
	From   time.Time
	To     time.Time
	Page   int
	Limit  int
	Sort   string // vendor column name; validated in handler
	Order  string // asc | desc
}

// GetPerformance returns a paginated, sortable list of vendor performance metrics.
// avg_response_time_hours is always 0.0 — no backing column exists yet.
func (r *VendorRepository) GetPerformance(ctx context.Context, f VendorPerformanceFilter) ([]VendorPerformanceRow, int64, error) {
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 50
	}
	if f.Page <= 0 {
		f.Page = 1
	}

	// Allowed sort columns to prevent SQL injection.
	allowedSort := map[string]bool{
		"name":       true,
		"avg_rating": true,
		"created_at": true,
	}
	sortCol := "name"
	if allowedSort[f.Sort] {
		sortCol = f.Sort
	}
	ord := "asc"
	if f.Order == "desc" {
		ord = "desc"
	}

	offset := (f.Page - 1) * f.Limit

	var total int64
	if err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*)
		FROM vendor_stores
		WHERE deleted_at IS NULL
	`).Scan(&total).Error; err != nil {
		return nil, 0, err
	}

	type rawRow struct {
		VendorID  string
		Name      string
		AvgRating float64
	}
	var rows []rawRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			id::text       AS vendor_id,
			name           AS name,
			rating_avg     AS avg_rating
		FROM vendor_stores
		WHERE deleted_at IS NULL
		ORDER BY `+sortCol+` `+ord+`
		LIMIT ? OFFSET ?
	`, f.Limit, offset).Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}

	result := make([]VendorPerformanceRow, 0, len(rows))
	for _, rw := range rows {
		result = append(result, VendorPerformanceRow{
			VendorID:             rw.VendorID,
			Name:                 rw.Name,
			AvgRating:            rw.AvgRating,
			AvgResponseTimeHours: 0, // TODO(M6): populate when avg_response_time_hours column is added
		})
	}
	return result, total, nil
}

// GetFull returns the complete vendor record including all management fields.
func (r *VendorRepository) GetFull(ctx context.Context, id uuid.UUID) (*domain.VendorStore, error) {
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

// Approve transitions a vendor from pending → approved.
// Returns ErrVendorStateConflict if the vendor is not currently pending.
func (r *VendorRepository) Approve(ctx context.Context, id, adminID uuid.UUID, notes string) error {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).Exec(`
		UPDATE vendor_stores
		SET verification_status  = 'approved',
		    verification_notes   = ?,
		    verified_at          = ?,
		    verified_by_admin_id = ?,
		    updated_at           = ?
		WHERE id = ?
		  AND verification_status = 'pending'
		  AND deleted_at IS NULL
	`, notes, now, adminID, now, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrVendorStateConflict
	}
	return nil
}

// Reject transitions a vendor from pending → rejected.
// Returns ErrVendorStateConflict if the vendor is not currently pending.
func (r *VendorRepository) Reject(ctx context.Context, id, adminID uuid.UUID, reason string) error {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).Exec(`
		UPDATE vendor_stores
		SET verification_status  = 'rejected',
		    verification_notes   = ?,
		    verified_at          = ?,
		    verified_by_admin_id = ?,
		    updated_at           = ?
		WHERE id = ?
		  AND verification_status = 'pending'
		  AND deleted_at IS NULL
	`, reason, now, adminID, now, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrVendorStateConflict
	}
	return nil
}

// Suspend transitions a vendor from approved → suspended.
// Returns ErrVendorStateConflict if the vendor is not currently approved.
func (r *VendorRepository) Suspend(ctx context.Context, id, adminID uuid.UUID, reason string) error {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).Exec(`
		UPDATE vendor_stores
		SET verification_status  = 'suspended',
		    verification_notes   = ?,
		    verified_by_admin_id = ?,
		    updated_at           = ?
		WHERE id = ?
		  AND verification_status = 'approved'
		  AND deleted_at IS NULL
	`, reason, adminID, now, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrVendorStateConflict
	}
	return nil
}

// Activate transitions a vendor from suspended → approved.
// Returns ErrVendorStateConflict if the vendor is not currently suspended.
func (r *VendorRepository) Activate(ctx context.Context, id, adminID uuid.UUID) error {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).Exec(`
		UPDATE vendor_stores
		SET verification_status  = 'approved',
		    verification_notes   = NULL,
		    verified_by_admin_id = ?,
		    updated_at           = ?
		WHERE id = ?
		  AND verification_status = 'suspended'
		  AND deleted_at IS NULL
	`, adminID, now, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrVendorStateConflict
	}
	return nil
}

// UpdateCommission sets the commission_rate for a vendor.
// rate must be in [0, 100] — validated at the handler layer.
func (r *VendorRepository) UpdateCommission(ctx context.Context, id uuid.UUID, rate float64) error {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).Exec(`
		UPDATE vendor_stores
		SET commission_rate = ?,
		    updated_at      = ?
		WHERE id = ?
		  AND deleted_at IS NULL
	`, rate, now, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrVendorNotFound
	}
	return nil
}
