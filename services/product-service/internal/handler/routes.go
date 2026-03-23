package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, ch *CategoryHandler, ph *ProductHandler) {
	r.GET("/health", healthCheck)
	r.GET("/ready", readyCheck)

	api := r.Group("/api/v1")
	{
		categories := api.Group("/categories")
		{
			categories.GET("", ch.List)
			categories.GET("/tree", ch.GetTree)
			categories.GET("/slug/:slug", ch.GetBySlug)
			categories.GET("/:id", ch.GetByID)
			categories.POST("", ch.Create)
			categories.PUT("/:id", ch.Update)
			categories.DELETE("/:id", ch.Delete)
		}
		products := api.Group("/products")
		{
			products.GET("", ph.List)
			products.GET("/vendor/:vendorId", ph.ListByVendor)
			products.POST("", ph.Create)
			products.GET("/slug/:slug", ph.GetBySlug)
			products.GET("/:id", ph.GetByID)
			products.PUT("/:id/status", ph.UpdateStatus)
			products.PUT("/:id/publish", ph.Publish)
			products.PUT("/:id/unpublish", ph.Unpublish)
			products.PUT("/:id", ph.Update)
			products.DELETE("/:id", ph.Delete)
		}
	}
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func readyCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}
