package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/domain"
	"gorm.io/gorm"
)

// BannerFilter holds pagination and filtering parameters for banner list queries.
type BannerFilter struct {
	Page     int
	Limit    int
	Position string
	Status   string
}

// BannerRepository defines persistence operations for banners.
type BannerRepository interface {
	Create(ctx context.Context, b *domain.Banner) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Banner, error)
	List(ctx context.Context, filter BannerFilter) ([]domain.Banner, int64, error)
	Update(ctx context.Context, b *domain.Banner) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindActiveByPosition(ctx context.Context, position string) ([]domain.Banner, error)
	IncrementClick(ctx context.Context, id uuid.UUID) error
	IncrementImpression(ctx context.Context, id uuid.UUID) error
}

type bannerRepository struct {
	db *gorm.DB
}

// NewBannerRepository returns a BannerRepository backed by the given *gorm.DB.
func NewBannerRepository(db *gorm.DB) BannerRepository {
	return &bannerRepository{db: db}
}

func (r *bannerRepository) Create(ctx context.Context, b *domain.Banner) error {
	return r.db.WithContext(ctx).Create(b).Error
}

func (r *bannerRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Banner, error) {
	var b domain.Banner
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&b).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &b, nil
}

func (r *bannerRepository) List(ctx context.Context, filter BannerFilter) ([]domain.Banner, int64, error) {
	q := r.db.WithContext(ctx).Model(&domain.Banner{})

	if filter.Position != "" {
		q = q.Where("position = ?", filter.Position)
	}
	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Limit
	if limit < 1 {
		limit = 20
	}
	offset := (page - 1) * limit

	var banners []domain.Banner
	if err := q.Order("sort_order ASC, created_at DESC").Offset(offset).Limit(limit).Find(&banners).Error; err != nil {
		return nil, 0, err
	}
	return banners, total, nil
}

func (r *bannerRepository) Update(ctx context.Context, b *domain.Banner) error {
	return r.db.WithContext(ctx).Save(b).Error
}

// Delete performs a GORM soft delete on the banner.
func (r *bannerRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&domain.Banner{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// FindActiveByPosition returns all active banners for a given position whose
// scheduling window is valid at the current moment (or has no scheduling window).
// Results are ordered by sort_order ascending.
func (r *bannerRepository) FindActiveByPosition(ctx context.Context, position string) ([]domain.Banner, error) {
	now := time.Now().UTC()
	var banners []domain.Banner
	err := r.db.WithContext(ctx).
		Where(`position = ?
			AND status = 'active'
			AND (start_date IS NULL OR start_date <= ?)
			AND (end_date   IS NULL OR end_date   >= ?)`,
			position, now, now).
		Order("sort_order ASC").
		Find(&banners).Error
	if err != nil {
		return nil, err
	}
	return banners, nil
}

// IncrementClick atomically increments click_count by 1 for the given banner.
func (r *bannerRepository) IncrementClick(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Exec(`
		UPDATE banners
		SET click_count = click_count + 1,
		    updated_at  = NOW()
		WHERE id = ?
		  AND deleted_at IS NULL
	`, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// IncrementImpression atomically increments impression_count by 1 for the given banner.
func (r *bannerRepository) IncrementImpression(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Exec(`
		UPDATE banners
		SET impression_count = impression_count + 1,
		    updated_at       = NOW()
		WHERE id = ?
		  AND deleted_at IS NULL
	`, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
