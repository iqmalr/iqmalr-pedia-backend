package service

import (
	"context"
	"errors"
	"regexp"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/auth-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/auth-service/pkg/jwt"
	"github.com/iqmalr/iqmalr-pedia/auth-service/pkg/password"
	"github.com/iqmalr/iqmalr-pedia/auth-service/pkg/tokenhash"
	"github.com/jackc/pgx/v5"
)

var (
	ErrEmailExists    = errors.New("email already registered")
	ErrInvalidCreds   = errors.New("invalid email or password")
	ErrInvalidRefresh = errors.New("invalid or expired refresh token")
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

type AuthService struct {
	userRepo    *repository.UserRepository
	refreshRepo *repository.RefreshTokenRepository
	jwt         *jwt.Manager
}

func NewAuthService(
	userRepo *repository.UserRepository,
	refreshRepo *repository.RefreshTokenRepository,
	jwtMgr *jwt.Manager,
) *AuthService {
	return &AuthService{userRepo: userRepo, refreshRepo: refreshRepo, jwt: jwtMgr}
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
	return err != nil && errors.Is(err, pgx.ErrNoRows)
}
