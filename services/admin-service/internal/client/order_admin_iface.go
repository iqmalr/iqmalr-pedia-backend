package client

import "context"

// OrderAdminClient is the subset of InternalClient methods consumed by
// OrderAdminService. Declaring it as an interface allows the service to be
// unit-tested with a mock without spinning up real upstream services.
type OrderAdminClient interface {
	// AdminListOrders fetches a paginated list of all orders from transaction-service
	// without any user scoping.
	// Endpoint: GET /internal/orders/admin-list
	//
	// TODO(task-06): transaction-service does not yet expose this endpoint.
	// The client call is wired; the upstream endpoint must be implemented
	// in transaction-service before this returns real data.
	AdminListOrders(ctx context.Context, p AdminOrderListParams) (*AdminOrderListResult, error)

	// AdminGetOrder fetches the full order detail (items + status history) for admin review.
	// Endpoint: GET /internal/orders/:id/admin-detail
	//
	// TODO(task-06): transaction-service does not yet expose this endpoint.
	AdminGetOrder(ctx context.Context, adminID, id string) (interface{}, error)

	// AdminOverrideOrderStatus bypasses normal state-machine guards and sets the
	// order to any target status. The admin_id and reason are forwarded so
	// transaction-service can insert an order_status_history row with
	// changed_by_type=admin.
	// Endpoint: PUT /internal/orders/:id/admin-status-override
	// Returns ErrOrderStateConflict on HTTP 409.
	//
	// TODO(task-06): transaction-service does not yet expose this endpoint.
	AdminOverrideOrderStatus(ctx context.Context, adminID, id, status, reason string, trackingNumber *string) error

	// AdminRefundOrder triggers a Stripe refund via transaction-service and sets
	// payment_status=refunded on the order.
	// Endpoint: POST /internal/orders/:id/refund
	//
	// TODO(task-06): transaction-service does not yet expose this endpoint.
	AdminRefundOrder(ctx context.Context, adminID, id, amount, reason string) (map[string]interface{}, error)
}

// compile-time assertion: *InternalClient must satisfy OrderAdminClient.
var _ OrderAdminClient = (*InternalClient)(nil)
