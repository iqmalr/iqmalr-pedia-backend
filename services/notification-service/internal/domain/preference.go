package domain

import (
	"time"

	"github.com/google/uuid"
)

// NotificationPreference maps to the notification_preferences table.
// Each JSONB column holds a channel map: {"in_app": bool, "email": bool, "push": bool, "sms": bool}.
type NotificationPreference struct {
	ID                  uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID              uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex"                 json:"user_id"`
	OrderUpdates        JSONB      `gorm:"type:jsonb;not null;default:'{\"in_app\":true,\"email\":true,\"push\":true,\"sms\":false}'" json:"order_updates"`
	PaymentUpdates      JSONB      `gorm:"type:jsonb;not null;default:'{\"in_app\":true,\"email\":true,\"push\":true,\"sms\":true}'"  json:"payment_updates"`
	ShippingUpdates     JSONB      `gorm:"type:jsonb;not null;default:'{\"in_app\":true,\"email\":true,\"push\":true,\"sms\":true}'"  json:"shipping_updates"`
	Promotions          JSONB      `gorm:"type:jsonb;not null;default:'{\"in_app\":true,\"email\":true,\"push\":false,\"sms\":false}'" json:"promotions"`
	Reviews             JSONB      `gorm:"type:jsonb;not null;default:'{\"in_app\":true,\"email\":true,\"push\":true,\"sms\":false}'"  json:"reviews"`
	System              JSONB      `gorm:"type:jsonb;not null;default:'{\"in_app\":true,\"email\":true,\"push\":true,\"sms\":false}'"  json:"system"`
	Account             JSONB      `gorm:"type:jsonb;not null;default:'{\"in_app\":true,\"email\":true,\"push\":true,\"sms\":true}'"   json:"account"`
	Vendor              JSONB      `gorm:"type:jsonb;not null;default:'{\"in_app\":true,\"email\":true,\"push\":true,\"sms\":false}'"  json:"vendor"`
	QuietHoursEnabled   bool       `gorm:"not null;default:false"                         json:"quiet_hours_enabled"`
	QuietHoursStart     *string    `gorm:"type:time"                                      json:"quiet_hours_start,omitempty"`
	QuietHoursEnd       *string    `gorm:"type:time"                                      json:"quiet_hours_end,omitempty"`
	QuietHoursTimezone  string     `gorm:"type:varchar(50);default:'Asia/Jakarta'"        json:"quiet_hours_timezone"`
	CreatedAt           time.Time  `gorm:"not null;autoCreateTime"                        json:"created_at"`
	UpdatedAt           time.Time  `gorm:"not null;autoUpdateTime"                        json:"updated_at"`
}

func (NotificationPreference) TableName() string {
	return "notification_preferences"
}
