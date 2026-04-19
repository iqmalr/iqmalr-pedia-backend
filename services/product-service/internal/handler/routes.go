package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	appmw "github.com/iqmalr/iqmalr-pedia/product-service/pkg/middleware"
)

func RegisterRoutes(r *gin.Engine, ch *CategoryHandler, ph *ProductHandler, uploadsDir string, pih *ProductInternalHandler, internalToken, jwtSecret string, rh *ReviewHandler, fh *FeedHandler) {
	r.GET("/health", healthCheck)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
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

	auth := appmw.RequireAuth(jwtSecret)

	api := r.Group("/api/v1")
	{
		// --- Categories ---
		categories := api.Group("/categories")
		{
			// Public
			categories.GET("", ch.List)
			categories.GET("/tree", ch.GetTree)
			categories.GET("/slug/:slug", ch.GetBySlug)
			categories.GET("/:id", ch.GetByID)
			// Admin only
			categories.POST("", auth, appmw.RequireRole("admin"), ch.Create)
			categories.PUT("/:id", auth, appmw.RequireRole("admin"), ch.Update)
			categories.DELETE("/:id", auth, appmw.RequireRole("admin"), ch.Delete)
		}

		// --- Feed ---
		optionalAuth := appmw.OptionalAuth(jwtSecret)
		if fh != nil {
			feed := api.Group("/feed")
			{
				feed.GET("/homepage", optionalAuth, fh.GetHomepageFeed)
				feed.GET("/sections/:section", optionalAuth, fh.GetSectionDetail)
				feed.POST("/views", auth, fh.TrackView)
			}
		}

		// --- Products ---
		products := api.Group("/products")
		{
			// Public reads
			products.GET("", ph.List)
			products.GET("/vendor/:vendorId", ph.ListByVendor)
			products.GET("/vendor/:vendorId/slug/:slug", ph.GetByVendorAndSlug)
			products.GET("/slug/:slug", ph.GetBySlug)
			products.GET("/:id", ph.GetByID)
			products.GET("/:id/variants", ph.ListVariants)
			products.GET("/:id/images", ph.ListImages)

			// Vendor auth required — product CRUD
			products.POST("", auth, ph.Create)
			products.PUT("/:id", auth, ph.Update)
			products.DELETE("/:id", auth, ph.Delete)
			products.PUT("/:id/status", auth, ph.UpdateStatus)
			products.PUT("/:id/publish", auth, ph.Publish)
			products.PUT("/:id/unpublish", auth, ph.Unpublish)

			// Vendor auth required — variants
			products.POST("/:id/variants", auth, ph.CreateVariant)
			products.PUT("/:id/variants/:variantId", auth, ph.UpdateVariant)
			products.DELETE("/:id/variants/:variantId", auth, ph.DeleteVariant)

			// Vendor auth required — images
			products.POST("/:id/images", auth, ph.UploadImage)
			products.PUT("/:id/images/:imageId", auth, ph.UpdateImage)
			products.PUT("/:id/images/:imageId/primary", auth, ph.SetPrimaryImage)
			products.DELETE("/:id/images/:imageId", auth, ph.DeleteImage)

			// Reviews
			if rh != nil {
				products.GET("/:id/reviews", rh.ListReviews)                                 // public
				products.POST("/:id/reviews", auth, rh.CreateReview)                         // auth required
				products.POST("/:id/reviews/:reviewId/helpful", auth, rh.MarkHelpful) // auth required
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
