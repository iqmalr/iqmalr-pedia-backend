package service

import (
	"context"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/admin-service/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// AuthServiceInterface defines the contract for admin authentication.
type AuthServiceInterface interface {
	Login(ctx context.Context, email, password string) (*dto.LoginResponse, error)
}

// authService implements AuthServiceInterface.
type authService struct {
	adminRepo repository.AdminUserRepository
	jwtMgr    *jwt.Manager
}

// NewAuthService constructs an authService with the given dependencies.
func NewAuthService(adminRepo repository.AdminUserRepository, jwtMgr *jwt.Manager) AuthServiceInterface {
	return &authService{
		adminRepo: adminRepo,
		jwtMgr:    jwtMgr,
	}
}

// Login validates the credentials, updates last_login_at, and returns a signed JWT
// together with the full LoginResponse payload.
func (s *authService) Login(ctx context.Context, email, password string) (*dto.LoginResponse, error) {
	admin, err := s.adminRepo.FindByEmail(ctx, email)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrInvalidCredentials
		}
		return nil, ErrInvalidCredentials
	}

	if !admin.IsActive {
		return nil, ErrAdminNotActive
	}

	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	// Best-effort: do not fail login if last_login_at update errors.
	_ = s.adminRepo.UpdateLastLogin(ctx, admin.ID)

	var roleName string
	var permissions []string
	if admin.Role != nil {
		roleName = admin.Role.Name
		permissions = []string(admin.Role.Permissions)
	}

	token, expiresAt, err := s.jwtMgr.GenerateToken(admin.ID, admin.Email, roleName, permissions)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		Admin: dto.AdminInfo{
			ID:          admin.ID.String(),
			Email:       admin.Email,
			Name:        admin.Name,
			Role:        roleName,
			Permissions: permissions,
		},
	}, nil
}
