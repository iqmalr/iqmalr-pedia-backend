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

type CouponHandler struct {
	svc   service.CouponService
	cache cache.Cache
}

func NewCouponHandler(svc service.CouponService, cache cache.Cache) *CouponHandler {
	return &CouponHandler{svc: svc, cache: cache}
}

// CreateCoupon handles POST /api/v1/promotions (admin only).
func (h *CouponHandler) CreateCoupon(c *gin.Context) {
	var req dto.CreateCouponRequest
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

	SuccessResponse(c, http.StatusCreated, "Coupon created successfully", resp)
}

// ListCoupons handles GET /api/v1/promotions (admin only).
func (h *CouponHandler) ListCoupons(c *gin.Context) {
	var q dto.ListCouponsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.List(c.Request.Context(), &q)
	if err != nil {
		h.handleError(c, err)
		return
	}

	SuccessResponse(c, http.StatusOK, "Coupons retrieved successfully", resp)
}

// GetCoupon handles GET /api/v1/promotions/:promotionId (admin, customer).
func (h *CouponHandler) GetCoupon(c *gin.Context) {
	id, err := uuid.Parse(c.Param("promotionId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid promotion ID")
		return
	}

	cacheKey := cache.KeyPromoDetail(id.String())
	var cached dto.CouponResponse
	if found, _ := h.cache.Get(c.Request.Context(), cacheKey, &cached); found {
		SuccessResponse(c, http.StatusOK, "Coupon retrieved successfully", &cached)
		return
	}

	resp, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	_ = h.cache.Set(c.Request.Context(), cacheKey, resp, cache.TTLPromoDetail)

	SuccessResponse(c, http.StatusOK, "Coupon retrieved successfully", resp)
}

// UpdateCoupon handles PUT /api/v1/promotions/:promotionId (admin only).
func (h *CouponHandler) UpdateCoupon(c *gin.Context) {
	id, err := uuid.Parse(c.Param("promotionId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid promotion ID")
		return
	}

	var req dto.UpdateCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.Update(c.Request.Context(), id, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	// Invalidate both the detail cache and code cache (code not changing but
	// stale detail must be cleared; code cache is keyed by code string which we
	// don't have here — the service layer must handle deeper invalidation if
	// needed; we invalidate by ID only at the handler level).
	_ = h.cache.Delete(c.Request.Context(), cache.KeyPromoDetail(id.String()))
	if resp.Code != "" {
		_ = h.cache.Delete(c.Request.Context(), cache.KeyPromoCode(resp.Code))
	}

	SuccessResponse(c, http.StatusOK, "Coupon updated successfully", resp)
}

// ValidateCoupon handles POST /api/v1/promotions/validate (customer).
func (h *CouponHandler) ValidateCoupon(c *gin.Context) {
	var req dto.ValidateCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.Validate(c.Request.Context(), &req)
	if err != nil {
		var promoErr *service.PromoError
		if errors.As(err, &promoErr) {
			ErrorResponse(c, http.StatusBadRequest, promoErr.Code, promoErr.Message)
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
		return
	}

	SuccessResponse(c, http.StatusOK, "Coupon validated successfully", resp)
}

// ApplyCoupon handles POST /internal/promotions/apply (internal token required).
func (h *CouponHandler) ApplyCoupon(c *gin.Context) {
	var req dto.ApplyCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.Apply(c.Request.Context(), &req)
	if err != nil {
		var promoErr *service.PromoError
		if errors.As(err, &promoErr) {
			ErrorResponse(c, http.StatusBadRequest, promoErr.Code, promoErr.Message)
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
		return
	}

	// Invalidate detail and code caches so usage counts are fresh.
	_ = h.cache.Delete(c.Request.Context(), cache.KeyPromoDetail(req.PromotionID))
	_ = h.cache.Delete(c.Request.Context(), cache.KeyPromoCode(req.PromotionID))

	SuccessResponse(c, http.StatusOK, "Coupon applied successfully", resp)
}

// RevertCoupon handles POST /internal/promotions/revert (internal token required).
func (h *CouponHandler) RevertCoupon(c *gin.Context) {
	var req dto.RevertCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.Revert(c.Request.Context(), &req)
	if err != nil {
		var promoErr *service.PromoError
		if errors.As(err, &promoErr) {
			ErrorResponse(c, http.StatusBadRequest, promoErr.Code, promoErr.Message)
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
		return
	}

	SuccessResponse(c, http.StatusOK, "Coupon reverted successfully", resp)
}

// GetStatistics handles GET /api/v1/promotions/:promotionId/statistics (admin only).
func (h *CouponHandler) GetStatistics(c *gin.Context) {
	id, err := uuid.Parse(c.Param("promotionId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid promotion ID")
		return
	}

	var q dto.PromotionStatisticsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.GetStatistics(c.Request.Context(), id, &q)
	if err != nil {
		h.handleError(c, err)
		return
	}

	SuccessResponse(c, http.StatusOK, "Statistics retrieved successfully", resp)
}

// UsageAggregate handles GET /internal/coupons/usage-aggregate (internal token required).
func (h *CouponHandler) UsageAggregate(c *gin.Context) {
	var q dto.UsageAggregateQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.GetUsageAggregate(c.Request.Context(), &q)
	if err != nil {
		h.handleError(c, err)
		return
	}

	SuccessResponse(c, http.StatusOK, "Usage aggregate retrieved successfully", resp)
}

// handleError translates service errors to HTTP responses.
func (h *CouponHandler) handleError(c *gin.Context, err error) {
	var promoErr *service.PromoError
	if errors.As(err, &promoErr) {
		ErrorResponse(c, http.StatusBadRequest, promoErr.Code, promoErr.Message)
		return
	}
	ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
}
