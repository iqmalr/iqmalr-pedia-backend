package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia/admin-service/pkg/middleware"
)

// -----------------------------------------------------------------------
// mockAdminUserService — hand-written mock of service.AdminUserService.
// -----------------------------------------------------------------------

type mockAdminUserService struct {
	listResult         *dto.ListAdminUsersResponse
	listErr            error
	getResult          *dto.AdminUserResponse
	getErr             error
	createResult       *dto.AdminUserResponse
	createErr          error
	updateResult       *dto.AdminUserResponse
	updateErr          error
	resetPasswordErr   error
	deactivateErr      error
	auditLogResult     *dto.ListAuditLogResponse
	auditLogErr        error
}

func (m *mockAdminUserService) List(_ context.Context, _ dto.ListAdminUsersRequest) (*dto.ListAdminUsersResponse, error) {
	return m.listResult, m.listErr
}
func (m *mockAdminUserService) Get(_ context.Context, _ uuid.UUID) (*dto.AdminUserResponse, error) {
	return m.getResult, m.getErr
}
func (m *mockAdminUserService) Create(_ context.Context, _ uuid.UUID, _ dto.CreateAdminUserRequest) (*dto.AdminUserResponse, error) {
	return m.createResult, m.createErr
}
func (m *mockAdminUserService) Update(_ context.Context, _ uuid.UUID, _ uuid.UUID, _ dto.UpdateAdminUserRequest) (*dto.AdminUserResponse, error) {
	return m.updateResult, m.updateErr
}
func (m *mockAdminUserService) ResetPassword(_ context.Context, _ uuid.UUID, _ uuid.UUID) error {
	return m.resetPasswordErr
}
func (m *mockAdminUserService) Deactivate(_ context.Context, _ uuid.UUID, _ uuid.UUID) error {
	return m.deactivateErr
}
func (m *mockAdminUserService) ListAuditLog(_ context.Context, _ uuid.UUID, _ dto.ListAuditLogRequest) (*dto.ListAuditLogResponse, error) {
	return m.auditLogResult, m.auditLogErr
}

var _ service.AdminUserService = (*mockAdminUserService)(nil)

// -----------------------------------------------------------------------
// test router helpers
// -----------------------------------------------------------------------

// adminUserRouter builds a minimal gin engine with admin context injected and
// all AdminUserHandler routes registered.
func adminUserRouter(svc *mockAdminUserService) *gin.Engine {
	h := NewAdminUserHandler(svc)
	r := gin.New()

	// Inject super_admin context so RequireAdmin is satisfied in handler tests.
	injectCtx := func(c *gin.Context) {
		c.Set(middleware.CtxAdminID, uuid.New())
		c.Set(middleware.CtxAdminRole, "super_admin")
		c.Set(middleware.CtxAdminPermissions, []string{"*"})
	}

	r.GET("/admin-users", injectCtx, h.ListAdminUsers)
	r.POST("/admin-users", injectCtx, h.CreateAdminUser)
	r.GET("/admin-users/:id", injectCtx, h.GetAdminUser)
	r.PUT("/admin-users/:id", injectCtx, h.UpdateAdminUser)
	r.POST("/admin-users/:id/reset-password", injectCtx, h.ResetPassword)
	r.POST("/admin-users/:id/deactivate", injectCtx, h.DeactivateAdminUser)
	r.GET("/admin-users/:id/audit-log", injectCtx, h.GetAuditLog)
	return r
}

func doRequest(r *gin.Engine, method, path string, body interface{}) *httptest.ResponseRecorder {
	var bodyBytes []byte
	if body != nil {
		b, _ := json.Marshal(body)
		bodyBytes = b
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(bodyBytes))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func newAdminUserID() string { return uuid.New().String() }

// -----------------------------------------------------------------------
// ListAdminUsers
// -----------------------------------------------------------------------

func TestListAdminUsers_HappyPath_Returns200(t *testing.T) {
	id := uuid.New()
	roleID := uuid.New()
	svc := &mockAdminUserService{
		listResult: &dto.ListAdminUsersResponse{
			Data: []dto.AdminUserResponse{
				{ID: id, Email: "mod@example.com", Name: "Mod", IsActive: true, RoleID: roleID, RoleName: "moderator"},
			},
			Total: 1, Page: 1, Limit: 20,
		},
	}
	r := adminUserRouter(svc)

	w := doRequest(r, http.MethodGet, "/admin-users?page=1&limit=20", nil)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "admin users retrieved")
	assert.Contains(t, w.Body.String(), "mod@example.com")
}

func TestListAdminUsers_ServiceError_Returns500(t *testing.T) {
	svc := &mockAdminUserService{listErr: errors.New("db down")}
	r := adminUserRouter(svc)

	w := doRequest(r, http.MethodGet, "/admin-users", nil)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "INTERNAL_ERROR")
}

// -----------------------------------------------------------------------
// GetAdminUser
// -----------------------------------------------------------------------

func TestGetAdminUser_HappyPath_Returns200(t *testing.T) {
	id := uuid.New()
	roleID := uuid.New()
	svc := &mockAdminUserService{
		getResult: &dto.AdminUserResponse{
			ID: id, Email: "user@example.com", Name: "User", IsActive: true,
			RoleID: roleID, RoleName: "admin",
		},
	}
	r := adminUserRouter(svc)

	w := doRequest(r, http.MethodGet, "/admin-users/"+id.String(), nil)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "admin user retrieved")
	assert.Contains(t, w.Body.String(), id.String())
}

func TestGetAdminUser_NotFound_Returns404(t *testing.T) {
	svc := &mockAdminUserService{getErr: service.ErrAdminUserNotFound}
	r := adminUserRouter(svc)

	w := doRequest(r, http.MethodGet, "/admin-users/"+newAdminUserID(), nil)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Contains(t, w.Body.String(), "NOT_FOUND")
}

func TestGetAdminUser_InvalidUUID_Returns400(t *testing.T) {
	svc := &mockAdminUserService{}
	r := adminUserRouter(svc)

	w := doRequest(r, http.MethodGet, "/admin-users/not-a-uuid", nil)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "VALIDATION_ERROR")
}

func TestGetAdminUser_ServiceError_Returns500(t *testing.T) {
	svc := &mockAdminUserService{getErr: errors.New("unexpected db error")}
	r := adminUserRouter(svc)

	w := doRequest(r, http.MethodGet, "/admin-users/"+newAdminUserID(), nil)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// -----------------------------------------------------------------------
// CreateAdminUser
// -----------------------------------------------------------------------

func TestCreateAdminUser_HappyPath_Returns201(t *testing.T) {
	createdID := uuid.New()
	roleID := uuid.New()
	svc := &mockAdminUserService{
		createResult: &dto.AdminUserResponse{
			ID: createdID, Email: "new@example.com", Name: "New Admin",
			IsActive: true, RoleID: roleID, RoleName: "moderator",
		},
	}
	r := adminUserRouter(svc)

	body := map[string]any{
		"email":    "new@example.com",
		"password": "StrongPass1!",
		"name":     "New Admin",
		"role_id":  roleID.String(),
	}
	w := doRequest(r, http.MethodPost, "/admin-users", body)

	require.Equal(t, http.StatusCreated, w.Code)
	assert.Contains(t, w.Body.String(), "admin user created")
	assert.Contains(t, w.Body.String(), createdID.String())
}

func TestCreateAdminUser_MissingEmail_Returns400(t *testing.T) {
	svc := &mockAdminUserService{}
	r := adminUserRouter(svc)

	body := map[string]any{
		"password": "StrongPass1!",
		"name":     "Missing Email",
		"role_id":  uuid.New().String(),
	}
	w := doRequest(r, http.MethodPost, "/admin-users", body)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "VALIDATION_ERROR")
}

func TestCreateAdminUser_MissingPassword_Returns400(t *testing.T) {
	svc := &mockAdminUserService{}
	r := adminUserRouter(svc)

	body := map[string]any{
		"email":   "ok@example.com",
		"name":    "Missing PW",
		"role_id": uuid.New().String(),
	}
	w := doRequest(r, http.MethodPost, "/admin-users", body)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateAdminUser_WeakPassword_Returns400(t *testing.T) {
	svc := &mockAdminUserService{createErr: service.ErrPasswordTooShort}
	r := adminUserRouter(svc)

	body := map[string]any{
		"email":    "ok@example.com",
		"password": "weak",
		"name":     "User",
		"role_id":  uuid.New().String(),
	}
	w := doRequest(r, http.MethodPost, "/admin-users", body)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "VALIDATION_ERROR")
}

func TestCreateAdminUser_WeakPasswordNoDigit_Returns400(t *testing.T) {
	svc := &mockAdminUserService{createErr: service.ErrPasswordNoDigit}
	r := adminUserRouter(svc)

	body := map[string]any{
		"email": "ok@example.com", "password": "LongButNoDigit!", "name": "U", "role_id": uuid.New().String(),
	}
	w := doRequest(r, http.MethodPost, "/admin-users", body)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateAdminUser_WeakPasswordNoSymbol_Returns400(t *testing.T) {
	svc := &mockAdminUserService{createErr: service.ErrPasswordNoSymbol}
	r := adminUserRouter(svc)

	body := map[string]any{
		"email": "ok@example.com", "password": "LongButNoSymbol1", "name": "U", "role_id": uuid.New().String(),
	}
	w := doRequest(r, http.MethodPost, "/admin-users", body)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateAdminUser_WeakPasswordNoLetter_Returns400(t *testing.T) {
	svc := &mockAdminUserService{createErr: service.ErrPasswordNoLetter}
	r := adminUserRouter(svc)

	body := map[string]any{
		"email": "ok@example.com", "password": "123456789012!", "name": "U", "role_id": uuid.New().String(),
	}
	w := doRequest(r, http.MethodPost, "/admin-users", body)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateAdminUser_RoleNotFound_Returns400(t *testing.T) {
	svc := &mockAdminUserService{createErr: service.ErrRoleNotFound}
	r := adminUserRouter(svc)

	body := map[string]any{
		"email": "ok@example.com", "password": "StrongPass1!", "name": "U", "role_id": uuid.New().String(),
	}
	w := doRequest(r, http.MethodPost, "/admin-users", body)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "VALIDATION_ERROR")
	assert.Contains(t, w.Body.String(), "role not found")
}

func TestCreateAdminUser_ServiceError_Returns500(t *testing.T) {
	svc := &mockAdminUserService{createErr: errors.New("unexpected error")}
	r := adminUserRouter(svc)

	body := map[string]any{
		"email": "ok@example.com", "password": "StrongPass1!", "name": "U", "role_id": uuid.New().String(),
	}
	w := doRequest(r, http.MethodPost, "/admin-users", body)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// -----------------------------------------------------------------------
// UpdateAdminUser
// -----------------------------------------------------------------------

func TestUpdateAdminUser_HappyPath_Returns200(t *testing.T) {
	id := uuid.New()
	roleID := uuid.New()
	newName := "Updated Name"
	svc := &mockAdminUserService{
		updateResult: &dto.AdminUserResponse{
			ID: id, Email: "user@example.com", Name: newName,
			IsActive: true, RoleID: roleID, RoleName: "admin",
		},
	}
	r := adminUserRouter(svc)

	body := map[string]any{"name": newName}
	w := doRequest(r, http.MethodPut, "/admin-users/"+id.String(), body)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "admin user updated")
}

func TestUpdateAdminUser_NoFieldsProvided_Returns400(t *testing.T) {
	svc := &mockAdminUserService{}
	r := adminUserRouter(svc)

	// Both name and role_id are absent.
	body := map[string]any{}
	w := doRequest(r, http.MethodPut, "/admin-users/"+newAdminUserID(), body)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "VALIDATION_ERROR")
}

func TestUpdateAdminUser_InvalidUUID_Returns400(t *testing.T) {
	svc := &mockAdminUserService{}
	r := adminUserRouter(svc)

	body := map[string]any{"name": "X"}
	w := doRequest(r, http.MethodPut, "/admin-users/not-a-uuid", body)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUpdateAdminUser_NotFound_Returns404(t *testing.T) {
	svc := &mockAdminUserService{updateErr: service.ErrAdminUserNotFound}
	r := adminUserRouter(svc)

	body := map[string]any{"name": "X"}
	w := doRequest(r, http.MethodPut, "/admin-users/"+newAdminUserID(), body)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Contains(t, w.Body.String(), "NOT_FOUND")
}

func TestUpdateAdminUser_RoleNotFound_Returns400(t *testing.T) {
	svc := &mockAdminUserService{updateErr: service.ErrRoleNotFound}
	r := adminUserRouter(svc)

	roleID := uuid.New()
	body := map[string]any{"role_id": roleID.String()}
	w := doRequest(r, http.MethodPut, "/admin-users/"+newAdminUserID(), body)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "role not found")
}

func TestUpdateAdminUser_ServiceError_Returns500(t *testing.T) {
	svc := &mockAdminUserService{updateErr: errors.New("db error")}
	r := adminUserRouter(svc)

	body := map[string]any{"name": "X"}
	w := doRequest(r, http.MethodPut, "/admin-users/"+newAdminUserID(), body)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// -----------------------------------------------------------------------
// ResetPassword
// -----------------------------------------------------------------------

func TestResetPassword_HappyPath_Returns200(t *testing.T) {
	svc := &mockAdminUserService{}
	r := adminUserRouter(svc)

	w := doRequest(r, http.MethodPost, "/admin-users/"+newAdminUserID()+"/reset-password", nil)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "password reset initiated")
}

func TestResetPassword_NotFound_Returns404(t *testing.T) {
	svc := &mockAdminUserService{resetPasswordErr: service.ErrAdminUserNotFound}
	r := adminUserRouter(svc)

	w := doRequest(r, http.MethodPost, "/admin-users/"+newAdminUserID()+"/reset-password", nil)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Contains(t, w.Body.String(), "NOT_FOUND")
}

func TestResetPassword_InvalidUUID_Returns400(t *testing.T) {
	svc := &mockAdminUserService{}
	r := adminUserRouter(svc)

	w := doRequest(r, http.MethodPost, "/admin-users/bad-uuid/reset-password", nil)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestResetPassword_ServiceError_Returns500(t *testing.T) {
	svc := &mockAdminUserService{resetPasswordErr: errors.New("bcrypt failed")}
	r := adminUserRouter(svc)

	w := doRequest(r, http.MethodPost, "/admin-users/"+newAdminUserID()+"/reset-password", nil)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// -----------------------------------------------------------------------
// DeactivateAdminUser
// -----------------------------------------------------------------------

func TestDeactivateAdminUser_HappyPath_Returns200(t *testing.T) {
	svc := &mockAdminUserService{}
	r := adminUserRouter(svc)

	w := doRequest(r, http.MethodPost, "/admin-users/"+newAdminUserID()+"/deactivate", nil)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "admin user deactivated")
}

func TestDeactivateAdminUser_NotFound_Returns404(t *testing.T) {
	svc := &mockAdminUserService{deactivateErr: service.ErrAdminUserNotFound}
	r := adminUserRouter(svc)

	w := doRequest(r, http.MethodPost, "/admin-users/"+newAdminUserID()+"/deactivate", nil)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Contains(t, w.Body.String(), "NOT_FOUND")
}

func TestDeactivateAdminUser_InvalidUUID_Returns400(t *testing.T) {
	svc := &mockAdminUserService{}
	r := adminUserRouter(svc)

	w := doRequest(r, http.MethodPost, "/admin-users/not-a-uuid/deactivate", nil)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestDeactivateAdminUser_ServiceError_Returns500(t *testing.T) {
	svc := &mockAdminUserService{deactivateErr: errors.New("db error")}
	r := adminUserRouter(svc)

	w := doRequest(r, http.MethodPost, "/admin-users/"+newAdminUserID()+"/deactivate", nil)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// -----------------------------------------------------------------------
// GetAuditLog
// -----------------------------------------------------------------------

func TestGetAuditLog_HappyPath_Returns200(t *testing.T) {
	adminID := uuid.New()
	logID := uuid.New()
	svc := &mockAdminUserService{
		auditLogResult: &dto.ListAuditLogResponse{
			Data: []dto.AuditLogEntry{
				{ID: logID, AdminID: &adminID, Action: "vendor.approve", ResourceType: "vendor"},
			},
			Total: 1, Page: 1, Limit: 20,
		},
	}
	r := adminUserRouter(svc)

	w := doRequest(r, http.MethodGet, "/admin-users/"+adminID.String()+"/audit-log", nil)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "audit log retrieved")
	assert.Contains(t, w.Body.String(), logID.String())
}

func TestGetAuditLog_InvalidUUID_Returns400(t *testing.T) {
	svc := &mockAdminUserService{}
	r := adminUserRouter(svc)

	w := doRequest(r, http.MethodGet, "/admin-users/not-a-uuid/audit-log", nil)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetAuditLog_ServiceError_Returns500(t *testing.T) {
	svc := &mockAdminUserService{auditLogErr: errors.New("db error")}
	r := adminUserRouter(svc)

	w := doRequest(r, http.MethodGet, "/admin-users/"+newAdminUserID()+"/audit-log", nil)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestGetAuditLog_DefaultsPaginationLimits(t *testing.T) {
	// limit > 100 should be clamped; page < 1 should default to 1
	svc := &mockAdminUserService{
		auditLogResult: &dto.ListAuditLogResponse{Data: nil, Total: 0, Page: 1, Limit: 100},
	}
	r := adminUserRouter(svc)

	w := doRequest(r, http.MethodGet, "/admin-users/"+newAdminUserID()+"/audit-log?page=0&limit=999", nil)

	require.Equal(t, http.StatusOK, w.Code)
}
