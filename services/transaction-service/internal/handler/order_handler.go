package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/service"
	appmw "github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/middleware"
	appresp "github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/response"
)

// OrderHandler exposes HTTP handlers for order operations.
type OrderHandler struct {
	svc service.OrderService
}

// NewOrderHandler constructs an OrderHandler.
func NewOrderHandler(svc service.OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

func writeOrderError(c *gin.Context, err error) {
	var be *service.BusinessError
	if errors.As(err, &be) {
		status := http.StatusBadRequest
		switch be.Code {
		case "UNAUTHORIZED":
			status = http.StatusUnauthorized
		case "NOT_FOUND", "ORDER_NOT_FOUND":
			status = http.StatusNotFound
		case "ORDER_FORBIDDEN", "VENDOR_FORBIDDEN":
			status = http.StatusForbidden
		}
		appresp.Error(c, status, be.Code, be.Msg, nil)
		return
	}
	appresp.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error", nil)
}

func orderUserID(c *gin.Context) (uuid.UUID, bool) {
	return appmw.UserIDFromContext(c)
}

func orderActorRole(c *gin.Context) string {
	return appmw.RoleFromContext(c)
}

// CreateOrder handles POST /api/v1/orders.
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	uid, ok := orderUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	var req dto.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", err.Error(), nil)
		return
	}
	data, err := h.svc.CreateOrder(c.Request.Context(), uid.String(), req)
	if err != nil {
		writeOrderError(c, err)
		return
	}
	appresp.Created(c, "Order created successfully", data)
}

// ListOrders handles GET /api/v1/orders.
func (h *OrderHandler) ListOrders(c *gin.Context) {
	uid, ok := orderUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	var q dto.ListOrdersQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", err.Error(), nil)
		return
	}
	data, err := h.svc.ListOrders(c.Request.Context(), uid.String(), q)
	if err != nil {
		writeOrderError(c, err)
		return
	}
	appresp.OK(c, "Orders retrieved successfully", data)
}

// GetByOrderNumber handles GET /api/v1/orders/number/:orderNumber (must be registered before /:id).
func (h *OrderHandler) GetByOrderNumber(c *gin.Context) {
	uid, ok := orderUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	num := c.Param("orderNumber")
	data, err := h.svc.GetByOrderNumber(c.Request.Context(), uid.String(), orderActorRole(c), num)
	if err != nil {
		writeOrderError(c, err)
		return
	}
	appresp.OK(c, "Order retrieved successfully", data)
}

// GetOrderByID handles GET /api/v1/orders/:id.
func (h *OrderHandler) GetOrderByID(c *gin.Context) {
	uid, ok := orderUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	id := c.Param("id")
	data, err := h.svc.GetOrderByID(c.Request.Context(), uid.String(), orderActorRole(c), id)
	if err != nil {
		writeOrderError(c, err)
		return
	}
	appresp.OK(c, "Order retrieved successfully", data)
}

// CancelOrder handles PUT /api/v1/orders/:id/cancel.
func (h *OrderHandler) CancelOrder(c *gin.Context) {
	uid, ok := orderUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	id := c.Param("id")
	var req dto.CancelOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", err.Error(), nil)
		return
	}
	if err := h.svc.CancelOrder(c.Request.Context(), uid.String(), id, req); err != nil {
		writeOrderError(c, err)
		return
	}
	o, err := h.svc.GetOrderByID(c.Request.Context(), uid.String(), orderActorRole(c), id)
	if err != nil {
		writeOrderError(c, err)
		return
	}
	cancelData := dto.CancelOrderData{
		ID:           o.ID,
		Status:       o.Status,
		RefundStatus: "processing",
		RefundAmount: o.TotalAmount,
		CancelledAt:  time.Now().UTC(),
	}
	appresp.OK(c, "Order cancelled successfully", cancelData)
}

// UpdateOrderStatus handles PUT /api/v1/orders/:id/status.
func (h *OrderHandler) UpdateOrderStatus(c *gin.Context) {
	uid, ok := orderUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	id := c.Param("id")
	var req dto.UpdateOrderStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", err.Error(), nil)
		return
	}
	if err := h.svc.UpdateOrderStatus(c.Request.Context(), id, req, uid.String(), orderActorRole(c)); err != nil {
		writeOrderError(c, err)
		return
	}
	appresp.OK(c, "Order status updated successfully", nil)
}

// UpdateFulfillment handles PUT /api/v1/orders/:orderId/items/:itemId/fulfillment.
func (h *OrderHandler) UpdateFulfillment(c *gin.Context) {
	uid, ok := orderUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	orderID := c.Param("orderId")
	itemID := c.Param("itemId")
	var req dto.UpdateFulfillmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", err.Error(), nil)
		return
	}
	if err := h.svc.UpdateFulfillment(c.Request.Context(), orderID, itemID, req, uid.String(), orderActorRole(c)); err != nil {
		writeOrderError(c, err)
		return
	}
	appresp.OK(c, "Fulfillment updated successfully", nil)
}

// GetVendorOrderItems handles GET /api/v1/vendors/:id/order-items.
func (h *OrderHandler) GetVendorOrderItems(c *gin.Context) {
	uid, ok := orderUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	vendorID := c.Param("id")
	var q dto.ListVendorOrderItemsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", err.Error(), nil)
		return
	}
	data, err := h.svc.GetVendorOrderItems(c.Request.Context(), vendorID, q, uid.String(), orderActorRole(c))
	if err != nil {
		writeOrderError(c, err)
		return
	}
	appresp.OK(c, "Vendor order items retrieved successfully", data)
}
