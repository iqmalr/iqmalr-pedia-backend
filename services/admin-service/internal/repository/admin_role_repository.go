package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/domain"
	"gorm.io/gorm"
)

// AdminRoleRepository defines the data access interface for admin roles.
type AdminRoleRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*domain.AdminRole, error)
	FindByName(ctx context.Context, name string) (*domain.AdminRole, error)
	ListAll(ctx context.Context) ([]*domain.AdminRole, error)
}

type adminRoleRepository struct {
	db *gorm.DB
}

// NewAdminRoleRepository constructs a GORM-backed AdminRoleRepository.
func NewAdminRoleRepository(db *gorm.DB) AdminRoleRepository {
	return &adminRoleRepository{db: db}
}

func (r *adminRoleRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.AdminRole, error) {
	var role domain.AdminRole
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *adminRoleRepository) FindByName(ctx context.Context, name string) (*domain.AdminRole, error) {
	var role domain.AdminRole
	err := r.db.WithContext(ctx).Where("name = ?", name).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *adminRoleRepository) ListAll(ctx context.Context) ([]*domain.AdminRole, error) {
	var roles []*domain.AdminRole
	err := r.db.WithContext(ctx).Order("name ASC").Find(&roles).Error
	if err != nil {
		return nil, err
	}
	return roles, nil
}
