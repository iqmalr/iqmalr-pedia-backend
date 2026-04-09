package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	appresponse "github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/response"
)

const (
	idempotencyKeyPrefix = "idempotency:"
	idempotencyTTL       = 24 * time.Hour
	idempotencyMaxKeyLen = 256
)

// cachedResponse is the shape stored in Redis for an idempotent response.
type cachedResponse struct {
	StatusCode int             `json:"status_code"`
	Body       json.RawMessage `json:"body"`
}

// responseRecorder wraps gin.ResponseWriter to capture status code and body.
type responseRecorder struct {
	gin.ResponseWriter
	statusCode int
	body       bytes.Buffer
}

func (r *responseRecorder) WriteHeader(code int) {
	r.statusCode = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}

// Idempotency returns a middleware that prevents duplicate mutations on
// payment-critical POST endpoints using the X-Idempotency-Key header.
//
// Behaviour:
//   - Header absent: middleware is a no-op; the request proceeds normally.
//   - Header present + cache hit: the previously cached status code and body
//     are replayed immediately without invoking the handler.
//   - Header present + cache miss: the handler runs; the response is captured
//     and stored in Redis under "idempotency:{key}" with a 24-hour TTL.
//
// The key value is trimmed and limited to 256 characters to prevent Redis key
// abuse. An invalid (empty after trim) key is rejected with 400.
func Idempotency(rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		rawKey := c.GetHeader("X-Idempotency-Key")
		if rawKey == "" {
			// Header not present — idempotency is opt-in; proceed normally.
			c.Next()
			return
		}

		key := strings.TrimSpace(rawKey)
		if key == "" {
			appresponse.Error(c, http.StatusBadRequest, "INVALID_IDEMPOTENCY_KEY",
				"X-Idempotency-Key must not be blank", nil)
			c.Abort()
			return
		}
		if len(key) > idempotencyMaxKeyLen {
			appresponse.Error(c, http.StatusBadRequest, "INVALID_IDEMPOTENCY_KEY",
				"X-Idempotency-Key exceeds maximum length of 256 characters", nil)
			c.Abort()
			return
		}

		redisKey := idempotencyKeyPrefix + key
		ctx := context.Background()

		// Check for a cached response.
		val, err := rdb.Get(ctx, redisKey).Bytes()
		if err == nil {
			// Cache hit: replay the stored response.
			var cached cachedResponse
			if jsonErr := json.Unmarshal(val, &cached); jsonErr == nil {
				c.Header("X-Idempotent-Replayed", "true")
				c.Data(cached.StatusCode, "application/json; charset=utf-8", cached.Body)
				c.Abort()
				return
			}
			// Corrupted cache entry — fall through and re-execute the handler.
		}
		// Ignore redis.Nil (key not found) and other transient Redis errors:
		// on any Redis failure we fail-open and let the request proceed.

		// Wrap the writer to capture the response.
		rec := &responseRecorder{
			ResponseWriter: c.Writer,
			statusCode:     http.StatusOK,
		}
		c.Writer = rec
		c.Next()

		// Only cache responses for successful (2xx) or standard client-error
		// (4xx) outcomes. Do not cache 5xx so that transient server errors are
		// not replayed as permanent failures.
		if rec.statusCode >= 200 && rec.statusCode < 500 {
			entry := cachedResponse{
				StatusCode: rec.statusCode,
				Body:       json.RawMessage(rec.body.Bytes()),
			}
			data, marshalErr := json.Marshal(entry)
			if marshalErr == nil {
				// Best-effort SET; a Redis failure here must not affect the
				// already-sent response.
				_ = rdb.Set(ctx, redisKey, data, idempotencyTTL).Err()
			}
		}
	}
}
