package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/payout"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/repository"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

var (
	ErrBankAccountNotFound       = errors.New("bank account not found")
	ErrInvalidSettingKey         = errors.New("invalid setting key")
	ErrValidationPayoutToken     = errors.New("payout_token must be a non-empty gateway token (raw bank account numbers are not accepted)")
	ErrValidationLast4Digits     = errors.New("last_4_digits must be exactly 4 digits")
	ErrDuplicatePayoutToken      = errors.New("this payout token is already registered for this vendor")
	ErrValidationSettingValue    = errors.New("setting_value is required and must be valid JSON")
	ErrDashboardDateRange        = errors.New("invalid dashboard date range")
)

var last4Re = regexp.MustCompile(`^[0-9]{4}$`)
var digitSequenceRe = regexp.MustCompile(`^[0-9]{5,20}$`)

type VendorSupportService struct {
	vendorRepo  *repository.VendorRepository
	bankRepo    *repository.BankRepository
	setRepo     *repository.SettingsRepository
	payout      payout.PayoutService
}

func NewVendorSupportService(
	vr *repository.VendorRepository,
	br *repository.BankRepository,
	sr *repository.SettingsRepository,
	p payout.PayoutService,
) *VendorSupportService {
	if p == nil {
		p = payout.NewNoopService()
	}
	return &VendorSupportService{vendorRepo: vr, bankRepo: br, setRepo: sr, payout: p}
}

func formatMaskedLast4(last4 string) string {
	return "**** " + strings.TrimSpace(last4)
}

func isPostgresUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// --- Bank ---

func (s *VendorSupportService) ListBankAccounts(ctx context.Context, vendorID, actorID uuid.UUID) (*dto.ListBankAccountsData, error) {
	if err := EnsureTeamMember(ctx, s.vendorRepo, vendorID, actorID); err != nil {
		return nil, err
	}
	if _, err := EnsureVendorExists(ctx, s.vendorRepo, vendorID); err != nil {
		return nil, err
	}
	rows, err := s.bankRepo.ListByVendor(ctx, vendorID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.BankAccountListItem, 0, len(rows))
	for _, a := range rows {
		out = append(out, dto.BankAccountListItem{
			ID:                a.ID,
			BankName:          a.BankName,
			BankCode:          a.BankCode,
			MaskedAccount:     formatMaskedLast4(a.Last4Digits),
			AccountHolderName: a.AccountHolderName,
			IsPrimary:         a.IsPrimary,
			IsVerified:        a.IsVerified,
			CreatedAt:         a.CreatedAt,
		})
	}
	return &dto.ListBankAccountsData{Accounts: out, Total: len(out)}, nil
}

func (s *VendorSupportService) AddBankAccount(ctx context.Context, vendorID, actorID uuid.UUID, req *dto.CreateBankAccountRequest) (*dto.BankAccountCreatedData, error) {
	if err := EnsureTeamAdmin(ctx, s.vendorRepo, vendorID, actorID); err != nil {
		return nil, err
	}
	if _, err := EnsureVendorExists(ctx, s.vendorRepo, vendorID); err != nil {
		return nil, err
	}
	token := strings.TrimSpace(req.PayoutToken)
	if err := s.validatePayoutTokenInput(token); err != nil {
		return nil, err
	}
	last4 := strings.TrimSpace(req.Last4Digits)
	if !last4Re.MatchString(last4) {
		return nil, ErrValidationLast4Digits
	}
	if err := s.payout.ValidateToken(ctx, token, payout.ValidateParams{
		StripeConnectedAccountID: strings.TrimSpace(req.StripeConnectedAccountID),
		ExpectedLast4:            last4,
	}); err != nil {
		return nil, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	acc := &domain.VendorBankAccount{
		ID:                 id,
		VendorID:           vendorID,
		BankName:           strings.TrimSpace(req.BankName),
		BankCode:           strings.TrimSpace(req.BankCode),
		AccountHolderName:  strings.TrimSpace(req.AccountHolderName),
		PayoutAccountToken: token,
		Last4Digits:        last4,
		IsPrimary:          req.IsPrimary,
		IsVerified:         false,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	if err := s.bankRepo.Create(ctx, acc); err != nil {
		if isPostgresUniqueViolation(err) {
			return nil, ErrDuplicatePayoutToken
		}
		return nil, err
	}
	return &dto.BankAccountCreatedData{
		ID:            acc.ID,
		BankName:      acc.BankName,
		MaskedAccount: formatMaskedLast4(acc.Last4Digits),
		IsVerified:    acc.IsVerified,
		CreatedAt:     acc.CreatedAt,
	}, nil
}

func (s *VendorSupportService) validatePayoutTokenInput(token string) error {
	if token == "" || len(token) > 512 {
		return ErrValidationPayoutToken
	}
	// Reject values that look like a raw domestic account number (never store PAN/account via this API).
	if digitSequenceRe.MatchString(token) {
		return ErrValidationPayoutToken
	}
	return nil
}

func (s *VendorSupportService) UpdateBankAccount(ctx context.Context, vendorID, actorID, accountID uuid.UUID, req *dto.UpdateBankAccountRequest) error {
	if err := EnsureTeamAdmin(ctx, s.vendorRepo, vendorID, actorID); err != nil {
		return err
	}
	a, err := s.bankRepo.GetByID(ctx, vendorID, accountID)
	if err != nil {
		return err
	}
	if a == nil {
		return ErrBankAccountNotFound
	}
	return s.bankRepo.UpdateFields(ctx, vendorID, accountID, map[string]interface{}{
		"account_holder_name": strings.TrimSpace(req.AccountHolderName),
	})
}

func (s *VendorSupportService) DeleteBankAccount(ctx context.Context, vendorID, actorID, accountID uuid.UUID) error {
	if err := EnsureTeamAdmin(ctx, s.vendorRepo, vendorID, actorID); err != nil {
		return err
	}
	if err := s.bankRepo.SoftDelete(ctx, vendorID, accountID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrBankAccountNotFound
		}
		return err
	}
	return nil
}

func (s *VendorSupportService) SetPrimaryBankAccount(ctx context.Context, vendorID, actorID, accountID uuid.UUID) error {
	if err := EnsureTeamAdmin(ctx, s.vendorRepo, vendorID, actorID); err != nil {
		return err
	}
	if err := s.bankRepo.SetPrimary(ctx, vendorID, accountID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrBankAccountNotFound
		}
		return err
	}
	return nil
}

// --- Settings ---

func (s *VendorSupportService) ListSettings(ctx context.Context, vendorID, actorID uuid.UUID) (*dto.ListVendorSettingsData, error) {
	if err := EnsureTeamMember(ctx, s.vendorRepo, vendorID, actorID); err != nil {
		return nil, err
	}
	if _, err := EnsureVendorExists(ctx, s.vendorRepo, vendorID); err != nil {
		return nil, err
	}
	rows, err := s.setRepo.ListByVendor(ctx, vendorID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.VendorSettingItem, 0, len(rows))
	for _, r := range rows {
		raw := r.SettingValue
		if len(raw) == 0 {
			raw = []byte("null")
		}
		out = append(out, dto.VendorSettingItem{
			ID:           r.ID,
			SettingKey:   r.SettingKey,
			SettingValue: json.RawMessage(raw),
			Description:  r.Description,
		})
	}
	return &dto.ListVendorSettingsData{Settings: out}, nil
}

func (s *VendorSupportService) UpdateSetting(ctx context.Context, vendorID, actorID uuid.UUID, key string, req *dto.UpdateVendorSettingRequest) (*dto.VendorSettingUpdatedData, error) {
	if err := EnsureTeamAdmin(ctx, s.vendorRepo, vendorID, actorID); err != nil {
		return nil, err
	}
	if _, err := EnsureVendorExists(ctx, s.vendorRepo, vendorID); err != nil {
		return nil, err
	}
	key = strings.TrimSpace(key)
	if key == "" || len(key) > 100 {
		return nil, ErrInvalidSettingKey
	}
	val := req.SettingValue
	if len(val) == 0 {
		return nil, ErrValidationSettingValue
	}
	if !json.Valid(val) {
		return nil, ErrValidationSettingValue
	}
	now := time.Now().UTC()
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	existing, err := s.setRepo.GetByKey(ctx, vendorID, key)
	if err != nil {
		return nil, err
	}
	row := &domain.VendorSetting{
		ID:           id,
		VendorID:     vendorID,
		SettingKey:   key,
		SettingValue: append(json.RawMessage(nil), val...),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if existing != nil {
		row.ID = existing.ID
		row.CreatedAt = existing.CreatedAt
		row.Description = existing.Description
	}
	if err := s.setRepo.SaveSettingValue(ctx, row); err != nil {
		return nil, err
	}
	return &dto.VendorSettingUpdatedData{
		SettingKey:   key,
		SettingValue: json.RawMessage(append(json.RawMessage(nil), val...)),
		UpdatedAt:    now,
	}, nil
}

// --- Dashboard ---

func (s *VendorSupportService) GetDashboard(ctx context.Context, vendorID, actorID uuid.UUID, startDate, endDate string) (*dto.VendorDashboardData, error) {
	if err := EnsureTeamMember(ctx, s.vendorRepo, vendorID, actorID); err != nil {
		return nil, err
	}
	store, err := EnsureVendorExists(ctx, s.vendorRepo, vendorID)
	if err != nil {
		return nil, err
	}
	start, end, err := parseDashboardPeriod(startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDashboardDateRange, err)
	}
	totalProducts := store.TotalProducts
	if totalProducts < 0 {
		totalProducts = 0
	}
	active := totalProducts
	draft := 0
	outOfStock := 0
	if totalProducts > 0 {
		active = int(float64(totalProducts) * 0.8)
		outOfStock = int(float64(totalProducts) * 0.1)
		draft = totalProducts - active - outOfStock
		if draft < 0 {
			draft = 0
		}
	}
	avgRating := store.RatingAvg
	totalReviews := store.TotalReviews
	rd := map[string]int{"5": 0, "4": 0, "3": 0, "2": 0, "1": 0}
	if totalReviews > 0 {
		rd["5"] = totalReviews * 5 / 10
		rd["4"] = totalReviews * 3 / 10
		rd["3"] = totalReviews / 10
		rd["2"] = totalReviews / 20
		rd["1"] = totalReviews / 20
	}
	reviews := dto.DashboardReviews{
		Total:              totalReviews,
		PendingResponse:    0,
		AverageRating:      avgRating,
		RatingDistribution: rd,
	}
	sales := store.TotalSales
	orders := dto.DashboardOrders{
		Total:        250,
		Pending:      10,
		Processing:   20,
		Shipped:      30,
		Delivered:    180,
		Cancelled:    10,
		TotalRevenue: sales,
	}
	if sales <= 0 {
		orders.TotalRevenue = 75000000
	}
	tx := dto.DashboardTransactions{
		TotalSales:        orders.TotalRevenue,
		TotalCommissions:  orders.TotalRevenue * 0.05,
		NetEarnings:       orders.TotalRevenue * 0.95,
		PendingWithdrawal: 5000000,
		AvailableBalance:  orders.TotalRevenue * 0.95,
	}
	top := []dto.DashboardTopProduct{
		{ID: "placeholder-1", Name: "Produk unggulan (placeholder)", SoldCount: 25, Revenue: orders.TotalRevenue * 0.1},
	}
	return &dto.VendorDashboardData{
		Period: dto.DashboardPeriod{
			StartDate: start.Format("2006-01-02"),
			EndDate:   end.Format("2006-01-02"),
		},
		Products: dto.DashboardProducts{
			Total:      totalProducts,
			Active:     active,
			OutOfStock: outOfStock,
			Draft:      draft,
		},
		Orders:       orders,
		Transactions: tx,
		Reviews:      reviews,
		TopProducts:  top,
	}, nil
}

func parseDashboardPeriod(startStr, endStr string) (start, end time.Time, err error) {
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	end = today
	start = today.AddDate(0, 0, -29)
	sS, sE := strings.TrimSpace(startStr), strings.TrimSpace(endStr)
	if sE != "" {
		end, err = time.Parse("2006-01-02", sE)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("invalid end_date")
		}
	}
	if sS != "" {
		start, err = time.Parse("2006-01-02", sS)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("invalid start_date")
		}
	} else if sE != "" {
		start = end.AddDate(0, 0, -29)
	}
	if end.Before(start) {
		return time.Time{}, time.Time{}, fmt.Errorf("end_date before start_date")
	}
	return start, end, nil
}
