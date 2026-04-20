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

// CheckoutHandler exposes checkout HTTP handlers.
type CheckoutHandler struct {
	svc service.CheckoutService
}

// NewCheckoutHandler constructs a CheckoutHandler.
func NewCheckoutHandler(svc service.CheckoutService) *CheckoutHandler {
	return &CheckoutHandler{svc: svc}
}

func writeCheckoutError(c *gin.Context, err error) {
	var be *service.BusinessError
	if errors.As(err, &be) {
		status := http.StatusBadRequest
		switch be.Code {
		case "UNAUTHORIZED":
			status = http.StatusUnauthorized
		case "CHECKOUT_NOT_FOUND", "CART_NOT_FOUND", "NOT_FOUND":
			status = http.StatusNotFound
		case "CHECKOUT_FORBIDDEN", "CART_FORBIDDEN":
			status = http.StatusForbidden
		}
		appresp.Error(c, status, be.Code, be.Msg, nil)
		return
	}
	appresp.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error", nil)
}

func checkoutUserID(c *gin.Context) (uuid.UUID, bool) {
	return appmw.UserIDFromContext(c)
}

// CreateSession handles POST /api/v1/checkout.
func (h *CheckoutHandler) CreateSession(c *gin.Context) {
	uid, ok := checkoutUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	var req dto.CreateCheckoutSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", err.Error(), nil)
		return
	}
	data, err := h.svc.CreateSession(c.Request.Context(), uid.String(), req)
	if err != nil {
		writeCheckoutError(c, err)
		return
	}
	appresp.Created(c, "Checkout session created", data)
}

// GetSession handles GET /api/v1/checkout/:id.
func (h *CheckoutHandler) GetSession(c *gin.Context) {
	uid, ok := checkoutUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	data, err := h.svc.GetSession(c.Request.Context(), uid.String(), c.Param("id"))
	if err != nil {
		writeCheckoutError(c, err)
		return
	}
	appresp.OK(c, "Checkout session retrieved", data)
}

// SetShippingAddress handles PUT /api/v1/checkout/:id/address.
func (h *CheckoutHandler) SetShippingAddress(c *gin.Context) {
	uid, ok := checkoutUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	var req dto.SetShippingAddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", err.Error(), nil)
		return
	}
	if err := h.svc.SetShippingAddress(c.Request.Context(), uid.String(), c.Param("id"), req); err != nil {
		writeCheckoutError(c, err)
		return
	}
	appresp.OK(c, "Shipping address saved", nil)
}

// GetShippingMethods handles GET /api/v1/checkout/:id/shipping-methods.
func (h *CheckoutHandler) GetShippingMethods(c *gin.Context) {
	uid, ok := checkoutUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	data, err := h.svc.GetShippingMethods(c.Request.Context(), uid.String(), c.Param("id"))
	if err != nil {
		writeCheckoutError(c, err)
		return
	}
	appresp.OK(c, "Shipping methods retrieved", gin.H{"options": data})
}

// SetShippingMethod handles PUT /api/v1/checkout/:id/shipping.
func (h *CheckoutHandler) SetShippingMethod(c *gin.Context) {
	uid, ok := checkoutUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	var req dto.SetShippingMethodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", err.Error(), nil)
		return
	}
	if err := h.svc.SetShippingMethod(c.Request.Context(), uid.String(), c.Param("id"), req); err != nil {
		writeCheckoutError(c, err)
		return
	}
	appresp.OK(c, "Shipping method saved", nil)
}

// ApplyPromo handles POST /api/v1/checkout/:id/apply-promo.
func (h *CheckoutHandler) ApplyPromo(c *gin.Context) {
	uid, ok := checkoutUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	var req dto.ApplyPromoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", err.Error(), nil)
		return
	}
	if err := h.svc.ApplyPromo(c.Request.Context(), uid.String(), c.Param("id"), req); err != nil {
		writeCheckoutError(c, err)
		return
	}
	appresp.OK(c, "Promo applied", nil)
}

// RemovePromo handles DELETE /api/v1/checkout/:id/promo.
func (h *CheckoutHandler) RemovePromo(c *gin.Context) {
	uid, ok := checkoutUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	if err := h.svc.RemovePromo(c.Request.Context(), uid.String(), c.Param("id")); err != nil {
		writeCheckoutError(c, err)
		return
	}
	appresp.OK(c, "Promo removed", nil)
}

// ApplyVendorVoucher handles POST /api/v1/checkout/:id/apply-vendor-voucher.
func (h *CheckoutHandler) ApplyVendorVoucher(c *gin.Context) {
	uid, ok := checkoutUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	var req dto.ApplyVendorVoucherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", err.Error(), nil)
		return
	}
	data, err := h.svc.ApplyVendorVoucher(c.Request.Context(), uid.String(), c.Param("id"), req)
	if err != nil {
		writeCheckoutError(c, err)
		return
	}
	appresp.OK(c, "Vendor voucher applied", data)
}

// RemoveVendorVoucher handles DELETE /api/v1/checkout/:id/vendor-voucher.
func (h *CheckoutHandler) RemoveVendorVoucher(c *gin.Context) {
	uid, ok := checkoutUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	code := c.Query("code")
	if code == "" {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", "code query parameter is required", nil)
		return
	}
	data, err := h.svc.RemoveVendorVoucher(c.Request.Context(), uid.String(), c.Param("id"), code)
	if err != nil {
		writeCheckoutError(c, err)
		return
	}
	appresp.OK(c, "Vendor voucher removed", data)
}

// GetAvailableVouchers handles GET /api/v1/checkout/:id/available-vouchers.
func (h *CheckoutHandler) GetAvailableVouchers(c *gin.Context) {
	uid, ok := checkoutUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	data, err := h.svc.GetAvailableVouchers(c.Request.Context(), uid.String(), c.Param("id"))
	if err != nil {
		writeCheckoutError(c, err)
		return
	}
	appresp.OK(c, "Available vouchers retrieved", data)
}

// ProcessPayment handles POST /api/v1/checkout/:id/pay.
func (h *CheckoutHandler) ProcessPayment(c *gin.Context) {
	uid, ok := checkoutUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	var req dto.ProcessCheckoutPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", err.Error(), nil)
		return
	}
	data, err := h.svc.ProcessPayment(c.Request.Context(), uid.String(), c.Param("id"), req)
	if err != nil {
		writeCheckoutError(c, err)
		return
	}
	appresp.Created(c, "Payment initiated", data)
}
