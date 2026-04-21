package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/repository"
)

// TransactionService exposes vendor ledger reads and earning accrual.
type TransactionService interface {
	GetTransactions(ctx context.Context, vendorID string, query dto.ListTransactionsQuery) (*dto.TransactionListResponse, error)
	GetSummary(ctx context.Context, vendorID string) (*dto.TransactionSummaryResponse, error)
	CreateVendorEarning(ctx context.Context, vendorID string, orderItemID string, orderNumber string, productName string, grossAmount decimal.Decimal, commissionRate float64) error
	AccrueVendorEarningsForPaidOrder(ctx context.Context, orderID string) error
}

type transactionService struct {
	db     *gorm.DB
	repo   repository.TransactionRepository
	orders repository.OrderRepository
	log    *zap.Logger
}

// NewTransactionService wires transaction persistence and order reads for accrual.
func NewTransactionService(db *gorm.DB, repo repository.TransactionRepository, orders repository.OrderRepository, log *zap.Logger) TransactionService {
	if log == nil {
		log = zap.NewNop()
	}
	return &transactionService{db: db, repo: repo, orders: orders, log: log}
}

func txnBiz(code, msg string) error {
	return &BusinessError{Code: code, Msg: msg}
}

func transactionTypeForAPI(t domain.TransactionType) string {
	if t == domain.TransactionTypeEarning {
		return "sale"
	}
	return string(t)
}

func latestBalanceForUpdate(tx *gorm.DB, vendorID uuid.UUID) (decimal.Decimal, error) {
	var last domain.Transaction
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("vendor_id = ?", vendorID).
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

// CreateVendorEarning posts one earning line with row lock on vendor ledger tail.
func (s *transactionService) CreateVendorEarning(ctx context.Context, vendorID string, orderItemID string, orderNumber string, productName string, grossAmount decimal.Decimal, commissionRate float64) error {
	vid, err := uuid.Parse(strings.TrimSpace(vendorID))
	if err != nil {
		return txnBiz("INVALID_BODY", "invalid vendor_id")
	}
	oiid, err := uuid.Parse(strings.TrimSpace(orderItemID))
	if err != nil {
		return txnBiz("INVALID_BODY", "invalid order_item_id")
	}
	if grossAmount.LessThanOrEqual(decimal.Zero) {
		return txnBiz("INVALID_BODY", "gross amount must be positive")
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		tRepo := s.repo.WithTx(tx)
		n, err := tRepo.CountEarningByOrderItemID(ctx, vid, oiid)
		if err != nil {
			return err
		}
		if n > 0 {
			return nil
		}

		balanceBefore, err := latestBalanceForUpdate(tx, vid)
		if err != nil {
			return err
		}

		fee := grossAmount.Mul(decimal.NewFromFloat(commissionRate)).Div(decimal.NewFromInt(100))
		net := grossAmount.Sub(fee)
		if net.IsNegative() {
			net = decimal.Zero
		}
		balanceAfter := balanceBefore.Add(net)

		day := time.Now().UTC()
		seq, err := tRepo.NextTransactionSequence(ctx, day)
		if err != nil {
			return err
		}
		tnum := domain.GenerateTransactionNumber(day, seq)

		meta := map[string]interface{}{
			"order_number":    orderNumber,
			"product_name":    productName,
			"gross_amount":    grossAmount.StringFixed(2),
			"fee_percentage":  commissionRate,
			"fee_amount":      fee.StringFixed(2),
			"net_amount":      net.StringFixed(2),
		}
		mb, _ := json.Marshal(meta)

		tr := &domain.Transaction{
			VendorID:          vid,
			OrderItemID:       &oiid,
			TransactionNumber: tnum,
			Type:              domain.TransactionTypeEarning,
			Amount:            net,
			BalanceBefore:     balanceBefore,
			BalanceAfter:      balanceAfter,
			Currency:          "IDR",
			Status:            domain.TransactionStatusCompleted,
			Description:       fmt.Sprintf("Penjualan #%s", orderNumber),
			Metadata:          datatypes.JSON(mb),
		}
		return tRepo.Create(ctx, tr)
	})
}

// AccrueVendorEarningsForPaidOrder creates earning rows for each order line (per vendor) in one DB transaction.
func (s *transactionService) AccrueVendorEarningsForPaidOrder(ctx context.Context, orderID string) error {
	o, err := s.orders.FindByID(ctx, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	const defaultCommissionPct = 5.0
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		tRepo := s.repo.WithTx(tx)
		oid := o.ID
		day := time.Now().UTC()
		seq, err := tRepo.NextTransactionSequence(ctx, day)
		if err != nil {
			return err
		}
		for i := range o.Items {
			it := o.Items[i]
			n, err := tRepo.CountEarningByOrderItemID(ctx, it.VendorID, it.ID)
			if err != nil {
				return err
			}
			if n > 0 {
				continue
			}
			gross := it.Subtotal
			var fee, net decimal.Decimal
			var rate float64
			if it.VendorAmount != nil {
				net = *it.VendorAmount
				fee = gross.Sub(net)
				if gross.IsZero() {
					rate = 0
				} else {
					rate, _ = fee.Div(gross).Mul(decimal.NewFromInt(100)).Float64()
				}
			} else {
				rate = defaultCommissionPct
				fee = gross.Mul(decimal.NewFromFloat(rate)).Div(decimal.NewFromInt(100))
				net = gross.Sub(fee)
			}
			if net.IsNegative() {
				net = decimal.Zero
			}
			balanceBefore, err := latestBalanceForUpdate(tx, it.VendorID)
			if err != nil {
				return err
			}
			balanceAfter := balanceBefore.Add(net)
			tnum := domain.GenerateTransactionNumber(day, seq)
			seq++
			oiid := it.ID
			meta := map[string]interface{}{
				"order_number":    o.OrderNumber,
				"product_name":    it.ProductName,
				"quantity":        it.Quantity,
				"gross_amount":    gross.StringFixed(2),
				"fee_percentage":  rate,
				"fee_amount":      fee.StringFixed(2),
				"net_amount":      net.StringFixed(2),
			}
			mb, _ := json.Marshal(meta)
			tr := &domain.Transaction{
				VendorID:          it.VendorID,
				OrderID:           &oid,
				OrderItemID:       &oiid,
				TransactionNumber: tnum,
				Type:              domain.TransactionTypeEarning,
				Amount:            net,
				BalanceBefore:     balanceBefore,
				BalanceAfter:      balanceAfter,
				Currency:          o.Currency,
				Status:            domain.TransactionStatusCompleted,
				Description:       fmt.Sprintf("Penjualan #%s", o.OrderNumber),
				Metadata:          datatypes.JSON(mb),
			}
			if err := tRepo.Create(ctx, tr); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *transactionService) GetTransactions(ctx context.Context, vendorID string, query dto.ListTransactionsQuery) (*dto.TransactionListResponse, error) {
	rows, total, err := s.repo.FindByVendorID(ctx, vendorID, query)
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
	out := make([]dto.TransactionItemResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, s.toTransactionItemResponse(r))
	}
	return &dto.TransactionListResponse{
		Transactions: out,
		Pagination: dto.PaginationMeta{
			Total:      total,
			Page:       page,
			Limit:      limit,
			TotalPages: pages,
		},
	}, nil
}

func (s *transactionService) toTransactionItemResponse(r domain.Transaction) dto.TransactionItemResponse {
	var meta map[string]interface{}
	_ = json.Unmarshal(r.Metadata, &meta)
	gross := r.Amount
	feeAmt := decimal.Zero
	net := r.Amount
	rate := 0.0
	if g, ok := meta["gross_amount"].(string); ok {
		if d, err := decimal.NewFromString(g); err == nil {
			gross = d
		}
	}
	if f, ok := meta["fee_amount"].(string); ok {
		if d, err := decimal.NewFromString(f); err == nil {
			feeAmt = d
		}
	}
	if n, ok := meta["net_amount"].(string); ok {
		if d, err := decimal.NewFromString(n); err == nil {
			net = d
		}
	}
	if rp, ok := meta["fee_percentage"].(float64); ok {
		rate = rp
	}

	var brief *dto.OrderItemBrief
	if r.OrderItem != nil {
		brief = &dto.OrderItemBrief{
			OrderID:     r.OrderItem.OrderID.String(),
			ProductName: r.OrderItem.ProductName,
		}
		if r.OrderItem.Order != nil {
			brief.OrderNumber = r.OrderItem.Order.OrderNumber
		}
	}

	gf, _ := gross.Float64()
	ff, _ := feeAmt.Float64()
	nf, _ := net.Float64()
	return dto.TransactionItemResponse{
		ID:               r.ID.String(),
		VendorID:         r.VendorID.String(),
		OrderItem:        brief,
		Type:             transactionTypeForAPI(r.Type),
		Amount:           gf,
		CommissionRate:   rate,
		CommissionAmount: ff,
		NetAmount:        nf,
		Status:           string(r.Status),
		Description:      r.Description,
		CreatedAt:        r.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func (s *transactionService) GetSummary(ctx context.Context, vendorID string) (*dto.TransactionSummaryResponse, error) {
	return s.repo.GetSummary(ctx, vendorID)
}
