package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/service"
)

// AdminUserHandler handles admin user management endpoints.
type AdminUserHandler struct {
	adminUserSvc service.AdminUserService
}

// NewAdminUserHandler constructs an AdminUserHandler.
func NewAdminUserHandler(svc service.AdminUserService) *AdminUserHandler {
	return &AdminUserHandler{adminUserSvc: svc}
}

// ListAdminUsers godoc
// GET /api/v1/admin/admin-users
func (h *AdminUserHandler) ListAdminUsers(c *gin.Context) {
	var req dto.ListAdminUsersRequest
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

	result, err := h.adminUserSvc.List(c.Request.Context(), req)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list admin users", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "admin users retrieved", result)
}

// GetAdminUser godoc
// GET /api/v1/admin/admin-users/:id
func (h *AdminUserHandler) GetAdminUser(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return
	}

	result, err := h.adminUserSvc.Get(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrAdminUserNotFound) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "admin user not found", nil)
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to get admin user", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "admin user retrieved", result)
}

// CreateAdminUser godoc
// POST /api/v1/admin/admin-users
func (h *AdminUserHandler) CreateAdminUser(c *gin.Context) {
	var req dto.CreateAdminUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	adminID := adminIDFromCtx(c)

	result, err := h.adminUserSvc.Create(c.Request.Context(), adminID, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrPasswordTooShort),
			errors.Is(err, service.ErrPasswordNoLetter),
			errors.Is(err, service.ErrPasswordNoDigit),
			errors.Is(err, service.ErrPasswordNoSymbol),
			errors.Is(err, service.ErrWeakPassword):
			ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		case errors.Is(err, service.ErrRoleNotFound):
			ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "role not found", nil)
		default:
			ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create admin user", nil)
		}
		return
	}

	SuccessResponse(c, http.StatusCreated, "admin user created", result)
}

// UpdateAdminUser godoc
// PUT /api/v1/admin/admin-users/:id
func (h *AdminUserHandler) UpdateAdminUser(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return
	}

	var req dto.UpdateAdminUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		return
	}

	if req.Name == nil && req.RoleID == nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR",
			"at least one of name or role_id must be provided", nil)
		return
	}

	adminID := adminIDFromCtx(c)

	result, err := h.adminUserSvc.Update(c.Request.Context(), adminID, id, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrAdminUserNotFound):
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "admin user not found", nil)
		case errors.Is(err, service.ErrRoleNotFound):
			ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "role not found", nil)
		default:
			ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update admin user", nil)
		}
		return
	}

	SuccessResponse(c, http.StatusOK, "admin user updated", result)
}

// ResetPassword godoc
// POST /api/v1/admin/admin-users/:id/reset-password
func (h *AdminUserHandler) ResetPassword(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return
	}

	adminID := adminIDFromCtx(c)

	if err := h.adminUserSvc.ResetPassword(c.Request.Context(), adminID, id); err != nil {
		if errors.Is(err, service.ErrAdminUserNotFound) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "admin user not found", nil)
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to reset password", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "password reset initiated; temporary password will be delivered via notification-service", dto.ResetPasswordResponse{
		Message: "password reset initiated; temporary password will be delivered via notification-service",
	})
}

// DeactivateAdminUser godoc
// POST /api/v1/admin/admin-users/:id/deactivate
func (h *AdminUserHandler) DeactivateAdminUser(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return
	}

	adminID := adminIDFromCtx(c)

	if err := h.adminUserSvc.Deactivate(c.Request.Context(), adminID, id); err != nil {
		if errors.Is(err, service.ErrAdminUserNotFound) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "admin user not found", nil)
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to deactivate admin user", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "admin user deactivated", nil)
}

// GetAuditLog godoc
// GET /api/v1/admin/admin-users/:id/audit-log
func (h *AdminUserHandler) GetAuditLog(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		return
	}

	var req dto.ListAuditLogRequest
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

	result, err := h.adminUserSvc.ListAuditLog(c.Request.Context(), id, req)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve audit log", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "audit log retrieved", result)
}

// -----------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------

// parseUUIDParam extracts a UUID path parameter by name. On failure it writes
// the 400 response and returns a non-nil error so the handler can return early.
func parseUUIDParam(c *gin.Context, param string) (uuid.UUID, error) {
	raw := c.Param(param)
	id, err := uuid.Parse(raw)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", param+" must be a valid UUID", nil)
		return uuid.Nil, err
	}
	return id, nil
}
