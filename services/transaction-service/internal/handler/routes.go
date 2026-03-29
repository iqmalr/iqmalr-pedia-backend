package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	appmw "github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/middleware"
)

// RegisterRoutes registers cart and health routes on the Gin engine.
func RegisterRoutes(r *gin.Engine, cart *CartHandler, jwtSecret []byte, dbReady func() bool) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/ready", func(c *gin.Context) {
		if dbReady != nil && !dbReady() {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not_ready", "database": "unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	api := r.Group("/api/v1")
	cartGroup := api.Group("/cart")
	cartGroup.Use(appmw.RequireCartIdentity(jwtSecret))
	{
		cartGroup.GET("", cart.GetCart)
		cartGroup.POST("/items", cart.AddItem)
		cartGroup.PUT("/items/:id", cart.UpdateItem)
		cartGroup.DELETE("/items/:id", cart.RemoveItem)
		cartGroup.DELETE("", cart.ClearCart)
		cartGroup.POST("/coupon", cart.ApplyCoupon)
		cartGroup.DELETE("/coupon", cart.RemoveCoupon)
	}

	merge := api.Group("/cart")
	merge.Use(appmw.RequireUser(jwtSecret))
	{
		merge.POST("/merge", cart.MergeCart)
	}
}
