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
	Folder  string
	Tags    string // comma-separated tag filter
	OwnerID string
	Page    int
	Limit   int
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
	// JSON tag filter: check if tags array contains the requested tags.
	if params.Tags != "" {
		for _, tag := range strings.Split(params.Tags, ",") {
			tag = strings.TrimSpace(tag)
			if tag != "" {
				q = q.Where("tags @> ?", fmt.Sprintf(`[%q]`, tag))
			}
		}
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("media_repository.List count: %w", err)
	}

	var files []*domain.MediaFile
	if err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&files).Error; err != nil {
		return nil, 0, fmt.Errorf("media_repository.List: %w", err)
	}
	return files, total, nil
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
