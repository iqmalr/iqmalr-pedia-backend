package repository

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/dto"
	"gorm.io/gorm"
)

// TransactionRepository persists vendor ledger transactions.
type TransactionRepository interface {
	WithTx(tx *gorm.DB) TransactionRepository
	Create(ctx context.Context, t *domain.Transaction) error
	FindByVendorID(ctx context.Context, vendorID string, query dto.ListTransactionsQuery) ([]domain.Transaction, int64, error)
	GetLatestBalance(ctx context.Context, vendorID string) (decimal.Decimal, error)
	GetSummary(ctx context.Context, vendorID string) (*dto.TransactionSummaryResponse, error)
	NextTransactionSequence(ctx context.Context, day time.Time) (int, error)
	CountEarningByOrderItemID(ctx context.Context, vendorID, orderItemID uuid.UUID) (int64, error)
}

type transactionGormRepo struct {
	db *gorm.DB
}

// NewTransactionRepository constructs a TransactionRepository.
func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionGormRepo{db: db}
}

func (r *transactionGormRepo) WithTx(tx *gorm.DB) TransactionRepository {
	if tx == nil {
		return r
	}
	return &transactionGormRepo{db: tx}
}

func (r *transactionGormRepo) Create(ctx context.Context, t *domain.Transaction) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func parseVendorUUID(vendorID string) (uuid.UUID, error) {
	return uuid.Parse(strings.TrimSpace(vendorID))
}

func mapQueryTypeToDB(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "sale", "earning":
		return string(domain.TransactionTypeEarning)
	case "commission":
		return string(domain.TransactionTypeFee)
	case "refund":
		return string(domain.TransactionTypeRefund)
	case "withdrawal":
		return string(domain.TransactionTypeWithdrawal)
	default:
		return strings.TrimSpace(t)
	}
}

func (r *transactionGormRepo) FindByVendorID(ctx context.Context, vendorID string, query dto.ListTransactionsQuery) ([]domain.Transaction, int64, error) {
	vid, err := parseVendorUUID(vendorID)
	if err != nil {
		return nil, 0, err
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

	q := r.db.WithContext(ctx).Model(&domain.Transaction{}).Where("vendor_id = ?", vid)
	if mt := mapQueryTypeToDB(query.Type); mt != "" {
		q = q.Where("type = ?", mt)
	}
	if st := strings.TrimSpace(query.Status); st != "" {
		q = q.Where("status = ?", st)
	}
	if query.StartDate != "" {
		if t, err := time.Parse("2006-01-02", query.StartDate); err == nil {
			q = q.Where("created_at >= ?", t.UTC())
		}
	}
	if query.EndDate != "" {
		if t, err := time.Parse("2006-01-02", query.EndDate); err == nil {
			q = q.Where("created_at < ?", t.UTC().Add(24*time.Hour))
		}
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []domain.Transaction
	err = q.Preload("OrderItem").Preload("OrderItem.Order").
		Order("created_at DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&rows).Error
	return rows, total, err
}

func (r *transactionGormRepo) GetLatestBalance(ctx context.Context, vendorID string) (decimal.Decimal, error) {
	vid, err := parseVendorUUID(vendorID)
	if err != nil {
		return decimal.Zero, err
	}
	var last domain.Transaction
	err = r.db.WithContext(ctx).
		Where("vendor_id = ?", vid).
		Order("created_at DESC").
		First(&last).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return decimal.Zero, nil
	}
	if err != nil {
		return decimal.Zero, err
	}
	return last.BalanceAfter, nil
}

func (r *transactionGormRepo) GetSummary(ctx context.Context, vendorID string) (*dto.TransactionSummaryResponse, error) {
	vid, err := parseVendorUUID(vendorID)
	if err != nil {
		return nil, err
	}

	type rowAgg struct {
		TotalSales       float64
		TotalRefunds     float64
		TotalCommissions float64
		TotalWithdrawals float64
		PendingWdr       float64
	}

	var agg rowAgg
	// PostgreSQL JSON metadata; COALESCE gross from metadata or fall back to amount+fee for older rows
	sql := `
SELECT
  COALESCE(SUM(CASE
    WHEN type = 'earning' AND status = 'completed' THEN
      COALESCE(NULLIF(metadata->>'gross_amount','')::numeric, amount + COALESCE(NULLIF(metadata->>'fee_amount','')::numeric, 0))
    ELSE 0 END), 0)::float8 AS total_sales,
  COALESCE(SUM(CASE
    WHEN type = 'refund' AND status = 'completed' THEN ABS(amount)
    ELSE 0 END), 0)::float8 AS total_refunds,
  COALESCE(SUM(CASE
    WHEN type = 'earning' AND status = 'completed' THEN
      COALESCE(NULLIF(metadata->>'fee_amount','')::numeric, 0)
    ELSE 0 END), 0)::float8 AS total_commissions,
  COALESCE(SUM(CASE
    WHEN type = 'withdrawal' AND status = 'completed' THEN ABS(amount)
    ELSE 0 END), 0)::float8 AS total_withdrawals,
  COALESCE((SELECT SUM(requested_amount) FROM withdrawals w
    WHERE w.vendor_id = ? AND w.status IN ('pending','approved','processing')), 0)::float8 AS pending_wdr
FROM transactions
WHERE vendor_id = ?
`
	if err := r.db.WithContext(ctx).Raw(sql, vid, vid).Scan(&agg).Error; err != nil {
		return nil, err
	}

	bal, err := r.GetLatestBalance(ctx, vendorID)
	if err != nil {
		return nil, err
	}
	avail, _ := bal.Float64()

	net := agg.TotalSales - agg.TotalRefunds - agg.TotalCommissions - agg.TotalWithdrawals

	return &dto.TransactionSummaryResponse{
		TotalSales:        agg.TotalSales,
		TotalRefunds:      agg.TotalRefunds,
		TotalCommissions:  agg.TotalCommissions,
		TotalWithdrawals:  agg.TotalWithdrawals,
		NetEarnings:       net,
		PendingAmount:     agg.PendingWdr,
		AvailableBalance:  avail,
	}, nil
}

func (r *transactionGormRepo) NextTransactionSequence(ctx context.Context, day time.Time) (int, error) {
	prefix := "TRX-" + day.UTC().Format("20060102") + "-"
	var lastRows []domain.Transaction
	err := r.db.WithContext(ctx).Model(&domain.Transaction{}).
		Where("transaction_number LIKE ?", prefix+"%").
		Order("transaction_number DESC").
		Limit(1).
		Find(&lastRows).Error
	if err != nil {
		return 0, err
	}
	if len(lastRows) == 0 {
		return 1, nil
	}
	last := lastRows[0].TransactionNumber
	parts := strings.Split(last, "-")
	if len(parts) != 3 {
		return 1, nil
	}
	seq, err := strconv.Atoi(parts[2])
	if err != nil || seq < 0 {
		return 1, nil
	}
	if seq >= 9999 {
		return 9999, fmt.Errorf("transaction sequence exhausted for day")
	}
	return seq + 1, nil
}

func (r *transactionGormRepo) CountEarningByOrderItemID(ctx context.Context, vendorID, orderItemID uuid.UUID) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&domain.Transaction{}).
		Where("vendor_id = ? AND order_item_id = ? AND type = ?", vendorID, orderItemID, domain.TransactionTypeEarning).
		Count(&n).Error
	return n, err
}
