package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	adminjwt "github.com/iqmalr/iqmalr-pedia/admin-service/pkg/jwt"
)

// Context keys for values set by RequireAdmin.
const (
	CtxAdminID          = "admin_id"
	CtxAdminEmail       = "admin_email"
	CtxAdminRole        = "admin_role"
	CtxAdminPermissions = "admin_permissions"
)

// RequireAdmin validates the Bearer JWT, reloads the admin_user row to verify
// IsActive, and sets the following gin context values:
//
//	admin_id          — uuid.UUID
//	admin_email       — string
//	admin_role        — string
//	admin_permissions — []string
func RequireAdmin(jwtSecret []byte, adminRepo AdminUserRepoForMiddleware) gin.HandlerFunc {
	mgr := adminjwt.NewManager(string(jwtSecret), 0) // expiry not used for validation
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   gin.H{"code": "MISSING_TOKEN", "message": "Authorization header required"},
			})
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := mgr.ValidateToken(tokenStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   gin.H{"code": "INVALID_TOKEN", "message": "Token is invalid or expired"},
			})
			return
		}

		adminID, err := uuid.Parse(claims.AdminID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   gin.H{"code": "INVALID_TOKEN", "message": "Token subject is not a valid UUID"},
			})
			return
		}

		admin, err := adminRepo.FindByID(c.Request.Context(), adminID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   gin.H{"code": "ADMIN_NOT_FOUND", "message": "Admin account not found"},
			})
			return
		}

		if !admin.IsActive {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   gin.H{"code": "ADMIN_INACTIVE", "message": "Admin account is inactive"},
			})
			return
		}

		var roleName string
		var permissions []string
		if admin.Role != nil {
			roleName = admin.Role.Name
			permissions = []string(admin.Role.Permissions)
		}

		c.Set(CtxAdminID, adminID)
		c.Set(CtxAdminEmail, admin.Email)
		c.Set(CtxAdminRole, roleName)
		c.Set(CtxAdminPermissions, permissions)
		c.Next()
	}
}
