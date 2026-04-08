package service

import (
	"context"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/repository"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// SeedService handles one-time data seeding on startup.
type SeedService struct {
	adminRepo repository.AdminUserRepository
	roleRepo  repository.AdminRoleRepository
}

// NewSeedService constructs a SeedService.
func NewSeedService(adminRepo repository.AdminUserRepository, roleRepo repository.AdminRoleRepository) *SeedService {
	return &SeedService{adminRepo: adminRepo, roleRepo: roleRepo}
}

// SeedSuperAdmin creates the initial super_admin user if SEED_ADMIN_EMAIL and
// SEED_ADMIN_PASSWORD env vars are set and no admin with that email already exists.
// It silently no-ops when either env var is empty or the email is already taken.
func (s *SeedService) SeedSuperAdmin(ctx context.Context, email, password string) error {
	if email == "" || password == "" {
		return nil // seeding disabled — skip silently
	}

	// Idempotent: do not create a duplicate.
	existing, err := s.adminRepo.FindByEmail(ctx, email)
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	if existing != nil {
		return nil // already seeded
	}

	// Fetch the super_admin role seeded by the migration.
	role, err := s.roleRepo.FindByName(ctx, "super_admin")
	if err != nil {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12) // cost 12 per password policy — M6 task 10
	if err != nil {
		return err
	}

	admin := domain.NewAdminUser(email, string(hash), "Super Admin", role.ID)
	return s.adminRepo.Create(ctx, admin)
}
