package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/service"
)

// OrderAdminHandler handles admin order management endpoints.
type OrderAdminHandler struct {
	orderAdminSvc service.OrderAdminService
}

// NewOrderAdminHandler creates an OrderAdminHandler.
func NewOrderAdminHandler(svc service.OrderAdminService) *OrderAdminHandler {
	return &OrderAdminHandler{orderAdminSvc: svc}
}

// ListOrders godoc
// GET /api/v1/admin/orders
// Query: page, limit, status, payment_status, vendor_id, user_id, start_date, end_date, search, min_amount, max_amount
func (h *OrderAdminHandler) ListOrders(c *gin.Context) {
	var req dto.ListOrdersAdminRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	adminID := adminIDFromCtx(c)

	result, err := h.orderAdminSvc.ListOrders(c.Request.Context(), adminID, req)
	if err != nil {
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to fetch order list", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "orders retrieved", result)
}

// GetOrder godoc
// GET /api/v1/admin/orders/:id
func (h *OrderAdminHandler) GetOrder(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "id must be a valid UUID", nil)
		return
	}

	adminID := adminIDFromCtx(c)

	order, err := h.orderAdminSvc.GetOrder(c.Request.Context(), adminID, id)
	if err != nil {
		if isNotFound(err) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "order not found", nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to fetch order", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "order retrieved", order)
}

// UpdateOrderStatus godoc
// PUT /api/v1/admin/orders/:id/status
func (h *OrderAdminHandler) UpdateOrderStatus(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "id must be a valid UUID", nil)
		return
	}

	var req dto.UpdateOrderStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	adminID := adminIDFromCtx(c)

	if err := h.orderAdminSvc.OverrideStatus(
		c.Request.Context(),
		adminID,
		id,
		req.Status,
		req.Reason,
		req.TrackingNumber,
	); err != nil {
		if errors.Is(err, service.ErrOrderConflict) {
			ErrorResponse(c, http.StatusConflict, "ORDER_STATE_CONFLICT", "order is not in a valid state for this transition", nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to update order status", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "order status updated", nil)
}

// RefundOrder godoc
// POST /api/v1/admin/orders/:id/refund
func (h *OrderAdminHandler) RefundOrder(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "id must be a valid UUID", nil)
		return
	}

	var req dto.RefundOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	adminID := adminIDFromCtx(c)

	result, err := h.orderAdminSvc.Refund(c.Request.Context(), adminID, id, req.Amount, req.Reason)
	if err != nil {
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to issue refund: "+err.Error(), nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "refund issued", result)
}
