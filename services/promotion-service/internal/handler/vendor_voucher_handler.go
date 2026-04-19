package handler

import (
	"errors"
	"math"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/cache"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/service"
)

type VendorVoucherHandler struct {
	svc   service.VendorVoucherService
	cache cache.Cache
}

func NewVendorVoucherHandler(svc service.VendorVoucherService, cache cache.Cache) *VendorVoucherHandler {
	return &VendorVoucherHandler{svc: svc, cache: cache}
}

// CreateVendorVoucher handles POST /api/v1/vendors/:vendorId/vouchers.
func (h *VendorVoucherHandler) CreateVendorVoucher(c *gin.Context) {
	vendorID, err := uuid.Parse(c.Param("vendorId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid vendor ID")
		return
	}

	var req dto.CreateVendorVoucherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.Create(c.Request.Context(), vendorID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	SuccessResponse(c, http.StatusCreated, "Vendor voucher created successfully", resp)
}

// ListVendorVouchers handles GET /api/v1/vendors/:vendorId/vouchers.
func (h *VendorVoucherHandler) ListVendorVouchers(c *gin.Context) {
	vendorID, err := uuid.Parse(c.Param("vendorId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid vendor ID")
		return
	}

	var q dto.ListVendorVouchersQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.List(c.Request.Context(), vendorID, &q)
	if err != nil {
		h.handleError(c, err)
		return
	}

	SuccessResponse(c, http.StatusOK, "Vendor vouchers retrieved successfully", resp)
}

// GetVendorVoucher handles GET /api/v1/vendors/:vendorId/vouchers/:id.
func (h *VendorVoucherHandler) GetVendorVoucher(c *gin.Context) {
	vendorID, err := uuid.Parse(c.Param("vendorId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid vendor ID")
		return
	}
	voucherID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid voucher ID")
		return
	}

	resp, err := h.svc.GetByID(c.Request.Context(), vendorID, voucherID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	SuccessResponse(c, http.StatusOK, "Vendor voucher retrieved successfully", resp)
}

// UpdateVendorVoucher handles PUT /api/v1/vendors/:vendorId/vouchers/:id.
func (h *VendorVoucherHandler) UpdateVendorVoucher(c *gin.Context) {
	vendorID, err := uuid.Parse(c.Param("vendorId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid vendor ID")
		return
	}
	voucherID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid voucher ID")
		return
	}

	var req dto.UpdateVendorVoucherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.Update(c.Request.Context(), vendorID, voucherID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	SuccessResponse(c, http.StatusOK, "Vendor voucher updated successfully", resp)
}

// DeleteVendorVoucher handles DELETE /api/v1/vendors/:vendorId/vouchers/:id.
func (h *VendorVoucherHandler) DeleteVendorVoucher(c *gin.Context) {
	vendorID, err := uuid.Parse(c.Param("vendorId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid vendor ID")
		return
	}
	voucherID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid voucher ID")
		return
	}

	if err := h.svc.Delete(c.Request.Context(), vendorID, voucherID); err != nil {
		h.handleError(c, err)
		return
	}

	SuccessResponse(c, http.StatusOK, "Vendor voucher disabled successfully", nil)
}

// GetVendorVoucherStatistics handles GET /api/v1/vendors/:vendorId/vouchers/:id/statistics.
func (h *VendorVoucherHandler) GetVendorVoucherStatistics(c *gin.Context) {
	vendorID, err := uuid.Parse(c.Param("vendorId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid vendor ID")
		return
	}
	voucherID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid voucher ID")
		return
	}

	resp, err := h.svc.GetStatistics(c.Request.Context(), vendorID, voucherID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	SuccessResponse(c, http.StatusOK, "Voucher statistics retrieved successfully", resp)
}

// ListStoreVouchers handles GET /api/v1/stores/:vendorId/vouchers (public).
func (h *VendorVoucherHandler) ListStoreVouchers(c *gin.Context) {
	vendorID, err := uuid.Parse(c.Param("vendorId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid vendor ID")
		return
	}

	page := 1
	limit := 10
	if p := c.DefaultQuery("page", "1"); p != "" {
		if v, err := parsePositiveInt(p); err == nil {
			page = v
		}
	}
	if l := c.DefaultQuery("limit", "10"); l != "" {
		if v, err := parsePositiveInt(l); err == nil && v <= 50 {
			limit = v
		}
	}

	items, total, err := h.svc.ListPublic(c.Request.Context(), vendorID, page, limit)
	if err != nil {
		h.handleError(c, err)
		return
	}

	SuccessResponse(c, http.StatusOK, "Store vouchers retrieved successfully", gin.H{
		"vouchers": items,
		"pagination": dto.Pagination{
			Page:       page,
			Limit:      limit,
			TotalItems: int(total),
			TotalPages: int(math.Ceil(float64(total) / float64(limit))),
		},
	})
}

// ValidateVendorVoucher handles POST /api/v1/vendor-vouchers/validate.
func (h *VendorVoucherHandler) ValidateVendorVoucher(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	var req dto.ValidateVendorVoucherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.Validate(c.Request.Context(), userID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	SuccessResponse(c, http.StatusOK, "Vendor voucher validated", resp)
}

// ApplyVendorVoucher handles POST /internal/vendor-vouchers/apply.
func (h *VendorVoucherHandler) ApplyVendorVoucher(c *gin.Context) {
	var req dto.ApplyVendorVoucherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.Apply(c.Request.Context(), &req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	SuccessResponse(c, http.StatusOK, "Vendor voucher applied successfully", resp)
}

// RevertVendorVoucher handles POST /internal/vendor-vouchers/revert.
func (h *VendorVoucherHandler) RevertVendorVoucher(c *gin.Context) {
	var req dto.RevertVendorVoucherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.Revert(c.Request.Context(), &req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	SuccessResponse(c, http.StatusOK, "Vendor voucher reverted successfully", resp)
}

func (h *VendorVoucherHandler) handleError(c *gin.Context, err error) {
	var promoErr *service.PromoError
	if errors.As(err, &promoErr) {
		status := http.StatusBadRequest
		switch promoErr.Code {
		case service.ErrCodeVVNotOwner: // VVCH_008 — Not vendor owner
			status = http.StatusForbidden
		case service.ErrCodeVVNotFound: // VVCH_009 — Vendor/voucher not found
			status = http.StatusNotFound
		}
		ErrorResponse(c, status, promoErr.Code, promoErr.Message)
		return
	}
	ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
}

func parsePositiveInt(s string) (int, error) {
	var v int
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, errors.New("not a number")
		}
		v = v*10 + int(c-'0')
	}
	if v <= 0 {
		return 0, errors.New("must be positive")
	}
	return v, nil
}
