package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/domain"
	"gorm.io/gorm"
)

// NotificationFilter holds optional filters for FindByUserID.
type NotificationFilter struct {
	Type       string
	UnreadOnly bool
	StartDate  *time.Time
	EndDate    *time.Time
}

// NotificationRepository defines read/write operations on the notifications table.
type NotificationRepository interface {
	Create(ctx context.Context, n *domain.Notification) error
	CreateBulk(ctx context.Context, notifications []*domain.Notification) error
	FindByUserID(ctx context.Context, userID uuid.UUID, filter NotificationFilter, page, limit int) ([]*domain.Notification, int64, error)
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Notification, error)
	MarkRead(ctx context.Context, id, userID uuid.UUID) (*domain.Notification, error)
	MarkAllRead(ctx context.Context, userID uuid.UUID) (int64, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error
	CountUnread(ctx context.Context, userID uuid.UUID) (int64, error)
	CountByStatus(ctx context.Context, userID uuid.UUID) (total, read, unread int64, byType, byChannel, byStatus map[string]int64, err error)
	FindLatestForUser(ctx context.Context, userID uuid.UUID) (*domain.Notification, error)
}

type notificationRepository struct {
	db *gorm.DB
}

// NewNotificationRepository constructs a GORM-backed NotificationRepository.
func NewNotificationRepository(db *gorm.DB) NotificationRepository {
	return &notificationRepository{db: db}
}

func (r *notificationRepository) Create(ctx context.Context, n *domain.Notification) error {
	if err := r.db.WithContext(ctx).Create(n).Error; err != nil {
		return fmt.Errorf("notification create: %w", err)
	}
	return nil
}

func (r *notificationRepository) FindByUserID(
	ctx context.Context,
	userID uuid.UUID,
	filter NotificationFilter,
	page, limit int,
) ([]*domain.Notification, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	offset := (page - 1) * limit

	q := r.db.WithContext(ctx).Model(&domain.Notification{}).
		Where("user_id = ?", userID).
		Where("channel = ?", domain.ChannelInApp)

	if filter.Type != "" {
		q = q.Where("type = ?", filter.Type)
	}
	if filter.UnreadOnly {
		q = q.Where("is_read = FALSE")
	}
	if filter.StartDate != nil {
		q = q.Where("created_at >= ?", filter.StartDate)
	}
	if filter.EndDate != nil {
		q = q.Where("created_at <= ?", filter.EndDate)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("notification count: %w", err)
	}

	var notifications []*domain.Notification
	if err := q.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&notifications).Error; err != nil {
		return nil, 0, fmt.Errorf("notification find: %w", err)
	}
	return notifications, total, nil
}

func (r *notificationRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Notification, error) {
	var n domain.Notification
	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&n).Error
	if err != nil {
		return nil, fmt.Errorf("notification findByID: %w", err)
	}
	return &n, nil
}

func (r *notificationRepository) MarkRead(ctx context.Context, id, userID uuid.UUID) (*domain.Notification, error) {
	now := time.Now().UTC()
	result := r.db.WithContext(ctx).
		Model(&domain.Notification{}).
		Where("id = ? AND user_id = ?", id, userID).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": now,
		})
	if result.Error != nil {
		return nil, fmt.Errorf("notification markRead: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, fmt.Errorf("notification not found or not owned by user")
	}
	return r.FindByID(ctx, id)
}

func (r *notificationRepository) MarkAllRead(ctx context.Context, userID uuid.UUID) (int64, error) {
	now := time.Now().UTC()
	result := r.db.WithContext(ctx).
		Model(&domain.Notification{}).
		Where("user_id = ? AND is_read = FALSE", userID).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": now,
		})
	if result.Error != nil {
		return 0, fmt.Errorf("notification markAllRead: %w", result.Error)
	}
	return result.RowsAffected, nil
}

func (r *notificationRepository) Delete(ctx context.Context, id, userID uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&domain.Notification{})
	if result.Error != nil {
		return fmt.Errorf("notification delete: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("notification not found or not owned by user")
	}
	return nil
}

func (r *notificationRepository) CountUnread(ctx context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.Notification{}).
		Where("user_id = ? AND is_read = FALSE AND channel = ?", userID, domain.ChannelInApp).
		Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("notification countUnread: %w", err)
	}
	return count, nil
}

func (r *notificationRepository) CreateBulk(ctx context.Context, notifications []*domain.Notification) error {
	if len(notifications) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&notifications).Error
}

func (r *notificationRepository) CountByStatus(ctx context.Context, userID uuid.UUID) (total, read, unread int64, byType, byChannel, byStatus map[string]int64, err error) {
	q := r.db.WithContext(ctx).Model(&domain.Notification{}).Where("user_id = ?", userID)

	if err = q.Count(&total).Error; err != nil {
		return
	}
	if err = q.Where("is_read = TRUE").Count(&read).Error; err != nil {
		return
	}
	unread = total - read

	byType = make(map[string]int64)
	byChannel = make(map[string]int64)
	byStatus = make(map[string]int64)

	type kv struct {
		Key   string
		Count int64
	}

	var typeRows []kv
	r.db.WithContext(ctx).Model(&domain.Notification{}).
		Select("type as key, count(*) as count").
		Where("user_id = ?", userID).
		Group("type").Scan(&typeRows)
	for _, row := range typeRows {
		byType[row.Key] = row.Count
	}

	var channelRows []kv
	r.db.WithContext(ctx).Model(&domain.Notification{}).
		Select("channel as key, count(*) as count").
		Where("user_id = ?", userID).
		Group("channel").Scan(&channelRows)
	for _, row := range channelRows {
		byChannel[row.Key] = row.Count
	}

	var statusRows []kv
	r.db.WithContext(ctx).Model(&domain.Notification{}).
		Select("status as key, count(*) as count").
		Where("user_id = ?", userID).
		Group("status").Scan(&statusRows)
	for _, row := range statusRows {
		byStatus[row.Key] = row.Count
	}

	return
}

func (r *notificationRepository) FindLatestForUser(ctx context.Context, userID uuid.UUID) (*domain.Notification, error) {
	var n domain.Notification
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND channel = ?", userID, domain.ChannelInApp).
		Order("created_at DESC").
		First(&n).Error
	if err != nil {
		return nil, fmt.Errorf("notification findLatest: %w", err)
	}
	return &n, nil
}
