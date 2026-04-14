package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia/media-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/media-service/pkg/middleware"
)

// RouteConfig holds all handler and config dependencies needed to register routes.
type RouteConfig struct {
	MediaHandler  *MediaHandler
	JWTSecret     string
	InternalToken string
}

// RegisterRoutes wires all HTTP routes onto the Gin engine.
func RegisterRoutes(r *gin.Engine, cfg RouteConfig) {
	// Infrastructure endpoints — no auth required.
	r.GET("/health", healthCheck)
	r.GET("/ready", readyCheck)

	// -------------------------------------------------------------------------
	// Internal service-to-service routes (X-Internal-Token only, no JWT).
	// -------------------------------------------------------------------------
	internal := r.Group("/internal", middleware.RequireInternalToken(cfg.InternalToken))
	{
		internal.POST("/media/upload", cfg.MediaHandler.Upload)
		internal.POST("/media/video/upload", cfg.MediaHandler.UploadVideo)
		internal.GET("/media/:id", cfg.MediaHandler.GetMedia)
		internal.DELETE("/media/:id", cfg.MediaHandler.DeleteMedia)
	}

	// -------------------------------------------------------------------------
	// Public API — JWT required for all /api/v1 routes.
	// -------------------------------------------------------------------------
	api := r.Group("/api/v1", middleware.RequireAuth(cfg.JWTSecret))
	{
		media := api.Group("/media")
		{
			media.POST("/upload", cfg.MediaHandler.Upload)
			media.POST("/video/upload", cfg.MediaHandler.UploadVideo)
			media.GET("/upload-signature", cfg.MediaHandler.GetUploadSignature)
			media.GET("", cfg.MediaHandler.ListMedia)
			media.POST("/delete-batch", cfg.MediaHandler.DeleteBatch)
			media.GET("/:id", cfg.MediaHandler.GetMedia)
			media.PUT("/:id", cfg.MediaHandler.UpdateMedia)
			media.DELETE("/:id", cfg.MediaHandler.DeleteMedia)
		}
	}
}

// healthCheck is the liveness probe — returns 200 whenever the process is alive.
func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, dto.HealthResponse{Status: "ok"})
}

// readyCheck is the readiness probe — returns 200 when ready to serve traffic.
func readyCheck(c *gin.Context) {
	c.JSON(http.StatusOK, dto.HealthResponse{Status: "ready"})
}
