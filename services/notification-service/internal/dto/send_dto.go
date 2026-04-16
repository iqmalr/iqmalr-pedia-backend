package dto

import "time"

// SendNotificationRequest is the body for POST /notifications/send (internal).
type SendNotificationRequest struct {
	UserID      string                 `json:"userId"       binding:"omitempty"`
	Email       string                 `json:"email"        binding:"omitempty,email"`
	Phone       string                 `json:"phone"        binding:"omitempty"`
	Type        string                 `json:"type"         binding:"required"`
	Channels    []string               `json:"channels"     binding:"required,min=1"`
	Template    string                 `json:"template"     binding:"required"`
	Data        map[string]interface{} `json:"data"         binding:"required"`
	Priority    string                 `json:"priority"     binding:"omitempty,oneof=low normal high"`
	ScheduledAt *time.Time             `json:"scheduledAt"  binding:"omitempty"`
}

// ChannelResult holds delivery result for a single channel.
type ChannelResult struct {
	Status    string     `json:"status"`
	MessageID string     `json:"messageId,omitempty"`
	SentAt    *time.Time `json:"sentAt,omitempty"`
}

// SendNotificationResponse is returned by POST /notifications/send.
type SendNotificationResponse struct {
	NotificationID string                   `json:"notificationId"`
	UserID         string                   `json:"userId"`
	Type           string                   `json:"type"`
	Channels       map[string]ChannelResult `json:"channels"`
	CreatedAt      time.Time                `json:"createdAt"`
}

// SendBulkRequest is the body for POST /notifications/send-bulk.
type SendBulkRequest struct {
	UserIDs     []string               `json:"userIds"      binding:"omitempty"`
	UserSegment *string                `json:"userSegment"  binding:"omitempty"`
	Type        string                 `json:"type"         binding:"required"`
	Channels    []string               `json:"channels"     binding:"required,min=1"`
	Template    string                 `json:"template"     binding:"required"`
	Data        map[string]interface{} `json:"data"         binding:"required"`
	Priority    string                 `json:"priority"     binding:"omitempty,oneof=low normal high"`
}

// BulkSummary is the status breakdown within SendBulkResponse.
type BulkSummary struct {
	Queued int `json:"queued"`
	Sent   int `json:"sent"`
	Failed int `json:"failed"`
}

// SendBulkResponse is returned by POST /notifications/send-bulk.
type SendBulkResponse struct {
	BulkID          string      `json:"bulkId"`
	TotalRecipients int         `json:"totalRecipients"`
	Status          string      `json:"status"`
	Summary         BulkSummary `json:"summary"`
	CreatedAt       time.Time   `json:"createdAt"`
}

// TestNotificationRequest is the body for POST /notifications/test.
type TestNotificationRequest struct {
	Template  string                 `json:"template"  binding:"required"`
	Channel   string                 `json:"channel"   binding:"required"`
	Recipient string                 `json:"recipient" binding:"required"`
	Data      map[string]interface{} `json:"data"      binding:"omitempty"`
}

// TestNotificationResponse is returned by POST /notifications/test.
type TestNotificationResponse struct {
	TestID    string     `json:"testId"`
	Template  string     `json:"template"`
	Channel   string     `json:"channel"`
	Recipient string     `json:"recipient"`
	Status    string     `json:"status"`
	SentAt    *time.Time `json:"sentAt,omitempty"`
}

// NotificationStatisticsResponse is returned by GET /notifications/statistics.
type NotificationStatisticsResponse struct {
	TotalCount   int64            `json:"totalCount"`
	ReadCount    int64            `json:"readCount"`
	UnreadCount  int64            `json:"unreadCount"`
	ByType       map[string]int64 `json:"byType"`
	ByChannel    map[string]int64 `json:"byChannel"`
	ByStatus     map[string]int64 `json:"byStatus"`
	LastNotified *time.Time       `json:"lastNotified,omitempty"`
	StatisticsAt time.Time        `json:"statisticsAt"`
}
