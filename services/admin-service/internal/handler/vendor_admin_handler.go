package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/service"
)

// VendorAdminHandler handles admin vendor management endpoints.
type VendorAdminHandler struct {
	vendorAdminSvc service.VendorAdminService
}

// NewVendorAdminHandler creates a VendorAdminHandler.
func NewVendorAdminHandler(svc service.VendorAdminService) *VendorAdminHandler {
	return &VendorAdminHandler{vendorAdminSvc: svc}
}

// ListVendors godoc
// GET /api/v1/admin/vendors
// Query: page, limit, search, verification_status, status, sort, order
func (h *VendorAdminHandler) ListVendors(c *gin.Context) {
	var req dto.ListVendorsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	applyVendorListDefaults(&req)

	result, err := h.vendorAdminSvc.ListVendors(c.Request.Context(), req)
	if err != nil {
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to fetch vendor list", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "vendors retrieved", result)
}

// ListPendingVendors godoc
// GET /api/v1/admin/vendors/pending
// Same query params as ListVendors; verification_status is forced to "pending".
func (h *VendorAdminHandler) ListPendingVendors(c *gin.Context) {
	var req dto.ListVendorsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	applyVendorListDefaults(&req)

	result, err := h.vendorAdminSvc.ListPendingVendors(c.Request.Context(), req)
	if err != nil {
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to fetch pending vendor list", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "pending vendors retrieved", result)
}

// GetVendor godoc
// GET /api/v1/admin/vendors/:id
func (h *VendorAdminHandler) GetVendor(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "id must be a valid UUID", nil)
		return
	}

	full, err := h.vendorAdminSvc.GetVendor(c.Request.Context(), id)
	if err != nil {
		if isNotFound(err) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "vendor not found", nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to fetch vendor", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "vendor retrieved", full)
}

// ApproveVendor godoc
// POST /api/v1/admin/vendors/:id/approve
// Body: { "notes": "..." }  (optional)
func (h *VendorAdminHandler) ApproveVendor(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "id must be a valid UUID", nil)
		return
	}

	// notes is optional — tolerate missing/empty body
	var req dto.ApproveVendorRequest
	_ = c.ShouldBindJSON(&req)

	adminID := adminIDFromCtx(c)

	if err := h.vendorAdminSvc.ApproveVendor(c.Request.Context(), adminID, id, req.Notes); err != nil {
		if errors.Is(err, service.ErrStateConflict) {
			ErrorResponse(c, http.StatusConflict, "VENDOR_STATE_CONFLICT",
				"vendor must be in 'pending' state to approve", nil)
			return
		}
		if isNotFound(err) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "vendor not found", nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to approve vendor", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "vendor approved", nil)
}

// RejectVendor godoc
// POST /api/v1/admin/vendors/:id/reject
// Body: { "reason": "..." }  (required, min length 3)
func (h *VendorAdminHandler) RejectVendor(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "id must be a valid UUID", nil)
		return
	}

	var req dto.RejectVendorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	adminID := adminIDFromCtx(c)

	if err := h.vendorAdminSvc.RejectVendor(c.Request.Context(), adminID, id, req.Reason); err != nil {
		if errors.Is(err, service.ErrStateConflict) {
			ErrorResponse(c, http.StatusConflict, "VENDOR_STATE_CONFLICT",
				"vendor must be in 'pending' state to reject", nil)
			return
		}
		if isNotFound(err) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "vendor not found", nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to reject vendor", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "vendor rejected", nil)
}

// SuspendVendor godoc
// POST /api/v1/admin/vendors/:id/suspend
// Body: { "reason": "..." }  (required, min length 3)
func (h *VendorAdminHandler) SuspendVendor(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "id must be a valid UUID", nil)
		return
	}

	var req dto.SuspendVendorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	adminID := adminIDFromCtx(c)

	if err := h.vendorAdminSvc.SuspendVendor(c.Request.Context(), adminID, id, req.Reason); err != nil {
		if errors.Is(err, service.ErrStateConflict) {
			ErrorResponse(c, http.StatusConflict, "VENDOR_STATE_CONFLICT",
				"vendor must be in 'approved' state to suspend", nil)
			return
		}
		if isNotFound(err) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "vendor not found", nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to suspend vendor", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "vendor suspended", nil)
}

// ActivateVendor godoc
// POST /api/v1/admin/vendors/:id/activate
func (h *VendorAdminHandler) ActivateVendor(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "id must be a valid UUID", nil)
		return
	}

	adminID := adminIDFromCtx(c)

	if err := h.vendorAdminSvc.ActivateVendor(c.Request.Context(), adminID, id); err != nil {
		if errors.Is(err, service.ErrStateConflict) {
			ErrorResponse(c, http.StatusConflict, "VENDOR_STATE_CONFLICT",
				"vendor must be in 'suspended' state to activate", nil)
			return
		}
		if isNotFound(err) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "vendor not found", nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to activate vendor", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "vendor activated", nil)
}

// UpdateCommission godoc
// PUT /api/v1/admin/vendors/:id/commission
// Body: { "rate": 7.5 }
func (h *VendorAdminHandler) UpdateCommission(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "id must be a valid UUID", nil)
		return
	}

	var req dto.UpdateCommissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	adminID := adminIDFromCtx(c)

	if err := h.vendorAdminSvc.UpdateCommission(c.Request.Context(), adminID, id, req.Rate); err != nil {
		if isNotFound(err) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "vendor not found", nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to update commission rate", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "commission rate updated", nil)
}

// -----------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------

// applyVendorListDefaults sets sensible defaults and caps for pagination.
func applyVendorListDefaults(req *dto.ListVendorsRequest) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Limit <= 0 {
		req.Limit = 20
	}
	if req.Limit > 100 {
		req.Limit = 100
	}
}
