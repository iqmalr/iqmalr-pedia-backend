package middleware

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/domain"
)

// AuditMiddleware records every mutating HTTP request (POST/PUT/PATCH/DELETE)
// to the admin_audit_logs table. The insert runs in a goroutine after c.Next()
// so it does not block the response.
//
// admin_id is nullable: if RequireAdmin has not set CtxAdminID in the context
// (e.g. a failed login attempt reaches this middleware), the log row is still
// written with a nil AdminID.
func AuditMiddleware(repo AuditLogRepo) gin.HandlerFunc {
	mutating := map[string]bool{
		http.MethodPost:   true,
		http.MethodPut:    true,
		http.MethodPatch:  true,
		http.MethodDelete: true,
	}

	return func(c *gin.Context) {
		if !mutating[c.Request.Method] {
			c.Next()
			return
		}

		c.Next()

		// Capture values after handler runs so we can record the admin identity
		// that was resolved during the request.
		method := c.Request.Method
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		action := method + " " + path
		ip := c.ClientIP()
		userAgent := c.Request.UserAgent()

		var adminID *uuid.UUID
		if raw, exists := c.Get(CtxAdminID); exists {
			if id, ok := raw.(uuid.UUID); ok {
				adminID = &id
			}
		}

		log := &domain.AdminAuditLog{
			ID:        uuid.Must(uuid.NewV7()),
			AdminID:   adminID,
			Action:    action,
			IP:        ip,
			UserAgent: userAgent,
		}

		// Fire-and-forget in a goroutine; use a fresh background context so
		// the request context cancellation does not abort the insert.
		go func(l *domain.AdminAuditLog) {
			_ = repo.Create(context.Background(), l)
		}(log)
	}
}
