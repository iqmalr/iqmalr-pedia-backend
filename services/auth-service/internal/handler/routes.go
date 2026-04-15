package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func RegisterRoutes(r *gin.Engine, authHandler *AuthHandler) {
	r.GET("/swagger/auth/*any", ginSwagger.WrapHandler(swaggerfiles.Handler,
		ginSwagger.URL("/swagger/auth/doc.json"),
	))
	r.GET("/health", healthCheck)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
	r.GET("/ready", readinessCheck(nil))

	v1 := r.Group("/api/v1/auth")
	{
		if authHandler != nil {
			v1.POST("/register", authHandler.Register)
			v1.POST("/login", authHandler.Login)
			v1.POST("/logout", authHandler.Logout)
			v1.POST("/refresh", authHandler.Refresh)
			v1.POST("/forgot-password", authHandler.ForgotPassword)
			v1.POST("/reset-password", authHandler.ResetPassword)
			v1.POST("/verify-email", authHandler.VerifyEmail)
			v1.POST("/resend-verification", authHandler.ResendVerification)
			v1.GET("/me", authHandler.Me)
			v1.GET("/google", authHandler.GoogleInit)
			v1.GET("/google/callback", authHandler.GoogleCallback)
		} else {
			v1.POST("/register", notImplemented)
			v1.POST("/login", notImplemented)
			v1.POST("/logout", notImplemented)
			v1.POST("/refresh", notImplemented)
			v1.POST("/forgot-password", notImplemented)
			v1.POST("/reset-password", notImplemented)
			v1.POST("/verify-email", notImplemented)
			v1.POST("/resend-verification", notImplemented)
			v1.GET("/me", notImplemented)
			v1.GET("/google", notImplemented)
			v1.GET("/google/callback", notImplemented)
		}
	}
}

func notImplemented(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"error": "not implemented"})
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

// readinessCheck godoc
// @Summary      Readiness check
// @Description  Memeriksa apakah service siap menerima traffic
// @Tags         System
// @Produce      json
// @Success      200  {object}  map[string]string
// @Router       /ready [get]
func readinessCheck(_ interface{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	}
}
