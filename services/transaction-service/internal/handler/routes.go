package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
	appmw "github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/middleware"
)

// RegisterRoutes registers cart, order, payment, checkout, vendor financials, health, internal stats, admin order/dispute, report aggregate, and cohort routes.
func RegisterRoutes(r *gin.Engine, cart *CartHandler, order *OrderHandler, payment *PaymentHandler, checkout *CheckoutHandler, txn *TransactionHandler, wdr *WithdrawalHandler, internal *InternalHandler, internalAdmin *InternalAdminHandler, internalReport *InternalReportHandler, internalCohort *InternalCohortHandler, jwtSecret []byte, internalToken string, rdb *redis.Client, dbReady func() bool) {
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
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
		cartGroup.POST("/validate", cart.ValidateCart)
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
		orders.PUT("/:id/items/:itemId/fulfillment", order.UpdateFulfillment)
	}

	vendors := api.Group("/vendors")
	vendors.Use(auth)
	{
		vendors.GET("/:id/transactions/summary", txn.GetTransactionSummary)
		vendors.GET("/:id/transactions", txn.GetVendorTransactions)
		vendors.POST("/:id/withdrawals", wdr.CreateWithdrawal)
		vendors.GET("/:id/withdrawals", wdr.ListWithdrawals)
		vendors.GET("/:id/order-items", order.GetVendorOrderItems)
	}

	adminWdr := api.Group("/withdrawals")
	adminWdr.Use(auth)
	{
		adminWdr.PUT("/:id/process", wdr.ProcessWithdrawal)
	}

	pay := api.Group("/payments")
	{
		pay.GET("/methods", payment.GetPaymentMethods)
		pay.POST("/webhook/stripe", payment.StripeWebhook)
	}
	payAuth := api.Group("/payments")
	payAuth.Use(auth)
	{
		payAuth.POST("/process", appmw.Idempotency(rdb), payment.ProcessPayment)
		payAuth.GET("/:id", payment.GetPaymentStatus)
		payAuth.POST("/:id/proof", payment.UploadPaymentProof)
	}

	ch := api.Group("/checkout")
	ch.Use(auth)
	{
		ch.POST("", checkout.CreateSession)
		ch.GET("/:id", checkout.GetSession)
		ch.PUT("/:id/address", checkout.SetShippingAddress)
		ch.GET("/:id/shipping-methods", checkout.GetShippingMethods)
		ch.PUT("/:id/shipping", checkout.SetShippingMethod)
		ch.POST("/:id/apply-promo", checkout.ApplyPromo)
		ch.DELETE("/:id/promo", checkout.RemovePromo)
		ch.POST("/:id/apply-vendor-voucher", checkout.ApplyVendorVoucher)
		ch.DELETE("/:id/vendor-voucher", checkout.RemoveVendorVoucher)
		ch.GET("/:id/available-vouchers", checkout.GetAvailableVouchers)
		ch.POST("/:id/pay", appmw.Idempotency(rdb), checkout.ProcessPayment)
	}

	if internal != nil || internalAdmin != nil || internalReport != nil || internalCohort != nil {
		internalGroup := r.Group("/internal")
		internalGroup.Use(appmw.RequireInternalToken(internalToken))
		{
			if internal != nil {
				internalGroup.GET("/orders/stats", internal.GetOrderStats)
				internalGroup.GET("/orders/revenue-series", internal.GetRevenueSeries)
				internalGroup.GET("/orders/count-by-user", internal.GetCountByUser)
				internalGroup.GET("/orders/sales-by-vendor", internal.GetSalesByVendor)
			}
			if internalAdmin != nil {
				// Admin order management — static paths before /:id to prevent Gin routing ambiguity.
				internalGroup.GET("/orders/admin-list", internalAdmin.AdminListOrders)
				internalGroup.GET("/orders/:id/admin-detail", internalAdmin.AdminGetOrder)
				internalGroup.PUT("/orders/:id/admin-status-override", internalAdmin.AdminStatusOverride)
				internalGroup.POST("/orders/:id/refund", internalAdmin.AdminRefundOrder)

				// Dispute management — static paths before /:id.
				internalGroup.GET("/disputes", internalAdmin.AdminListDisputes)
				internalGroup.POST("/disputes", internalAdmin.CreateDispute)
				internalGroup.GET("/disputes/:id", internalAdmin.AdminGetDispute)
				internalGroup.POST("/disputes/:id/resolve", internalAdmin.AdminResolveDispute)
			}
			if internalReport != nil {
				// Report aggregate endpoints (M6 task 07).
				internalGroup.GET("/reports/sales-aggregate", internalReport.GetSalesAggregate)
				internalGroup.GET("/reports/orders-aggregate", internalReport.GetOrdersAggregate)
				internalGroup.GET("/reports/financial-aggregate", internalReport.GetFinancialAggregate)
			}
			if internalCohort != nil {
				// Task 08 — coupon usage aggregate and retention cohort.
				// NOTE: /orders/retention-cohort must be registered before /orders/:id/* to
				// prevent Gin routing ambiguity ("retention-cohort" vs UUID path param).
				internalGroup.GET("/orders/retention-cohort", internalCohort.GetRetentionCohort)
				internalGroup.GET("/coupons/usage-aggregate", internalCohort.GetCouponUsageAggregate)
			}
		}
	}
}
