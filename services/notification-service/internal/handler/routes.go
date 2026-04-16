package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/iqmalr/iqmalr-pedia/notification-service/pkg/middleware"
)

// RouteConfig holds all handler dependencies and auth configuration for route registration.
type RouteConfig struct {
	NotificationHandler *NotificationHandler
	PreferenceHandler   *PreferenceHandler
	DeviceHandler       *DeviceHandler
	InternalHandler     *InternalHandler
	TemplateHandler     *TemplateHandler
	JWTSecret           string
	InternalToken       string
}

// RegisterRoutes wires all notification-service routes onto the given Gin engine.
func RegisterRoutes(r *gin.Engine, cfg RouteConfig) {
	// Liveness / readiness are registered in main.go; duplicate-safe health stub.
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "notification-service"})
	})
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// --- Internal routes (service-to-service) ---
	internal := r.Group("/internal")
	internal.Use(middleware.RequireInternalToken(cfg.InternalToken))
	{
		internal.POST("/notifications/send", cfg.InternalHandler.Send)
	}

	// --- Public API routes (authenticated) ---
	api := r.Group("/api/v1")
	api.Use(middleware.RequireAuth(cfg.JWTSecret))
	{
		// Notification routes — customer and vendor.
		notifRoles := middleware.RequireRole("customer", "vendor")

		// Static paths must be registered before parameterised ones to avoid conflicts.
		api.POST("/notifications/send-bulk", notifRoles, cfg.NotificationHandler.SendBulk)
		api.POST("/notifications/test", notifRoles, cfg.NotificationHandler.TestNotification)
		api.GET("/notifications/statistics", notifRoles, cfg.NotificationHandler.GetStatistics)
		api.GET("/notifications/unread-count", notifRoles, cfg.NotificationHandler.UnreadCount)
		api.PUT("/notifications/read-all", notifRoles, cfg.NotificationHandler.MarkAllRead)
		api.GET("/notifications/preferences", notifRoles, cfg.PreferenceHandler.GetPreferences)
		api.PUT("/notifications/preferences", notifRoles, cfg.PreferenceHandler.UpdatePreferences)
		api.GET("/notifications", notifRoles, cfg.NotificationHandler.ListNotifications)
		api.PUT("/notifications/:id/read", notifRoles, cfg.NotificationHandler.MarkRead)
		api.DELETE("/notifications/:id", notifRoles, cfg.NotificationHandler.Delete)

		// Device token routes — customer and vendor.
		api.POST("/devices/register", notifRoles, cfg.DeviceHandler.RegisterDevice)
		api.DELETE("/devices/:deviceId", notifRoles, cfg.DeviceHandler.UnregisterDevice)

		// Template routes — admin only.
		adminRole := middleware.RequireRole("admin")
		api.GET("/templates", adminRole, cfg.TemplateHandler.List)
		api.POST("/templates", adminRole, cfg.TemplateHandler.CreateOrUpdate)
	}
}
