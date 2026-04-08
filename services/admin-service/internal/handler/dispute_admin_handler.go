package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/service"
)

// DisputeAdminHandler handles admin dispute management endpoints.
type DisputeAdminHandler struct {
	disputeAdminSvc service.DisputeAdminService
}

// NewDisputeAdminHandler creates a DisputeAdminHandler.
func NewDisputeAdminHandler(svc service.DisputeAdminService) *DisputeAdminHandler {
	return &DisputeAdminHandler{disputeAdminSvc: svc}
}

// ListDisputes godoc
// GET /api/v1/admin/disputes
// Query: page, limit, order_id, user_id, status, from, to
func (h *DisputeAdminHandler) ListDisputes(c *gin.Context) {
	var req dto.ListDisputesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	adminID := adminIDFromCtx(c)

	result, err := h.disputeAdminSvc.ListDisputes(c.Request.Context(), adminID, req)
	if err != nil {
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to fetch dispute list", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "disputes retrieved", result)
}

// GetDispute godoc
// GET /api/v1/admin/disputes/:id
func (h *DisputeAdminHandler) GetDispute(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "id must be a valid UUID", nil)
		return
	}

	adminID := adminIDFromCtx(c)

	dispute, err := h.disputeAdminSvc.GetDispute(c.Request.Context(), adminID, id)
	if err != nil {
		if isNotFound(err) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "dispute not found", nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to fetch dispute", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "dispute retrieved", dispute)
}

// ResolveDispute godoc
// POST /api/v1/admin/disputes/:id/resolve
func (h *DisputeAdminHandler) ResolveDispute(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "id must be a valid UUID", nil)
		return
	}

	var req dto.ResolveDisputeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	adminID := adminIDFromCtx(c)

	result, err := h.disputeAdminSvc.Resolve(
		c.Request.Context(),
		adminID,
		id,
		req.ResolutionNotes,
		req.Refund,
	)
	if err != nil {
		if errors.Is(err, service.ErrDisputeConflict) {
			ErrorResponse(c, http.StatusConflict, "DISPUTE_ALREADY_RESOLVED", "dispute is already resolved", nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to resolve dispute: "+err.Error(), nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "dispute resolved", result)
}
