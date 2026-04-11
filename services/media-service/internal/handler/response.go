package handler

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Meta carries request tracing metadata attached to every response envelope.
type Meta struct {
	RequestID string    `json:"request_id"`
	Timestamp time.Time `json:"timestamp"`
}

// SuccessResponse writes a uniform success envelope.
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

// ErrorResponse writes a uniform error envelope. Internal error details are
// never included — only a safe code and message are sent to the client.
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
