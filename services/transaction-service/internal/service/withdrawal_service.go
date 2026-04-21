package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/repository"
)

const (
	minWithdrawalAmountIDR = 10_000
	withdrawalFixedFeeIDR  = 5_000
)

// WithdrawalService handles vendor withdrawal requests and admin processing.
type WithdrawalService interface {
	CreateWithdrawal(ctx context.Context, vendorID string, req dto.CreateWithdrawalRequest) (*dto.WithdrawalResponse, error)
	ListWithdrawals(ctx context.Context, vendorID string, query dto.ListWithdrawalsQuery) (*dto.WithdrawalListResponse, error)
	ProcessWithdrawal(ctx context.Context, adminID string, withdrawalID string, req dto.ProcessWithdrawalRequest) error
}

type withdrawalService struct {
	db           *gorm.DB
	withdrawals  repository.WithdrawalRepository
	transactions repository.TransactionRepository
	summary TransactionService
}

// NewWithdrawalService wires withdrawal persistence and balance checks.
func NewWithdrawalService(
	db *gorm.DB,
	w repository.WithdrawalRepository,
	t repository.TransactionRepository,
	summary TransactionService,
) WithdrawalService {
	return &withdrawalService{db: db, withdrawals: w, transactions: t, summary: summary}
}

func wdlBiz(code, msg string) error {
	return &BusinessError{Code: code, Msg: msg}
}

// stubBankDetails simulates Vendor Service bank account lookup (replace with HTTP client later).
func stubBankDetails(bankAccountID uuid.UUID) (bankName, accountNumber, accountHolder string, bankCode *string) {
	_ = bankAccountID
	return "BCA", "1234567890123", "PT Toko Demo Vendor", ptrStr("014")
}

func maskAccountNumber(full string) string {
	t := strings.TrimSpace(full)
	if len(t) <= 4 {
		return "****"
	}
	return "****" + t[len(t)-4:]
}

func (s *withdrawalService) CreateWithdrawal(ctx context.Context, vendorID string, req dto.CreateWithdrawalRequest) (*dto.WithdrawalResponse, error) {
	vid, err := uuid.Parse(strings.TrimSpace(vendorID))
	if err != nil {
		return nil, wdlBiz("INVALID_BODY", "invalid vendor id")
	}
	bankAccID, err := uuid.Parse(strings.TrimSpace(req.BankAccountID))
	if err != nil {
		return nil, wdlBiz("INVALID_BODY", "invalid bank_account_id")
	}
	amount := decimal.NewFromFloat(req.Amount)
	if amount.LessThan(decimal.NewFromInt(minWithdrawalAmountIDR)) {
		return nil, wdlBiz("WITHDRAWAL_MIN_AMOUNT", "below minimum withdrawal amount")
	}

	summ, err := s.summary.GetSummary(ctx, vendorID)
	if err != nil {
		return nil, err
	}
	avail := decimal.NewFromFloat(summ.AvailableBalance)
	if amount.GreaterThan(avail) {
		return nil, wdlBiz("WITHDRAWAL_INSUFFICIENT_BALANCE", "insufficient balance")
	}

	fee := decimal.NewFromInt(withdrawalFixedFeeIDR)
	net := amount.Sub(fee)
	if net.IsNegative() {
		return nil, wdlBiz("WITHDRAWAL_MIN_AMOUNT", "amount too low after fee")
	}

	bankName, acctNum, holder, bankCode := stubBankDetails(bankAccID)
	day := time.Now().UTC()
	seq, err := s.withdrawals.NextWithdrawalSequence(ctx, day)
	if err != nil {
		return nil, err
	}
	w := &domain.Withdrawal{
		VendorID:         vid,
		BankAccountID:    &bankAccID,
		WithdrawalNumber: domain.GenerateWithdrawalNumber(day, seq),
		RequestedAmount:  amount,
		Fee:              fee,
		NetAmount:        net,
		Currency:         "IDR",
		Status:           domain.WithdrawalStatusPending,
		BankName:         bankName,
		BankCode:         bankCode,
		AccountNumber:    acctNum,
		AccountHolder:    holder,
		Notes:            req.Notes,
	}
	if err := s.withdrawals.Create(ctx, w); err != nil {
		return nil, err
	}
	return toWithdrawalResponse(w, true), nil
}

func toWithdrawalResponse(w *domain.Withdrawal, mask bool) *dto.WithdrawalResponse {
	acct := w.AccountNumber
	if mask {
		acct = maskAccountNumber(w.AccountNumber)
	}
	amt, _ := w.RequestedAmount.Float64()
	fee, _ := w.Fee.Float64()
	net, _ := w.NetAmount.Float64()
	return &dto.WithdrawalResponse{
		ID:       w.ID.String(),
		VendorID: w.VendorID.String(),
		BankAccount: &dto.BankAccountBrief{
			BankName:      w.BankName,
			AccountNumber: acct,
			AccountHolder: w.AccountHolder,
		},
		Amount:    amt,
		AdminFee:  fee,
		NetAmount: net,
		Status:    string(w.Status),
		CreatedAt: w.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func (s *withdrawalService) ListWithdrawals(ctx context.Context, vendorID string, query dto.ListWithdrawalsQuery) (*dto.WithdrawalListResponse, error) {
	rows, total, err := s.withdrawals.FindByVendorID(ctx, vendorID, query)
	if err != nil {
		return nil, err
	}
	page := query.Page
	if page < 1 {
		page = 1
	}
	limit := query.Limit
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	pages := int(total) / limit
	if int(total)%limit != 0 {
		pages++
	}
	out := make([]dto.WithdrawalResponse, 0, len(rows))
	for i := range rows {
		out = append(out, *toWithdrawalResponse(&rows[i], true))
	}
	return &dto.WithdrawalListResponse{
		Withdrawals: out,
		Pagination: dto.PaginationMeta{
			Total:      total,
			Page:       page,
			Limit:      limit,
			TotalPages: pages,
		},
	}, nil
}

func (s *withdrawalService) ProcessWithdrawal(ctx context.Context, adminID string, withdrawalID string, req dto.ProcessWithdrawalRequest) error {
	adminUUID, err := uuid.Parse(strings.TrimSpace(adminID))
	if err != nil {
		return wdlBiz("INVALID_BODY", "invalid admin id")
	}
	w, err := s.withdrawals.FindByID(ctx, withdrawalID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return wdlBiz("NOT_FOUND", "withdrawal not found")
		}
		return err
	}

	st := strings.ToLower(strings.TrimSpace(req.Status))
	now := time.Now().UTC()

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var fresh domain.Withdrawal
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", w.ID).
			First(&fresh).Error; err != nil {
			return err
		}
		switch st {
		case "completed":
			if fresh.Status != domain.WithdrawalStatusPending && fresh.Status != domain.WithdrawalStatusApproved && fresh.Status != domain.WithdrawalStatusProcessing {
				return wdlBiz("WITHDRAWAL_INVALID_STATE", "withdrawal cannot be completed in current status")
			}
			tRepo := s.transactions.WithTx(tx)
			balBefore, err := latestBalanceForUpdate(tx, fresh.VendorID)
			if err != nil {
				return err
			}
			debit := fresh.NetAmount.Neg()
			balAfter := balBefore.Add(debit)
			day := time.Now().UTC()
			seq, err := tRepo.NextTransactionSequence(ctx, day)
			if err != nil {
				return err
			}
			tnum := domain.GenerateTransactionNumber(day, seq)
			wid := fresh.ID
			meta, _ := json.Marshal(map[string]interface{}{
				"withdrawal_number": fresh.WithdrawalNumber,
				"requested_amount":  fresh.RequestedAmount.StringFixed(2),
				"fee":               fresh.Fee.StringFixed(2),
				"net_amount":        fresh.NetAmount.StringFixed(2),
			})
			tr := &domain.Transaction{
				VendorID:          fresh.VendorID,
				WithdrawalID:      &wid,
				TransactionNumber: tnum,
				Type:              domain.TransactionTypeWithdrawal,
				Amount:            debit,
				BalanceBefore:     balBefore,
				BalanceAfter:      balAfter,
				Currency:          fresh.Currency,
				Status:            domain.TransactionStatusCompleted,
				Description:       "Penarikan dana #" + fresh.WithdrawalNumber,
				Metadata:          datatypes.JSON(meta),
				ProcessedAt:       &now,
			}
			if err := tRepo.Create(ctx, tr); err != nil {
				return err
			}
			updates := map[string]interface{}{
				"status":       string(domain.WithdrawalStatusCompleted),
				"completed_at": now,
				"processed_by": adminUUID,
				"processed_at": now,
				"updated_at":   now,
			}
			if req.TransactionReference != nil {
				updates["transfer_reference"] = *req.TransactionReference
			}
			if req.Notes != nil {
				updates["internal_notes"] = *req.Notes
			}
			return tx.WithContext(ctx).Model(&domain.Withdrawal{}).Where("id = ?", fresh.ID).Updates(updates).Error
		case "failed":
			updates := map[string]interface{}{
				"status":         string(domain.WithdrawalStatusFailed),
				"failed_at":      now,
				"processed_by":   adminUUID,
				"processed_at":   now,
				"failure_reason": "marked failed by admin",
				"updated_at":     now,
			}
			if req.Notes != nil {
				updates["failure_reason"] = *req.Notes
			}
			return tx.WithContext(ctx).Model(&domain.Withdrawal{}).Where("id = ?", fresh.ID).Updates(updates).Error
		case "rejected":
			updates := map[string]interface{}{
				"status":           string(domain.WithdrawalStatusRejected),
				"rejected_at":      now,
				"rejected_by":      adminUUID,
				"rejection_reason": "rejected by admin",
				"updated_at":       now,
			}
			if req.Notes != nil {
				updates["rejection_reason"] = *req.Notes
			}
			return tx.WithContext(ctx).Model(&domain.Withdrawal{}).Where("id = ?", fresh.ID).Updates(updates).Error
		default:
			return wdlBiz("INVALID_BODY", "invalid status")
		}
	})
}
