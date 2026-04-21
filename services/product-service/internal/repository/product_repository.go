package repository

import (
	"context"
	"errors"
	"strings"
	"time"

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

func (r *ProductRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	res := r.db.WithContext(ctx).Model(&domain.Product{}).Where("id = ? AND deleted_at IS NULL", id).Updates(map[string]interface{}{
		"status":     status,
		"updated_at": time.Now().UTC(),
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *ProductRepository) SetPublishedAt(ctx context.Context, id uuid.UUID, publishedAt *time.Time) error {
	res := r.db.WithContext(ctx).Model(&domain.Product{}).Where("id = ? AND deleted_at IS NULL", id).Updates(map[string]interface{}{
		"published_at": publishedAt,
		"updated_at":   time.Now().UTC(),
	})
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

func (r *ProductRepository) ListImagesByProductID(ctx context.Context, productID uuid.UUID) ([]*domain.ProductImage, error) {
	var list []*domain.ProductImage
	err := r.db.WithContext(ctx).
		Where("product_id = ? AND deleted_at IS NULL", productID).
		Order("position ASC, created_at ASC").
		Find(&list).Error
	return list, err
}

func (r *ProductRepository) GetPrimaryImageByProductID(ctx context.Context, productID uuid.UUID) (*domain.ProductImage, error) {
	var img domain.ProductImage
	err := r.db.WithContext(ctx).
		Where("product_id = ? AND is_primary = ? AND deleted_at IS NULL", productID, true).
		Order("position ASC, created_at ASC").
		First(&img).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &img, nil
}

func (r *ProductRepository) ListVariantsByProductID(ctx context.Context, productID uuid.UUID) ([]*domain.ProductVariant, error) {
	var list []*domain.ProductVariant
	err := r.db.WithContext(ctx).
		Where("product_id = ? AND deleted_at IS NULL", productID).
		Order("is_default DESC, created_at ASC").
		Find(&list).Error
	return list, err
}

func (r *ProductRepository) ListAttributesByProductID(ctx context.Context, productID uuid.UUID) ([]*domain.ProductAttribute, error) {
	var list []*domain.ProductAttribute
	err := r.db.WithContext(ctx).
		Where("product_id = ?", productID).
		Order("sort_order ASC, attribute_key ASC").
		Find(&list).Error
	return list, err
}

// AttributeRow for bulk replace attributes
type AttributeRow struct {
	ProductID      uuid.UUID
	AttributeKey   string
	AttributeValue string
	DisplayName    string
}

func (r *ProductRepository) ReplaceAttributesByProductID(ctx context.Context, productID uuid.UUID, attrs []AttributeRow) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("product_id = ?", productID).Delete(&domain.ProductAttribute{}).Error; err != nil {
			return err
		}
		now := time.Now().UTC()
		for i, a := range attrs {
			var disp *string
			if s := strings.TrimSpace(a.DisplayName); s != "" {
				disp = &s
			}
			row := domain.ProductAttribute{
				ID:             uuid.New(),
				ProductID:      productID,
				AttributeKey:   a.AttributeKey,
				AttributeValue: a.AttributeValue,
				DisplayName:    disp,
				SortOrder:      i,
				CreatedAt:      now,
				UpdatedAt:      now,
			}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// --- Product variants ---

func (r *ProductRepository) VariantSKUExists(ctx context.Context, vendorID uuid.UUID, sku string, excludeID *uuid.UUID) (bool, error) {
	sku = strings.TrimSpace(sku)
	if sku == "" {
		return false, nil
	}
	q := r.db.WithContext(ctx).Model(&domain.ProductVariant{}).
		Where("vendor_id = ? AND sku = ? AND deleted_at IS NULL", vendorID, sku)
	if excludeID != nil {
		q = q.Where("id != ?", *excludeID)
	}
	var n int64
	if err := q.Count(&n).Error; err != nil {
		return false, err
	}
	return n > 0, nil
}

func (r *ProductRepository) CreateVariant(ctx context.Context, v *domain.ProductVariant) error {
	return r.db.WithContext(ctx).Create(v).Error
}

func (r *ProductRepository) GetVariantByIDForProduct(ctx context.Context, productID, variantID uuid.UUID) (*domain.ProductVariant, error) {
	var v domain.ProductVariant
	err := r.db.WithContext(ctx).
		Where("id = ? AND product_id = ? AND deleted_at IS NULL", variantID, productID).
		First(&v).Error
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *ProductRepository) SaveVariant(ctx context.Context, v *domain.ProductVariant) error {
	return r.db.WithContext(ctx).Save(v).Error
}

func (r *ProductRepository) SoftDeleteVariant(ctx context.Context, productID, variantID uuid.UUID) error {
	res := r.db.WithContext(ctx).
		Where("id = ? AND product_id = ?", variantID, productID).
		Delete(&domain.ProductVariant{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// --- Product images ---

func (r *ProductRepository) NextImagePosition(ctx context.Context, productID uuid.UUID) (int, error) {
	var m int
	err := r.db.WithContext(ctx).Raw(
		`SELECT COALESCE(MAX(position), -1) FROM product_images WHERE product_id = ? AND deleted_at IS NULL`,
		productID,
	).Scan(&m).Error
	if err != nil {
		return 0, err
	}
	return m + 1, nil
}

func (r *ProductRepository) CreateProductImage(ctx context.Context, img *domain.ProductImage) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if img.IsPrimary {
			if err := tx.Model(&domain.ProductImage{}).
				Where("product_id = ? AND deleted_at IS NULL", img.ProductID).
				Update("is_primary", false).Error; err != nil {
				return err
			}
		}
		return tx.Create(img).Error
	})
}

func (r *ProductRepository) GetImageByIDForProduct(ctx context.Context, productID, imageID uuid.UUID) (*domain.ProductImage, error) {
	var img domain.ProductImage
	err := r.db.WithContext(ctx).
		Where("id = ? AND product_id = ? AND deleted_at IS NULL", imageID, productID).
		First(&img).Error
	if err != nil {
		return nil, err
	}
	return &img, nil
}

func (r *ProductRepository) PatchProductImage(ctx context.Context, productID, imageID uuid.UUID, alt *string, pos *int, primary *bool) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var img domain.ProductImage
		if err := tx.Where("id = ? AND product_id = ? AND deleted_at IS NULL", imageID, productID).First(&img).Error; err != nil {
			return err
		}
		if primary != nil && *primary {
			if err := tx.Model(&domain.ProductImage{}).
				Where("product_id = ? AND deleted_at IS NULL", productID).
				Update("is_primary", false).Error; err != nil {
				return err
			}
		}
		up := map[string]interface{}{}
		if alt != nil {
			up["alt_text"] = *alt
		}
		if pos != nil {
			up["position"] = *pos
		}
		if primary != nil {
			up["is_primary"] = *primary
		}
		if len(up) == 0 {
			return nil
		}
		return tx.Model(&domain.ProductImage{}).Where("id = ?", imageID).Updates(up).Error
	})
}

func (r *ProductRepository) SetPrimaryProductImage(ctx context.Context, productID, imageID uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var img domain.ProductImage
		if err := tx.Where("id = ? AND product_id = ? AND deleted_at IS NULL", imageID, productID).First(&img).Error; err != nil {
			return err
		}
		if err := tx.Model(&domain.ProductImage{}).
			Where("product_id = ? AND deleted_at IS NULL", productID).
			Update("is_primary", false).Error; err != nil {
			return err
		}
		return tx.Model(&domain.ProductImage{}).Where("id = ?", imageID).Update("is_primary", true).Error
	})
}

func (r *ProductRepository) SoftDeleteProductImage(ctx context.Context, productID, imageID uuid.UUID) error {
	res := r.db.WithContext(ctx).
		Where("id = ? AND product_id = ?", imageID, productID).
		Delete(&domain.ProductImage{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// CountLowStock returns the number of active products whose stock_quantity is below the given threshold.
// Active products are those with status = 'active' and no soft-delete.
func (r *ProductRepository) CountLowStock(ctx context.Context, threshold int) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*)
		FROM products
		WHERE stock_quantity < ?
		  AND status = 'active'
		  AND deleted_at IS NULL
	`, threshold).Scan(&count).Error
	return count, err
}

// CountByVendorIDs returns a map of vendor_id -> count of active (status='active', not soft-deleted) products
// for each of the given vendor IDs. IDs with no matching products are included with a zero count.
func (r *ProductRepository) CountByVendorIDs(ctx context.Context, vendorIDs []uuid.UUID) (map[string]int64, error) {
	result := make(map[string]int64, len(vendorIDs))
	for _, id := range vendorIDs {
		result[id.String()] = 0
	}
	if len(vendorIDs) == 0 {
		return result, nil
	}

	type row struct {
		VendorID string `gorm:"column:vendor_id"`
		Count    int64  `gorm:"column:count"`
	}
	var rows []row
	err := r.db.WithContext(ctx).Raw(`
		SELECT vendor_id::text, COUNT(*) AS count
		FROM products
		WHERE vendor_id = ANY(?)
		  AND status = 'active'
		  AND deleted_at IS NULL
		GROUP BY vendor_id
	`, vendorIDs).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, rw := range rows {
		result[rw.VendorID] = rw.Count
	}
	return result, nil
}

// -----------------------------------------------------------------------
// Moderation filter
// -----------------------------------------------------------------------

// ModerationFilter holds the query parameters for the admin moderation list.
type ModerationFilter struct {
	Status     string
	VendorID   *uuid.UUID
	CategoryID *uuid.UUID
	From       *time.Time
	To         *time.Time
	Page       int
	Limit      int
}

// ListForModeration returns products for the admin moderation queue, oldest-first.
// When Status is empty, all non-approved products are returned.
func (r *ProductRepository) ListForModeration(ctx context.Context, f ModerationFilter) ([]*domain.Product, int64, error) {
	base := r.db.WithContext(ctx).Model(&domain.Product{}).Where("deleted_at IS NULL")

	if f.Status != "" {
		base = base.Where("moderation_status = ?", f.Status)
	} else {
		base = base.Where("moderation_status != ?", "approved")
	}
	if f.VendorID != nil {
		base = base.Where("vendor_id = ?", *f.VendorID)
	}
	if f.CategoryID != nil {
		base = base.Where("category_id = ?", *f.CategoryID)
	}
	if f.From != nil {
		base = base.Where("created_at >= ?", *f.From)
	}
	if f.To != nil {
		base = base.Where("created_at <= ?", *f.To)
	}

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	limit := f.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	page := f.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	var list []*domain.Product
	if err := base.Order("created_at ASC").Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// GetForAdmin fetches the full product record including moderation fields.
// Soft-deleted products are excluded.
func (r *ProductRepository) GetForAdmin(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	var p domain.Product
	err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// Moderate applies a moderation action to a product and returns the updated product.
// Transitions:
//   - approve        → moderation_status=approved, is_active=true
//   - reject         → moderation_status=rejected, is_active=false
//   - request_changes → moderation_status=changes_requested
//   - takedown       → moderation_status=taken_down, is_active=false  (immediate listing removal)
//
// Returns gorm.ErrRecordNotFound when the product does not exist.
func (r *ProductRepository) Moderate(ctx context.Context, id uuid.UUID, action, notes string, adminID uuid.UUID) (*domain.Product, error) {
	now := time.Now().UTC()

	updates := map[string]interface{}{
		"moderated_by_admin_id": adminID,
		"moderated_at":          now,
		"updated_at":            now,
	}
	if notes != "" {
		updates["moderation_notes"] = notes
	}

	switch action {
	case "approve":
		updates["moderation_status"] = "approved"
		updates["is_active"] = true
	case "reject":
		updates["moderation_status"] = "rejected"
		updates["is_active"] = false
	case "request_changes":
		updates["moderation_status"] = "changes_requested"
	case "takedown":
		updates["moderation_status"] = "taken_down"
		updates["is_active"] = false
		// TODO(M6-event): emit product.taken_down RabbitMQ event once broker is set up.
		// TODO(M6-search): trigger search-service reindex removal on takedown.
	default:
		return nil, errors.New("invalid moderation action: " + action)
	}

	res := r.db.WithContext(ctx).Model(&domain.Product{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Updates(updates)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	// TODO(M6-search): trigger search-service reindex on approve so listing is
	// immediately visible. Deferred until RabbitMQ / search event pipeline is ready.

	return r.GetForAdmin(ctx, id)
}

// SetFeatured updates the is_featured flag for a product.
// Returns gorm.ErrRecordNotFound when the product does not exist.
func (r *ProductRepository) SetFeatured(ctx context.Context, id uuid.UUID, featured bool, adminID uuid.UUID) (*domain.Product, error) {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).Model(&domain.Product{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Updates(map[string]interface{}{
			"is_featured":           featured,
			"moderated_by_admin_id": adminID,
			"updated_at":            now,
		})
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return r.GetForAdmin(ctx, id)
}
