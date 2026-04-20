// Package domain defines pure data structs for the transaction-service.
// Schema is managed by golang-migrate (migrations/000001_init.up.sql).
// GORM tags are retained for repository queries but AutoMigrate is NOT used.
package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// PaymentRecordType mirrors payment_type enum on payments table.
type PaymentRecordType string

const (
	PaymentRecordTypePayment       PaymentRecordType = "payment"
	PaymentRecordTypeRefund        PaymentRecordType = "refund"
	PaymentRecordTypePartialRefund PaymentRecordType = "partial_refund"
	PaymentRecordTypeChargeback    PaymentRecordType = "chargeback"
)

// Payment is a payment row (table: payments). Status uses PaymentStatus from order.go (shared enum).
type Payment struct {
	ID                 uuid.UUID         `gorm:"type:uuid;primaryKey" json:"id"`
	OrderID            uuid.UUID         `gorm:"type:uuid;not null;index" json:"order_id"`
	PaymentNumber      string            `gorm:"size:30;uniqueIndex;not null" json:"payment_number"`
	ReferenceNumber    *string           `gorm:"size:100;index" json:"reference_number"`
	PaymentMethodID    uuid.UUID         `gorm:"type:uuid;not null" json:"payment_method_id"`
	PaymentMethodCode  string            `gorm:"size:50;not null" json:"payment_method_code"`
	PaymentMethodName  string            `gorm:"size:100;not null" json:"payment_method_name"`
	Provider           string            `gorm:"size:50;not null;index" json:"provider"`
	ProviderPaymentID  *string           `gorm:"size:255;index" json:"provider_payment_id"`
	ProviderResponse   datatypes.JSON    `gorm:"type:jsonb" json:"provider_response"`
	Type               PaymentRecordType `gorm:"size:30;not null;default:payment" json:"type"`
	Amount             decimal.Decimal   `gorm:"type:decimal(15,2);not null" json:"amount"`
	Fee                decimal.Decimal   `gorm:"type:decimal(15,2);not null;default:0" json:"fee"`
	NetAmount          decimal.Decimal   `gorm:"type:decimal(15,2);not null" json:"net_amount"`
	Currency           string            `gorm:"size:3;not null;default:IDR" json:"currency"`
	Status             PaymentStatus     `gorm:"size:30;not null;default:pending;index" json:"status"`
	PaymentDetails     datatypes.JSON    `gorm:"type:jsonb;default:'{}'" json:"payment_details"`
	PaidAt             *time.Time        `json:"paid_at"`
	ExpiredAt          *time.Time        `json:"expired_at"`
	CancelledAt        *time.Time        `json:"cancelled_at"`
	RefundedAt         *time.Time        `json:"refunded_at"`
	VerifiedAt         *time.Time        `json:"verified_at"`
	VerifiedBy         *uuid.UUID        `gorm:"type:uuid" json:"verified_by"`
	Notes              *string           `gorm:"type:text" json:"notes"`
	FailureReason      *string           `gorm:"type:text" json:"failure_reason"`
	FailureCode        *string           `gorm:"size:50" json:"failure_code"`
	CallbackReceivedAt *time.Time        `json:"callback_received_at"`
	CallbackData       datatypes.JSON    `gorm:"type:jsonb" json:"callback_data"`
	CreatedAt          time.Time         `json:"created_at"`
	UpdatedAt          time.Time         `json:"updated_at"`

	Order *Order `gorm:"foreignKey:OrderID" json:"-"`
}

// BeforeCreate assigns UUID v7 when ID is zero.
func (p *Payment) BeforeCreate(tx *gorm.DB) error {
	if p.ID != uuid.Nil {
		return nil
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	p.ID = id
	return nil
}

// TableName returns the DB table name.
func (Payment) TableName() string { return "payments" }

// PaymentMethod is master data (table: payment_methods).
type PaymentMethod struct {
	ID            uuid.UUID        `gorm:"type:uuid;primaryKey" json:"id"`
	Code          string           `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Name          string           `gorm:"size:100;not null" json:"name"`
	Type          string           `gorm:"size:50;not null;index" json:"type"`
	Provider      string           `gorm:"size:50;not null" json:"provider"`
	FeeType       string           `gorm:"size:20;not null;default:percentage" json:"fee_type"`
	FeePercentage decimal.Decimal  `gorm:"type:decimal(5,2);not null;default:0" json:"fee_percentage"`
	FeeFixed      decimal.Decimal  `gorm:"type:decimal(15,2);not null;default:0" json:"fee_fixed"`
	MinAmount     decimal.Decimal  `gorm:"type:decimal(15,2);not null;default:0" json:"min_amount"`
	MaxAmount     *decimal.Decimal `gorm:"type:decimal(15,2)" json:"max_amount"`
	Config        datatypes.JSON   `gorm:"type:jsonb;default:'{}'" json:"config"`
	IconURL       *string          `gorm:"size:500" json:"icon_url"`
	Description   *string          `gorm:"type:text" json:"description"`
	Instructions  *string          `gorm:"type:text" json:"instructions"`
	IsActive      bool             `gorm:"not null;default:true" json:"is_active"`
	SortOrder     int              `gorm:"not null;default:0" json:"sort_order"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
}

// BeforeCreate assigns UUID v7 when ID is zero.
func (m *PaymentMethod) BeforeCreate(tx *gorm.DB) error {
	if m.ID != uuid.Nil {
		return nil
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	m.ID = id
	return nil
}

// TableName returns the DB table name.
func (PaymentMethod) TableName() string { return "payment_methods" }

// GeneratePaymentNumber returns PAY-YYYYMMDD-XXXX (4-digit sequence for that day).
func GeneratePaymentNumber(date time.Time, sequence int) string {
	if sequence < 0 {
		sequence = 0
	}
	if sequence > 9999 {
		sequence = 9999
	}
	return fmt.Sprintf("PAY-%s-%04d", date.UTC().Format("20060102"), sequence)
}
