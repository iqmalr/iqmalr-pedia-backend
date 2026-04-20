package dto

import (
	"time"

	"github.com/google/uuid"
)

// --- Requests ---

// CreateReviewRequest is the body for POST /products/:id/reviews.
type CreateReviewRequest struct {
	Rating      int      `json:"rating" binding:"required,min=1,max=5"`
	Title       string   `json:"title" binding:"omitempty,max=200"`
	Comment     string   `json:"comment" binding:"required,min=10"`
	Pros        []string `json:"pros"`
	Cons        []string `json:"cons"`
	OrderItemID string   `json:"order_item_id"`
}

// ListReviewsRequest holds validated query params for GET /products/:id/reviews.
type ListReviewsRequest struct {
	Page   int
	Limit  int
	Rating *int   // filter by exact rating 1-5
	Sort   string // created_at | helpful_count | rating
	Order  string // asc | desc
}

// --- Sub-shapes ---

// ReviewUserSummary is the partial user object embedded in review responses.
type ReviewUserSummary struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url,omitempty"`
}

// ReviewImageItem represents a single review image.
type ReviewImageItem struct {
	ID           uuid.UUID `json:"id"`
	ImageURL     string    `json:"image_url"`
	ThumbnailURL *string   `json:"thumbnail_url,omitempty"`
	Position     int       `json:"position"`
}

// ReviewVendorResponse is the vendor's reply embedded in a review response.
type ReviewVendorResponse struct {
	Content     string    `json:"content"`
	RespondedAt time.Time `json:"responded_at"`
}

// --- Responses ---

// ReviewResponse is the canonical shape returned for a single review.
type ReviewResponse struct {
	ID                 uuid.UUID             `json:"id"`
	ProductID          uuid.UUID             `json:"product_id"`
	UserID             uuid.UUID             `json:"user_id"`
	User               *ReviewUserSummary    `json:"user,omitempty"`
	Rating             int                   `json:"rating"`
	Title              *string               `json:"title,omitempty"`
	Comment            string                `json:"comment"`
	Pros               []string              `json:"pros"`
	Cons               []string              `json:"cons"`
	IsVerifiedPurchase bool                  `json:"is_verified_purchase"`
	HelpfulCount       int                   `json:"helpful_count"`
	Images             []ReviewImageItem     `json:"images"`
	VendorResponse     *ReviewVendorResponse `json:"vendor_response,omitempty"`
	CreatedAt          time.Time             `json:"created_at"`
}

// RatingDistribution maps each star level (1-5) to its count.
type RatingDistribution map[int]int

// ReviewSummary holds aggregate stats for a product's reviews.
type ReviewSummary struct {
	Total              int64              `json:"total"`
	RatingAvg          float64            `json:"rating_avg"`
	RatingDistribution RatingDistribution `json:"rating_distribution"`
}

// ListReviewsResponse is the envelope for GET /products/:id/reviews.
type ListReviewsResponse struct {
	Reviews    []*ReviewResponse `json:"reviews"`
	Summary    *ReviewSummary    `json:"summary"`
	Pagination *Pagination       `json:"pagination"`
}
