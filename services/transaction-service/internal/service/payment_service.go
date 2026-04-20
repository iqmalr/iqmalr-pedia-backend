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

	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/config"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/repository"
	stripegw "github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/stripe"
)

// PaymentService handles payment methods, processing, and Stripe webhooks.
type PaymentService interface {
	GetAvailablePaymentMethods(ctx context.Context) (*dto.PaymentMethodsListResponse, error)
	ProcessPayment(ctx context.Context, userID string, req dto.ProcessPaymentRequest) (*dto.ProcessPaymentResponse, error)
	GetPaymentStatus(ctx context.Context, userID string, paymentID string) (*dto.PaymentStatusResponse, error)
	HandleStripeWebhook(ctx context.Context, payload []byte, signature string) error
}

type paymentService struct {
	db              *gorm.DB
	payments        repository.PaymentRepository
	methods         repository.PaymentMethodRepository
	orders          repository.OrderRepository
	hist            repository.OrderStatusHistoryRepository
	stripe          *stripegw.Client
	cfg             *config.Config
	transactionSvc  TransactionService
	couponUsages    repository.CouponUsageRepository
	coupons         *repository.CouponRepository
	log             *zap.Logger
}

// NewPaymentService wires payment flow dependencies.
func NewPaymentService(
	db *gorm.DB,
	payments repository.PaymentRepository,
	methods repository.PaymentMethodRepository,
	orders repository.OrderRepository,
	hist repository.OrderStatusHistoryRepository,
	stripeClient *stripegw.Client,
	cfg *config.Config,
	transactionSvc TransactionService,
	couponUsages repository.CouponUsageRepository,
	coupons *repository.CouponRepository,
	log *zap.Logger,
) PaymentService {
	if log == nil {
		log = zap.NewNop()
	}
	return &paymentService{
		db:             db,
		payments:       payments,
		methods:        methods,
		orders:         orders,
		hist:           hist,
		stripe:         stripeClient,
		cfg:            cfg,
		transactionSvc: transactionSvc,
		couponUsages:   couponUsages,
		coupons:        coupons,
		log:            log,
	}
}

func payBiz(code, msg string) error {
	return &BusinessError{Code: code, Msg: msg}
}

func ptrStr(s string) *string {
	return &s
}

func resolvePaymentMethodCode(paymentMethod, paymentGateway string) string {
	pm := strings.TrimSpace(strings.ToLower(paymentMethod))
	gw := strings.TrimSpace(strings.ToLower(paymentGateway))
	if pm == "bank_transfer" {
		switch gw {
		case "bca":
			return "bca_va"
		case "mandiri":
			return "mandiri_va"
		case "bni":
			return "bni_va"
		}
	}
	if pm == "e_wallet" {
		if gw != "" {
			return gw
		}
	}
	if pm == "credit_card" || pm == "qris" {
		return pm
	}
	if gw == "stripe" {
		return pm
	}
	if pm != "" {
		return pm
	}
	return gw
}

func computeFee(feeType string, amount, feePct, feeFixed decimal.Decimal) decimal.Decimal {
	switch strings.ToLower(strings.TrimSpace(feeType)) {
	case "percentage":
		return amount.Mul(feePct).Div(decimal.NewFromInt(100))
	case "fixed":
		return feeFixed
	case "mixed":
		return amount.Mul(feePct).Div(decimal.NewFromInt(100)).Add(feeFixed)
	default:
		return decimal.Zero
	}
}

func gatewayDisplayCode(m domain.PaymentMethod) string {
	c := strings.TrimSpace(strings.ToLower(m.Code))
	switch m.Type {
	case "virtual_account", "bank_transfer":
		if strings.HasSuffix(c, "_va") {
			return strings.TrimSuffix(c, "_va")
		}
	}
	return c
}

func parentGroupForMethod(m domain.PaymentMethod) (code, name, icon string) {
	switch m.Type {
	case "virtual_account", "bank_transfer":
		return "bank_transfer", "Transfer Bank", "bank-transfer"
	case "e_wallet":
		return "e_wallet", "E-Wallet", "ewallet"
	case "qris":
		return "qris", "QRIS", "qris"
	case "credit_card", "debit_card":
		return "credit_card", "Kartu Kredit/Debit", "credit-card"
	default:
		return m.Code, m.Name, m.Code
	}
}

func feeDisplayFloat(m domain.PaymentMethod) float64 {
	switch strings.ToLower(m.FeeType) {
	case "fixed":
		ff, _ := m.FeeFixed.Float64()
		return ff
	case "mixed":
		fp, _ := m.FeePercentage.Float64()
		return fp
	default:
		f, _ := m.FeePercentage.Float64()
		return f
	}
}

func (s *paymentService) GetAvailablePaymentMethods(ctx context.Context) (*dto.PaymentMethodsListResponse, error) {
	rows, err := s.methods.FindActive(ctx)
	if err != nil {
		return nil, err
	}
	groups := make(map[string]*dto.PaymentMethodResponse)
	order := make([]string, 0)
	for _, m := range rows {
		pCode, pName, pIcon := parentGroupForMethod(m)
		if _, ok := groups[pCode]; !ok {
			groups[pCode] = &dto.PaymentMethodResponse{
				Code:        pCode,
				Name:        pName,
				Icon:        pIcon,
				Description: "",
				IsActive:    true,
				Gateways:    nil,
			}
			order = append(order, pCode)
		}
		g := groups[pCode]
		if m.Description != nil && *m.Description != "" && g.Description == "" {
			g.Description = *m.Description
		}
		logo := ""
		if m.IconURL != nil {
			logo = *m.IconURL
		}
		g.Gateways = append(g.Gateways, dto.PaymentGatewayResponse{
			Code: gatewayDisplayCode(m),
			Name: m.Name,
			Logo: logo,
			Fee:  feeDisplayFloat(m),
		})
	}
	out := make([]dto.PaymentMethodResponse, 0, len(order))
	for _, k := range order {
		out = append(out, *groups[k])
	}
	return &dto.PaymentMethodsListResponse{Methods: out}, nil
}

func orderAmountToStripeIDR(total decimal.Decimal) int64 {
	return total.Round(0).IntPart()
}

func enrichPaymentDetails(method domain.PaymentMethod, pi *stripegw.PaymentIntentResult, expiry time.Time) (datatypes.JSON, map[string]interface{}) {
	details := map[string]interface{}{
		"client_secret":               pi.ClientSecret,
		"stripe_payment_intent_id":    pi.ProviderPaymentID,
		"expiration_time":             expiry.UTC().Format(time.RFC3339),
		"payment_method_code":         method.Code,
	}
	if pi.VANumber != nil {
		details["va_number"] = *pi.VANumber
	}
	if pi.VABank != nil {
		details["bank"] = *pi.VABank
	}
	if pi.QRString != nil {
		details["qr_string"] = *pi.QRString
	}
	if pi.WebURL != nil {
		details["web_url"] = *pi.WebURL
	}
	// Snapshot from config for VA UX when Stripe does not return display instructions
	if method.Type == "virtual_account" || strings.HasSuffix(strings.ToLower(method.Code), "_va") {
		var cfg map[string]interface{}
		_ = json.Unmarshal(method.Config, &cfg)
		if _, has := details["bank"]; !has {
			if v, ok := cfg["bank_name"].(string); ok {
				details["bank"] = v
			}
		}
		if prefix, ok := cfg["va_prefix"].(string); ok {
			suffix := pi.ProviderPaymentID
			if len(suffix) > 8 {
				suffix = suffix[len(suffix)-8:]
			}
			vn := prefix + suffix
			if _, has := details["va_number"]; !has {
				details["va_number"] = vn
			}
		}
	}
	b, _ := json.Marshal(details)
	return datatypes.JSON(b), details
}

func (s *paymentService) ProcessPayment(ctx context.Context, userID string, req dto.ProcessPaymentRequest) (*dto.ProcessPaymentResponse, error) {
	uid, err := uuid.Parse(strings.TrimSpace(userID))
	if err != nil {
		return nil, payBiz("INVALID_BODY", "invalid user")
	}
	code := resolvePaymentMethodCode(req.PaymentMethod, req.PaymentGateway)
	if code == "" {
		return nil, payBiz("INVALID_BODY", "payment_method and payment_gateway could not be resolved")
	}
	method, err := s.methods.FindByCode(ctx, code)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, payBiz("PAYMENT_FAILED", "unknown payment method")
		}
		return nil, err
	}
	if !method.IsActive {
		return nil, payBiz("PAYMENT_FAILED", "payment method is not active")
	}
	if !strings.EqualFold(method.Provider, "stripe") {
		return nil, payBiz("PAYMENT_FAILED", "this payment method is not available via Stripe in this service")
	}
	if s.cfg != nil && strings.TrimSpace(s.cfg.Stripe.SecretKey) == "" {
		return nil, payBiz("PAYMENT_FAILED", "Stripe is not configured")
	}

	o, err := s.orders.FindByID(ctx, req.OrderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, payBiz("ORDER_NOT_FOUND", "order not found")
		}
		return nil, err
	}
	if o.UserID != uid {
		return nil, payBiz("ORDER_FORBIDDEN", "order does not belong to user")
	}
	if o.Status != domain.OrderStatusPending {
		return nil, payBiz("PAYMENT_FAILED", "order is not awaiting payment")
	}
	if o.PaymentStatus != domain.PaymentStatusPending {
		return nil, payBiz("PAYMENT_FAILED", "order payment is not pending")
	}

	existing, err := s.payments.FindLatestByOrderID(ctx, req.OrderID)
	if err == nil && existing != nil && existing.Status == domain.PaymentStatusPending {
		return nil, payBiz("PAYMENT_FAILED", "a pending payment already exists for this order")
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	amount := o.TotalAmount
	if amount.LessThan(method.MinAmount) {
		return nil, payBiz("PAYMENT_FAILED", "order amount below minimum for this payment method")
	}
	if method.MaxAmount != nil && amount.GreaterThan(*method.MaxAmount) {
		return nil, payBiz("PAYMENT_FAILED", "order amount above maximum for this payment method")
	}

	fee := computeFee(method.FeeType, amount, method.FeePercentage, method.FeeFixed)
	netAmount := amount.Sub(fee)
	if netAmount.IsNegative() {
		netAmount = decimal.Zero
	}

	stripeAmount := orderAmountToStripeIDR(amount)
	if stripeAmount <= 0 {
		return nil, payBiz("PAYMENT_FAILED", "invalid payment amount")
	}

	var pi *stripegw.PaymentIntentResult
	bankCode := gatewayDisplayCode(*method)
	switch method.Type {
	case "virtual_account", "bank_transfer":
		pi, err = s.stripe.CreateBankTransferVA(o.ID.String(), stripeAmount, bankCode)
	case "e_wallet":
		pi, err = s.stripe.CreateEWalletPayment(o.ID.String(), stripeAmount, bankCode)
	case "qris":
		pi, err = s.stripe.CreateQRISPayment(o.ID.String(), stripeAmount)
	case "credit_card", "debit_card":
		pi, err = s.stripe.CreateCardPayment(o.ID.String(), stripeAmount)
	default:
		pi, err = s.stripe.CreateBankTransferVA(o.ID.String(), stripeAmount, bankCode)
	}
	if err != nil {
		s.log.Warn("stripe payment intent failed", zap.Error(err))
		return nil, payBiz("PAYMENT_FAILED", err.Error())
	}

	expHours := 24
	if s.cfg != nil && s.cfg.Stripe.VAExpiryHours > 0 {
		expHours = s.cfg.Stripe.VAExpiryHours
	}
	expiry := time.Now().UTC().Add(time.Duration(expHours) * time.Hour)
	detailsJSON, detailsMap := enrichPaymentDetails(*method, pi, expiry)

	var provID *string
	if pi.ProviderPaymentID != "" {
		provID = ptrStr(pi.ProviderPaymentID)
	}

	var created *domain.Payment
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		pRepo := s.payments.WithTx(tx)
		day := time.Now().UTC()
		seq, err := pRepo.NextPaymentSequence(ctx, day)
		if err != nil {
			return err
		}
		pnum := domain.GeneratePaymentNumber(day, seq)
		p := &domain.Payment{
			OrderID:           o.ID,
			PaymentNumber:     pnum,
			PaymentMethodID:   method.ID,
			PaymentMethodCode: method.Code,
			PaymentMethodName: method.Name,
			Provider:          "stripe",
			ProviderPaymentID: provID,
			ProviderResponse:  datatypes.JSON(pi.RawJSON),
			Type:              domain.PaymentRecordTypePayment,
			Amount:            amount,
			Fee:               fee,
			NetAmount:         netAmount,
			Currency:          o.Currency,
			Status:            domain.PaymentStatusPending,
			PaymentDetails:    detailsJSON,
			ExpiredAt:         &expiry,
		}
		if err := pRepo.Create(ctx, p); err != nil {
			return err
		}
		created = p
		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.toProcessPaymentResponse(o, method, created, detailsMap, expiry), nil
}

func (s *paymentService) toProcessPaymentResponse(o *domain.Order, method *domain.PaymentMethod, p *domain.Payment, details map[string]interface{}, expiry time.Time) *dto.ProcessPaymentResponse {
	amt, _ := p.Amount.Float64()
	var vaNum, vaBank *string
	if v, ok := details["va_number"].(string); ok && v != "" {
		vaNum = ptrStr(v)
	}
	if v, ok := details["bank"].(string); ok && v != "" {
		vaBank = ptrStr(v)
	}
	var qr, web *string
	if v, ok := details["qr_string"].(string); ok && v != "" {
		qr = ptrStr(v)
	}
	if v, ok := details["web_url"].(string); ok && v != "" {
		web = ptrStr(v)
	}
	instructions := buildInstructions(method, details, p.Amount, expiry)
	expStr := expiry.UTC().Format(time.RFC3339)
	pmc, _, _ := parentGroupForMethod(*method)
	return &dto.ProcessPaymentResponse{
		ID:                  p.ID.String(),
		OrderID:             o.ID.String(),
		OrderNumber:         o.OrderNumber,
		PaymentMethod:       pmc,
		PaymentGateway:      "stripe",
		Amount:              amt,
		Status:              string(p.Status),
		VANumber:            vaNum,
		VABank:              vaBank,
		ExpiredAt:           &expStr,
		PaymentInstructions: instructions,
		QRString:            qr,
		WebURL:              web,
		CreatedAt:           p.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func buildInstructions(method *domain.PaymentMethod, details map[string]interface{}, amount decimal.Decimal, expiry time.Time) []string {
	out := make([]string, 0, 4)
	if v, ok := details["va_number"].(string); ok && v != "" {
		out = append(out, fmt.Sprintf("Transfer ke nomor Virtual Account: %s", v))
	}
	if v, ok := details["bank"].(string); ok && v != "" {
		out = append(out, fmt.Sprintf("Bank: %s", v))
	}
	out = append(out, fmt.Sprintf("Nominal: Rp%s", amount.StringFixed(0)))
	out = append(out, fmt.Sprintf("Bayar sebelum: %s", expiry.UTC().Format(time.RFC1123)))
	if method.Instructions != nil && *method.Instructions != "" {
		out = append(out, *method.Instructions)
	}
	return out
}

func (s *paymentService) GetPaymentStatus(ctx context.Context, userID string, paymentID string) (*dto.PaymentStatusResponse, error) {
	uid, err := uuid.Parse(strings.TrimSpace(userID))
	if err != nil {
		return nil, payBiz("INVALID_BODY", "invalid user")
	}
	p, err := s.payments.FindByID(ctx, paymentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, payBiz("NOT_FOUND", "payment not found")
		}
		return nil, err
	}
	if p.Order == nil {
		return nil, payBiz("NOT_FOUND", "payment order not found")
	}
	if p.Order.UserID != uid {
		return nil, payBiz("ORDER_FORBIDDEN", "payment does not belong to user")
	}
	if p.Status == domain.PaymentStatusPending && p.ExpiredAt != nil && time.Now().UTC().After(*p.ExpiredAt) {
		return nil, payBiz("PAYMENT_EXPIRED", "payment has expired")
	}
	var details map[string]interface{}
	_ = json.Unmarshal(p.PaymentDetails, &details)
	var vaNum, vaBank *string
	if v, ok := details["va_number"].(string); ok && v != "" {
		vaNum = ptrStr(v)
	}
	if v, ok := details["bank"].(string); ok && v != "" {
		vaBank = ptrStr(v)
	}
	amt, _ := p.Amount.Float64()
	var paidAt *string
	if p.PaidAt != nil {
		s := p.PaidAt.UTC().Format(time.RFC3339)
		paidAt = &s
	}
	var txnID *string
	if p.ProviderPaymentID != nil {
		txnID = p.ProviderPaymentID
	}
	pmCode := p.PaymentMethodCode
	if m, ok := details["payment_method_code"].(string); ok && m != "" {
		pmCode = m
	}
	return &dto.PaymentStatusResponse{
		ID:            p.ID.String(),
		OrderID:       p.OrderID.String(),
		OrderNumber:   p.Order.OrderNumber,
		Amount:        amt,
		Status:        string(p.Status),
		PaymentMethod: pmCode,
		VANumber:      vaNum,
		VABank:        vaBank,
		PaidAt:        paidAt,
		TransactionID: txnID,
		CreatedAt:     p.CreatedAt.UTC().Format(time.RFC3339),
	}, nil
}

func (s *paymentService) HandleStripeWebhook(ctx context.Context, payload []byte, signature string) error {
	event, err := s.stripe.VerifyWebhook(payload, signature)
	if err != nil {
		s.log.Warn("stripe webhook signature verification failed", zap.Error(err))
		return nil
	}
	orderID, payStatus, providerID, err := stripegw.ParseWebhookEvent(event)
	if err != nil {
		s.log.Debug("stripe webhook skipped", zap.String("type", string(event.Type)), zap.Error(err))
		return nil
	}

	var accrueOrderID string
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		pRepo := s.payments.WithTx(tx)
		oRepo := s.orders.WithTx(tx)
		hRepo := s.hist.WithTx(tx)

		p, err := pRepo.FindByProviderPaymentID(ctx, providerID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				s.log.Warn("stripe webhook: payment not found", zap.String("pi", providerID), zap.String("order_id", orderID))
				return nil
			}
			return err
		}

		cb, _ := json.Marshal(event)
		now := time.Now().UTC()
		if err := pRepo.UpdateCallbackData(ctx, p.ID.String(), datatypes.JSON(cb)); err != nil {
			return err
		}

		switch payStatus {
		case "paid":
			if p.Status == domain.PaymentStatusPaid {
				return nil
			}
			if err := pRepo.UpdatePaid(ctx, p.ID.String(), providerID); err != nil {
				return err
			}
			o, err := oRepo.FindByID(ctx, p.OrderID.String())
			if err != nil {
				return err
			}
			if o.PaymentStatus == domain.PaymentStatusPaid && o.Status == domain.OrderStatusConfirmed {
				return nil
			}
			from := string(o.Status)
			if err := oRepo.UpdatePaymentStatus(ctx, o.ID.String(), domain.PaymentStatusPaid); err != nil {
				return err
			}
			if err := oRepo.UpdateStatus(ctx, o.ID.String(), domain.OrderStatusConfirmed); err != nil {
				return err
			}
			if err := tx.WithContext(ctx).Model(&domain.Order{}).Where("id = ?", o.ID).Updates(map[string]interface{}{
				"confirmed_at": now,
				"updated_at":   now,
			}).Error; err != nil {
				return err
			}
			to := string(domain.OrderStatusConfirmed)
			h := &domain.OrderStatusHistory{
				OrderID:           o.ID,
				StatusFrom:        &from,
				StatusTo:          to,
				PaymentStatusFrom: ptrStr(string(o.PaymentStatus)),
				PaymentStatusTo:   ptrStr(string(domain.PaymentStatusPaid)),
				ChangedByType:     "system",
				Metadata:          datatypes.JSON([]byte("{}")),
			}
			if err := hRepo.Create(ctx, h); err != nil {
				return err
			}
			accrueOrderID = o.ID.String()

			// Log coupon usage if the order had a coupon applied.
			// Failures here must NEVER roll back the payment transaction — only warn.
			if o.CouponCode != nil && *o.CouponCode != "" && s.couponUsages != nil && s.coupons != nil {
				func() {
					// Idempotency: skip if usage already recorded.
					existing, err := s.couponUsages.WithTx(tx).FindByOrderID(ctx, o.ID)
					if err != nil {
						s.log.Warn("coupon usage idempotency check failed",
							zap.String("order_id", o.ID.String()),
							zap.Error(err),
						)
						return
					}
					if existing != nil {
						return // already logged
					}

					coupon, err := s.coupons.WithTx(tx).FindByCode(ctx, *o.CouponCode)
					if err != nil {
						s.log.Warn("coupon lookup failed during usage logging",
							zap.String("code", *o.CouponCode),
							zap.String("order_id", o.ID.String()),
							zap.Error(err),
						)
						return
					}
					if coupon == nil {
						s.log.Warn("coupon not found during usage logging",
							zap.String("code", *o.CouponCode),
							zap.String("order_id", o.ID.String()),
						)
						return
					}

					usage := &domain.CouponUsage{
						CouponID:       coupon.ID,
						OrderID:        o.ID,
						UserID:         o.UserID,
						DiscountAmount: o.DiscountAmount,
						DiscountType:   coupon.Type,
						DiscountValue:  coupon.Value,
						OrderAmount:    o.TotalAmount,
						IsValid:        true,
					}
					if err := s.couponUsages.WithTx(tx).Create(ctx, usage); err != nil {
						s.log.Warn("coupon usage create failed",
							zap.String("coupon_id", coupon.ID.String()),
							zap.String("order_id", o.ID.String()),
							zap.Error(err),
						)
						return
					}

					if err := tx.WithContext(ctx).
						Model(&domain.Coupon{}).
						Where("id = ?", coupon.ID).
						Update("used_count", gorm.Expr("used_count + 1")).Error; err != nil {
						s.log.Warn("coupon used_count increment failed",
							zap.String("coupon_id", coupon.ID.String()),
							zap.Error(err),
						)
					}
				}()
			}

			return nil
		case "failed":
			if p.Status == domain.PaymentStatusPaid {
				return nil
			}
			return pRepo.UpdateFailure(ctx, p.ID.String(), "stripe payment intent failed", string(event.Type))
		default:
			return nil
		}
	})
	if err != nil {
		s.log.Warn("stripe webhook processing failed", zap.Error(err))
	}
	if err == nil && accrueOrderID != "" && s.transactionSvc != nil {
		if accErr := s.transactionSvc.AccrueVendorEarningsForPaidOrder(ctx, accrueOrderID); accErr != nil {
			s.log.Warn("vendor earnings accrual failed", zap.String("order_id", accrueOrderID), zap.Error(accErr))
		}
	}
	return nil
}

// SeedPaymentMethodsIfEmpty inserts default rows when the table has no data.
func SeedPaymentMethodsIfEmpty(db *gorm.DB) error {
	var n int64
	if err := db.Model(&domain.PaymentMethod{}).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	rows := []domain.PaymentMethod{
		{Code: "bca_va", Name: "BCA Virtual Account", Type: "virtual_account", Provider: "stripe", FeeType: "fixed", FeePercentage: decimal.Zero, FeeFixed: decimal.Zero, MinAmount: decimal.NewFromInt(4000), MaxAmount: ptrDec(50000000), SortOrder: 1},
		{Code: "mandiri_va", Name: "Mandiri Virtual Account", Type: "virtual_account", Provider: "stripe", FeeType: "fixed", FeePercentage: decimal.Zero, FeeFixed: decimal.Zero, MinAmount: decimal.NewFromInt(4000), MaxAmount: ptrDec(50000000), SortOrder: 2},
		{Code: "bni_va", Name: "BNI Virtual Account", Type: "virtual_account", Provider: "stripe", FeeType: "fixed", FeePercentage: decimal.Zero, FeeFixed: decimal.Zero, MinAmount: decimal.NewFromInt(4000), MaxAmount: ptrDec(50000000), SortOrder: 3},
		{Code: "gopay", Name: "GoPay", Type: "e_wallet", Provider: "stripe", FeeType: "percentage", FeePercentage: decimal.NewFromFloat(2), FeeFixed: decimal.Zero, MinAmount: decimal.Zero, MaxAmount: ptrDec(10000000), SortOrder: 10},
		{Code: "ovo", Name: "OVO", Type: "e_wallet", Provider: "stripe", FeeType: "percentage", FeePercentage: decimal.NewFromFloat(1.5), FeeFixed: decimal.Zero, MinAmount: decimal.Zero, MaxAmount: ptrDec(10000000), SortOrder: 11},
		{Code: "dana", Name: "DANA", Type: "e_wallet", Provider: "stripe", FeeType: "percentage", FeePercentage: decimal.NewFromFloat(1.5), FeeFixed: decimal.Zero, MinAmount: decimal.Zero, MaxAmount: ptrDec(10000000), SortOrder: 12},
		{Code: "qris", Name: "QRIS", Type: "qris", Provider: "stripe", FeeType: "percentage", FeePercentage: decimal.NewFromFloat(0.7), FeeFixed: decimal.Zero, MinAmount: decimal.Zero, MaxAmount: ptrDec(5000000), SortOrder: 20},
		{Code: "credit_card", Name: "Kartu Kredit", Type: "credit_card", Provider: "stripe", FeeType: "percentage", FeePercentage: decimal.NewFromFloat(2.9), FeeFixed: decimal.Zero, MinAmount: decimal.Zero, MaxAmount: ptrDec(50000000), SortOrder: 30},
	}
	for i := range rows {
		cfg := map[string]string{}
		switch rows[i].Code {
		case "bca_va":
			cfg["bank_name"] = "BCA"
			cfg["va_prefix"] = "8810"
		case "mandiri_va":
			cfg["bank_name"] = "Mandiri"
			cfg["va_prefix"] = "8820"
		case "bni_va":
			cfg["bank_name"] = "BNI"
			cfg["va_prefix"] = "8830"
		}
		if len(cfg) > 0 {
			b, _ := json.Marshal(cfg)
			rows[i].Config = datatypes.JSON(b)
		}
	}
	return db.Create(&rows).Error
}

func ptrDec(v int64) *decimal.Decimal {
	d := decimal.NewFromInt(v)
	return &d
}
