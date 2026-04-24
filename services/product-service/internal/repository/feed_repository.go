package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type FeedRepository struct {
	db *gorm.DB
}

func NewFeedRepository(db *gorm.DB) *FeedRepository {
	return &FeedRepository{db: db}
}

// feedBaseQuery returns the base query for published, non-deleted products
// with a LEFT JOIN on product_images for the primary image and a LEFT JOIN
// on vendors (via vendor_id lookup — but since vendor data is external,
// we store vendor_name/slug via denormalized columns or skip for now).
//
// Since product-service doesn't have vendor names in its DB, we select
// empty strings for vendor_name/slug. The service layer can enrich these
// if a vendor client is available, or the frontend can resolve them.
func (r *FeedRepository) feedBaseSelect() string {
	return `
		p.id, p.name, p.slug, p.price, p.compare_price,
		p.rating_avg, p.total_reviews AS review_count, p.total_sold AS sold_count,
		p.stock_status, p.vendor_id, p.category_id, p.created_at,
		COALESCE(pi.image_url, '') AS primary_image
	`
}

func (r *FeedRepository) feedBaseFrom() string {
	return `
		FROM products p
		LEFT JOIN product_images pi ON pi.product_id = p.id AND pi.is_primary = true AND pi.deleted_at IS NULL
		WHERE p.deleted_at IS NULL AND p.status = 'published'
	`
}

// GetTrending returns products ranked by composite score.
// Uses sold_count as proxy for trending velocity since we can't cross-DB query transaction_db.
func (r *FeedRepository) GetTrending(ctx context.Context, limit int) ([]domain.FeedProduct, error) {
	query := `
		SELECT ` + r.feedBaseSelect() + r.feedBaseFrom() + `
		ORDER BY (
			(p.rating_avg / 5.0) * 0.3
			+ LEAST(p.total_sold::decimal / NULLIF((SELECT MAX(total_sold) FROM products WHERE deleted_at IS NULL AND status = 'published'), 0), 1.0) * 0.3
			+ GREATEST(1.0 - EXTRACT(EPOCH FROM NOW() - p.created_at) / (90 * 86400), 0) * 0.15
		) * CASE WHEN p.stock_status = 'out_of_stock' THEN 0.1 ELSE 1.0 END DESC
		LIMIT ?
	`
	return r.scanFeedProducts(ctx, query, limit)
}

// GetBestSellers returns products ordered by sold_count descending.
func (r *FeedRepository) GetBestSellers(ctx context.Context, limit int) ([]domain.FeedProduct, error) {
	query := `
		SELECT ` + r.feedBaseSelect() + r.feedBaseFrom() + `
		ORDER BY p.total_sold DESC, p.rating_avg DESC
		LIMIT ?
	`
	return r.scanFeedProducts(ctx, query, limit)
}

// GetTopRated returns products ordered by rating_avg descending, minimum 5 reviews.
func (r *FeedRepository) GetTopRated(ctx context.Context, limit int) ([]domain.FeedProduct, error) {
	query := `
		SELECT ` + r.feedBaseSelect() + r.feedBaseFrom() + `
			AND p.total_reviews >= 5
		ORDER BY p.rating_avg DESC, p.total_reviews DESC
		LIMIT ?
	`
	return r.scanFeedProducts(ctx, query, limit)
}

// GetNewArrivals returns most recently created published products.
func (r *FeedRepository) GetNewArrivals(ctx context.Context, limit int) ([]domain.FeedProduct, error) {
	query := `
		SELECT ` + r.feedBaseSelect() + r.feedBaseFrom() + `
		ORDER BY p.created_at DESC
		LIMIT ?
	`
	return r.scanFeedProducts(ctx, query, limit)
}

// GetBiggestDiscount returns products with the largest absolute discount (compare_price - price).
func (r *FeedRepository) GetBiggestDiscount(ctx context.Context, limit int) ([]domain.FeedProduct, error) {
	query := `
		SELECT ` + r.feedBaseSelect() + r.feedBaseFrom() + `
			AND p.compare_price IS NOT NULL
			AND p.compare_price > p.price
		ORDER BY (p.compare_price - p.price) DESC
		LIMIT ?
	`
	return r.scanFeedProducts(ctx, query, limit)
}

// GetCategoryHighlights returns top 2 products per L0 category (level=0), max 6 categories.
// Returns products grouped by category; the service layer organizes them into FeedCategoryHighlight.
type CategoryHighlightRow struct {
	domain.FeedProduct
	CategoryName string `json:"category_name"`
	CategorySlug string `json:"category_slug"`
	CategoryIcon *string `json:"category_icon"`
}

func (r *FeedRepository) GetCategoryHighlights(ctx context.Context, productsPerCategory, maxCategories int) ([]CategoryHighlightRow, error) {
	query := `
		WITH ranked AS (
			SELECT
				p.id, p.name, p.slug, p.price, p.compare_price,
				p.rating_avg, p.total_reviews AS review_count, p.total_sold AS sold_count,
				p.stock_status, p.vendor_id, p.category_id, p.created_at,
				COALESCE(pi.image_url, '') AS primary_image,
				c.name AS category_name, c.slug AS category_slug, c.icon_url AS category_icon,
				ROW_NUMBER() OVER (
					PARTITION BY c.id
					ORDER BY (
						(p.rating_avg / 5.0) * 0.3
						+ LEAST(p.total_sold::decimal / NULLIF((SELECT MAX(total_sold) FROM products WHERE deleted_at IS NULL AND status = 'published'), 0), 1.0) * 0.3
						+ GREATEST(1.0 - EXTRACT(EPOCH FROM NOW() - p.created_at) / (90 * 86400), 0) * 0.15
					) * CASE WHEN p.stock_status = 'out_of_stock' THEN 0.1 ELSE 1.0 END DESC
				) AS rn
			FROM products p
			LEFT JOIN product_images pi ON pi.product_id = p.id AND pi.is_primary = true AND pi.deleted_at IS NULL
			INNER JOIN categories c ON c.id = p.category_id AND c.level = 0 AND c.is_active = true AND c.deleted_at IS NULL
			WHERE p.deleted_at IS NULL AND p.status = 'published'
		)
		SELECT id, name, slug, price, compare_price, rating_avg, review_count, sold_count,
			stock_status, vendor_id, category_id, created_at, primary_image,
			category_name, category_slug, category_icon
		FROM ranked
		WHERE rn <= ?
		ORDER BY category_name, rn
		LIMIT ?
	`

	var rows []CategoryHighlightRow
	result := r.db.WithContext(ctx).Raw(query, productsPerCategory, maxCategories*productsPerCategory).Scan(&rows)
	if result.Error != nil {
		return nil, result.Error
	}
	return rows, nil
}

// TrackView upserts a product view record. On conflict, updates viewed_at.
func (r *FeedRepository) TrackView(ctx context.Context, userID, productID uuid.UUID) error {
	view := domain.ProductView{
		ID:        uuid.New(),
		UserID:    userID,
		ProductID: productID,
		ViewedAt:  time.Now(),
	}
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}, {Name: "product_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"viewed_at"}),
		}).
		Create(&view).Error
}

// PruneOldViews removes the oldest views for a user beyond the max limit.
func (r *FeedRepository) PruneOldViews(ctx context.Context, userID uuid.UUID, maxViews int) error {
	// Delete views beyond the maxViews most recent
	query := `
		DELETE FROM product_views
		WHERE id IN (
			SELECT id FROM product_views
			WHERE user_id = ?
			ORDER BY viewed_at DESC
			OFFSET ?
		)
	`
	return r.db.WithContext(ctx).Exec(query, userID, maxViews).Error
}

// GetRecentlyViewed returns products the user has recently viewed.
func (r *FeedRepository) GetRecentlyViewed(ctx context.Context, userID uuid.UUID, limit int) ([]domain.FeedProduct, error) {
	query := `
		SELECT
			p.id, p.name, p.slug, p.price, p.compare_price,
			p.rating_avg, p.total_reviews AS review_count, p.total_sold AS sold_count,
			p.stock_status, p.vendor_id, p.category_id, p.created_at,
			COALESCE(pi.image_url, '') AS primary_image
		FROM product_views pv
		INNER JOIN products p ON p.id = pv.product_id AND p.deleted_at IS NULL AND p.status = 'published'
		LEFT JOIN product_images pi ON pi.product_id = p.id AND pi.is_primary = true AND pi.deleted_at IS NULL
		WHERE pv.user_id = ?
		ORDER BY pv.viewed_at DESC
		LIMIT ?
	`
	return r.scanFeedProducts(ctx, query, userID, limit)
}

// GetSectionPaginated returns paginated products for a given section.
func (r *FeedRepository) GetSectionPaginated(ctx context.Context, section string, page, limit int, categoryID *uuid.UUID) ([]domain.FeedProduct, int64, error) {
	offset := (page - 1) * limit

	var countQuery, dataQuery string
	var countArgs, dataArgs []interface{}

	baseWhere := "WHERE p.deleted_at IS NULL AND p.status = 'published'"
	baseFrom := "FROM products p"

	switch section {
	case "trending":
		countQuery = "SELECT COUNT(*) " + baseFrom + " " + baseWhere
		dataQuery = `SELECT ` + r.feedBaseSelect() + `
			FROM products p
			LEFT JOIN product_images pi ON pi.product_id = p.id AND pi.is_primary = true AND pi.deleted_at IS NULL
			` + baseWhere + `
			ORDER BY (
				(p.rating_avg / 5.0) * 0.3
				+ LEAST(p.total_sold::decimal / NULLIF((SELECT MAX(total_sold) FROM products WHERE deleted_at IS NULL AND status = 'published'), 0), 1.0) * 0.3
				+ GREATEST(1.0 - EXTRACT(EPOCH FROM NOW() - p.created_at) / (90 * 86400), 0) * 0.15
			) * CASE WHEN p.stock_status = 'out_of_stock' THEN 0.1 ELSE 1.0 END DESC
			LIMIT ? OFFSET ?`
		dataArgs = []interface{}{limit, offset}
	case "best_sellers":
		countQuery = "SELECT COUNT(*) " + baseFrom + " " + baseWhere
		dataQuery = `SELECT ` + r.feedBaseSelect() + `
			FROM products p
			LEFT JOIN product_images pi ON pi.product_id = p.id AND pi.is_primary = true AND pi.deleted_at IS NULL
			` + baseWhere + `
			ORDER BY p.total_sold DESC, p.rating_avg DESC
			LIMIT ? OFFSET ?`
		dataArgs = []interface{}{limit, offset}
	case "top_rated":
		extra := " AND p.total_reviews >= 5"
		countQuery = "SELECT COUNT(*) " + baseFrom + " " + baseWhere + extra
		dataQuery = `SELECT ` + r.feedBaseSelect() + `
			FROM products p
			LEFT JOIN product_images pi ON pi.product_id = p.id AND pi.is_primary = true AND pi.deleted_at IS NULL
			` + baseWhere + extra + `
			ORDER BY p.rating_avg DESC, p.total_reviews DESC
			LIMIT ? OFFSET ?`
		dataArgs = []interface{}{limit, offset}
	case "new_arrivals":
		countQuery = "SELECT COUNT(*) " + baseFrom + " " + baseWhere
		dataQuery = `SELECT ` + r.feedBaseSelect() + `
			FROM products p
			LEFT JOIN product_images pi ON pi.product_id = p.id AND pi.is_primary = true AND pi.deleted_at IS NULL
			` + baseWhere + `
			ORDER BY p.created_at DESC
			LIMIT ? OFFSET ?`
		dataArgs = []interface{}{limit, offset}
	case "biggest_discount":
		extra := " AND p.compare_price IS NOT NULL AND p.compare_price > p.price"
		countQuery = "SELECT COUNT(*) " + baseFrom + " " + baseWhere + extra
		dataQuery = `SELECT ` + r.feedBaseSelect() + `
			FROM products p
			LEFT JOIN product_images pi ON pi.product_id = p.id AND pi.is_primary = true AND pi.deleted_at IS NULL
			` + baseWhere + extra + `
			ORDER BY (p.compare_price - p.price) DESC
			LIMIT ? OFFSET ?`
		dataArgs = []interface{}{limit, offset}
	default:
		return nil, 0, nil
	}

	var total int64
	if err := r.db.WithContext(ctx).Raw(countQuery, countArgs...).Scan(&total).Error; err != nil {
		return nil, 0, err
	}

	products, err := r.scanFeedProducts(ctx, dataQuery, dataArgs...)
	if err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// GetRecentlyViewedPaginated returns paginated recently viewed products for a user.
func (r *FeedRepository) GetRecentlyViewedPaginated(ctx context.Context, userID uuid.UUID, page, limit int) ([]domain.FeedProduct, int64, error) {
	offset := (page - 1) * limit

	var total int64
	countQuery := `SELECT COUNT(*) FROM product_views pv
		INNER JOIN products p ON p.id = pv.product_id AND p.deleted_at IS NULL AND p.status = 'published'
		WHERE pv.user_id = ?`
	if err := r.db.WithContext(ctx).Raw(countQuery, userID).Scan(&total).Error; err != nil {
		return nil, 0, err
	}

	dataQuery := `
		SELECT
			p.id, p.name, p.slug, p.price, p.compare_price,
			p.rating_avg, p.total_reviews AS review_count, p.total_sold AS sold_count,
			p.stock_status, p.vendor_id, p.category_id, p.created_at,
			COALESCE(pi.image_url, '') AS primary_image
		FROM product_views pv
		INNER JOIN products p ON p.id = pv.product_id AND p.deleted_at IS NULL AND p.status = 'published'
		LEFT JOIN product_images pi ON pi.product_id = p.id AND pi.is_primary = true AND pi.deleted_at IS NULL
		WHERE pv.user_id = ?
		ORDER BY pv.viewed_at DESC
		LIMIT ? OFFSET ?
	`
	products, err := r.scanFeedProducts(ctx, dataQuery, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// ProductExists checks if a product with the given ID exists and is not deleted.
func (r *FeedRepository) ProductExists(ctx context.Context, productID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.Product{}).
		Where("id = ? AND deleted_at IS NULL", productID).
		Count(&count).Error
	return count > 0, err
}

// scanFeedProducts executes a raw query and scans results into FeedProduct slice.
func (r *FeedRepository) scanFeedProducts(ctx context.Context, query string, args ...interface{}) ([]domain.FeedProduct, error) {
	var products []domain.FeedProduct
	result := r.db.WithContext(ctx).Raw(query, args...).Scan(&products)
	if result.Error != nil {
		return nil, result.Error
	}
	if products == nil {
		products = []domain.FeedProduct{}
	}
	return products, nil
}
