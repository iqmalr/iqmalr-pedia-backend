package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/service"
	appmw "github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/middleware"
	appresp "github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/response"
)

// CartHandler exposes HTTP handlers for cart operations.
type CartHandler struct {
	svc *service.CartService
}

// NewCartHandler constructs a CartHandler.
func NewCartHandler(svc *service.CartService) *CartHandler {
	return &CartHandler{svc: svc}
}

func cartIdentity(c *gin.Context) (userID *uuid.UUID, sessionID string) {
	if uid, ok := appmw.UserIDFromContext(c); ok {
		return &uid, ""
	}
	if sid, ok := appmw.SessionIDFromContext(c); ok {
		return nil, sid
	}
	return nil, ""
}

func writeHandlerError(c *gin.Context, err error) {
	var be *service.BusinessError
	if errors.As(err, &be) {
		status := http.StatusBadRequest
		switch be.Code {
		case "UNAUTHORIZED":
			status = http.StatusUnauthorized
		case "NOT_FOUND":
			status = http.StatusNotFound
		}
		appresp.Error(c, status, be.Code, be.Msg, nil)
		return
	}
	if errors.Is(err, service.ErrInsufficientStock) {
		appresp.Error(c, http.StatusBadRequest, "INSUFFICIENT_STOCK", err.Error(), nil)
		return
	}
	appresp.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error", nil)
}

// GetCart handles GET /api/v1/cart.
func (h *CartHandler) GetCart(c *gin.Context) {
	uid, sid := cartIdentity(c)
	data, err := h.svc.GetCart(c.Request.Context(), uid, sid)
	if err != nil {
		writeHandlerError(c, err)
		return
	}
	appresp.OK(c, "Cart retrieved successfully", data)
}

// AddItem handles POST /api/v1/cart/items.
func (h *CartHandler) AddItem(c *gin.Context) {
	var req dto.AddItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", err.Error(), nil)
		return
	}
	uid, sid := cartIdentity(c)
	data, err := h.svc.AddItemToCart(c.Request.Context(), uid, sid, &req)
	if err != nil {
		writeHandlerError(c, err)
		return
	}
	appresp.Created(c, "Item added to cart", data)
}

// UpdateItem handles PUT /api/v1/cart/items/:id.
func (h *CartHandler) UpdateItem(c *gin.Context) {
	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", "invalid item id", nil)
		return
	}
	var req dto.UpdateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", err.Error(), nil)
		return
	}
	uid, sid := cartIdentity(c)
	data, err := h.svc.UpdateCartItem(c.Request.Context(), uid, sid, itemID, req.Quantity)
	if err != nil {
		writeHandlerError(c, err)
		return
	}
	appresp.OK(c, "Cart item updated", data)
}

// RemoveItem handles DELETE /api/v1/cart/items/:id.
func (h *CartHandler) RemoveItem(c *gin.Context) {
	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", "invalid item id", nil)
		return
	}
	uid, sid := cartIdentity(c)
	data, err := h.svc.RemoveCartItem(c.Request.Context(), uid, sid, itemID)
	if err != nil {
		writeHandlerError(c, err)
		return
	}
	appresp.OK(c, "Item removed from cart", data)
}

// ClearCart handles DELETE /api/v1/cart.
func (h *CartHandler) ClearCart(c *gin.Context) {
	uid, sid := cartIdentity(c)
	if err := h.svc.ClearCart(c.Request.Context(), uid, sid); err != nil {
		writeHandlerError(c, err)
		return
	}
	appresp.OK(c, "Cart cleared successfully", nil)
}

// ApplyCoupon handles POST /api/v1/cart/coupon.
func (h *CartHandler) ApplyCoupon(c *gin.Context) {
	var req dto.ApplyCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", err.Error(), nil)
		return
	}
	uid, sid := cartIdentity(c)
	data, err := h.svc.ApplyCoupon(c.Request.Context(), uid, sid, req.Code)
	if err != nil {
		writeHandlerError(c, err)
		return
	}
	appresp.OK(c, "Coupon applied successfully", data)
}

// RemoveCoupon handles DELETE /api/v1/cart/coupon.
func (h *CartHandler) RemoveCoupon(c *gin.Context) {
	uid, sid := cartIdentity(c)
	data, err := h.svc.RemoveCoupon(c.Request.Context(), uid, sid)
	if err != nil {
		writeHandlerError(c, err)
		return
	}
	appresp.OK(c, "Coupon removed successfully", data)
}

// ValidateCart handles POST /api/v1/cart/validate.
// It checks every cart line against the product catalog for stock and price
// changes and returns a validation summary without mutating the cart.
func (h *CartHandler) ValidateCart(c *gin.Context) {
	uid, sid := cartIdentity(c)
	data, err := h.svc.ValidateCart(c.Request.Context(), uid, sid)
	if err != nil {
		writeHandlerError(c, err)
		return
	}
	msg := "Cart validated successfully"
	if !data.Valid {
		msg = "Cart has issues"
	}
	appresp.OK(c, msg, data)
}

// MergeCart handles POST /api/v1/cart/merge (authenticated user only).
func (h *CartHandler) MergeCart(c *gin.Context) {
	var req dto.MergeCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", err.Error(), nil)
		return
	}
	uid, ok := appmw.UserIDFromContext(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	data, err := h.svc.MergeGuestCart(c.Request.Context(), uid, req.SessionID)
	if err != nil {
		writeHandlerError(c, err)
		return
	}
	appresp.OK(c, "Cart merged successfully", data)
}
