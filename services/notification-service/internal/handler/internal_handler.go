package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/service"
	"go.uber.org/zap"
)

// InternalHandler handles internal (service-to-service) notification endpoints.
type InternalHandler struct {
	svc    service.NotificationService
	logger *zap.Logger
}

// NewInternalHandler constructs an InternalHandler.
func NewInternalHandler(svc service.NotificationService, logger *zap.Logger) *InternalHandler {
	return &InternalHandler{svc: svc, logger: logger}
}

// Send handles POST /internal/notifications/send.
func (h *InternalHandler) Send(c *gin.Context) {
	var req dto.SendNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.Send(c.Request.Context(), &req)
	if err != nil {
		h.logger.Error("internal send notification", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to send notification")
		return
	}

	SuccessResponse(c, http.StatusCreated, "notification sent", resp)
}
