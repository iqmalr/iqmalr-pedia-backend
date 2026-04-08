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

// TransactionType mirrors transaction_type enum.
type TransactionType string

const (
	TransactionTypeEarning     TransactionType = "earning"
	TransactionTypeWithdrawal  TransactionType = "withdrawal"
	TransactionTypeRefund      TransactionType = "refund"
	TransactionTypeAdjustment  TransactionType = "adjustment"
	TransactionTypeFee       TransactionType = "fee"
	TransactionTypeBonus     TransactionType = "bonus"
	TransactionTypePenalty   TransactionType = "penalty"
)

// TransactionStatus mirrors transaction_status enum.
type TransactionStatus string

const (
	TransactionStatusPending    TransactionStatus = "pending"
	TransactionStatusProcessing TransactionStatus = "processing"
	TransactionStatusCompleted  TransactionStatus = "completed"
	TransactionStatusFailed     TransactionStatus = "failed"
	TransactionStatusCancelled  TransactionStatus = "cancelled"
)

// Transaction is a vendor ledger row (table: transactions).
type Transaction struct {
	ID                uuid.UUID         `gorm:"type:uuid;primaryKey" json:"id"`
	VendorID          uuid.UUID         `gorm:"type:uuid;not null;index" json:"vendor_id"`
	OrderID           *uuid.UUID        `gorm:"type:uuid;index" json:"order_id"`
	OrderItemID       *uuid.UUID        `gorm:"type:uuid;index" json:"order_item_id"`
	WithdrawalID      *uuid.UUID        `gorm:"type:uuid;index" json:"withdrawal_id"`
	TransactionNumber string            `gorm:"size:30;uniqueIndex;not null" json:"transaction_number"`
	Type              TransactionType   `gorm:"size:50;not null;index" json:"type"`
	Amount            decimal.Decimal   `gorm:"type:decimal(15,2);not null" json:"amount"`
	BalanceBefore     decimal.Decimal   `gorm:"type:decimal(15,2);not null" json:"balance_before"`
	BalanceAfter      decimal.Decimal   `gorm:"type:decimal(15,2);not null" json:"balance_after"`
	Currency          string            `gorm:"size:3;not null;default:IDR" json:"currency"`
	Status            TransactionStatus `gorm:"size:50;not null;default:completed;index" json:"status"`
	Description       string            `gorm:"type:text;not null" json:"description"`
	Metadata          datatypes.JSON    `gorm:"type:jsonb;default:'{}'" json:"metadata"`
	ScheduledAt       *time.Time        `json:"scheduled_at"`
	ProcessedAt       *time.Time        `json:"processed_at"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`

	OrderItem *OrderItem `gorm:"foreignKey:OrderItemID" json:"-"`
}

// BeforeCreate assigns UUID v7 when ID is zero.
func (t *Transaction) BeforeCreate(tx *gorm.DB) error {
	if t.ID != uuid.Nil {
		return nil
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	t.ID = id
	return nil
}

// TableName returns the DB table name.
func (Transaction) TableName() string { return "transactions" }

// GenerateTransactionNumber returns TRX-YYYYMMDD-XXXX.
func GenerateTransactionNumber(date time.Time, sequence int) string {
	if sequence < 0 {
		sequence = 0
	}
	if sequence > 9999 {
		sequence = 9999
	}
	return fmt.Sprintf("TRX-%s-%04d", date.UTC().Format("20060102"), sequence)
}
