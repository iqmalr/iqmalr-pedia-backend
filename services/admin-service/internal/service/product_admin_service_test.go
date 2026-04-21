package service

import (
	"context"
	"errors"
	"net/url"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
)

// -----------------------------------------------------------------------
// mockProductAdminClient — hand-written mock of client.ProductAdminClient.
// -----------------------------------------------------------------------

type mockProductAdminClient struct {
	listResult    *client.ProductListResult
	listErr       error
	getResult     *client.ProductFullItem
	getErr        error
	moderateResult *client.ProductFullItem
	moderateErr   error
	featureResult *client.ProductFullItem
	featureErr    error

	// captured args for assertion
	lastModerateAction string
	lastModerateNotes  string
	lastFeatured       bool
}

func (m *mockProductAdminClient) ListProductsForModeration(_ context.Context, _ string, _ url.Values) (*client.ProductListResult, error) {
	return m.listResult, m.listErr
}

func (m *mockProductAdminClient) GetProductForAdmin(_ context.Context, _, _ string) (*client.ProductFullItem, error) {
	return m.getResult, m.getErr
}

func (m *mockProductAdminClient) ModerateProduct(_ context.Context, _, _, action, notes string) (*client.ProductFullItem, error) {
	m.lastModerateAction = action
	m.lastModerateNotes = notes
	return m.moderateResult, m.moderateErr
}

func (m *mockProductAdminClient) FeatureProduct(_ context.Context, _, _ string, featured bool) (*client.ProductFullItem, error) {
	m.lastFeatured = featured
	return m.featureResult, m.featureErr
}

// compile-time assertion
var _ client.ProductAdminClient = (*mockProductAdminClient)(nil)

// -----------------------------------------------------------------------
// mockProductEventPublisher — records published events for assertion.
// -----------------------------------------------------------------------

type mockProductEventPublisher struct {
	published []ProductEvent
	err       error
}

func (m *mockProductEventPublisher) PublishProductEvent(_ context.Context, event ProductEvent) error {
	if m.err != nil {
		return m.err
	}
	m.published = append(m.published, event)
	return nil
}

// compile-time assertion
var _ ProductEventPublisher = (*mockProductEventPublisher)(nil)

// -----------------------------------------------------------------------
// Constructor helper
// -----------------------------------------------------------------------

func newTestProductAdminSvc(
	t *testing.T,
	mc *mockProductAdminClient,
	ar *mockAuditRepo,
	pub *mockProductEventPublisher,
) ProductAdminService {
	t.Helper()
	log := zaptest.NewLogger(t)
	return &productAdminService{
		internalClient: mc,
		auditRepo:      ar,
		publisher:      pub,
		log:            log,
	}
}

var testAdminID = uuid.MustParse("00000000-0000-0000-0000-000000000001")

func sampleProductFull(modStatus string) *client.ProductFullItem {
	active := true
	return &client.ProductFullItem{
		ID:               "prod-abc",
		Name:             "Test Product",
		Slug:             "test-product",
		VendorID:         "vendor-1",
		Price:            99900,
		Status:           "active",
		ModerationStatus: modStatus,
		IsActive:         &active,
	}
}

func sampleProductList() *client.ProductListResult {
	active := true
	return &client.ProductListResult{
		Data: []client.ProductListItem{
			{
				ID:               "prod-1",
				Name:             "Widget",
				Slug:             "widget",
				VendorID:         "vendor-1",
				Price:            5000,
				Status:           "active",
				ModerationStatus: "pending",
				IsActive:         &active,
				CreatedAt:        "2026-01-01T00:00:00Z",
			},
		},
		Pagination: client.ProductModerationPagination{
			Page: 1, Limit: 20, Total: 1, TotalPages: 1,
		},
	}
}

// -----------------------------------------------------------------------
// ListProducts
// -----------------------------------------------------------------------

func TestListProducts_HappyPath(t *testing.T) {
	mc := &mockProductAdminClient{listResult: sampleProductList()}
	svc := newTestProductAdminSvc(t, mc, &mockAuditRepo{}, &mockProductEventPublisher{})

	result, err := svc.ListProducts(context.Background(), testAdminID, dto.ListProductsRequest{Page: 1, Limit: 20})

	require.NoError(t, err)
	require.Len(t, result.Data, 1)
	assert.Equal(t, "prod-1", result.Data[0].ID)
	assert.Equal(t, "pending", result.Data[0].ModerationStatus)
	assert.Equal(t, int64(1), result.Pagination.Total)
}

func TestListProducts_UpstreamError(t *testing.T) {
	mc := &mockProductAdminClient{listErr: errors.New("product-svc down")}
	svc := newTestProductAdminSvc(t, mc, &mockAuditRepo{}, &mockProductEventPublisher{})

	_, err := svc.ListProducts(context.Background(), testAdminID, dto.ListProductsRequest{})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "list products upstream")
}

func TestListProducts_DefaultsApplied(t *testing.T) {
	mc := &mockProductAdminClient{listResult: sampleProductList()}
	svc := newTestProductAdminSvc(t, mc, &mockAuditRepo{}, &mockProductEventPublisher{})

	// Zero values — defaults should be applied inside service.
	result, err := svc.ListProducts(context.Background(), testAdminID, dto.ListProductsRequest{Page: 0, Limit: 0})

	require.NoError(t, err)
	assert.NotNil(t, result)
}

// -----------------------------------------------------------------------
// ListModerationQueue
// -----------------------------------------------------------------------

func TestListModerationQueue_HappyPath(t *testing.T) {
	mc := &mockProductAdminClient{listResult: sampleProductList()}
	svc := newTestProductAdminSvc(t, mc, &mockAuditRepo{}, &mockProductEventPublisher{})

	result, err := svc.ListModerationQueue(context.Background(), testAdminID, dto.ListModerationQueueRequest{
		Page: 1, Limit: 20, Status: "pending",
	})

	require.NoError(t, err)
	require.Len(t, result.Data, 1)
}

func TestListModerationQueue_UpstreamError(t *testing.T) {
	mc := &mockProductAdminClient{listErr: errors.New("timeout")}
	svc := newTestProductAdminSvc(t, mc, &mockAuditRepo{}, &mockProductEventPublisher{})

	_, err := svc.ListModerationQueue(context.Background(), testAdminID, dto.ListModerationQueueRequest{})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "list moderation queue upstream")
}

// -----------------------------------------------------------------------
// GetProduct
// -----------------------------------------------------------------------

func TestGetProduct_HappyPath(t *testing.T) {
	mc := &mockProductAdminClient{getResult: sampleProductFull("pending")}
	svc := newTestProductAdminSvc(t, mc, &mockAuditRepo{}, &mockProductEventPublisher{})

	result, err := svc.GetProduct(context.Background(), testAdminID, "prod-abc")

	require.NoError(t, err)
	assert.Equal(t, "prod-abc", result.ID)
	assert.Equal(t, "pending", result.ModerationStatus)
}

func TestGetProduct_NotFound(t *testing.T) {
	mc := &mockProductAdminClient{getErr: errors.New("GET /internal/products/x/admin: status 404")}
	svc := newTestProductAdminSvc(t, mc, &mockAuditRepo{}, &mockProductEventPublisher{})

	_, err := svc.GetProduct(context.Background(), testAdminID, "nonexistent")

	require.Error(t, err)
}

// -----------------------------------------------------------------------
// Approve
// -----------------------------------------------------------------------

func TestApprove_HappyPath_PublishesApprovedEvent(t *testing.T) {
	approved := sampleProductFull("approved")
	mc := &mockProductAdminClient{
		getResult:      sampleProductFull("pending"),
		moderateResult: approved,
	}
	pub := &mockProductEventPublisher{}
	ar := &mockAuditRepo{}
	svc := newTestProductAdminSvc(t, mc, ar, pub)

	err := svc.Approve(context.Background(), testAdminID, "prod-abc", "looks good")

	require.NoError(t, err)
	assert.Equal(t, "approve", mc.lastModerateAction)
	assert.Equal(t, "looks good", mc.lastModerateNotes)

	// Audit log written.
	require.Len(t, ar.created, 1)
	assert.Equal(t, "product.approve", ar.created[0].Action)

	// Event published.
	require.Len(t, pub.published, 1)
	assert.Equal(t, "product.approved", pub.published[0].EventType)
	assert.Equal(t, "prod-abc", pub.published[0].ProductID)
}

func TestApprove_UpstreamConflict_ReturnsErrProductStateConflict(t *testing.T) {
	mc := &mockProductAdminClient{
		getResult:   sampleProductFull("approved"),
		moderateErr: client.ErrProductStateConflict,
	}
	svc := newTestProductAdminSvc(t, mc, &mockAuditRepo{}, &mockProductEventPublisher{})

	err := svc.Approve(context.Background(), testAdminID, "prod-abc", "")

	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrProductStateConflict))
}

func TestApprove_GetBeforeFails_ReturnsError(t *testing.T) {
	mc := &mockProductAdminClient{getErr: errors.New("upstream failure")}
	svc := newTestProductAdminSvc(t, mc, &mockAuditRepo{}, &mockProductEventPublisher{})

	err := svc.Approve(context.Background(), testAdminID, "prod-abc", "")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "fetch product before approve")
}

func TestApprove_PublisherFails_StillSucceeds(t *testing.T) {
	// Publisher failures should be logged, not returned.
	mc := &mockProductAdminClient{
		getResult:      sampleProductFull("pending"),
		moderateResult: sampleProductFull("approved"),
	}
	pub := &mockProductEventPublisher{err: errors.New("broker down")}
	svc := newTestProductAdminSvc(t, mc, &mockAuditRepo{}, pub)

	err := svc.Approve(context.Background(), testAdminID, "prod-abc", "")

	require.NoError(t, err)
}

// -----------------------------------------------------------------------
// Reject
// -----------------------------------------------------------------------

func TestReject_HappyPath_WritesAuditLog(t *testing.T) {
	mc := &mockProductAdminClient{
		getResult:      sampleProductFull("pending"),
		moderateResult: sampleProductFull("rejected"),
	}
	ar := &mockAuditRepo{}
	svc := newTestProductAdminSvc(t, mc, ar, &mockProductEventPublisher{})

	err := svc.Reject(context.Background(), testAdminID, "prod-abc", "policy violation")

	require.NoError(t, err)
	assert.Equal(t, "reject", mc.lastModerateAction)
	require.Len(t, ar.created, 1)
	assert.Equal(t, "product.reject", ar.created[0].Action)
}

func TestReject_UpstreamConflict_ReturnsErrProductStateConflict(t *testing.T) {
	mc := &mockProductAdminClient{
		getResult:   sampleProductFull("taken_down"),
		moderateErr: client.ErrProductStateConflict,
	}
	svc := newTestProductAdminSvc(t, mc, &mockAuditRepo{}, &mockProductEventPublisher{})

	err := svc.Reject(context.Background(), testAdminID, "prod-abc", "bad content")

	require.True(t, errors.Is(err, ErrProductStateConflict))
}

// -----------------------------------------------------------------------
// RequestChanges
// -----------------------------------------------------------------------

func TestRequestChanges_HappyPath_WritesAuditLog(t *testing.T) {
	mc := &mockProductAdminClient{
		getResult:      sampleProductFull("pending"),
		moderateResult: sampleProductFull("changes_requested"),
	}
	ar := &mockAuditRepo{}
	svc := newTestProductAdminSvc(t, mc, ar, &mockProductEventPublisher{})

	err := svc.RequestChanges(context.Background(), testAdminID, "prod-abc", "fix images")

	require.NoError(t, err)
	assert.Equal(t, "request_changes", mc.lastModerateAction)
	require.Len(t, ar.created, 1)
	assert.Equal(t, "product.request_changes", ar.created[0].Action)
}

func TestRequestChanges_UpstreamConflict(t *testing.T) {
	mc := &mockProductAdminClient{
		getResult:   sampleProductFull("taken_down"),
		moderateErr: client.ErrProductStateConflict,
	}
	svc := newTestProductAdminSvc(t, mc, &mockAuditRepo{}, &mockProductEventPublisher{})

	err := svc.RequestChanges(context.Background(), testAdminID, "prod-abc", "fix images")

	require.True(t, errors.Is(err, ErrProductStateConflict))
}

// -----------------------------------------------------------------------
// Takedown
// -----------------------------------------------------------------------

func TestTakedown_HappyPath_PublishesTakenDownEvent(t *testing.T) {
	inactive := false
	takenDown := &client.ProductFullItem{
		ID:               "prod-abc",
		ModerationStatus: "taken_down",
		IsActive:         &inactive,
	}
	mc := &mockProductAdminClient{
		getResult:      sampleProductFull("approved"),
		moderateResult: takenDown,
	}
	pub := &mockProductEventPublisher{}
	ar := &mockAuditRepo{}
	svc := newTestProductAdminSvc(t, mc, ar, pub)

	err := svc.Takedown(context.Background(), testAdminID, "prod-abc", "counterfeit goods")

	require.NoError(t, err)
	assert.Equal(t, "takedown", mc.lastModerateAction)

	// Audit log.
	require.Len(t, ar.created, 1)
	assert.Equal(t, "product.takedown", ar.created[0].Action)

	// product.taken_down event emitted.
	require.Len(t, pub.published, 1)
	evt := pub.published[0]
	assert.Equal(t, "product.taken_down", evt.EventType)
	assert.Equal(t, "prod-abc", evt.ProductID)
	assert.Equal(t, "counterfeit goods", evt.Reason)
}

func TestTakedown_UpstreamConflict(t *testing.T) {
	mc := &mockProductAdminClient{
		getResult:   sampleProductFull("taken_down"),
		moderateErr: client.ErrProductStateConflict,
	}
	svc := newTestProductAdminSvc(t, mc, &mockAuditRepo{}, &mockProductEventPublisher{})

	err := svc.Takedown(context.Background(), testAdminID, "prod-abc", "reason")

	require.True(t, errors.Is(err, ErrProductStateConflict))
}

func TestTakedown_PublisherFails_StillSucceeds(t *testing.T) {
	mc := &mockProductAdminClient{
		getResult:      sampleProductFull("approved"),
		moderateResult: sampleProductFull("taken_down"),
	}
	pub := &mockProductEventPublisher{err: errors.New("broker unavailable")}
	svc := newTestProductAdminSvc(t, mc, &mockAuditRepo{}, pub)

	err := svc.Takedown(context.Background(), testAdminID, "prod-abc", "reason")

	require.NoError(t, err, "publisher failure must not propagate")
}

// -----------------------------------------------------------------------
// Feature
// -----------------------------------------------------------------------

func TestFeature_SetFeatured_WritesAuditLog(t *testing.T) {
	notFeatured := sampleProductFull("approved")
	notFeatured.IsFeatured = false
	mc := &mockProductAdminClient{
		getResult:     notFeatured,
		featureResult: sampleProductFull("approved"),
	}
	ar := &mockAuditRepo{}
	svc := newTestProductAdminSvc(t, mc, ar, &mockProductEventPublisher{})

	err := svc.Feature(context.Background(), testAdminID, "prod-abc", true)

	require.NoError(t, err)
	assert.True(t, mc.lastFeatured)
	require.Len(t, ar.created, 1)
	assert.Equal(t, "product.feature", ar.created[0].Action)
}

func TestFeature_Unfeature_WritesUnfeatureAuditLog(t *testing.T) {
	featured := sampleProductFull("approved")
	featured.IsFeatured = true
	mc := &mockProductAdminClient{
		getResult:     featured,
		featureResult: sampleProductFull("approved"),
	}
	ar := &mockAuditRepo{}
	svc := newTestProductAdminSvc(t, mc, ar, &mockProductEventPublisher{})

	err := svc.Feature(context.Background(), testAdminID, "prod-abc", false)

	require.NoError(t, err)
	require.Len(t, ar.created, 1)
	assert.Equal(t, "product.unfeature", ar.created[0].Action)
}

func TestFeature_NoChange_SkipsAuditLog(t *testing.T) {
	alreadyFeatured := sampleProductFull("approved")
	alreadyFeatured.IsFeatured = true
	mc := &mockProductAdminClient{
		getResult:     alreadyFeatured,
		featureResult: alreadyFeatured,
	}
	ar := &mockAuditRepo{}
	svc := newTestProductAdminSvc(t, mc, ar, &mockProductEventPublisher{})

	// Setting featured=true when already featured → audit log skipped.
	err := svc.Feature(context.Background(), testAdminID, "prod-abc", true)

	require.NoError(t, err)
	assert.Empty(t, ar.created, "audit log must be skipped when flag is unchanged")
}

func TestFeature_UpstreamError(t *testing.T) {
	mc := &mockProductAdminClient{
		getResult:  sampleProductFull("approved"),
		featureErr: errors.New("upstream failure"),
	}
	svc := newTestProductAdminSvc(t, mc, &mockAuditRepo{}, &mockProductEventPublisher{})

	err := svc.Feature(context.Background(), testAdminID, "prod-abc", true)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "feature product upstream")
}

// -----------------------------------------------------------------------
// NoopProductEventPublisher
// -----------------------------------------------------------------------

func TestNoopProductEventPublisher_AlwaysSucceeds(t *testing.T) {
	var pub NoopProductEventPublisher
	err := pub.PublishProductEvent(context.Background(), ProductEvent{
		EventType: "product.taken_down",
		ProductID: "x",
		SchemaVer: 1,
	})
	assert.NoError(t, err)
}

// -----------------------------------------------------------------------
// Helpers: clampLimit / max
// -----------------------------------------------------------------------

func TestClampLimit(t *testing.T) {
	tests := []struct {
		in   int
		want int
	}{
		{0, 20},
		{-5, 20},
		{50, 50},
		{100, 100},
		{101, 100},
		{200, 100},
	}
	for _, tc := range tests {
		assert.Equal(t, tc.want, clampLimit(tc.in), "clampLimit(%d)", tc.in)
	}
}
