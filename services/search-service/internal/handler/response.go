package handler

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Meta struct {
	RequestID string    `json:"request_id"`
	Timestamp time.Time `json:"timestamp"`
}

func SuccessResponse(c *gin.Context, status int, message string, data interface{}) {
	reqID := c.GetString("request_id")
	if reqID == "" {
		reqID = uuid.Must(uuid.NewV7()).String()
	}
	c.JSON(status, gin.H{
		"success": true,
		"message": message,
		"data":    data,
		"meta": Meta{
			RequestID: reqID,
			Timestamp: time.Now().UTC(),
		},
	})
}

func ErrorResponse(c *gin.Context, status int, code, message string) {
	reqID := c.GetString("request_id")
	if reqID == "" {
		reqID = uuid.Must(uuid.NewV7()).String()
	}
	c.JSON(status, gin.H{
		"success": false,
		"error": gin.H{
			"code":    code,
			"message": message,
		},
		"meta": Meta{
			RequestID: reqID,
			Timestamp: time.Now().UTC(),
		},
	})
}
