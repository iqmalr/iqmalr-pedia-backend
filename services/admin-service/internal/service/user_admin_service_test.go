package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/repository"
)

// -----------------------------------------------------------------------
// mockUserAdminClient — hand-written mock of client.UserAdminClient.
// -----------------------------------------------------------------------

type mockUserAdminClient struct {
	listUsersResult       *client.UserListResult
	listUsersErr          error
	getUserFullResult     *client.UserFullDTO
	getUserFullErr        error
	banUserErr            error
	unbanUserErr          error
	updateUserErr         error
	orderCounts           map[string]int64
	orderCountsErr        error
}

func (m *mockUserAdminClient) ListUsers(_ context.Context, _ client.UserListParams) (*client.UserListResult, error) {
	return m.listUsersResult, m.listUsersErr
}
func (m *mockUserAdminClient) GetUserFull(_ context.Context, _ string) (*client.UserFullDTO, error) {
	return m.getUserFullResult, m.getUserFullErr
}
func (m *mockUserAdminClient) BanUser(_ context.Context, _, _ string) error {
	return m.banUserErr
}
func (m *mockUserAdminClient) UnbanUser(_ context.Context, _ string) error {
	return m.unbanUserErr
}
func (m *mockUserAdminClient) UpdateUser(_ context.Context, _ string, _ map[string]any) error {
	return m.updateUserErr
}
func (m *mockUserAdminClient) GetOrderCountsByUser(_ context.Context, _ []string) (map[string]int64, error) {
	return m.orderCounts, m.orderCountsErr
}

// compile-time assertion
var _ client.UserAdminClient = (*mockUserAdminClient)(nil)

// -----------------------------------------------------------------------
// mockAuditRepo — minimal AdminAuditLogRepository for audit-write testing.
// -----------------------------------------------------------------------

type mockAuditRepo struct {
	created []*domain.AdminAuditLog
	err     error
}

func (m *mockAuditRepo) Create(_ context.Context, log *domain.AdminAuditLog) error {
	if m.err != nil {
		return m.err
	}
	m.created = append(m.created, log)
	return nil
}
func (m *mockAuditRepo) FindByAdminID(_ context.Context, _ uuid.UUID) ([]*domain.AdminAuditLog, error) {
	return nil, nil
}
func (m *mockAuditRepo) FindRecent(_ context.Context, _ int) ([]*domain.AdminAuditLog, error) {
	return nil, nil
}
func (m *mockAuditRepo) ListFiltered(_ context.Context, _ repository.AuditLogFilter) ([]*domain.AdminAuditLog, int64, error) {
	return nil, 0, nil
}

// compile-time assertion
var _ repository.AdminAuditLogRepository = (*mockAuditRepo)(nil)

// newTestSvc builds a UserAdminService backed by test doubles.
func newTestUserAdminSvc(t *testing.T, mc *mockUserAdminClient, ar *mockAuditRepo) UserAdminService {
	t.Helper()
	log := zaptest.NewLogger(t)
	return &userAdminService{
		internalClient: mc,
		auditRepo:      ar,
		log:            log,
	}
}

// strPtr is a convenience helper to get a *string.
func strPtr(s string) *string { return &s }

// -----------------------------------------------------------------------
// ListUsers
// -----------------------------------------------------------------------

func TestListUsers_HappyPath(t *testing.T) {
	name := "Alice"
	email := "alice@example.com"
	mc := &mockUserAdminClient{
		listUsersResult: &client.UserListResult{
			Data: []client.UserListItem{
				{ID: "uid-1", Name: &name, Email: &email, Role: "buyer", Status: "active", RegisteredAt: "2026-01-01T00:00:00Z"},
			},
			Pagination: client.UserListPagination{Page: 1, Limit: 20, Total: 1, TotalPages: 1},
		},
		orderCounts: map[string]int64{"uid-1": 5},
	}
	svc := newTestUserAdminSvc(t, mc, &mockAuditRepo{})

	result, err := svc.ListUsers(context.Background(), dto.ListUsersRequest{Page: 1, Limit: 20})

	require.NoError(t, err)
	require.Len(t, result.Data, 1)
	assert.Equal(t, "uid-1", result.Data[0].ID)
	assert.Equal(t, int64(5), result.Data[0].OrderCount)
	assert.Equal(t, int64(1), result.Pagination.Total)
}

func TestListUsers_OrderCountUpstreamFails_ReturnsZeroCount(t *testing.T) {
	// When GetOrderCountsByUser fails, the list should still be returned with order_count=0.
	name := "Bob"
	mc := &mockUserAdminClient{
		listUsersResult: &client.UserListResult{
			Data: []client.UserListItem{
				{ID: "uid-2", Name: &name, Role: "seller", Status: "active", RegisteredAt: "2026-02-01T00:00:00Z"},
			},
			Pagination: client.UserListPagination{Page: 1, Limit: 20, Total: 1, TotalPages: 1},
		},
		orderCountsErr: errors.New("tx-svc down"),
	}
	svc := newTestUserAdminSvc(t, mc, &mockAuditRepo{})

	result, err := svc.ListUsers(context.Background(), dto.ListUsersRequest{Page: 1, Limit: 20})

	require.NoError(t, err, "order count failure must not propagate as error")
	require.Len(t, result.Data, 1)
	assert.Equal(t, int64(0), result.Data[0].OrderCount, "order_count must be 0 on degraded path")
}

func TestListUsers_UserServiceFails_ReturnsError(t *testing.T) {
	mc := &mockUserAdminClient{
		listUsersErr: errors.New("user-svc unavailable"),
	}
	svc := newTestUserAdminSvc(t, mc, &mockAuditRepo{})

	_, err := svc.ListUsers(context.Background(), dto.ListUsersRequest{Page: 1, Limit: 20})

	require.Error(t, err)
}

func TestListUsers_EmptyResult_NoPanicOnOrderCount(t *testing.T) {
	mc := &mockUserAdminClient{
		listUsersResult: &client.UserListResult{
			Data:       []client.UserListItem{},
			Pagination: client.UserListPagination{Page: 1, Limit: 20, Total: 0, TotalPages: 1},
		},
	}
	svc := newTestUserAdminSvc(t, mc, &mockAuditRepo{})

	result, err := svc.ListUsers(context.Background(), dto.ListUsersRequest{Page: 1, Limit: 20})

	require.NoError(t, err)
	assert.Empty(t, result.Data)
	assert.Equal(t, int64(0), result.Pagination.Total)
}

// -----------------------------------------------------------------------
// GetUser
// -----------------------------------------------------------------------

func TestGetUser_HappyPath(t *testing.T) {
	name := "Carol"
	email := "carol@example.com"
	mc := &mockUserAdminClient{
		getUserFullResult: &client.UserFullDTO{
			ID:     "uid-3",
			Name:   &name,
			Email:  &email,
			Role:   "buyer",
			Status: "active",
		},
	}
	svc := newTestUserAdminSvc(t, mc, &mockAuditRepo{})

	full, err := svc.GetUser(context.Background(), "uid-3")

	require.NoError(t, err)
	assert.Equal(t, "uid-3", full.ID)
	assert.Equal(t, "buyer", full.Role)
}

func TestGetUser_NotFound_PropagatesError(t *testing.T) {
	mc := &mockUserAdminClient{
		getUserFullErr: errors.New("GET /internal/users/uid-x/full: status 404: user not found"),
	}
	svc := newTestUserAdminSvc(t, mc, &mockAuditRepo{})

	_, err := svc.GetUser(context.Background(), "uid-x")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "status 404")
}

// -----------------------------------------------------------------------
// BanUser
// -----------------------------------------------------------------------

func TestBanUser_HappyPath_WritesAuditLog(t *testing.T) {
	status := "active"
	mc := &mockUserAdminClient{
		getUserFullResult: &client.UserFullDTO{ID: "uid-4", Role: "buyer", Status: status},
	}
	ar := &mockAuditRepo{}
	svc := newTestUserAdminSvc(t, mc, ar)
	adminID := uuid.New()

	err := svc.BanUser(context.Background(), adminID, "uid-4", "spam activity")

	require.NoError(t, err)
	require.Len(t, ar.created, 1)
	assert.Equal(t, "user.ban", ar.created[0].Action)
	assert.Equal(t, "uid-4", ar.created[0].ResourceID)
	assert.Equal(t, &adminID, ar.created[0].AdminID)

	// Verify payload diff contains status change.
	payload := ar.created[0].Payload
	require.NotNil(t, payload)
	statusDiff, ok := payload["status"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "active", statusDiff["before"])
	assert.Equal(t, "banned", statusDiff["after"])
}

func TestBanUser_FetchBeforeStateFails_ReturnsError(t *testing.T) {
	mc := &mockUserAdminClient{
		getUserFullErr: errors.New("user-svc down"),
	}
	svc := newTestUserAdminSvc(t, mc, &mockAuditRepo{})

	err := svc.BanUser(context.Background(), uuid.New(), "uid-5", "fraud")

	require.Error(t, err)
}

func TestBanUser_BanUpstreamFails_ReturnsError(t *testing.T) {
	status := "active"
	mc := &mockUserAdminClient{
		getUserFullResult: &client.UserFullDTO{ID: "uid-6", Role: "buyer", Status: status},
		banUserErr:        errors.New("user-svc: ban failed"),
	}
	ar := &mockAuditRepo{}
	svc := newTestUserAdminSvc(t, mc, ar)

	err := svc.BanUser(context.Background(), uuid.New(), "uid-6", "spam")

	require.Error(t, err)
	assert.Empty(t, ar.created, "audit log must NOT be written when upstream ban fails")
}

func TestBanUser_AuditRepoFails_DoesNotPropagateError(t *testing.T) {
	// Audit log failure must not roll back the ban operation.
	status := "active"
	mc := &mockUserAdminClient{
		getUserFullResult: &client.UserFullDTO{ID: "uid-7", Role: "buyer", Status: status},
	}
	ar := &mockAuditRepo{err: errors.New("db write error")}
	svc := newTestUserAdminSvc(t, mc, ar)

	err := svc.BanUser(context.Background(), uuid.New(), "uid-7", "spam")

	require.NoError(t, err, "audit repo failure must not propagate as service error")
}

// -----------------------------------------------------------------------
// UnbanUser
// -----------------------------------------------------------------------

func TestUnbanUser_HappyPath_WritesAuditLog(t *testing.T) {
	mc := &mockUserAdminClient{}
	ar := &mockAuditRepo{}
	svc := newTestUserAdminSvc(t, mc, ar)
	adminID := uuid.New()

	err := svc.UnbanUser(context.Background(), adminID, "uid-8")

	require.NoError(t, err)
	require.Len(t, ar.created, 1)
	assert.Equal(t, "user.unban", ar.created[0].Action)
	assert.Equal(t, "uid-8", ar.created[0].ResourceID)
}

func TestUnbanUser_UpstreamFails_ReturnsError(t *testing.T) {
	mc := &mockUserAdminClient{
		unbanUserErr: errors.New("status 404: user not found"),
	}
	svc := newTestUserAdminSvc(t, mc, &mockAuditRepo{})

	err := svc.UnbanUser(context.Background(), uuid.New(), "uid-9")

	require.Error(t, err)
}

// -----------------------------------------------------------------------
// UpdateUser
// -----------------------------------------------------------------------

func TestUpdateUser_HappyPath_RecordsOnlyChangedFields(t *testing.T) {
	oldName := "Dave"
	mc := &mockUserAdminClient{
		getUserFullResult: &client.UserFullDTO{
			ID:   "uid-10",
			Name: &oldName,
			Role: "buyer",
		},
	}
	ar := &mockAuditRepo{}
	svc := newTestUserAdminSvc(t, mc, ar)
	adminID := uuid.New()
	newName := "David"
	req := dto.UpdateUserRequest{Name: &newName} // only name changes

	err := svc.UpdateUser(context.Background(), adminID, "uid-10", req)

	require.NoError(t, err)
	require.Len(t, ar.created, 1)
	assert.Equal(t, "user.update", ar.created[0].Action)

	// Payload must contain name diff only (phone and role were not in request).
	payload := ar.created[0].Payload
	require.NotNil(t, payload)
	nameDiff, ok := payload["name"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "Dave", nameDiff["before"])
	assert.Equal(t, "David", nameDiff["after"])
	_, hasPhone := payload["phone"]
	assert.False(t, hasPhone, "phone must not appear in diff when not in request")
}

func TestUpdateUser_NoEffectiveChange_SkipsAuditLog(t *testing.T) {
	// Sending the same name that's already stored → diff is empty → no audit row.
	sameName := "Eve"
	mc := &mockUserAdminClient{
		getUserFullResult: &client.UserFullDTO{
			ID:   "uid-11",
			Name: &sameName,
			Role: "buyer",
		},
	}
	ar := &mockAuditRepo{}
	svc := newTestUserAdminSvc(t, mc, ar)

	req := dto.UpdateUserRequest{Name: &sameName}
	err := svc.UpdateUser(context.Background(), uuid.New(), "uid-11", req)

	require.NoError(t, err)
	assert.Empty(t, ar.created, "no audit row must be written when no field actually changed")
}

func TestUpdateUser_FetchBeforeStateFails_ReturnsError(t *testing.T) {
	mc := &mockUserAdminClient{
		getUserFullErr: errors.New("user-svc down"),
	}
	svc := newTestUserAdminSvc(t, mc, &mockAuditRepo{})
	newName := "Frank"

	err := svc.UpdateUser(context.Background(), uuid.New(), "uid-12", dto.UpdateUserRequest{Name: &newName})

	require.Error(t, err)
}

func TestUpdateUser_UpstreamUpdateFails_ReturnsError(t *testing.T) {
	name := "Grace"
	mc := &mockUserAdminClient{
		getUserFullResult: &client.UserFullDTO{ID: "uid-13", Name: &name, Role: "buyer"},
		updateUserErr:     errors.New("user-svc: update failed"),
	}
	ar := &mockAuditRepo{}
	svc := newTestUserAdminSvc(t, mc, ar)
	newName := "Gracie"

	err := svc.UpdateUser(context.Background(), uuid.New(), "uid-13", dto.UpdateUserRequest{Name: &newName})

	require.Error(t, err)
	assert.Empty(t, ar.created, "audit log must NOT be written when upstream update fails")
}
