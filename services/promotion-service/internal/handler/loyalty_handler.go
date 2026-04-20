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

type LoyaltyHandler struct {
	svc   service.LoyaltyService
	cache cache.Cache
}

func NewLoyaltyHandler(svc service.LoyaltyService, cache cache.Cache) *LoyaltyHandler {
	return &LoyaltyHandler{svc: svc, cache: cache}
}

// EarnPoints handles POST /internal/loyalty/earn (internal token required).
func (h *LoyaltyHandler) EarnPoints(c *gin.Context) {
	var req dto.EarnPointsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.Earn(c.Request.Context(), &req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	// Invalidate the cached balance so the next read reflects the earned points.
	_ = h.cache.Delete(c.Request.Context(), cache.KeyLoyaltyBalance(req.UserID))

	SuccessResponse(c, http.StatusOK, "Points earned successfully", resp)
}

// RedeemPoints handles POST /api/v1/loyalty/redeem (customer).
func (h *LoyaltyHandler) RedeemPoints(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	var req dto.RedeemPointsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.Redeem(c.Request.Context(), userID, &req)
	if err != nil {
		var promoErr *service.PromoError
		if errors.As(err, &promoErr) {
			ErrorResponse(c, http.StatusBadRequest, promoErr.Code, promoErr.Message)
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
		return
	}

	// Invalidate cached balance after redemption.
	_ = h.cache.Delete(c.Request.Context(), cache.KeyLoyaltyBalance(userID.String()))

	SuccessResponse(c, http.StatusOK, "Points redeemed successfully", resp)
}

// GetBalance handles GET /api/v1/loyalty/balance (customer).
func (h *LoyaltyHandler) GetBalance(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	cacheKey := cache.KeyLoyaltyBalance(userID.String())
	var cached dto.LoyaltyBalanceResponse
	if found, _ := h.cache.Get(c.Request.Context(), cacheKey, &cached); found {
		SuccessResponse(c, http.StatusOK, "Balance retrieved successfully", &cached)
		return
	}

	resp, err := h.svc.GetBalance(c.Request.Context(), userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	_ = h.cache.Set(c.Request.Context(), cacheKey, resp, cache.TTLLoyaltyBalance)

	SuccessResponse(c, http.StatusOK, "Balance retrieved successfully", resp)
}

// handleError translates service errors to HTTP responses.
func (h *LoyaltyHandler) handleError(c *gin.Context, err error) {
	var promoErr *service.PromoError
	if errors.As(err, &promoErr) {
		ErrorResponse(c, http.StatusBadRequest, promoErr.Code, promoErr.Message)
		return
	}
	ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
}
