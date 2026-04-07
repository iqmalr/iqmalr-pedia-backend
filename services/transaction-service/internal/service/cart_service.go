package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/repository"
)

const redisCacheTTL = 24 * time.Hour

// BusinessError carries a stable machine code for HTTP mapping.
type BusinessError struct {
	Code string
	Msg  string
}

func (e *BusinessError) Error() string { return e.Msg }

// ErrInsufficientStock is returned when the catalog rejects a requested quantity.
var ErrInsufficientStock = errors.New("insufficient stock")

// ProductInfo holds the current price and stock level for a product/variant as
// returned by the product-service catalog.
type ProductInfo struct {
	CurrentPrice float64
	Stock        int
	IsAvailable  bool
}

// ProductCatalog abstracts stock validation and product info retrieval (stub until Product Service is integrated).
type ProductCatalog interface {
	CheckStock(ctx context.Context, productID uuid.UUID, variantID *uuid.UUID, requestedQty int) error
	// GetProductInfo returns current price and stock for a product/variant.
	// It must never return a nil *ProductInfo alongside a nil error.
	GetProductInfo(ctx context.Context, productID uuid.UUID, variantID *uuid.UUID) (*ProductInfo, error)
}

type noopCatalog struct{}

// CheckStock implements ProductCatalog as a no-op for this phase.
func (noopCatalog) CheckStock(ctx context.Context, productID uuid.UUID, variantID *uuid.UUID, requestedQty int) error {
	return nil
}

// GetProductInfo implements ProductCatalog as a no-op stub: reports item as
// available with unlimited stock and no price change.  Will be replaced when
// the product-service client is wired in.
func (noopCatalog) GetProductInfo(ctx context.Context, productID uuid.UUID, variantID *uuid.UUID) (*ProductInfo, error) {
	return &ProductInfo{
		CurrentPrice: 0,  // 0 signals "unknown" — ValidateCart treats it as no price change
		Stock:        999, // effectively unlimited for noop phase
		IsAvailable:  true,
	}, nil
}

// CartService implements cart use cases.
type CartService struct {
	repo          *repository.CartRepository
	coupons       *repository.CouponRepository
	rdb           *redis.Client
	log           *zap.Logger
	catalog       ProductCatalog
	guestCartDays int
}

// NewCartService wires repositories and optional Redis. Pass nil Redis to disable cache.
func NewCartService(repo *repository.CartRepository, coupons *repository.CouponRepository, rdb *redis.Client, log *zap.Logger, catalog ProductCatalog) *CartService {
	if catalog == nil {
		catalog = noopCatalog{}
	}
	if log == nil {
		log = zap.NewNop()
	}
	return &CartService{
		repo:          repo,
		coupons:       coupons,
		rdb:           rdb,
		log:           log,
		catalog:       catalog,
		guestCartDays: 7,
	}
}

// GetOrCreateCart returns the active cart for the identity, creating one if needed.
func (s *CartService) GetOrCreateCart(ctx context.Context, userID *uuid.UUID, sessionID string) (*domain.Cart, error) {
	if userID != nil {
		c, err := s.repo.FindActiveByUserID(ctx, *userID)
		if err != nil {
			return nil, err
		}
		if c != nil {
			return c, nil
		}
		now := time.Now()
		cart := &domain.Cart{
			UserID:         userID,
			Status:         "active",
			Currency:       "IDR",
			Subtotal:       decimal.Zero,
			DiscountAmount: decimal.Zero,
			ShippingCost:   decimal.Zero,
			TaxAmount:      decimal.Zero,
			TotalAmount:    decimal.Zero,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		if err := s.repo.Create(ctx, cart); err != nil {
			return nil, err
		}
		return s.repo.FindByID(ctx, cart.ID)
	}
	if strings.TrimSpace(sessionID) == "" {
		return nil, &BusinessError{Code: "UNAUTHORIZED", Msg: "session required"}
	}
	sid := strings.TrimSpace(sessionID)
	c, err := s.repo.FindActiveBySessionID(ctx, sid)
	if err != nil {
		return nil, err
	}
	if c != nil {
		return c, nil
	}
	exp := time.Now().Add(time.Duration(s.guestCartDays) * 24 * time.Hour)
	now := time.Now()
	cart := &domain.Cart{
		SessionID:      &sid,
		Status:         "active",
		Currency:       "IDR",
		Subtotal:       decimal.Zero,
		DiscountAmount: decimal.Zero,
		ShippingCost:   decimal.Zero,
		TaxAmount:      decimal.Zero,
		TotalAmount:    decimal.Zero,
		ExpiresAt:      &exp,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.repo.Create(ctx, cart); err != nil {
		return nil, err
	}
	return s.repo.FindByID(ctx, cart.ID)
}

// GetCart returns the cart payload for GET /cart, using Redis when configured.
func (s *CartService) GetCart(ctx context.Context, userID *uuid.UUID, sessionID string) (*dto.CartGetData, error) {
	key := s.cacheKey(userID, sessionID)
	if s.rdb != nil {
		b, err := s.rdb.Get(ctx, key).Bytes()
		if err == nil {
			var cached dto.CartGetData
			if json.Unmarshal(b, &cached) == nil && cached.ID != uuid.Nil {
				return &cached, nil
			}
		} else if !errors.Is(err, redis.Nil) {
			s.log.Warn("cart cache get", zap.Error(err))
		}
	}
	cart, err := s.GetOrCreateCart(ctx, userID, sessionID)
	if err != nil {
		return nil, err
	}
	out := s.toCartGetData(cart)
	if s.rdb != nil {
		if b, err := json.Marshal(out); err == nil {
			if err := s.rdb.Set(ctx, key, b, redisCacheTTL).Err(); err != nil {
				s.log.Warn("cart cache set", zap.Error(err))
			}
		}
	}
	return out, nil
}

// AddItemToCart adds or merges a line and returns the created/updated line plus summary.
func (s *CartService) AddItemToCart(ctx context.Context, userID *uuid.UUID, sessionID string, req *dto.AddItemRequest) (*dto.AddItemData, error) {
	cart, err := s.GetOrCreateCart(ctx, userID, sessionID)
	if err != nil {
		return nil, err
	}
	price := decimal.NewFromFloat(req.Price)
	if price.LessThanOrEqual(decimal.Zero) {
		return nil, &BusinessError{Code: "PRODUCT_UNAVAILABLE", Msg: "invalid price"}
	}

	existing, ferr := s.repo.FindLineByProductVariant(ctx, cart.ID, req.ProductID, req.VariantID)
	newQty := req.Quantity
	var line *domain.CartItem
	if ferr == nil {
		newQty = existing.Quantity + req.Quantity
		if err := s.catalog.CheckStock(ctx, req.ProductID, req.VariantID, newQty); err != nil {
			if errors.Is(err, ErrInsufficientStock) {
				return nil, err
			}
			return nil, err
		}
		existing.Quantity = newQty
		existing.Subtotal = existing.Price.Mul(decimal.NewFromInt(int64(existing.Quantity)))
		if err := s.repo.SaveItem(ctx, existing); err != nil {
			return nil, err
		}
		line = existing
	} else if errors.Is(ferr, gorm.ErrRecordNotFound) {
		if err := s.catalog.CheckStock(ctx, req.ProductID, req.VariantID, req.Quantity); err != nil {
			if errors.Is(err, ErrInsufficientStock) {
				return nil, err
			}
			return nil, err
		}
		line = &domain.CartItem{
			CartID:       cart.ID,
			ProductID:    req.ProductID,
			VariantID:    req.VariantID,
			VendorID:     req.VendorID,
			ProductName:  req.ProductName,
			ProductSlug:  req.ProductSlug,
			VariantName:  req.VariantName,
			ProductImage: req.ProductImage,
			Quantity:     req.Quantity,
			Price:        price,
			Subtotal:     price.Mul(decimal.NewFromInt(int64(req.Quantity))),
			IsAvailable:  true,
		}
		if err := s.repo.CreateItem(ctx, line); err != nil {
			return nil, err
		}
	} else {
		return nil, ferr
	}

	full, err := s.recalculateCartByID(ctx, cart.ID)
	if err != nil {
		return nil, err
	}
	s.invalidate(ctx, userID, sessionID)

	var saved *domain.CartItem
	for i := range full.Items {
		if full.Items[i].ID == line.ID {
			saved = &full.Items[i]
			break
		}
	}
	if saved == nil {
		saved = line
	}
	return &dto.AddItemData{
		Item:        s.toItemResponse(*saved),
		CartSummary: s.toSummary(full),
	}, nil
}

// UpdateCartItem updates quantity; quantity 0 removes the line.
func (s *CartService) UpdateCartItem(ctx context.Context, userID *uuid.UUID, sessionID string, itemID uuid.UUID, qty int) (*dto.UpdateItemData, error) {
	cart, err := s.GetOrCreateCart(ctx, userID, sessionID)
	if err != nil {
		return nil, err
	}
	it, err := s.repo.FindItemByID(ctx, cart.ID, itemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &BusinessError{Code: "NOT_FOUND", Msg: "cart item not found"}
		}
		return nil, err
	}
	if qty == 0 {
		if err := s.repo.DeleteItem(ctx, it.ID); err != nil {
			return nil, err
		}
		full, err := s.recalculateCartByID(ctx, cart.ID)
		if err != nil {
			return nil, err
		}
		s.invalidate(ctx, userID, sessionID)
		return &dto.UpdateItemData{
			ID:          itemID,
			Quantity:    0,
			Subtotal:    0,
			CartSummary: s.toSummary(full),
		}, nil
	}
	if err := s.catalog.CheckStock(ctx, it.ProductID, it.VariantID, qty); err != nil {
		if errors.Is(err, ErrInsufficientStock) {
			return nil, err
		}
		return nil, err
	}
	it.Quantity = qty
	it.Subtotal = it.Price.Mul(decimal.NewFromInt(int64(qty)))
	if err := s.repo.SaveItem(ctx, it); err != nil {
		return nil, err
	}
	full, err := s.recalculateCartByID(ctx, cart.ID)
	if err != nil {
		return nil, err
	}
	s.invalidate(ctx, userID, sessionID)
	return &dto.UpdateItemData{
		ID:          it.ID,
		Quantity:    it.Quantity,
		Subtotal:    it.Subtotal.InexactFloat64(),
		CartSummary: s.toSummary(full),
	}, nil
}

// RemoveCartItem deletes a single line.
func (s *CartService) RemoveCartItem(ctx context.Context, userID *uuid.UUID, sessionID string, itemID uuid.UUID) (*dto.RemoveItemData, error) {
	cart, err := s.GetOrCreateCart(ctx, userID, sessionID)
	if err != nil {
		return nil, err
	}
	if _, err := s.repo.FindItemByID(ctx, cart.ID, itemID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &BusinessError{Code: "NOT_FOUND", Msg: "cart item not found"}
		}
		return nil, err
	}
	if err := s.repo.DeleteItem(ctx, itemID); err != nil {
		return nil, err
	}
	full, err := s.recalculateCartByID(ctx, cart.ID)
	if err != nil {
		return nil, err
	}
	s.invalidate(ctx, userID, sessionID)
	return &dto.RemoveItemData{CartSummary: s.toSummary(full)}, nil
}

// ClearCart removes all lines and zeroes totals.
func (s *CartService) ClearCart(ctx context.Context, userID *uuid.UUID, sessionID string) error {
	cart, err := s.GetOrCreateCart(ctx, userID, sessionID)
	if err != nil {
		return err
	}
	if err := s.repo.DeleteAllItems(ctx, cart.ID); err != nil {
		return err
	}
	cart.CouponID = nil
	cart.Subtotal = decimal.Zero
	cart.DiscountAmount = decimal.Zero
	cart.ShippingCost = decimal.Zero
	cart.TaxAmount = decimal.Zero
	cart.TotalAmount = decimal.Zero
	if err := s.repo.Save(ctx, cart); err != nil {
		return err
	}
	s.invalidate(ctx, userID, sessionID)
	return nil
}

// MergeGuestCart merges a guest session cart into the authenticated user's cart.
func (s *CartService) MergeGuestCart(ctx context.Context, userID uuid.UUID, guestSessionID string) (*dto.MergeCartData, error) {
	guestSessionID = strings.TrimSpace(guestSessionID)
	if guestSessionID == "" {
		return nil, &BusinessError{Code: "INVALID_REQUEST", Msg: "session_id required"}
	}
	var merged, skipped int
	err := s.repo.Transaction(ctx, func(tx *gorm.DB) error {
		cr := s.repo.WithTx(tx)

		guestCart, err := cr.FindActiveBySessionID(ctx, guestSessionID)
		if err != nil {
			return err
		}
		if guestCart == nil {
			return nil
		}
		userCart, err := cr.FindActiveByUserID(ctx, userID)
		if err != nil {
			return err
		}
		if userCart == nil {
			now := time.Now()
			userCart = &domain.Cart{
				UserID:         &userID,
				Status:         "active",
				Currency:       "IDR",
				Subtotal:       decimal.Zero,
				DiscountAmount: decimal.Zero,
				ShippingCost:   decimal.Zero,
				TaxAmount:      decimal.Zero,
				TotalAmount:    decimal.Zero,
				CreatedAt:      now,
				UpdatedAt:      now,
			}
			if err := cr.Create(ctx, userCart); err != nil {
				return err
			}
			var err2 error
			userCart, err2 = cr.FindByID(ctx, userCart.ID)
			if err2 != nil {
				return err2
			}
		}
		if guestCart.ID == userCart.ID {
			return nil
		}
		if err := cr.ReloadItems(ctx, guestCart); err != nil {
			return err
		}
		for _, gi := range guestCart.Items {
			userLine, lerr := cr.FindLineByProductVariant(ctx, userCart.ID, gi.ProductID, gi.VariantID)
			if lerr == nil {
				newQty := userLine.Quantity + gi.Quantity
				if err := s.catalog.CheckStock(ctx, gi.ProductID, gi.VariantID, newQty); err != nil {
					if errors.Is(err, ErrInsufficientStock) {
						skipped++
						continue
					}
					return err
				}
				userLine.Quantity = newQty
				userLine.Subtotal = userLine.Price.Mul(decimal.NewFromInt(int64(userLine.Quantity)))
				if err := cr.SaveItem(ctx, userLine); err != nil {
					return err
				}
				if err := cr.DeleteItem(ctx, gi.ID); err != nil {
					return err
				}
				merged++
				continue
			}
			if errors.Is(lerr, gorm.ErrRecordNotFound) {
				if err := cr.UpdateItemCartID(ctx, gi.ID, userCart.ID); err != nil {
					return err
				}
				merged++
				continue
			}
			return lerr
		}
		if err := cr.MarkCartStatus(ctx, guestCart.ID, "converted"); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	uc, err := s.repo.FindActiveByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if uc == nil {
		return &dto.MergeCartData{MergedItems: merged, SkippedItems: skipped, CartSummary: dto.CartSummary{}}, nil
	}
	full, err := s.recalculateCartByID(ctx, uc.ID)
	if err != nil {
		return nil, err
	}
	s.invalidate(ctx, &userID, "")
	s.invalidate(ctx, nil, guestSessionID)
	return &dto.MergeCartData{
		MergedItems:  merged,
		SkippedItems: skipped,
		CartSummary:  s.toSummary(full),
	}, nil
}

// ApplyCoupon validates and attaches a coupon to the cart.
func (s *CartService) ApplyCoupon(ctx context.Context, userID *uuid.UUID, sessionID string, code string) (*dto.ApplyCouponData, error) {
	cart, err := s.GetOrCreateCart(ctx, userID, sessionID)
	if err != nil {
		return nil, err
	}
	if err := s.repo.ReloadItems(ctx, cart); err != nil {
		return nil, err
	}
	if len(cart.Items) == 0 {
		return nil, &BusinessError{Code: "CART_EMPTY", Msg: "cart is empty"}
	}
	sub := decimal.Zero
	for _, it := range cart.Items {
		sub = sub.Add(it.Subtotal)
	}
	cart.Subtotal = sub

	cp, err := s.coupons.FindByCode(ctx, strings.TrimSpace(code))
	if err != nil {
		return nil, err
	}
	if cp == nil {
		return nil, &BusinessError{Code: "COUPON_INVALID", Msg: "coupon not found"}
	}
	if err := s.assertCouponValid(cart, cp); err != nil {
		return nil, err
	}
	cid := cp.ID
	cart.CouponID = &cid
	if err := s.repo.Save(ctx, cart); err != nil {
		return nil, err
	}
	full, err := s.recalculateCartByID(ctx, cart.ID)
	if err != nil {
		return nil, err
	}
	s.invalidate(ctx, userID, sessionID)
	ac := s.toAppliedCoupon(cp)
	return &dto.ApplyCouponData{
		Coupon:         ac,
		DiscountAmount: full.DiscountAmount.InexactFloat64(),
		CartSummary:    s.toSummary(full),
	}, nil
}

// RemoveCoupon clears coupon fields and recalculates totals.
func (s *CartService) RemoveCoupon(ctx context.Context, userID *uuid.UUID, sessionID string) (*dto.CartGetData, error) {
	cart, err := s.GetOrCreateCart(ctx, userID, sessionID)
	if err != nil {
		return nil, err
	}
	cart.CouponID = nil
	cart.DiscountAmount = decimal.Zero
	if err := s.repo.Save(ctx, cart); err != nil {
		return nil, err
	}
	full, err := s.recalculateCartByID(ctx, cart.ID)
	if err != nil {
		return nil, err
	}
	s.invalidate(ctx, userID, sessionID)
	return s.toCartGetDataPtr(full), nil
}

// ValidateCart checks every cart line against the product-service catalog for
// current stock and price, and returns a summary the checkout flow can act on.
// It never mutates the cart — callers must decide whether to remove lines.
func (s *CartService) ValidateCart(ctx context.Context, userID *uuid.UUID, sessionID string) (*dto.ValidateCartData, error) {
	cart, err := s.GetOrCreateCart(ctx, userID, sessionID)
	if err != nil {
		return nil, err
	}
	if err := s.repo.ReloadItems(ctx, cart); err != nil {
		return nil, err
	}

	items := make([]dto.ValidateCartItemResult, 0, len(cart.Items))
	removed := make([]dto.RemovedCartItem, 0)
	warnings := make([]dto.CartValidationWarning, 0)
	valid := true

	for _, it := range cart.Items {
		info, err := s.catalog.GetProductInfo(ctx, it.ProductID, it.VariantID)
		if err != nil {
			s.log.Warn("validate cart: product info error",
				zap.Stringer("product_id", it.ProductID),
				zap.Error(err),
			)
			// Treat catalog errors as "unavailable" so checkout cannot proceed.
			removed = append(removed, dto.RemovedCartItem{
				CartItemID:  it.ID,
				ProductName: it.ProductName,
				Reason:      "Product unavailable",
			})
			valid = false
			continue
		}

		if !info.IsAvailable {
			removed = append(removed, dto.RemovedCartItem{
				CartItemID:  it.ID,
				ProductName: it.ProductName,
				Reason:      "Product unavailable",
			})
			valid = false
			continue
		}

		// Determine item status based on requested quantity vs available stock.
		status := "available"
		if info.Stock <= 0 {
			status = "unavailable"
			valid = false
		} else if info.Stock < it.Quantity {
			status = "insufficient_stock"
			valid = false
		}

		cartPrice := it.Price.InexactFloat64()
		currentPrice := info.CurrentPrice
		// When the noop catalog returns 0, treat it as "price unknown — no change".
		priceChanged := false
		if currentPrice > 0 && currentPrice != cartPrice {
			priceChanged = true
			warnings = append(warnings, dto.CartValidationWarning{
				Type: "price_change",
				Message: fmt.Sprintf(
					"Harga %s berubah dari Rp%.0f menjadi Rp%.0f",
					it.ProductName, cartPrice, currentPrice,
				),
			})
		}
		if currentPrice == 0 {
			// Catalog did not supply a price; echo the cart price so the field is
			// always populated and price_changed stays false.
			currentPrice = cartPrice
		}

		items = append(items, dto.ValidateCartItemResult{
			CartItemID:        it.ID,
			ProductID:         it.ProductID,
			ProductName:       it.ProductName,
			RequestedQuantity: it.Quantity,
			AvailableStock:    info.Stock,
			Status:            status,
			PriceChanged:      priceChanged,
			CurrentPrice:      currentPrice,
			CartPrice:         cartPrice,
		})
	}

	return &dto.ValidateCartData{
		Valid:        valid,
		Items:        items,
		RemovedItems: removed,
		Warnings:     warnings,
	}, nil
}

func (s *CartService) recalculateCartByID(ctx context.Context, cartID uuid.UUID) (*domain.Cart, error) {
	cart, err := s.repo.FindByID(ctx, cartID)
	if err != nil {
		return nil, err
	}
	return s.recalculateCart(ctx, cart)
}

func (s *CartService) recalculateCart(ctx context.Context, cart *domain.Cart) (*domain.Cart, error) {
	if err := s.repo.ReloadItems(ctx, cart); err != nil {
		return nil, err
	}
	sub := decimal.Zero
	for i := range cart.Items {
		it := &cart.Items[i]
		it.Subtotal = it.Price.Mul(decimal.NewFromInt(int64(it.Quantity)))
		if err := s.repo.SaveItem(ctx, it); err != nil {
			return nil, err
		}
		sub = sub.Add(it.Subtotal)
	}
	cart.Subtotal = sub

	if cart.CouponID != nil {
		cp, err := s.coupons.FindByID(ctx, *cart.CouponID)
		if err != nil || cp == nil {
			cart.CouponID = nil
			cart.DiscountAmount = decimal.Zero
		} else if err := s.assertCouponValid(cart, cp); err != nil {
			cart.CouponID = nil
			cart.DiscountAmount = decimal.Zero
		} else {
			disc, err := s.computeDiscountAmount(cart, cp)
			if err != nil {
				cart.CouponID = nil
				cart.DiscountAmount = decimal.Zero
			} else {
				cart.DiscountAmount = disc
			}
		}
	} else {
		cart.DiscountAmount = decimal.Zero
	}

	cart.TotalAmount = cart.Subtotal.Sub(cart.DiscountAmount).Add(cart.ShippingCost).Add(cart.TaxAmount)
	if cart.TotalAmount.IsNegative() {
		cart.TotalAmount = decimal.Zero
	}
	if err := s.repo.Save(ctx, cart); err != nil {
		return nil, err
	}
	return s.repo.FindByID(ctx, cart.ID)
}

func (s *CartService) assertCouponValid(cart *domain.Cart, cp *domain.Coupon) error {
	now := time.Now()
	if !cp.IsActive {
		return &BusinessError{Code: "COUPON_INVALID", Msg: "coupon is not active"}
	}
	if now.Before(cp.ValidFrom) || now.After(cp.ValidUntil) {
		return &BusinessError{Code: "COUPON_EXPIRED", Msg: "coupon is not valid at this time"}
	}
	if cp.UsageLimit != nil && cp.UsedCount >= *cp.UsageLimit {
		return &BusinessError{Code: "COUPON_LIMIT_REACHED", Msg: "coupon usage limit reached"}
	}
	if cart.Subtotal.LessThan(cp.MinOrderAmount) {
		return &BusinessError{Code: "COUPON_INVALID", Msg: "minimum order amount not met"}
	}
	return nil
}

func (s *CartService) computeDiscountAmount(cart *domain.Cart, cp *domain.Coupon) (decimal.Decimal, error) {
	switch strings.ToLower(strings.TrimSpace(cp.Type)) {
	case "percentage":
		d := cart.Subtotal.Mul(cp.Value).Div(decimal.NewFromInt(100))
		if cp.MaxDiscount != nil && d.GreaterThan(*cp.MaxDiscount) {
			d = *cp.MaxDiscount
		}
		if d.GreaterThan(cart.Subtotal) {
			d = cart.Subtotal
		}
		return d, nil
	case "fixed":
		d := cp.Value
		if d.GreaterThan(cart.Subtotal) {
			d = cart.Subtotal
		}
		return d, nil
	case "shipping":
		return decimal.Zero, nil
	default:
		return decimal.Zero, nil
	}
}

func (s *CartService) cacheKey(userID *uuid.UUID, sessionID string) string {
	if userID != nil {
		return "cart:user:" + userID.String()
	}
	return "cart:guest:" + sessionID
}

func (s *CartService) invalidate(ctx context.Context, userID *uuid.UUID, sessionID string) {
	if s.rdb == nil {
		return
	}
	key := s.cacheKey(userID, sessionID)
	if err := s.rdb.Del(ctx, key).Err(); err != nil {
		s.log.Warn("cart cache del", zap.String("key", key), zap.Error(err))
	}
}

func (s *CartService) toSummary(c *domain.Cart) dto.CartSummary {
	distinct := len(c.Items)
	return dto.CartSummary{
		ItemCount:      distinct,
		Subtotal:       c.Subtotal.InexactFloat64(),
		DiscountAmount: c.DiscountAmount.InexactFloat64(),
		TotalAmount:    c.TotalAmount.InexactFloat64(),
	}
}

func (s *CartService) toItemResponse(it domain.CartItem) dto.CartItemResponse {
	return dto.CartItemResponse{
		ID:           it.ID,
		ProductID:    it.ProductID,
		VariantID:    it.VariantID,
		VendorID:     it.VendorID,
		ProductName:  it.ProductName,
		ProductSlug:  it.ProductSlug,
		VariantName:  it.VariantName,
		ProductImage: it.ProductImage,
		Quantity:     it.Quantity,
		Price:        it.Price.InexactFloat64(),
		Subtotal:     it.Subtotal.InexactFloat64(),
		IsAvailable:  it.IsAvailable,
	}
}

func (s *CartService) toAppliedCoupon(cp *domain.Coupon) dto.AppliedCouponResponse {
	out := dto.AppliedCouponResponse{
		Code:          cp.Code,
		Name:          cp.Name,
		DiscountType:  cp.Type,
		DiscountValue: cp.Value.InexactFloat64(),
		MinPurchase:   cp.MinOrderAmount.InexactFloat64(),
	}
	if cp.MaxDiscount != nil {
		md := cp.MaxDiscount.InexactFloat64()
		out.MaxDiscount = &md
	}
	return out
}

func (s *CartService) toCartGetData(c *domain.Cart) *dto.CartGetData {
	return s.toCartGetDataPtr(c)
}

func (s *CartService) toCartGetDataPtr(c *domain.Cart) *dto.CartGetData {
	items := make([]dto.CartItemResponse, 0, len(c.Items))
	for _, it := range c.Items {
		items = append(items, s.toItemResponse(it))
	}
	var applied *dto.AppliedCouponResponse
	if c.Coupon != nil {
		ac := s.toAppliedCoupon(c.Coupon)
		applied = &ac
	}
	return &dto.CartGetData{
		ID:             c.ID,
		UserID:         c.UserID,
		SessionID:      c.SessionID,
		Items:          items,
		ItemCount:      len(items),
		Subtotal:       c.Subtotal.InexactFloat64(),
		DiscountAmount: c.DiscountAmount.InexactFloat64(),
		ShippingCost:   c.ShippingCost.InexactFloat64(),
		TaxAmount:      c.TaxAmount.InexactFloat64(),
		TotalAmount:    c.TotalAmount.InexactFloat64(),
		AppliedCoupon:  applied,
	}
}
