package domain

import (
	"time"

	"github.com/google/uuid"
)

// PushStatus maps to the push_status enum in the DB.
type PushStatus string

const (
	PushStatusPending   PushStatus = "pending"
	PushStatusSent      PushStatus = "sent"
	PushStatusDelivered PushStatus = "delivered"
	PushStatusOpened    PushStatus = "opened"
	PushStatusFailed    PushStatus = "failed"
)

// PushNotificationLog maps to the push_notification_logs table.
type PushNotificationLog struct {
	ID                uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	NotificationID    *uuid.UUID `gorm:"type:uuid"                                      json:"notification_id,omitempty"`
	UserID            uuid.UUID  `gorm:"type:uuid;not null;index"                       json:"user_id"`
	DeviceTokenID     *uuid.UUID `gorm:"type:uuid"                                      json:"device_token_id,omitempty"`
	Token             *string    `gorm:"type:varchar(500)"                              json:"token,omitempty"`
	Title             string     `gorm:"type:varchar(255);not null"                     json:"title"`
	Body              string     `gorm:"type:text;not null"                             json:"body"`
	Status            PushStatus `gorm:"type:push_status;not null;default:pending"      json:"status"`
	Provider          string     `gorm:"type:varchar(50);not null"                      json:"provider"`
	ProviderMessageID *string    `gorm:"type:varchar(255)"                              json:"provider_message_id,omitempty"`
	ErrorMessage      *string    `gorm:"type:text"                                      json:"error_message,omitempty"`
	ErrorCode         *string    `gorm:"type:varchar(50)"                               json:"error_code,omitempty"`
	SentAt            *time.Time `gorm:"type:timestamptz"                               json:"sent_at,omitempty"`
	DeliveredAt       *time.Time `gorm:"type:timestamptz"                               json:"delivered_at,omitempty"`
	OpenedAt          *time.Time `gorm:"type:timestamptz"                               json:"opened_at,omitempty"`
	CreatedAt         time.Time  `gorm:"not null;autoCreateTime"                        json:"created_at"`
	UpdatedAt         time.Time  `gorm:"not null;autoUpdateTime"                        json:"updated_at"`
}

func (PushNotificationLog) TableName() string {
	return "push_notification_logs"
}
