package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/repository"
)

// AdminRoleHandler handles role listing endpoints.
type AdminRoleHandler struct {
	roleRepo repository.AdminRoleRepository
}

// NewAdminRoleHandler constructs an AdminRoleHandler.
func NewAdminRoleHandler(roleRepo repository.AdminRoleRepository) *AdminRoleHandler {
	return &AdminRoleHandler{roleRepo: roleRepo}
}

// ListRoles godoc
// GET /api/v1/admin/roles
func (h *AdminRoleHandler) ListRoles(c *gin.Context) {
	roles, err := h.roleRepo.ListAll(c.Request.Context())
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list roles", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "roles retrieved", roles)
}
