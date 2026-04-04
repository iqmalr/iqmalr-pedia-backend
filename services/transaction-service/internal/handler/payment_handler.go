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

// PaymentHandler exposes payment HTTP handlers.
type PaymentHandler struct {
	svc service.PaymentService
}

// NewPaymentHandler constructs a PaymentHandler.
func NewPaymentHandler(svc service.PaymentService) *PaymentHandler {
	return &PaymentHandler{svc: svc}
}

func writePaymentError(c *gin.Context, err error) {
	var be *service.BusinessError
	if errors.As(err, &be) {
		status := http.StatusBadRequest
		switch be.Code {
		case "UNAUTHORIZED":
			status = http.StatusUnauthorized
		case "NOT_FOUND", "ORDER_NOT_FOUND":
			status = http.StatusNotFound
		case "ORDER_FORBIDDEN":
			status = http.StatusForbidden
		case "PAYMENT_EXPIRED":
			status = http.StatusBadRequest
		}
		appresp.Error(c, status, be.Code, be.Msg, nil)
		return
	}
	appresp.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error", nil)
}

func paymentUserID(c *gin.Context) (uuid.UUID, bool) {
	return appmw.UserIDFromContext(c)
}

// GetPaymentMethods handles GET /api/v1/payments/methods (optional auth).
func (h *PaymentHandler) GetPaymentMethods(c *gin.Context) {
	data, err := h.svc.GetAvailablePaymentMethods(c.Request.Context())
	if err != nil {
		writePaymentError(c, err)
		return
	}
	appresp.OK(c, "Payment methods retrieved successfully", data)
}

// ProcessPayment handles POST /api/v1/payments/process.
func (h *PaymentHandler) ProcessPayment(c *gin.Context) {
	uid, ok := paymentUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	var req dto.ProcessPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", err.Error(), nil)
		return
	}
	data, err := h.svc.ProcessPayment(c.Request.Context(), uid.String(), req)
	if err != nil {
		writePaymentError(c, err)
		return
	}
	appresp.Created(c, "Payment initiated successfully", data)
}

// GetPaymentStatus handles GET /api/v1/payments/:id.
func (h *PaymentHandler) GetPaymentStatus(c *gin.Context) {
	uid, ok := paymentUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	id := c.Param("id")
	data, err := h.svc.GetPaymentStatus(c.Request.Context(), uid.String(), id)
	if err != nil {
		writePaymentError(c, err)
		return
	}
	appresp.OK(c, "Payment status retrieved successfully", data)
}

// UploadPaymentProof is a stub for POST /api/v1/payments/:id/proof.
func (h *PaymentHandler) UploadPaymentProof(c *gin.Context) {
	uid, ok := paymentUserID(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	_ = c.Param("id")
	_ = uid
	// Stub: multipart not persisted in this iteration
	now := time.Now().UTC().Format(time.RFC3339)
	appresp.OK(c, "Payment proof uploaded successfully", dto.UploadPaymentProofResponse{
		PaymentProofURL: "https://cdn.iqmalrpedia.com/payments/proof-stub.jpg",
		UploadedAt:      now,
	})
}

// StripeWebhook handles POST /api/v1/payments/webhook/stripe (raw body + signature).
func (h *PaymentHandler) StripeWebhook(c *gin.Context) {
	payload, err := c.GetRawData()
	if err != nil {
		c.Status(http.StatusOK)
		return
	}
	sig := c.GetHeader("Stripe-Signature")
	_ = h.svc.HandleStripeWebhook(c.Request.Context(), payload, sig)
	c.Status(http.StatusOK)
}
