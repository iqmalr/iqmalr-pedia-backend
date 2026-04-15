package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/dto"
	appmw "github.com/iqmalr/iqmalr-pedia/vendor-service/pkg/middleware"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func RegisterRoutes(r *gin.Engine, vh *VendorHandler, uploadsDir string, vih *VendorInternalHandler, internalToken string) {
	r.GET("/health", healthCheck)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
	r.GET("/ready", readyCheck)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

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

	api := r.Group("/api/v1")
	{
		api.POST("/invitations/:token/accept", vh.PostAcceptInvitation)
	}

	v1 := r.Group("/api/v1/vendors")
	{
		v1.GET("", vh.ListVendors)
		v1.POST("", vh.CreateVendor)
		v1.GET("/slug/:slug", vh.GetVendorBySlug)
		v1.POST("/:id/logo", vh.PostLogo)
		v1.POST("/:id/banner", vh.PostBanner)
		v1.PUT("/:id/status", vh.PutVendorStatus)
		v1.PUT("/:id", vh.PutVendor)
		v1.GET("/:id/dashboard", vh.GetVendorDashboard)
		v1.GET("/:id/bank-accounts", vh.GetBankAccounts)
		v1.POST("/:id/bank-accounts", vh.PostBankAccount)
		v1.PUT("/:id/bank-accounts/:accountId/primary", vh.PutBankAccountPrimary)
		v1.PUT("/:id/bank-accounts/:accountId", vh.PutBankAccount)
		v1.DELETE("/:id/bank-accounts/:accountId", vh.DeleteBankAccount)
		v1.GET("/:id/settings", vh.GetVendorSettings)
		v1.PUT("/:id/settings/:key", vh.PutVendorSetting)
		v1.GET("/:id/users", vh.GetTeamMembers)
		v1.POST("/:id/invitations", vh.PostTeamInvitation)
		v1.PUT("/:id/users/:userId", vh.PutTeamMember)
		v1.DELETE("/:id/users/:userId", vh.DeleteTeamMember)
		v1.GET("/:id", vh.GetVendorByID)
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
