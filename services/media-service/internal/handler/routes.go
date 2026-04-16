package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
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
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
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

	// Cloudinary webhook — no JWT, server-to-server call from Cloudinary.
	r.POST("/media/webhook/cloudinary", cfg.MediaHandler.CloudinaryWebhook)

	// -------------------------------------------------------------------------
	// Public API — JWT required for all /api/v1 routes.
	// -------------------------------------------------------------------------
	api := r.Group("/api/v1", middleware.RequireAuth(cfg.JWTSecret))
	{
		writable := middleware.RequireRole("vendor", "admin")
		adminOnly := middleware.RequireRole("admin")

		media := api.Group("/media")
		{
			// Existing endpoints.
			media.POST("/upload", writable, cfg.MediaHandler.Upload)
			media.GET("/upload-signature", writable, cfg.MediaHandler.GetUploadSignature)
			media.GET("", cfg.MediaHandler.ListMedia)
			media.POST("/delete-batch", writable, cfg.MediaHandler.DeleteBatch)

			// New endpoints — must be registered before /:id to avoid routing conflicts.
			media.POST("/upload-batch", writable, cfg.MediaHandler.UploadBatch)
			media.POST("/search", cfg.MediaHandler.Search)
			media.POST("/optimized-urls", cfg.MediaHandler.OptimizedURLs)
			media.GET("/statistics", adminOnly, cfg.MediaHandler.Statistics)

			// Video sub-group — consolidates video/upload and video/:id/thumbnail.
			video := media.Group("/video")
			{
				video.POST("/upload", writable, cfg.MediaHandler.UploadVideo)
				video.POST("/:id/thumbnail", writable, cfg.MediaHandler.VideoThumbnail)
			}

			// Parameterised routes last to avoid shadowing fixed paths above.
			media.GET("/:id", cfg.MediaHandler.GetMedia)
			media.PUT("/:id", writable, cfg.MediaHandler.UpdateMedia)
			media.DELETE("/:id", writable, cfg.MediaHandler.DeleteMedia)
			media.POST("/:id/transform", writable, cfg.MediaHandler.Transform)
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
