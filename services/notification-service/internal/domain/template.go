package domain

import (
	"time"

	"github.com/google/uuid"
)

// NotificationCategory maps to the notification_category enum in the DB.
type NotificationCategory string

const (
	CategoryOrder     NotificationCategory = "order"
	CategoryPayment   NotificationCategory = "payment"
	CategoryShipping  NotificationCategory = "shipping"
	CategoryPromotion NotificationCategory = "promotion"
	CategoryReview    NotificationCategory = "review"
	CategorySystem    NotificationCategory = "system"
	CategoryAccount   NotificationCategory = "account"
	CategoryVendor    NotificationCategory = "vendor"
)

// NotificationTemplate maps to the notification_templates table.
type NotificationTemplate struct {
	ID            uuid.UUID            `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Code          string               `gorm:"type:varchar(100);uniqueIndex;not null"          json:"code"`
	Name          string               `gorm:"type:varchar(255);not null"                      json:"name"`
	Category      NotificationCategory `gorm:"type:notification_category;not null"             json:"category"`
	TitleTemplate string               `gorm:"type:text;not null"                              json:"title_template"`
	BodyTemplate  string               `gorm:"type:text;not null"                              json:"body_template"`
	EmailSubject  *string              `gorm:"type:varchar(255)"                               json:"email_subject,omitempty"`
	EmailHTML     *string              `gorm:"type:text"                                       json:"email_html,omitempty"`
	EmailPlain    *string              `gorm:"type:text"                                       json:"email_plain,omitempty"`
	PushTitle     *string              `gorm:"type:text"                                       json:"push_title,omitempty"`
	PushBody      *string              `gorm:"type:text"                                       json:"push_body,omitempty"`
	SMSTemplate   *string              `gorm:"type:text"                                       json:"sms_template,omitempty"`
	Variables     JSON                 `gorm:"type:jsonb;default:'[]'"                         json:"variables"`
	IsActive      bool                 `gorm:"not null;default:true"                           json:"is_active"`
	CreatedAt     time.Time            `gorm:"not null;autoCreateTime"                         json:"created_at"`
	UpdatedAt     time.Time            `gorm:"not null;autoUpdateTime"                         json:"updated_at"`
}

func (NotificationTemplate) TableName() string {
	return "notification_templates"
}
