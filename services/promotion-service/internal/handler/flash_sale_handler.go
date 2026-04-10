package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/cache"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/service"
)

type FlashSaleHandler struct {
	svc   service.FlashSaleService
	cache cache.Cache
}

func NewFlashSaleHandler(svc service.FlashSaleService, cache cache.Cache) *FlashSaleHandler {
	return &FlashSaleHandler{svc: svc, cache: cache}
}

// CreateFlashSale handles POST /api/v1/flash-sales (admin only).
func (h *FlashSaleHandler) CreateFlashSale(c *gin.Context) {
	var req dto.CreateFlashSaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	userID := c.MustGet("user_id").(uuid.UUID)

	resp, err := h.svc.Create(c.Request.Context(), &req, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	SuccessResponse(c, http.StatusCreated, "Flash sale created successfully", resp)
}

// GetActiveFlashSales handles GET /api/v1/flash-sales/active (customer).
func (h *FlashSaleHandler) GetActiveFlashSales(c *gin.Context) {
	const cacheKey = "flashsale:active"

	var cached []dto.ActiveFlashSaleResponse
	if found, _ := h.cache.Get(c.Request.Context(), cacheKey, &cached); found {
		SuccessResponse(c, http.StatusOK, "Active flash sales retrieved successfully", cached)
		return
	}

	resp, err := h.svc.GetActive(c.Request.Context())
	if err != nil {
		h.handleError(c, err)
		return
	}

	_ = h.cache.Set(c.Request.Context(), cacheKey, resp, cache.TTLFlashSale)

	SuccessResponse(c, http.StatusOK, "Active flash sales retrieved successfully", resp)
}

// ReserveFlashSale handles POST /api/v1/flash-sales/:flashSaleId/reserve (customer).
func (h *FlashSaleHandler) ReserveFlashSale(c *gin.Context) {
	flashSaleID, err := uuid.Parse(c.Param("flashSaleId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid flash sale ID")
		return
	}

	userID := c.MustGet("user_id").(uuid.UUID)

	var req dto.ReserveFlashSaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.Reserve(c.Request.Context(), flashSaleID, userID, &req)
	if err != nil {
		var promoErr *service.PromoError
		if errors.As(err, &promoErr) {
			ErrorResponse(c, http.StatusBadRequest, promoErr.Code, promoErr.Message)
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
		return
	}

	// Invalidate the flash sale stock cache so subsequent reads are fresh.
	_ = h.cache.Delete(c.Request.Context(), cache.KeyFlashSale(flashSaleID.String()))
	_ = h.cache.Delete(c.Request.Context(), "flashsale:active")

	SuccessResponse(c, http.StatusOK, "Flash sale item reserved successfully", resp)
}

// handleError translates service errors to HTTP responses.
func (h *FlashSaleHandler) handleError(c *gin.Context, err error) {
	var promoErr *service.PromoError
	if errors.As(err, &promoErr) {
		ErrorResponse(c, http.StatusBadRequest, promoErr.Code, promoErr.Message)
		return
	}
	ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
}
