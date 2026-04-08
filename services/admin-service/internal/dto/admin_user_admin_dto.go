package dto

import (
	"time"

	"github.com/google/uuid"
)

// -----------------------------------------------------------------------
// Request DTOs
// -----------------------------------------------------------------------

// ListAdminUsersRequest carries query parameters for GET /admin-users.
type ListAdminUsersRequest struct {
	RoleID   *uuid.UUID `form:"role_id"`
	IsActive *bool      `form:"is_active"`
	Search   string     `form:"search"`
	Page     int        `form:"page"`
	Limit    int        `form:"limit"`
}

// CreateAdminUserRequest carries the body for POST /admin-users.
type CreateAdminUserRequest struct {
	Email    string    `json:"email"    binding:"required,email"`
	Password string    `json:"password" binding:"required"`
	Name     string    `json:"name"     binding:"required"`
	RoleID   uuid.UUID `json:"role_id"  binding:"required"`
}

// UpdateAdminUserRequest carries the body for PUT /admin-users/:id.
// All fields are optional — only non-nil fields are applied.
type UpdateAdminUserRequest struct {
	Name   *string    `json:"name"`
	RoleID *uuid.UUID `json:"role_id"`
}

// ListAuditLogRequest carries query parameters for GET /admin-users/:id/audit-log.
type ListAuditLogRequest struct {
	From   *time.Time `form:"from"   time_format:"2006-01-02T15:04:05Z07:00"`
	To     *time.Time `form:"to"     time_format:"2006-01-02T15:04:05Z07:00"`
	Action string     `form:"action"`
	Page   int        `form:"page"`
	Limit  int        `form:"limit"`
}

// -----------------------------------------------------------------------
// Response DTOs
// -----------------------------------------------------------------------

// AdminUserResponse is the flattened representation of an admin user returned
// to callers. Role fields are inlined rather than nested for readability.
type AdminUserResponse struct {
	ID          uuid.UUID  `json:"id"`
	Email       string     `json:"email"`
	Name        string     `json:"name"`
	IsActive    bool       `json:"is_active"`
	RoleID      uuid.UUID  `json:"role_id"`
	RoleName    string     `json:"role_name"`
	LastLoginAt *time.Time `json:"last_login_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

// ListAdminUsersResponse wraps a paginated list of admin users.
type ListAdminUsersResponse struct {
	Data  []AdminUserResponse `json:"data"`
	Total int64               `json:"total"`
	Page  int                 `json:"page"`
	Limit int                 `json:"limit"`
}

// ResetPasswordResponse is returned after a successful password reset.
// The temporary password is NOT included in the response (it will be delivered
// via the notification-service once that flow is wired up).
type ResetPasswordResponse struct {
	Message string `json:"message"`
}

// AuditLogEntry is a single row from admin_audit_logs.
type AuditLogEntry struct {
	ID           uuid.UUID      `json:"id"`
	AdminID      *uuid.UUID     `json:"admin_id"`
	Action       string         `json:"action"`
	ResourceType string         `json:"resource_type"`
	ResourceID   string         `json:"resource_id"`
	Payload      map[string]any `json:"payload"`
	IP           string         `json:"ip"`
	CreatedAt    time.Time      `json:"created_at"`
}

// ListAuditLogResponse wraps a paginated list of audit log entries.
type ListAuditLogResponse struct {
	Data  []AuditLogEntry `json:"data"`
	Total int64           `json:"total"`
	Page  int             `json:"page"`
	Limit int             `json:"limit"`
}
