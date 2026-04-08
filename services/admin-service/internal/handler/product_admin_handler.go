package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/service"
)

// ProductAdminHandler handles admin product moderation endpoints.
type ProductAdminHandler struct {
	productAdminSvc service.ProductAdminService
}

// NewProductAdminHandler creates a ProductAdminHandler.
func NewProductAdminHandler(svc service.ProductAdminService) *ProductAdminHandler {
	return &ProductAdminHandler{productAdminSvc: svc}
}

// ListProducts godoc
// GET /api/v1/admin/products
// Query: page, limit, search, status, vendor_id, category_id, sort, order
func (h *ProductAdminHandler) ListProducts(c *gin.Context) {
	var req dto.ListProductsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}
	applyProductListDefaults(&req)

	adminID := adminIDFromCtx(c)

	result, err := h.productAdminSvc.ListProducts(c.Request.Context(), adminID, req)
	if err != nil {
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to fetch product list", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "products retrieved", result)
}

// ListModerationQueue godoc
// GET /api/v1/admin/products/moderation-queue
// Query: page, limit, status, vendor_id, category_id, from, to
func (h *ProductAdminHandler) ListModerationQueue(c *gin.Context) {
	var req dto.ListModerationQueueRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Limit <= 0 {
		req.Limit = 20
	}
	if req.Limit > 100 {
		req.Limit = 100
	}

	adminID := adminIDFromCtx(c)

	result, err := h.productAdminSvc.ListModerationQueue(c.Request.Context(), adminID, req)
	if err != nil {
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to fetch moderation queue", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "moderation queue retrieved", result)
}

// GetProduct godoc
// GET /api/v1/admin/products/:id
func (h *ProductAdminHandler) GetProduct(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "id must be a valid UUID", nil)
		return
	}

	adminID := adminIDFromCtx(c)

	full, err := h.productAdminSvc.GetProduct(c.Request.Context(), adminID, id)
	if err != nil {
		if isNotFound(err) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "product not found", nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to fetch product", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "product retrieved", full)
}

// ApproveProduct godoc
// POST /api/v1/admin/products/:id/approve
// Body: { "notes": "..." }  (optional)
func (h *ProductAdminHandler) ApproveProduct(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "id must be a valid UUID", nil)
		return
	}

	var req dto.ModerateProductRequest
	_ = c.ShouldBindJSON(&req) // notes optional

	adminID := adminIDFromCtx(c)

	if err := h.productAdminSvc.Approve(c.Request.Context(), adminID, id, req.Notes); err != nil {
		if errors.Is(err, service.ErrProductStateConflict) {
			ErrorResponse(c, http.StatusConflict, "PRODUCT_STATE_CONFLICT",
				"product is not in a state that allows approval", nil)
			return
		}
		if isNotFound(err) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "product not found", nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to approve product", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "product approved", nil)
}

// RejectProduct godoc
// POST /api/v1/admin/products/:id/reject
// Body: { "notes": "..." }  (required)
func (h *ProductAdminHandler) RejectProduct(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "id must be a valid UUID", nil)
		return
	}

	var req dto.ModerateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}
	if req.Notes == "" {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "notes is required for reject", nil)
		return
	}

	adminID := adminIDFromCtx(c)

	if err := h.productAdminSvc.Reject(c.Request.Context(), adminID, id, req.Notes); err != nil {
		if errors.Is(err, service.ErrProductStateConflict) {
			ErrorResponse(c, http.StatusConflict, "PRODUCT_STATE_CONFLICT",
				"product is not in a state that allows rejection", nil)
			return
		}
		if isNotFound(err) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "product not found", nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to reject product", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "product rejected", nil)
}

// RequestChangesProduct godoc
// POST /api/v1/admin/products/:id/request-changes
// Body: { "notes": "..." }  (required)
func (h *ProductAdminHandler) RequestChangesProduct(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "id must be a valid UUID", nil)
		return
	}

	var req dto.ModerateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}
	if req.Notes == "" {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "notes is required for request-changes", nil)
		return
	}

	adminID := adminIDFromCtx(c)

	if err := h.productAdminSvc.RequestChanges(c.Request.Context(), adminID, id, req.Notes); err != nil {
		if errors.Is(err, service.ErrProductStateConflict) {
			ErrorResponse(c, http.StatusConflict, "PRODUCT_STATE_CONFLICT",
				"product is not in a state that allows change requests", nil)
			return
		}
		if isNotFound(err) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "product not found", nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to request changes", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "changes requested", nil)
}

// TakedownProduct godoc
// POST /api/v1/admin/products/:id/takedown
// Body: { "notes": "..." }  (required)
func (h *ProductAdminHandler) TakedownProduct(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "id must be a valid UUID", nil)
		return
	}

	var req dto.ModerateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}
	if req.Notes == "" {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "notes is required for takedown", nil)
		return
	}

	adminID := adminIDFromCtx(c)

	if err := h.productAdminSvc.Takedown(c.Request.Context(), adminID, id, req.Notes); err != nil {
		if errors.Is(err, service.ErrProductStateConflict) {
			ErrorResponse(c, http.StatusConflict, "PRODUCT_STATE_CONFLICT",
				"product is not in a state that allows takedown", nil)
			return
		}
		if isNotFound(err) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "product not found", nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to take down product", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "product taken down", nil)
}

// FeatureProduct godoc
// POST /api/v1/admin/products/:id/feature
// Body: { "featured": true|false }
func (h *ProductAdminHandler) FeatureProduct(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "id must be a valid UUID", nil)
		return
	}

	var req dto.FeatureProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	adminID := adminIDFromCtx(c)

	if err := h.productAdminSvc.Feature(c.Request.Context(), adminID, id, req.Featured); err != nil {
		if isNotFound(err) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "product not found", nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to update featured status", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "product feature status updated", nil)
}

// -----------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------

// applyProductListDefaults sets sensible defaults and caps for pagination.
func applyProductListDefaults(req *dto.ListProductsRequest) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Limit <= 0 {
		req.Limit = 20
	}
	if req.Limit > 100 {
		req.Limit = 100
	}
}
