package handler

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Meta holds request-level metadata included in every response envelope.
type Meta struct {
	RequestID string    `json:"request_id"`
	Timestamp time.Time `json:"timestamp"`
}

// SuccessResponse writes a JSON envelope with success=true and the provided data.
func SuccessResponse(c *gin.Context, status int, message string, data interface{}) {
	reqID := c.GetString("request_id")
	if reqID == "" {
		reqID = uuid.New().String()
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

// ErrorResponse writes a JSON envelope with success=false and a structured error object.
func ErrorResponse(c *gin.Context, status int, code, message string) {
	reqID := c.GetString("request_id")
	if reqID == "" {
		reqID = uuid.New().String()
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
