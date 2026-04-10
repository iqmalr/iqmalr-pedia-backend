package domain

import (
	"time"

	"github.com/google/uuid"
)

// SMSStatus maps to the sms_status enum in the DB.
type SMSStatus string

const (
	SMSStatusPending   SMSStatus = "pending"
	SMSStatusSent      SMSStatus = "sent"
	SMSStatusDelivered SMSStatus = "delivered"
	SMSStatusFailed    SMSStatus = "failed"
)

// SMSLog maps to the sms_logs table.
type SMSLog struct {
	ID                uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	NotificationID    *uuid.UUID `gorm:"type:uuid"                                      json:"notification_id,omitempty"`
	UserID            *uuid.UUID `gorm:"type:uuid"                                      json:"user_id,omitempty"`
	Phone             string     `gorm:"type:varchar(20);not null"                      json:"phone"`
	Message           string     `gorm:"type:text;not null"                             json:"message"`
	Status            SMSStatus  `gorm:"type:sms_status;not null;default:pending"       json:"status"`
	Provider          string     `gorm:"type:varchar(50);not null"                      json:"provider"`
	ProviderMessageID *string    `gorm:"type:varchar(255)"                              json:"provider_message_id,omitempty"`
	Cost              *float64   `gorm:"type:decimal(10,4)"                             json:"cost,omitempty"`
	Currency          string     `gorm:"type:varchar(3);default:USD"                    json:"currency"`
	Segments          int        `gorm:"default:1"                                      json:"segments"`
	ErrorMessage      *string    `gorm:"type:text"                                      json:"error_message,omitempty"`
	ErrorCode         *string    `gorm:"type:varchar(50)"                               json:"error_code,omitempty"`
	SentAt            *time.Time `gorm:"type:timestamptz"                               json:"sent_at,omitempty"`
	DeliveredAt       *time.Time `gorm:"type:timestamptz"                               json:"delivered_at,omitempty"`
	CreatedAt         time.Time  `gorm:"not null;autoCreateTime"                        json:"created_at"`
	UpdatedAt         time.Time  `gorm:"not null;autoUpdateTime"                        json:"updated_at"`
}

func (SMSLog) TableName() string {
	return "sms_logs"
}
