package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/service"
)

type BannerHandler struct {
	svc service.BannerService
}

func NewBannerHandler(svc service.BannerService) *BannerHandler {
	return &BannerHandler{svc: svc}
}

// CreateBanner handles POST /api/v1/banners (admin only).
func (h *BannerHandler) CreateBanner(c *gin.Context) {
	var req dto.CreateBannerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	userID := c.MustGet("user_id").(uuid.UUID)

	resp, err := h.svc.Create(c.Request.Context(), &req, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	SuccessResponse(c, http.StatusCreated, "Banner created successfully", resp)
}

// ListBanners handles GET /api/v1/banners (admin only).
func (h *BannerHandler) ListBanners(c *gin.Context) {
	var q dto.ListBannersQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.List(c.Request.Context(), &q)
	if err != nil {
		h.handleError(c, err)
		return
	}

	SuccessResponse(c, http.StatusOK, "Banners retrieved successfully", resp)
}

// GetBanner handles GET /api/v1/banners/:bannerId (admin only).
func (h *BannerHandler) GetBanner(c *gin.Context) {
	id, err := uuid.Parse(c.Param("bannerId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid banner ID")
		return
	}

	resp, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	SuccessResponse(c, http.StatusOK, "Banner retrieved successfully", resp)
}

// UpdateBanner handles PUT /api/v1/banners/:bannerId (admin only).
func (h *BannerHandler) UpdateBanner(c *gin.Context) {
	id, err := uuid.Parse(c.Param("bannerId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid banner ID")
		return
	}

	var req dto.UpdateBannerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	resp, err := h.svc.Update(c.Request.Context(), id, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	SuccessResponse(c, http.StatusOK, "Banner updated successfully", resp)
}

// DeleteBanner handles DELETE /api/v1/banners/:bannerId (admin only).
func (h *BannerHandler) DeleteBanner(c *gin.Context) {
	id, err := uuid.Parse(c.Param("bannerId"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid banner ID")
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		h.handleError(c, err)
		return
	}

	SuccessResponse(c, http.StatusOK, "Banner deleted successfully", nil)
}

// GetActiveBanners handles GET /api/v1/banners/active?position=hero (any authenticated).
func (h *BannerHandler) GetActiveBanners(c *gin.Context) {
	position := c.Query("position")

	resp, err := h.svc.GetActiveByPosition(c.Request.Context(), position)
	if err != nil {
		h.handleError(c, err)
		return
	}

	SuccessResponse(c, http.StatusOK, "Active banners retrieved successfully", resp)
}

// handleError translates service errors to HTTP responses.
func (h *BannerHandler) handleError(c *gin.Context, err error) {
	var promoErr *service.PromoError
	if errors.As(err, &promoErr) {
		ErrorResponse(c, http.StatusBadRequest, promoErr.Code, promoErr.Message)
		return
	}
	ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
}
