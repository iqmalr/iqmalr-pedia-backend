package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/repository"
)

// ErrOrderConflict is the service-layer sentinel for upstream 409 order state conflicts.
var ErrOrderConflict = errors.New("order state conflict")

// OrderAdminService handles admin-initiated order management operations.
type OrderAdminService interface {
	// ListOrders returns a paginated list of all orders for admin review (orders.view).
	ListOrders(ctx context.Context, adminID uuid.UUID, req dto.ListOrdersAdminRequest) (*client.AdminOrderListResult, error)
	// GetOrder fetches a full order record including items and history (orders.view).
	GetOrder(ctx context.Context, adminID uuid.UUID, id string) (interface{}, error)
	// OverrideStatus bypasses state-machine guards and overrides order status (orders.update).
	OverrideStatus(ctx context.Context, adminID uuid.UUID, id, status, reason string, trackingNumber *string) error
	// Refund issues a Stripe refund and updates order payment_status (orders.refund).
	Refund(ctx context.Context, adminID uuid.UUID, id, amount, reason string) (map[string]interface{}, error)
}

type orderAdminService struct {
	internalClient client.OrderAdminClient
	auditRepo      repository.AdminAuditLogRepository
	log            *zap.Logger
}

// NewOrderAdminService constructs an OrderAdminService.
func NewOrderAdminService(
	ic client.OrderAdminClient,
	auditRepo repository.AdminAuditLogRepository,
	log *zap.Logger,
) OrderAdminService {
	return &orderAdminService{
		internalClient: ic,
		auditRepo:      auditRepo,
		log:            log,
	}
}

// ListOrders forwards the admin list request to transaction-service.
func (s *orderAdminService) ListOrders(ctx context.Context, adminID uuid.UUID, req dto.ListOrdersAdminRequest) (*client.AdminOrderListResult, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	limit := req.Limit
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	result, err := s.internalClient.AdminListOrders(ctx, client.AdminOrderListParams{
		Page:          page,
		Limit:         limit,
		Status:        req.Status,
		PaymentStatus: req.PaymentStatus,
		VendorID:      req.VendorID,
		UserID:        req.UserID,
		StartDate:     req.StartDate,
		EndDate:       req.EndDate,
		Search:        req.Search,
		MinAmount:     req.MinAmount,
		MaxAmount:     req.MaxAmount,
	})
	if err != nil {
		return nil, fmt.Errorf("list orders upstream: %w", err)
	}
	return result, nil
}

// GetOrder fetches a single order with full detail from transaction-service.
func (s *orderAdminService) GetOrder(ctx context.Context, adminID uuid.UUID, id string) (interface{}, error) {
	order, err := s.internalClient.AdminGetOrder(ctx, adminID.String(), id)
	if err != nil {
		return nil, fmt.Errorf("get order upstream: %w", err)
	}
	return order, nil
}

// OverrideStatus overrides an order's status with an audit log entry.
func (s *orderAdminService) OverrideStatus(ctx context.Context, adminID uuid.UUID, id, status, reason string, trackingNumber *string) error {
	// Fetch before-state for audit diff.
	before, err := s.internalClient.AdminGetOrder(ctx, adminID.String(), id)
	if err != nil {
		return fmt.Errorf("fetch order before status override: %w", err)
	}

	if err := s.internalClient.AdminOverrideOrderStatus(ctx, adminID.String(), id, status, reason, trackingNumber); err != nil {
		if errors.Is(err, client.ErrOrderStateConflict) {
			return ErrOrderConflict
		}
		return fmt.Errorf("override order status upstream: %w", err)
	}

	payload := map[string]any{
		"status": map[string]any{
			"before": extractField(before, "status"),
			"after":  status,
		},
		"reason": reason,
	}
	if trackingNumber != nil {
		payload["tracking_number"] = map[string]any{
			"after": *trackingNumber,
		}
	}

	if auditErr := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       "order.status_override",
		ResourceType: "order",
		ResourceID:   id,
		Payload:      payload,
	}); auditErr != nil {
		s.log.Warn("failed to write order status override audit log",
			zap.String("order_id", id), zap.Error(auditErr))
	}

	return nil
}

// Refund issues a Stripe refund via transaction-service and logs the action.
func (s *orderAdminService) Refund(ctx context.Context, adminID uuid.UUID, id, amount, reason string) (map[string]interface{}, error) {
	// Fetch before-state for audit diff.
	before, err := s.internalClient.AdminGetOrder(ctx, adminID.String(), id)
	if err != nil {
		return nil, fmt.Errorf("fetch order before refund: %w", err)
	}

	result, err := s.internalClient.AdminRefundOrder(ctx, adminID.String(), id, amount, reason)
	if err != nil {
		return nil, fmt.Errorf("refund order upstream: %w", err)
	}

	payload := map[string]any{
		"payment_status": map[string]any{
			"before": extractField(before, "payment_status"),
			"after":  "refunded",
		},
		"amount": amount,
		"reason": reason,
	}
	if result != nil {
		payload["stripe_refund_id"] = result["refund_id"]
	}

	if auditErr := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       "order.refund",
		ResourceType: "order",
		ResourceID:   id,
		Payload:      payload,
	}); auditErr != nil {
		s.log.Warn("failed to write order refund audit log",
			zap.String("order_id", id), zap.Error(auditErr))
	}

	return result, nil
}

// extractField safely extracts a string field from an interface{} that is a
// map[string]interface{} (typical JSON-decoded value). Returns "" on any type mismatch.
func extractField(v interface{}, field string) string {
	if v == nil {
		return ""
	}
	m, ok := v.(map[string]interface{})
	if !ok {
		return ""
	}
	val, ok := m[field]
	if !ok {
		return ""
	}
	s, _ := val.(string)
	return s
}
