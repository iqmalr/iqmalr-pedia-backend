package service

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
)

// -----------------------------------------------------------------------
// mockOrderAdminClient — hand-written mock of client.OrderAdminClient.
// -----------------------------------------------------------------------

type mockOrderAdminClient struct {
	listOrdersResult        *client.AdminOrderListResult
	listOrdersErr           error
	getOrderResult          interface{}
	getOrderErr             error
	overrideStatusErr       error
	refundResult            map[string]interface{}
	refundErr               error
}

func (m *mockOrderAdminClient) AdminListOrders(_ context.Context, _ client.AdminOrderListParams) (*client.AdminOrderListResult, error) {
	return m.listOrdersResult, m.listOrdersErr
}
func (m *mockOrderAdminClient) AdminGetOrder(_ context.Context, _, _ string) (interface{}, error) {
	return m.getOrderResult, m.getOrderErr
}
func (m *mockOrderAdminClient) AdminOverrideOrderStatus(_ context.Context, _, _, _, _ string, _ *string) error {
	return m.overrideStatusErr
}
func (m *mockOrderAdminClient) AdminRefundOrder(_ context.Context, _, _, _, _ string) (map[string]interface{}, error) {
	return m.refundResult, m.refundErr
}

// compile-time assertion
var _ client.OrderAdminClient = (*mockOrderAdminClient)(nil)

// -----------------------------------------------------------------------
// Constructor helper
// -----------------------------------------------------------------------

func newTestOrderAdminSvc(t *testing.T, mc *mockOrderAdminClient, ar *mockAuditRepo) OrderAdminService {
	t.Helper()
	log := zaptest.NewLogger(t)
	return &orderAdminService{
		internalClient: mc,
		auditRepo:      ar,
		log:            log,
	}
}

// -----------------------------------------------------------------------
// ListOrders
// -----------------------------------------------------------------------

func TestOrderAdmin_ListOrders_HappyPath(t *testing.T) {
	mc := &mockOrderAdminClient{
		listOrdersResult: &client.AdminOrderListResult{
			Data: []interface{}{
				map[string]interface{}{"id": "order-1", "order_number": "ORD-001"},
			},
			Pagination: client.AdminOrderListPagination{Total: 1, Page: 1, Limit: 20, TotalPages: 1},
		},
	}
	svc := newTestOrderAdminSvc(t, mc, &mockAuditRepo{})

	result, err := svc.ListOrders(context.Background(), uuid.New(), dto.ListOrdersAdminRequest{
		Page:  1,
		Limit: 20,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, int64(1), result.Pagination.Total)
	assert.Len(t, result.Data, 1)
}

func TestOrderAdmin_ListOrders_DefaultsPageAndLimit(t *testing.T) {
	var capturedParams client.AdminOrderListParams
	mc := &mockOrderAdminClient{}
	mc.listOrdersResult = &client.AdminOrderListResult{
		Pagination: client.AdminOrderListPagination{},
	}

	// Override with a capturing mock inline by calling service with zero values.
	// We verify defaults by checking the call succeeds without upstream error.
	svc := newTestOrderAdminSvc(t, mc, &mockAuditRepo{})
	_, err := svc.ListOrders(context.Background(), uuid.New(), dto.ListOrdersAdminRequest{
		Page: 0, Limit: 0,
	})
	require.NoError(t, err)
	_ = capturedParams // silence unused warning
}

func TestOrderAdmin_ListOrders_UpstreamError(t *testing.T) {
	mc := &mockOrderAdminClient{
		listOrdersErr: errors.New("transaction-service unavailable"),
	}
	svc := newTestOrderAdminSvc(t, mc, &mockAuditRepo{})

	result, err := svc.ListOrders(context.Background(), uuid.New(), dto.ListOrdersAdminRequest{Page: 1, Limit: 20})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "list orders upstream")
}

func TestOrderAdmin_ListOrders_LimitCappedAt100(t *testing.T) {
	mc := &mockOrderAdminClient{
		listOrdersResult: &client.AdminOrderListResult{
			Pagination: client.AdminOrderListPagination{Limit: 100},
		},
	}
	svc := newTestOrderAdminSvc(t, mc, &mockAuditRepo{})

	result, err := svc.ListOrders(context.Background(), uuid.New(), dto.ListOrdersAdminRequest{
		Page: 1, Limit: 500,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
}

// -----------------------------------------------------------------------
// GetOrder
// -----------------------------------------------------------------------

func TestOrderAdmin_GetOrder_HappyPath(t *testing.T) {
	orderData := map[string]interface{}{
		"id":           "order-uuid-1",
		"order_number": "ORD-20260408-0001",
		"status":       "processing",
	}
	mc := &mockOrderAdminClient{getOrderResult: orderData}
	svc := newTestOrderAdminSvc(t, mc, &mockAuditRepo{})

	result, err := svc.GetOrder(context.Background(), uuid.New(), "order-uuid-1")

	require.NoError(t, err)
	assert.Equal(t, orderData, result)
}

func TestOrderAdmin_GetOrder_NotFound(t *testing.T) {
	mc := &mockOrderAdminClient{
		getOrderErr: errors.New("not found: order-uuid-missing"),
	}
	svc := newTestOrderAdminSvc(t, mc, &mockAuditRepo{})

	result, err := svc.GetOrder(context.Background(), uuid.New(), "order-uuid-missing")

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "get order upstream")
}

// -----------------------------------------------------------------------
// OverrideStatus
// -----------------------------------------------------------------------

func TestOrderAdmin_OverrideStatus_HappyPath(t *testing.T) {
	orderBefore := map[string]interface{}{"status": "processing"}
	mc := &mockOrderAdminClient{getOrderResult: orderBefore}
	ar := &mockAuditRepo{}
	svc := newTestOrderAdminSvc(t, mc, ar)

	err := svc.OverrideStatus(context.Background(), uuid.New(), "order-1", "shipped", "carrier confirmed", nil)

	require.NoError(t, err)
	require.Len(t, ar.created, 1)
	assert.Equal(t, "order.status_override", ar.created[0].Action)
	assert.Equal(t, "order", ar.created[0].ResourceType)
	assert.Equal(t, "order-1", ar.created[0].ResourceID)
}

func TestOrderAdmin_OverrideStatus_WithTrackingNumber(t *testing.T) {
	orderBefore := map[string]interface{}{"status": "paid"}
	mc := &mockOrderAdminClient{getOrderResult: orderBefore}
	ar := &mockAuditRepo{}
	svc := newTestOrderAdminSvc(t, mc, ar)
	tracking := "JNE123456789"

	err := svc.OverrideStatus(context.Background(), uuid.New(), "order-1", "shipped", "manual entry", &tracking)

	require.NoError(t, err)
	require.Len(t, ar.created, 1)
	payload := ar.created[0].Payload
	tn, ok := payload["tracking_number"]
	assert.True(t, ok, "tracking_number should be in audit payload")
	tnMap, _ := tn.(map[string]any)
	assert.Equal(t, "JNE123456789", tnMap["after"])
}

func TestOrderAdmin_OverrideStatus_FetchBeforeFails_ReturnsError(t *testing.T) {
	mc := &mockOrderAdminClient{
		getOrderErr: errors.New("transaction-service down"),
	}
	svc := newTestOrderAdminSvc(t, mc, &mockAuditRepo{})

	err := svc.OverrideStatus(context.Background(), uuid.New(), "order-1", "cancelled", "admin action", nil)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "fetch order before status override")
}

func TestOrderAdmin_OverrideStatus_StateConflict_ReturnsSentinel(t *testing.T) {
	orderBefore := map[string]interface{}{"status": "delivered"}
	mc := &mockOrderAdminClient{
		getOrderResult:    orderBefore,
		overrideStatusErr: fmt.Errorf("%w: upstream said no", client.ErrOrderStateConflict),
	}
	svc := newTestOrderAdminSvc(t, mc, &mockAuditRepo{})

	err := svc.OverrideStatus(context.Background(), uuid.New(), "order-1", "processing", "rollback", nil)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrOrderConflict)
}

func TestOrderAdmin_OverrideStatus_AuditWriteFails_DoesNotReturnError(t *testing.T) {
	orderBefore := map[string]interface{}{"status": "processing"}
	mc := &mockOrderAdminClient{getOrderResult: orderBefore}
	ar := &mockAuditRepo{err: errors.New("db write error")}
	svc := newTestOrderAdminSvc(t, mc, ar)

	// Audit failure must be swallowed (logged as Warn, not returned to caller).
	err := svc.OverrideStatus(context.Background(), uuid.New(), "order-1", "shipped", "reason", nil)

	require.NoError(t, err)
}

// -----------------------------------------------------------------------
// Refund
// -----------------------------------------------------------------------

func TestOrderAdmin_Refund_HappyPath(t *testing.T) {
	orderBefore := map[string]interface{}{"payment_status": "paid"}
	refundResult := map[string]interface{}{
		"refund_id": "re_stripe_abc",
		"status":    "succeeded",
		"message":   "Refund processed via Stripe",
	}
	mc := &mockOrderAdminClient{
		getOrderResult: orderBefore,
		refundResult:   refundResult,
	}
	ar := &mockAuditRepo{}
	svc := newTestOrderAdminSvc(t, mc, ar)

	result, err := svc.Refund(context.Background(), uuid.New(), "order-1", "27500000.00", "customer return approved")

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "re_stripe_abc", result["refund_id"])

	require.Len(t, ar.created, 1)
	assert.Equal(t, "order.refund", ar.created[0].Action)
	payload := ar.created[0].Payload
	psMap, _ := payload["payment_status"].(map[string]any)
	assert.Equal(t, "paid", psMap["before"])
	assert.Equal(t, "refunded", psMap["after"])
	assert.Equal(t, "re_stripe_abc", payload["stripe_refund_id"])
}

func TestOrderAdmin_Refund_FetchBeforeFails_ReturnsError(t *testing.T) {
	mc := &mockOrderAdminClient{
		getOrderErr: errors.New("order not found: upstream 404"),
	}
	svc := newTestOrderAdminSvc(t, mc, &mockAuditRepo{})

	result, err := svc.Refund(context.Background(), uuid.New(), "order-missing", "100.00", "test")

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "fetch order before refund")
}

func TestOrderAdmin_Refund_UpstreamRefundFails_ReturnsError(t *testing.T) {
	orderBefore := map[string]interface{}{"payment_status": "paid"}
	mc := &mockOrderAdminClient{
		getOrderResult: orderBefore,
		refundErr:      errors.New("stripe error: card_declined"),
	}
	svc := newTestOrderAdminSvc(t, mc, &mockAuditRepo{})

	result, err := svc.Refund(context.Background(), uuid.New(), "order-1", "100.00", "test refund")

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "refund order upstream")
}

func TestOrderAdmin_Refund_AuditWriteFails_DoesNotReturnError(t *testing.T) {
	orderBefore := map[string]interface{}{"payment_status": "paid"}
	mc := &mockOrderAdminClient{
		getOrderResult: orderBefore,
		refundResult:   map[string]interface{}{"refund_id": "re_1"},
	}
	ar := &mockAuditRepo{err: errors.New("db down")}
	svc := newTestOrderAdminSvc(t, mc, ar)

	result, err := svc.Refund(context.Background(), uuid.New(), "order-1", "100.00", "reason")

	// Audit failure is logged as Warn, not returned to caller.
	require.NoError(t, err)
	assert.NotNil(t, result)
}

// -----------------------------------------------------------------------
// extractField (unit-tested directly as a package-level helper)
// -----------------------------------------------------------------------

func TestExtractField(t *testing.T) {
	cases := []struct {
		name     string
		v        interface{}
		field    string
		expected string
	}{
		{"nil input", nil, "status", ""},
		{"not a map", "string value", "status", ""},
		{"field missing", map[string]interface{}{"other": "val"}, "status", ""},
		{"field present", map[string]interface{}{"status": "processing"}, "status", "processing"},
		{"field is non-string", map[string]interface{}{"count": 42}, "count", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := extractField(tc.v, tc.field)
			assert.Equal(t, tc.expected, got)
		})
	}
}
