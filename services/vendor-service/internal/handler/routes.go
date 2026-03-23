package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, vh *VendorHandler, uploadsDir string) {
	r.GET("/health", healthCheck)
	r.GET("/ready", readyCheck)

	if uploadsDir != "" {
		r.Static("/uploads", uploadsDir)
	}

	if vh == nil {
		return
	}

	v1 := r.Group("/api/v1/vendors")
	{
		v1.GET("", vh.ListVendors)
		v1.POST("", vh.CreateVendor)
		v1.GET("/slug/:slug", vh.GetVendorBySlug)
		v1.POST("/:id/logo", vh.PostLogo)
		v1.POST("/:id/banner", vh.PostBanner)
		v1.GET("/:id", vh.GetVendorByID)
	}
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func readyCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}
