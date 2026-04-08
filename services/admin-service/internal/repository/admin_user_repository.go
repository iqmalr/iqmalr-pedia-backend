package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/domain"
	"gorm.io/gorm"
)

// AdminUserFilter carries the optional filter parameters for ListFiltered.
type AdminUserFilter struct {
	RoleID   *uuid.UUID
	IsActive *bool
	Search   string // ILIKE match against email OR name
	Page     int
	Limit    int
}

// AdminUserRepository defines the data access interface for admin users.
type AdminUserRepository interface {
	Create(ctx context.Context, admin *domain.AdminUser) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.AdminUser, error)
	FindByEmail(ctx context.Context, email string) (*domain.AdminUser, error)
	// Update applies a partial patch expressed as a map so that zero-value fields
	// (e.g. is_active=false) are persisted correctly. Callers must provide at
	// least one key.
	Update(ctx context.Context, id uuid.UUID, patch map[string]interface{}) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context) ([]*domain.AdminUser, error)
	ListFiltered(ctx context.Context, filter AdminUserFilter) ([]*domain.AdminUser, int64, error)
	UpdateLastLogin(ctx context.Context, id uuid.UUID) error
}

type adminUserRepository struct {
	db *gorm.DB
}

func NewAdminUserRepository(db *gorm.DB) AdminUserRepository {
	return &adminUserRepository{db: db}
}

func (r *adminUserRepository) Create(ctx context.Context, admin *domain.AdminUser) error {
	return r.db.WithContext(ctx).Create(admin).Error
}

func (r *adminUserRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.AdminUser, error) {
	var admin domain.AdminUser
	err := r.db.WithContext(ctx).Preload("Role").Where("id = ? AND deleted_at IS NULL", id).First(&admin).Error
	if err != nil {
		return nil, err
	}
	return &admin, nil
}

func (r *adminUserRepository) FindByEmail(ctx context.Context, email string) (*domain.AdminUser, error) {
	var admin domain.AdminUser
	err := r.db.WithContext(ctx).Preload("Role").Where("email = ? AND deleted_at IS NULL", email).First(&admin).Error
	if err != nil {
		return nil, err
	}
	return &admin, nil
}

// Update applies the patch map to the admin_users row with the given id.
// Using a map ensures GORM does not skip zero-value fields (e.g. is_active=false).
func (r *adminUserRepository) Update(ctx context.Context, id uuid.UUID, patch map[string]interface{}) error {
	return r.db.WithContext(ctx).
		Model(&domain.AdminUser{}).
		Where("id = ?", id).
		Updates(patch).Error
}

func (r *adminUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&domain.AdminUser{}).Where("id = ?", id).Update("deleted_at", gorm.Expr("NOW()")).Error
}

func (r *adminUserRepository) List(ctx context.Context) ([]*domain.AdminUser, error) {
	var admins []*domain.AdminUser
	err := r.db.WithContext(ctx).Preload("Role").Where("deleted_at IS NULL").Find(&admins).Error
	if err != nil {
		return nil, err
	}
	return admins, nil
}

// ListFiltered returns admin users matching the provided filter along with the
// total count (before pagination) for use in paginated responses.
func (r *adminUserRepository) ListFiltered(ctx context.Context, filter AdminUserFilter) ([]*domain.AdminUser, int64, error) {
	q := r.db.WithContext(ctx).Model(&domain.AdminUser{}).Where("deleted_at IS NULL")

	if filter.RoleID != nil {
		q = q.Where("role_id = ?", *filter.RoleID)
	}
	if filter.IsActive != nil {
		q = q.Where("is_active = ?", *filter.IsActive)
	}
	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		q = q.Where("email ILIKE ? OR name ILIKE ?", like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page <= 0 {
		page = 1
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	offset := (page - 1) * limit

	var admins []*domain.AdminUser
	err := q.Preload("Role").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&admins).Error
	if err != nil {
		return nil, 0, err
	}
	return admins, total, nil
}

func (r *adminUserRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&domain.AdminUser{}).Where("id = ?", id).Update("last_login_at", gorm.Expr("NOW()")).Error
}
