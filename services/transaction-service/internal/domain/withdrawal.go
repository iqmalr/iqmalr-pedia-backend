// Package domain defines pure data structs for the transaction-service.
// Schema is managed by golang-migrate (migrations/000001_init.up.sql).
// GORM tags are retained for repository queries but AutoMigrate is NOT used.
package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// WithdrawalStatus mirrors withdrawal_status enum.
type WithdrawalStatus string

const (
	WithdrawalStatusPending    WithdrawalStatus = "pending"
	WithdrawalStatusApproved   WithdrawalStatus = "approved"
	WithdrawalStatusProcessing WithdrawalStatus = "processing"
	WithdrawalStatusCompleted  WithdrawalStatus = "completed"
	WithdrawalStatusFailed     WithdrawalStatus = "failed"
	WithdrawalStatusCancelled  WithdrawalStatus = "cancelled"
	WithdrawalStatusRejected   WithdrawalStatus = "rejected"
)

// Withdrawal is a vendor withdrawal request (table: withdrawals).
type Withdrawal struct {
	ID               uuid.UUID         `gorm:"type:uuid;primaryKey" json:"id"`
	VendorID         uuid.UUID         `gorm:"type:uuid;not null;index" json:"vendor_id"`
	BankAccountID    *uuid.UUID        `gorm:"type:uuid;index" json:"bank_account_id"`
	WithdrawalNumber string            `gorm:"size:20;uniqueIndex;not null" json:"withdrawal_number"`
	RequestedAmount  decimal.Decimal   `gorm:"type:decimal(15,2);not null" json:"requested_amount"`
	Fee              decimal.Decimal   `gorm:"type:decimal(15,2);not null;default:0" json:"fee"`
	NetAmount        decimal.Decimal   `gorm:"type:decimal(15,2);not null" json:"net_amount"`
	Currency         string            `gorm:"size:3;not null;default:IDR" json:"currency"`
	Status           WithdrawalStatus  `gorm:"size:50;not null;default:pending;index" json:"status"`
	BankName         string            `gorm:"size:100;not null" json:"bank_name"`
	BankCode         *string           `gorm:"size:10" json:"bank_code"`
	AccountNumber    string            `gorm:"size:50;not null" json:"account_number"`
	AccountHolder    string            `gorm:"size:255;not null" json:"account_holder"`
	TransferReference *string        `gorm:"size:255" json:"transfer_reference"`
	TransferReceipt  *string           `gorm:"size:500" json:"transfer_receipt"`
	ApprovedBy       *uuid.UUID        `gorm:"type:uuid" json:"approved_by"`
	ApprovedAt       *time.Time        `json:"approved_at"`
	ProcessedBy      *uuid.UUID        `gorm:"type:uuid" json:"processed_by"`
	ProcessedAt      *time.Time        `json:"processed_at"`
	CompletedAt      *time.Time        `json:"completed_at"`
	FailedAt         *time.Time        `json:"failed_at"`
	FailureReason    *string           `gorm:"type:text" json:"failure_reason"`
	FailureCode      *string           `gorm:"size:50" json:"failure_code"`
	RejectedBy       *uuid.UUID        `gorm:"type:uuid" json:"rejected_by"`
	RejectedAt       *time.Time        `json:"rejected_at"`
	RejectionReason  *string           `gorm:"type:text" json:"rejection_reason"`
	Notes            *string           `gorm:"type:text" json:"notes"`
	InternalNotes    *string           `gorm:"type:text" json:"internal_notes"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
}

// BeforeCreate assigns UUID v7 when ID is zero.
func (w *Withdrawal) BeforeCreate(tx *gorm.DB) error {
	if w.ID != uuid.Nil {
		return nil
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	w.ID = id
	return nil
}

// TableName returns the DB table name.
func (Withdrawal) TableName() string { return "withdrawals" }

// GenerateWithdrawalNumber returns WDR-YYYYMMDD-XXXX.
func GenerateWithdrawalNumber(date time.Time, sequence int) string {
	if sequence < 0 {
		sequence = 0
	}
	if sequence > 9999 {
		sequence = 9999
	}
	return fmt.Sprintf("WDR-%s-%04d", date.UTC().Format("20060102"), sequence)
}
