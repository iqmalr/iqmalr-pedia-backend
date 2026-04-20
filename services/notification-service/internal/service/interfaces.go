package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/notification-service/internal/dto"
)

// NotificationService defines business operations for user notifications.
type NotificationService interface {
	Send(ctx context.Context, req *dto.SendNotificationRequest) (*dto.SendNotificationResponse, error)
	SendBulk(ctx context.Context, req *dto.SendBulkRequest) (*dto.SendBulkResponse, error)
	TestNotification(ctx context.Context, req *dto.TestNotificationRequest) (*dto.TestNotificationResponse, error)
	GetStatistics(ctx context.Context, userID uuid.UUID) (*dto.NotificationStatisticsResponse, error)
	GetUserNotifications(ctx context.Context, userID uuid.UUID, q *dto.ListNotificationsRequest) (*dto.ListNotificationsResponse, error)
	MarkRead(ctx context.Context, userID, notificationID uuid.UUID) (*dto.MarkReadResponse, error)
	MarkAllRead(ctx context.Context, userID uuid.UUID) (*dto.MarkAllReadResponse, error)
	Delete(ctx context.Context, userID, notificationID uuid.UUID) (*dto.DeleteNotificationResponse, error)
	GetUnreadCount(ctx context.Context, userID uuid.UUID) (*dto.UnreadCountResponse, error)
}

// PreferenceService defines business operations for user notification preferences.
type PreferenceService interface {
	GetPreferences(ctx context.Context, userID uuid.UUID) (*dto.GetPreferencesResponse, error)
	UpdatePreferences(ctx context.Context, userID uuid.UUID, req *dto.UpdatePreferencesRequest) (*dto.UpdatePreferencesResponse, error)
}

// DeviceService defines business operations for device token registration.
type DeviceService interface {
	RegisterDevice(ctx context.Context, userID uuid.UUID, req *dto.RegisterDeviceRequest) (*dto.RegisterDeviceResponse, error)
	UnregisterDevice(ctx context.Context, userID uuid.UUID, deviceID string) (*dto.UnregisterDeviceResponse, error)
}

// TemplateService defines business operations for notification templates.
type TemplateService interface {
	List(ctx context.Context, filter dto.ListTemplatesRequest) (*dto.ListTemplatesResponse, error)
	CreateOrUpdate(ctx context.Context, req *dto.UpsertTemplateRequest) (*dto.UpsertTemplateResponse, error)
}
