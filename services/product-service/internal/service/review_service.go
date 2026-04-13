package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/product-service/pkg/sanitizer"
	"gorm.io/gorm"
)

var (
	ErrReviewNotFound    = errors.New("review not found")
	ErrReviewDuplicate   = errors.New("you have already reviewed this product")
	ErrReviewProductMismatch = errors.New("review does not belong to this product")
)

// ReviewService handles business logic for product reviews.
type ReviewService struct {
	reviewRepo  *repository.ReviewRepository
	productRepo *repository.ProductRepository
}

func NewReviewService(reviewRepo *repository.ReviewRepository, productRepo *repository.ProductRepository) *ReviewService {
	return &ReviewService{
		reviewRepo:  reviewRepo,
		productRepo: productRepo,
	}
}

// ListReviews retrieves approved reviews for a product along with a rating summary.
func (s *ReviewService) ListReviews(ctx context.Context, productID uuid.UUID, params dto.ListReviewsRequest) (*dto.ListReviewsResponse, error) {
	// Verify the product exists.
	if _, err := s.productRepo.GetByID(ctx, productID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}

	limit := params.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	page := params.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	repoParams := repository.ReviewListParams{
		Rating: params.Rating,
		Sort:   params.Sort,
		Order:  params.Order,
		Limit:  limit,
		Offset: offset,
	}

	reviews, total, err := s.reviewRepo.ListByProductID(ctx, productID, repoParams)
	if err != nil {
		return nil, err
	}

	summary, err := s.reviewRepo.GetRatingSummary(ctx, productID)
	if err != nil {
		return nil, err
	}

	// Batch-load images for all reviews.
	ids := make([]uuid.UUID, 0, len(reviews))
	for _, rev := range reviews {
		ids = append(ids, rev.ID)
	}
	imageMap, err := s.reviewRepo.ListImagesByReviewIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	responses := make([]*dto.ReviewResponse, 0, len(reviews))
	for _, rev := range reviews {
		responses = append(responses, toReviewResponse(rev, imageMap[rev.ID]))
	}

	totalPages := int(total) / limit
	if int(total)%limit != 0 {
		totalPages++
	}
	pagination := &dto.Pagination{
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}

	return &dto.ListReviewsResponse{
		Reviews:    responses,
		Summary:    summary,
		Pagination: pagination,
	}, nil
}

// CreateReview validates and persists a new product review.
func (s *ReviewService) CreateReview(ctx context.Context, productID, userID uuid.UUID, req dto.CreateReviewRequest) (*dto.ReviewResponse, error) {
	// Verify the product exists.
	if _, err := s.productRepo.GetByID(ctx, productID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}

	// Check for duplicate review.
	existing, err := s.reviewRepo.FindByProductAndUser(ctx, productID, userID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrReviewDuplicate
	}

	// Sanitize free-text inputs.
	content := sanitizer.SanitizeStrict(req.Comment)
	title := sanitizer.SanitizeStrict(req.Title)

	var titlePtr *string
	if title != "" {
		titlePtr = &title
	}

	sanitizedPros := sanitizeStringSlice(req.Pros)
	sanitizedCons := sanitizeStringSlice(req.Cons)

	rev := &domain.ProductReview{
		ID:                 uuid.New(),
		ProductID:          productID,
		UserID:             userID,
		VendorID:           uuid.Nil, // vendor_id will be populated from product in a future iteration
		Rating:             req.Rating,
		Title:              titlePtr,
		Content:            content,
		Pros:               repository.EncodeProsConsJSON(sanitizedPros),
		Cons:               repository.EncodeProsConsJSON(sanitizedCons),
		IsVerifiedPurchase: false, // verification is deferred to transaction-service integration
		IsAnonymous:        false,
		Status:             "pending",
	}

	// Attempt to populate VendorID from the product record.
	product, _ := s.productRepo.GetByID(ctx, productID)
	if product != nil {
		rev.VendorID = product.VendorID
	}

	if err := s.reviewRepo.Create(ctx, rev); err != nil {
		return nil, err
	}

	return toReviewResponse(rev, nil), nil
}

// MarkHelpful records or updates a user's helpful vote on a review.
// Returns the updated helpful_count.
func (s *ReviewService) MarkHelpful(ctx context.Context, productID, reviewID, userID uuid.UUID) (int, error) {
	rev, err := s.reviewRepo.GetByID(ctx, reviewID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, ErrReviewNotFound
		}
		return 0, err
	}

	// Ensure the review belongs to the requested product.
	if rev.ProductID != productID {
		return 0, ErrReviewProductMismatch
	}

	helpfulCount, _, err := s.reviewRepo.UpsertHelpful(ctx, reviewID, userID, true)
	if err != nil {
		return 0, err
	}
	return helpfulCount, nil
}

// --- private helpers ---

func toReviewResponse(rev *domain.ProductReview, images []*domain.ProductReviewImage) *dto.ReviewResponse {
	imgItems := make([]dto.ReviewImageItem, 0, len(images))
	for _, img := range images {
		imgItems = append(imgItems, dto.ReviewImageItem{
			ID:           img.ID,
			ImageURL:     img.ImageURL,
			ThumbnailURL: img.ThumbnailURL,
			Position:     img.Position,
		})
	}

	var vendorResp *dto.ReviewVendorResponse
	if rev.VendorResponse != nil && rev.VendorRespondedAt != nil {
		vendorResp = &dto.ReviewVendorResponse{
			Content:     *rev.VendorResponse,
			RespondedAt: *rev.VendorRespondedAt,
		}
	}

	return &dto.ReviewResponse{
		ID:                 rev.ID,
		ProductID:          rev.ProductID,
		UserID:             rev.UserID,
		Rating:             rev.Rating,
		Title:              rev.Title,
		Comment:            rev.Content,
		Pros:               repository.ProsConsStrings(rev.Pros),
		Cons:               repository.ProsConsStrings(rev.Cons),
		IsVerifiedPurchase: rev.IsVerifiedPurchase,
		HelpfulCount:       rev.HelpfulCount,
		Images:             imgItems,
		VendorResponse:     vendorResp,
		CreatedAt:          rev.CreatedAt,
	}
}

func sanitizeStringSlice(in []string) []string {
	if in == nil {
		return []string{}
	}
	out := make([]string, 0, len(in))
	for _, s := range in {
		clean := sanitizer.SanitizeStrict(s)
		if clean != "" {
			out = append(out, clean)
		}
	}
	return out
}
