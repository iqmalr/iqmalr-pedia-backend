package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/promotion-service/pkg/middleware"
)

// RouteConfig holds all dependencies required to register HTTP routes.
type RouteConfig struct {
	CouponHandler        *CouponHandler
	FlashSaleHandler     *FlashSaleHandler
	VoucherHandler       *VoucherHandler
	LoyaltyHandler       *LoyaltyHandler
	BannerHandler        *BannerHandler
	VendorVoucherHandler *VendorVoucherHandler

	JWTSecret     string
	InternalToken string
}

// RegisterRoutes wires all HTTP routes onto the engine.
func RegisterRoutes(r *gin.Engine, cfg RouteConfig) {
	// Infrastructure endpoints — no auth required.
	r.GET("/health", healthCheck)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
	r.GET("/ready", readyCheck)

	// ---------------------------------------------------------------------------
	// Internal service-to-service routes (token auth only, no JWT).
	// ---------------------------------------------------------------------------
	internal := r.Group("/internal", middleware.RequireInternalToken(cfg.InternalToken))
	{
		internal.POST("/promotions/apply", cfg.CouponHandler.ApplyCoupon)
		internal.POST("/promotions/revert", cfg.CouponHandler.RevertCoupon)
		internal.GET("/coupons/usage-aggregate", cfg.CouponHandler.UsageAggregate)
		internal.POST("/loyalty/earn", cfg.LoyaltyHandler.EarnPoints)
		internal.POST("/vendor-vouchers/apply", cfg.VendorVoucherHandler.ApplyVendorVoucher)
		internal.POST("/vendor-vouchers/revert", cfg.VendorVoucherHandler.RevertVendorVoucher)
	}

	// ---------------------------------------------------------------------------
	// Public API — all routes under /api/v1 require a valid JWT.
	// ---------------------------------------------------------------------------
	api := r.Group("/api/v1", middleware.RequireAuth(cfg.JWTSecret))

	// --- Coupon / Promotion endpoints ---
	// Static sub-path (/validate) must come before the parameterised route
	// (:promotionId) so that Gin resolves them without ambiguity.
	promotions := api.Group("/promotions")
	{
		promotions.POST("", middleware.RequireRole("admin"), cfg.CouponHandler.CreateCoupon)
		promotions.GET("", middleware.RequireRole("admin"), cfg.CouponHandler.ListCoupons)
		promotions.POST("/validate", middleware.RequireRole("customer"), cfg.CouponHandler.ValidateCoupon)
		promotions.GET("/:promotionId", middleware.RequireRole("admin", "customer"), cfg.CouponHandler.GetCoupon)
		promotions.PUT("/:promotionId", middleware.RequireRole("admin"), cfg.CouponHandler.UpdateCoupon)
		promotions.GET("/:promotionId/statistics", middleware.RequireRole("admin"), cfg.CouponHandler.GetStatistics)
	}

	// --- Flash Sale endpoints ---
	// GET /flash-sales/active uses a static segment so it is registered before
	// the parameterised /:flashSaleId group to avoid Gin routing conflicts.
	flashSales := api.Group("/flash-sales")
	{
		flashSales.POST("", middleware.RequireRole("admin"), cfg.FlashSaleHandler.CreateFlashSale)
		flashSales.GET("/active", middleware.RequireRole("admin", "customer"), cfg.FlashSaleHandler.GetActiveFlashSales)
		flashSales.POST("/:flashSaleId/reserve", middleware.RequireRole("customer"), cfg.FlashSaleHandler.ReserveFlashSale)
	}

	// --- Voucher endpoints ---
	vouchers := api.Group("/vouchers")
	{
		vouchers.POST("/batch", middleware.RequireRole("admin"), cfg.VoucherHandler.CreateBatch)
		vouchers.GET("/my", middleware.RequireRole("customer"), cfg.VoucherHandler.GetMyVouchers)
		vouchers.POST("/assign", middleware.RequireRole("admin"), cfg.VoucherHandler.AssignVoucher)
	}

	// --- Loyalty endpoints ---
	loyalty := api.Group("/loyalty")
	{
		loyalty.POST("/redeem", middleware.RequireRole("customer"), cfg.LoyaltyHandler.RedeemPoints)
		loyalty.GET("/balance", middleware.RequireRole("customer"), cfg.LoyaltyHandler.GetBalance)
	}

	// --- Vendor Voucher endpoints ---
	vendorVouchers := api.Group("/vendors/:vendorId/vouchers")
	{
		vendorVouchers.POST("", middleware.RequireRole("vendor"), cfg.VendorVoucherHandler.CreateVendorVoucher)
		vendorVouchers.GET("", middleware.RequireRole("vendor"), cfg.VendorVoucherHandler.ListVendorVouchers)
		vendorVouchers.GET("/:id", middleware.RequireRole("vendor"), cfg.VendorVoucherHandler.GetVendorVoucher)
		vendorVouchers.PUT("/:id", middleware.RequireRole("vendor"), cfg.VendorVoucherHandler.UpdateVendorVoucher)
		vendorVouchers.DELETE("/:id", middleware.RequireRole("vendor"), cfg.VendorVoucherHandler.DeleteVendorVoucher)
		vendorVouchers.GET("/:id/statistics", middleware.RequireRole("vendor"), cfg.VendorVoucherHandler.GetVendorVoucherStatistics)
	}

	// --- Store public vouchers (customer visible) ---
	stores := api.Group("/stores")
	{
		stores.GET("/:vendorId/vouchers", cfg.VendorVoucherHandler.ListStoreVouchers)
	}

	// --- Vendor voucher validation (customer) ---
	vvPublic := api.Group("/vendor-vouchers")
	{
		vvPublic.POST("/validate", middleware.RequireRole("customer"), cfg.VendorVoucherHandler.ValidateVendorVoucher)
	}

	// --- Banner endpoints ---
	// GET /banners/active (static) must be registered before GET /banners/:bannerId
	// (parameterised) to prevent Gin from capturing "active" as the :bannerId value.
	banners := api.Group("/banners")
	{
		banners.POST("", middleware.RequireRole("admin"), cfg.BannerHandler.CreateBanner)
		banners.GET("", middleware.RequireRole("admin"), cfg.BannerHandler.ListBanners)
		banners.GET("/active", middleware.RequireRole("admin", "customer"), cfg.BannerHandler.GetActiveBanners)
		banners.GET("/:bannerId", middleware.RequireRole("admin"), cfg.BannerHandler.GetBanner)
		banners.PUT("/:bannerId", middleware.RequireRole("admin"), cfg.BannerHandler.UpdateBanner)
		banners.DELETE("/:bannerId", middleware.RequireRole("admin"), cfg.BannerHandler.DeleteBanner)
	}
}

// healthCheck is the liveness probe — always returns 200 when the process is up.
func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, dto.HealthResponse{Status: "ok"})
}

// readyCheck is the readiness probe — returns 200 when the service is ready to
// serve traffic (dependencies reachable). Deeper dependency checks should be
// added here when wired (DB ping, broker ping, etc.).
func readyCheck(c *gin.Context) {
	c.JSON(http.StatusOK, dto.HealthResponse{Status: "ready"})
}
