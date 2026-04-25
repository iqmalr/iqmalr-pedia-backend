package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/iqmalr/iqmalr-pedia/admin-service/pkg/middleware"
)

// RegisterRoutes wires all HTTP routes onto the gin engine.
//
// Middleware placement rules:
//   - /health and /ready: no middleware (liveness/readiness probes must always succeed)
//   - POST /api/v1/admin/auth/login: no auth middleware (it IS the auth endpoint)
//   - All other /api/v1/admin/* routes (added in later tasks): RequireAdmin + AuditMiddleware
func RegisterRoutes(
	r *gin.Engine,
	authHandler *AuthHandler,
	dashboardHandler *DashboardHandler,
	userAdminHandler *UserAdminHandler,
	vendorAdminHandler *VendorAdminHandler,
	productAdminHandler *ProductAdminHandler,
	orderAdminHandler *OrderAdminHandler,
	disputeAdminHandler *DisputeAdminHandler,
	reportHandler *ReportHandler,
	adminUserHandler *AdminUserHandler,
	adminRoleHandler *AdminRoleHandler,
	seedHandler *SeedHandler,
	adminUserRepo middleware.AdminUserRepoForMiddleware,
	auditRepo middleware.AuditLogRepo,
	jwtSecret []byte,
	dbPing func() bool,
) {
	r.GET("/health", healthCheck)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
	r.GET("/ready", readinessCheck(dbPing))

	v1 := r.Group("/api/v1/admin")

	// Public: login does not require a token.
	authGroup := v1.Group("/auth")
	{
		if authHandler != nil {
			authGroup.POST("/login", authHandler.Login)
		} else {
			authGroup.POST("/login", notImplemented)
		}
	}

	// Protected group — middleware applied here; used by tasks 02-10.
	// AuditMiddleware fires on POST/PUT/PATCH/DELETE only so GET endpoints
	// are not written to the audit log.
	protected := v1.Group("",
		middleware.RequireAdmin(jwtSecret, adminUserRepo),
		middleware.AuditMiddleware(auditRepo),
	)

	// Task 02 — dashboard / metrics / alerts
	if dashboardHandler != nil {
		protected.GET("/dashboard", middleware.RequirePermission("dashboard.view"), dashboardHandler.GetDashboard)
		protected.GET("/metrics", middleware.RequirePermission("dashboard.view"), dashboardHandler.GetMetrics)
		protected.GET("/alerts", middleware.RequirePermission("dashboard.view"), dashboardHandler.GetAlerts)
	}

	// Task 03 (wave 2b) — admin user management
	if userAdminHandler != nil {
		protected.GET("/users",            middleware.RequirePermission("users.view"),   userAdminHandler.ListUsers)
		protected.GET("/users/:id",        middleware.RequirePermission("users.view"),   userAdminHandler.GetUser)
		protected.PUT("/users/:id",        middleware.RequirePermission("users.update"), userAdminHandler.UpdateUser)
		protected.POST("/users/:id/ban",   middleware.RequirePermission("users.ban"),    userAdminHandler.BanUser)
		protected.POST("/users/:id/unban", middleware.RequirePermission("users.ban"),    userAdminHandler.UnbanUser)
	}

	// Task 04 (wave 3) — admin vendor management
	// NOTE: PUT /vendors/:id (generic vendor update) is intentionally omitted here.
	// It requires a future vendor-service PUT /internal/vendors/:id endpoint that does
	// not yet exist. Add it once that upstream endpoint is implemented.
	if vendorAdminHandler != nil {
		protected.GET("/vendors",                  middleware.RequirePermission("vendors.view"),    vendorAdminHandler.ListVendors)
		protected.GET("/vendors/pending",           middleware.RequirePermission("vendors.verify"),  vendorAdminHandler.ListPendingVendors)
		protected.GET("/vendors/:id",              middleware.RequirePermission("vendors.view"),    vendorAdminHandler.GetVendor)
		protected.POST("/vendors/:id/approve",     middleware.RequirePermission("vendors.verify"),  vendorAdminHandler.ApproveVendor)
		protected.POST("/vendors/:id/reject",      middleware.RequirePermission("vendors.verify"),  vendorAdminHandler.RejectVendor)
		protected.POST("/vendors/:id/suspend",     middleware.RequirePermission("vendors.suspend"), vendorAdminHandler.SuspendVendor)
		protected.POST("/vendors/:id/activate",    middleware.RequirePermission("vendors.suspend"), vendorAdminHandler.ActivateVendor)
		protected.PUT("/vendors/:id/commission",   middleware.RequirePermission("vendors.update"),  vendorAdminHandler.UpdateCommission)
	}

	// Task 05 — admin product moderation
	// NOTE: The route order matters: /moderation-queue must be registered before /:id
	// so that Gin does not interpret "moderation-queue" as an :id parameter.
	if productAdminHandler != nil {
		protected.GET("/products",                          middleware.RequirePermission("products.view"),     productAdminHandler.ListProducts)
		protected.GET("/products/moderation-queue",         middleware.RequirePermission("products.moderate"), productAdminHandler.ListModerationQueue)
		protected.GET("/products/:id",                      middleware.RequirePermission("products.view"),     productAdminHandler.GetProduct)
		protected.POST("/products/:id/approve",             middleware.RequirePermission("products.moderate"), productAdminHandler.ApproveProduct)
		protected.POST("/products/:id/reject",              middleware.RequirePermission("products.moderate"), productAdminHandler.RejectProduct)
		protected.POST("/products/:id/request-changes",     middleware.RequirePermission("products.moderate"), productAdminHandler.RequestChangesProduct)
		protected.POST("/products/:id/takedown",            middleware.RequirePermission("products.moderate"), productAdminHandler.TakedownProduct)
		protected.POST("/products/:id/feature",             middleware.RequirePermission("products.update"),   productAdminHandler.FeatureProduct)
	}

	// Task 06 — admin order management + dispute management
	// NOTE: Route order matters: static sub-paths (/orders) must be registered before /:id.
	if orderAdminHandler != nil {
		protected.GET("/orders",              middleware.RequirePermission("orders.view"),   orderAdminHandler.ListOrders)
		protected.GET("/orders/:id",          middleware.RequirePermission("orders.view"),   orderAdminHandler.GetOrder)
		protected.PUT("/orders/:id/status",   middleware.RequirePermission("orders.update"), orderAdminHandler.UpdateOrderStatus)
		protected.POST("/orders/:id/refund",  middleware.RequirePermission("orders.refund"), orderAdminHandler.RefundOrder)
	}

	if disputeAdminHandler != nil {
		protected.GET("/disputes",              middleware.RequirePermission("disputes.view"),    disputeAdminHandler.ListDisputes)
		protected.GET("/disputes/:id",          middleware.RequirePermission("disputes.view"),    disputeAdminHandler.GetDispute)
		protected.POST("/disputes/:id/resolve", middleware.RequirePermission("disputes.resolve"), disputeAdminHandler.ResolveDispute)
	}

	// Task 07 — sales & financial reports
	if reportHandler != nil {
		protected.GET("/reports/sales",       middleware.RequirePermission("reports.view"),      reportHandler.GetSalesReport)
		protected.GET("/reports/orders",      middleware.RequirePermission("reports.view"),      reportHandler.GetOrdersReport)
		protected.GET("/reports/financial",   middleware.RequirePermission("reports.financial"), reportHandler.GetFinancialReport)

		// Task 08 — vendor, customer, and promotion reports
		protected.GET("/reports/vendors",     middleware.RequirePermission("reports.view"),      reportHandler.GetVendorReport)
		protected.GET("/reports/customers",   middleware.RequirePermission("reports.view"),      reportHandler.GetCustomerReport)
		protected.GET("/reports/promotions",  middleware.RequirePermission("reports.view"),      reportHandler.GetPromotionReport)

		// Task 09 — export endpoint (financial gate enforced inside handler)
		protected.GET("/reports/export", middleware.RequirePermission("reports.view"), reportHandler.GetReportExport)
	}

	// Task 10 — admin user management (super_admin only)
	if adminUserHandler != nil {
		adminUsersGroup := protected.Group("/admin-users", middleware.RequireRole("super_admin"))
		{
			adminUsersGroup.GET("",                    middleware.RequirePermission("admin_users.view"),   adminUserHandler.ListAdminUsers)
			adminUsersGroup.POST("",                   middleware.RequirePermission("admin_users.create"), adminUserHandler.CreateAdminUser)
			adminUsersGroup.GET("/:id",                middleware.RequirePermission("admin_users.view"),   adminUserHandler.GetAdminUser)
			adminUsersGroup.PUT("/:id",                middleware.RequirePermission("admin_users.update"), adminUserHandler.UpdateAdminUser)
			adminUsersGroup.POST("/:id/reset-password", middleware.RequirePermission("admin_users.update"), adminUserHandler.ResetPassword)
			adminUsersGroup.POST("/:id/deactivate",    middleware.RequirePermission("admin_users.update"), adminUserHandler.DeactivateAdminUser)
			adminUsersGroup.GET("/:id/audit-log",      middleware.RequirePermission("admin_users.view"),   adminUserHandler.GetAuditLog)
		}
	}

	// Task 10 — role listing (super_admin only)
	if adminRoleHandler != nil {
		rolesGroup := protected.Group("/roles", middleware.RequireRole("super_admin"))
		{
			rolesGroup.GET("", middleware.RequirePermission("admin_users.view"), adminRoleHandler.ListRoles)
		}
	}

	// Seed management (super_admin only)
	if seedHandler != nil {
		seedGroup := protected.Group("/seed", middleware.RequireRole("super_admin"))
		{
			seedGroup.POST("/reset", seedHandler.ResetSeed)
		}
	}
}

func notImplemented(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"error": "not implemented"})
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func readinessCheck(ping func() bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if ping != nil && !ping() {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not ready", "reason": "database unreachable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	}
}
