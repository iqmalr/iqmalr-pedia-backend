package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/dto"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ReviewListParams holds query parameters for listing reviews.
type ReviewListParams struct {
	Rating *int
	Sort   string // created_at | helpful_count | rating
	Order  string // asc | desc
	Limit  int
	Offset int
}

type ReviewRepository struct {
	db *gorm.DB
}

func NewReviewRepository(db *gorm.DB) *ReviewRepository {
	return &ReviewRepository{db: db}
}

// Create inserts a new product review.
func (r *ReviewRepository) Create(ctx context.Context, review *domain.ProductReview) error {
	return r.db.WithContext(ctx).Create(review).Error
}

// GetByID fetches a single non-deleted review by its primary key.
func (r *ReviewRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.ProductReview, error) {
	var rev domain.ProductReview
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&rev).Error
	if err != nil {
		return nil, err
	}
	return &rev, nil
}

// FindByProductAndUser returns the review that a user left on a product (for duplicate detection).
// Returns nil, nil when no such review exists.
func (r *ReviewRepository) FindByProductAndUser(ctx context.Context, productID, userID uuid.UUID) (*domain.ProductReview, error) {
	var rev domain.ProductReview
	err := r.db.WithContext(ctx).
		Where("product_id = ? AND user_id = ? AND deleted_at IS NULL", productID, userID).
		First(&rev).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &rev, nil
}

// ListByProductID returns paginated, optionally filtered reviews for a product.
// Only approved, non-deleted reviews are returned to public callers.
func (r *ReviewRepository) ListByProductID(ctx context.Context, productID uuid.UUID, params ReviewListParams) ([]*domain.ProductReview, int64, error) {
	base := r.db.WithContext(ctx).Model(&domain.ProductReview{}).
		Where("product_id = ? AND status = 'approved' AND deleted_at IS NULL", productID)

	if params.Rating != nil {
		base = base.Where("rating = ?", *params.Rating)
	}

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	orderBy := "created_at DESC"
	dir := orderDirReview(params.Order)
	switch params.Sort {
	case "helpful_count":
		orderBy = "helpful_count " + dir
	case "rating":
		orderBy = "rating " + dir
	default:
		orderBy = "created_at " + dir
	}

	limit := params.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	var list []*domain.ProductReview
	err := r.db.WithContext(ctx).Model(&domain.ProductReview{}).
		Where("product_id = ? AND status = 'approved' AND deleted_at IS NULL", productID).
		Where(func() *gorm.DB {
			if params.Rating != nil {
				return r.db.Where("rating = ?", *params.Rating)
			}
			return r.db
		}()).
		Order(orderBy).
		Limit(limit).
		Offset(params.Offset).
		Find(&list).Error
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// GetRatingSummary returns aggregate rating stats for a product.
func (r *ReviewRepository) GetRatingSummary(ctx context.Context, productID uuid.UUID) (*dto.ReviewSummary, error) {
	type aggRow struct {
		Rating int   `gorm:"column:rating"`
		Count  int64 `gorm:"column:cnt"`
	}
	var rows []aggRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT rating, COUNT(*) AS cnt
		FROM product_reviews
		WHERE product_id = ? AND status = 'approved' AND deleted_at IS NULL
		GROUP BY rating
		ORDER BY rating
	`, productID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	dist := dto.RatingDistribution{1: 0, 2: 0, 3: 0, 4: 0, 5: 0}
	var total int64
	var ratingSum int64
	for _, row := range rows {
		dist[row.Rating] = int(row.Count)
		total += row.Count
		ratingSum += int64(row.Rating) * row.Count
	}

	var avg float64
	if total > 0 {
		avg = float64(ratingSum) / float64(total)
		// round to 2 decimal places
		avg = float64(int(avg*100+0.5)) / 100
	}

	return &dto.ReviewSummary{
		Total:              total,
		RatingAvg:          avg,
		RatingDistribution: dist,
	}, nil
}

// UpsertHelpful inserts or updates a helpful vote for a review, then returns the
// updated helpful_count and not_helpful_count for the review.
func (r *ReviewRepository) UpsertHelpful(ctx context.Context, reviewID, userID uuid.UUID, isHelpful bool) (int, int, error) {
	helpful := domain.ProductReviewHelpful{
		ID:        uuid.New(),
		ReviewID:  reviewID,
		UserID:    userID,
		IsHelpful: isHelpful,
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Upsert the vote — on conflict update only is_helpful.
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "review_id"}, {Name: "user_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"is_helpful"}),
		}).Create(&helpful).Error; err != nil {
			return err
		}

		// Recompute aggregates from the votes table.
		return tx.Exec(`
			UPDATE product_reviews SET
				helpful_count     = (SELECT COUNT(*) FROM product_review_helpful WHERE review_id = ? AND is_helpful = true),
				not_helpful_count = (SELECT COUNT(*) FROM product_review_helpful WHERE review_id = ? AND is_helpful = false),
				updated_at        = NOW()
			WHERE id = ?
		`, reviewID, reviewID, reviewID).Error
	})
	if err != nil {
		return 0, 0, err
	}

	// Fetch the updated counts.
	var rev domain.ProductReview
	if err := r.db.WithContext(ctx).Select("helpful_count, not_helpful_count").
		Where("id = ?", reviewID).First(&rev).Error; err != nil {
		return 0, 0, err
	}
	return rev.HelpfulCount, rev.NotHelpfulCount, nil
}

// ListImagesByReviewID returns all images attached to the given review IDs, keyed by review ID.
func (r *ReviewRepository) ListImagesByReviewIDs(ctx context.Context, reviewIDs []uuid.UUID) (map[uuid.UUID][]*domain.ProductReviewImage, error) {
	result := make(map[uuid.UUID][]*domain.ProductReviewImage, len(reviewIDs))
	if len(reviewIDs) == 0 {
		return result, nil
	}
	var images []*domain.ProductReviewImage
	if err := r.db.WithContext(ctx).
		Where("review_id IN ?", reviewIDs).
		Order("position ASC").
		Find(&images).Error; err != nil {
		return nil, err
	}
	for _, img := range images {
		result[img.ReviewID] = append(result[img.ReviewID], img)
	}
	return result, nil
}

// prosConsStrings decodes a JSONB []byte into a []string. Returns empty slice on nil/error.
func ProsConsStrings(raw []byte) []string {
	if len(raw) == 0 {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return []string{}
	}
	return out
}

// EncodeProsConsJSON encodes a []string to JSONB []byte. Returns '[]' on nil input.
func EncodeProsConsJSON(in []string) []byte {
	if in == nil {
		return []byte("[]")
	}
	b, _ := json.Marshal(in)
	return b
}

func orderDirReview(o string) string {
	if o == "asc" {
		return "ASC"
	}
	return "DESC"
}
