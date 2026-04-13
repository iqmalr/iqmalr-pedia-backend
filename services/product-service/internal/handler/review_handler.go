package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/service"
)

// ReviewHandler handles HTTP requests for product reviews.
type ReviewHandler struct {
	svc *service.ReviewService
}

func NewReviewHandler(svc *service.ReviewService) *ReviewHandler {
	return &ReviewHandler{svc: svc}
}

// ListReviews handles GET /api/v1/products/:id/reviews
func (h *ReviewHandler) ListReviews(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid product id")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	sort := c.DefaultQuery("sort", "created_at")
	order := c.DefaultQuery("order", "desc")

	params := dto.ListReviewsRequest{
		Page:  page,
		Limit: limit,
		Sort:  sort,
		Order: order,
	}

	if v := c.Query("rating"); v != "" {
		if r, err := strconv.Atoi(v); err == nil && r >= 1 && r <= 5 {
			params.Rating = &r
		} else {
			ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "rating must be an integer between 1 and 5")
			return
		}
	}

	resp, err := h.svc.ListReviews(c.Request.Context(), productID, params)
	if err != nil {
		if errors.Is(err, service.ErrProductNotFound) {
			ErrorResponse(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "could not retrieve reviews")
		return
	}

	if resp.Reviews == nil {
		resp.Reviews = []*dto.ReviewResponse{}
	}

	SuccessResponse(c, http.StatusOK, "Reviews retrieved successfully", resp)
}

// CreateReview handles POST /api/v1/products/:id/reviews
// Requires the caller to supply X-User-ID header (set by API gateway after JWT validation).
func (h *ReviewHandler) CreateReview(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid product id")
		return
	}

	userIDStr := c.GetHeader("X-User-ID")
	if userIDStr == "" {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid user id in request header")
		return
	}

	var req dto.CreateReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.CreateReview(c.Request.Context(), productID, userID, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrProductNotFound):
			ErrorResponse(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", "Product not found")
		case errors.Is(err, service.ErrReviewDuplicate):
			ErrorResponse(c, http.StatusConflict, "REVIEW_DUPLICATE", "You have already reviewed this product")
		default:
			ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "could not create review")
		}
		return
	}

	SuccessResponse(c, http.StatusCreated, "Review submitted successfully", resp)
}

// MarkHelpful handles POST /api/v1/products/:productId/reviews/:reviewId/helpful
// Requires X-User-ID header.
func (h *ReviewHandler) MarkHelpful(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("productId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid product id")
		return
	}

	reviewID, err := uuid.Parse(c.Param("reviewId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid review id")
		return
	}

	userIDStr := c.GetHeader("X-User-ID")
	if userIDStr == "" {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid user id in request header")
		return
	}

	helpfulCount, err := h.svc.MarkHelpful(c.Request.Context(), productID, reviewID, userID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrReviewNotFound):
			ErrorResponse(c, http.StatusNotFound, "REVIEW_NOT_FOUND", "Review not found")
		case errors.Is(err, service.ErrReviewProductMismatch):
			ErrorResponse(c, http.StatusNotFound, "REVIEW_NOT_FOUND", "Review not found for this product")
		default:
			ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "could not record helpful vote")
		}
		return
	}

	SuccessResponse(c, http.StatusOK, "Helpful vote recorded", gin.H{
		"review_id":     reviewID,
		"helpful_count": helpfulCount,
	})
}
