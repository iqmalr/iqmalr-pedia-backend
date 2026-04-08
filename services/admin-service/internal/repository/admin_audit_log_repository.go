package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/domain"
	"gorm.io/gorm"
)

// AuditLogFilter carries optional filter parameters for ListFiltered.
type AuditLogFilter struct {
	AdminID uuid.UUID
	From    *time.Time
	To      *time.Time
	Action  string
	Page    int
	Limit   int
}

// AdminAuditLogRepository defines the data access interface for admin audit logs.
type AdminAuditLogRepository interface {
	Create(ctx context.Context, log *domain.AdminAuditLog) error
	FindByAdminID(ctx context.Context, adminID uuid.UUID) ([]*domain.AdminAuditLog, error)
	FindRecent(ctx context.Context, limit int) ([]*domain.AdminAuditLog, error)
	ListFiltered(ctx context.Context, filter AuditLogFilter) ([]*domain.AdminAuditLog, int64, error)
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

// ListFiltered returns audit log entries for a specific admin user, optionally
// filtered by date range and action, with pagination. Results are ordered by
// created_at DESC.
func (r *adminAuditLogRepository) ListFiltered(ctx context.Context, filter AuditLogFilter) ([]*domain.AdminAuditLog, int64, error) {
	q := r.db.WithContext(ctx).Model(&domain.AdminAuditLog{}).Where("admin_id = ?", filter.AdminID)

	if filter.From != nil {
		q = q.Where("created_at >= ?", *filter.From)
	}
	if filter.To != nil {
		q = q.Where("created_at <= ?", *filter.To)
	}
	if filter.Action != "" {
		q = q.Where("action = ?", filter.Action)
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

	var logs []*domain.AdminAuditLog
	err := q.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&logs).Error
	if err != nil {
		return nil, 0, err
	}
	return logs, total, nil
}
