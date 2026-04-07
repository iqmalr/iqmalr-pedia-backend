package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/repository"
)

// userStatsProvider is the minimal interface the internal handler needs from ProfileRepository.
type userStatsProvider interface {
	GetStats(ctx context.Context, from, to time.Time) (repository.UserStatsResult, error)
}

// UserInternalHandler exposes aggregate stats endpoints for admin-service consumption.
type UserInternalHandler struct {
	profileRepo userStatsProvider
}

// NewUserInternalHandler constructs a UserInternalHandler.
func NewUserInternalHandler(profileRepo userStatsProvider) *UserInternalHandler {
	return &UserInternalHandler{profileRepo: profileRepo}
}

// parseInternalTimeParam parses a query parameter as RFC3339; aborts with 400 on failure.
func parseInternalTimeParam(c *gin.Context, param string) (time.Time, bool) {
	raw := strings.TrimSpace(c.Query(param))
	if raw == "" {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_PARAM", "query param '"+param+"' is required (RFC3339)")
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_PARAM", "query param '"+param+"' must be RFC3339 (e.g. 2024-01-01T00:00:00Z)")
		return time.Time{}, false
	}
	return t, true
}

// GetUserStats godoc
// GET /internal/users/stats?from=RFC3339&to=RFC3339
func (h *UserInternalHandler) GetUserStats(c *gin.Context) {
	from, ok := parseInternalTimeParam(c, "from")
	if !ok {
		return
	}
	to, ok := parseInternalTimeParam(c, "to")
	if !ok {
		return
	}

	stats, err := h.profileRepo.GetStats(c.Request.Context(), from, to)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch user stats")
		return
	}

	SuccessResponse(c, http.StatusOK, "ok", gin.H{
		"total_users":  stats.TotalUsers,
		"new_users":    stats.NewUsers,
		"active_users": stats.ActiveUsers,
	})
}
