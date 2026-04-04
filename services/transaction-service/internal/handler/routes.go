package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	appmw "github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/middleware"
)

// RegisterRoutes registers cart, order, and health routes on the Gin engine.
func RegisterRoutes(r *gin.Engine, cart *CartHandler, order *OrderHandler, jwtSecret []byte, dbReady func() bool) {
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

	auth := appmw.AuthRequired(jwtSecret)
	orders := api.Group("/orders")
	orders.Use(auth)
	{
		orders.POST("", order.CreateOrder)
		orders.GET("", order.ListOrders)
		orders.GET("/number/:orderNumber", order.GetByOrderNumber)
		orders.GET("/:id", order.GetOrderByID)
		orders.PUT("/:id/cancel", order.CancelOrder)
		orders.PUT("/:id/status", order.UpdateOrderStatus)
		orders.PUT("/:orderId/items/:itemId/fulfillment", order.UpdateFulfillment)
	}

	vendors := api.Group("/vendors")
	vendors.Use(auth)
	{
		vendors.GET("/:id/order-items", order.GetVendorOrderItems)
	}
}
