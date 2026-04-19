package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
	"gorm.io/datatypes"
	"gorm.io/gorm"

	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/pkg/client"
)

// CheckoutService orchestrates multi-step checkout and stock reservations.
type CheckoutService interface {
	CreateSession(ctx context.Context, userID string, req dto.CreateCheckoutSessionRequest) (*dto.CheckoutSessionResponse, error)
	GetSession(ctx context.Context, userID string, sessionID string) (*dto.CheckoutSessionResponse, error)
	SetShippingAddress(ctx context.Context, userID string, sessionID string, req dto.SetShippingAddressRequest) error
	GetShippingMethods(ctx context.Context, userID string, sessionID string) ([]dto.ShippingOption, error)
	SetShippingMethod(ctx context.Context, userID string, sessionID string, req dto.SetShippingMethodRequest) error
	ApplyPromo(ctx context.Context, userID string, sessionID string, req dto.ApplyPromoRequest) error
	RemovePromo(ctx context.Context, userID string, sessionID string) error
	ProcessPayment(ctx context.Context, userID string, sessionID string, req dto.ProcessCheckoutPaymentRequest) (*dto.ProcessPaymentResponse, error)
	ExpireSession(ctx context.Context, sessionID string) error
	ApplyVendorVoucher(ctx context.Context, userID string, sessionID string, req dto.ApplyVendorVoucherRequest) (*dto.VendorVoucherCheckoutResponse, error)
	RemoveVendorVoucher(ctx context.Context, userID string, sessionID string, code string) (*dto.VendorVoucherCheckoutResponse, error)
	GetAvailableVouchers(ctx context.Context, userID string, sessionID string) (*dto.AvailableVouchersResponse, error)
}

type checkoutService struct {
	db       *gorm.DB
	checkout repository.CheckoutRepository
	stock    repository.StockReservationRepository
	carts    *repository.CartRepository
	orders   OrderService
	payments PaymentService
	shipping client.ShippingClient
	promo    client.PromotionClient
	log      *zap.Logger
}

// NewCheckoutService wires checkout dependencies (order & payment as interfaces).
func NewCheckoutService(
	db *gorm.DB,
	checkout repository.CheckoutRepository,
	stock repository.StockReservationRepository,
	carts *repository.CartRepository,
	orders OrderService,
	payments PaymentService,
	shipping client.ShippingClient,
	promo client.PromotionClient,
	log *zap.Logger,
) CheckoutService {
	if log == nil {
		log = zap.NewNop()
	}
	if shipping == nil {
		shipping = client.NewShippingClientStub()
	}
	if promo == nil {
		promo = client.NewPromotionClientStub()
	}
	return &checkoutService{
		db:       db,
		checkout: checkout,
		stock:    stock,
		carts:    carts,
		orders:   orders,
		payments: payments,
		shipping: shipping,
		promo:    promo,
		log:      log,
	}
}

func checkoutBiz(code, msg string) error {
	return &BusinessError{Code: code, Msg: msg}
}

func (s *checkoutService) ExpireSession(ctx context.Context, sessionID string) error {
	if err := s.stock.ReleaseBySessionID(ctx, sessionID); err != nil {
		return err
	}
	return s.checkout.MarkAsExpired(ctx, sessionID)
}

func snapshotFromCartItem(it domain.CartItem) dto.CartItemSnapshot {
	row := dto.CartItemSnapshot{
		ProductID:    it.ProductID.String(),
		VendorID:     it.VendorID.String(),
		ProductName:  it.ProductName,
		ProductSlug:  it.ProductSlug,
		VariantName:  it.VariantName,
		ProductImage: it.ProductImage,
		Quantity:     it.Quantity,
		Price:        it.Price.String(),
		Subtotal:     it.Subtotal.String(),
		IsDigital:    it.IsDigital,
	}
	if it.VariantID != nil {
		v := it.VariantID.String()
		row.VariantID = &v
	}
	if it.DiscountPrice != nil {
		ds := it.DiscountPrice.String()
		row.DiscountPrice = &ds
	}
	if it.Weight != nil {
		ws := it.Weight.String()
		row.Weight = &ws
	}
	return row
}

func parseCartSnapshot(raw datatypes.JSON) ([]domain.CartItem, string, error) {
	var p dto.CartSnapshotPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, "", err
	}
	out := make([]domain.CartItem, 0, len(p.Items))
	for _, it := range p.Items {
		pid, err := uuid.Parse(it.ProductID)
		if err != nil {
			return nil, "", err
		}
		vid, err := parseOptionalUUID(it.VariantID)
		if err != nil {
			return nil, "", err
		}
		vendorID, err := uuid.Parse(it.VendorID)
		if err != nil {
			return nil, "", err
		}
		price, err := decimal.NewFromString(it.Price)
		if err != nil {
			return nil, "", err
		}
		sub, err := decimal.NewFromString(it.Subtotal)
		if err != nil {
			return nil, "", err
		}
		var dp *decimal.Decimal
		if it.DiscountPrice != nil && *it.DiscountPrice != "" {
			d, err := decimal.NewFromString(*it.DiscountPrice)
			if err != nil {
				return nil, "", err
			}
			dp = &d
		}
		var w *decimal.Decimal
		if it.Weight != nil && *it.Weight != "" {
			ww, err := decimal.NewFromString(*it.Weight)
			if err != nil {
				return nil, "", err
			}
			w = &ww
		}
		out = append(out, domain.CartItem{
			ProductID:     pid,
			VariantID:     vid,
			VendorID:      vendorID,
			ProductName:   it.ProductName,
			ProductSlug:   it.ProductSlug,
			VariantName:   it.VariantName,
			ProductImage:  it.ProductImage,
			Quantity:      it.Quantity,
			Price:         price,
			DiscountPrice: dp,
			Subtotal:      sub,
			Weight:        w,
			IsDigital:     it.IsDigital,
		})
	}
	return out, p.Currency, nil
}

func parseOptionalUUID(s *string) (*uuid.UUID, error) {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil, nil
	}
	u, err := uuid.Parse(strings.TrimSpace(*s))
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func snapshotToOrderLines(items []domain.CartItem) []dto.CreateOrderItemLine {
	out := make([]dto.CreateOrderItemLine, 0, len(items))
	for _, it := range items {
		out = append(out, dto.CreateOrderItemLine{
			ProductID: it.ProductID,
			VariantID: it.VariantID,
			Quantity:  it.Quantity,
		})
	}
	return out
}

func shippingJSONToAddress(raw datatypes.JSON) (*dto.AddressSnapshot, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var a dto.AddressSnapshot
	if err := json.Unmarshal(raw, &a); err != nil {
		return nil, err
	}
	return &a, nil
}

func addressSnapshotToShippingReq(a dto.AddressSnapshot) dto.SetShippingAddressRequest {
	return dto.SetShippingAddressRequest{
		RecipientName: a.RecipientName,
		Phone:         a.Phone,
		AddressLine1:  a.AddressLine1,
		AddressLine2:  a.AddressLine2,
		City:          a.City,
		CityID:        a.CityID,
		State:         a.State,
		PostalCode:    a.PostalCode,
		Country:       a.Country,
		Latitude:      a.Latitude,
		Longitude:     a.Longitude,
	}
}

func (s *checkoutService) sessionForUser(ctx context.Context, userID, sessionID string) (*domain.CheckoutSession, error) {
	uid, err := uuid.Parse(strings.TrimSpace(userID))
	if err != nil {
		return nil, checkoutBiz("INVALID_BODY", "invalid user")
	}
	sess, err := s.checkout.FindByID(ctx, sessionID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, checkoutBiz("CHECKOUT_NOT_FOUND", "checkout session not found")
		}
		return nil, err
	}
	if sess.UserID == nil || *sess.UserID != uid {
		return nil, checkoutBiz("CHECKOUT_FORBIDDEN", "checkout session does not belong to user")
	}
	now := time.Now().UTC()
	if sess.Status == domain.CheckoutStatusActive && now.After(sess.ExpiresAt) {
		_ = s.ExpireSession(ctx, sessionID)
		return nil, checkoutBiz("CHECKOUT_EXPIRED", "checkout session has expired")
	}
	if sess.Status != domain.CheckoutStatusActive {
		return nil, checkoutBiz("CHECKOUT_INVALID", "checkout session is no longer active")
	}
	return sess, nil
}

func cartWeightGrams(items []domain.CartItem) float64 {
	var grams float64
	for _, it := range items {
		if it.Weight != nil {
			grams += it.Weight.InexactFloat64() * float64(it.Quantity) * 1000
		} else {
			grams += float64(it.Quantity) * 100
		}
	}
	if grams < 1 {
		grams = 500
	}
	return grams
}

func (s *checkoutService) CreateSession(ctx context.Context, userID string, req dto.CreateCheckoutSessionRequest) (*dto.CheckoutSessionResponse, error) {
	uid, err := uuid.Parse(strings.TrimSpace(userID))
	if err != nil {
		return nil, checkoutBiz("INVALID_BODY", "invalid user")
	}
	cartID, err := uuid.Parse(strings.TrimSpace(req.CartID))
	if err != nil {
		return nil, checkoutBiz("INVALID_BODY", "invalid cart_id")
	}

	cart, err := s.carts.FindByID(ctx, cartID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, checkoutBiz("CART_NOT_FOUND", "cart not found")
		}
		return nil, err
	}
	if cart.UserID == nil || *cart.UserID != uid {
		return nil, checkoutBiz("CART_FORBIDDEN", "cart does not belong to user")
	}
	if cart.Status != "active" {
		return nil, checkoutBiz("CART_INVALID", "cart is not active")
	}
	if len(cart.Items) == 0 {
		return nil, checkoutBiz("CART_EMPTY", "cart is empty")
	}

	prev, err := s.checkout.FindByCartID(ctx, cartID.String())
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	} else if prev != nil {
		_ = s.ExpireSession(ctx, prev.ID.String())
	}

	payload := dto.CartSnapshotPayload{Currency: cart.Currency}
	for _, it := range cart.Items {
		payload.Items = append(payload.Items, snapshotFromCartItem(it))
	}
	snapJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	expires := time.Now().UTC().Add(15 * time.Minute)
	sess := &domain.CheckoutSession{
		UserID:         &uid,
		CartID:         cart.ID,
		CartSnapshot:   datatypes.JSON(snapJSON),
		ShippingCost:   decimal.Zero,
		DiscountAmount: decimal.Zero,
		Status:         domain.CheckoutStatusActive,
		ExpiresAt:      expires,
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.WithContext(ctx).Create(sess).Error; err != nil {
			return err
		}
		var reservations []domain.StockReservation
		for _, it := range cart.Items {
			reservations = append(reservations, domain.StockReservation{
				CheckoutSessionID: sess.ID,
				ProductID:         it.ProductID,
				VariantID:         it.VariantID,
				Quantity:          it.Quantity,
				Released:          false,
				ExpiresAt:         expires,
			})
		}
		if len(reservations) > 0 {
			return tx.WithContext(ctx).Create(&reservations).Error
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	loaded, err := s.checkout.FindByID(ctx, sess.ID.String())
	if err != nil {
		return nil, err
	}
	return s.toCheckoutSessionResponse(loaded)
}

func (s *checkoutService) toCheckoutSessionResponse(sess *domain.CheckoutSession) (*dto.CheckoutSessionResponse, error) {
	items, _, err := parseCartSnapshot(sess.CartSnapshot)
	if err != nil {
		return nil, err
	}
	subtotal := decimal.Zero
	for _, it := range items {
		subtotal = subtotal.Add(it.Subtotal)
	}
	grand := subtotal.Sub(sess.DiscountAmount).Add(sess.ShippingCost)
	if grand.IsNegative() {
		grand = decimal.Zero
	}
	var shipAddr interface{}
	if len(sess.ShippingAddress) > 0 {
		var m map[string]interface{}
		_ = json.Unmarshal(sess.ShippingAddress, &m)
		shipAddr = m
	}
	var snap interface{}
	_ = json.Unmarshal(sess.CartSnapshot, &snap)
	if snap == nil {
		snap = map[string]interface{}{}
	}
	subF, _ := subtotal.Float64()
	grandF, _ := grand.Float64()
	discF, _ := sess.DiscountAmount.Float64()
	shipCF, _ := sess.ShippingCost.Float64()
	return &dto.CheckoutSessionResponse{
		ID:              sess.ID.String(),
		CartSnapshot:    snap,
		ShippingAddress: shipAddr,
		ShippingMethod:  sess.ShippingMethod,
		ShippingCost:    shipCF,
		PromoCode:       sess.PromoCode,
		DiscountAmount:  discF,
		Subtotal:        subF,
		GrandTotal:      grandF,
		Status:          string(sess.Status),
		ExpiresAt:       sess.ExpiresAt.UTC().Format(time.RFC3339),
	}, nil
}

func (s *checkoutService) GetSession(ctx context.Context, userID string, sessionID string) (*dto.CheckoutSessionResponse, error) {
	sess, err := s.sessionForUser(ctx, userID, sessionID)
	if err != nil {
		return nil, err
	}
	return s.toCheckoutSessionResponse(sess)
}

func (s *checkoutService) SetShippingAddress(ctx context.Context, userID string, sessionID string, req dto.SetShippingAddressRequest) error {
	if _, err := s.sessionForUser(ctx, userID, sessionID); err != nil {
		return err
	}
	b, err := json.Marshal(req)
	if err != nil {
		return err
	}
	return s.checkout.UpdateShippingAddress(ctx, sessionID, datatypes.JSON(b))
}

func (s *checkoutService) GetShippingMethods(ctx context.Context, userID string, sessionID string) ([]dto.ShippingOption, error) {
	sess, err := s.sessionForUser(ctx, userID, sessionID)
	if err != nil {
		return nil, err
	}
	items, _, err := parseCartSnapshot(sess.CartSnapshot)
	if err != nil {
		return nil, err
	}
	addr, err := shippingJSONToAddress(sess.ShippingAddress)
	if addr == nil || err != nil {
		return nil, checkoutBiz("CHECKOUT_ADDRESS_REQUIRED", "set shipping address first")
	}
	w := cartWeightGrams(items)
	shipAddr := addressSnapshotToShippingReq(*addr)
	return s.shipping.CalculateShipping(ctx, shipAddr, w)
}

func (s *checkoutService) SetShippingMethod(ctx context.Context, userID string, sessionID string, req dto.SetShippingMethodRequest) error {
	if _, err := s.sessionForUser(ctx, userID, sessionID); err != nil {
		return err
	}
	cost := decimal.NewFromFloat(req.Cost)
	return s.checkout.UpdateShippingMethod(ctx, sessionID, req.MethodID, cost)
}

func (s *checkoutService) ApplyPromo(ctx context.Context, userID string, sessionID string, req dto.ApplyPromoRequest) error {
	sess, err := s.sessionForUser(ctx, userID, sessionID)
	if err != nil {
		return err
	}
	items, _, err := parseCartSnapshot(sess.CartSnapshot)
	if err != nil {
		return err
	}
	subtotal := decimal.Zero
	for _, it := range items {
		subtotal = subtotal.Add(it.Subtotal)
	}
	subF, _ := subtotal.Float64()
	res, err := s.promo.ValidateCoupon(ctx, req.Code, userID, subF)
	if err != nil {
		return err
	}
	if res == nil || !res.IsValid {
		return checkoutBiz("PROMO_INVALID", "invalid promotion code")
	}
	discount := decimal.NewFromFloat(res.DiscountAmount)
	return s.checkout.UpdatePromo(ctx, sessionID, res.Code, discount)
}

func (s *checkoutService) RemovePromo(ctx context.Context, userID string, sessionID string) error {
	if _, err := s.sessionForUser(ctx, userID, sessionID); err != nil {
		return err
	}
	return s.checkout.RemovePromo(ctx, sessionID)
}

func (s *checkoutService) restoreCartFromSnapshot(ctx context.Context, cartID uuid.UUID, items []domain.CartItem, discount decimal.Decimal, currency string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		cRepo := s.carts.WithTx(tx)
		cart, err := cRepo.FindByID(ctx, cartID)
		if err != nil {
			return err
		}
		for _, it := range items {
			line := it
			line.ID = uuid.Nil
			line.CartID = cartID
			line.CreatedAt = time.Time{}
			line.UpdatedAt = time.Time{}
			if err := cRepo.CreateItem(ctx, &line); err != nil {
				return err
			}
		}
		sub := decimal.Zero
		for _, it := range items {
			sub = sub.Add(it.Subtotal)
		}
		cart.Subtotal = sub
		cart.DiscountAmount = discount
		cart.ShippingCost = decimal.Zero
		cart.TaxAmount = decimal.Zero
		tot := sub.Sub(discount)
		if tot.IsNegative() {
			tot = decimal.Zero
		}
		cart.TotalAmount = tot
		if currency != "" {
			cart.Currency = currency
		}
		return cRepo.Save(ctx, cart)
	})
}

func (s *checkoutService) ProcessPayment(ctx context.Context, userID string, sessionID string, req dto.ProcessCheckoutPaymentRequest) (*dto.ProcessPaymentResponse, error) {
	sess, err := s.sessionForUser(ctx, userID, sessionID)
	if err != nil {
		return nil, err
	}
	if len(sess.ShippingAddress) == 0 {
		return nil, checkoutBiz("CHECKOUT_ADDRESS_REQUIRED", "shipping address is required")
	}
	if sess.ShippingMethod == nil || strings.TrimSpace(*sess.ShippingMethod) == "" {
		return nil, checkoutBiz("CHECKOUT_SHIPPING_REQUIRED", "shipping method is required")
	}
	addr, err := shippingJSONToAddress(sess.ShippingAddress)
	if err != nil || addr == nil {
		return nil, checkoutBiz("CHECKOUT_ADDRESS_REQUIRED", "invalid shipping address on session")
	}

	items, currency, err := parseCartSnapshot(sess.CartSnapshot)
	if err != nil {
		return nil, err
	}

	sm := sess.ShippingMethod
	orderReq := dto.CreateOrderRequest{
		ShippingAddress:  addr,
		BillingAddress:   nil,
		ShippingMethodID: sm,
		CouponCode:       sess.PromoCode,
		Notes:            nil,
		Items:            snapshotToOrderLines(items),
	}

	orderResp, err := s.orders.CreateOrderForCheckout(ctx, userID, sess.CartID, items, sess.DiscountAmount, sess.ShippingCost, currency, orderReq)
	if err != nil {
		return nil, err
	}

	payReq := dto.ProcessPaymentRequest{
		OrderID:        orderResp.ID.String(),
		PaymentMethod:  req.PaymentMethod,
		PaymentGateway: req.PaymentGateway,
	}
	payResp, err := s.payments.ProcessPayment(ctx, userID, payReq)
	if err != nil {
		_ = s.stock.ReleaseBySessionID(ctx, sessionID)
		if cancelErr := s.orders.CancelOrder(ctx, userID, orderResp.ID.String(), dto.CancelOrderRequest{Reason: "checkout payment failed"}); cancelErr != nil {
			s.log.Warn("cancel order after payment failure", zap.Error(cancelErr))
		}
		if restoreErr := s.restoreCartFromSnapshot(ctx, sess.CartID, items, sess.DiscountAmount, currency); restoreErr != nil {
			s.log.Warn("restore cart after payment failure", zap.Error(restoreErr))
		}
		return nil, err
	}

	_ = s.stock.ReleaseBySessionID(ctx, sessionID)
	if err := s.checkout.MarkAsConverted(ctx, sessionID); err != nil {
		s.log.Warn("mark checkout converted", zap.Error(err))
	}
	return payResp, nil
}

const maxPromos = 2

func parseVendorVouchers(raw datatypes.JSON) ([]domain.AppliedVendorVoucher, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var vv []domain.AppliedVendorVoucher
	if err := json.Unmarshal(raw, &vv); err != nil {
		return nil, err
	}
	return vv, nil
}

func vendorVouchersToJSON(vv []domain.AppliedVendorVoucher) (datatypes.JSON, error) {
	if vv == nil {
		vv = []domain.AppliedVendorVoucher{}
	}
	b, err := json.Marshal(vv)
	if err != nil {
		return nil, err
	}
	return datatypes.JSON(b), nil
}

func totalVoucherDiscount(vv []domain.AppliedVendorVoucher) decimal.Decimal {
	total := decimal.Zero
	for _, v := range vv {
		total = total.Add(decimal.NewFromFloat(v.DiscountAmount))
	}
	return total
}

func (s *checkoutService) buildVendorVoucherResponse(sess *domain.CheckoutSession, vouchers []domain.AppliedVendorVoucher) (*dto.VendorVoucherCheckoutResponse, error) {
	items, _, err := parseCartSnapshot(sess.CartSnapshot)
	if err != nil {
		return nil, err
	}
	subtotal := decimal.Zero
	for _, it := range items {
		subtotal = subtotal.Add(it.Subtotal)
	}

	promoCount := len(vouchers)
	if sess.PromoCode != nil && *sess.PromoCode != "" {
		promoCount++
	}

	voucherDiscount := totalVoucherDiscount(vouchers)
	totalDiscount := voucherDiscount.Add(sess.DiscountAmount)
	grand := subtotal.Sub(totalDiscount).Add(sess.ShippingCost)
	if grand.IsNegative() {
		grand = decimal.Zero
	}

	applied := make([]dto.AppliedPromo, 0, len(vouchers))
	for _, v := range vouchers {
		applied = append(applied, dto.AppliedPromo{
			Type:               "vendor_voucher",
			Code:               v.Code,
			VendorID:           v.VendorID,
			VendorName:         v.VendorName,
			DiscountAmount:     v.DiscountAmount,
			ApplicableSubtotal: v.ApplicableSubtotal,
		})
	}

	totalDiscF, _ := totalDiscount.Float64()
	grandF, _ := grand.Float64()

	return &dto.VendorVoucherCheckoutResponse{
		CheckoutID:    sess.ID.String(),
		AppliedPromos: applied,
		PromoCount:    promoCount,
		MaxPromos:     maxPromos,
		TotalDiscount: totalDiscF,
		GrandTotal:    grandF,
	}, nil
}

func (s *checkoutService) ApplyVendorVoucher(ctx context.Context, userID string, sessionID string, req dto.ApplyVendorVoucherRequest) (*dto.VendorVoucherCheckoutResponse, error) {
	sess, err := s.sessionForUser(ctx, userID, sessionID)
	if err != nil {
		return nil, err
	}

	existing, err := parseVendorVouchers(sess.VendorVouchers)
	if err != nil {
		return nil, err
	}

	promoCount := len(existing)
	if sess.PromoCode != nil && *sess.PromoCode != "" {
		promoCount++
	}
	if promoCount >= maxPromos {
		return nil, checkoutBiz("CHECKOUT_PROMO_LIMIT", "already 2 promos applied")
	}

	// Check if this code is already applied
	code := strings.TrimSpace(req.Code)
	for _, v := range existing {
		if strings.EqualFold(v.Code, code) {
			return nil, checkoutBiz("CHECKOUT_VOUCHER_INVALID", "voucher already applied")
		}
	}

	items, _, err := parseCartSnapshot(sess.CartSnapshot)
	if err != nil {
		return nil, err
	}

	// Group items by vendor to find which vendor this voucher applies to
	vendorItems := make(map[string][]client.CartItem)
	for _, it := range items {
		price, _ := it.Price.Float64()
		ci := client.CartItem{
			ProductID: it.ProductID.String(),
			Quantity:  it.Quantity,
			Price:     price,
		}
		if it.VariantID != nil {
			vid := it.VariantID.String()
			ci.VariantID = &vid
		}
		vendorItems[it.VendorID.String()] = append(vendorItems[it.VendorID.String()], ci)
	}

	// Try validating against each vendor's items
	var result *client.VendorVoucherValidationResult
	var matchedVendorID string
	for vendorID, vItems := range vendorItems {
		res, err := s.promo.ValidateVendorVoucher(ctx, code, vendorID, userID, vItems)
		if err != nil {
			s.log.Warn("vendor voucher validation error", zap.Error(err))
			continue
		}
		if res != nil && res.Valid {
			result = res
			matchedVendorID = vendorID
			break
		}
		if res != nil && !res.Valid {
			result = res
		}
	}

	if result == nil {
		return nil, checkoutBiz("CHECKOUT_VOUCHER_INVALID", "voucher validation failed")
	}
	if !result.Valid {
		return nil, checkoutBiz("CHECKOUT_VOUCHER_INVALID", result.Message)
	}

	applied := domain.AppliedVendorVoucher{
		VoucherID:          result.VoucherID,
		Code:               result.Code,
		VendorID:           matchedVendorID,
		VendorName:         "",
		Type:               result.Type,
		DiscountAmount:     result.DiscountAmount,
		ApplicableSubtotal: result.ApplicableSubtotal,
	}
	existing = append(existing, applied)

	vJSON, err := vendorVouchersToJSON(existing)
	if err != nil {
		return nil, err
	}

	voucherDiscount := totalVoucherDiscount(existing)
	if err := s.checkout.UpdateVendorVouchers(ctx, sessionID, vJSON, voucherDiscount); err != nil {
		return nil, err
	}

	// Re-read session for accurate response
	sess, err = s.checkout.FindByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	return s.buildVendorVoucherResponse(sess, existing)
}

func (s *checkoutService) RemoveVendorVoucher(ctx context.Context, userID string, sessionID string, code string) (*dto.VendorVoucherCheckoutResponse, error) {
	sess, err := s.sessionForUser(ctx, userID, sessionID)
	if err != nil {
		return nil, err
	}

	existing, err := parseVendorVouchers(sess.VendorVouchers)
	if err != nil {
		return nil, err
	}

	found := false
	filtered := make([]domain.AppliedVendorVoucher, 0, len(existing))
	for _, v := range existing {
		if strings.EqualFold(v.Code, strings.TrimSpace(code)) {
			found = true
			continue
		}
		filtered = append(filtered, v)
	}

	if !found {
		return nil, checkoutBiz("CHECKOUT_VOUCHER_INVALID", "voucher not applied")
	}

	vJSON, err := vendorVouchersToJSON(filtered)
	if err != nil {
		return nil, err
	}

	voucherDiscount := totalVoucherDiscount(filtered)
	if err := s.checkout.UpdateVendorVouchers(ctx, sessionID, vJSON, voucherDiscount); err != nil {
		return nil, err
	}

	sess, err = s.checkout.FindByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	return s.buildVendorVoucherResponse(sess, filtered)
}

func (s *checkoutService) GetAvailableVouchers(ctx context.Context, userID string, sessionID string) (*dto.AvailableVouchersResponse, error) {
	sess, err := s.sessionForUser(ctx, userID, sessionID)
	if err != nil {
		return nil, err
	}

	items, _, err := parseCartSnapshot(sess.CartSnapshot)
	if err != nil {
		return nil, err
	}

	// Group items by vendor
	type vendorGroup struct {
		items    []client.CartItem
		subtotal decimal.Decimal
	}
	groups := make(map[string]*vendorGroup)
	for _, it := range items {
		vid := it.VendorID.String()
		g, ok := groups[vid]
		if !ok {
			g = &vendorGroup{}
			groups[vid] = g
		}
		price, _ := it.Price.Float64()
		ci := client.CartItem{
			ProductID: it.ProductID.String(),
			Quantity:  it.Quantity,
			Price:     price,
		}
		if it.VariantID != nil {
			v := it.VariantID.String()
			ci.VariantID = &v
		}
		g.items = append(g.items, ci)
		g.subtotal = g.subtotal.Add(it.Subtotal)
	}

	// For now, return empty vendor voucher groups.
	// A full implementation would call promotion-service to list available vouchers per vendor.
	vendorVoucherGroups := make([]dto.VendorVoucherGroup, 0, len(groups))
	for vendorID, g := range groups {
		subF, _ := g.subtotal.Float64()
		vendorVoucherGroups = append(vendorVoucherGroups, dto.VendorVoucherGroup{
			VendorID:       vendorID,
			VendorName:     "",
			VendorSubtotal: subF,
			Vouchers:       []dto.AvailableVendorVoucher{},
		})
	}

	return &dto.AvailableVouchersResponse{
		VendorVouchers: vendorVoucherGroups,
	}, nil
}
