package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/repository"
	"gorm.io/gorm"
)

func RequirePermission(db *gorm.DB, permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		adminIDVal, exists := c.Get("admin_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "admin not authenticated"})
			c.Abort()
			return
		}

		adminID, ok := adminIDVal.(uuid.UUID)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid admin_id type"})
			c.Abort()
			return
		}

		adminRepo := repository.NewAdminUserRepository(db)
		admin, err := adminRepo.FindByID(c.Request.Context(), adminID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "admin not found"})
			c.Abort()
			return
		}

		if !admin.IsActive {
			c.JSON(http.StatusForbidden, gin.H{"error": "admin account is inactive"})
			c.Abort()
			return
		}

		if admin.Role == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "admin role not loaded"})
			c.Abort()
			return
		}

		if !hasPermission(admin.Role.Permissions, permission) {
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			c.Abort()
			return
		}

		c.Next()
	}
}

func hasPermission(permissions []string, required string) bool {
	for _, p := range permissions {
		// Full wildcard
		if p == "*" {
			return true
		}
		// Wildcard pattern (e.g., "users.*" matches "users.view", "users.edit", etc.)
		if strings.HasSuffix(p, ".*") {
			prefix := strings.TrimSuffix(p, ".*")
			if strings.HasPrefix(required, prefix+".") {
				return true
			}
		}
		// Exact match
		if p == required {
			return true
		}
	}
	return false
}
