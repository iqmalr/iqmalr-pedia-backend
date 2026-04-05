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

// TransactionHandler exposes vendor transaction HTTP handlers.
type TransactionHandler struct {
	svc service.TransactionService
}

// NewTransactionHandler constructs a TransactionHandler.
func NewTransactionHandler(svc service.TransactionService) *TransactionHandler {
	return &TransactionHandler{svc: svc}
}

func writeTransactionError(c *gin.Context, err error) {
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
	appresp.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error", nil)
}

// GetVendorTransactions handles GET /api/v1/vendors/:id/transactions.
// TODO: Verify JWT user owns vendorID (vendor–user mapping) once Vendor Service integration exists.
func (h *TransactionHandler) GetVendorTransactions(c *gin.Context) {
	if _, ok := appmw.UserIDFromContext(c); !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	vendorID := strings.TrimSpace(c.Param("id"))
	if _, err := uuid.Parse(vendorID); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", "invalid vendor id", nil)
		return
	}
	var q dto.ListTransactionsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", err.Error(), nil)
		return
	}
	data, err := h.svc.GetTransactions(c.Request.Context(), vendorID, q)
	if err != nil {
		writeTransactionError(c, err)
		return
	}
	appresp.OK(c, "Transactions retrieved successfully", data)
}

// GetTransactionSummary handles GET /api/v1/vendors/:id/transactions/summary.
// TODO: Verify JWT user owns vendorID once Vendor Service integration exists.
func (h *TransactionHandler) GetTransactionSummary(c *gin.Context) {
	if _, ok := appmw.UserIDFromContext(c); !ok {
		appresp.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required", nil)
		return
	}
	vendorID := strings.TrimSpace(c.Param("id"))
	if _, err := uuid.Parse(vendorID); err != nil {
		appresp.Error(c, http.StatusBadRequest, "INVALID_BODY", "invalid vendor id", nil)
		return
	}
	data, err := h.svc.GetSummary(c.Request.Context(), vendorID)
	if err != nil {
		writeTransactionError(c, err)
		return
	}
	appresp.OK(c, "Transaction summary retrieved successfully", data)
}
