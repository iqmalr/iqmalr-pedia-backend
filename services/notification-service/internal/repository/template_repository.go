package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// TemplateFilter holds optional query filters for List.
type TemplateFilter struct {
	Channel  string
	Category string
}

// TemplateRepository defines read/write operations on the notification_templates table.
type TemplateRepository interface {
	FindByCode(ctx context.Context, code string) (*domain.NotificationTemplate, error)
	FindByID(ctx context.Context, id uuid.UUID) (*domain.NotificationTemplate, error)
	List(ctx context.Context, filter TemplateFilter, page, limit int) ([]*domain.NotificationTemplate, int64, error)
	// Upsert creates a template if the code does not exist, otherwise updates it.
	Upsert(ctx context.Context, t *domain.NotificationTemplate) error
}

type templateRepository struct {
	db *gorm.DB
}

// NewTemplateRepository constructs a GORM-backed TemplateRepository.
func NewTemplateRepository(db *gorm.DB) TemplateRepository {
	return &templateRepository{db: db}
}

func (r *templateRepository) FindByCode(ctx context.Context, code string) (*domain.NotificationTemplate, error) {
	var t domain.NotificationTemplate
	err := r.db.WithContext(ctx).
		Where("code = ? AND is_active = TRUE", code).
		First(&t).Error
	if err != nil {
		return nil, fmt.Errorf("template findByCode %q: %w", code, err)
	}
	return &t, nil
}

func (r *templateRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.NotificationTemplate, error) {
	var t domain.NotificationTemplate
	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&t).Error
	if err != nil {
		return nil, fmt.Errorf("template findByID: %w", err)
	}
	return &t, nil
}

func (r *templateRepository) List(
	ctx context.Context,
	filter TemplateFilter,
	page, limit int,
) ([]*domain.NotificationTemplate, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	offset := (page - 1) * limit

	q := r.db.WithContext(ctx).Model(&domain.NotificationTemplate{})

	if filter.Category != "" {
		q = q.Where("category = ?", filter.Category)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("template count: %w", err)
	}

	var templates []*domain.NotificationTemplate
	if err := q.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&templates).Error; err != nil {
		return nil, 0, fmt.Errorf("template list: %w", err)
	}
	return templates, total, nil
}

func (r *templateRepository) Upsert(ctx context.Context, t *domain.NotificationTemplate) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	// ON CONFLICT on code: update all non-primary-key columns.
	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "code"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"name", "category", "title_template", "body_template",
				"email_subject", "email_html", "email_plain",
				"push_title", "push_body", "sms_template",
				"variables", "is_active", "updated_at",
			}),
		}).
		Create(t).Error
	if err != nil {
		return fmt.Errorf("template upsert: %w", err)
	}
	return nil
}
