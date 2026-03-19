package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
	pool *pgxpool.Pool
}

func NewProductRepository(pool *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{pool: pool}
}

func (r *ProductRepository) Create(ctx context.Context, p *domain.Product) error {
	query := `
		INSERT INTO products (
			id, category_id, vendor_id, name, slug, sku,
			description, short_desc, price, compare_price, cost_price, currency,
			stock_quantity, stock_status, low_stock_threshold, track_inventory, allow_backorder,
			weight, weight_unit, dimensions,
			status, is_featured, is_digital, requires_shipping,
			brand, tags, meta_title, meta_description, meta_keywords,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12,
			$13, $14, $15, $16, $17, $18, $19, $20,
			$21, $22, $23, $24, $25, $26, $27, $28, $29,
			NOW(), NOW()
		)
	`
	_, err := r.pool.Exec(ctx, query,
		p.ID, p.CategoryID, p.VendorID, p.Name, p.Slug, p.SKU,
		p.Description, p.ShortDesc, p.Price, p.ComparePrice, p.CostPrice, p.Currency,
		p.StockQuantity, p.StockStatus, p.LowStockThreshold, p.TrackInventory, p.AllowBackorder,
		p.Weight, p.WeightUnit, p.Dimensions,
		p.Status, p.IsFeatured, p.IsDigital, p.RequiresShipping,
		p.Brand, p.Tags, p.MetaTitle, p.MetaDescription, p.MetaKeywords,
	)
	return err
}

func (r *ProductRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	return r.getOne(ctx, `SELECT id, category_id, vendor_id, name, slug, sku,
		description, short_desc, price, compare_price, cost_price, currency,
		stock_quantity, stock_status, low_stock_threshold, track_inventory, allow_backorder,
		weight, weight_unit, dimensions,
		status, is_featured, is_digital, requires_shipping,
		brand, tags, meta_title, meta_description, meta_keywords,
		rating_avg, total_reviews, total_sold, view_count, wishlist_count,
		published_at, created_at, updated_at
		FROM products WHERE id = $1 AND deleted_at IS NULL`, id)
}

func (r *ProductRepository) GetBySlug(ctx context.Context, slug string, vendorID *uuid.UUID) (*domain.Product, error) {
	if vendorID != nil {
		var p domain.Product
		err := r.pool.QueryRow(ctx, `SELECT id, category_id, vendor_id, name, slug, sku,
			description, short_desc, price, compare_price, cost_price, currency,
			stock_quantity, stock_status, low_stock_threshold, track_inventory, allow_backorder,
			weight, weight_unit, dimensions,
			status, is_featured, is_digital, requires_shipping,
			brand, tags, meta_title, meta_description, meta_keywords,
			rating_avg, total_reviews, total_sold, view_count, wishlist_count,
			published_at, created_at, updated_at
			FROM products WHERE slug = $1 AND vendor_id = $2 AND deleted_at IS NULL`,
			slug, *vendorID).Scan(
			&p.ID, &p.CategoryID, &p.VendorID, &p.Name, &p.Slug, &p.SKU,
			&p.Description, &p.ShortDesc, &p.Price, &p.ComparePrice, &p.CostPrice, &p.Currency,
			&p.StockQuantity, &p.StockStatus, &p.LowStockThreshold, &p.TrackInventory, &p.AllowBackorder,
			&p.Weight, &p.WeightUnit, &p.Dimensions,
			&p.Status, &p.IsFeatured, &p.IsDigital, &p.RequiresShipping,
			&p.Brand, &p.Tags, &p.MetaTitle, &p.MetaDescription, &p.MetaKeywords,
			&p.RatingAvg, &p.TotalReviews, &p.TotalSold, &p.ViewCount, &p.WishlistCount,
			&p.PublishedAt, &p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		return &p, nil
	}
	var p domain.Product
	err := r.pool.QueryRow(ctx, `SELECT id, category_id, vendor_id, name, slug, sku,
		description, short_desc, price, compare_price, cost_price, currency,
		stock_quantity, stock_status, low_stock_threshold, track_inventory, allow_backorder,
		weight, weight_unit, dimensions,
		status, is_featured, is_digital, requires_shipping,
		brand, tags, meta_title, meta_description, meta_keywords,
		rating_avg, total_reviews, total_sold, view_count, wishlist_count,
		published_at, created_at, updated_at
		FROM products WHERE slug = $1 AND deleted_at IS NULL LIMIT 1`, slug).Scan(
		&p.ID, &p.CategoryID, &p.VendorID, &p.Name, &p.Slug, &p.SKU,
		&p.Description, &p.ShortDesc, &p.Price, &p.ComparePrice, &p.CostPrice, &p.Currency,
		&p.StockQuantity, &p.StockStatus, &p.LowStockThreshold, &p.TrackInventory, &p.AllowBackorder,
		&p.Weight, &p.WeightUnit, &p.Dimensions,
		&p.Status, &p.IsFeatured, &p.IsDigital, &p.RequiresShipping,
		&p.Brand, &p.Tags, &p.MetaTitle, &p.MetaDescription, &p.MetaKeywords,
		&p.RatingAvg, &p.TotalReviews, &p.TotalSold, &p.ViewCount, &p.WishlistCount,
		&p.PublishedAt, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProductRepository) getOne(ctx context.Context, query string, args ...interface{}) (*domain.Product, error) {
	var p domain.Product
	err := r.pool.QueryRow(ctx, query, args...).Scan(
		&p.ID, &p.CategoryID, &p.VendorID, &p.Name, &p.Slug, &p.SKU,
		&p.Description, &p.ShortDesc, &p.Price, &p.ComparePrice, &p.CostPrice, &p.Currency,
		&p.StockQuantity, &p.StockStatus, &p.LowStockThreshold, &p.TrackInventory, &p.AllowBackorder,
		&p.Weight, &p.WeightUnit, &p.Dimensions,
		&p.Status, &p.IsFeatured, &p.IsDigital, &p.RequiresShipping,
		&p.Brand, &p.Tags, &p.MetaTitle, &p.MetaDescription, &p.MetaKeywords,
		&p.RatingAvg, &p.TotalReviews, &p.TotalSold, &p.ViewCount, &p.WishlistCount,
		&p.PublishedAt, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}
	return &p, nil
}

func (r *ProductRepository) Update(ctx context.Context, p *domain.Product) error {
	query := `
		UPDATE products SET
			category_id = $1, name = $2, slug = $3, sku = $4,
			description = $5, short_desc = $6,
			price = $7, compare_price = $8, cost_price = $9, currency = $10,
			stock_quantity = $11, stock_status = $12, low_stock_threshold = $13, track_inventory = $14, allow_backorder = $15,
			weight = $16, weight_unit = $17, dimensions = $18,
			status = $19, is_featured = $20, is_digital = $21, requires_shipping = $22,
			brand = $23, tags = $24, meta_title = $25, meta_description = $26, meta_keywords = $27,
			updated_at = NOW()
		WHERE id = $28 AND deleted_at IS NULL
	`
	_, err := r.pool.Exec(ctx, query,
		p.CategoryID, p.Name, p.Slug, p.SKU,
		p.Description, p.ShortDesc,
		p.Price, p.ComparePrice, p.CostPrice, p.Currency,
		p.StockQuantity, p.StockStatus, p.LowStockThreshold, p.TrackInventory, p.AllowBackorder,
		p.Weight, p.WeightUnit, p.Dimensions,
		p.Status, p.IsFeatured, p.IsDigital, p.RequiresShipping,
		p.Brand, p.Tags, p.MetaTitle, p.MetaDescription, p.MetaKeywords,
		p.ID,
	)
	return err
}

func (r *ProductRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `UPDATE products SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL`, id)
	return err
}

func (r *ProductRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	_, err := r.pool.Exec(ctx, `UPDATE products SET status = $1, updated_at = NOW() WHERE id = $2 AND deleted_at IS NULL`, status, id)
	return err
}

func (r *ProductRepository) SetPublishedAt(ctx context.Context, id uuid.UUID, publishedAt *time.Time) error {
	_, err := r.pool.Exec(ctx, `UPDATE products SET published_at = $1, updated_at = NOW() WHERE id = $2 AND deleted_at IS NULL`, publishedAt, id)
	return err
}

func (r *ProductRepository) CountByCategoryID(ctx context.Context, categoryID uuid.UUID) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM products WHERE category_id = $1 AND deleted_at IS NULL`,
		categoryID,
	).Scan(&n)
	return n, err
}

func (r *ProductRepository) ExistsSlugForVendor(ctx context.Context, slug string, vendorID uuid.UUID, excludeID *uuid.UUID) (bool, error) {
	query := `SELECT 1 FROM products WHERE slug = $1 AND vendor_id = $2 AND deleted_at IS NULL`
	args := []interface{}{slug, vendorID}
	if excludeID != nil {
		query += ` AND id != $3`
		args = append(args, *excludeID)
	}
	query += ` LIMIT 1`
	var one int
	err := r.pool.QueryRow(ctx, query, args...).Scan(&one)
	if err == pgx.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// ListProductsFilter for GET /products query params
type ListProductsFilter struct {
	Search       string
	VendorID     *uuid.UUID
	CategoryID   *uuid.UUID
	MinPrice     *float64
	MaxPrice     *float64
	Status       *string
	IsFeatured   *bool
	IsPublished  *bool
	Sort         string // created_at, price, rating_avg, sold_count
	Order        string // asc, desc
	Limit        int
	Offset       int
}

func (r *ProductRepository) List(ctx context.Context, f ListProductsFilter) ([]*domain.Product, int64, error) {
	base := `FROM products WHERE deleted_at IS NULL`
	args := []interface{}{}
	n := 1

	if f.Search != "" {
		base += fmt.Sprintf(` AND (name ILIKE $%d OR COALESCE(short_desc,'') ILIKE $%d OR COALESCE(description,'') ILIKE $%d)`, n, n, n)
		args = append(args, "%"+strings.TrimSpace(f.Search)+"%")
		n++
	}
	if f.VendorID != nil {
		base += fmt.Sprintf(` AND vendor_id = $%d`, n)
		args = append(args, *f.VendorID)
		n++
	}
	if f.CategoryID != nil {
		base += fmt.Sprintf(` AND category_id = $%d`, n)
		args = append(args, *f.CategoryID)
		n++
	}
	if f.MinPrice != nil && *f.MinPrice >= 0 {
		base += fmt.Sprintf(` AND price >= $%d`, n)
		args = append(args, *f.MinPrice)
		n++
	}
	if f.MaxPrice != nil && *f.MaxPrice >= 0 {
		base += fmt.Sprintf(` AND price <= $%d`, n)
		args = append(args, *f.MaxPrice)
		n++
	}
	if f.Status != nil && *f.Status != "" {
		base += fmt.Sprintf(` AND status = $%d`, n)
		args = append(args, *f.Status)
		n++
	}
	if f.IsFeatured != nil {
		base += fmt.Sprintf(` AND is_featured = $%d`, n)
		args = append(args, *f.IsFeatured)
		n++
	}
	if f.IsPublished != nil {
		if *f.IsPublished {
			base += ` AND published_at IS NOT NULL`
		} else {
			base += ` AND published_at IS NULL`
		}
	}

	// Count total
	var total int64
	countQ := `SELECT COUNT(*) ` + base
	if err := r.pool.QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Sort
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

	sel := `SELECT id, category_id, vendor_id, name, slug, sku,
		description, short_desc, price, compare_price, cost_price, currency,
		stock_quantity, stock_status, low_stock_threshold, track_inventory, allow_backorder,
		weight, weight_unit, dimensions,
		status, is_featured, is_digital, requires_shipping,
		brand, tags, meta_title, meta_description, meta_keywords,
		rating_avg, total_reviews, total_sold, view_count, wishlist_count,
		published_at, created_at, updated_at
		` + base + ` ORDER BY ` + orderBy

	limit := f.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	sel += fmt.Sprintf(` LIMIT %d`, limit)
	if f.Offset > 0 {
		sel += fmt.Sprintf(` OFFSET %d`, f.Offset)
	}

	rows, err := r.pool.Query(ctx, sel, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []*domain.Product
	for rows.Next() {
		var p domain.Product
		err := rows.Scan(
			&p.ID, &p.CategoryID, &p.VendorID, &p.Name, &p.Slug, &p.SKU,
			&p.Description, &p.ShortDesc, &p.Price, &p.ComparePrice, &p.CostPrice, &p.Currency,
			&p.StockQuantity, &p.StockStatus, &p.LowStockThreshold, &p.TrackInventory, &p.AllowBackorder,
			&p.Weight, &p.WeightUnit, &p.Dimensions,
			&p.Status, &p.IsFeatured, &p.IsDigital, &p.RequiresShipping,
			&p.Brand, &p.Tags, &p.MetaTitle, &p.MetaDescription, &p.MetaKeywords,
			&p.RatingAvg, &p.TotalReviews, &p.TotalSold, &p.ViewCount, &p.WishlistCount,
			&p.PublishedAt, &p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, &p)
	}
	return list, total, rows.Err()
}

func orderDirProduct(o string) string {
	if o == "asc" {
		return "ASC"
	}
	return "DESC"
}

func (r *ProductRepository) ListImagesByProductID(ctx context.Context, productID uuid.UUID) ([]*domain.ProductImage, error) {
	query := `SELECT id, product_id, variant_id, image_url, thumbnail_url, alt_text, position, is_primary, created_at, updated_at
		FROM product_images WHERE product_id = $1 AND deleted_at IS NULL ORDER BY position ASC, created_at ASC`
	rows, err := r.pool.Query(ctx, query, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*domain.ProductImage
	for rows.Next() {
		var img domain.ProductImage
		err := rows.Scan(&img.ID, &img.ProductID, &img.VariantID, &img.ImageURL, &img.ThumbnailURL, &img.AltText, &img.Position, &img.IsPrimary, &img.CreatedAt, &img.UpdatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &img)
	}
	return list, rows.Err()
}

func (r *ProductRepository) GetPrimaryImageByProductID(ctx context.Context, productID uuid.UUID) (*domain.ProductImage, error) {
	query := `SELECT id, product_id, variant_id, image_url, thumbnail_url, alt_text, position, is_primary, created_at, updated_at
		FROM product_images WHERE product_id = $1 AND is_primary = TRUE AND deleted_at IS NULL LIMIT 1`
	var img domain.ProductImage
	err := r.pool.QueryRow(ctx, query, productID).Scan(&img.ID, &img.ProductID, &img.VariantID, &img.ImageURL, &img.ThumbnailURL, &img.AltText, &img.Position, &img.IsPrimary, &img.CreatedAt, &img.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &img, nil
}

func (r *ProductRepository) ListVariantsByProductID(ctx context.Context, productID uuid.UUID) ([]*domain.ProductVariant, error) {
	query := `SELECT id, product_id, vendor_id, sku, name, options, price, price_adjustment, stock_quantity, stock_status, image_url, is_active, is_default, created_at, updated_at
		FROM product_variants WHERE product_id = $1 AND deleted_at IS NULL ORDER BY is_default DESC, created_at ASC`
	rows, err := r.pool.Query(ctx, query, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*domain.ProductVariant
	for rows.Next() {
		var v domain.ProductVariant
		err := rows.Scan(&v.ID, &v.ProductID, &v.VendorID, &v.SKU, &v.Name, &v.Options, &v.Price, &v.PriceAdjustment, &v.StockQuantity, &v.StockStatus, &v.ImageURL, &v.IsActive, &v.IsDefault, &v.CreatedAt, &v.UpdatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &v)
	}
	return list, rows.Err()
}

func (r *ProductRepository) ListAttributesByProductID(ctx context.Context, productID uuid.UUID) ([]*domain.ProductAttribute, error) {
	query := `SELECT id, product_id, attribute_key, attribute_value, display_name, sort_order, created_at, updated_at
		FROM product_attributes WHERE product_id = $1 ORDER BY sort_order, attribute_key`
	rows, err := r.pool.Query(ctx, query, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*domain.ProductAttribute
	for rows.Next() {
		var a domain.ProductAttribute
		err := rows.Scan(&a.ID, &a.ProductID, &a.AttributeKey, &a.AttributeValue, &a.DisplayName, &a.SortOrder, &a.CreatedAt, &a.UpdatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &a)
	}
	return list, rows.Err()
}

// AttributeRow for bulk replace attributes
type AttributeRow struct {
	ProductID      uuid.UUID
	AttributeKey   string
	AttributeValue string
	DisplayName    string
}

func (r *ProductRepository) ReplaceAttributesByProductID(ctx context.Context, productID uuid.UUID, attrs []AttributeRow) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM product_attributes WHERE product_id = $1`, productID); err != nil {
		return err
	}
	if len(attrs) == 0 {
		return nil
	}
	for i, a := range attrs {
		_, err := r.pool.Exec(ctx, `INSERT INTO product_attributes (id, product_id, attribute_key, attribute_value, display_name, sort_order, created_at, updated_at)
			VALUES (uuid_generate_v4(), $1, $2, $3, $4, $5, NOW(), NOW())`,
			productID, a.AttributeKey, a.AttributeValue, a.DisplayName, i)
		if err != nil {
			return err
		}
	}
	return nil
}
