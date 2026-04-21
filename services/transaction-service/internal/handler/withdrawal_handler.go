package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/service"
	appmw "github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/middleware"
	appresp "github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/response"
)

// WithdrawalHandler exposes withdrawal HTTP handlers.
type WithdrawalHandler struct {
	svc service.WithdrawalService
}

// NewWithdrawalHandler constructs a WithdrawalHandler.
func NewWithdrawalHandler(svc service.WithdrawalService) *WithdrawalHandler {
	return &WithdrawalHandler{svc: svc}
}

func writeWithdrawalError(c *gin.Context, err error) {
	var be *service.BusinessError
	if errors.As(err, &be) {
		status := http.StatusBadRequest
		switch be.Code {
		case "UNAUTHORIZED":
			status = http.StatusUnauthorized
		case "NOT_FOUND":
			status = http.StatusNotFound
		case "WITHDRAWAL_INSUFFICIENT_BALANCE", "WITHDRAWAL_MIN_AMOUNT", "WITHDRAWAL_INVALID_STATE":
			status = http.StatusBadRequest
		}
		appresp.Error(c, status, be.Code, be.Msg, nil)
		return
	}
	appresp.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error", nil)
}

func isAdminRoleFin(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "admin", "super_admin", "superadmin":
		return true
	default:
		return false
	}
}

// CreateWithdrawal handles POST /api/v1/vendors/:id/withdrawals.
// TODO: Verify JWT user owns vendorID once Vendor Service integration exists.
func (h *WithdrawalHandler) CreateWithdrawal(c *gin.Context) {
	if _, ok := appmw.UserIDFromContext(c); !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	vendorID := strings.TrimSpace(c.Param("id"))
	if _, err := uuid.Parse(vendorID); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", "invalid vendor id", nil)
		return
	}
	var req dto.CreateWithdrawalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", err.Error(), nil)
		return
	}
	data, err := h.svc.CreateWithdrawal(c.Request.Context(), vendorID, req)
	if err != nil {
		writeWithdrawalError(c, err)
		return
	}
	appresp.Created(c, "Withdrawal request created successfully", data)
}

// ListWithdrawals handles GET /api/v1/vendors/:id/withdrawals.
// TODO: Verify JWT user owns vendorID once Vendor Service integration exists.
func (h *WithdrawalHandler) ListWithdrawals(c *gin.Context) {
	if _, ok := appmw.UserIDFromContext(c); !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	vendorID := strings.TrimSpace(c.Param("id"))
	if _, err := uuid.Parse(vendorID); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", "invalid vendor id", nil)
		return
	}
	var q dto.ListWithdrawalsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", err.Error(), nil)
		return
	}
	data, err := h.svc.ListWithdrawals(c.Request.Context(), vendorID, q)
	if err != nil {
		writeWithdrawalError(c, err)
		return
	}
	appresp.OK(c, "Withdrawals retrieved successfully", data)
}

// ProcessWithdrawal handles PUT /api/v1/withdrawals/:id/process (admin).
// TODO: Replace role string check with dedicated admin middleware when available.
func (h *WithdrawalHandler) ProcessWithdrawal(c *gin.Context) {
	uid, ok := appmw.UserIDFromContext(c)
	if !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	if !isAdminRoleFin(appmw.RoleFromContext(c)) {
		appresp.Error(c, http.StatusForbidden, "FORBIDDEN", "admin access required", nil)
		return
	}
	var req dto.ProcessWithdrawalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", err.Error(), nil)
		return
	}
	if err := h.svc.ProcessWithdrawal(c.Request.Context(), uid.String(), c.Param("id"), req); err != nil {
		writeWithdrawalError(c, err)
		return
	}
	appresp.OK(c, "Withdrawal processed", nil)
}
