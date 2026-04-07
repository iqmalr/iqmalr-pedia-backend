package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/domain"
	"gorm.io/gorm"
)

type AdminAuditLogRepository interface {
	Create(ctx context.Context, log *domain.AdminAuditLog) error
	FindByAdminID(ctx context.Context, adminID uuid.UUID) ([]*domain.AdminAuditLog, error)
	FindRecent(ctx context.Context, limit int) ([]*domain.AdminAuditLog, error)
}

type adminAuditLogRepository struct {
	db *gorm.DB
}

func NewAdminAuditLogRepository(db *gorm.DB) AdminAuditLogRepository {
	return &adminAuditLogRepository{db: db}
}

func (r *adminAuditLogRepository) Create(ctx context.Context, log *domain.AdminAuditLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *adminAuditLogRepository) FindByAdminID(ctx context.Context, adminID uuid.UUID) ([]*domain.AdminAuditLog, error) {
	var logs []*domain.AdminAuditLog
	err := r.db.WithContext(ctx).Where("admin_id = ?", adminID).Order("created_at DESC").Find(&logs).Error
	if err != nil {
		return nil, err
	}
	return logs, nil
}

func (r *adminAuditLogRepository) FindRecent(ctx context.Context, limit int) ([]*domain.AdminAuditLog, error) {
	var logs []*domain.AdminAuditLog
	err := r.db.WithContext(ctx).Order("created_at DESC").Limit(limit).Find(&logs).Error
	if err != nil {
		return nil, err
	}
	return logs, nil
}
