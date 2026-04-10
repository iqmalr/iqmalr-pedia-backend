package service

import (
	"context"
	"errors"
	"regexp"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/event"
	"github.com/iqmalr/iqmalr-pedia/auth-service/pkg/password"
	"github.com/iqmalr/iqmalr-pedia/auth-service/pkg/randtoken"
	"github.com/iqmalr/iqmalr-pedia/auth-service/pkg/tokenhash"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const emailVerificationExpiry = 24 * time.Hour

var (
	ErrEmailExists        = errors.New("email already registered")
	ErrInvalidCreds       = errors.New("invalid email or password")
	ErrInvalidRefresh     = errors.New("invalid or expired refresh token")
	ErrInvalidVerifyToken = errors.New("invalid verification token")
	ErrVerifyTokenExpired = errors.New("verification token expired")
	ErrAccountBanned      = errors.New("account has been banned")
	ErrStatusUnavailable  = errors.New("unable to verify account status")
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

type AuthService struct {
	userRepo    UserRepository
	refreshRepo RefreshTokenRepository
	evRepo      EmailVerificationRepository
	jwt         JWTManager
	userClient  client.UserStatusChecker
	eventPub    event.Publisher
	logger      *zap.Logger
}

func NewAuthService(
	userRepo UserRepository,
	refreshRepo RefreshTokenRepository,
	evRepo EmailVerificationRepository,
	jwtMgr JWTManager,
	userClient client.UserStatusChecker,
	eventPub event.Publisher,
	logger *zap.Logger,
) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		refreshRepo: refreshRepo,
		evRepo:      evRepo,
		jwt:         jwtMgr,
		userClient:  userClient,
		eventPub:    eventPub,
		logger:      logger,
	}
}

func (s *AuthService) Register(ctx context.Context, req dto.RegisterRequest) (*dto.RegisterResponse, error) {
	if !emailRegex.MatchString(req.Email) {
		return nil, ErrInvalidCreds
	}
	role := domain.RoleCustomer
	if req.Role == "vendor" {
		role = domain.RoleVendor
	} else if req.Role == "admin" {
		role = domain.RoleAdmin
	}

	_, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err == nil {
		return nil, ErrEmailExists
	}
	if !isNotFound(err) {
		return nil, err
	}

	hashed, err := password.Hash(req.Password)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		ID:           uuid.Must(uuid.NewV7()),
		Email:        req.Email,
		PasswordHash: hashed,
		Role:         role,
		IsVerified:   false,
		IsActive:     true,
		FullName:     strPtr(req.FullName),
		LoginCount:   0,
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	// Publish user.registered event (non-blocking — log and continue on failure).
	_ = s.eventPub.Publish(ctx, event.UserRegistered, map[string]any{
		"user_id":       user.ID.String(),
		"email":         user.Email,
		"full_name":     req.FullName,
		"role":          string(role),
		"registered_at": user.CreatedAt,
	})

	rawToken, err := randtoken.GenerateHex(32)
	if err != nil {
		return nil, err
	}
	ev := &domain.EmailVerificationToken{
		ID:        uuid.Must(uuid.NewV7()),
		UserID:    user.ID,
		TokenHash: tokenhash.Hash(rawToken),
		Email:     user.Email,
		ExpiresAt: time.Now().Add(emailVerificationExpiry),
		CreatedAt: time.Now(),
	}
	if err := s.evRepo.Create(ctx, ev); err != nil {
		return nil, err
	}
	_ = rawToken // TODO: kirim email dengan link berisi rawToken (e.g. ?token=rawToken)

	return &dto.RegisterResponse{
		User: userToResponse(user),
	}, nil
}

func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest, deviceInfo *DeviceInfo) (*dto.LoginResponse, error) {
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrInvalidCreds
		}
		return nil, err
	}
	if !user.IsActive {
		return nil, ErrInvalidCreds
	}
	if !password.Compare(user.PasswordHash, req.Password) {
		return nil, ErrInvalidCreds
	}

	// Ban-status check — call user-service to get the authoritative account status.
	// This is intentionally fail-closed: a network failure blocks login rather than
	// letting a potentially banned user through.
	// TODO(M6 RabbitMQ): replace this hot-path call with locally cached status synced via user.banned/unbanned events
	isActive, status, statusErr := s.userClient.CheckActive(ctx, user.ID.String())
	if statusErr != nil {
		s.logger.Warn("ban-status check failed",
			zap.String("user_id", user.ID.String()),
			zap.Error(statusErr),
		)
		return nil, ErrStatusUnavailable
	}
	if status == "not_found" {
		// Post-password-check this should never happen, but be safe.
		return nil, ErrInvalidCreds
	}
	if !isActive {
		return nil, ErrAccountBanned
	}

	accessToken, accessExp, err := s.jwt.CreateAccessToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, err
	}
	refreshToken, refreshExp, err := s.jwt.CreateRefreshToken(user.ID)
	if err != nil {
		return nil, err
	}

	rt := &domain.RefreshToken{
		ID:        uuid.Must(uuid.NewV7()),
		UserID:    user.ID,
		TokenHash: tokenhash.Hash(refreshToken),
		ExpiresAt: refreshExp,
	}
	if deviceInfo != nil {
		rt.DeviceName = strPtr(deviceInfo.DeviceName)
		rt.DeviceType = strPtr(deviceInfo.DeviceType)
		rt.IPAddress = deviceInfo.IPAddress
		rt.UserAgent = deviceInfo.UserAgent
	}
	if err := s.refreshRepo.Create(ctx, rt); err != nil {
		return nil, err
	}

	if err := s.userRepo.UpdateLastLogin(ctx, user.ID); err != nil {
		// non-fatal
	}

	user.LoginCount++
	if user.LastLoginAt == nil {
		t := accessExp
		user.LastLoginAt = &t
	} else {
		user.LastLoginAt = &accessExp
	}

	return &dto.LoginResponse{
		User: userToResponse(user),
		Tokens: dto.TokensResponse{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			TokenType:    "Bearer",
			ExpiresIn:    s.jwt.AccessExpirySeconds(),
		},
	}, nil
}

func (s *AuthService) GetUserFromAccessToken(ctx context.Context, accessToken string) (*dto.UserResponse, error) {
	claims, err := s.jwt.ValidateAccessToken(accessToken)
	if err != nil {
		return nil, err
	}
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return nil, err
	}
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !user.IsActive {
		return nil, errors.New("user inactive")
	}
	resp := userToResponse(user)
	return &resp, nil
}

func (s *AuthService) VerifyEmail(ctx context.Context, token string) (*dto.UserResponse, error) {
	if token == "" {
		return nil, ErrInvalidVerifyToken
	}
	tokenHash := tokenhash.Hash(token)
	ev, err := s.evRepo.GetByTokenHash(ctx, tokenHash)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrInvalidVerifyToken
		}
		return nil, err
	}
	if time.Now().After(ev.ExpiresAt) {
		_ = s.evRepo.DeleteByID(ctx, ev.ID)
		return nil, ErrVerifyTokenExpired
	}
	if err := s.userRepo.UpdateVerified(ctx, ev.UserID, true); err != nil {
		return nil, err
	}
	if err := s.evRepo.MarkUsed(ctx, ev.ID, nil); err != nil {
		return nil, err
	}
	user, err := s.userRepo.GetByID(ctx, ev.UserID)
	if err != nil {
		return nil, err
	}
	resp := userToResponse(user)
	return &resp, nil
}

// GoogleLoginOrRegister finds user by google_id or email, or creates new user. Returns login response with tokens.
func (s *AuthService) GoogleLoginOrRegister(ctx context.Context, googleID, email, name, picture string, deviceInfo *DeviceInfo) (*dto.LoginResponse, error) {
	if googleID == "" || email == "" {
		return nil, ErrInvalidCreds
	}
	user, err := s.userRepo.GetByGoogleID(ctx, googleID)
	if err == nil {
		return s.issueTokensForUser(ctx, user, deviceInfo)
	}
	if !isNotFound(err) {
		return nil, err
	}
	user, err = s.userRepo.GetByEmail(ctx, email)
	if err == nil {
		if user.GoogleID == nil || *user.GoogleID != googleID {
			_ = s.userRepo.UpdateGoogleID(ctx, user.ID, googleID)
			user.GoogleID = &googleID
		}
		return s.issueTokensForUser(ctx, user, deviceInfo)
	}
	if !isNotFound(err) {
		return nil, err
	}
	// New user: create with placeholder password (Google users don't use password)
	placeholders, err := randtoken.GenerateHex(32)
	if err != nil {
		return nil, err
	}
	placeholderHash, err := password.Hash(placeholders)
	if err != nil {
		return nil, err
	}
	user = &domain.User{
		ID:           uuid.Must(uuid.NewV7()),
		Email:        email,
		PasswordHash: placeholderHash,
		Role:         domain.RoleCustomer,
		IsVerified:   true,
		IsActive:     true,
		FullName:     strPtr(name),
		GoogleID:     &googleID,
		LoginCount:   0,
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}
	return s.issueTokensForUser(ctx, user, deviceInfo)
}

func (s *AuthService) issueTokensForUser(ctx context.Context, user *domain.User, deviceInfo *DeviceInfo) (*dto.LoginResponse, error) {
	accessToken, _, err := s.jwt.CreateAccessToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, err
	}
	refreshToken, refreshExp, err := s.jwt.CreateRefreshToken(user.ID)
	if err != nil {
		return nil, err
	}
	rt := &domain.RefreshToken{
		ID:        uuid.Must(uuid.NewV7()),
		UserID:    user.ID,
		TokenHash:  tokenhash.Hash(refreshToken),
		ExpiresAt: refreshExp,
	}
	if deviceInfo != nil {
		rt.DeviceName = strPtr(deviceInfo.DeviceName)
		rt.DeviceType = strPtr(deviceInfo.DeviceType)
		rt.IPAddress = deviceInfo.IPAddress
		rt.UserAgent = deviceInfo.UserAgent
	}
	if err := s.refreshRepo.Create(ctx, rt); err != nil {
		return nil, err
	}
	_ = s.userRepo.UpdateLastLogin(ctx, user.ID)
	return &dto.LoginResponse{
		User: userToResponse(user),
		Tokens: dto.TokensResponse{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			TokenType:    "Bearer",
			ExpiresIn:    s.jwt.AccessExpirySeconds(),
		},
	}, nil
}

func (s *AuthService) ResendVerification(ctx context.Context, email string) error {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if isNotFound(err) {
			return nil
		}
		return err
	}
	if user.IsVerified {
		return nil
	}
	_ = s.evRepo.DeleteByUserID(ctx, user.ID)
	rawToken, err := randtoken.GenerateHex(32)
	if err != nil {
		return err
	}
	ev := &domain.EmailVerificationToken{
		ID:        uuid.Must(uuid.NewV7()),
		UserID:    user.ID,
		TokenHash: tokenhash.Hash(rawToken),
		Email:     user.Email,
		ExpiresAt: time.Now().Add(emailVerificationExpiry),
		CreatedAt: time.Now(),
	}
	if err := s.evRepo.Create(ctx, ev); err != nil {
		return err
	}
	_ = rawToken // TODO: kirim email verifikasi dengan link ?token=rawToken
	return nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*dto.LoginResponse, error) {
	claims, err := s.jwt.ValidateRefreshToken(refreshToken)
	if err != nil {
		return nil, ErrInvalidRefresh
	}
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return nil, ErrInvalidRefresh
	}

	tokenHash := tokenhash.Hash(refreshToken)
	rt, err := s.refreshRepo.GetByTokenHash(ctx, tokenHash)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrInvalidRefresh
		}
		return nil, err
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !user.IsActive {
		return nil, ErrInvalidRefresh
	}

	_ = s.refreshRepo.RevokeByID(ctx, rt.ID, "rotated")

	accessToken, _, err := s.jwt.CreateAccessToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, err
	}
	newRefresh, refreshExp, err := s.jwt.CreateRefreshToken(user.ID)
	if err != nil {
		return nil, err
	}

	newRT := &domain.RefreshToken{
		ID:        uuid.Must(uuid.NewV7()),
		UserID:    user.ID,
		TokenHash: tokenhash.Hash(newRefresh),
		ExpiresAt: refreshExp,
		IPAddress: rt.IPAddress,
		UserAgent: rt.UserAgent,
	}
	if err := s.refreshRepo.Create(ctx, newRT); err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		User: userToResponse(user),
		Tokens: dto.TokensResponse{
			AccessToken:  accessToken,
			RefreshToken: newRefresh,
			TokenType:    "Bearer",
			ExpiresIn:    s.jwt.AccessExpirySeconds(),
		},
	}, nil
}

type DeviceInfo struct {
	DeviceName string
	DeviceType string
	IPAddress  *string
	UserAgent  *string
}

func userToResponse(u *domain.User) dto.UserResponse {
	resp := dto.UserResponse{
		ID:          u.ID,
		Email:       u.Email,
		Role:        string(u.Role),
		IsVerified:  u.IsVerified,
		CreatedAt:   u.CreatedAt,
		LastLoginAt: u.LastLoginAt,
	}
	if u.FullName != nil {
		resp.FullName = *u.FullName
	}
	return resp
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func isNotFound(err error) bool {
	return err != nil && errors.Is(err, gorm.ErrRecordNotFound)
}
