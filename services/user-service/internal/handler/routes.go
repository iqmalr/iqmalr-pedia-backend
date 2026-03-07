package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, uh *UserHandler) {
	r.GET("/health", healthCheck)
	r.GET("/ready", readyCheck)

	if uh != nil {
		v1 := r.Group("/api/v1/users")
		{
			v1.GET("/me", uh.GetMe)
			v1.PUT("/me", uh.PutMe)
			v1.GET("/:id", uh.GetByID)
			v1.PUT("/:id", uh.PutByID)
			// Addresses (must be before /:id to avoid "me" being captured)
			v1.GET("/me/addresses", uh.ListAddresses)
			v1.POST("/me/addresses", uh.CreateAddress)
			v1.GET("/me/addresses/:id", uh.GetAddress)
			v1.PUT("/me/addresses/:id", uh.UpdateAddress)
			v1.DELETE("/me/addresses/:id", uh.DeleteAddress)
		}
	}
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func readyCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}
