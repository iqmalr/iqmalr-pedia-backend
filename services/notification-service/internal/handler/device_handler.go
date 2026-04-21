package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/service"
	"go.uber.org/zap"
)

// DeviceHandler handles device token registration endpoints.
type DeviceHandler struct {
	svc    service.DeviceService
	logger *zap.Logger
}

// NewDeviceHandler constructs a DeviceHandler.
func NewDeviceHandler(svc service.DeviceService, logger *zap.Logger) *DeviceHandler {
	return &DeviceHandler{svc: svc, logger: logger}
}

// RegisterDevice handles POST /devices/register.
func (h *DeviceHandler) RegisterDevice(c *gin.Context) {
	userID, ok := mustUserID(c)
	if !ok {
		return
	}

	var req dto.RegisterDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.RegisterDevice(c.Request.Context(), userID, &req)
	if err != nil {
		h.logger.Error("register device", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to register device")
		return
	}

	SuccessResponse(c, http.StatusCreated, "device registered", resp)
}

// UnregisterDevice handles DELETE /devices/:deviceId.
func (h *DeviceHandler) UnregisterDevice(c *gin.Context) {
	userID, ok := mustUserID(c)
	if !ok {
		return
	}

	deviceID := c.Param("deviceId")
	if deviceID == "" {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_PARAM", "deviceId is required")
		return
	}

	resp, err := h.svc.UnregisterDevice(c.Request.Context(), userID, deviceID)
	if err != nil {
		h.logger.Error("unregister device", zap.Error(err))
		ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "device not found for user")
		return
	}

	SuccessResponse(c, http.StatusOK, "device unregistered", resp)
}
