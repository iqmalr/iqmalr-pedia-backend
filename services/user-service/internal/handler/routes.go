package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	appmw "github.com/iqmalr/iqmalr-pedia/user-service/pkg/middleware"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func RegisterRoutes(r *gin.Engine, uh *UserHandler, internalServiceSecret string, internalAPIToken string, uih *UserInternalHandler) {
	r.GET("/swagger/users/*any", ginSwagger.WrapHandler(swaggerfiles.Handler,
		ginSwagger.URL("/swagger/users/doc.json"),
	))
	r.GET("/health", healthCheck)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
	r.GET("/ready", readyCheck)

	if uh != nil {
		internal := r.Group("/internal")
		internal.Use(InternalServiceAuth(internalServiceSecret))
		internal.GET("/users/email/:email", uh.InternalGetUserByEmail)

		if uih != nil {
			statsGroup := r.Group("/internal")
			statsGroup.Use(appmw.RequireInternalToken(internalAPIToken))
			statsGroup.GET("/users/stats", uih.GetUserStats)
			// Task 08 — cohort analytics for admin report
			// NOTE: /users/cohort must appear before /users/:id/* to avoid routing ambiguity.
			statsGroup.GET("/users/cohort", uih.GetUserCohort)
			// Admin user-management endpoints (M6 task 03)
			statsGroup.GET("/users", uih.ListUsers)
			statsGroup.GET("/users/:id/check-active", uih.CheckActiveUser)
			statsGroup.GET("/users/:id/full", uih.GetUserFull)
			statsGroup.POST("/users/:id/ban", uih.BanUser)
			statsGroup.POST("/users/:id/unban", uih.UnbanUser)
			statsGroup.PUT("/users/:id", uih.UpdateUser)
		}

		v1 := r.Group("/api/v1/users")
		{
			v1.GET("/me", uh.GetMe)
			v1.PUT("/me", uh.PutMe)
			v1.PUT("/me/password", uh.ChangePassword)
			v1.GET("/:id", uh.GetByID)
			v1.PUT("/:id", uh.PutByID)
			// Addresses
			v1.GET("/me/addresses", uh.ListAddresses)
			v1.POST("/me/addresses", uh.CreateAddress)
			v1.GET("/me/addresses/:id", uh.GetAddress)
			v1.PUT("/me/addresses/:id", uh.UpdateAddress)
			v1.DELETE("/me/addresses/:id", uh.DeleteAddress)
			v1.PUT("/me/addresses/:id/default", uh.SetDefaultAddress)
			// Wishlists
			v1.GET("/me/wishlists", uh.ListWishlist)
			v1.POST("/me/wishlists", uh.AddToWishlist)
			v1.DELETE("/me/wishlists/:id", uh.RemoveFromWishlist)
			// Preferences
			v1.GET("/me/preferences", uh.GetPreferences)
			v1.PUT("/me/preferences", uh.UpdatePreferences)
		}
	}
}

// healthCheck godoc
// @Summary      Health check
// @Description  Memeriksa apakah service berjalan
// @Tags         System
// @Produce      json
// @Success      200  {object}  map[string]string
// @Router       /health [get]
func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// readyCheck godoc
// @Summary      Readiness check
// @Description  Memeriksa apakah service siap menerima traffic
// @Tags         System
// @Produce      json
// @Success      200  {object}  map[string]string
// @Router       /ready [get]
func readyCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}
