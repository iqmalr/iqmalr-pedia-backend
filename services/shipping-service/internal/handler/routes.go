package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/shipping-service/pkg/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// RouteConfig holds all handler and config dependencies needed to register routes.
type RouteConfig struct {
	ShippingHandler *ShippingHandler

	JWTSecret     string
	InternalToken string
}

// RegisterRoutes wires all HTTP routes onto the Gin engine.
func RegisterRoutes(r *gin.Engine, cfg RouteConfig) {
	// Infrastructure endpoints — no auth required.
	r.GET("/health", healthCheck)
	r.GET("/ready", readyCheck)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// -------------------------------------------------------------------------
	// Internal service-to-service routes (X-Internal-Token only, no JWT).
	// -------------------------------------------------------------------------
	internal := r.Group("/internal", middleware.RequireInternalToken(cfg.InternalToken))
	{
		internal.POST("/shipping/calculate", cfg.ShippingHandler.InternalCalculateShipping)
		internal.GET("/couriers", cfg.ShippingHandler.InternalListCouriers)
	}

	// -------------------------------------------------------------------------
	// Public API — JWT required for all /api/v1 routes.
	// -------------------------------------------------------------------------
	api := r.Group("/api/v1", middleware.RequireAuth(cfg.JWTSecret))
	{
		shipping := api.Group("/shipping")
		{
			shipping.POST("/calculate", cfg.ShippingHandler.CalculateShipping)
			shipping.POST("/validate-address", cfg.ShippingHandler.ValidateAddress)
			shipping.GET("/zones", cfg.ShippingHandler.GetZones)
			shipping.GET("/statistics", cfg.ShippingHandler.GetStatistics)
		}

		api.GET("/couriers", cfg.ShippingHandler.ListCouriers)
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
