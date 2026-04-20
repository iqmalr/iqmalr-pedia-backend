package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/cache"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
)

// -----------------------------------------------------------------------
// mockVendorAdminClient — hand-written mock of client.VendorAdminClient.
// -----------------------------------------------------------------------

type mockVendorAdminClient struct {
	listVendorsResult          *client.VendorListResult
	listVendorsErr             error
	getVendorFullResult        *client.VendorFullDTO
	getVendorFullErr           error
	approveVendorErr           error
	rejectVendorErr            error
	suspendVendorErr           error
	activateVendorErr          error
	updateVendorCommissionErr  error
	productCounts              map[string]int64
	productCountsErr           error
	salesMap                   map[string]client.VendorSalesDTO
	salesMapErr                error
}

func (m *mockVendorAdminClient) ListVendors(_ context.Context, _ client.ListVendorsParams) (*client.VendorListResult, error) {
	return m.listVendorsResult, m.listVendorsErr
}
func (m *mockVendorAdminClient) GetVendorFull(_ context.Context, _ string) (*client.VendorFullDTO, error) {
	return m.getVendorFullResult, m.getVendorFullErr
}
func (m *mockVendorAdminClient) ApproveVendor(_ context.Context, _, _, _ string) error {
	return m.approveVendorErr
}
func (m *mockVendorAdminClient) RejectVendor(_ context.Context, _, _, _ string) error {
	return m.rejectVendorErr
}
func (m *mockVendorAdminClient) SuspendVendor(_ context.Context, _, _, _ string) error {
	return m.suspendVendorErr
}
func (m *mockVendorAdminClient) ActivateVendor(_ context.Context, _, _ string) error {
	return m.activateVendorErr
}
func (m *mockVendorAdminClient) UpdateVendorCommission(_ context.Context, _, _ string, _ float64) error {
	return m.updateVendorCommissionErr
}
func (m *mockVendorAdminClient) GetProductCountByVendor(_ context.Context, _ []string) (map[string]int64, error) {
	return m.productCounts, m.productCountsErr
}
func (m *mockVendorAdminClient) GetSalesByVendor(_ context.Context, _ []string, _, _ *time.Time) (map[string]client.VendorSalesDTO, error) {
	return m.salesMap, m.salesMapErr
}

// compile-time assertion
var _ client.VendorAdminClient = (*mockVendorAdminClient)(nil)

// -----------------------------------------------------------------------
// mockVendorEventPublisher — records published events for assertion.
// -----------------------------------------------------------------------

type mockVendorEventPublisher struct {
	published []VendorEvent
	err       error
}

func (m *mockVendorEventPublisher) PublishVendorEvent(_ context.Context, event VendorEvent) error {
	if m.err != nil {
		return m.err
	}
	m.published = append(m.published, event)
	return nil
}

// compile-time assertion
var _ VendorEventPublisher = (*mockVendorEventPublisher)(nil)

// -----------------------------------------------------------------------
// mockVendorAuditRepo — reuses the audit repo mock shape from user tests.
// -----------------------------------------------------------------------

type mockVendorAuditRepo struct {
	// reuse the mockAuditRepo defined in user_admin_service_test.go — both are
	// in the same package so we just reuse mockAuditRepo directly.
}

// -----------------------------------------------------------------------
// Constructor helper
// -----------------------------------------------------------------------

func newTestVendorAdminSvc(
	t *testing.T,
	mc *mockVendorAdminClient,
	ar *mockAuditRepo,
	pub *mockVendorEventPublisher,
) VendorAdminService {
	t.Helper()
	log := zaptest.NewLogger(t)
	return &vendorAdminService{
		internalClient: mc,
		auditRepo:      ar,
		cache:          cache.NewNoopCache(),
		publisher:      pub,
		log:            log,
	}
}

// -----------------------------------------------------------------------
// ListVendors
// -----------------------------------------------------------------------

func TestListVendors_HappyPath_EnrichesProductCountAndSales(t *testing.T) {
	mc := &mockVendorAdminClient{
		listVendorsResult: &client.VendorListResult{
			Data: []client.VendorListItem{
				{ID: "v1", Name: "Toko A", VerificationStatus: "approved", Status: "active"},
			},
			Pagination: client.VendorListPagination{Page: 1, Limit: 20, Total: 1, TotalPages: 1},
		},
		productCounts: map[string]int64{"v1": 10},
		salesMap: map[string]client.VendorSalesDTO{
			"v1": {TotalSales: "5000000.00", OrderCount: 25},
		},
	}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, &mockAuditRepo{}, pub)

	result, err := svc.ListVendors(context.Background(), dto.ListVendorsRequest{Page: 1, Limit: 20})

	require.NoError(t, err)
	require.Len(t, result.Data, 1)
	assert.Equal(t, "v1", result.Data[0].ID)
	assert.Equal(t, int64(10), result.Data[0].ProductCount)
	assert.Equal(t, "5000000.00", result.Data[0].TotalSales)
	assert.Equal(t, int64(1), result.Pagination.Total)
}

func TestListVendors_ProductCountUpstreamFails_ReturnsDegradedList(t *testing.T) {
	mc := &mockVendorAdminClient{
		listVendorsResult: &client.VendorListResult{
			Data: []client.VendorListItem{
				{ID: "v2", Name: "Toko B"},
			},
			Pagination: client.VendorListPagination{Page: 1, Limit: 20, Total: 1, TotalPages: 1},
		},
		productCountsErr: errors.New("product-svc down"),
		salesMap:         map[string]client.VendorSalesDTO{"v2": {TotalSales: "100.00"}},
	}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, &mockAuditRepo{}, pub)

	result, err := svc.ListVendors(context.Background(), dto.ListVendorsRequest{Page: 1, Limit: 20})

	require.NoError(t, err, "product count failure must not propagate as service error")
	require.Len(t, result.Data, 1)
	assert.Equal(t, int64(0), result.Data[0].ProductCount, "product_count must be 0 on degraded path")
	assert.Equal(t, "100.00", result.Data[0].TotalSales, "total_sales must still be populated")
}

func TestListVendors_SalesUpstreamFails_ReturnsDegradedList(t *testing.T) {
	mc := &mockVendorAdminClient{
		listVendorsResult: &client.VendorListResult{
			Data: []client.VendorListItem{
				{ID: "v3", Name: "Toko C"},
			},
			Pagination: client.VendorListPagination{Page: 1, Limit: 20, Total: 1, TotalPages: 1},
		},
		productCounts: map[string]int64{"v3": 5},
		salesMapErr:   errors.New("tx-svc down"),
	}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, &mockAuditRepo{}, pub)

	result, err := svc.ListVendors(context.Background(), dto.ListVendorsRequest{Page: 1, Limit: 20})

	require.NoError(t, err, "sales failure must not propagate as service error")
	require.Len(t, result.Data, 1)
	assert.Equal(t, "0", result.Data[0].TotalSales, "total_sales must be '0' on degraded path")
	assert.Equal(t, int64(5), result.Data[0].ProductCount, "product_count must still be populated")
}

func TestListVendors_VendorServiceFails_ReturnsError(t *testing.T) {
	mc := &mockVendorAdminClient{
		listVendorsErr: errors.New("vendor-svc unavailable"),
	}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, &mockAuditRepo{}, pub)

	_, err := svc.ListVendors(context.Background(), dto.ListVendorsRequest{Page: 1, Limit: 20})

	require.Error(t, err)
}

func TestListVendors_EmptyList_NoPanic(t *testing.T) {
	mc := &mockVendorAdminClient{
		listVendorsResult: &client.VendorListResult{
			Data:       []client.VendorListItem{},
			Pagination: client.VendorListPagination{Page: 1, Limit: 20, Total: 0, TotalPages: 1},
		},
	}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, &mockAuditRepo{}, pub)

	result, err := svc.ListVendors(context.Background(), dto.ListVendorsRequest{Page: 1, Limit: 20})

	require.NoError(t, err)
	assert.Empty(t, result.Data)
	assert.Equal(t, int64(0), result.Pagination.Total)
}

// -----------------------------------------------------------------------
// ListPendingVendors
// -----------------------------------------------------------------------

func TestListPendingVendors_ForcesPendingFilter(t *testing.T) {
	// The implementation must set verification_status="pending" regardless of
	// what was passed in the request.
	var capturedParams client.ListVendorsParams

	mc := &mockVendorAdminClient{}
	// Override ListVendors to capture params.
	customMC := &capturingVendorClient{
		inner:          mc,
		capturedParams: &capturedParams,
		listResult: &client.VendorListResult{
			Data:       []client.VendorListItem{},
			Pagination: client.VendorListPagination{Page: 1, Limit: 20, Total: 0, TotalPages: 1},
		},
	}
	pub := &mockVendorEventPublisher{}

	// Re-build svc with the capturing client instead of the plain mock.
	log := zaptest.NewLogger(t)
	svcWithCapture := &vendorAdminService{
		internalClient: customMC,
		auditRepo:      &mockAuditRepo{},
		cache:          cache.NewNoopCache(),
		publisher:      pub,
		log:            log,
	}

	req := dto.ListVendorsRequest{Page: 1, Limit: 20, VerificationStatus: "approved"}
	_, err := svcWithCapture.ListPendingVendors(context.Background(), req)

	require.NoError(t, err)
	assert.Equal(t, "pending", capturedParams.VerificationStatus,
		"ListPendingVendors must override verification_status to 'pending'")
}

// capturingVendorClient wraps a mockVendorAdminClient and captures ListVendors params.
type capturingVendorClient struct {
	inner          *mockVendorAdminClient
	capturedParams *client.ListVendorsParams
	listResult     *client.VendorListResult
}

func (c *capturingVendorClient) ListVendors(_ context.Context, p client.ListVendorsParams) (*client.VendorListResult, error) {
	*c.capturedParams = p
	return c.listResult, nil
}
func (c *capturingVendorClient) GetVendorFull(ctx context.Context, id string) (*client.VendorFullDTO, error) {
	return c.inner.GetVendorFull(ctx, id)
}
func (c *capturingVendorClient) ApproveVendor(ctx context.Context, a, b, d string) error {
	return c.inner.ApproveVendor(ctx, a, b, d)
}
func (c *capturingVendorClient) RejectVendor(ctx context.Context, a, b, d string) error {
	return c.inner.RejectVendor(ctx, a, b, d)
}
func (c *capturingVendorClient) SuspendVendor(ctx context.Context, a, b, d string) error {
	return c.inner.SuspendVendor(ctx, a, b, d)
}
func (c *capturingVendorClient) ActivateVendor(ctx context.Context, a, b string) error {
	return c.inner.ActivateVendor(ctx, a, b)
}
func (c *capturingVendorClient) UpdateVendorCommission(ctx context.Context, a, b string, r float64) error {
	return c.inner.UpdateVendorCommission(ctx, a, b, r)
}
func (c *capturingVendorClient) GetProductCountByVendor(ctx context.Context, ids []string) (map[string]int64, error) {
	return c.inner.GetProductCountByVendor(ctx, ids)
}
func (c *capturingVendorClient) GetSalesByVendor(ctx context.Context, ids []string, from, to *time.Time) (map[string]client.VendorSalesDTO, error) {
	return c.inner.GetSalesByVendor(ctx, ids, from, to)
}

var _ client.VendorAdminClient = (*capturingVendorClient)(nil)

// -----------------------------------------------------------------------
// GetVendor
// -----------------------------------------------------------------------

func TestGetVendor_HappyPath_EnrichesProductCountAndSales(t *testing.T) {
	mc := &mockVendorAdminClient{
		getVendorFullResult: &client.VendorFullDTO{
			ID:                 "v10",
			Name:               "Toko Maju",
			VerificationStatus: "approved",
			CommissionRate:     5.0,
		},
		productCounts: map[string]int64{"v10": 20},
		salesMap:      map[string]client.VendorSalesDTO{"v10": {TotalSales: "9999999.00"}},
	}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, &mockAuditRepo{}, pub)

	full, err := svc.GetVendor(context.Background(), "v10")

	require.NoError(t, err)
	assert.Equal(t, "v10", full.ID)
	assert.Equal(t, int64(20), full.ProductCount)
	assert.Equal(t, "9999999.00", full.TotalSales)
}

func TestGetVendor_VendorServiceFails_ReturnsError(t *testing.T) {
	mc := &mockVendorAdminClient{
		getVendorFullErr: errors.New("GET /internal/vendors/v99/full: status 404: vendor not found"),
	}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, &mockAuditRepo{}, pub)

	_, err := svc.GetVendor(context.Background(), "v99")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "status 404")
}

func TestGetVendor_EnrichmentFails_ReturnsZeroValues(t *testing.T) {
	mc := &mockVendorAdminClient{
		getVendorFullResult: &client.VendorFullDTO{ID: "v11"},
		productCountsErr:    errors.New("product-svc timeout"),
		salesMapErr:         errors.New("tx-svc timeout"),
	}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, &mockAuditRepo{}, pub)

	full, err := svc.GetVendor(context.Background(), "v11")

	require.NoError(t, err, "enrichment failure must not block the profile response")
	assert.Equal(t, int64(0), full.ProductCount)
	assert.Equal(t, "0", full.TotalSales)
}

// -----------------------------------------------------------------------
// ApproveVendor
// -----------------------------------------------------------------------

func TestApproveVendor_HappyPath_WritesAuditLog_PublishesEvent(t *testing.T) {
	mc := &mockVendorAdminClient{
		getVendorFullResult: &client.VendorFullDTO{ID: "v20", VerificationStatus: "pending"},
	}
	ar := &mockAuditRepo{}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, ar, pub)
	adminID := uuid.New()

	err := svc.ApproveVendor(context.Background(), adminID, "v20", "all docs verified")

	require.NoError(t, err)

	// Audit log
	require.Len(t, ar.created, 1)
	assert.Equal(t, "vendor.approve", ar.created[0].Action)
	assert.Equal(t, "vendor", ar.created[0].ResourceType)
	assert.Equal(t, "v20", ar.created[0].ResourceID)
	assert.Equal(t, &adminID, ar.created[0].AdminID)
	payload := ar.created[0].Payload
	statusDiff := payload["verification_status"].(map[string]any)
	assert.Equal(t, "pending", statusDiff["before"])
	assert.Equal(t, "approved", statusDiff["after"])

	// Event
	require.Len(t, pub.published, 1)
	assert.Equal(t, "vendor.approved", pub.published[0].EventType)
	assert.Equal(t, "v20", pub.published[0].VendorID)
	assert.Equal(t, adminID.String(), pub.published[0].AdminID)
	assert.Equal(t, "all docs verified", pub.published[0].Notes)
	assert.Equal(t, 1, pub.published[0].SchemaVer)
}

func TestApproveVendor_StateConflict_ReturnsErrStateConflict(t *testing.T) {
	mc := &mockVendorAdminClient{
		getVendorFullResult: &client.VendorFullDTO{ID: "v21", VerificationStatus: "approved"},
		approveVendorErr:    client.ErrVendorStateConflict,
	}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, &mockAuditRepo{}, pub)

	err := svc.ApproveVendor(context.Background(), uuid.New(), "v21", "")

	require.ErrorIs(t, err, ErrStateConflict)
	assert.Empty(t, pub.published, "event must NOT be published when upstream rejects with 409")
}

func TestApproveVendor_FetchBeforeStateFails_ReturnsError(t *testing.T) {
	mc := &mockVendorAdminClient{
		getVendorFullErr: errors.New("vendor-svc down"),
	}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, &mockAuditRepo{}, pub)

	err := svc.ApproveVendor(context.Background(), uuid.New(), "v22", "")

	require.Error(t, err)
	assert.Empty(t, pub.published)
}

func TestApproveVendor_AuditRepoFails_DoesNotPropagateError(t *testing.T) {
	mc := &mockVendorAdminClient{
		getVendorFullResult: &client.VendorFullDTO{ID: "v23", VerificationStatus: "pending"},
	}
	ar := &mockAuditRepo{err: errors.New("db write error")}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, ar, pub)

	err := svc.ApproveVendor(context.Background(), uuid.New(), "v23", "")

	require.NoError(t, err, "audit repo failure must not propagate as service error")
	// Event is still published even when audit fails (publish happens after audit attempt).
	require.Len(t, pub.published, 1)
}

func TestApproveVendor_PublisherFails_DoesNotPropagateError(t *testing.T) {
	mc := &mockVendorAdminClient{
		getVendorFullResult: &client.VendorFullDTO{ID: "v24", VerificationStatus: "pending"},
	}
	ar := &mockAuditRepo{}
	pub := &mockVendorEventPublisher{err: errors.New("broker unavailable")}
	svc := newTestVendorAdminSvc(t, mc, ar, pub)

	err := svc.ApproveVendor(context.Background(), uuid.New(), "v24", "notes")

	require.NoError(t, err, "publisher failure must not propagate as service error")
	// Audit log was still written.
	require.Len(t, ar.created, 1)
}

// -----------------------------------------------------------------------
// RejectVendor
// -----------------------------------------------------------------------

func TestRejectVendor_HappyPath_WritesAuditLog_PublishesEvent(t *testing.T) {
	mc := &mockVendorAdminClient{
		getVendorFullResult: &client.VendorFullDTO{ID: "v30", VerificationStatus: "pending"},
	}
	ar := &mockAuditRepo{}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, ar, pub)
	adminID := uuid.New()

	err := svc.RejectVendor(context.Background(), adminID, "v30", "missing docs")

	require.NoError(t, err)
	require.Len(t, ar.created, 1)
	assert.Equal(t, "vendor.reject", ar.created[0].Action)
	reasonDiff := ar.created[0].Payload["reason"].(map[string]any)
	assert.Equal(t, "missing docs", reasonDiff["after"])

	require.Len(t, pub.published, 1)
	assert.Equal(t, "vendor.rejected", pub.published[0].EventType)
	assert.Equal(t, "missing docs", pub.published[0].Reason)
}

func TestRejectVendor_StateConflict_ReturnsErrStateConflict(t *testing.T) {
	mc := &mockVendorAdminClient{
		getVendorFullResult: &client.VendorFullDTO{ID: "v31", VerificationStatus: "approved"},
		rejectVendorErr:     client.ErrVendorStateConflict,
	}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, &mockAuditRepo{}, pub)

	err := svc.RejectVendor(context.Background(), uuid.New(), "v31", "reason")

	require.ErrorIs(t, err, ErrStateConflict)
	assert.Empty(t, pub.published)
}

func TestRejectVendor_UpstreamFails_ReturnsError_NoAuditNoEvent(t *testing.T) {
	mc := &mockVendorAdminClient{
		getVendorFullResult: &client.VendorFullDTO{ID: "v32", VerificationStatus: "pending"},
		rejectVendorErr:     errors.New("vendor-svc error"),
	}
	ar := &mockAuditRepo{}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, ar, pub)

	err := svc.RejectVendor(context.Background(), uuid.New(), "v32", "bad docs")

	require.Error(t, err)
	assert.Empty(t, ar.created, "audit log must NOT be written when upstream fails")
	assert.Empty(t, pub.published, "event must NOT be published when upstream fails")
}

// -----------------------------------------------------------------------
// SuspendVendor
// -----------------------------------------------------------------------

func TestSuspendVendor_HappyPath_WritesAuditLog_PublishesEvent(t *testing.T) {
	mc := &mockVendorAdminClient{
		getVendorFullResult: &client.VendorFullDTO{ID: "v40", VerificationStatus: "approved"},
	}
	ar := &mockAuditRepo{}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, ar, pub)
	adminID := uuid.New()

	err := svc.SuspendVendor(context.Background(), adminID, "v40", "multiple complaints")

	require.NoError(t, err)
	require.Len(t, ar.created, 1)
	assert.Equal(t, "vendor.suspend", ar.created[0].Action)

	require.Len(t, pub.published, 1)
	assert.Equal(t, "vendor.suspended", pub.published[0].EventType)
	assert.Equal(t, "multiple complaints", pub.published[0].Reason)
}

func TestSuspendVendor_StateConflict_ReturnsErrStateConflict(t *testing.T) {
	mc := &mockVendorAdminClient{
		getVendorFullResult: &client.VendorFullDTO{ID: "v41", VerificationStatus: "pending"},
		suspendVendorErr:    client.ErrVendorStateConflict,
	}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, &mockAuditRepo{}, pub)

	err := svc.SuspendVendor(context.Background(), uuid.New(), "v41", "reason")

	require.ErrorIs(t, err, ErrStateConflict)
}

// -----------------------------------------------------------------------
// ActivateVendor
// -----------------------------------------------------------------------

func TestActivateVendor_HappyPath_WritesAuditLog(t *testing.T) {
	mc := &mockVendorAdminClient{
		getVendorFullResult: &client.VendorFullDTO{ID: "v50", VerificationStatus: "suspended"},
	}
	ar := &mockAuditRepo{}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, ar, pub)
	adminID := uuid.New()

	err := svc.ActivateVendor(context.Background(), adminID, "v50")

	require.NoError(t, err)
	require.Len(t, ar.created, 1)
	assert.Equal(t, "vendor.activate", ar.created[0].Action)
	statusDiff := ar.created[0].Payload["verification_status"].(map[string]any)
	assert.Equal(t, "suspended", statusDiff["before"])
	assert.Equal(t, "approved", statusDiff["after"])
}

func TestActivateVendor_StateConflict_ReturnsErrStateConflict(t *testing.T) {
	mc := &mockVendorAdminClient{
		getVendorFullResult: &client.VendorFullDTO{ID: "v51", VerificationStatus: "approved"},
		activateVendorErr:   client.ErrVendorStateConflict,
	}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, &mockAuditRepo{}, pub)

	err := svc.ActivateVendor(context.Background(), uuid.New(), "v51")

	require.ErrorIs(t, err, ErrStateConflict)
}

func TestActivateVendor_FetchBeforeStateFails_ReturnsError(t *testing.T) {
	mc := &mockVendorAdminClient{
		getVendorFullErr: errors.New("vendor-svc down"),
	}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, &mockAuditRepo{}, pub)

	err := svc.ActivateVendor(context.Background(), uuid.New(), "v52")

	require.Error(t, err)
}

// -----------------------------------------------------------------------
// UpdateCommission
// -----------------------------------------------------------------------

func TestUpdateCommission_HappyPath_WritesAuditLog(t *testing.T) {
	mc := &mockVendorAdminClient{
		getVendorFullResult: &client.VendorFullDTO{ID: "v60", CommissionRate: 5.0},
	}
	ar := &mockAuditRepo{}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, ar, pub)
	adminID := uuid.New()

	err := svc.UpdateCommission(context.Background(), adminID, "v60", 7.5)

	require.NoError(t, err)
	require.Len(t, ar.created, 1)
	assert.Equal(t, "vendor.update_commission", ar.created[0].Action)
	rateDiff := ar.created[0].Payload["commission_rate"].(map[string]any)
	assert.Equal(t, 5.0, rateDiff["before"])
	assert.Equal(t, 7.5, rateDiff["after"])
}

func TestUpdateCommission_SameRate_SkipsAuditLog(t *testing.T) {
	mc := &mockVendorAdminClient{
		getVendorFullResult: &client.VendorFullDTO{ID: "v61", CommissionRate: 5.0},
	}
	ar := &mockAuditRepo{}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, ar, pub)

	err := svc.UpdateCommission(context.Background(), uuid.New(), "v61", 5.0)

	require.NoError(t, err)
	assert.Empty(t, ar.created, "no audit row when rate is unchanged")
}

func TestUpdateCommission_FetchBeforeStateFails_ReturnsError(t *testing.T) {
	mc := &mockVendorAdminClient{
		getVendorFullErr: errors.New("vendor-svc down"),
	}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, &mockAuditRepo{}, pub)

	err := svc.UpdateCommission(context.Background(), uuid.New(), "v62", 10.0)

	require.Error(t, err)
}

func TestUpdateCommission_UpstreamFails_ReturnsError_NoAudit(t *testing.T) {
	mc := &mockVendorAdminClient{
		getVendorFullResult:       &client.VendorFullDTO{ID: "v63", CommissionRate: 5.0},
		updateVendorCommissionErr: errors.New("vendor-svc: commission update failed"),
	}
	ar := &mockAuditRepo{}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, ar, pub)

	err := svc.UpdateCommission(context.Background(), uuid.New(), "v63", 8.0)

	require.Error(t, err)
	assert.Empty(t, ar.created, "audit log must NOT be written when upstream fails")
}

func TestUpdateCommission_AuditRepoFails_DoesNotPropagateError(t *testing.T) {
	mc := &mockVendorAdminClient{
		getVendorFullResult: &client.VendorFullDTO{ID: "v64", CommissionRate: 5.0},
	}
	ar := &mockAuditRepo{err: errors.New("db write error")}
	pub := &mockVendorEventPublisher{}
	svc := newTestVendorAdminSvc(t, mc, ar, pub)

	err := svc.UpdateCommission(context.Background(), uuid.New(), "v64", 9.0)

	require.NoError(t, err, "audit repo failure must not propagate as service error")
}
