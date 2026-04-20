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

// FeedHandler handles HTTP requests for the homepage feed.
type FeedHandler struct {
	svc *service.FeedService
}

func NewFeedHandler(svc *service.FeedService) *FeedHandler {
	return &FeedHandler{svc: svc}
}

// GetHomepageFeed handles GET /api/v1/feed/homepage
func (h *FeedHandler) GetHomepageFeed(c *gin.Context) {
	sections := c.Query("sections")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "12"))

	userID := dto.ParseUserID(c.Value("user_id"))

	feed, err := h.svc.GetHomepageFeed(c.Request.Context(), userID, sections, limit)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to load homepage feed")
		return
	}

	SuccessResponse(c, http.StatusOK, "homepage feed", feed)
}

// GetSectionDetail handles GET /api/v1/feed/sections/:section
func (h *FeedHandler) GetSectionDetail(c *gin.Context) {
	section := c.Param("section")
	if !dto.ValidSections[section] {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid section name; valid sections: trending, best_sellers, top_rated, new_arrivals, biggest_discount, recently_viewed")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	var categoryID *uuid.UUID
	if v := c.Query("category"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			categoryID = &id
		} else {
			ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid category UUID")
			return
		}
	}

	userID := dto.ParseUserID(c.Value("user_id"))

	detail, err := h.svc.GetSectionDetail(c.Request.Context(), section, userID, page, limit, categoryID)
	if err != nil {
		if errors.Is(err, service.ErrInvalidSection) {
			ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to load section detail")
		return
	}

	SuccessResponse(c, http.StatusOK, "section detail", detail)
}

// TrackView handles POST /api/v1/feed/views
func (h *FeedHandler) TrackView(c *gin.Context) {
	var req dto.TrackViewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "product_id is required")
		return
	}

	productID, err := uuid.Parse(req.ProductID)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid product_id format")
		return
	}

	rawUserID, exists := c.Get("user_id")
	if !exists {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	userID, ok := rawUserID.(uuid.UUID)
	if !ok {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "invalid user identity")
		return
	}

	err = h.svc.TrackView(c.Request.Context(), userID, productID)
	if err != nil {
		if errors.Is(err, service.ErrProductViewNotFound) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "product not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to track view")
		return
	}

	SuccessResponse(c, http.StatusCreated, "view tracked", nil)
}
