package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/user-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia/user-service/pkg/jwt"
)

type UserHandler struct {
	svc       *service.UserService
	jwtSecret []byte
}

func NewUserHandler(svc *service.UserService, jwtSecret string) *UserHandler {
	return &UserHandler{svc: svc, jwtSecret: []byte(jwtSecret)}
}

// userIDFromBearer extracts and validates Bearer token, returns user ID or error.
func (h *UserHandler) userIDFromBearer(c *gin.Context) (uuid.UUID, bool) {
	auth := c.GetHeader("Authorization")
	if auth == "" {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return uuid.Nil, false
	}
	parts := strings.SplitN(auth, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid authorization header")
		return uuid.Nil, false
	}
	sub, err := jwt.ValidateAccessToken(parts[1], h.jwtSecret)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "TOKEN_EXPIRED", "Invalid or expired token")
		return uuid.Nil, false
	}
	id, err := uuid.Parse(sub)
	if err != nil {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
		return uuid.Nil, false
	}
	return id, true
}

// GetMe returns the current user's profile (GET /users/me).
func (h *UserHandler) GetMe(c *gin.Context) {
	userID, ok := h.userIDFromBearer(c)
	if !ok {
		return
	}
	profile, err := h.svc.GetMe(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "Profile not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Profile retrieved successfully", profile)
}

// GetByID returns a user profile by ID (GET /users/:id).
func (h *UserHandler) GetByID(c *gin.Context) {
	if _, ok := h.userIDFromBearer(c); !ok {
		return
	}
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid user ID")
		return
	}
	profile, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			ErrorResponse(c, http.StatusNotFound, "NOT_FOUND", "Profile not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Profile retrieved successfully", profile)
}

// PutByID updates a user profile (PUT /users/:id). Caller must own the profile.
func (h *UserHandler) PutByID(c *gin.Context) {
	userID, ok := h.userIDFromBearer(c)
	if !ok {
		return
	}
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid user ID")
		return
	}
	if id != userID {
		ErrorResponse(c, http.StatusForbidden, "FORBIDDEN", "You can only update your own profile")
		return
	}
	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	profile, err := h.svc.Update(c.Request.Context(), id, req.FullName, req.AvatarURL, req.Email)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Profile updated successfully", profile)
}
