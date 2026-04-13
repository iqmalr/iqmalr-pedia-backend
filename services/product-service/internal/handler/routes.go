package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	appmw "github.com/iqmalr/iqmalr-pedia/product-service/pkg/middleware"
)

func RegisterRoutes(r *gin.Engine, ch *CategoryHandler, ph *ProductHandler, uploadsDir string, pih *ProductInternalHandler, internalToken string, rh *ReviewHandler) {
	r.GET("/health", healthCheck)
	r.GET("/ready", readyCheck)

	if uploadsDir != "" {
		r.Static("/uploads", uploadsDir)
	}

	if pih != nil {
		internalGroup := r.Group("/internal")
		internalGroup.Use(appmw.RequireInternalToken(internalToken))
		{
			internalGroup.GET("/products/low-stock-count", pih.GetLowStockCount)
			internalGroup.GET("/products/count-by-vendor", pih.GetCountByVendor)
			internalGroup.GET("/products/moderation", pih.ListForModeration)
			internalGroup.GET("/products/:id/admin", pih.GetProductForAdmin)
			internalGroup.POST("/products/:id/moderate", pih.ModerateProduct)
			internalGroup.POST("/products/:id/feature", pih.FeatureProduct)
		}
	}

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
			products.GET("/:id/variants", ph.ListVariants)
			products.POST("/:id/variants", ph.CreateVariant)
			products.PUT("/:id/variants/:variantId", ph.UpdateVariant)
			products.DELETE("/:id/variants/:variantId", ph.DeleteVariant)
			products.GET("/:id/images", ph.ListImages)
			products.POST("/:id/images", ph.UploadImage)
			products.PUT("/:id/images/:imageId/primary", ph.SetPrimaryImage)
			products.PUT("/:id/images/:imageId", ph.UpdateImage)
			products.DELETE("/:id/images/:imageId", ph.DeleteImage)
			products.GET("/:id", ph.GetByID)
			products.PUT("/:id/status", ph.UpdateStatus)
			products.PUT("/:id/publish", ph.Publish)
			products.PUT("/:id/unpublish", ph.Unpublish)
			products.PUT("/:id", ph.Update)
			products.DELETE("/:id", ph.Delete)

			// Reviews — list is public; create and helpful require auth (X-User-ID set by API gateway)
			if rh != nil {
				products.GET("/:id/reviews", rh.ListReviews)
				products.POST("/:id/reviews", rh.CreateReview)
				products.POST("/:productId/reviews/:reviewId/helpful", rh.MarkHelpful)
			}
		}
	}
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func readyCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}
