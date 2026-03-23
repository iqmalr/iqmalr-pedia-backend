package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, vh *VendorHandler, uploadsDir string) {
	r.GET("/health", healthCheck)
	r.GET("/ready", readyCheck)

	if uploadsDir != "" {
		r.Static("/uploads", uploadsDir)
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

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func readyCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}
