package handler

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/repository"
	"gorm.io/gorm"
)

// userStatsProvider is the minimal interface the internal handler needs from ProfileRepository.
type userStatsProvider interface {
	GetStats(ctx context.Context, from, to time.Time) (repository.UserStatsResult, error)
	GetCohort(ctx context.Context, from, to time.Time) (*repository.CohortResult, error)
}

// userAdminProvider is the interface for admin user-management operations.
type userAdminProvider interface {
	CheckActive(ctx context.Context, id uuid.UUID) (status string, found bool, err error)
	ListWithFilters(ctx context.Context, f repository.ListUsersFilter) ([]domain.Profile, int64, error)
	GetFullProfile(ctx context.Context, id uuid.UUID) (*repository.FullUserProfile, error)
	Ban(ctx context.Context, id uuid.UUID, reason string) error
	Unban(ctx context.Context, id uuid.UUID) error
	UpdatePartial(ctx context.Context, id uuid.UUID, fields map[string]interface{}) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Profile, error)
}

// UserInternalHandler exposes aggregate stats and admin management endpoints for internal consumption.
type UserInternalHandler struct {
	profileRepo userStatsProvider
	adminRepo   userAdminProvider
}

// NewUserInternalHandler constructs a UserInternalHandler.
// profileRepo satisfies both userStatsProvider and userAdminProvider (it is *repository.ProfileRepository).
func NewUserInternalHandler(profileRepo interface {
	userStatsProvider
	userAdminProvider
}) *UserInternalHandler {
	return &UserInternalHandler{profileRepo: profileRepo, adminRepo: profileRepo}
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

// CheckActiveUser godoc
// GET /internal/users/:id/check-active
// Returns the user's id, is_active flag, and status string.
// Returns 404 if the user is not found.
// This endpoint is called by auth-service on every login — keep it fast.
func (h *UserInternalHandler) CheckActiveUser(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	status, found, err := h.adminRepo.CheckActive(c.Request.Context(), id)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to check user status")
		return
	}
	if !found {
		// Profile not yet created (new registration, event not yet consumed).
		// Auth-service already verified the user exists in auth_db, so treat
		// as active to avoid blocking login for newly registered users.
		SuccessResponse(c, http.StatusOK, "ok", gin.H{
			"user_id":   id,
			"is_active": true,
			"status":    "active",
		})
		return
	}

	SuccessResponse(c, http.StatusOK, "ok", gin.H{
		"user_id":   id,
		"is_active": status == "active",
		"status":    status,
	})
}

// ListUsers godoc
// GET /internal/users?page=1&limit=50&search=...&role=...&status=...&sort=created_at&order=asc
// Returns a paginated list of users. order_count is NOT joined here (admin-service fetches it separately).
func (h *UserInternalHandler) ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	if page <= 0 {
		page = 1
	}

	f := repository.ListUsersFilter{
		Page:   page,
		Limit:  limit,
		Search: strings.TrimSpace(c.Query("search")),
		Role:   strings.TrimSpace(c.Query("role")),
		Status: strings.TrimSpace(c.Query("status")),
		Sort:   strings.TrimSpace(c.Query("sort")),
		Order:  strings.TrimSpace(c.Query("order")),
	}

	profiles, total, err := h.adminRepo.ListWithFilters(c.Request.Context(), f)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list users")
		return
	}

	type listItem struct {
		ID           uuid.UUID  `json:"id"`
		Name         *string    `json:"name"`
		Email        *string    `json:"email"`
		Role         string     `json:"role"`
		Status       string     `json:"status"`
		RegisteredAt time.Time  `json:"registered_at"`
		LastActiveAt *time.Time `json:"last_active_at"`
	}

	items := make([]listItem, 0, len(profiles))
	for _, p := range profiles {
		items = append(items, listItem{
			ID:           p.ID,
			Name:         p.FullName,
			Email:        p.Email,
			Role:         p.Role,
			Status:       p.Status,
			RegisteredAt: p.CreatedAt,
			LastActiveAt: p.LastLoginAt,
		})
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if totalPages < 1 {
		totalPages = 1
	}

	SuccessResponse(c, http.StatusOK, "ok", gin.H{
		"data": items,
		"pagination": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": totalPages,
		},
	})
}

// GetUserFull godoc
// GET /internal/users/:id/full
// Returns full profile + addresses. activity_log is always an empty array (no table yet).
func (h *UserInternalHandler) GetUserFull(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	full, err := h.adminRepo.GetFullProfile(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "user not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch user profile")
		return
	}

	SuccessResponse(c, http.StatusOK, "ok", full)
}

// BanUser godoc
// POST /internal/users/:id/ban
// Body: { "reason": "..." }
// Idempotent: if the user is already banned, returns 200 with current state.
func (h *UserInternalHandler) BanUser(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	var body struct {
		Reason string `json:"reason" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "reason is required")
		return
	}

	if err := h.adminRepo.Ban(c.Request.Context(), id, body.Reason); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "user not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to ban user")
		return
	}

	p, err := h.adminRepo.GetByID(c.Request.Context(), id)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch updated user")
		return
	}

	SuccessResponse(c, http.StatusOK, "user banned", gin.H{
		"id":            p.ID,
		"status":        p.Status,
		"banned_at":     p.BannedAt,
		"banned_reason": p.BannedReason,
	})
}

// UnbanUser godoc
// POST /internal/users/:id/unban
// Idempotent: if the user is already active, returns 200 with current state.
func (h *UserInternalHandler) UnbanUser(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	if err := h.adminRepo.Unban(c.Request.Context(), id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "user not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to unban user")
		return
	}

	p, err := h.adminRepo.GetByID(c.Request.Context(), id)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch updated user")
		return
	}

	SuccessResponse(c, http.StatusOK, "user unbanned", gin.H{
		"id":            p.ID,
		"status":        p.Status,
		"banned_at":     p.BannedAt,
		"banned_reason": p.BannedReason,
	})
}

// UpdateUser godoc
// PUT /internal/users/:id
// Body: { "name"?, "phone"?, "role"? }  — only provided fields are updated.
func (h *UserInternalHandler) UpdateUser(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	// Use a map decode so we only update keys that are actually present in the JSON body.
	var raw map[string]interface{}
	if err := c.ShouldBindJSON(&raw); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	fields := make(map[string]interface{})
	if v, ok := raw["name"]; ok {
		fields["full_name"] = v
	}
	if v, ok := raw["phone"]; ok {
		fields["phone"] = v
	}
	if v, ok := raw["role"]; ok {
		fields["role"] = v
	}

	if len(fields) == 0 {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "at least one of name, phone, or role must be provided")
		return
	}

	if err := h.adminRepo.UpdatePartial(c.Request.Context(), id, fields); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "user not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update user")
		return
	}

	p, err := h.adminRepo.GetByID(c.Request.Context(), id)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch updated user")
		return
	}

	SuccessResponse(c, http.StatusOK, "user updated", gin.H{
		"id":     p.ID,
		"name":   p.FullName,
		"phone":  p.Phone,
		"role":   p.Role,
		"status": p.Status,
	})
}

// GetUserCohort godoc
// GET /internal/users/cohort?from=RFC3339&to=RFC3339
//
// Returns:
//   - registration_series: day-by-day new signups within [from, to)
//   - active_users: DAU/WAU (both 7-day window), MAU (30-day window), based on last_login_at at query time
//   - acquisition_channels: stub — no referrer column yet; returns [{channel:"direct", count:all_users}]
//   - signup_months: per-user signup month for the 6 months ending at `to` — consumed by admin-service
//     for cohort retention matrix enrichment
func (h *UserInternalHandler) GetUserCohort(c *gin.Context) {
	from, ok := parseInternalTimeParam(c, "from")
	if !ok {
		return
	}
	to, ok := parseInternalTimeParam(c, "to")
	if !ok {
		return
	}
	if !to.After(from) {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_PARAM", "'to' must be after 'from'")
		return
	}

	result, err := h.profileRepo.GetCohort(c.Request.Context(), from, to)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch user cohort")
		return
	}

	SuccessResponse(c, http.StatusOK, "ok", result)
}

// parseUUIDParam parses a named Gin path parameter as a UUID; aborts with 400 on failure.
func parseUUIDParam(c *gin.Context, param string) (uuid.UUID, bool) {
	raw := c.Param(param)
	id, err := uuid.Parse(raw)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid "+param+" (must be UUID)")
		return uuid.Nil, false
	}
	return id, true
}
