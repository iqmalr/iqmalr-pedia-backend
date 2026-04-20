package repository

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia-backend/services/transaction-service/internal/dto"
	"gorm.io/gorm"
)

// OrderStatsResult holds aggregate counts and revenue for a date range.
type OrderStatsResult struct {
	TotalOrders   int64
	TotalRevenue  string
	PaidOrders    int64
}

// RevenueSeriesPoint holds a single day bucket for the revenue time series.
type RevenueSeriesPoint struct {
	Date    string
	Revenue string
	Orders  int64
}

// VendorSalesAggregate holds aggregated sales figures for a single vendor.
type VendorSalesAggregate struct {
	TotalSales string `json:"total_sales"`
	OrderCount int64  `json:"order_count"`
}

// AdminListOrdersFilter holds the full admin filter set for order listing.
type AdminListOrdersFilter struct {
	Status        string
	PaymentStatus string
	VendorID      string
	UserID        string
	StartDate     string // YYYY-MM-DD
	EndDate       string // YYYY-MM-DD
	Search        string // order_number partial match
	MinAmount     string // decimal string
	MaxAmount     string // decimal string
	Page          int
	Limit         int
}

// OrderRepository persists order headers.
type OrderRepository interface {
	WithTx(tx *gorm.DB) OrderRepository
	Create(ctx context.Context, order *domain.Order) error
	FindByID(ctx context.Context, id string) (*domain.Order, error)
	FindByOrderNumber(ctx context.Context, orderNumber string) (*domain.Order, error)
	List(ctx context.Context, userID string, query dto.ListOrdersQuery) ([]domain.Order, int64, error)
	UpdateStatus(ctx context.Context, id string, status domain.OrderStatus) error
	UpdatePaymentStatus(ctx context.Context, id string, status domain.PaymentStatus) error
	UpdateFulfillmentStatus(ctx context.Context, id string, status domain.FulfillmentStatus) error
	Cancel(ctx context.Context, id string, reason string, cancelledBy string) error
	SetShipped(ctx context.Context, id string, trackingNumber, provider string) error
	SetDelivered(ctx context.Context, id string) error
	NextOrderSequence(ctx context.Context, day time.Time) (int, error)
	// Internal stats methods used by admin-service aggregation endpoints.
	GetStats(ctx context.Context, from, to time.Time) (OrderStatsResult, error)
	GetRevenueSeries(ctx context.Context, from, to time.Time) ([]RevenueSeriesPoint, error)
	GetCountByUserIDs(ctx context.Context, userIDs []uuid.UUID) (map[string]int64, error)
	// GetSalesByVendorIDs returns per-vendor sales aggregates for the given vendor IDs.
	// from and to are optional date-range filters (both nil = no date filter).
	GetSalesByVendorIDs(ctx context.Context, vendorIDs []uuid.UUID, from, to *time.Time) (map[string]VendorSalesAggregate, error)
	// Admin-specific methods — no user scoping.
	AdminList(ctx context.Context, f AdminListOrdersFilter) ([]domain.Order, int64, error)
	AdminUpdateStatus(ctx context.Context, id string, status domain.OrderStatus, trackingNumber *string) error
	AdminUpdatePaymentStatus(ctx context.Context, id string, status domain.PaymentStatus) error
}

type orderGormRepo struct {
	db *gorm.DB
}

// NewOrderRepository constructs an OrderRepository backed by GORM.
func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderGormRepo{db: db}
}

// WithTx returns a repository using the given transaction.
func (r *orderGormRepo) WithTx(tx *gorm.DB) OrderRepository {
	if tx == nil {
		return r
	}
	return &orderGormRepo{db: tx}
}

func (r *orderGormRepo) Create(ctx context.Context, order *domain.Order) error {
	return r.db.WithContext(ctx).Create(order).Error
}

func parseUUID(id string) (uuid.UUID, error) {
	return uuid.Parse(strings.TrimSpace(id))
}

// FindByID loads an order with items and status history (non-deleted).
func (r *orderGormRepo) FindByID(ctx context.Context, id string) (*domain.Order, error) {
	uid, err := parseUUID(id)
	if err != nil {
		return nil, err
	}
	var o domain.Order
	err = r.db.WithContext(ctx).
		Preload("Items").
		Preload("StatusHistory", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at ASC")
		}).
		Where("id = ?", uid).
		First(&o).Error
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// FindByOrderNumber finds an order by human-readable order number.
func (r *orderGormRepo) FindByOrderNumber(ctx context.Context, orderNumber string) (*domain.Order, error) {
	var o domain.Order
	err := r.db.WithContext(ctx).
		Preload("Items").
		Preload("StatusHistory", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at ASC")
		}).
		Where("order_number = ?", strings.TrimSpace(orderNumber)).
		First(&o).Error
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func scopeOrderUser(userID uuid.UUID) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("orders.user_id = ?", userID)
	}
}

func scopeOrderStatus(status string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if strings.TrimSpace(status) == "" {
			return db
		}
		return db.Where("orders.status = ?", strings.TrimSpace(status))
	}
}

func scopePaymentStatus(ps string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if strings.TrimSpace(ps) == "" {
			return db
		}
		return db.Where("orders.payment_status = ?", strings.TrimSpace(ps))
	}
}

func scopeOrderDateRange(start, end string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if start != "" {
			if t, err := time.Parse("2006-01-02", start); err == nil {
				db = db.Where("orders.created_at >= ?", t.UTC())
			}
		}
		if end != "" {
			if t, err := time.Parse("2006-01-02", end); err == nil {
				db = db.Where("orders.created_at < ?", t.UTC().Add(24*time.Hour))
			}
		}
		return db
	}
}

// List returns paginated orders for a user with dynamic filters.
func (r *orderGormRepo) List(ctx context.Context, userID string, q dto.ListOrdersQuery) ([]domain.Order, int64, error) {
	uid, err := parseUUID(userID)
	if err != nil {
		return nil, 0, err
	}
	page := q.Page
	if page < 1 {
		page = 1
	}
	limit := q.Limit
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	sortCol := "orders.created_at"
	switch strings.TrimSpace(q.Sort) {
	case "total_amount":
		sortCol = "orders.total_amount"
	case "created_at", "":
		sortCol = "orders.created_at"
	}
	orderDir := "DESC"
	if strings.EqualFold(strings.TrimSpace(q.Order), "asc") {
		orderDir = "ASC"
	}

	scopes := []func(*gorm.DB) *gorm.DB{
		scopeOrderUser(uid),
		scopeOrderStatus(q.Status),
		scopePaymentStatus(q.PaymentStatus),
		scopeOrderDateRange(q.StartDate, q.EndDate),
	}

	var total int64
	if err := r.db.WithContext(ctx).Model(&domain.Order{}).Scopes(scopes...).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []domain.Order
	err = r.db.WithContext(ctx).Model(&domain.Order{}).
		Scopes(scopes...).
		Preload("Items").
		Order(fmt.Sprintf("%s %s", sortCol, orderDir)).
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// UpdateStatus sets order.status.
func (r *orderGormRepo) UpdateStatus(ctx context.Context, id string, status domain.OrderStatus) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&domain.Order{}).
		Where("id = ?", uid).
		Update("status", string(status)).Error
}

// UpdatePaymentStatus sets order.payment_status.
func (r *orderGormRepo) UpdatePaymentStatus(ctx context.Context, id string, status domain.PaymentStatus) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&domain.Order{}).
		Where("id = ?", uid).
		Update("payment_status", string(status)).Error
}

// UpdateFulfillmentStatus sets order.fulfillment_status.
func (r *orderGormRepo) UpdateFulfillmentStatus(ctx context.Context, id string, status domain.FulfillmentStatus) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&domain.Order{}).
		Where("id = ?", uid).
		Update("fulfillment_status", string(status)).Error
}

// Cancel marks the order cancelled with reason and actor.
func (r *orderGormRepo) Cancel(ctx context.Context, id string, reason string, cancelledBy string) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	var by *uuid.UUID
	if strings.TrimSpace(cancelledBy) != "" {
		b, err := parseUUID(cancelledBy)
		if err == nil {
			by = &b
		}
	}
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&domain.Order{}).
		Where("id = ?", uid).
		Updates(map[string]interface{}{
			"status":               string(domain.OrderStatusCancelled),
			"cancelled_at":         now,
			"cancellation_reason":  reason,
			"cancelled_by":         by,
			"updated_at":           now,
		}).Error
}

// SetShipped sets shipped state and tracking on the order header.
func (r *orderGormRepo) SetShipped(ctx context.Context, id string, trackingNumber, provider string) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	updates := map[string]interface{}{
		"status":          string(domain.OrderStatusShipped),
		"tracking_number": trackingNumber,
		"shipped_at":      now,
		"updated_at":      now,
	}
	if strings.TrimSpace(provider) != "" {
		updates["shipping_provider"] = strings.TrimSpace(provider)
	}
	return r.db.WithContext(ctx).Model(&domain.Order{}).
		Where("id = ?", uid).
		Updates(updates).Error
}

// SetDelivered sets delivered_at and order status delivered.
func (r *orderGormRepo) SetDelivered(ctx context.Context, id string) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&domain.Order{}).
		Where("id = ?", uid).
		Updates(map[string]interface{}{
			"status":        string(domain.OrderStatusDelivered),
			"delivered_at":  now,
			"updated_at":    now,
		}).Error
}

// NextOrderSequence returns the next 1..9999 sequence for the given UTC calendar day (within current DB).
func (r *orderGormRepo) NextOrderSequence(ctx context.Context, day time.Time) (int, error) {
	prefix := "ORD-" + day.UTC().Format("20060102") + "-"
	var lastRows []domain.Order
	err := r.db.WithContext(ctx).Model(&domain.Order{}).
		Unscoped().
		Where("order_number LIKE ?", prefix+"%").
		Order("order_number DESC").
		Limit(1).
		Find(&lastRows).Error
	if err != nil {
		return 0, err
	}
	if len(lastRows) == 0 {
		return 1, nil
	}
	last := lastRows[0].OrderNumber
	if last == "" {
		return 1, nil
	}
	parts := strings.Split(last, "-")
	if len(parts) != 3 {
		return 1, nil
	}
	seq, err := strconv.Atoi(parts[2])
	if err != nil || seq < 0 {
		return 1, nil
	}
	if seq >= 9999 {
		return 9999, fmt.Errorf("order sequence exhausted for day")
	}
	return seq + 1, nil
}

// activeOrderStatuses are the statuses counted for revenue stats.
// Excludes pending (not yet confirmed payment), cancelled, refunded, failed.
var activeOrderStatuses = []string{
	string(domain.OrderStatusConfirmed),
	string(domain.OrderStatusProcessing),
	string(domain.OrderStatusShipped),
	string(domain.OrderStatusDelivered),
	string(domain.OrderStatusCompleted),
}

// GetStats returns aggregate order and revenue counts over the given time range.
// Only orders whose status is in the active set are counted toward total_orders and total_revenue.
func (r *orderGormRepo) GetStats(ctx context.Context, from, to time.Time) (OrderStatsResult, error) {
	type row struct {
		TotalOrders  int64
		TotalRevenue string
		PaidOrders   int64
	}
	var res row
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) FILTER (WHERE status IN ?)                     AS total_orders,
			COALESCE(SUM(total_amount) FILTER (WHERE status IN ?), 0)::TEXT AS total_revenue,
			COUNT(*) FILTER (WHERE payment_status = 'paid')         AS paid_orders
		FROM orders
		WHERE created_at >= ?
		  AND created_at < ?
		  AND deleted_at IS NULL
	`, activeOrderStatuses, activeOrderStatuses, from, to).Scan(&res).Error
	if err != nil {
		return OrderStatsResult{}, err
	}
	return OrderStatsResult{
		TotalOrders:  res.TotalOrders,
		TotalRevenue: res.TotalRevenue,
		PaidOrders:   res.PaidOrders,
	}, nil
}

// GetRevenueSeries returns daily revenue and order counts grouped by date_trunc('day').
func (r *orderGormRepo) GetRevenueSeries(ctx context.Context, from, to time.Time) ([]RevenueSeriesPoint, error) {
	type row struct {
		Date    time.Time
		Revenue string
		Orders  int64
	}
	var rows []row
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			date_trunc('day', created_at)           AS date,
			COALESCE(SUM(total_amount), 0)::TEXT     AS revenue,
			COUNT(*)                                 AS orders
		FROM orders
		WHERE created_at >= ?
		  AND created_at < ?
		  AND status IN ?
		  AND deleted_at IS NULL
		GROUP BY date_trunc('day', created_at)
		ORDER BY date_trunc('day', created_at)
	`, from, to, activeOrderStatuses).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	points := make([]RevenueSeriesPoint, len(rows))
	for i, r := range rows {
		points[i] = RevenueSeriesPoint{
			Date:    r.Date.UTC().Format("2006-01-02"),
			Revenue: r.Revenue,
			Orders:  r.Orders,
		}
	}
	return points, nil
}

// GetCountByUserIDs returns the number of orders per user for the given user IDs.
func (r *orderGormRepo) GetCountByUserIDs(ctx context.Context, userIDs []uuid.UUID) (map[string]int64, error) {
	if len(userIDs) == 0 {
		return map[string]int64{}, nil
	}
	type row struct {
		UserID string
		Count  int64
	}
	var rows []row
	err := r.db.WithContext(ctx).Raw(`
		SELECT user_id::TEXT AS user_id, COUNT(*) AS count
		FROM orders
		WHERE user_id = ANY(?)
		  AND deleted_at IS NULL
		GROUP BY user_id
	`, userIDs).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	result := make(map[string]int64, len(rows))
	for _, row := range rows {
		result[row.UserID] = row.Count
	}
	// Ensure every requested user ID appears in the result (with 0 if no orders).
	for _, uid := range userIDs {
		if _, ok := result[uid.String()]; !ok {
			result[uid.String()] = 0
		}
	}
	return result, nil
}

// revenueOrderStatuses are the order statuses that constitute actual revenue (non-pending/cancelled/refunded/failed).
// Mirrors activeOrderStatuses but named explicitly for the sales-by-vendor aggregation.
var revenueOrderStatuses = []string{
	string(domain.OrderStatusConfirmed),
	string(domain.OrderStatusProcessing),
	string(domain.OrderStatusShipped),
	string(domain.OrderStatusDelivered),
	string(domain.OrderStatusCompleted),
}

// GetSalesByVendorIDs returns per-vendor sales aggregates (total_sales, order_count) for the given
// vendor IDs. Sales are computed from order_items (which carries vendor_id) joined to orders for the
// status filter. from and to are optional; if both nil, no date range is applied.
func (r *orderGormRepo) GetSalesByVendorIDs(ctx context.Context, vendorIDs []uuid.UUID, from, to *time.Time) (map[string]VendorSalesAggregate, error) {
	if len(vendorIDs) == 0 {
		return map[string]VendorSalesAggregate{}, nil
	}

	type row struct {
		VendorID   string
		TotalSales string
		OrderCount int64
	}

	// Build the base query. Date filter is applied to orders.created_at when provided.
	query := r.db.WithContext(ctx).Raw(`
		SELECT
			oi.vendor_id::TEXT                    AS vendor_id,
			COALESCE(SUM(oi.subtotal), 0)::TEXT   AS total_sales,
			COUNT(DISTINCT oi.order_id)            AS order_count
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		WHERE oi.vendor_id = ANY(?)
		  AND o.status IN ?
		  AND o.deleted_at IS NULL
		  AND (? IS NULL OR o.created_at >= ?)
		  AND (? IS NULL OR o.created_at < ?)
		GROUP BY oi.vendor_id
	`, vendorIDs, revenueOrderStatuses, from, from, to, to)

	var rows []row
	if err := query.Scan(&rows).Error; err != nil {
		return nil, err
	}

	result := make(map[string]VendorSalesAggregate, len(vendorIDs))
	for _, r := range rows {
		result[r.VendorID] = VendorSalesAggregate{
			TotalSales: r.TotalSales,
			OrderCount: r.OrderCount,
		}
	}
	// Ensure every requested vendor ID appears in the result (zero values if no sales).
	for _, vid := range vendorIDs {
		if _, ok := result[vid.String()]; !ok {
			result[vid.String()] = VendorSalesAggregate{TotalSales: "0", OrderCount: 0}
		}
	}
	return result, nil
}

// -----------------------------------------------------------------------
// Admin-specific order methods (no user scoping)
// -----------------------------------------------------------------------

// AdminList returns paginated orders using the full admin filter set.
// All filter fields are optional; missing fields are ignored.
func (r *orderGormRepo) AdminList(ctx context.Context, f AdminListOrdersFilter) ([]domain.Order, int64, error) {
	page := f.Page
	if page < 1 {
		page = 1
	}
	limit := f.Limit
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	q := r.db.WithContext(ctx).Model(&domain.Order{})

	if strings.TrimSpace(f.Status) != "" {
		q = q.Where("orders.status = ?", strings.TrimSpace(f.Status))
	}
	if strings.TrimSpace(f.PaymentStatus) != "" {
		q = q.Where("orders.payment_status = ?", strings.TrimSpace(f.PaymentStatus))
	}
	if strings.TrimSpace(f.UserID) != "" {
		if uid, err := uuid.Parse(strings.TrimSpace(f.UserID)); err == nil {
			q = q.Where("orders.user_id = ?", uid)
		}
	}
	if strings.TrimSpace(f.VendorID) != "" {
		// Filter by vendor_id via EXISTS on order_items
		if vid, err := uuid.Parse(strings.TrimSpace(f.VendorID)); err == nil {
			q = q.Where("EXISTS (SELECT 1 FROM order_items oi WHERE oi.order_id = orders.id AND oi.vendor_id = ?)", vid)
		}
	}
	if strings.TrimSpace(f.Search) != "" {
		q = q.Where("orders.order_number ILIKE ?", "%"+strings.TrimSpace(f.Search)+"%")
	}
	if strings.TrimSpace(f.StartDate) != "" {
		if t, err := time.Parse("2006-01-02", f.StartDate); err == nil {
			q = q.Where("orders.created_at >= ?", t.UTC())
		}
	}
	if strings.TrimSpace(f.EndDate) != "" {
		if t, err := time.Parse("2006-01-02", f.EndDate); err == nil {
			q = q.Where("orders.created_at < ?", t.UTC().Add(24*time.Hour))
		}
	}
	if strings.TrimSpace(f.MinAmount) != "" {
		q = q.Where("orders.total_amount >= ?", f.MinAmount)
	}
	if strings.TrimSpace(f.MaxAmount) != "" {
		q = q.Where("orders.total_amount <= ?", f.MaxAmount)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []domain.Order
	err := q.Order("orders.created_at DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// AdminUpdateStatus sets order.status without any state-machine guard.
// If trackingNumber is non-nil, it is written to orders.tracking_number.
func (r *orderGormRepo) AdminUpdateStatus(ctx context.Context, id string, status domain.OrderStatus, trackingNumber *string) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	updates := map[string]interface{}{
		"status":     string(status),
		"updated_at": time.Now().UTC(),
	}
	if trackingNumber != nil {
		updates["tracking_number"] = *trackingNumber
	}
	return r.db.WithContext(ctx).Model(&domain.Order{}).
		Where("id = ?", uid).
		Updates(updates).Error
}

// AdminUpdatePaymentStatus sets order.payment_status without guards.
func (r *orderGormRepo) AdminUpdatePaymentStatus(ctx context.Context, id string, status domain.PaymentStatus) error {
	uid, err := parseUUID(id)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&domain.Order{}).
		Where("id = ?", uid).
		Updates(map[string]interface{}{
			"payment_status": string(status),
			"updated_at":     time.Now().UTC(),
		}).Error
}
