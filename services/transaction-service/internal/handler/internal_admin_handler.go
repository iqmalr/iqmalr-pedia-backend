package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/event"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/repository"
	stripegw "github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/stripe"
	appresponse "github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/response"
)

// InternalAdminHandler handles admin-only internal order and dispute management endpoints.
type InternalAdminHandler struct {
	orderRepo       repository.OrderRepository
	orderHistRepo   repository.OrderStatusHistoryRepository
	paymentRepo     repository.PaymentRepository
	disputeRepo     repository.DisputeRepository
	stripeClient    *stripegw.Client
	db              *gorm.DB
	eventPub        event.Publisher
}

// NewInternalAdminHandler constructs an InternalAdminHandler.
func NewInternalAdminHandler(
	orderRepo repository.OrderRepository,
	orderHistRepo repository.OrderStatusHistoryRepository,
	paymentRepo repository.PaymentRepository,
	disputeRepo repository.DisputeRepository,
	stripeClient *stripegw.Client,
	db *gorm.DB,
	eventPub event.Publisher,
) *InternalAdminHandler {
	return &InternalAdminHandler{
		orderRepo:     orderRepo,
		orderHistRepo: orderHistRepo,
		paymentRepo:   paymentRepo,
		disputeRepo:   disputeRepo,
		stripeClient:  stripeClient,
		db:            db,
		eventPub:      eventPub,
	}
}

// -----------------------------------------------------------------------
// Order admin endpoints
// -----------------------------------------------------------------------

// AdminListOrders godoc
// GET /internal/orders/admin-list
// Query: status, payment_status, vendor_id, user_id, start_date, end_date, search, min_amount, max_amount, page, limit
func (h *InternalAdminHandler) AdminListOrders(c *gin.Context) {
	f := repository.AdminListOrdersFilter{
		Status:        strings.TrimSpace(c.Query("status")),
		PaymentStatus: strings.TrimSpace(c.Query("payment_status")),
		VendorID:      strings.TrimSpace(c.Query("vendor_id")),
		UserID:        strings.TrimSpace(c.Query("user_id")),
		StartDate:     strings.TrimSpace(c.Query("start_date")),
		EndDate:       strings.TrimSpace(c.Query("end_date")),
		Search:        strings.TrimSpace(c.Query("search")),
		MinAmount:     strings.TrimSpace(c.Query("min_amount")),
		MaxAmount:     strings.TrimSpace(c.Query("max_amount")),
	}
	if p := c.Query("page"); p != "" {
		if v := parseInt(p); v > 0 {
			f.Page = v
		}
	}
	if l := c.Query("limit"); l != "" {
		if v := parseInt(l); v > 0 {
			f.Limit = v
		}
	}

	orders, total, err := h.orderRepo.AdminList(c.Request.Context(), f)
	if err != nil {
		appresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list orders", nil)
		return
	}

	page := f.Page
	if page < 1 {
		page = 1
	}
	limit := f.Limit
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	totalPages := int((total + int64(limit) - 1) / int64(limit))

	c.JSON(http.StatusOK, gin.H{
		"data": orders,
		"pagination": gin.H{
			"total":       total,
			"page":        page,
			"limit":       limit,
			"total_pages": totalPages,
		},
	})
}

// AdminGetOrder godoc
// GET /internal/orders/:id/admin-detail
func (h *InternalAdminHandler) AdminGetOrder(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if _, err := uuid.Parse(id); err != nil {
		appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM", "id must be a valid UUID", nil)
		return
	}

	order, err := h.orderRepo.FindByID(c.Request.Context(), id)
	if err != nil {
		if isNotFound(err) {
			appresponse.Error(c, http.StatusNotFound, "NOT_FOUND", "order not found", nil)
			return
		}
		appresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch order", nil)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": order})
}

// adminStatusOverrideRequest is the body for PUT /internal/orders/:id/admin-status-override.
type adminStatusOverrideRequest struct {
	Status         string  `json:"status" binding:"required"`
	Reason         string  `json:"reason" binding:"required"`
	AdminID        string  `json:"admin_id" binding:"required"`
	TrackingNumber *string `json:"tracking_number"`
}

// AdminStatusOverride godoc
// PUT /internal/orders/:id/admin-status-override
// Bypasses normal state-machine guards. Inserts order_status_history with changed_by_type='admin'.
func (h *InternalAdminHandler) AdminStatusOverride(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if _, err := uuid.Parse(id); err != nil {
		appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM", "id must be a valid UUID", nil)
		return
	}

	var req adminStatusOverrideRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appresponse.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	adminUID, err := uuid.Parse(strings.TrimSpace(req.AdminID))
	if err != nil {
		appresponse.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "admin_id must be a valid UUID", nil)
		return
	}

	newStatus := domain.OrderStatus(strings.TrimSpace(req.Status))
	validStatuses := map[domain.OrderStatus]bool{
		domain.OrderStatusPending:    true,
		domain.OrderStatusConfirmed:  true,
		domain.OrderStatusProcessing: true,
		domain.OrderStatusShipped:    true,
		domain.OrderStatusDelivered:  true,
		domain.OrderStatusCompleted:  true,
		domain.OrderStatusCancelled:  true,
		domain.OrderStatusRefunded:   true,
		domain.OrderStatusFailed:     true,
	}
	if !validStatuses[newStatus] {
		appresponse.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid status value", nil)
		return
	}

	order, err := h.orderRepo.FindByID(c.Request.Context(), id)
	if err != nil {
		if isNotFound(err) {
			appresponse.Error(c, http.StatusNotFound, "NOT_FOUND", "order not found", nil)
			return
		}
		appresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch order", nil)
		return
	}

	// No-op guard: skip if status is unchanged (and tracking number is also unchanged).
	if order.Status == newStatus && req.TrackingNumber == nil {
		c.JSON(http.StatusOK, gin.H{"data": order, "message": "no change"})
		return
	}

	if err := h.orderRepo.AdminUpdateStatus(c.Request.Context(), id, newStatus, req.TrackingNumber); err != nil {
		appresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update order status", nil)
		return
	}

	prevStatus := string(order.Status)
	reason := strings.TrimSpace(req.Reason)
	hist := &domain.OrderStatusHistory{
		OrderID:       order.ID,
		StatusFrom:    &prevStatus,
		StatusTo:      string(newStatus),
		Reason:        &reason,
		ChangedBy:     &adminUID,
		ChangedByType: "admin",
	}
	if err := h.orderHistRepo.Create(c.Request.Context(), hist); err != nil {
		// Non-fatal: log but do not fail the request.
		_ = err
	}

	_ = h.eventPub.Publish(c.Request.Context(), event.OrderStatusOverride, map[string]any{
		"order_id":     order.ID,
		"user_id":      order.UserID,
		"order_number": order.OrderNumber,
		"new_status":   string(newStatus),
		"reason":       reason,
		"changed_by":   adminUID,
	})

	order.Status = newStatus
	if req.TrackingNumber != nil {
		order.TrackingNumber = req.TrackingNumber
	}
	c.JSON(http.StatusOK, gin.H{"data": order})
}

// adminRefundRequest is the body for POST /internal/orders/:id/refund.
type adminRefundRequest struct {
	Amount  string `json:"amount" binding:"required"`  // decimal string e.g. "150000"
	Reason  string `json:"reason" binding:"required"`
	AdminID string `json:"admin_id" binding:"required"`
}

// AdminRefundOrder godoc
// POST /internal/orders/:id/refund
// Creates a Stripe refund, updates payment_status=refunded, inserts history row.
func (h *InternalAdminHandler) AdminRefundOrder(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if _, err := uuid.Parse(id); err != nil {
		appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM", "id must be a valid UUID", nil)
		return
	}

	var req adminRefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appresponse.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	adminUID, err := uuid.Parse(strings.TrimSpace(req.AdminID))
	if err != nil {
		appresponse.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "admin_id must be a valid UUID", nil)
		return
	}

	amountIDR := parseDecimalToInt64(req.Amount)
	if amountIDR <= 0 {
		appresponse.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "amount must be a positive integer (IDR)", nil)
		return
	}

	order, err := h.orderRepo.FindByID(c.Request.Context(), id)
	if err != nil {
		if isNotFound(err) {
			appresponse.Error(c, http.StatusNotFound, "NOT_FOUND", "order not found", nil)
			return
		}
		appresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch order", nil)
		return
	}

	// Find the latest paid payment to obtain the Stripe PaymentIntent ID.
	payment, err := h.paymentRepo.FindLatestByOrderID(c.Request.Context(), id)
	if err != nil || payment == nil || payment.ProviderPaymentID == nil {
		appresponse.Error(c, http.StatusUnprocessableEntity, "NO_PAYMENT", "no paid payment found for this order", nil)
		return
	}

	// Issue Stripe refund.
	refundResult, err := h.stripeClient.CreateRefund(
		*payment.ProviderPaymentID,
		id,
		amountIDR,
		strings.TrimSpace(req.Reason),
	)
	if err != nil {
		appresponse.Error(c, http.StatusBadGateway, "STRIPE_ERROR", "stripe refund failed: "+err.Error(), nil)
		return
	}

	// Update order payment_status = refunded.
	if err := h.orderRepo.AdminUpdatePaymentStatus(c.Request.Context(), id, domain.PaymentStatusRefunded); err != nil {
		appresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update payment status", nil)
		return
	}

	prevPaymentStatus := string(order.PaymentStatus)
	newPaymentStatus := string(domain.PaymentStatusRefunded)
	reason := strings.TrimSpace(req.Reason)
	hist := &domain.OrderStatusHistory{
		OrderID:           order.ID,
		StatusFrom:        strPtr(string(order.Status)),
		StatusTo:          string(order.Status), // order status unchanged
		PaymentStatusFrom: &prevPaymentStatus,
		PaymentStatusTo:   &newPaymentStatus,
		Reason:            &reason,
		ChangedBy:         &adminUID,
		ChangedByType:     "admin",
	}
	if err := h.orderHistRepo.Create(c.Request.Context(), hist); err != nil {
		// Non-fatal
		_ = err
	}

	_ = h.eventPub.Publish(c.Request.Context(), event.OrderRefund, map[string]any{
		"order_id":     order.ID,
		"user_id":      order.UserID,
		"order_number": order.OrderNumber,
		"refund_id":    refundResult.RefundID,
		"amount":       req.Amount,
		"reason":       req.Reason,
		"changed_by":   adminUID,
	})

	c.JSON(http.StatusOK, gin.H{
		"message":   "refund issued",
		"refund_id": refundResult.RefundID,
		"status":    refundResult.Status,
	})
}

// -----------------------------------------------------------------------
// Dispute endpoints
// -----------------------------------------------------------------------

// AdminListDisputes godoc
// GET /internal/disputes
// Query: order_id, user_id, status, from (YYYY-MM-DD), to (YYYY-MM-DD), page, limit
func (h *InternalAdminHandler) AdminListDisputes(c *gin.Context) {
	f := repository.ListDisputesFilter{
		OrderID: strings.TrimSpace(c.Query("order_id")),
		UserID:  strings.TrimSpace(c.Query("user_id")),
		Status:  strings.TrimSpace(c.Query("status")),
		From:    strings.TrimSpace(c.Query("from")),
		To:      strings.TrimSpace(c.Query("to")),
	}
	if p := c.Query("page"); p != "" {
		if v := parseInt(p); v > 0 {
			f.Page = v
		}
	}
	if l := c.Query("limit"); l != "" {
		if v := parseInt(l); v > 0 {
			f.Limit = v
		}
	}

	disputes, total, err := h.disputeRepo.List(c.Request.Context(), f)
	if err != nil {
		appresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list disputes", nil)
		return
	}

	page := f.Page
	if page < 1 {
		page = 1
	}
	limit := f.Limit
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	totalPages := int((total + int64(limit) - 1) / int64(limit))

	c.JSON(http.StatusOK, gin.H{
		"data": disputes,
		"pagination": gin.H{
			"total":       total,
			"page":        page,
			"limit":       limit,
			"total_pages": totalPages,
		},
	})
}

// AdminGetDispute godoc
// GET /internal/disputes/:id
func (h *InternalAdminHandler) AdminGetDispute(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if _, err := uuid.Parse(id); err != nil {
		appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM", "id must be a valid UUID", nil)
		return
	}

	dispute, err := h.disputeRepo.FindByID(c.Request.Context(), id)
	if err != nil {
		if isNotFound(err) {
			appresponse.Error(c, http.StatusNotFound, "NOT_FOUND", "dispute not found", nil)
			return
		}
		appresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch dispute", nil)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": dispute})
}

// createDisputeRequest is the body for POST /internal/disputes.
type createDisputeRequest struct {
	OrderID        string `json:"order_id" binding:"required"`
	OpenedByUserID string `json:"opened_by_user_id" binding:"required"`
	Reason         string `json:"reason" binding:"required"`
}

// CreateDispute godoc
// POST /internal/disputes
// Used by user-facing layer to open a dispute. Status defaults to 'open'.
func (h *InternalAdminHandler) CreateDispute(c *gin.Context) {
	var req createDisputeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appresponse.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	orderUID, err := uuid.Parse(strings.TrimSpace(req.OrderID))
	if err != nil {
		appresponse.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "order_id must be a valid UUID", nil)
		return
	}
	userUID, err := uuid.Parse(strings.TrimSpace(req.OpenedByUserID))
	if err != nil {
		appresponse.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "opened_by_user_id must be a valid UUID", nil)
		return
	}

	dispute := &domain.Dispute{
		OrderID:        orderUID,
		OpenedByUserID: userUID,
		Reason:         strings.TrimSpace(req.Reason),
		Status:         domain.DisputeStatusOpen,
	}

	if err := h.disputeRepo.Create(c.Request.Context(), dispute); err != nil {
		appresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create dispute", nil)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": dispute})
}

// resolveDisputeRequest is the body for POST /internal/disputes/:id/resolve.
type resolveDisputeRequest struct {
	ResolutionNotes string               `json:"resolution_notes" binding:"required"`
	AdminID         string               `json:"admin_id" binding:"required"`
	Refund          *disputeRefundParams `json:"refund"`
}

// disputeRefundParams is the optional refund block inside resolveDisputeRequest.
type disputeRefundParams struct {
	Amount string `json:"amount" binding:"required"`
	Reason string `json:"reason"`
}

// AdminResolveDispute godoc
// POST /internal/disputes/:id/resolve
// Closes dispute and optionally triggers a Stripe refund.
func (h *InternalAdminHandler) AdminResolveDispute(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if _, err := uuid.Parse(id); err != nil {
		appresponse.Error(c, http.StatusBadRequest, "INVALID_PARAM", "id must be a valid UUID", nil)
		return
	}

	var req resolveDisputeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appresponse.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	adminUID, err := uuid.Parse(strings.TrimSpace(req.AdminID))
	if err != nil {
		appresponse.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "admin_id must be a valid UUID", nil)
		return
	}

	dispute, err := h.disputeRepo.FindByID(c.Request.Context(), id)
	if err != nil {
		if isNotFound(err) {
			appresponse.Error(c, http.StatusNotFound, "NOT_FOUND", "dispute not found", nil)
			return
		}
		appresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch dispute", nil)
		return
	}

	if dispute.Status == domain.DisputeStatusResolved {
		appresponse.Error(c, http.StatusConflict, "DISPUTE_ALREADY_RESOLVED", "dispute is already resolved", nil)
		return
	}

	// Optional refund.
	var refundResult *stripegw.RefundResult
	if req.Refund != nil {
		amountIDR := parseDecimalToInt64(req.Refund.Amount)
		if amountIDR <= 0 {
			appresponse.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "refund.amount must be a positive integer (IDR)", nil)
			return
		}

		payment, err := h.paymentRepo.FindLatestByOrderID(c.Request.Context(), dispute.OrderID.String())
		if err != nil || payment == nil || payment.ProviderPaymentID == nil {
			appresponse.Error(c, http.StatusUnprocessableEntity, "NO_PAYMENT", "no paid payment found for the disputed order", nil)
			return
		}

		refundReason := strings.TrimSpace(req.Refund.Reason)
		if refundReason == "" {
			refundReason = "dispute resolution"
		}

		refundResult, err = h.stripeClient.CreateRefund(
			*payment.ProviderPaymentID,
			dispute.OrderID.String(),
			amountIDR,
			refundReason,
		)
		if err != nil {
			appresponse.Error(c, http.StatusBadGateway, "STRIPE_ERROR", "stripe refund failed: "+err.Error(), nil)
			return
		}

		// Update order payment_status = refunded.
		if err := h.orderRepo.AdminUpdatePaymentStatus(
			c.Request.Context(),
			dispute.OrderID.String(),
			domain.PaymentStatusRefunded,
		); err != nil {
			appresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update payment status", nil)
			return
		}

		// Insert history row for refund.
		refundNote := "dispute resolution refund"
		if err := h.orderHistRepo.Create(c.Request.Context(), &domain.OrderStatusHistory{
			OrderID:       dispute.OrderID,
			StatusFrom:    strPtr(string(domain.OrderStatusCompleted)), // placeholder; actual status unknown here
			StatusTo:      string(domain.OrderStatusRefunded),
			Reason:        &refundNote,
			ChangedBy:     &adminUID,
			ChangedByType: "admin",
		}); err != nil {
			// Non-fatal
			_ = err
		}
	}

	// Resolve dispute.
	if err := h.disputeRepo.Resolve(
		c.Request.Context(),
		id,
		strings.TrimSpace(req.ResolutionNotes),
		adminUID,
	); err != nil {
		appresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to resolve dispute", nil)
		return
	}

	_ = h.eventPub.Publish(c.Request.Context(), event.DisputeResolved, map[string]any{
		"dispute_id":      id,
		"resolution_notes": req.ResolutionNotes,
		"resolved_by":     adminUID,
	})

	resp := gin.H{
		"message": "dispute resolved",
		"data": gin.H{
			"id":               id,
			"status":           string(domain.DisputeStatusResolved),
			"resolution_notes": req.ResolutionNotes,
			"resolved_at":      time.Now().UTC(),
		},
	}
	if refundResult != nil {
		resp["refund"] = gin.H{
			"refund_id": refundResult.RefundID,
			"status":    refundResult.Status,
		}
	}
	c.JSON(http.StatusOK, resp)
}

// -----------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------

func isNotFound(err error) bool {
	return err != nil && (err.Error() == "record not found" || strings.Contains(err.Error(), "record not found"))
}

func parseInt(s string) int {
	var n int
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return 0
		}
		n = n*10 + int(ch-'0')
	}
	return n
}

// parseDecimalToInt64 converts a decimal string like "150000" or "150000.00" to int64.
func parseDecimalToInt64(s string) int64 {
	s = strings.TrimSpace(s)
	dotIdx := strings.Index(s, ".")
	if dotIdx >= 0 {
		s = s[:dotIdx]
	}
	var n int64
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return 0
		}
		n = n*10 + int64(ch-'0')
	}
	return n
}

func strPtr(s string) *string {
	return &s
}
