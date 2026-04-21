package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/dto"
	appmw "github.com/iqmalr/iqmalr-pedia/vendor-service/pkg/middleware"
)

func RegisterRoutes(r *gin.Engine, vh *VendorHandler, uploadsDir string, vih *VendorInternalHandler, internalToken, jwtSecret string) {
	r.GET("/health", healthCheck)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
	r.GET("/ready", readyCheck)

	if uploadsDir != "" {
		r.Static("/uploads", uploadsDir)
	}

	if vih != nil {
		internalGroup := r.Group("/internal")
		internalGroup.Use(appmw.RequireInternalToken(internalToken))
		{
			// Task 02 — stats
			internalGroup.GET("/vendors/stats", vih.GetVendorStats)
			internalGroup.GET("/vendors/pending-count", vih.GetVendorPendingCount)

			// Task 04 — vendor management
			internalGroup.GET("/vendors", vih.ListVendors)
			internalGroup.GET("/vendors/:id/check-active", vih.CheckVendorActive)
			internalGroup.GET("/vendors/:id/full", vih.GetVendorFull)
			internalGroup.GET("/vendors/:id/documents", vih.GetVendorDocuments)
			internalGroup.POST("/vendors/:id/approve", vih.ApproveVendor)
			internalGroup.POST("/vendors/:id/reject", vih.RejectVendor)
			internalGroup.POST("/vendors/:id/suspend", vih.SuspendVendor)
			internalGroup.POST("/vendors/:id/activate", vih.ActivateVendor)
			internalGroup.PUT("/vendors/:id/commission", vih.UpdateCommission)

			// Task 08 — vendor performance report
			// NOTE: /vendors/performance must be registered before /vendors/:id/* to
			// prevent Gin routing ambiguity ("performance" vs UUID path param).
			internalGroup.GET("/vendors/performance", vih.GetVendorPerformance)
		}
	}

	if vh == nil {
		return
	}

	auth := appmw.RequireAuth(jwtSecret)
	optionalAuth := appmw.OptionalAuth(jwtSecret)

	// Invitation accept — any authenticated user (no role gate; handler validates email match)
	api := r.Group("/api/v1")
	{
		api.POST("/invitations/:token/accept", auth, vh.PostAcceptInvitation)
	}

	v1 := r.Group("/api/v1/vendors")
	{
		// --- Public reads (no auth required) ---
		v1.GET("", vh.ListVendors)

		// Optional auth: handler reads user_id from context (set by OptionalAuth) to show/hide sensitive fields
		v1.GET("/slug/:slug", optionalAuth, vh.GetVendorBySlug)
		v1.GET("/:id", optionalAuth, vh.GetVendorByID)

		// --- Vendor-only endpoints ---
		v1.POST("", auth, appmw.RequireRole("vendor"), vh.CreateVendor)

		// Authenticated (vendor or team member — handler enforces team membership)
		v1.PUT("/:id", auth, vh.PutVendor)
		v1.POST("/:id/logo", auth, vh.PostLogo)
		v1.POST("/:id/banner", auth, vh.PostBanner)
		v1.GET("/:id/dashboard", auth, vh.GetVendorDashboard)

		// Bank accounts — authenticated; handler enforces vendor team membership
		v1.GET("/:id/bank-accounts", auth, vh.GetBankAccounts)
		v1.POST("/:id/bank-accounts", auth, vh.PostBankAccount)
		v1.PUT("/:id/bank-accounts/:accountId/primary", auth, vh.PutBankAccountPrimary)
		v1.PUT("/:id/bank-accounts/:accountId", auth, vh.PutBankAccount)
		v1.DELETE("/:id/bank-accounts/:accountId", auth, vh.DeleteBankAccount)

		// Settings — authenticated; handler enforces vendor team membership
		v1.GET("/:id/settings", auth, vh.GetVendorSettings)
		v1.PUT("/:id/settings/:key", auth, vh.PutVendorSetting)

		// Team management — authenticated; handler enforces owner/admin role within vendor
		v1.GET("/:id/users", auth, vh.GetTeamMembers)
		v1.POST("/:id/invitations", auth, vh.PostTeamInvitation)
		v1.PUT("/:id/users/:userId", auth, vh.PutTeamMember)
		v1.DELETE("/:id/users/:userId", auth, vh.DeleteTeamMember)

		// --- Admin-only endpoints ---
		v1.PUT("/:id/status", auth, appmw.RequireRole("admin"), vh.PutVendorStatus)
	}
}

// healthCheck godoc
// @Summary      Health check
// @Description  Memeriksa apakah service berjalan
// @Tags         System
// @Produce      json
// @Success      200  {object}  dto.HealthResponse
// @Router       /health [get]
func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, dto.HealthResponse{Status: "ok"})
}

// readyCheck godoc
// @Summary      Readiness check
// @Description  Memeriksa apakah service siap menerima traffic
// @Tags         System
// @Produce      json
// @Success      200  {object}  dto.HealthResponse
// @Router       /ready [get]
func readyCheck(c *gin.Context) {
	c.JSON(http.StatusOK, dto.HealthResponse{Status: "ready"})
}
