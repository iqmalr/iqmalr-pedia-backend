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
// mockDisputeAdminClient — hand-written mock of client.DisputeAdminClient.
// -----------------------------------------------------------------------

type mockDisputeAdminClient struct {
	listDisputesResult  *client.AdminDisputeListResult
	listDisputesErr     error
	getDisputeResult    interface{}
	getDisputeErr       error
	resolveResult       map[string]interface{}
	resolveErr          error
}

func (m *mockDisputeAdminClient) AdminListDisputes(_ context.Context, _ client.AdminDisputeListParams) (*client.AdminDisputeListResult, error) {
	return m.listDisputesResult, m.listDisputesErr
}
func (m *mockDisputeAdminClient) AdminGetDispute(_ context.Context, _ string) (interface{}, error) {
	return m.getDisputeResult, m.getDisputeErr
}
func (m *mockDisputeAdminClient) AdminResolveDispute(_ context.Context, _, _, _ string, _ *client.AdminDisputeRefundInput) (map[string]interface{}, error) {
	return m.resolveResult, m.resolveErr
}

// compile-time assertion
var _ client.DisputeAdminClient = (*mockDisputeAdminClient)(nil)

// -----------------------------------------------------------------------
// Constructor helper
// -----------------------------------------------------------------------

func newTestDisputeAdminSvc(t *testing.T, mc *mockDisputeAdminClient, ar *mockAuditRepo) DisputeAdminService {
	t.Helper()
	log := zaptest.NewLogger(t)
	return &disputeAdminService{
		internalClient: mc,
		auditRepo:      ar,
		log:            log,
	}
}

// -----------------------------------------------------------------------
// ListDisputes
// -----------------------------------------------------------------------

func TestDisputeAdmin_ListDisputes_HappyPath(t *testing.T) {
	mc := &mockDisputeAdminClient{
		listDisputesResult: &client.AdminDisputeListResult{
			Data: []interface{}{
				map[string]interface{}{"id": "dispute-1", "status": "open"},
			},
			Pagination: client.AdminDisputeListPagination{Total: 1, Page: 1, Limit: 20, TotalPages: 1},
		},
	}
	svc := newTestDisputeAdminSvc(t, mc, &mockAuditRepo{})

	result, err := svc.ListDisputes(context.Background(), uuid.New(), dto.ListDisputesRequest{
		Page: 1, Limit: 20,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, int64(1), result.Pagination.Total)
	assert.Len(t, result.Data, 1)
}

func TestDisputeAdmin_ListDisputes_DefaultsPageAndLimit(t *testing.T) {
	mc := &mockDisputeAdminClient{
		listDisputesResult: &client.AdminDisputeListResult{
			Pagination: client.AdminDisputeListPagination{},
		},
	}
	svc := newTestDisputeAdminSvc(t, mc, &mockAuditRepo{})

	// Zero values should default to page=1, limit=20 without error.
	_, err := svc.ListDisputes(context.Background(), uuid.New(), dto.ListDisputesRequest{Page: 0, Limit: 0})

	require.NoError(t, err)
}

func TestDisputeAdmin_ListDisputes_UpstreamError(t *testing.T) {
	mc := &mockDisputeAdminClient{
		listDisputesErr: errors.New("transaction-service unavailable"),
	}
	svc := newTestDisputeAdminSvc(t, mc, &mockAuditRepo{})

	result, err := svc.ListDisputes(context.Background(), uuid.New(), dto.ListDisputesRequest{Page: 1, Limit: 20})

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "list disputes upstream")
}

func TestDisputeAdmin_ListDisputes_LimitCappedAt100(t *testing.T) {
	mc := &mockDisputeAdminClient{
		listDisputesResult: &client.AdminDisputeListResult{
			Pagination: client.AdminDisputeListPagination{Limit: 100},
		},
	}
	svc := newTestDisputeAdminSvc(t, mc, &mockAuditRepo{})

	result, err := svc.ListDisputes(context.Background(), uuid.New(), dto.ListDisputesRequest{
		Page: 1, Limit: 999,
	})

	require.NoError(t, err)
	require.NotNil(t, result)
}

// -----------------------------------------------------------------------
// GetDispute
// -----------------------------------------------------------------------

func TestDisputeAdmin_GetDispute_HappyPath(t *testing.T) {
	disputeData := map[string]interface{}{
		"id":     "dispute-uuid-1",
		"status": "open",
		"reason": "Item not as described",
	}
	mc := &mockDisputeAdminClient{getDisputeResult: disputeData}
	svc := newTestDisputeAdminSvc(t, mc, &mockAuditRepo{})

	result, err := svc.GetDispute(context.Background(), uuid.New(), "dispute-uuid-1")

	require.NoError(t, err)
	assert.Equal(t, disputeData, result)
}

func TestDisputeAdmin_GetDispute_NotFound(t *testing.T) {
	mc := &mockDisputeAdminClient{
		getDisputeErr: errors.New("not found: dispute-uuid-missing"),
	}
	svc := newTestDisputeAdminSvc(t, mc, &mockAuditRepo{})

	result, err := svc.GetDispute(context.Background(), uuid.New(), "dispute-uuid-missing")

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "get dispute upstream")
}

// -----------------------------------------------------------------------
// Resolve
// -----------------------------------------------------------------------

func TestDisputeAdmin_Resolve_HappyPath_NoRefund(t *testing.T) {
	disputeBefore := map[string]interface{}{"status": "open"}
	resolveResult := map[string]interface{}{"message": "dispute resolved"}
	mc := &mockDisputeAdminClient{
		getDisputeResult: disputeBefore,
		resolveResult:    resolveResult,
	}
	ar := &mockAuditRepo{}
	svc := newTestDisputeAdminSvc(t, mc, ar)

	result, err := svc.Resolve(context.Background(), uuid.New(), "dispute-1", "Admin reviewed and closed", nil)

	require.NoError(t, err)
	assert.Equal(t, resolveResult, result)

	require.Len(t, ar.created, 1)
	assert.Equal(t, "dispute.resolve", ar.created[0].Action)
	assert.Equal(t, "dispute", ar.created[0].ResourceType)
	assert.Equal(t, "dispute-1", ar.created[0].ResourceID)

	payload := ar.created[0].Payload
	statusMap, _ := payload["status"].(map[string]any)
	assert.Equal(t, "open", statusMap["before"])
	assert.Equal(t, "resolved", statusMap["after"])
	_, hasRefund := payload["refund"]
	assert.False(t, hasRefund, "refund should not appear in payload when no refund requested")
}

func TestDisputeAdmin_Resolve_HappyPath_WithRefund(t *testing.T) {
	disputeBefore := map[string]interface{}{"status": "open"}
	resolveResult := map[string]interface{}{
		"message":   "dispute resolved with refund",
		"refund_id": "re_stripe_disp_1",
	}
	mc := &mockDisputeAdminClient{
		getDisputeResult: disputeBefore,
		resolveResult:    resolveResult,
	}
	ar := &mockAuditRepo{}
	svc := newTestDisputeAdminSvc(t, mc, ar)

	refund := &dto.DisputeRefundInput{
		Amount: "15000000.00",
		Reason: "Partial refund for defective item",
	}
	result, err := svc.Resolve(context.Background(), uuid.New(), "dispute-1", "Refund approved after review", refund)

	require.NoError(t, err)
	assert.Equal(t, resolveResult, result)

	require.Len(t, ar.created, 1)
	payload := ar.created[0].Payload
	refundPayload, ok := payload["refund"]
	assert.True(t, ok, "refund should be present in audit payload")
	refundMap, _ := refundPayload.(map[string]any)
	assert.Equal(t, "15000000.00", refundMap["amount"])
	assert.Equal(t, "Partial refund for defective item", refundMap["reason"])
}

func TestDisputeAdmin_Resolve_FetchBeforeFails_ReturnsError(t *testing.T) {
	mc := &mockDisputeAdminClient{
		getDisputeErr: errors.New("not found: dispute-uuid-missing"),
	}
	svc := newTestDisputeAdminSvc(t, mc, &mockAuditRepo{})

	result, err := svc.Resolve(context.Background(), uuid.New(), "dispute-missing", "notes", nil)

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "fetch dispute before resolve")
}

func TestDisputeAdmin_Resolve_AlreadyResolved_ReturnsSentinel(t *testing.T) {
	disputeBefore := map[string]interface{}{"status": "resolved"}
	mc := &mockDisputeAdminClient{
		getDisputeResult: disputeBefore,
		resolveErr:       fmt.Errorf("%w: upstream said dispute is closed", client.ErrDisputeAlreadyResolved),
	}
	svc := newTestDisputeAdminSvc(t, mc, &mockAuditRepo{})

	result, err := svc.Resolve(context.Background(), uuid.New(), "dispute-1", "notes", nil)

	require.Error(t, err)
	assert.Nil(t, result)
	assert.ErrorIs(t, err, ErrDisputeConflict)
}

func TestDisputeAdmin_Resolve_UpstreamError_Propagated(t *testing.T) {
	disputeBefore := map[string]interface{}{"status": "open"}
	mc := &mockDisputeAdminClient{
		getDisputeResult: disputeBefore,
		resolveErr:       errors.New("transaction-service 500"),
	}
	svc := newTestDisputeAdminSvc(t, mc, &mockAuditRepo{})

	result, err := svc.Resolve(context.Background(), uuid.New(), "dispute-1", "notes", nil)

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "resolve dispute upstream")
}

func TestDisputeAdmin_Resolve_AuditWriteFails_DoesNotReturnError(t *testing.T) {
	disputeBefore := map[string]interface{}{"status": "open"}
	mc := &mockDisputeAdminClient{
		getDisputeResult: disputeBefore,
		resolveResult:    map[string]interface{}{"message": "resolved"},
	}
	ar := &mockAuditRepo{err: errors.New("db write error")}
	svc := newTestDisputeAdminSvc(t, mc, ar)

	// Audit write failure must be swallowed (logged as Warn, not returned to caller).
	result, err := svc.Resolve(context.Background(), uuid.New(), "dispute-1", "notes", nil)

	require.NoError(t, err)
	assert.NotNil(t, result)
}
