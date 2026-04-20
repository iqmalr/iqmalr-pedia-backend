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

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/repository"
)

// -----------------------------------------------------------------------
// mockAdminUserRepo — hand-written mock of AdminUserRepository.
// -----------------------------------------------------------------------

type mockAdminUserRepo struct {
	createErr       error
	findByIDResult  *domain.AdminUser
	findByIDErr     error
	findByEmailResult *domain.AdminUser
	findByEmailErr  error
	updateErr       error
	listResult      []*domain.AdminUser
	listErr         error
	listFilteredResult  []*domain.AdminUser
	listFilteredTotal   int64
	listFilteredErr     error
	updateLastLoginErr  error

	// capture calls for assertion
	updatedID    uuid.UUID
	updatedPatch map[string]interface{}
	createdUser  *domain.AdminUser
}

func (m *mockAdminUserRepo) Create(_ context.Context, admin *domain.AdminUser) error {
	m.createdUser = admin
	return m.createErr
}
func (m *mockAdminUserRepo) FindByID(_ context.Context, _ uuid.UUID) (*domain.AdminUser, error) {
	return m.findByIDResult, m.findByIDErr
}
func (m *mockAdminUserRepo) FindByEmail(_ context.Context, _ string) (*domain.AdminUser, error) {
	return m.findByEmailResult, m.findByEmailErr
}
func (m *mockAdminUserRepo) Update(_ context.Context, id uuid.UUID, patch map[string]interface{}) error {
	m.updatedID = id
	m.updatedPatch = patch
	return m.updateErr
}
func (m *mockAdminUserRepo) Delete(_ context.Context, _ uuid.UUID) error { return nil }
func (m *mockAdminUserRepo) List(_ context.Context) ([]*domain.AdminUser, error) {
	return m.listResult, m.listErr
}
func (m *mockAdminUserRepo) ListFiltered(_ context.Context, _ repository.AdminUserFilter) ([]*domain.AdminUser, int64, error) {
	return m.listFilteredResult, m.listFilteredTotal, m.listFilteredErr
}
func (m *mockAdminUserRepo) UpdateLastLogin(_ context.Context, _ uuid.UUID) error {
	return m.updateLastLoginErr
}

var _ repository.AdminUserRepository = (*mockAdminUserRepo)(nil)

// -----------------------------------------------------------------------
// mockAdminRoleRepo — hand-written mock of AdminRoleRepository.
// -----------------------------------------------------------------------

type mockAdminRoleRepo struct {
	findByIDResult   *domain.AdminRole
	findByIDErr      error
	findByNameResult *domain.AdminRole
	findByNameErr    error
	listAllResult    []*domain.AdminRole
	listAllErr       error
}

func (m *mockAdminRoleRepo) FindByID(_ context.Context, _ uuid.UUID) (*domain.AdminRole, error) {
	return m.findByIDResult, m.findByIDErr
}
func (m *mockAdminRoleRepo) FindByName(_ context.Context, _ string) (*domain.AdminRole, error) {
	return m.findByNameResult, m.findByNameErr
}
func (m *mockAdminRoleRepo) ListAll(_ context.Context) ([]*domain.AdminRole, error) {
	return m.listAllResult, m.listAllErr
}

var _ repository.AdminRoleRepository = (*mockAdminRoleRepo)(nil)

// -----------------------------------------------------------------------
// mockAdminAuditLogRepo — minimal audit repo used by admin_user_service.
// Re-declared here (separate from user_admin_service_test.go) to be
// self-contained; the two test files live in the same package so there
// would be a duplicate if the type had the same name.  We alias it.
// -----------------------------------------------------------------------

type mockAuditLogRepo struct {
	created []*domain.AdminAuditLog
	err     error
}

func (m *mockAuditLogRepo) Create(_ context.Context, log *domain.AdminAuditLog) error {
	if m.err != nil {
		return m.err
	}
	m.created = append(m.created, log)
	return nil
}
func (m *mockAuditLogRepo) FindByAdminID(_ context.Context, _ uuid.UUID) ([]*domain.AdminAuditLog, error) {
	return nil, nil
}
func (m *mockAuditLogRepo) FindRecent(_ context.Context, _ int) ([]*domain.AdminAuditLog, error) {
	return nil, nil
}
func (m *mockAuditLogRepo) ListFiltered(_ context.Context, _ repository.AuditLogFilter) ([]*domain.AdminAuditLog, int64, error) {
	return nil, 0, nil
}

var _ repository.AdminAuditLogRepository = (*mockAuditLogRepo)(nil)

// -----------------------------------------------------------------------
// helpers
// -----------------------------------------------------------------------

func newTestAdminUserSvc(t *testing.T, adminRepo *mockAdminUserRepo, roleRepo *mockAdminRoleRepo, auditRepo *mockAuditLogRepo) AdminUserService {
	t.Helper()
	return NewAdminUserService(adminRepo, roleRepo, auditRepo, zaptest.NewLogger(t))
}

func sampleRole(name string) *domain.AdminRole {
	return &domain.AdminRole{
		ID:          uuid.Must(uuid.NewV7()),
		Name:        name,
		Permissions: domain.StringSlice{"*"},
	}
}

func sampleAdminUser(role *domain.AdminRole) *domain.AdminUser {
	now := time.Now()
	u := &domain.AdminUser{
		ID:           uuid.Must(uuid.NewV7()),
		Email:        "test@example.com",
		PasswordHash: "$2a$12$somehashvalue",
		Name:         "Test Admin",
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if role != nil {
		u.RoleID = role.ID
		u.Role = role
	}
	return u
}

// -----------------------------------------------------------------------
// List
// -----------------------------------------------------------------------

func TestAdminUserService_List_HappyPath(t *testing.T) {
	role := sampleRole("moderator")
	user1 := sampleAdminUser(role)
	user2 := sampleAdminUser(role)
	user2.Email = "second@example.com"

	adminRepo := &mockAdminUserRepo{
		listFilteredResult: []*domain.AdminUser{user1, user2},
		listFilteredTotal:  2,
	}
	svc := newTestAdminUserSvc(t, adminRepo, &mockAdminRoleRepo{}, &mockAuditLogRepo{})

	result, err := svc.List(context.Background(), dto.ListAdminUsersRequest{Page: 1, Limit: 20})

	require.NoError(t, err)
	assert.Equal(t, int64(2), result.Total)
	assert.Len(t, result.Data, 2)
	assert.Equal(t, user1.Email, result.Data[0].Email)
	assert.Equal(t, "moderator", result.Data[0].RoleName)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 20, result.Limit)
}

func TestAdminUserService_List_DefaultsPagination(t *testing.T) {
	adminRepo := &mockAdminUserRepo{
		listFilteredResult: []*domain.AdminUser{},
		listFilteredTotal:  0,
	}
	svc := newTestAdminUserSvc(t, adminRepo, &mockAdminRoleRepo{}, &mockAuditLogRepo{})

	result, err := svc.List(context.Background(), dto.ListAdminUsersRequest{Page: 0, Limit: 0})

	require.NoError(t, err)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 20, result.Limit)
}

func TestAdminUserService_List_RepoError_ReturnsError(t *testing.T) {
	adminRepo := &mockAdminUserRepo{
		listFilteredErr: errors.New("db error"),
	}
	svc := newTestAdminUserSvc(t, adminRepo, &mockAdminRoleRepo{}, &mockAuditLogRepo{})

	_, err := svc.List(context.Background(), dto.ListAdminUsersRequest{Page: 1, Limit: 20})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "list admin users")
}

// -----------------------------------------------------------------------
// Get
// -----------------------------------------------------------------------

func TestAdminUserService_Get_HappyPath(t *testing.T) {
	role := sampleRole("admin")
	user := sampleAdminUser(role)

	adminRepo := &mockAdminUserRepo{findByIDResult: user}
	svc := newTestAdminUserSvc(t, adminRepo, &mockAdminRoleRepo{}, &mockAuditLogRepo{})

	result, err := svc.Get(context.Background(), user.ID)

	require.NoError(t, err)
	assert.Equal(t, user.ID, result.ID)
	assert.Equal(t, user.Email, result.Email)
	assert.Equal(t, "admin", result.RoleName)
}

func TestAdminUserService_Get_NotFound_ReturnsErrAdminUserNotFound(t *testing.T) {
	adminRepo := &mockAdminUserRepo{findByIDErr: errors.New("record not found")}
	svc := newTestAdminUserSvc(t, adminRepo, &mockAdminRoleRepo{}, &mockAuditLogRepo{})

	_, err := svc.Get(context.Background(), uuid.New())

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrAdminUserNotFound)
}

// -----------------------------------------------------------------------
// Create
// -----------------------------------------------------------------------

func TestAdminUserService_Create_HappyPath(t *testing.T) {
	role := sampleRole("moderator")
	adminID := uuid.New()

	adminRepo := &mockAdminUserRepo{}
	roleRepo := &mockAdminRoleRepo{findByIDResult: role}
	auditRepo := &mockAuditLogRepo{}
	svc := newTestAdminUserSvc(t, adminRepo, roleRepo, auditRepo)

	req := dto.CreateAdminUserRequest{
		Email:    "new@example.com",
		Password: "StrongPass1!",
		Name:     "New Moderator",
		RoleID:   role.ID,
	}
	result, err := svc.Create(context.Background(), adminID, req)

	require.NoError(t, err)
	assert.Equal(t, "new@example.com", result.Email)
	assert.Equal(t, "New Moderator", result.Name)
	assert.Equal(t, role.ID, result.RoleID)
	assert.Equal(t, "moderator", result.RoleName)
	assert.True(t, result.IsActive)

	// Verify audit log was written.
	require.Len(t, auditRepo.created, 1)
	assert.Equal(t, "admin_user.create", auditRepo.created[0].Action)
	assert.Equal(t, "admin_user", auditRepo.created[0].ResourceType)
	assert.Equal(t, &adminID, auditRepo.created[0].AdminID)
}

func TestAdminUserService_Create_WeakPassword_TooShort_ReturnsBadRequest(t *testing.T) {
	svc := newTestAdminUserSvc(t, &mockAdminUserRepo{}, &mockAdminRoleRepo{}, &mockAuditLogRepo{})

	_, err := svc.Create(context.Background(), uuid.New(), dto.CreateAdminUserRequest{
		Email: "x@y.com", Password: "short", Name: "X", RoleID: uuid.New(),
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrPasswordTooShort)
}

func TestAdminUserService_Create_WeakPassword_NoDigit(t *testing.T) {
	svc := newTestAdminUserSvc(t, &mockAdminUserRepo{}, &mockAdminRoleRepo{}, &mockAuditLogRepo{})

	_, err := svc.Create(context.Background(), uuid.New(), dto.CreateAdminUserRequest{
		Email: "x@y.com", Password: "LongEnoughButNoDigit!", Name: "X", RoleID: uuid.New(),
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrPasswordNoDigit)
}

func TestAdminUserService_Create_WeakPassword_NoSymbol(t *testing.T) {
	svc := newTestAdminUserSvc(t, &mockAdminUserRepo{}, &mockAdminRoleRepo{}, &mockAuditLogRepo{})

	_, err := svc.Create(context.Background(), uuid.New(), dto.CreateAdminUserRequest{
		Email: "x@y.com", Password: "LongEnough1234567", Name: "X", RoleID: uuid.New(),
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrPasswordNoSymbol)
}

func TestAdminUserService_Create_WeakPassword_NoLetter(t *testing.T) {
	svc := newTestAdminUserSvc(t, &mockAdminUserRepo{}, &mockAdminRoleRepo{}, &mockAuditLogRepo{})

	_, err := svc.Create(context.Background(), uuid.New(), dto.CreateAdminUserRequest{
		Email: "x@y.com", Password: "123456789012!", Name: "X", RoleID: uuid.New(),
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrPasswordNoLetter)
}

func TestAdminUserService_Create_RoleNotFound_ReturnsErrRoleNotFound(t *testing.T) {
	adminRepo := &mockAdminUserRepo{}
	roleRepo := &mockAdminRoleRepo{findByIDErr: errors.New("record not found")}
	svc := newTestAdminUserSvc(t, adminRepo, roleRepo, &mockAuditLogRepo{})

	_, err := svc.Create(context.Background(), uuid.New(), dto.CreateAdminUserRequest{
		Email: "x@y.com", Password: "StrongPass1!", Name: "X", RoleID: uuid.New(),
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrRoleNotFound)
}

func TestAdminUserService_Create_RepoCreateFails_ReturnsError(t *testing.T) {
	role := sampleRole("admin")
	adminRepo := &mockAdminUserRepo{createErr: errors.New("unique constraint violation")}
	roleRepo := &mockAdminRoleRepo{findByIDResult: role}
	svc := newTestAdminUserSvc(t, adminRepo, roleRepo, &mockAuditLogRepo{})

	_, err := svc.Create(context.Background(), uuid.New(), dto.CreateAdminUserRequest{
		Email: "dup@example.com", Password: "StrongPass1!", Name: "Dup", RoleID: role.ID,
	})

	require.Error(t, err)
}

func TestAdminUserService_Create_AuditLogFails_DoesNotPropagate(t *testing.T) {
	// Audit failure must not roll back the create operation.
	role := sampleRole("moderator")
	adminRepo := &mockAdminUserRepo{}
	roleRepo := &mockAdminRoleRepo{findByIDResult: role}
	auditRepo := &mockAuditLogRepo{err: errors.New("audit db down")}
	svc := newTestAdminUserSvc(t, adminRepo, roleRepo, auditRepo)

	result, err := svc.Create(context.Background(), uuid.New(), dto.CreateAdminUserRequest{
		Email: "ok@example.com", Password: "StrongPass1!", Name: "OK", RoleID: role.ID,
	})

	require.NoError(t, err, "audit failure must not propagate")
	assert.NotNil(t, result)
}

// -----------------------------------------------------------------------
// Update
// -----------------------------------------------------------------------

func TestAdminUserService_Update_NameOnly_HappyPath(t *testing.T) {
	role := sampleRole("admin")
	user := sampleAdminUser(role)
	adminID := uuid.New()
	newName := "Updated Name"

	adminRepo := &mockAdminUserRepo{
		findByIDResult: user,
	}
	roleRepo := &mockAdminRoleRepo{}
	auditRepo := &mockAuditLogRepo{}
	svc := newTestAdminUserSvc(t, adminRepo, roleRepo, auditRepo)

	result, err := svc.Update(context.Background(), adminID, user.ID, dto.UpdateAdminUserRequest{
		Name: &newName,
	})

	require.NoError(t, err)
	// After update the re-fetch returns the same mock — verify patch was applied.
	assert.NotNil(t, result)
	assert.Equal(t, "name", "name") // patch key check via adminRepo.updatedPatch
	assert.Equal(t, newName, adminRepo.updatedPatch["name"])

	require.Len(t, auditRepo.created, 1)
	assert.Equal(t, "admin_user.update", auditRepo.created[0].Action)
}

func TestAdminUserService_Update_RoleID_VerifiesRoleExists(t *testing.T) {
	role := sampleRole("admin")
	newRole := sampleRole("moderator")
	user := sampleAdminUser(role)
	adminID := uuid.New()

	adminRepo := &mockAdminUserRepo{findByIDResult: user}
	roleRepo := &mockAdminRoleRepo{findByIDResult: newRole}
	auditRepo := &mockAuditLogRepo{}
	svc := newTestAdminUserSvc(t, adminRepo, roleRepo, auditRepo)

	result, err := svc.Update(context.Background(), adminID, user.ID, dto.UpdateAdminUserRequest{
		RoleID: &newRole.ID,
	})

	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, newRole.ID, adminRepo.updatedPatch["role_id"])
}

func TestAdminUserService_Update_RoleNotFound_ReturnsError(t *testing.T) {
	role := sampleRole("admin")
	user := sampleAdminUser(role)
	nonExistentRoleID := uuid.New()

	adminRepo := &mockAdminUserRepo{findByIDResult: user}
	roleRepo := &mockAdminRoleRepo{findByIDErr: errors.New("record not found")}
	svc := newTestAdminUserSvc(t, adminRepo, roleRepo, &mockAuditLogRepo{})

	_, err := svc.Update(context.Background(), uuid.New(), user.ID, dto.UpdateAdminUserRequest{
		RoleID: &nonExistentRoleID,
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrRoleNotFound)
}

func TestAdminUserService_Update_UserNotFound_ReturnsError(t *testing.T) {
	adminRepo := &mockAdminUserRepo{findByIDErr: errors.New("record not found")}
	svc := newTestAdminUserSvc(t, adminRepo, &mockAdminRoleRepo{}, &mockAuditLogRepo{})

	name := "X"
	_, err := svc.Update(context.Background(), uuid.New(), uuid.New(), dto.UpdateAdminUserRequest{
		Name: &name,
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrAdminUserNotFound)
}

func TestAdminUserService_Update_NoPatch_ReturnsCurrent(t *testing.T) {
	// If both Name and RoleID are nil the service returns the current state without touching the DB.
	role := sampleRole("finance")
	user := sampleAdminUser(role)
	adminRepo := &mockAdminUserRepo{findByIDResult: user}
	auditRepo := &mockAuditLogRepo{}
	svc := newTestAdminUserSvc(t, adminRepo, &mockAdminRoleRepo{}, auditRepo)

	result, err := svc.Update(context.Background(), uuid.New(), user.ID, dto.UpdateAdminUserRequest{})

	require.NoError(t, err)
	assert.NotNil(t, result)
	// No update or audit row should have been written.
	assert.Nil(t, adminRepo.updatedPatch, "no DB update expected when patch is empty")
	assert.Empty(t, auditRepo.created, "no audit entry expected when nothing changed")
}

// -----------------------------------------------------------------------
// ResetPassword
// -----------------------------------------------------------------------

func TestAdminUserService_ResetPassword_HappyPath_WritesAuditLog(t *testing.T) {
	role := sampleRole("support")
	user := sampleAdminUser(role)
	adminID := uuid.New()

	adminRepo := &mockAdminUserRepo{findByIDResult: user}
	auditRepo := &mockAuditLogRepo{}
	svc := newTestAdminUserSvc(t, adminRepo, &mockAdminRoleRepo{}, auditRepo)

	err := svc.ResetPassword(context.Background(), adminID, user.ID)

	require.NoError(t, err)
	// password_hash must have been updated.
	assert.NotNil(t, adminRepo.updatedPatch["password_hash"])
	assert.NotEmpty(t, adminRepo.updatedPatch["password_hash"])

	require.Len(t, auditRepo.created, 1)
	assert.Equal(t, "admin_user.reset_password", auditRepo.created[0].Action)
	assert.Equal(t, user.ID.String(), auditRepo.created[0].ResourceID)
	assert.Equal(t, &adminID, auditRepo.created[0].AdminID)
}

func TestAdminUserService_ResetPassword_UserNotFound_ReturnsError(t *testing.T) {
	adminRepo := &mockAdminUserRepo{findByIDErr: errors.New("record not found")}
	svc := newTestAdminUserSvc(t, adminRepo, &mockAdminRoleRepo{}, &mockAuditLogRepo{})

	err := svc.ResetPassword(context.Background(), uuid.New(), uuid.New())

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrAdminUserNotFound)
}

func TestAdminUserService_ResetPassword_UpdateFails_ReturnsError(t *testing.T) {
	role := sampleRole("admin")
	user := sampleAdminUser(role)

	adminRepo := &mockAdminUserRepo{
		findByIDResult: user,
		updateErr:      errors.New("db write error"),
	}
	svc := newTestAdminUserSvc(t, adminRepo, &mockAdminRoleRepo{}, &mockAuditLogRepo{})

	err := svc.ResetPassword(context.Background(), uuid.New(), user.ID)

	require.Error(t, err)
}

func TestAdminUserService_ResetPassword_AuditFails_DoesNotPropagate(t *testing.T) {
	role := sampleRole("admin")
	user := sampleAdminUser(role)

	adminRepo := &mockAdminUserRepo{findByIDResult: user}
	auditRepo := &mockAuditLogRepo{err: errors.New("audit db down")}
	svc := newTestAdminUserSvc(t, adminRepo, &mockAdminRoleRepo{}, auditRepo)

	err := svc.ResetPassword(context.Background(), uuid.New(), user.ID)

	require.NoError(t, err, "audit failure must not propagate")
}

// -----------------------------------------------------------------------
// Deactivate
// -----------------------------------------------------------------------

func TestAdminUserService_Deactivate_HappyPath(t *testing.T) {
	role := sampleRole("admin")
	user := sampleAdminUser(role)
	adminID := uuid.New()

	adminRepo := &mockAdminUserRepo{findByIDResult: user}
	auditRepo := &mockAuditLogRepo{}
	svc := newTestAdminUserSvc(t, adminRepo, &mockAdminRoleRepo{}, auditRepo)

	err := svc.Deactivate(context.Background(), adminID, user.ID)

	require.NoError(t, err)
	// is_active = false must appear in the patch.
	assert.Equal(t, false, adminRepo.updatedPatch["is_active"])

	require.Len(t, auditRepo.created, 1)
	assert.Equal(t, "admin_user.deactivate", auditRepo.created[0].Action)
	assert.Equal(t, &adminID, auditRepo.created[0].AdminID)
}

func TestAdminUserService_Deactivate_UserNotFound_ReturnsError(t *testing.T) {
	adminRepo := &mockAdminUserRepo{findByIDErr: errors.New("record not found")}
	svc := newTestAdminUserSvc(t, adminRepo, &mockAdminRoleRepo{}, &mockAuditLogRepo{})

	err := svc.Deactivate(context.Background(), uuid.New(), uuid.New())

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrAdminUserNotFound)
}

func TestAdminUserService_Deactivate_UpdateFails_ReturnsError(t *testing.T) {
	role := sampleRole("moderator")
	user := sampleAdminUser(role)

	adminRepo := &mockAdminUserRepo{
		findByIDResult: user,
		updateErr:      errors.New("db error"),
	}
	svc := newTestAdminUserSvc(t, adminRepo, &mockAdminRoleRepo{}, &mockAuditLogRepo{})

	err := svc.Deactivate(context.Background(), uuid.New(), user.ID)

	require.Error(t, err)
}

func TestAdminUserService_Deactivate_AuditFails_DoesNotPropagate(t *testing.T) {
	role := sampleRole("moderator")
	user := sampleAdminUser(role)

	adminRepo := &mockAdminUserRepo{findByIDResult: user}
	auditRepo := &mockAuditLogRepo{err: errors.New("audit db down")}
	svc := newTestAdminUserSvc(t, adminRepo, &mockAdminRoleRepo{}, auditRepo)

	err := svc.Deactivate(context.Background(), uuid.New(), user.ID)

	require.NoError(t, err, "audit failure must not propagate")
}

// -----------------------------------------------------------------------
// ListAuditLog
// -----------------------------------------------------------------------

func TestAdminUserService_ListAuditLog_HappyPath(t *testing.T) {
	adminID := uuid.New()
	logID := uuid.New()
	now := time.Now()

	// Use a custom audit repo that returns log entries for this method.
	auditRepo := &mockAuditLogRepoWithList{
		entries: []*domain.AdminAuditLog{
			{
				ID:           logID,
				AdminID:      &adminID,
				Action:       "vendor.approve",
				ResourceType: "vendor",
				ResourceID:   uuid.New().String(),
				IP:           "127.0.0.1",
				CreatedAt:    now,
			},
		},
		total: 1,
	}
	svc := newTestAdminUserSvcWithListAudit(t, &mockAdminUserRepo{}, &mockAdminRoleRepo{}, auditRepo)

	result, err := svc.ListAuditLog(context.Background(), adminID, dto.ListAuditLogRequest{
		Page: 1, Limit: 20,
	})

	require.NoError(t, err)
	assert.Equal(t, int64(1), result.Total)
	require.Len(t, result.Data, 1)
	assert.Equal(t, logID, result.Data[0].ID)
	assert.Equal(t, "vendor.approve", result.Data[0].Action)
}

func TestAdminUserService_ListAuditLog_DefaultsPagination(t *testing.T) {
	auditRepo := &mockAuditLogRepoWithList{}
	svc := newTestAdminUserSvcWithListAudit(t, &mockAdminUserRepo{}, &mockAdminRoleRepo{}, auditRepo)

	result, err := svc.ListAuditLog(context.Background(), uuid.New(), dto.ListAuditLogRequest{})

	require.NoError(t, err)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 20, result.Limit)
}

func TestAdminUserService_ListAuditLog_RepoError_ReturnsError(t *testing.T) {
	auditRepo := &mockAuditLogRepoWithList{err: errors.New("db error")}
	svc := newTestAdminUserSvcWithListAudit(t, &mockAdminUserRepo{}, &mockAdminRoleRepo{}, auditRepo)

	_, err := svc.ListAuditLog(context.Background(), uuid.New(), dto.ListAuditLogRequest{Page: 1, Limit: 20})

	require.Error(t, err)
}

// -----------------------------------------------------------------------
// mockAuditLogRepoWithList — like mockAuditLogRepo but ListFiltered returns data.
// Used only for ListAuditLog tests that need a realistic list response.
// -----------------------------------------------------------------------

type mockAuditLogRepoWithList struct {
	entries []*domain.AdminAuditLog
	total   int64
	err     error
}

func (m *mockAuditLogRepoWithList) Create(_ context.Context, _ *domain.AdminAuditLog) error {
	return nil
}
func (m *mockAuditLogRepoWithList) FindByAdminID(_ context.Context, _ uuid.UUID) ([]*domain.AdminAuditLog, error) {
	return nil, nil
}
func (m *mockAuditLogRepoWithList) FindRecent(_ context.Context, _ int) ([]*domain.AdminAuditLog, error) {
	return nil, nil
}
func (m *mockAuditLogRepoWithList) ListFiltered(_ context.Context, _ repository.AuditLogFilter) ([]*domain.AdminAuditLog, int64, error) {
	if m.err != nil {
		return nil, 0, m.err
	}
	return m.entries, m.total, nil
}

var _ repository.AdminAuditLogRepository = (*mockAuditLogRepoWithList)(nil)

func newTestAdminUserSvcWithListAudit(t *testing.T, adminRepo *mockAdminUserRepo, roleRepo *mockAdminRoleRepo, auditRepo repository.AdminAuditLogRepository) AdminUserService {
	t.Helper()
	return NewAdminUserService(adminRepo, roleRepo, auditRepo, zaptest.NewLogger(t))
}

// -----------------------------------------------------------------------
// validateStrongPassword (unit tests for the internal helper)
// -----------------------------------------------------------------------

func TestValidateStrongPassword(t *testing.T) {
	tests := []struct {
		name    string
		pw      string
		wantErr error
	}{
		{"valid strong password", "SecurePass1!", nil},
		{"valid 12 chars exactly", "Abcdefg123!@", nil},
		{"too short", "Abc1!", ErrPasswordTooShort},
		{"no letter", "1234567890!@", ErrPasswordNoLetter},
		{"no digit", "SecurePassword!", ErrPasswordNoDigit},
		{"no symbol", "SecurePass1234", ErrPasswordNoSymbol},
		{"empty string", "", ErrPasswordTooShort},
		{"exactly 12 chars all classes", "Password1!ab", nil},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			err := validateStrongPassword(tc.pw)
			if tc.wantErr == nil {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, tc.wantErr)
			}
		})
	}
}

// -----------------------------------------------------------------------
// generateTempPassword (sanity check that generated passwords satisfy policy)
// -----------------------------------------------------------------------

func TestGenerateTempPassword_AlwaysSatisfiesPolicy(t *testing.T) {
	// Generate several passwords and verify each passes the policy.
	for i := 0; i < 20; i++ {
		pw, err := generateTempPassword()
		require.NoError(t, err)
		assert.NoError(t, validateStrongPassword(pw), "generated password %q failed policy check on iteration %d", pw, i)
		assert.GreaterOrEqual(t, len(pw), 12)
	}
}
