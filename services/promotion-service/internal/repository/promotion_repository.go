package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/domain"
	"gorm.io/gorm"
)

// PromotionFilter holds pagination and filtering parameters for promotion list queries.
type PromotionFilter struct {
	Page     int
	Limit    int
	Status   string
	Type     string
	Search   string
	Featured *bool
}

// PromotionRepository defines persistence operations for promotions.
type PromotionRepository interface {
	Create(ctx context.Context, p *domain.Promotion) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Promotion, error)
	List(ctx context.Context, filter PromotionFilter) ([]domain.Promotion, int64, error)
	Update(ctx context.Context, p *domain.Promotion) error
	Delete(ctx context.Context, id uuid.UUID) error
	AddProducts(ctx context.Context, products []domain.PromotionProduct) error
}

type promotionRepository struct {
	db *gorm.DB
}

// NewPromotionRepository returns a PromotionRepository backed by the given *gorm.DB.
func NewPromotionRepository(db *gorm.DB) PromotionRepository {
	return &promotionRepository{db: db}
}

func (r *promotionRepository) Create(ctx context.Context, p *domain.Promotion) error {
	return r.db.WithContext(ctx).Create(p).Error
}

// FindByID loads a promotion by primary key and preloads its Products slice.
func (r *promotionRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Promotion, error) {
	var p domain.Promotion
	err := r.db.WithContext(ctx).
		Preload("Products").
		Where("id = ?", id).
		First(&p).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *promotionRepository) List(ctx context.Context, filter PromotionFilter) ([]domain.Promotion, int64, error) {
	q := r.db.WithContext(ctx).Model(&domain.Promotion{})

	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}
	if filter.Type != "" {
		q = q.Where("type = ?", filter.Type)
	}
	if filter.Search != "" {
		pat := "%" + filter.Search + "%"
		q = q.Where("name ILIKE ? OR slug ILIKE ?", pat, pat)
	}
	if filter.Featured != nil {
		q = q.Where("is_featured = ?", *filter.Featured)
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

	var promotions []domain.Promotion
	if err := q.Order("created_at DESC").Offset(offset).Limit(limit).Find(&promotions).Error; err != nil {
		return nil, 0, err
	}
	return promotions, total, nil
}

func (r *promotionRepository) Update(ctx context.Context, p *domain.Promotion) error {
	return r.db.WithContext(ctx).Save(p).Error
}

// Delete performs a GORM soft delete on the promotion.
func (r *promotionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&domain.Promotion{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// AddProducts inserts a batch of PromotionProduct rows in a single statement.
func (r *promotionRepository) AddProducts(ctx context.Context, products []domain.PromotionProduct) error {
	if len(products) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&products).Error
}
