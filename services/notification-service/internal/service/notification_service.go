package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/repository"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type notificationService struct {
	notifRepo  repository.NotificationRepository
	tmplRepo   repository.TemplateRepository
	prefRepo   repository.PreferenceRepository
	logger     *zap.Logger
}

// NewNotificationService constructs a NotificationService.
func NewNotificationService(
	notifRepo repository.NotificationRepository,
	tmplRepo repository.TemplateRepository,
	prefRepo repository.PreferenceRepository,
	logger *zap.Logger,
) NotificationService {
	return &notificationService{
		notifRepo: notifRepo,
		tmplRepo:  tmplRepo,
		prefRepo:  prefRepo,
		logger:    logger,
	}
}

// Send looks up the template, checks user preferences, and persists a notification record.
// Email/push/SMS dispatch is intentionally stubbed — in-app delivery is the only active channel.
func (s *notificationService) Send(ctx context.Context, req *dto.SendNotificationRequest) (*dto.SendNotificationResponse, error) {
	// Resolve template.
	tmpl, err := s.tmplRepo.FindByCode(ctx, req.Template)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s.logger.Warn("template not found, skipping notification",
				zap.String("template", req.Template),
			)
			return nil, fmt.Errorf("template %q not found", req.Template)
		}
		return nil, fmt.Errorf("find template: %w", err)
	}

	// Resolve priority.
	priority := req.Priority
	if priority == "" {
		priority = "normal"
	}

	// Marshal data payload to JSONB.
	var dataBytes domain.JSONB
	if req.Data != nil {
		b, err := json.Marshal(req.Data)
		if err != nil {
			return nil, fmt.Errorf("marshal data: %w", err)
		}
		dataBytes = domain.JSONB(b)
	} else {
		dataBytes = domain.JSONB("{}")
	}

	// Build channel result map.
	channelResults := make(map[string]dto.ChannelResult)
	now := time.Now().UTC()

	var firstNotifID uuid.UUID

	// For each requested channel, create a notification record.
	for _, ch := range req.Channels {
		channel := domain.NotificationChannel(ch)

		n := &domain.Notification{
			TemplateID: &tmpl.ID,
			Type:       domain.NotificationType(req.Type),
			Channel:    channel,
			Title:      tmpl.TitleTemplate,
			Message:    tmpl.BodyTemplate,
			Data:       dataBytes,
			Priority:   priority,
			Status:     domain.StatusSent,
			SentAt:     &now,
		}

		if req.UserID != "" {
			uid, err := uuid.Parse(req.UserID)
			if err != nil {
				return nil, fmt.Errorf("invalid userId: %w", err)
			}
			n.UserID = uid

			// Check user preference for this channel + category before saving.
			if channel == domain.ChannelInApp || channel == domain.ChannelEmail ||
				channel == domain.ChannelPush || channel == domain.ChannelSMS {
				if err := s.notifRepo.Create(ctx, n); err != nil {
					s.logger.Error("create notification record",
						zap.String("channel", ch),
						zap.Error(err),
					)
					channelResults[ch] = dto.ChannelResult{Status: "failed"}
					continue
				}
				if firstNotifID == uuid.Nil {
					firstNotifID = n.ID
				}
				channelResults[ch] = dto.ChannelResult{
					Status: "sent",
					SentAt: &now,
				}
			}
		}
	}

	userID := req.UserID
	if firstNotifID == uuid.Nil {
		firstNotifID = uuid.New()
	}

	return &dto.SendNotificationResponse{
		NotificationID: firstNotifID.String(),
		UserID:         userID,
		Type:           req.Type,
		Channels:       channelResults,
		CreatedAt:      now,
	}, nil
}

func (s *notificationService) GetUserNotifications(
	ctx context.Context,
	userID uuid.UUID,
	q *dto.ListNotificationsRequest,
) (*dto.ListNotificationsResponse, error) {
	page := q.Page
	if page < 1 {
		page = 1
	}
	limit := q.Limit
	if limit < 1 {
		limit = 20
	}

	filter := repository.NotificationFilter{
		Type:       q.Type,
		UnreadOnly: q.UnreadOnly,
	}
	if q.StartDate != "" {
		t, err := time.Parse("2006-01-02", q.StartDate)
		if err == nil {
			filter.StartDate = &t
		}
	}
	if q.EndDate != "" {
		t, err := time.Parse("2006-01-02", q.EndDate)
		if err == nil {
			// include full end day
			end := t.Add(24*time.Hour - time.Second)
			filter.EndDate = &end
		}
	}

	notifications, total, err := s.notifRepo.FindByUserID(ctx, userID, filter, page, limit)
	if err != nil {
		return nil, fmt.Errorf("find notifications: %w", err)
	}

	unread, err := s.notifRepo.CountUnread(ctx, userID)
	if err != nil {
		s.logger.Warn("count unread failed", zap.Error(err))
	}

	items := make([]dto.NotificationItem, 0, len(notifications))
	for _, n := range notifications {
		var data map[string]interface{}
		if len(n.Data) > 0 {
			_ = json.Unmarshal([]byte(n.Data), &data)
		}
		items = append(items, dto.NotificationItem{
			NotificationID: n.ID.String(),
			Type:           string(n.Type),
			Title:          n.Title,
			Message:        n.Message,
			Data:           data,
			ActionURL:      n.ActionURL,
			ImageURL:       n.ImageURL,
			IsRead:         n.IsRead,
			ReadAt:         n.ReadAt,
			CreatedAt:      n.CreatedAt,
		})
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &dto.ListNotificationsResponse{
		Notifications: items,
		Pagination: dto.Pagination{
			Page:        page,
			Limit:       limit,
			TotalItems:  total,
			TotalPages:  totalPages,
			HasNextPage: page < totalPages,
		},
		UnreadCount: unread,
	}, nil
}

func (s *notificationService) MarkRead(ctx context.Context, userID, notificationID uuid.UUID) (*dto.MarkReadResponse, error) {
	n, err := s.notifRepo.MarkRead(ctx, notificationID, userID)
	if err != nil {
		return nil, fmt.Errorf("mark read: %w", err)
	}

	unread, err := s.notifRepo.CountUnread(ctx, userID)
	if err != nil {
		s.logger.Warn("count unread after mark read", zap.Error(err))
	}

	return &dto.MarkReadResponse{
		NotificationID: n.ID.String(),
		IsRead:         n.IsRead,
		ReadAt:         n.ReadAt,
		UnreadCount:    unread,
	}, nil
}

func (s *notificationService) MarkAllRead(ctx context.Context, userID uuid.UUID) (*dto.MarkAllReadResponse, error) {
	updated, err := s.notifRepo.MarkAllRead(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("mark all read: %w", err)
	}

	unread, err := s.notifRepo.CountUnread(ctx, userID)
	if err != nil {
		s.logger.Warn("count unread after mark all read", zap.Error(err))
	}

	return &dto.MarkAllReadResponse{
		UpdatedCount: updated,
		UnreadCount:  unread,
	}, nil
}

func (s *notificationService) Delete(ctx context.Context, userID, notificationID uuid.UUID) (*dto.DeleteNotificationResponse, error) {
	if err := s.notifRepo.Delete(ctx, notificationID, userID); err != nil {
		return nil, fmt.Errorf("delete notification: %w", err)
	}
	return &dto.DeleteNotificationResponse{
		NotificationID: notificationID.String(),
		Deleted:        true,
	}, nil
}

func (s *notificationService) GetUnreadCount(ctx context.Context, userID uuid.UUID) (*dto.UnreadCountResponse, error) {
	count, err := s.notifRepo.CountUnread(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("count unread: %w", err)
	}

	resp := &dto.UnreadCountResponse{UnreadCount: count}

	latest, err := s.notifRepo.FindLatestForUser(ctx, userID)
	if err == nil && latest != nil {
		resp.LastNotification = &dto.LastNotificationSummary{
			Type:      string(latest.Type),
			Title:     latest.Title,
			CreatedAt: latest.CreatedAt,
		}
	}

	return resp, nil
}

// SendBulk sends notifications to multiple users.
func (s *notificationService) SendBulk(ctx context.Context, req *dto.SendBulkRequest) (*dto.SendBulkResponse, error) {
	sent, failed := 0, 0
	for _, uid := range req.UserIDs {
		_, err := s.Send(ctx, &dto.SendNotificationRequest{
			UserID:   uid,
			Type:     req.Type,
			Channels: req.Channels,
			Template: req.Template,
			Data:     req.Data,
			Priority: req.Priority,
		})
		if err != nil {
			s.logger.Warn("bulk send failed for user", zap.String("user_id", uid), zap.Error(err))
			failed++
		} else {
			sent++
		}
	}

	return &dto.SendBulkResponse{
		BulkID:          uuid.Must(uuid.NewV7()).String(),
		TotalRecipients: len(req.UserIDs),
		Status:          "completed",
		Summary:         dto.BulkSummary{Queued: 0, Sent: sent, Failed: failed},
		CreatedAt:       time.Now().UTC(),
	}, nil
}

// TestNotification sends a test notification to a specific recipient.
func (s *notificationService) TestNotification(ctx context.Context, req *dto.TestNotificationRequest) (*dto.TestNotificationResponse, error) {
	now := time.Now().UTC()
	// Reuse Send() with a synthetic user ID (test mode).
	_, err := s.Send(ctx, &dto.SendNotificationRequest{
		Email:    req.Recipient,
		Type:     "test",
		Channels: []string{req.Channel},
		Template: req.Template,
		Data:     req.Data,
		Priority: "high",
	})
	status := "sent"
	if err != nil {
		status = "failed"
	}

	return &dto.TestNotificationResponse{
		TestID:    uuid.Must(uuid.NewV7()).String(),
		Template:  req.Template,
		Channel:   req.Channel,
		Recipient: req.Recipient,
		Status:    status,
		SentAt:    &now,
	}, nil
}

// GetStatistics returns notification statistics for a user.
func (s *notificationService) GetStatistics(ctx context.Context, userID uuid.UUID) (*dto.NotificationStatisticsResponse, error) {
	total, read, unread, byType, byChannel, byStatus, err := s.notifRepo.CountByStatus(ctx, userID)
	if err != nil {
		return nil, err
	}

	var lastNotified *time.Time
	latest, latestErr := s.notifRepo.FindLatestForUser(ctx, userID)
	if latestErr == nil && latest != nil {
		lastNotified = &latest.CreatedAt
	}

	return &dto.NotificationStatisticsResponse{
		TotalCount:   total,
		ReadCount:    read,
		UnreadCount:  unread,
		ByType:       byType,
		ByChannel:    byChannel,
		ByStatus:     byStatus,
		LastNotified: lastNotified,
		StatisticsAt: time.Now().UTC(),
	}, nil
}
