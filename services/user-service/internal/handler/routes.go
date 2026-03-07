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
			v1.GET("/:id", uh.GetByID)
			v1.PUT("/:id", uh.PutByID)
		}
	}
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func readyCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}
