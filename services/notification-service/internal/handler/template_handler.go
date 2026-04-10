package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/service"
	"go.uber.org/zap"
)

// TemplateHandler handles notification template endpoints.
type TemplateHandler struct {
	svc    service.TemplateService
	logger *zap.Logger
}

// NewTemplateHandler constructs a TemplateHandler.
func NewTemplateHandler(svc service.TemplateService, logger *zap.Logger) *TemplateHandler {
	return &TemplateHandler{svc: svc, logger: logger}
}

// List handles GET /templates.
func (h *TemplateHandler) List(c *gin.Context) {
	var req dto.ListTemplatesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.List(c.Request.Context(), req)
	if err != nil {
		h.logger.Error("list templates", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list templates")
		return
	}

	SuccessResponse(c, http.StatusOK, "templates retrieved", resp)
}

// CreateOrUpdate handles POST /templates.
func (h *TemplateHandler) CreateOrUpdate(c *gin.Context) {
	var req dto.UpsertTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.CreateOrUpdate(c.Request.Context(), &req)
	if err != nil {
		h.logger.Error("upsert template", zap.Error(err))
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to save template")
		return
	}

	SuccessResponse(c, http.StatusCreated, "template saved", resp)
}
