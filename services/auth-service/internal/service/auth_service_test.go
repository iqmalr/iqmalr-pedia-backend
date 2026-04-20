package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/event"
	"github.com/iqmalr/iqmalr-pedia/auth-service/pkg/jwt"
	"github.com/iqmalr/iqmalr-pedia/auth-service/pkg/password"
	"gorm.io/gorm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"testing"
)

// noopUserClient is a UserStatusChecker that always returns active, used in tests
// that are not specifically testing ban-check behaviour.
type noopUserClient struct{}

func (n *noopUserClient) CheckActive(_ context.Context, _ string) (bool, string, error) {
	return true, "active", nil
}

// newAuthServiceForTest constructs an AuthService with a no-op user client and nop logger,
// keeping existing test signatures compact.
func newAuthServiceForTest(
	userRepo UserRepository,
	refreshRepo RefreshTokenRepository,
	evRepo EmailVerificationRepository,
	jwtMgr JWTManager,
) *AuthService {
	return NewAuthService(userRepo, refreshRepo, evRepo, jwtMgr, &noopUserClient{}, &event.NoopPublisher{}, zap.NewNop())
}

// mockUserRepo mengimplementasikan UserRepository untuk testing.
type mockUserRepo struct {
	createErr         error
	getByEmailUser    *domain.User
	getByEmailErr     error
	getByIDUser       *domain.User
	getByIDErr        error
	updateLastLoginErr error
}

func (m *mockUserRepo) Create(ctx context.Context, u *domain.User) error {
	return m.createErr
}

func (m *mockUserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	return m.getByEmailUser, m.getByEmailErr
}

func (m *mockUserRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return m.getByIDUser, m.getByIDErr
}

func (m *mockUserRepo) UpdateLastLogin(ctx context.Context, id uuid.UUID) error {
	return m.updateLastLoginErr
}

func (m *mockUserRepo) GetByGoogleID(ctx context.Context, googleID string) (*domain.User, error) {
	return nil, gorm.ErrRecordNotFound
}

func (m *mockUserRepo) UpdateVerified(ctx context.Context, id uuid.UUID, verified bool) error {
	return nil
}

func (m *mockUserRepo) UpdateGoogleID(ctx context.Context, userID uuid.UUID, googleID string) error {
	return nil
}

// mockEvRepo mengimplementasikan EmailVerificationRepository untuk testing.
type mockEvRepo struct {
	createErr       error
	getByHashToken *domain.EmailVerificationToken
	getByHashErr   error
}

func (m *mockEvRepo) Create(ctx context.Context, t *domain.EmailVerificationToken) error {
	return m.createErr
}

func (m *mockEvRepo) GetByTokenHash(ctx context.Context, tokenHash string) (*domain.EmailVerificationToken, error) {
	return m.getByHashToken, m.getByHashErr
}

func (m *mockEvRepo) MarkUsed(ctx context.Context, id uuid.UUID, ipAddress *string) error {
	return nil
}

func (m *mockEvRepo) DeleteByUserID(ctx context.Context, userID uuid.UUID) error {
	return nil
}

func (m *mockEvRepo) DeleteByID(ctx context.Context, id uuid.UUID) error {
	return nil
}

// mockRefreshRepo mengimplementasikan RefreshTokenRepository untuk testing.
type mockRefreshRepo struct {
	createErr      error
	getByHashToken *domain.RefreshToken
	getByHashErr   error
	revokeErr      error
}

func (m *mockRefreshRepo) Create(ctx context.Context, rt *domain.RefreshToken) error {
	return m.createErr
}

func (m *mockRefreshRepo) GetByTokenHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error) {
	return m.getByHashToken, m.getByHashErr
}

func (m *mockRefreshRepo) RevokeByID(ctx context.Context, id uuid.UUID, reason string) error {
	return m.revokeErr
}

// mockJWT mengimplementasikan JWTManager untuk testing.
type mockJWT struct {
	accessToken    string
	accessExp      time.Time
	createAccessErr error
	refreshToken   string
	refreshExp     time.Time
	createRefreshErr error
	accessClaims   *jwt.AccessClaims
	validateAccessErr error
	refreshClaims  *jwt.RefreshClaims
	validateRefreshErr error
	expirySeconds  int64
}

func (m *mockJWT) CreateAccessToken(userID uuid.UUID, email, role string) (string, time.Time, error) {
	if m.createAccessErr != nil {
		return "", time.Time{}, m.createAccessErr
	}
	if m.accessToken == "" {
		return "mock-access-token", m.accessExp, nil
	}
	return m.accessToken, m.accessExp, nil
}

func (m *mockJWT) CreateRefreshToken(userID uuid.UUID) (string, time.Time, error) {
	if m.createRefreshErr != nil {
		return "", time.Time{}, m.createRefreshErr
	}
	if m.refreshToken == "" {
		return "mock-refresh-token", m.refreshExp, nil
	}
	return m.refreshToken, m.refreshExp, nil
}

func (m *mockJWT) ValidateAccessToken(tokenString string) (*jwt.AccessClaims, error) {
	if m.validateAccessErr != nil {
		return nil, m.validateAccessErr
	}
	return m.accessClaims, nil
}

func (m *mockJWT) ValidateRefreshToken(tokenString string) (*jwt.RefreshClaims, error) {
	if m.validateRefreshErr != nil {
		return nil, m.validateRefreshErr
	}
	return m.refreshClaims, nil
}

func (m *mockJWT) AccessExpirySeconds() int64 {
	if m.expirySeconds != 0 {
		return m.expirySeconds
	}
	return 900
}

func TestAuthService_Register_Success(t *testing.T) {
	userRepo := &mockUserRepo{getByEmailErr: gorm.ErrRecordNotFound}
	refreshRepo := &mockRefreshRepo{}
	jwtMgr := &mockJWT{accessExp: time.Now().Add(time.Hour), refreshExp: time.Now().Add(24 * time.Hour)}
	evRepo := &mockEvRepo{}
	svc := newAuthServiceForTest(userRepo, refreshRepo, evRepo, jwtMgr)
	ctx := context.Background()

	req := dto.RegisterRequest{
		Email:           "user@example.com",
		Password:        "password123",
		ConfirmPassword: "password123",
		FullName:        "John Doe",
		Role:            "customer",
	}

	resp, err := svc.Register(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, "user@example.com", resp.User.Email)
	assert.Equal(t, "John Doe", resp.User.FullName)
	assert.Equal(t, "customer", resp.User.Role)
	assert.False(t, resp.User.IsVerified)
}

func TestAuthService_Register_EmailExists(t *testing.T) {
	existingUser := &domain.User{ID: uuid.MustParse("00000000-0000-0000-0000-000000000001"), Email: "user@example.com"}
	userRepo := &mockUserRepo{getByEmailUser: existingUser}
	refreshRepo := &mockRefreshRepo{}
	jwtMgr := &mockJWT{}
	evRepo := &mockEvRepo{}
	svc := newAuthServiceForTest(userRepo, refreshRepo, evRepo, jwtMgr)
	ctx := context.Background()

	req := dto.RegisterRequest{
		Email:           "user@example.com",
		Password:        "password123",
		ConfirmPassword: "password123",
		FullName:        "John Doe",
		Role:            "customer",
	}

	resp, err := svc.Register(ctx, req)
	assert.ErrorIs(t, err, ErrEmailExists)
	assert.Nil(t, resp)
}

func TestAuthService_Register_InvalidEmail(t *testing.T) {
	userRepo := &mockUserRepo{}
	refreshRepo := &mockRefreshRepo{}
	jwtMgr := &mockJWT{}
	evRepo := &mockEvRepo{}
	svc := newAuthServiceForTest(userRepo, refreshRepo, evRepo, jwtMgr)
	ctx := context.Background()

	req := dto.RegisterRequest{
		Email:           "not-an-email",
		Password:        "password123",
		ConfirmPassword: "password123",
		FullName:        "John Doe",
		Role:            "customer",
	}

	resp, err := svc.Register(ctx, req)
	assert.ErrorIs(t, err, ErrInvalidCreds)
	assert.Nil(t, resp)
}

func TestAuthService_Register_RoleVendorAndAdmin(t *testing.T) {
	for _, role := range []string{"vendor", "admin"} {
		t.Run(role, func(t *testing.T) {
			userRepo := &mockUserRepo{getByEmailErr: gorm.ErrRecordNotFound}
			refreshRepo := &mockRefreshRepo{}
			jwtMgr := &mockJWT{}
			evRepo := &mockEvRepo{}
	svc := newAuthServiceForTest(userRepo, refreshRepo, evRepo, jwtMgr)
			ctx := context.Background()

			req := dto.RegisterRequest{
				Email:           "vendor@example.com",
				Password:        "password123",
				ConfirmPassword: "password123",
				FullName:        "Vendor User",
				Role:            role,
			}

			resp, err := svc.Register(ctx, req)
			require.NoError(t, err)
			require.NotNil(t, resp)
			assert.Equal(t, role, resp.User.Role)
		})
	}
}

func TestAuthService_Register_CreateError(t *testing.T) {
	userRepo := &mockUserRepo{getByEmailErr: gorm.ErrRecordNotFound, createErr: errors.New("db error")}
	refreshRepo := &mockRefreshRepo{}
	jwtMgr := &mockJWT{}
	evRepo := &mockEvRepo{}
	svc := newAuthServiceForTest(userRepo, refreshRepo, evRepo, jwtMgr)
	ctx := context.Background()

	req := dto.RegisterRequest{
		Email:           "user@example.com",
		Password:        "password123",
		ConfirmPassword: "password123",
		FullName:        "John Doe",
		Role:            "customer",
	}

	resp, err := svc.Register(ctx, req)
	assert.Error(t, err)
	assert.Nil(t, resp)
}

func TestAuthService_Login_Success(t *testing.T) {
	hashed, err := password.Hash("password123")
	require.NoError(t, err)
	user := &domain.User{
		ID:           uuid.Must(uuid.NewV7()),
		Email:        "user@example.com",
		PasswordHash: hashed,
		Role:         domain.RoleCustomer,
		IsActive:     true,
		LoginCount:   0,
	}
	userRepo := &mockUserRepo{getByEmailUser: user}
	refreshRepo := &mockRefreshRepo{}
	exp := time.Now().Add(time.Hour)
	jwtMgr := &mockJWT{accessExp: exp, refreshExp: time.Now().Add(24 * time.Hour), expirySeconds: 3600}
	evRepo := &mockEvRepo{}
	svc := newAuthServiceForTest(userRepo, refreshRepo, evRepo, jwtMgr)
	ctx := context.Background()

	req := dto.LoginRequest{Email: "user@example.com", Password: "password123"}
	resp, err := svc.Login(ctx, req, nil)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, "user@example.com", resp.User.Email)
	assert.Equal(t, "mock-access-token", resp.Tokens.AccessToken)
	assert.Equal(t, "mock-refresh-token", resp.Tokens.RefreshToken)
	assert.Equal(t, "Bearer", resp.Tokens.TokenType)
	assert.Equal(t, int64(3600), resp.Tokens.ExpiresIn)
}

func TestAuthService_Login_UserNotFound(t *testing.T) {
	userRepo := &mockUserRepo{getByEmailErr: gorm.ErrRecordNotFound}
	refreshRepo := &mockRefreshRepo{}
	jwtMgr := &mockJWT{}
	evRepo := &mockEvRepo{}
	svc := newAuthServiceForTest(userRepo, refreshRepo, evRepo, jwtMgr)
	ctx := context.Background()

	req := dto.LoginRequest{Email: "nobody@example.com", Password: "password123"}
	resp, err := svc.Login(ctx, req, nil)
	assert.ErrorIs(t, err, ErrInvalidCreds)
	assert.Nil(t, resp)
}

func TestAuthService_Login_UserInactive(t *testing.T) {
	user := &domain.User{
		ID: uuid.Must(uuid.NewV7()), Email: "user@example.com",
		PasswordHash: "hash", Role: domain.RoleCustomer, IsActive: false,
	}
	userRepo := &mockUserRepo{getByEmailUser: user}
	refreshRepo := &mockRefreshRepo{}
	jwtMgr := &mockJWT{}
	evRepo := &mockEvRepo{}
	svc := newAuthServiceForTest(userRepo, refreshRepo, evRepo, jwtMgr)
	ctx := context.Background()

	req := dto.LoginRequest{Email: "user@example.com", Password: "wrong"}
	resp, err := svc.Login(ctx, req, nil)
	assert.ErrorIs(t, err, ErrInvalidCreds)
	assert.Nil(t, resp)
}

func TestAuthService_Login_WrongPassword(t *testing.T) {
	hashed, err := password.Hash("correct")
	require.NoError(t, err)
	user := &domain.User{
		ID: uuid.Must(uuid.NewV7()), Email: "user@example.com",
		PasswordHash: hashed, Role: domain.RoleCustomer, IsActive: true,
	}
	userRepo := &mockUserRepo{getByEmailUser: user}
	refreshRepo := &mockRefreshRepo{}
	jwtMgr := &mockJWT{}
	evRepo := &mockEvRepo{}
	svc := newAuthServiceForTest(userRepo, refreshRepo, evRepo, jwtMgr)
	ctx := context.Background()

	req := dto.LoginRequest{Email: "user@example.com", Password: "wrongpassword"}
	resp, err := svc.Login(ctx, req, nil)
	assert.ErrorIs(t, err, ErrInvalidCreds)
	assert.Nil(t, resp)
}

func TestAuthService_Login_WithDeviceInfo(t *testing.T) {
	hashed, err := password.Hash("password123")
	require.NoError(t, err)
	user := &domain.User{
		ID: uuid.Must(uuid.NewV7()), Email: "user@example.com",
		PasswordHash: hashed, Role: domain.RoleCustomer, IsActive: true,
	}
	userRepo := &mockUserRepo{getByEmailUser: user}
	refreshRepo := &mockRefreshRepo{}
	jwtMgr := &mockJWT{}
	evRepo := &mockEvRepo{}
	svc := newAuthServiceForTest(userRepo, refreshRepo, evRepo, jwtMgr)
	ctx := context.Background()

	ip := "192.168.1.1"
	ua := "Mozilla/5.0"
	device := &DeviceInfo{IPAddress: &ip, UserAgent: &ua}

	req := dto.LoginRequest{Email: "user@example.com", Password: "password123"}
	resp, err := svc.Login(ctx, req, device)
	require.NoError(t, err)
	require.NotNil(t, resp)
}

func TestAuthService_GetUserFromAccessToken_Success(t *testing.T) {
	userID := uuid.Must(uuid.NewV7())
	user := &domain.User{
		ID: userID, Email: "user@example.com", Role: domain.RoleCustomer, IsActive: true,
	}
	userRepo := &mockUserRepo{getByIDUser: user}
	refreshRepo := &mockRefreshRepo{}
	claims := &jwt.AccessClaims{}
	claims.Subject = userID.String()
	jwtMgr := &mockJWT{accessClaims: claims}

	evRepo := &mockEvRepo{}
	svc := newAuthServiceForTest(userRepo, refreshRepo, evRepo, jwtMgr)
	ctx := context.Background()

	resp, err := svc.GetUserFromAccessToken(ctx, "valid-token")
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, userID, resp.ID)
	assert.Equal(t, "user@example.com", resp.Email)
}

func TestAuthService_GetUserFromAccessToken_InvalidToken(t *testing.T) {
	userRepo := &mockUserRepo{}
	refreshRepo := &mockRefreshRepo{}
	jwtMgr := &mockJWT{validateAccessErr: errors.New("invalid")}
	evRepo := &mockEvRepo{}
	svc := newAuthServiceForTest(userRepo, refreshRepo, evRepo, jwtMgr)
	ctx := context.Background()

	resp, err := svc.GetUserFromAccessToken(ctx, "bad-token")
	assert.Error(t, err)
	assert.Nil(t, resp)
}

func TestAuthService_GetUserFromAccessToken_UserInactive(t *testing.T) {
	userID := uuid.Must(uuid.NewV7())
	user := &domain.User{ID: userID, Email: "user@example.com", IsActive: false}
	userRepo := &mockUserRepo{getByIDUser: user}
	refreshRepo := &mockRefreshRepo{}
	claims := &jwt.AccessClaims{}
	claims.Subject = userID.String()
	jwtMgr := &mockJWT{accessClaims: claims}

	evRepo := &mockEvRepo{}
	svc := newAuthServiceForTest(userRepo, refreshRepo, evRepo, jwtMgr)
	ctx := context.Background()

	resp, err := svc.GetUserFromAccessToken(ctx, "valid-token")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "inactive")
	assert.Nil(t, resp)
}

func TestAuthService_Refresh_Success(t *testing.T) {
	userID := uuid.Must(uuid.NewV7())
	user := &domain.User{ID: userID, Email: "user@example.com", Role: domain.RoleCustomer, IsActive: true}
	rt := &domain.RefreshToken{ID: uuid.Must(uuid.NewV7()), UserID: userID, IPAddress: nil, UserAgent: nil}

	userRepo := &mockUserRepo{getByIDUser: user}
	refreshRepo := &mockRefreshRepo{getByHashToken: rt}
	refreshClaims := &jwt.RefreshClaims{}
	refreshClaims.Subject = userID.String()
	jwtMgr := &mockJWT{refreshClaims: refreshClaims, expirySeconds: 900}

	evRepo := &mockEvRepo{}
	svc := newAuthServiceForTest(userRepo, refreshRepo, evRepo, jwtMgr)
	ctx := context.Background()

	resp, err := svc.Refresh(ctx, "valid-refresh-token")
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, "user@example.com", resp.User.Email)
	assert.Equal(t, "mock-access-token", resp.Tokens.AccessToken)
	assert.NotEmpty(t, resp.Tokens.RefreshToken)
}

func TestAuthService_Refresh_InvalidToken(t *testing.T) {
	userRepo := &mockUserRepo{}
	refreshRepo := &mockRefreshRepo{}
	jwtMgr := &mockJWT{validateRefreshErr: errors.New("invalid")}
	evRepo := &mockEvRepo{}
	svc := newAuthServiceForTest(userRepo, refreshRepo, evRepo, jwtMgr)
	ctx := context.Background()

	resp, err := svc.Refresh(ctx, "bad-refresh")
	assert.ErrorIs(t, err, ErrInvalidRefresh)
	assert.Nil(t, resp)
}

func TestAuthService_Refresh_NotFoundInDB(t *testing.T) {
	userID := uuid.Must(uuid.NewV7())
	userRepo := &mockUserRepo{}
	refreshRepo := &mockRefreshRepo{getByHashErr: gorm.ErrRecordNotFound}
	refreshClaims := &jwt.RefreshClaims{}
	refreshClaims.Subject = userID.String()
	jwtMgr := &mockJWT{refreshClaims: refreshClaims}

	evRepo := &mockEvRepo{}
	svc := newAuthServiceForTest(userRepo, refreshRepo, evRepo, jwtMgr)
	ctx := context.Background()

	resp, err := svc.Refresh(ctx, "valid-but-unknown-refresh")
	assert.ErrorIs(t, err, ErrInvalidRefresh)
	assert.Nil(t, resp)
}

func TestAuthService_Refresh_UserInactive(t *testing.T) {
	userID := uuid.Must(uuid.NewV7())
	user := &domain.User{ID: userID, Email: "user@example.com", IsActive: false}
	rt := &domain.RefreshToken{ID: uuid.Must(uuid.NewV7()), UserID: userID}

	userRepo := &mockUserRepo{getByIDUser: user}
	refreshRepo := &mockRefreshRepo{getByHashToken: rt}
	refreshClaims := &jwt.RefreshClaims{}
	refreshClaims.Subject = userID.String()
	jwtMgr := &mockJWT{refreshClaims: refreshClaims}

	evRepo := &mockEvRepo{}
	svc := newAuthServiceForTest(userRepo, refreshRepo, evRepo, jwtMgr)
	ctx := context.Background()

	resp, err := svc.Refresh(ctx, "valid-refresh")
	assert.ErrorIs(t, err, ErrInvalidRefresh)
	assert.Nil(t, resp)
}

func Test_userToResponse(t *testing.T) {
	uid := uuid.Must(uuid.NewV7())
	fullName := "Test User"
	u := &domain.User{
		ID: uid, Email: "a@b.com", Role: domain.RoleCustomer,
		IsVerified: true, FullName: &fullName, CreatedAt: time.Now(),
	}
	resp := userToResponse(u)
	assert.Equal(t, uid, resp.ID)
	assert.Equal(t, "a@b.com", resp.Email)
	assert.Equal(t, "Test User", resp.FullName)
	assert.Equal(t, "customer", resp.Role)
	assert.True(t, resp.IsVerified)
}

func Test_strPtr(t *testing.T) {
	assert.Nil(t, strPtr(""))
	assert.NotNil(t, strPtr("x"))
	assert.Equal(t, "x", *strPtr("x"))
}

func Test_isNotFound(t *testing.T) {
	assert.True(t, isNotFound(gorm.ErrRecordNotFound))
	assert.False(t, isNotFound(nil))
	assert.False(t, isNotFound(errors.New("other")))
}

