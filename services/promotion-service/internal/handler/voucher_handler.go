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

type VoucherHandler struct {
	svc   service.VoucherService
	cache cache.Cache
}

func NewVoucherHandler(svc service.VoucherService, cache cache.Cache) *VoucherHandler {
	return &VoucherHandler{svc: svc, cache: cache}
}

// CreateBatch handles POST /api/v1/vouchers/batch (admin only).
func (h *VoucherHandler) CreateBatch(c *gin.Context) {
	var req dto.CreateVoucherBatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	userID := c.MustGet("user_id").(uuid.UUID)

	resp, err := h.svc.CreateBatch(c.Request.Context(), &req, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	SuccessResponse(c, http.StatusCreated, "Voucher batch created successfully", resp)
}

// GetMyVouchers handles GET /api/v1/vouchers/my (customer).
func (h *VoucherHandler) GetMyVouchers(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	cacheKey := cache.KeyUserVouchers(userID.String())
	var cached dto.UserVouchersResponse
	if found, _ := h.cache.Get(c.Request.Context(), cacheKey, &cached); found {
		SuccessResponse(c, http.StatusOK, "Vouchers retrieved successfully", &cached)
		return
	}

	resp, err := h.svc.GetUserVouchers(c.Request.Context(), userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	_ = h.cache.Set(c.Request.Context(), cacheKey, resp, cache.TTLUserVouchers)

	SuccessResponse(c, http.StatusOK, "Vouchers retrieved successfully", resp)
}

// AssignVoucher handles POST /api/v1/vouchers/assign (admin only).
func (h *VoucherHandler) AssignVoucher(c *gin.Context) {
	var req dto.AssignVoucherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	userID := c.MustGet("user_id").(uuid.UUID)

	resp, err := h.svc.Assign(c.Request.Context(), &req, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	// Invalidate the voucher cache for every user that was assigned a voucher.
	for _, assignment := range resp.Assignments {
		_ = h.cache.Delete(c.Request.Context(), cache.KeyUserVouchers(assignment.UserID.String()))
	}

	SuccessResponse(c, http.StatusOK, "Vouchers assigned successfully", resp)
}

// handleError translates service errors to HTTP responses.
func (h *VoucherHandler) handleError(c *gin.Context, err error) {
	var promoErr *service.PromoError
	if errors.As(err, &promoErr) {
		ErrorResponse(c, http.StatusBadRequest, promoErr.Code, promoErr.Message)
		return
	}
	ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
}
