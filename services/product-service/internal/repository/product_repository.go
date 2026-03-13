package repository

import (
	"context"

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
