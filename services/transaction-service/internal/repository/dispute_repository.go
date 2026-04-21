package repository

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"gorm.io/gorm"
)

// ListDisputesFilter holds optional filters for the admin disputes list.
type ListDisputesFilter struct {
	OrderID  string
	UserID   string
	Status   string
	From     string // YYYY-MM-DD
	To       string // YYYY-MM-DD
	Page     int
	Limit    int
}

// DisputeRepository persists disputes.
type DisputeRepository interface {
	Create(ctx context.Context, d *domain.Dispute) error
	FindByID(ctx context.Context, id string) (*domain.Dispute, error)
	List(ctx context.Context, f ListDisputesFilter) ([]domain.Dispute, int64, error)
	Resolve(ctx context.Context, id string, notes string, resolvedByAdminID uuid.UUID) error
}

type disputeGormRepo struct {
	db *gorm.DB
}

// NewDisputeRepository constructs a DisputeRepository backed by GORM.
func NewDisputeRepository(db *gorm.DB) DisputeRepository {
	return &disputeGormRepo{db: db}
}

func (r *disputeGormRepo) Create(ctx context.Context, d *domain.Dispute) error {
	return r.db.WithContext(ctx).Create(d).Error
}

// FindByID loads a dispute with its parent order preloaded.
func (r *disputeGormRepo) FindByID(ctx context.Context, id string) (*domain.Dispute, error) {
	uid, err := parseUUID(id)
	if err != nil {
		return nil, err
	}
	var d domain.Dispute
	err = r.db.WithContext(ctx).
		Preload("Order").
		Where("id = ?", uid).
		First(&d).Error
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// List returns paginated disputes matching the filter.
func (r *disputeGormRepo) List(ctx context.Context, f ListDisputesFilter) ([]domain.Dispute, int64, error) {
	page := f.Page
	if page < 1 {
		page = 1
	}
	limit := f.Limit
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	q := r.db.WithContext(ctx).Model(&domain.Dispute{})

	if strings.TrimSpace(f.OrderID) != "" {
		if uid, err := uuid.Parse(strings.TrimSpace(f.OrderID)); err == nil {
			q = q.Where("order_id = ?", uid)
		}
	}
	if strings.TrimSpace(f.UserID) != "" {
		if uid, err := uuid.Parse(strings.TrimSpace(f.UserID)); err == nil {
			q = q.Where("opened_by_user_id = ?", uid)
		}
	}
	if strings.TrimSpace(f.Status) != "" {
		q = q.Where("status = ?", strings.TrimSpace(f.Status))
	}
	if strings.TrimSpace(f.From) != "" {
		if t, err := time.Parse("2006-01-02", f.From); err == nil {
			q = q.Where("created_at >= ?", t.UTC())
		}
	}
	if strings.TrimSpace(f.To) != "" {
		if t, err := time.Parse("2006-01-02", f.To); err == nil {
			q = q.Where("created_at < ?", t.UTC().Add(24*time.Hour))
		}
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []domain.Dispute
	err := q.Order("created_at DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// Resolve marks the dispute resolved with notes and the resolving admin's ID.
func (r *disputeGormRepo) Resolve(ctx context.Context, id string, notes string, resolvedByAdminID uuid.UUID) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&domain.Dispute{}).
		Where("id = ?", uid).
		Updates(map[string]interface{}{
			"status":                 string(domain.DisputeStatusResolved),
			"resolution_notes":       notes,
			"resolved_by_admin_id":   resolvedByAdminID,
			"resolved_at":            now,
			"updated_at":             now,
		}).Error
}
