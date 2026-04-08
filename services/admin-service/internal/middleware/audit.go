package middleware

import (
	"io"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/repository"
	"gorm.io/gorm"
)

func AuditMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only audit mutating requests
		if !isMutatingMethod(c.Request.Method) {
			c.Next()
			return
		}

		adminIDVal, exists := c.Get("admin_id")
		var adminID *uuid.UUID
		if exists {
			if id, ok := adminIDVal.(uuid.UUID); ok {
				adminID = &id
			}
		}

		// Read the request body
		body, _ := io.ReadAll(c.Request.Body)
		c.Request.Body = io.NopCloser(strings.NewReader(string(body)))

		// Continue with the request
		c.Next()

		// Log the action after response
		action := c.Request.Method
		resourceType := extractResourceType(c.Request.URL.Path)
		ip := c.ClientIP()
		userAgent := c.GetHeader("User-Agent")

		payload := map[string]any{
			"method": c.Request.Method,
			"path":   c.Request.URL.Path,
		}

		auditLog := &domain.AdminAuditLog{
			ID:           uuid.Must(uuid.NewV7()),
			AdminID:      adminID,
			Action:       action,
			ResourceType: resourceType,
			Payload:      payload,
			IP:           ip,
			UserAgent:    userAgent,
		}
		auditRepo := repository.NewAdminAuditLogRepository(db)
		_ = auditRepo.Create(c.Request.Context(), auditLog)
	}
}

func isMutatingMethod(method string) bool {
	return method == "POST" || method == "PUT" || method == "DELETE" || method == "PATCH"
}

func extractResourceType(path string) string {
	parts := strings.Split(strings.TrimPrefix(path, "/api/v1/"), "/")
	if len(parts) > 0 {
		return parts[0]
	}
	return "unknown"
}
