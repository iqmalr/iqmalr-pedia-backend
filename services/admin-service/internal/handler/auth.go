package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/service"
)

type AuthHandler struct {
	authSvc service.AuthServiceInterface
}

func NewAuthHandler(authSvc service.AuthServiceInterface) *AuthHandler {
	return &AuthHandler{authSvc: authSvc}
}

// Login godoc
// @Summary      Admin login
// @Description  Login with email and password, get JWT token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.LoginRequest  true  "Login credentials"
// @Success      200      {object}  dto.LoginResponse "Login successful"
// @Failure      400      {object}  dto.SwaggerErrorResponse  "Validation failed"
// @Failure      401      {object}  dto.SwaggerErrorResponse  "Invalid credentials"
// @Failure      500      {object}  dto.SwaggerErrorResponse  "Server error"
// @Router       /admin/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), validationDetails(err))
		return
	}

	loginResp, err := h.authSvc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			ErrorResponse(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password", nil)
			return
		}
		if errors.Is(err, service.ErrAdminNotActive) {
			ErrorResponse(c, http.StatusForbidden, "ADMIN_INACTIVE", "Admin account is inactive", nil)
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "LOGIN_ERROR", "Login failed", nil)
		return
	}

	SuccessResponse(c, http.StatusOK, "Login successful", loginResp)
}
