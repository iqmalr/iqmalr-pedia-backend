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

	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/repository"
)

// OrderService defines customer, vendor, and internal order operations.
type OrderService interface {
	CreateOrder(ctx context.Context, userID string, req dto.CreateOrderRequest) (*dto.OrderResponse, error)
	// CreateOrderForCheckout creates an order from frozen snapshot lines and session pricing; clears the specified cart.
	CreateOrderForCheckout(ctx context.Context, userID string, cartID uuid.UUID, snapshotItems []domain.CartItem, discountAmount, shippingCost decimal.Decimal, currency string, req dto.CreateOrderRequest) (*dto.OrderResponse, error)
	GetOrderByID(ctx context.Context, userID string, actorRole string, id string) (*dto.OrderResponse, error)
	GetByOrderNumber(ctx context.Context, userID string, actorRole string, orderNumber string) (*dto.OrderResponse, error)
	ListOrders(ctx context.Context, userID string, query dto.ListOrdersQuery) (*dto.OrderListResponse, error)
	CancelOrder(ctx context.Context, userID string, id string, req dto.CancelOrderRequest) error
	GetVendorOrderItems(ctx context.Context, vendorID string, query dto.ListVendorOrderItemsQuery, actorUserID string, actorRole string) (*dto.VendorOrderItemListResponse, error)
	UpdateOrderStatus(ctx context.Context, id string, req dto.UpdateOrderStatusRequest, actorUserID string, actorRole string) error
	UpdateFulfillment(ctx context.Context, orderID string, itemID string, req dto.UpdateFulfillmentRequest, actorUserID string, actorRole string) error
	ConfirmOrder(ctx context.Context, orderID string) error
}

type orderService struct {
	db           *gorm.DB
	orders       repository.OrderRepository
	items        repository.OrderItemRepository
	hist         repository.OrderStatusHistoryRepository
	carts        *repository.CartRepository
	couponUsages repository.CouponUsageRepository
	coupons      *repository.CouponRepository
	log          *zap.Logger
}

// NewOrderService wires order repositories and cart access for checkout-from-cart.
func NewOrderService(
	db *gorm.DB,
	orders repository.OrderRepository,
	items repository.OrderItemRepository,
	hist repository.OrderStatusHistoryRepository,
	carts *repository.CartRepository,
	couponUsages repository.CouponUsageRepository,
	coupons *repository.CouponRepository,
	log *zap.Logger,
) OrderService {
	if log == nil {
		log = zap.NewNop()
	}
	return &orderService{
		db:           db,
		orders:       orders,
		items:        items,
		hist:         hist,
		carts:        carts,
		couponUsages: couponUsages,
		coupons:      coupons,
		log:          log,
	}
}

func orderBiz(code, msg string) error {
	return &BusinessError{Code: code, Msg: msg}
}

func isAdminRole(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "admin", "super_admin", "superadmin":
		return true
	default:
		return false
	}
}

func parseUserUUID(userID string) (uuid.UUID, error) {
	return uuid.Parse(strings.TrimSpace(userID))
}

// CreateOrder builds an order from the user's cart and request payload (atomic).
func (s *orderService) CreateOrder(ctx context.Context, userID string, req dto.CreateOrderRequest) (*dto.OrderResponse, error) {
	uid, err := parseUserUUID(userID)
	if err != nil {
		return nil, orderBiz("INVALID_BODY", "invalid user")
	}
	if req.ShippingAddress == nil {
		return nil, orderBiz("INVALID_ADDRESS", "shipping_address is required")
	}

	cart, err := s.carts.FindActiveByUserID(ctx, uid)
	if err != nil {
		return nil, err
	}
	if cart == nil || len(cart.Items) == 0 {
		return nil, orderBiz("CART_EMPTY", "cart is empty")
	}

	matched, err := matchCartLines(cart.Items, req.Items)
	if err != nil {
		return nil, orderBiz("ORDER_ITEM_MISMATCH", err.Error())
	}

	shippingJSON, err := json.Marshal(req.ShippingAddress)
	if err != nil {
		return nil, err
	}
	var billingJSON datatypes.JSON
	if req.BillingAddress != nil {
		b, err := json.Marshal(req.BillingAddress)
		if err != nil {
			return nil, err
		}
		billingJSON = datatypes.JSON(b)
	} else {
		billingJSON = datatypes.JSON(shippingJSON)
	}

	var created *domain.Order
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		oRepo := s.orders.WithTx(tx)
		iRepo := s.items.WithTx(tx)
		hRepo := s.hist.WithTx(tx)
		cRepo := s.carts.WithTx(tx)

		day := time.Now().UTC()
		seq, err := oRepo.NextOrderSequence(ctx, day)
		if err != nil {
			return err
		}
		orderNumber := domain.GenerateOrderNumber(day, seq)

		subtotal := decimal.Zero
		for _, ci := range matched {
			subtotal = subtotal.Add(ci.Subtotal)
		}
		discount := cart.DiscountAmount
		shippingCost := decimal.Zero
		tax := decimal.Zero
		serviceFee := decimal.Zero
		total := subtotal.Sub(discount).Add(shippingCost).Add(tax).Add(serviceFee)
		if total.IsNegative() {
			total = decimal.Zero
		}

		o := &domain.Order{
			UserID:            uid,
			OrderNumber:       orderNumber,
			Status:            domain.OrderStatusPending,
			PaymentStatus:     domain.PaymentStatusPending,
			FulfillmentStatus: domain.FulfillmentStatusUnfulfilled,
			ShippingAddress:   datatypes.JSON(shippingJSON),
			BillingAddress:    billingJSON,
			Subtotal:          subtotal,
			DiscountAmount:    discount,
			ShippingCost:      shippingCost,
			TaxAmount:         tax,
			ServiceFee:        serviceFee,
			TotalAmount:       total,
			Currency:          cart.Currency,
			Notes:             req.Notes,
			Source:            "web",
		}
		if req.ShippingMethodID != nil {
			o.ShippingMethod = req.ShippingMethodID
		}
		if cart.CouponID != nil {
			o.CouponID = cart.CouponID
		}
		if req.CouponCode != nil && *req.CouponCode != "" {
			o.CouponCode = req.CouponCode
		}
		if req.PaymentMethod != "" {
			// stored in payment stub only for now
		}

		if err := oRepo.Create(ctx, o); err != nil {
			return err
		}

		orderItems := make([]domain.OrderItem, 0, len(matched))
		for _, ci := range matched {
			oi := domain.OrderItem{
				OrderID:       o.ID,
				ProductID:     ci.ProductID,
				VariantID:     ci.VariantID,
				VendorID:      ci.VendorID,
				ProductName:   ci.ProductName,
				ProductSlug:   ci.ProductSlug,
				VariantName:   ci.VariantName,
				ProductImage:  ci.ProductImage,
				Quantity:      ci.Quantity,
				Price:         ci.Price,
				DiscountPrice: ci.DiscountPrice,
				Subtotal:      ci.Subtotal,
				Weight:        ci.Weight,
				Status:        domain.OrderItemStatusPending,
				IsDigital:     ci.IsDigital,
			}
			if ci.Notes != nil {
				// OrderItem has no notes in domain - skip
			}
			orderItems = append(orderItems, oi)
		}
		if err := iRepo.CreateBatch(ctx, orderItems); err != nil {
			return err
		}

		st := string(domain.OrderStatusPending)
		h := &domain.OrderStatusHistory{
			OrderID:           o.ID,
			StatusTo:          st,
			PaymentStatusTo:   strPtr(string(domain.PaymentStatusPending)),
			FulfillmentStatusTo: strPtr(string(domain.FulfillmentStatusUnfulfilled)),
			ChangedByType:     "customer",
			ChangedBy:         &uid,
			Metadata:          datatypes.JSON([]byte("{}")),
		}
		if err := hRepo.Create(ctx, h); err != nil {
			return err
		}

		if err := cRepo.DeleteAllItems(ctx, cart.ID); err != nil {
			return err
		}
		cart.CouponID = nil
		cart.Subtotal = decimal.Zero
		cart.DiscountAmount = decimal.Zero
		cart.ShippingCost = decimal.Zero
		cart.TaxAmount = decimal.Zero
		cart.TotalAmount = decimal.Zero
		if err := cRepo.Save(ctx, cart); err != nil {
			return err
		}

		created, err = oRepo.FindByID(ctx, o.ID.String())
		return err
	})
	if err != nil {
		return nil, err
	}

	return s.toOrderResponse(ctx, created, &req)
}

// CreateOrderForCheckout is used by the checkout flow so order lines match the cart snapshot, not a mutated live cart.
func (s *orderService) CreateOrderForCheckout(ctx context.Context, userID string, cartID uuid.UUID, snapshotItems []domain.CartItem, discountAmount, shippingCost decimal.Decimal, currency string, req dto.CreateOrderRequest) (*dto.OrderResponse, error) {
	uid, err := parseUserUUID(userID)
	if err != nil {
		return nil, orderBiz("INVALID_BODY", "invalid user")
	}
	if req.ShippingAddress == nil {
		return nil, orderBiz("INVALID_ADDRESS", "shipping_address is required")
	}
	if len(snapshotItems) == 0 {
		return nil, orderBiz("CART_EMPTY", "checkout snapshot has no items")
	}

	cart, err := s.carts.FindByID(ctx, cartID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, orderBiz("CART_EMPTY", "cart not found")
		}
		return nil, err
	}
	if cart.UserID == nil || *cart.UserID != uid {
		return nil, orderBiz("ORDER_FORBIDDEN", "cart does not belong to user")
	}
	if cart.Status != "active" {
		return nil, orderBiz("CART_EMPTY", "cart is not active")
	}

	matched, err := matchCartLines(snapshotItems, req.Items)
	if err != nil {
		return nil, orderBiz("ORDER_ITEM_MISMATCH", err.Error())
	}

	shippingJSON, err := json.Marshal(req.ShippingAddress)
	if err != nil {
		return nil, err
	}
	var billingJSON datatypes.JSON
	if req.BillingAddress != nil {
		b, err := json.Marshal(req.BillingAddress)
		if err != nil {
			return nil, err
		}
		billingJSON = datatypes.JSON(b)
	} else {
		billingJSON = datatypes.JSON(shippingJSON)
	}

	cur := strings.TrimSpace(currency)
	if cur == "" {
		cur = cart.Currency
	}

	var created *domain.Order
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		oRepo := s.orders.WithTx(tx)
		iRepo := s.items.WithTx(tx)
		hRepo := s.hist.WithTx(tx)
		cRepo := s.carts.WithTx(tx)

		day := time.Now().UTC()
		seq, err := oRepo.NextOrderSequence(ctx, day)
		if err != nil {
			return err
		}
		orderNumber := domain.GenerateOrderNumber(day, seq)

		subtotal := decimal.Zero
		for _, ci := range matched {
			subtotal = subtotal.Add(ci.Subtotal)
		}
		discount := discountAmount
		tax := decimal.Zero
		serviceFee := decimal.Zero
		total := subtotal.Sub(discount).Add(shippingCost).Add(tax).Add(serviceFee)
		if total.IsNegative() {
			total = decimal.Zero
		}

		o := &domain.Order{
			UserID:            uid,
			OrderNumber:       orderNumber,
			Status:            domain.OrderStatusPending,
			PaymentStatus:     domain.PaymentStatusPending,
			FulfillmentStatus: domain.FulfillmentStatusUnfulfilled,
			ShippingAddress:   datatypes.JSON(shippingJSON),
			BillingAddress:    billingJSON,
			Subtotal:          subtotal,
			DiscountAmount:    discount,
			ShippingCost:      shippingCost,
			TaxAmount:         tax,
			ServiceFee:        serviceFee,
			TotalAmount:       total,
			Currency:          cur,
			Notes:             req.Notes,
			Source:            "web",
		}
		if req.ShippingMethodID != nil {
			o.ShippingMethod = req.ShippingMethodID
		}
		if cart.CouponID != nil {
			o.CouponID = cart.CouponID
		}
		if req.CouponCode != nil && *req.CouponCode != "" {
			o.CouponCode = req.CouponCode
		}

		if err := oRepo.Create(ctx, o); err != nil {
			return err
		}

		orderItems := make([]domain.OrderItem, 0, len(matched))
		for _, ci := range matched {
			oi := domain.OrderItem{
				OrderID:       o.ID,
				ProductID:     ci.ProductID,
				VariantID:     ci.VariantID,
				VendorID:      ci.VendorID,
				ProductName:   ci.ProductName,
				ProductSlug:   ci.ProductSlug,
				VariantName:   ci.VariantName,
				ProductImage:  ci.ProductImage,
				Quantity:      ci.Quantity,
				Price:         ci.Price,
				DiscountPrice: ci.DiscountPrice,
				Subtotal:      ci.Subtotal,
				Weight:        ci.Weight,
				Status:        domain.OrderItemStatusPending,
				IsDigital:     ci.IsDigital,
			}
			orderItems = append(orderItems, oi)
		}
		if err := iRepo.CreateBatch(ctx, orderItems); err != nil {
			return err
		}

		st := string(domain.OrderStatusPending)
		h := &domain.OrderStatusHistory{
			OrderID:             o.ID,
			StatusTo:            st,
			PaymentStatusTo:     strPtr(string(domain.PaymentStatusPending)),
			FulfillmentStatusTo: strPtr(string(domain.FulfillmentStatusUnfulfilled)),
			ChangedByType:       "customer",
			ChangedBy:           &uid,
			Metadata:            datatypes.JSON([]byte("{}")),
		}
		if err := hRepo.Create(ctx, h); err != nil {
			return err
		}

		if err := cRepo.DeleteAllItems(ctx, cart.ID); err != nil {
			return err
		}
		cart.CouponID = nil
		cart.Subtotal = decimal.Zero
		cart.DiscountAmount = decimal.Zero
		cart.ShippingCost = decimal.Zero
		cart.TaxAmount = decimal.Zero
		cart.TotalAmount = decimal.Zero
		if err := cRepo.Save(ctx, cart); err != nil {
			return err
		}

		created, err = oRepo.FindByID(ctx, o.ID.String())
		return err
	})
	if err != nil {
		return nil, err
	}

	return s.toOrderResponse(ctx, created, &req)
}

func strPtr(s string) *string { return &s }

func matchCartLines(cartItems []domain.CartItem, want []dto.CreateOrderItemLine) ([]domain.CartItem, error) {
	findLine := func(pid uuid.UUID, vid *uuid.UUID) *domain.CartItem {
		for i := range cartItems {
			ci := &cartItems[i]
			if ci.ProductID != pid {
				continue
			}
			if (vid == nil && ci.VariantID == nil) || (vid != nil && ci.VariantID != nil && *ci.VariantID == *vid) {
				return ci
			}
		}
		return nil
	}
	out := make([]domain.CartItem, 0, len(want))
	for _, w := range want {
		line := findLine(w.ProductID, w.VariantID)
		if line == nil {
			return nil, fmt.Errorf("product/variant not in cart")
		}
		if w.Quantity != line.Quantity {
			return nil, fmt.Errorf("quantity does not match cart for product %s", w.ProductID)
		}
		out = append(out, *line)
	}
	return out, nil
}

// GetOrderByID returns order detail if the user owns it or actor is admin.
func (s *orderService) GetOrderByID(ctx context.Context, userID string, actorRole string, id string) (*dto.OrderResponse, error) {
	uid, err := parseUserUUID(userID)
	if err != nil {
		return nil, orderBiz("INVALID_BODY", "invalid user")
	}
	o, err := s.orders.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, orderBiz("ORDER_NOT_FOUND", "order not found")
		}
		return nil, err
	}
	if o.UserID != uid && !isAdminRole(actorRole) {
		return nil, orderBiz("ORDER_FORBIDDEN", "forbidden")
	}
	return s.toOrderResponse(ctx, o, nil)
}

// GetByOrderNumber loads an order by order_number with the same access rules as GetOrderByID.
func (s *orderService) GetByOrderNumber(ctx context.Context, userID string, actorRole string, orderNumber string) (*dto.OrderResponse, error) {
	uid, err := parseUserUUID(userID)
	if err != nil {
		return nil, orderBiz("INVALID_BODY", "invalid user")
	}
	o, err := s.orders.FindByOrderNumber(ctx, orderNumber)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, orderBiz("ORDER_NOT_FOUND", "order not found")
		}
		return nil, err
	}
	if o.UserID != uid && !isAdminRole(actorRole) {
		return nil, orderBiz("ORDER_FORBIDDEN", "forbidden")
	}
	return s.toOrderResponse(ctx, o, nil)
}

// ListOrders returns paginated orders for the authenticated user.
func (s *orderService) ListOrders(ctx context.Context, userID string, query dto.ListOrdersQuery) (*dto.OrderListResponse, error) {
	if _, err := parseUserUUID(userID); err != nil {
		return nil, orderBiz("INVALID_BODY", "invalid user")
	}
	rows, total, err := s.orders.List(ctx, userID, query)
	if err != nil {
		return nil, err
	}
	page := query.Page
	if page < 1 {
		page = 1
	}
	limit := query.Limit
	if limit < 1 {
		limit = 10
	}
	pages := int(total) / limit
	if int(total)%limit != 0 {
		pages++
	}
	out := make([]dto.OrderListItem, 0, len(rows))
	for _, o := range rows {
		out = append(out, s.toOrderListItem(o))
	}
	return &dto.OrderListResponse{
		Orders: out,
		Pagination: dto.PaginationMeta{
			Total:      total,
			Page:       page,
			Limit:      limit,
			TotalPages: pages,
		},
	}, nil
}

// CancelOrder cancels an order for eligible statuses (owner only).
func (s *orderService) CancelOrder(ctx context.Context, userID string, id string, req dto.CancelOrderRequest) error {
	uid, err := parseUserUUID(userID)
	if err != nil {
		return orderBiz("INVALID_BODY", "invalid user")
	}
	o, err := s.orders.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return orderBiz("ORDER_NOT_FOUND", "order not found")
		}
		return err
	}
	if o.UserID != uid {
		return orderBiz("ORDER_FORBIDDEN", "forbidden")
	}
	switch o.Status {
	case domain.OrderStatusPending, domain.OrderStatusConfirmed, domain.OrderStatusProcessing:
	default:
		return orderBiz("ORDER_CANNOT_CANCEL", "order cannot be cancelled in current status")
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		oRepo := s.orders.WithTx(tx)
		hRepo := s.hist.WithTx(tx)
		if err := oRepo.Cancel(ctx, id, req.Reason, userID); err != nil {
			return err
		}
		from := string(o.Status)
		h := &domain.OrderStatusHistory{
			OrderID:       o.ID,
			StatusFrom:    &from,
			StatusTo:      string(domain.OrderStatusCancelled),
			Reason:        &req.Reason,
			ChangedByType: "customer",
			ChangedBy:     &uid,
			Metadata:      datatypes.JSON([]byte("{}")),
		}
		if err := hRepo.Create(ctx, h); err != nil {
			return err
		}

		// Invalidate coupon usage when a paid order is cancelled.
		// Failures here must NEVER roll back the cancellation — only warn.
		if o.CouponCode != nil && *o.CouponCode != "" &&
			o.PaymentStatus == domain.PaymentStatusPaid &&
			s.couponUsages != nil && s.coupons != nil {
			func() {
				usage, err := s.couponUsages.WithTx(tx).FindByOrderID(ctx, o.ID)
				if err != nil {
					s.log.Warn("coupon usage lookup failed during cancel",
						zap.String("order_id", o.ID.String()),
						zap.Error(err),
					)
					return
				}
				if usage == nil || !usage.IsValid {
					return // nothing to invalidate
				}

				invalidationReason := "Order cancelled"
				if err := s.couponUsages.WithTx(tx).Invalidate(ctx, usage.ID, invalidationReason); err != nil {
					s.log.Warn("coupon usage invalidation failed",
						zap.String("usage_id", usage.ID.String()),
						zap.String("order_id", o.ID.String()),
						zap.Error(err),
					)
					return
				}

				if err := tx.WithContext(ctx).
					Model(&domain.Coupon{}).
					Where("id = ?", usage.CouponID).
					Update("used_count", gorm.Expr("GREATEST(used_count - 1, 0)")).Error; err != nil {
					s.log.Warn("coupon used_count decrement failed",
						zap.String("coupon_id", usage.CouponID.String()),
						zap.Error(err),
					)
				}
			}()
		}

		return nil
	})
}

// GetVendorOrderItems lists line items for a vendor store (vendor id must match actor or admin).
func (s *orderService) GetVendorOrderItems(ctx context.Context, vendorID string, query dto.ListVendorOrderItemsQuery, actorUserID string, actorRole string) (*dto.VendorOrderItemListResponse, error) {
	vid, err := parseUUIDExport(vendorID)
	if err != nil {
		return nil, orderBiz("INVALID_BODY", "invalid vendor id")
	}
	auid, err := parseUserUUID(actorUserID)
	if err != nil {
		return nil, orderBiz("INVALID_BODY", "invalid user")
	}
	if !isAdminRole(actorRole) && auid != vid {
		return nil, orderBiz("VENDOR_FORBIDDEN", "forbidden")
	}
	rows, total, err := s.items.FindByVendorID(ctx, vendorID, query)
	if err != nil {
		return nil, err
	}
	page := query.Page
	if page < 1 {
		page = 1
	}
	limit := query.Limit
	if limit < 1 {
		limit = 10
	}
	pages := int(total) / limit
	if int(total)%limit != 0 {
		pages++
	}
	items := make([]dto.VendorOrderItemRow, 0, len(rows))
	for _, it := range rows {
		row := dto.VendorOrderItemRow{
			Item:          s.toOrderItemDTO(it),
			OrderID:       it.OrderID,
			OrderStatus:   "",
			OrderCreatedAt: it.CreatedAt,
		}
		if it.Order != nil {
			row.OrderNumber = it.Order.OrderNumber
			row.OrderStatus = string(it.Order.Status)
			row.OrderCreatedAt = it.Order.CreatedAt
		}
		items = append(items, row)
	}
	return &dto.VendorOrderItemListResponse{
		Items: items,
		Pagination: dto.PaginationMeta{
			Total:      total,
			Page:       page,
			Limit:      limit,
			TotalPages: pages,
		},
	}, nil
}

func parseUUIDExport(s string) (uuid.UUID, error) {
	return uuid.Parse(strings.TrimSpace(s))
}

// UpdateOrderStatus updates header status (admin or vendor with line on order).
func (s *orderService) UpdateOrderStatus(ctx context.Context, id string, req dto.UpdateOrderStatusRequest, actorUserID string, actorRole string) error {
	auid, err := parseUserUUID(actorUserID)
	if err != nil {
		return orderBiz("INVALID_BODY", "invalid user")
	}
	o, err := s.orders.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return orderBiz("ORDER_NOT_FOUND", "order not found")
		}
		return err
	}
	if !isAdminRole(actorRole) && !s.orderHasVendorLine(ctx, o.ID, auid) {
		return orderBiz("ORDER_FORBIDDEN", "forbidden")
	}
	newStatus := domain.OrderStatus(strings.TrimSpace(req.Status))
	if err := s.validateOrderStatusTransition(o.Status, newStatus); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		oRepo := s.orders.WithTx(tx)
		hRepo := s.hist.WithTx(tx)
		from := string(o.Status)
		switch newStatus {
		case domain.OrderStatusShipped:
			tn := ""
			if req.TrackingNumber != nil {
				tn = *req.TrackingNumber
			}
			if err := oRepo.SetShipped(ctx, id, tn, ""); err != nil {
				return err
			}
		case domain.OrderStatusDelivered:
			if err := oRepo.SetDelivered(ctx, id); err != nil {
				return err
			}
		default:
			if err := oRepo.UpdateStatus(ctx, id, newStatus); err != nil {
				return err
			}
		}
		n := string(newStatus)
		h := &domain.OrderStatusHistory{
			OrderID:       o.ID,
			StatusFrom:    &from,
			StatusTo:      n,
			Notes:         req.Notes,
			ChangedByType: mapActorType(actorRole),
			ChangedBy:     &auid,
			Metadata:      datatypes.JSON([]byte("{}")),
		}
		return hRepo.Create(ctx, h)
	})
}

func mapActorType(role string) string {
	if isAdminRole(role) {
		return "admin"
	}
	if strings.EqualFold(strings.TrimSpace(role), "vendor") {
		return "vendor"
	}
	return "system"
}

func (s *orderService) orderHasVendorLine(ctx context.Context, orderID uuid.UUID, vendorUserID uuid.UUID) bool {
	items, err := s.items.FindByOrderID(ctx, orderID.String())
	if err != nil {
		return false
	}
	for _, it := range items {
		if it.VendorID == vendorUserID {
			return true
		}
	}
	return false
}

func (s *orderService) validateOrderTransition(from, to domain.OrderStatus) error {
	_ = from
	allowed := map[domain.OrderStatus]struct{}{
		domain.OrderStatusPending:    {},
		domain.OrderStatusConfirmed:  {},
		domain.OrderStatusProcessing: {},
		domain.OrderStatusShipped:    {},
		domain.OrderStatusDelivered:  {},
		domain.OrderStatusCompleted:  {},
		domain.OrderStatusCancelled:  {},
	}
	if _, ok := allowed[to]; !ok {
		return orderBiz("ORDER_INVALID_STATUS", "invalid target status")
	}
	return nil
}

func (s *orderService) validateOrderStatusTransition(from, to domain.OrderStatus) error {
	return s.validateOrderTransition(from, to)
}

// UpdateFulfillment updates a single order line (vendor owner of line or admin).
func (s *orderService) UpdateFulfillment(ctx context.Context, orderID string, itemID string, req dto.UpdateFulfillmentRequest, actorUserID string, actorRole string) error {
	auid, err := parseUserUUID(actorUserID)
	if err != nil {
		return orderBiz("INVALID_BODY", "invalid user")
	}
	it, err := s.items.FindByID(ctx, itemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return orderBiz("ORDER_NOT_FOUND", "order item not found")
		}
		return err
	}
	if strings.TrimSpace(it.OrderID.String()) != strings.TrimSpace(orderID) {
		return orderBiz("ORDER_NOT_FOUND", "order item not in order")
	}
	if !isAdminRole(actorRole) && it.VendorID != auid {
		return orderBiz("VENDOR_FORBIDDEN", "forbidden")
	}
	st := domain.OrderItemStatus(strings.TrimSpace(req.FulfillmentStatus))
	if err := s.items.UpdateFulfillment(ctx, itemID, st, req.TrackingNumber, req.ShippedAt); err != nil {
		return err
	}
	_ = req.ShippingCarrier // stub: could set tracking_url or internal notes later
	return s.syncOrderFulfillmentFromItems(ctx, orderID)
}

func (s *orderService) syncOrderFulfillmentFromItems(ctx context.Context, orderID string) error {
	items, err := s.items.FindByOrderID(ctx, orderID)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		return s.orders.UpdateFulfillmentStatus(ctx, orderID, domain.FulfillmentStatusUnfulfilled)
	}
	allDelivered := true
	anyShippedOrDelivered := false
	for _, it := range items {
		if it.Status != domain.OrderItemStatusDelivered {
			allDelivered = false
		}
		if it.Status == domain.OrderItemStatusShipped || it.Status == domain.OrderItemStatusDelivered {
			anyShippedOrDelivered = true
		}
	}
	var fs domain.FulfillmentStatus
	switch {
	case allDelivered:
		fs = domain.FulfillmentStatusFulfilled
	case anyShippedOrDelivered:
		fs = domain.FulfillmentStatusPartial
	default:
		fs = domain.FulfillmentStatusUnfulfilled
	}
	return s.orders.UpdateFulfillmentStatus(ctx, orderID, fs)
}

// ConfirmOrder marks payment paid and order confirmed (internal / payment callback later).
func (s *orderService) ConfirmOrder(ctx context.Context, orderID string) error {
	o, err := s.orders.FindByID(ctx, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return orderBiz("ORDER_NOT_FOUND", "order not found")
		}
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		oRepo := s.orders.WithTx(tx)
		hRepo := s.hist.WithTx(tx)
		from := string(o.Status)
		now := time.Now().UTC()
		if err := oRepo.UpdatePaymentStatus(ctx, orderID, domain.PaymentStatusPaid); err != nil {
			return err
		}
		if err := oRepo.UpdateStatus(ctx, orderID, domain.OrderStatusConfirmed); err != nil {
			return err
		}
		// Set confirmed_at on order header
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
			PaymentStatusFrom: strPtr(string(o.PaymentStatus)),
			PaymentStatusTo:   strPtr(string(domain.PaymentStatusPaid)),
			ChangedByType:     "system",
			Metadata:          datatypes.JSON([]byte("{}")),
		}
		return hRepo.Create(ctx, h)
	})
}

func (s *orderService) toOrderItemDTO(it domain.OrderItem) dto.OrderItemResponse {
	return dto.OrderItemResponse{
		ID:                it.ID,
		ProductID:         it.ProductID,
		ProductName:       it.ProductName,
		VariantID:         it.VariantID,
		VariantName:       it.VariantName,
		SKU:               it.SKU,
		Quantity:          it.Quantity,
		UnitPrice:         it.Price.InexactFloat64(),
		Subtotal:          it.Subtotal.InexactFloat64(),
		FulfillmentStatus: string(it.Status),
		VendorID:          &it.VendorID,
		ProductSlug:       it.ProductSlug,
		TrackingNumber:    it.TrackingNumber,
		ShippedAt:         it.ShippedAt,
		DeliveredAt:       it.DeliveredAt,
		ProductImage:      it.ProductImage,
	}
}

func (s *orderService) toOrderListItem(o domain.Order) dto.OrderListItem {
	preview := make([]dto.OrderItemPreview, 0, minInt(3, len(o.Items)))
	for i, it := range o.Items {
		if i >= 3 {
			break
		}
		preview = append(preview, dto.OrderItemPreview{
			ProductName: it.ProductName,
			Quantity:    it.Quantity,
			Thumbnail:   it.ProductImage,
		})
	}
	itemCount := 0
	for _, it := range o.Items {
		itemCount += it.Quantity
	}
	return dto.OrderListItem{
		ID:            o.ID,
		OrderNumber:   o.OrderNumber,
		Status:        string(o.Status),
		PaymentStatus: string(o.PaymentStatus),
		TotalAmount:   o.TotalAmount.InexactFloat64(),
		ItemCount:     itemCount,
		ItemsPreview:  preview,
		CreatedAt:     o.CreatedAt,
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (s *orderService) toOrderResponse(ctx context.Context, o *domain.Order, createReq *dto.CreateOrderRequest) (*dto.OrderResponse, error) {
	var ship map[string]interface{}
	_ = json.Unmarshal(o.ShippingAddress, &ship)
	var bill *dto.OrderBillingDetail
	if len(o.BillingAddress) > 0 {
		var raw map[string]interface{}
		if json.Unmarshal(o.BillingAddress, &raw) == nil {
			if n, ok := raw["recipient_name"].(string); ok {
				bill = &dto.OrderBillingDetail{RecipientName: n}
				if v, ok := raw["address_line1"].(string); ok {
					bill.AddressLine1 = v
				}
				if v, ok := raw["city"].(string); ok {
					bill.City = v
				}
			}
		}
	}
	items := make([]dto.OrderItemResponse, 0, len(o.Items))
	for _, it := range o.Items {
		items = append(items, s.toOrderItemDTO(it))
	}
	hist := make([]dto.StatusHistoryEntry, 0, len(o.StatusHistory))
	for _, h := range o.StatusHistory {
		n := h.Notes
		hist = append(hist, dto.StatusHistoryEntry{
			Status:    h.StatusTo,
			Notes:     n,
			CreatedAt: h.CreatedAt,
		})
	}
	ua := o.UpdatedAt
	resp := &dto.OrderResponse{
		ID:                 o.ID,
		OrderNumber:        o.OrderNumber,
		UserID:             o.UserID,
		Status:             string(o.Status),
		PaymentStatus:      string(o.PaymentStatus),
		FulfillmentStatus:  string(o.FulfillmentStatus),
		ShippingAddress:    ship,
		Billing:            bill,
		Items:              items,
		Subtotal:           o.Subtotal.InexactFloat64(),
		ShippingCost:       o.ShippingCost.InexactFloat64(),
		TaxAmount:          o.TaxAmount.InexactFloat64(),
		DiscountAmount:     o.DiscountAmount.InexactFloat64(),
		TotalAmount:        o.TotalAmount.InexactFloat64(),
		CouponCode:         o.CouponCode,
		Notes:              o.Notes,
		StatusHistory:      hist,
		CreatedAt:          o.CreatedAt,
		UpdatedAt:          &ua,
	}
	if createReq != nil {
		if createReq.ShippingAddress != nil {
			resp.ShippingName = &createReq.ShippingAddress.RecipientName
			resp.ShippingPhone = &createReq.ShippingAddress.Phone
		}
		pid, _ := uuid.NewV7()
		resp.Payment = &dto.OrderPaymentStub{
			ID:             pid.String(),
			PaymentMethod:  createReq.PaymentMethod,
			PaymentGateway: createReq.PaymentGateway,
			Amount:         o.TotalAmount.InexactFloat64(),
			Status:         "pending",
			PaymentInstructions: []string{
				"Pembayaran akan diintegrasikan pada fase Payment Service",
			},
		}
	}
	return resp, nil
}

