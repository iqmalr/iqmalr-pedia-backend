package domain

import (
	"time"

	"github.com/google/uuid"
)

// NotificationType maps to the notification_type enum in the DB.
type NotificationType string

const (
	TypeOrderCreated        NotificationType = "order.created"
	TypeOrderConfirmed      NotificationType = "order.confirmed"
	TypeOrderShipped        NotificationType = "order.shipped"
	TypeOrderDelivered      NotificationType = "order.delivered"
	TypeOrderCancelled      NotificationType = "order.cancelled"
	TypePaymentPending      NotificationType = "payment.pending"
	TypePaymentSuccess      NotificationType = "payment.success"
	TypePaymentFailed       NotificationType = "payment.failed"
	TypePaymentRefunded     NotificationType = "payment.refunded"
	TypeShippingProcessing  NotificationType = "shipping.processing"
	TypeShippingShipped     NotificationType = "shipping.shipped"
	TypeShippingDelivered   NotificationType = "shipping.delivered"
	TypePromotionNew        NotificationType = "promotion.new"
	TypePromotionEnding     NotificationType = "promotion.ending"
	TypeReviewRequest       NotificationType = "review.request"
	TypeReviewReplied       NotificationType = "review.replied"
	TypeSystemMaintenance   NotificationType = "system.maintenance"
	TypeSystemAnnouncement  NotificationType = "system.announcement"
	TypeAccountVerify       NotificationType = "account.verify"
	TypeAccountPasswordReset NotificationType = "account.password_reset"
	TypeVendorApproved      NotificationType = "vendor.approved"
	TypeVendorRejected      NotificationType = "vendor.rejected"
	TypeVendorNewOrder      NotificationType = "vendor.new_order"
	TypeVendorWithdrawal    NotificationType = "vendor.withdrawal"
)

// NotificationChannel maps to the notification_channel enum in the DB.
type NotificationChannel string

const (
	ChannelInApp NotificationChannel = "in_app"
	ChannelEmail NotificationChannel = "email"
	ChannelPush  NotificationChannel = "push"
	ChannelSMS   NotificationChannel = "sms"
)

// NotificationStatus maps to the notification_status enum in the DB.
type NotificationStatus string

const (
	StatusPending   NotificationStatus = "pending"
	StatusSent      NotificationStatus = "sent"
	StatusDelivered NotificationStatus = "delivered"
	StatusFailed    NotificationStatus = "failed"
	StatusBounced   NotificationStatus = "bounced"
)

// Notification maps to the notifications table.
type Notification struct {
	ID           uuid.UUID           `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TemplateID   *uuid.UUID          `gorm:"type:uuid"                                      json:"template_id,omitempty"`
	UserID       uuid.UUID           `gorm:"type:uuid;not null;index"                       json:"user_id"`
	Type         NotificationType    `gorm:"type:notification_type;not null"                json:"type"`
	Channel      NotificationChannel `gorm:"type:notification_channel;not null;default:in_app" json:"channel"`
	Title        string              `gorm:"type:varchar(255);not null"                     json:"title"`
	Message      string              `gorm:"type:text;not null"                             json:"message"`
	Data         JSONB               `gorm:"type:jsonb;default:'{}'"                        json:"data"`
	ActionURL    *string             `gorm:"type:varchar(500)"                              json:"action_url,omitempty"`
	ImageURL     *string             `gorm:"type:varchar(500)"                              json:"image_url,omitempty"`
	Priority     string              `gorm:"type:varchar(20);not null;default:normal"       json:"priority"`
	IsRead       bool                `gorm:"not null;default:false"                         json:"is_read"`
	ReadAt       *time.Time          `gorm:"type:timestamptz"                               json:"read_at,omitempty"`
	Status       NotificationStatus  `gorm:"type:notification_status;not null;default:pending" json:"status"`
	SentAt       *time.Time          `gorm:"type:timestamptz"                               json:"sent_at,omitempty"`
	DeliveredAt  *time.Time          `gorm:"type:timestamptz"                               json:"delivered_at,omitempty"`
	ErrorMessage *string             `gorm:"type:text"                                      json:"error_message,omitempty"`
	RetryCount   int                 `gorm:"not null;default:0"                             json:"retry_count"`
	LastRetryAt  *time.Time          `gorm:"type:timestamptz"                               json:"last_retry_at,omitempty"`
	ScheduledAt  *time.Time          `gorm:"type:timestamptz"                               json:"scheduled_at,omitempty"`
	ExpiresAt    *time.Time          `gorm:"type:timestamptz"                               json:"expires_at,omitempty"`
	CreatedAt    time.Time           `gorm:"not null;autoCreateTime"                        json:"created_at"`
	UpdatedAt    time.Time           `gorm:"not null;autoUpdateTime"                        json:"updated_at"`

	// Associations (not a DB foreign key — loaded manually when needed)
	Template *NotificationTemplate `gorm:"foreignKey:TemplateID" json:"template,omitempty"`
}

func (Notification) TableName() string {
	return "notifications"
}
