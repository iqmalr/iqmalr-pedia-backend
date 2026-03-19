package repository

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/domain"
	"gorm.io/gorm"
)

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(ctx context.Context, p *domain.Product) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *ProductRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	var p domain.Product
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProductRepository) GetBySlug(ctx context.Context, slug string, vendorID *uuid.UUID) (*domain.Product, error) {
	var p domain.Product
	q := r.db.WithContext(ctx).Where("slug = ?", slug)
	if vendorID != nil {
		q = q.Where("vendor_id = ?", *vendorID)
	}
	err := q.First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProductRepository) Update(ctx context.Context, p *domain.Product) error {
	res := r.db.WithContext(ctx).Model(&domain.Product{}).Where("id = ?", p.ID).Updates(map[string]interface{}{
		"category_id":         p.CategoryID,
		"name":                p.Name,
		"slug":                p.Slug,
		"sku":                 p.SKU,
		"description":       p.Description,
		"short_desc":          p.ShortDesc,
		"price":               p.Price,
		"compare_price":       p.ComparePrice,
		"cost_price":          p.CostPrice,
		"currency":            p.Currency,
		"stock_quantity":      p.StockQuantity,
		"stock_status":        p.StockStatus,
		"low_stock_threshold": p.LowStockThreshold,
		"track_inventory":     p.TrackInventory,
		"allow_backorder":     p.AllowBackorder,
		"weight":              p.Weight,
		"weight_unit":         p.WeightUnit,
		"dimensions":          p.Dimensions,
		"status":              p.Status,
		"is_featured":         p.IsFeatured,
		"is_digital":          p.IsDigital,
		"requires_shipping":   p.RequiresShipping,
		"brand":               p.Brand,
		"tags":                p.Tags,
		"meta_title":          p.MetaTitle,
		"meta_description":    p.MetaDescription,
		"meta_keywords":       p.MetaKeywords,
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *ProductRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Where("id = ?", id).Delete(&domain.Product{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *ProductRepository) CountByCategoryID(ctx context.Context, categoryID uuid.UUID) (int, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&domain.Product{}).Where("category_id = ?", categoryID).Count(&n).Error
	return int(n), err
}

func (r *ProductRepository) ExistsSlugForVendor(ctx context.Context, slug string, vendorID uuid.UUID, excludeID *uuid.UUID) (bool, error) {
	q := r.db.WithContext(ctx).Model(&domain.Product{}).Where("slug = ? AND vendor_id = ?", slug, vendorID)
	if excludeID != nil {
		q = q.Where("id != ?", *excludeID)
	}
	var count int64
	if err := q.Limit(1).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// ListProductsFilter for GET /products query params
type ListProductsFilter struct {
	Search      string
	VendorID    *uuid.UUID
	CategoryID  *uuid.UUID
	MinPrice    *float64
	MaxPrice    *float64
	Status      *string
	IsFeatured  *bool
	IsPublished *bool
	Sort        string // created_at, price, rating_avg, sold_count
	Order       string // asc, desc
	Limit       int
	Offset      int
}

func (r *ProductRepository) applyListFilter(db *gorm.DB, f ListProductsFilter) *gorm.DB {
	db = db.Model(&domain.Product{})
	if f.Search != "" {
		like := "%" + strings.TrimSpace(f.Search) + "%"
		db = db.Where("name ILIKE ? OR COALESCE(short_desc,'') ILIKE ? OR COALESCE(description,'') ILIKE ?", like, like, like)
	}
	if f.VendorID != nil {
		db = db.Where("vendor_id = ?", *f.VendorID)
	}
	if f.CategoryID != nil {
		db = db.Where("category_id = ?", *f.CategoryID)
	}
	if f.MinPrice != nil && *f.MinPrice >= 0 {
		db = db.Where("price >= ?", *f.MinPrice)
	}
	if f.MaxPrice != nil && *f.MaxPrice >= 0 {
		db = db.Where("price <= ?", *f.MaxPrice)
	}
	if f.Status != nil && *f.Status != "" {
		db = db.Where("status = ?", *f.Status)
	}
	if f.IsFeatured != nil {
		db = db.Where("is_featured = ?", *f.IsFeatured)
	}
	if f.IsPublished != nil {
		if *f.IsPublished {
			db = db.Where("published_at IS NOT NULL")
		} else {
			db = db.Where("published_at IS NULL")
		}
	}
	return db
}

func (r *ProductRepository) List(ctx context.Context, f ListProductsFilter) ([]*domain.Product, int64, error) {
	base := r.applyListFilter(r.db.WithContext(ctx), f)

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	orderBy := "created_at DESC"
	switch f.Sort {
	case "price":
		orderBy = "price " + orderDirProduct(f.Order)
	case "rating_avg":
		orderBy = "rating_avg " + orderDirProduct(f.Order)
	case "sold_count":
		orderBy = "total_sold " + orderDirProduct(f.Order)
	case "created_at":
		orderBy = "created_at " + orderDirProduct(f.Order)
	default:
		if f.Sort != "" {
			orderBy = "created_at " + orderDirProduct(f.Order)
		}
	}

	limit := f.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	listBase := r.applyListFilter(r.db.WithContext(ctx), f)
	var list []*domain.Product
	if err := listBase.Order(orderBy).Limit(limit).Offset(f.Offset).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func orderDirProduct(o string) string {
	if o == "asc" {
		return "ASC"
	}
	return "DESC"
}
