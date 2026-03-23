package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type VendorBankAccount struct {
	ID                 uuid.UUID      `gorm:"type:uuid;primaryKey"`
	VendorID           uuid.UUID      `gorm:"type:uuid;not null;index"`
	BankName           string         `gorm:"size:100;not null"`
	BankCode           string         `gorm:"size:10"`
	AccountHolderName  string         `gorm:"column:account_holder_name;size:255;not null"`
	PayoutAccountToken string         `gorm:"column:payout_account_token;size:512;not null"`
	Last4Digits        string         `gorm:"column:last_4_digits;size:4;not null"`
	IsPrimary          bool           `gorm:"not null;default:false"`
	IsVerified         bool           `gorm:"not null;default:false"`
	VerifiedAt         *time.Time
	VerifiedBy         *uuid.UUID `gorm:"type:uuid"`
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          gorm.DeletedAt `gorm:"index"`
}

func (VendorBankAccount) TableName() string {
	return "vendor_bank_accounts"
}
