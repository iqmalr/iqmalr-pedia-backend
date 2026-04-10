package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/auth-service/config"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/event"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia/auth-service/pkg/jwt"
	"github.com/iqmalr/iqmalr-pedia/auth-service/pkg/password"
	"gorm.io/gorm"
	"go.uber.org/zap"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// noopUserClientForHandler satisfies client.UserStatusChecker for handler tests
// that are not testing ban-check behaviour.
type noopUserClientForHandler struct{}

func (n *noopUserClientForHandler) CheckActive(_ context.Context, _ string) (bool, string, error) {
	return true, "active", nil
}

// Ensure the type satisfies the interface at compile time.
var _ client.UserStatusChecker = (*noopUserClientForHandler)(nil)

// newSvcForHandler builds an AuthService with a no-op user client and nop logger,
// keeping handler test call sites compact.
func newSvcForHandler(
	userRepo service.UserRepository,
	refreshRepo service.RefreshTokenRepository,
	evRepo service.EmailVerificationRepository,
	jwtMgr service.JWTManager,
) *service.AuthService {
	return service.NewAuthService(userRepo, refreshRepo, evRepo, jwtMgr, &noopUserClientForHandler{}, &event.NoopPublisher{}, zap.NewNop())
}

func setupRouterWithHandler(t *testing.T, authSvc *service.AuthService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	cfg := &config.Config{}
	h := NewAuthHandler(authSvc, cfg)
	r.POST("/register", h.Register)
	r.POST("/login", h.Login)
	r.POST("/refresh", h.Refresh)
	r.POST("/logout", h.Logout)
	r.POST("/forgot-password", h.ForgotPassword)
	r.POST("/reset-password", h.ResetPassword)
	r.POST("/verify-email", h.VerifyEmail)
	r.POST("/resend-verification", h.ResendVerification)
	r.GET("/me", h.Me)
	return r
}

func TestAuthHandler_Register_Success(t *testing.T) {
	userRepo := &mockUserRepoForHandler{getByEmailErr: gorm.ErrRecordNotFound}
	refreshRepo := &mockRefreshRepoForHandler{}
	jwtMgr := &mockJWTForHandler{}
	evRepo := &mockEvRepoForHandler{}
	svc := newSvcForHandler(userRepo, refreshRepo, evRepo, jwtMgr)
	r := setupRouterWithHandler(t, svc)

	body := map[string]interface{}{
		"email":            "newuser@example.com",
		"password":         "password123",
		"confirm_password": "password123",
		"full_name":        "New User",
		"role":             "customer",
	}
	bodyBytes, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.True(t, resp["success"].(bool))
	assert.Contains(t, resp["message"], "Registration successful")
	data := resp["data"].(map[string]interface{})
	user := data["user"].(map[string]interface{})
	assert.Equal(t, "newuser@example.com", user["email"])
}

func TestAuthHandler_Register_InvalidJSON(t *testing.T) {
	evRepo := &mockEvRepoForHandler{}
	svc := newSvcForHandler(&mockUserRepoForHandler{}, &mockRefreshRepoForHandler{}, evRepo, &mockJWTForHandler{})
	r := setupRouterWithHandler(t, svc)

	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.False(t, resp["success"].(bool))
	assert.Equal(t, "VALIDATION_ERROR", resp["error"].(map[string]interface{})["code"])
}

func TestAuthHandler_Register_EmailExists(t *testing.T) {
	existing := &domain.User{ID: uuid.Must(uuid.NewV7()), Email: "exists@example.com"}
	userRepo := &mockUserRepoForHandler{getByEmailUser: existing}
	evRepo := &mockEvRepoForHandler{}
	svc := newSvcForHandler(userRepo, &mockRefreshRepoForHandler{}, evRepo, &mockJWTForHandler{})
	r := setupRouterWithHandler(t, svc)

	body := map[string]interface{}{
		"email":            "exists@example.com",
		"password":         "password123",
		"confirm_password": "password123",
		"full_name":        "Existing User",
		"role":             "customer",
	}
	bodyBytes, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.False(t, resp["success"].(bool))
	assert.Equal(t, "CONFLICT", resp["error"].(map[string]interface{})["code"])
}

func TestAuthHandler_Login_Success(t *testing.T) {
	hashed, err := password.Hash("password123")
	require.NoError(t, err)
	user := &domain.User{
		ID: uuid.Must(uuid.NewV7()), Email: "user@example.com",
		PasswordHash: hashed, Role: domain.RoleCustomer, IsActive: true,
	}
	userRepo := &mockUserRepoForHandler{getByEmailUser: user}
	evRepo := &mockEvRepoForHandler{}
	svc := newSvcForHandler(userRepo, &mockRefreshRepoForHandler{}, evRepo, &mockJWTForHandler{})
	r := setupRouterWithHandler(t, svc)

	body := map[string]interface{}{"email": "user@example.com", "password": "password123"}
	bodyBytes, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.True(t, resp["success"].(bool))
	data := resp["data"].(map[string]interface{})
	assert.NotNil(t, data["tokens"])
	assert.NotNil(t, data["user"])
}

func TestAuthHandler_Login_InvalidCredentials(t *testing.T) {
	userRepo := &mockUserRepoForHandler{getByEmailErr: gorm.ErrRecordNotFound}
	evRepo := &mockEvRepoForHandler{}
	svc := newSvcForHandler(userRepo, &mockRefreshRepoForHandler{}, evRepo, &mockJWTForHandler{})
	r := setupRouterWithHandler(t, svc)

	body := map[string]interface{}{"email": "nobody@example.com", "password": "wrong"}
	bodyBytes, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.False(t, resp["success"].(bool))
	assert.Equal(t, "INVALID_CREDENTIALS", resp["error"].(map[string]interface{})["code"])
}

func TestAuthHandler_Refresh_Success(t *testing.T) {
	userID := uuid.Must(uuid.NewV7())
	user := &domain.User{ID: userID, Email: "user@example.com", Role: domain.RoleCustomer, IsActive: true}
	rt := &domain.RefreshToken{ID: uuid.Must(uuid.NewV7()), UserID: userID}
	refreshClaims := &jwt.RefreshClaims{}
	refreshClaims.Subject = userID.String()
	jwtMgr := &mockJWTForHandler{refreshClaims: refreshClaims}

	userRepo := &mockUserRepoForHandler{getByIDUser: user}
	refreshRepo := &mockRefreshRepoForHandler{getByHashToken: rt}
	evRepo := &mockEvRepoForHandler{}
	svc := newSvcForHandler(userRepo, refreshRepo, evRepo, jwtMgr)
	r := setupRouterWithHandler(t, svc)

	body := map[string]interface{}{"refresh_token": "valid-refresh-token"}
	bodyBytes, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/refresh", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.True(t, resp["success"].(bool))
	data := resp["data"].(map[string]interface{})
	assert.NotEmpty(t, data["access_token"])
	assert.NotEmpty(t, data["refresh_token"])
}

func TestAuthHandler_Refresh_InvalidToken(t *testing.T) {
	jwtMgr := &mockJWTForHandler{validateRefreshErr: errors.New("invalid")}
	evRepo := &mockEvRepoForHandler{}
	svc := newSvcForHandler(&mockUserRepoForHandler{}, &mockRefreshRepoForHandler{}, evRepo, jwtMgr)
	r := setupRouterWithHandler(t, svc)

	body := map[string]interface{}{"refresh_token": "bad-token"}
	bodyBytes, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/refresh", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "TOKEN_BLACKLISTED", resp["error"].(map[string]interface{})["code"])
}

func TestAuthHandler_Me_NoHeader(t *testing.T) {
	evRepo := &mockEvRepoForHandler{}
	svc := newSvcForHandler(&mockUserRepoForHandler{}, &mockRefreshRepoForHandler{}, evRepo, &mockJWTForHandler{})
	r := setupRouterWithHandler(t, svc)

	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "UNAUTHORIZED", resp["error"].(map[string]interface{})["code"])
}

func TestAuthHandler_Me_InvalidHeaderFormat(t *testing.T) {
	evRepo := &mockEvRepoForHandler{}
	svc := newSvcForHandler(&mockUserRepoForHandler{}, &mockRefreshRepoForHandler{}, evRepo, &mockJWTForHandler{})
	r := setupRouterWithHandler(t, svc)

	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "InvalidFormat")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthHandler_Me_Success(t *testing.T) {
	userID := uuid.Must(uuid.NewV7())
	user := &domain.User{ID: userID, Email: "user@example.com", Role: domain.RoleCustomer, IsActive: true}
	claims := &jwt.AccessClaims{}
	claims.Subject = userID.String()
	jwtMgr := &mockJWTForHandler{accessClaims: claims}
	userRepo := &mockUserRepoForHandler{getByIDUser: user}

	evRepo := &mockEvRepoForHandler{}
	svc := newSvcForHandler(userRepo, &mockRefreshRepoForHandler{}, evRepo, jwtMgr)
	r := setupRouterWithHandler(t, svc)

	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer any-token")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.True(t, resp["success"].(bool))
	data := resp["data"].(map[string]interface{})
	assert.NotNil(t, data["user"])
}

func TestAuthHandler_Logout(t *testing.T) {
	evRepo := &mockEvRepoForHandler{}
	svc := newSvcForHandler(&mockUserRepoForHandler{}, &mockRefreshRepoForHandler{}, evRepo, &mockJWTForHandler{})
	r := setupRouterWithHandler(t, svc)

	req := httptest.NewRequest(http.MethodPost, "/logout", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.True(t, resp["success"].(bool))
}

func TestAuthHandler_ForgotPassword(t *testing.T) {
	evRepo := &mockEvRepoForHandler{}
	svc := newSvcForHandler(&mockUserRepoForHandler{}, &mockRefreshRepoForHandler{}, evRepo, &mockJWTForHandler{})
	r := setupRouterWithHandler(t, svc)

	req := httptest.NewRequest(http.MethodPost, "/forgot-password", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAuthHandler_ResetPassword_NotImplemented(t *testing.T) {
	evRepo := &mockEvRepoForHandler{}
	svc := newSvcForHandler(&mockUserRepoForHandler{}, &mockRefreshRepoForHandler{}, evRepo, &mockJWTForHandler{})
	r := setupRouterWithHandler(t, svc)

	req := httptest.NewRequest(http.MethodPost, "/reset-password", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotImplemented, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "NOT_IMPLEMENTED", resp["error"].(map[string]interface{})["code"])
}

func TestAuthHandler_VerifyEmail_InvalidToken(t *testing.T) {
	evRepo := &mockEvRepoForHandler{getByHashErr: gorm.ErrRecordNotFound}
	svc := newSvcForHandler(&mockUserRepoForHandler{}, &mockRefreshRepoForHandler{}, evRepo, &mockJWTForHandler{})
	r := setupRouterWithHandler(t, svc)

	body := bytes.NewBufferString(`{"token":"invalid-token"}`)
	req := httptest.NewRequest(http.MethodPost, "/verify-email", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAuthHandler_ResendVerification(t *testing.T) {
	evRepo := &mockEvRepoForHandler{}
	userRepo := &mockUserRepoForHandler{getByEmailErr: gorm.ErrRecordNotFound}
	svc := newSvcForHandler(userRepo, &mockRefreshRepoForHandler{}, evRepo, &mockJWTForHandler{})
	r := setupRouterWithHandler(t, svc)

	body := bytes.NewBufferString(`{"email":"user@example.com"}`)
	req := httptest.NewRequest(http.MethodPost, "/resend-verification", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

// --- Mocks untuk handler test (implementasi interface service) ---

type mockUserRepoForHandler struct {
	createErr          error
	getByEmailUser     *domain.User
	getByEmailErr      error
	getByIDUser        *domain.User
	getByIDErr         error
	updateLastLoginErr error
}

func (m *mockUserRepoForHandler) Create(ctx context.Context, u *domain.User) error {
	return m.createErr
}

func (m *mockUserRepoForHandler) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	return m.getByEmailUser, m.getByEmailErr
}

func (m *mockUserRepoForHandler) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return m.getByIDUser, m.getByIDErr
}

func (m *mockUserRepoForHandler) UpdateLastLogin(ctx context.Context, id uuid.UUID) error {
	return m.updateLastLoginErr
}

func (m *mockUserRepoForHandler) GetByGoogleID(ctx context.Context, googleID string) (*domain.User, error) {
	return nil, gorm.ErrRecordNotFound
}

func (m *mockUserRepoForHandler) UpdateVerified(ctx context.Context, id uuid.UUID, verified bool) error {
	return nil
}

func (m *mockUserRepoForHandler) UpdateGoogleID(ctx context.Context, userID uuid.UUID, googleID string) error {
	return nil
}

type mockEvRepoForHandler struct {
	createErr       error
	getByHashToken *domain.EmailVerificationToken
	getByHashErr   error
}

func (m *mockEvRepoForHandler) Create(ctx context.Context, t *domain.EmailVerificationToken) error {
	return m.createErr
}

func (m *mockEvRepoForHandler) GetByTokenHash(ctx context.Context, tokenHash string) (*domain.EmailVerificationToken, error) {
	return m.getByHashToken, m.getByHashErr
}

func (m *mockEvRepoForHandler) MarkUsed(ctx context.Context, id uuid.UUID, ipAddress *string) error {
	return nil
}

func (m *mockEvRepoForHandler) DeleteByUserID(ctx context.Context, userID uuid.UUID) error {
	return nil
}

func (m *mockEvRepoForHandler) DeleteByID(ctx context.Context, id uuid.UUID) error {
	return nil
}

type mockRefreshRepoForHandler struct {
	createErr      error
	getByHashToken *domain.RefreshToken
	getByHashErr   error
	revokeErr      error
}

func (m *mockRefreshRepoForHandler) Create(ctx context.Context, rt *domain.RefreshToken) error {
	return m.createErr
}

func (m *mockRefreshRepoForHandler) GetByTokenHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error) {
	return m.getByHashToken, m.getByHashErr
}

func (m *mockRefreshRepoForHandler) RevokeByID(ctx context.Context, id uuid.UUID, reason string) error {
	return m.revokeErr
}

type mockJWTForHandler struct {
	accessToken         string
	accessExp            time.Time
	createAccessErr      error
	refreshToken         string
	refreshExp           time.Time
	createRefreshErr     error
	accessClaims         *jwt.AccessClaims
	validateAccessErr    error
	refreshClaims        *jwt.RefreshClaims
	validateRefreshErr   error
	expirySeconds       int64
}

func (m *mockJWTForHandler) CreateAccessToken(userID uuid.UUID, email, role string) (string, time.Time, error) {
	if m.createAccessErr != nil {
		return "", time.Time{}, m.createAccessErr
	}
	if m.accessToken != "" {
		return m.accessToken, m.accessExp, nil
	}
	return "mock-access", m.accessExp, nil
}

func (m *mockJWTForHandler) CreateRefreshToken(userID uuid.UUID) (string, time.Time, error) {
	if m.createRefreshErr != nil {
		return "", time.Time{}, m.createRefreshErr
	}
	if m.refreshToken != "" {
		return m.refreshToken, m.refreshExp, nil
	}
	return "mock-refresh", m.refreshExp, nil
}

func (m *mockJWTForHandler) ValidateAccessToken(tokenString string) (*jwt.AccessClaims, error) {
	if m.validateAccessErr != nil {
		return nil, m.validateAccessErr
	}
	return m.accessClaims, nil
}

func (m *mockJWTForHandler) ValidateRefreshToken(tokenString string) (*jwt.RefreshClaims, error) {
	if m.validateRefreshErr != nil {
		return nil, m.validateRefreshErr
	}
	return m.refreshClaims, nil
}

func (m *mockJWTForHandler) AccessExpirySeconds() int64 {
	if m.expirySeconds != 0 {
		return m.expirySeconds
	}
	return 900
}
