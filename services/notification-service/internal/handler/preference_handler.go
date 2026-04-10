package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/service"
	"go.uber.org/zap"
)

// PreferenceHandler handles notification preference endpoints.
type PreferenceHandler struct {
	svc    service.PreferenceService
	logger *zap.Logger
}

// NewPreferenceHandler constructs a PreferenceHandler.
func NewPreferenceHandler(svc service.PreferenceService, logger *zap.Logger) *PreferenceHandler {
	return &PreferenceHandler{svc: svc, logger: logger}
}

// GetPreferences handles GET /notifications/preferences.
func (h *PreferenceHandler) GetPreferences(c *gin.Context) {
	userID, ok := mustUserID(c)
	if !ok {
		return
	}

	resp, err := h.svc.GetPreferences(c.Request.Context(), userID)
	if err != nil {
		h.logger.Error("get preferences", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve preferences")
		return
	}

	SuccessResponse(c, http.StatusOK, "preferences retrieved", resp)
}

// UpdatePreferences handles PUT /notifications/preferences.
func (h *PreferenceHandler) UpdatePreferences(c *gin.Context) {
	userID, ok := mustUserID(c)
	if !ok {
		return
	}

	var req dto.UpdatePreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.UpdatePreferences(c.Request.Context(), userID, &req)
	if err != nil {
		h.logger.Error("update preferences", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update preferences")
		return
	}

	SuccessResponse(c, http.StatusOK, "preferences updated", resp)
}
