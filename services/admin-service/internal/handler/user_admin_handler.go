package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia/admin-service/pkg/middleware"
)

// UserAdminHandler handles admin user management endpoints.
type UserAdminHandler struct {
	userAdminSvc service.UserAdminService
}

// NewUserAdminHandler creates a UserAdminHandler.
func NewUserAdminHandler(svc service.UserAdminService) *UserAdminHandler {
	return &UserAdminHandler{userAdminSvc: svc}
}

// ListUsers godoc
// GET /api/v1/admin/users
// Query: page, limit, search, role, status, sort, order
func (h *UserAdminHandler) ListUsers(c *gin.Context) {
	var req dto.ListUsersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	// Apply sensible defaults.
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Limit <= 0 {
		req.Limit = 20
	}
	if req.Limit > 100 {
		req.Limit = 100
	}

	result, err := h.userAdminSvc.ListUsers(c.Request.Context(), req)
	if err != nil {
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to fetch user list", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "users retrieved", result)
}

// GetUser godoc
// GET /api/v1/admin/users/:id
func (h *UserAdminHandler) GetUser(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "id must be a valid UUID", nil)
		return
	}

	full, err := h.userAdminSvc.GetUser(c.Request.Context(), id)
	if err != nil {
		if isNotFound(err) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "user not found", nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to fetch user", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "user retrieved", full)
}

// BanUser godoc
// POST /api/v1/admin/users/:id/ban
// Body: { "reason": "..." }
func (h *UserAdminHandler) BanUser(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "id must be a valid UUID", nil)
		return
	}

	var req dto.BanUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	adminID := adminIDFromCtx(c)

	if err := h.userAdminSvc.BanUser(c.Request.Context(), adminID, id, req.Reason); err != nil {
		if isNotFound(err) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "user not found", nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to ban user", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "user banned", nil)
}

// UnbanUser godoc
// POST /api/v1/admin/users/:id/unban
func (h *UserAdminHandler) UnbanUser(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "id must be a valid UUID", nil)
		return
	}

	adminID := adminIDFromCtx(c)

	if err := h.userAdminSvc.UnbanUser(c.Request.Context(), adminID, id); err != nil {
		if isNotFound(err) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "user not found", nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to unban user", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "user unbanned", nil)
}

// UpdateUser godoc
// PUT /api/v1/admin/users/:id
// Body: { "name"?, "phone"?, "role"? }
func (h *UserAdminHandler) UpdateUser(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "id must be a valid UUID", nil)
		return
	}

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	// At least one field must be present.
	if req.Name == nil && req.Phone == nil && req.Role == nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR",
			"at least one of name, phone, or role must be provided", nil)
		return
	}

	// Validate role enum if provided.
	if req.Role != nil {
		switch *req.Role {
		case "buyer", "seller", "admin":
			// valid
		default:
			ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR",
				"role must be one of: buyer, seller, admin", nil)
			return
		}
	}

	adminID := adminIDFromCtx(c)

	if err := h.userAdminSvc.UpdateUser(c.Request.Context(), adminID, id, req); err != nil {
		if isNotFound(err) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "user not found", nil)
			return
		}
		ErrorResponse(c, http.StatusBadGateway, "UPSTREAM_ERROR", "failed to update user", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "user updated", nil)
}

// -----------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------

// adminIDFromCtx extracts the admin UUID set by RequireAdmin middleware.
// Falls back to uuid.Nil if the key is absent (should never happen in production).
func adminIDFromCtx(c *gin.Context) uuid.UUID {
	raw, exists := c.Get(middleware.CtxAdminID)
	if !exists {
		return uuid.Nil
	}
	id, ok := raw.(uuid.UUID)
	if !ok {
		return uuid.Nil
	}
	return id
}

// isNotFound returns true when an upstream error message contains the "status 404" sentinel
// that doGet/doMutate embed in the error string.
func isNotFound(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "status 404")
}
