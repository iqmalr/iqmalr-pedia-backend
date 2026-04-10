package domain

import (
	"time"

	"github.com/google/uuid"
)

// EmailStatus maps to the email_status enum in the DB.
type EmailStatus string

const (
	EmailStatusPending   EmailStatus = "pending"
	EmailStatusSent      EmailStatus = "sent"
	EmailStatusDelivered EmailStatus = "delivered"
	EmailStatusOpened    EmailStatus = "opened"
	EmailStatusClicked   EmailStatus = "clicked"
	EmailStatusBounced   EmailStatus = "bounced"
	EmailStatusFailed    EmailStatus = "failed"
	EmailStatusSpam      EmailStatus = "spam"
)

// EmailLog maps to the email_logs table.
type EmailLog struct {
	ID                uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	NotificationID    *uuid.UUID  `gorm:"type:uuid"                                      json:"notification_id,omitempty"`
	UserID            *uuid.UUID  `gorm:"type:uuid"                                      json:"user_id,omitempty"`
	Email             string      `gorm:"type:varchar(255);not null"                     json:"email"`
	Subject           string      `gorm:"type:varchar(255);not null"                     json:"subject"`
	Status            EmailStatus `gorm:"type:email_status;not null;default:pending"     json:"status"`
	Provider          string      `gorm:"type:varchar(50);not null"                      json:"provider"`
	ProviderMessageID *string     `gorm:"type:varchar(255)"                              json:"provider_message_id,omitempty"`
	ErrorMessage      *string     `gorm:"type:text"                                      json:"error_message,omitempty"`
	ErrorCode         *string     `gorm:"type:varchar(50)"                               json:"error_code,omitempty"`
	SentAt            *time.Time  `gorm:"type:timestamptz"                               json:"sent_at,omitempty"`
	DeliveredAt       *time.Time  `gorm:"type:timestamptz"                               json:"delivered_at,omitempty"`
	OpenedAt          *time.Time  `gorm:"type:timestamptz"                               json:"opened_at,omitempty"`
	ClickedAt         *time.Time  `gorm:"type:timestamptz"                               json:"clicked_at,omitempty"`
	OpenCount         int         `gorm:"not null;default:0"                             json:"open_count"`
	ClickCount        int         `gorm:"not null;default:0"                             json:"click_count"`
	CreatedAt         time.Time   `gorm:"not null;autoCreateTime"                        json:"created_at"`
	UpdatedAt         time.Time   `gorm:"not null;autoUpdateTime"                        json:"updated_at"`
}

func (EmailLog) TableName() string {
	return "email_logs"
}
