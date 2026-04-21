package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/domain"
	"gorm.io/gorm"
)

type CategoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) Create(ctx context.Context, c *domain.Category) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *CategoryRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Category, error) {
	var c domain.Category
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&c).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CategoryRepository) GetBySlug(ctx context.Context, slug string) (*domain.Category, error) {
	var c domain.Category
	err := r.db.WithContext(ctx).Where("slug = ?", slug).First(&c).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

type ListCategoriesFilter struct {
	ParentID *uuid.UUID
	Level    *int
	IsActive *bool
	Sort     string
	Order    string
}

func (r *CategoryRepository) List(ctx context.Context, f ListCategoriesFilter) ([]*domain.Category, error) {
	q := r.db.WithContext(ctx).Model(&domain.Category{})
	if f.ParentID != nil {
		q = q.Where("parent_id IS NOT DISTINCT FROM ?", f.ParentID)
	}
	if f.Level != nil {
		q = q.Where("level = ?", *f.Level)
	}
	if f.IsActive != nil {
		q = q.Where("is_active = ?", *f.IsActive)
	}

	orderBy := "position ASC, name ASC"
	if f.Sort != "" {
		switch f.Sort {
		case "name":
			orderBy = "name " + orderDir(f.Order)
		case "position", "sort_order":
			orderBy = "position " + orderDir(f.Order)
		}
	}
	q = q.Order(orderBy)

	var list []*domain.Category
	if err := q.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *CategoryRepository) ListRoots(ctx context.Context, activeOnly bool) ([]*domain.Category, error) {
	q := r.db.WithContext(ctx).Model(&domain.Category{}).Where("parent_id IS NULL")
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	q = q.Order("position ASC, name ASC")

	var list []*domain.Category
	if err := q.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *CategoryRepository) ListChildren(ctx context.Context, parentID uuid.UUID, activeOnly bool) ([]*domain.Category, error) {
	q := r.db.WithContext(ctx).Model(&domain.Category{}).Where("parent_id = ?", parentID)
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	q = q.Order("position ASC, name ASC")

	var list []*domain.Category
	if err := q.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *CategoryRepository) Update(ctx context.Context, c *domain.Category) error {
	res := r.db.WithContext(ctx).Model(&domain.Category{}).Where("id = ?", c.ID).Updates(map[string]interface{}{
		"name":             c.Name,
		"description":      c.Description,
		"icon_url":         c.IconURL,
		"image_url":        c.ImageURL,
		"position":         c.Position,
		"is_active":        c.IsActive,
		"is_featured":      c.IsFeatured,
		"meta_title":       c.MetaTitle,
		"meta_description": c.MetaDescription,
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *CategoryRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Where("id = ?", id).Delete(&domain.Category{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *CategoryRepository) ExistsSlug(ctx context.Context, slug string, excludeID *uuid.UUID) (bool, error) {
	q := r.db.WithContext(ctx).Model(&domain.Category{}).Where("slug = ?", slug)
	if excludeID != nil {
		q = q.Where("id != ?", *excludeID)
	}
	var count int64
	if err := q.Limit(1).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func orderDir(o string) string {
	if o == "desc" {
		return "DESC"
	}
	return "ASC"
}
