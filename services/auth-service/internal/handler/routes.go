package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, authHandler *AuthHandler) {
	r.GET("/health", healthCheck)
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
		}
	}
}

func notImplemented(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"error": "not implemented"})
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func readinessCheck(_ interface{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	}
}
