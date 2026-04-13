package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/media-service/internal/domain"
	"gorm.io/gorm"
)

// ListParams carries filter and pagination parameters for listing media files.
type ListParams struct {
	Folder       string
	Tags         string // comma-separated tag filter
	OwnerID      string
	ResourceType string // image | video | raw
	StartDate    string // RFC3339 or YYYY-MM-DD
	EndDate      string // RFC3339 or YYYY-MM-DD
	Sort         string // field name, prefix "-" for DESC
	Page         int
	Limit        int
}

// MediaRepository defines the persistence contract for media files.
type MediaRepository interface {
	Create(ctx context.Context, m *domain.MediaFile) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.MediaFile, error)
	List(ctx context.Context, params ListParams) ([]*domain.MediaFile, int64, error)
	Update(ctx context.Context, m *domain.MediaFile) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
}

type mediaRepository struct {
	db *gorm.DB
}

// NewMediaRepository constructs a GORM-backed MediaRepository.
func NewMediaRepository(db *gorm.DB) MediaRepository {
	return &mediaRepository{db: db}
}

func (r *mediaRepository) Create(ctx context.Context, m *domain.MediaFile) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return fmt.Errorf("media_repository.Create: %w", err)
	}
	return nil
}

func (r *mediaRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.MediaFile, error) {
	var m domain.MediaFile
	err := r.db.WithContext(ctx).
		Preload("Variants").
		Where("id = ? AND deleted_at IS NULL", id).
		First(&m).Error
	if err != nil {
		return nil, fmt.Errorf("media_repository.GetByID: %w", err)
	}
	return &m, nil
}

func (r *mediaRepository) List(ctx context.Context, params ListParams) ([]*domain.MediaFile, int64, error) {
	page := params.Page
	limit := params.Limit
	if page <= 0 {
		page = 1
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	q := r.db.WithContext(ctx).Model(&domain.MediaFile{}).Where("deleted_at IS NULL")

	if params.Folder != "" {
		q = q.Where("folder = ?", params.Folder)
	}
	if params.OwnerID != "" {
		ownerUUID, err := uuid.Parse(params.OwnerID)
		if err == nil {
			q = q.Where("owner_id = ?", ownerUUID)
		}
	}
	if params.ResourceType != "" {
		q = q.Where("resource_type = ?", params.ResourceType)
	}
	// JSON tag filter: check if tags array contains the requested tags.
	if params.Tags != "" {
		for _, tag := range strings.Split(params.Tags, ",") {
			tag = strings.TrimSpace(tag)
			if tag != "" {
				q = q.Where("tags @> ?", fmt.Sprintf(`[%q]`, tag))
			}
		}
	}
	if params.StartDate != "" {
		if t, err := parseDate(params.StartDate); err == nil {
			q = q.Where("created_at >= ?", t)
		}
	}
	if params.EndDate != "" {
		if t, err := parseDate(params.EndDate); err == nil {
			// Include everything up to the end of the given day.
			q = q.Where("created_at <= ?", t.Add(24*time.Hour-time.Nanosecond))
		}
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("media_repository.List count: %w", err)
	}

	order := buildOrder(params.Sort)
	var files []*domain.MediaFile
	if err := q.Order(order).Limit(limit).Offset(offset).Find(&files).Error; err != nil {
		return nil, 0, fmt.Errorf("media_repository.List: %w", err)
	}
	return files, total, nil
}

// parseDate parses a date string that is either RFC3339 or YYYY-MM-DD.
func parseDate(s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	return time.Parse("2006-01-02", s)
}

// buildOrder translates a sort parameter (e.g. "-createdAt", "fileSize") to a
// SQL ORDER BY clause. Unknown or empty values default to "created_at DESC".
func buildOrder(sort string) string {
	allowed := map[string]string{
		"createdAt":  "created_at",
		"fileSize":   "file_size",
		"format":     "format",
		"folder":     "folder",
	}
	if sort == "" {
		return "created_at DESC"
	}
	desc := strings.HasPrefix(sort, "-")
	field := strings.TrimPrefix(sort, "-")
	col, ok := allowed[field]
	if !ok {
		return "created_at DESC"
	}
	if desc {
		return col + " DESC"
	}
	return col + " ASC"
}

func (r *mediaRepository) Update(ctx context.Context, m *domain.MediaFile) error {
	if err := r.db.WithContext(ctx).Save(m).Error; err != nil {
		return fmt.Errorf("media_repository.Update: %w", err)
	}
	return nil
}

func (r *mediaRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	if err := r.db.WithContext(ctx).
		Model(&domain.MediaFile{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Update("deleted_at", now).Error; err != nil {
		return fmt.Errorf("media_repository.SoftDelete: %w", err)
	}
	return nil
}
