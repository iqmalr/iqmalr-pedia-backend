package dto

import (
	"time"

	"github.com/google/uuid"
)

// ---- List ----

// ListNotificationsRequest holds query parameters for GET /notifications.
type ListNotificationsRequest struct {
	Page       int    `form:"page"       binding:"omitempty,min=1"`
	Limit      int    `form:"limit"      binding:"omitempty,min=1,max=100"`
	Type       string `form:"type"       binding:"omitempty"`
	UnreadOnly bool   `form:"unreadOnly" binding:"omitempty"`
	StartDate  string `form:"startDate"  binding:"omitempty"`
	EndDate    string `form:"endDate"    binding:"omitempty"`
}

// NotificationItem is a single entry in the list response.
type NotificationItem struct {
	NotificationID string                 `json:"notificationId"`
	Type           string                 `json:"type"`
	Title          string                 `json:"title"`
	Message        string                 `json:"message"`
	Data           map[string]interface{} `json:"data"`
	ActionURL      *string                `json:"actionUrl"`
	ImageURL       *string                `json:"imageUrl"`
	IsRead         bool                   `json:"isRead"`
	ReadAt         *time.Time             `json:"readAt"`
	CreatedAt      time.Time              `json:"createdAt"`
}

// ListNotificationsResponse wraps the list and pagination.
type ListNotificationsResponse struct {
	Notifications []NotificationItem `json:"notifications"`
	Pagination    Pagination         `json:"pagination"`
	UnreadCount   int64              `json:"unreadCount"`
}

// ---- Mark Read ----

// MarkReadResponse is returned by PUT /notifications/{id}/read.
type MarkReadResponse struct {
	NotificationID string     `json:"notificationId"`
	IsRead         bool       `json:"isRead"`
	ReadAt         *time.Time `json:"readAt"`
	UnreadCount    int64      `json:"unreadCount"`
}

// MarkAllReadResponse is returned by PUT /notifications/read-all.
type MarkAllReadResponse struct {
	UpdatedCount int64 `json:"updatedCount"`
	UnreadCount  int64 `json:"unreadCount"`
}

// ---- Delete ----

// DeleteNotificationResponse is returned by DELETE /notifications/{id}.
type DeleteNotificationResponse struct {
	NotificationID string `json:"notificationId"`
	Deleted        bool   `json:"deleted"`
}

// ---- Unread Count ----

// LastNotificationSummary is a lightweight summary of the latest notification.
type LastNotificationSummary struct {
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"createdAt"`
}

// UnreadCountResponse is returned by GET /notifications/unread-count.
type UnreadCountResponse struct {
	UnreadCount      int64                    `json:"unreadCount"`
	LastNotification *LastNotificationSummary `json:"lastNotification,omitempty"`
}

// ---- URI / Path params ----

// NotificationIDUri holds the {notificationId} path parameter.
type NotificationIDUri struct {
	NotificationID uuid.UUID `uri:"notificationId" binding:"required,uuid"`
}
