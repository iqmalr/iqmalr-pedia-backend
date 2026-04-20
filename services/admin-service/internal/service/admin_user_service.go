package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"unicode"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/repository"
)

// -----------------------------------------------------------------------
// Sentinel errors
// -----------------------------------------------------------------------

var (
	ErrWeakPassword       = errors.New("password must be at least 12 characters and contain a letter, digit, and symbol")
	ErrPasswordTooShort   = errors.New("password must be at least 12 characters")
	ErrPasswordNoLetter   = errors.New("password must contain at least one letter")
	ErrPasswordNoDigit    = errors.New("password must contain at least one digit")
	ErrPasswordNoSymbol   = errors.New("password must contain at least one symbol")
	ErrAdminUserNotFound  = errors.New("admin user not found")
	ErrRoleNotFound       = errors.New("role not found")
	ErrEmailAlreadyExists = errors.New("email already in use")
)

// -----------------------------------------------------------------------
// Interface
// -----------------------------------------------------------------------

// AdminUserService manages admin user CRUD and lifecycle operations.
type AdminUserService interface {
	List(ctx context.Context, req dto.ListAdminUsersRequest) (*dto.ListAdminUsersResponse, error)
	Get(ctx context.Context, id uuid.UUID) (*dto.AdminUserResponse, error)
	Create(ctx context.Context, adminID uuid.UUID, req dto.CreateAdminUserRequest) (*dto.AdminUserResponse, error)
	Update(ctx context.Context, adminID uuid.UUID, id uuid.UUID, req dto.UpdateAdminUserRequest) (*dto.AdminUserResponse, error)
	ResetPassword(ctx context.Context, adminID uuid.UUID, id uuid.UUID) error
	Deactivate(ctx context.Context, adminID uuid.UUID, id uuid.UUID) error
	ListAuditLog(ctx context.Context, id uuid.UUID, req dto.ListAuditLogRequest) (*dto.ListAuditLogResponse, error)
}

// -----------------------------------------------------------------------
// Implementation
// -----------------------------------------------------------------------

type adminUserService struct {
	adminRepo repository.AdminUserRepository
	roleRepo  repository.AdminRoleRepository
	auditRepo repository.AdminAuditLogRepository
	log       *zap.Logger
}

// NewAdminUserService constructs an AdminUserService.
func NewAdminUserService(
	adminRepo repository.AdminUserRepository,
	roleRepo repository.AdminRoleRepository,
	auditRepo repository.AdminAuditLogRepository,
	log *zap.Logger,
) AdminUserService {
	return &adminUserService{
		adminRepo: adminRepo,
		roleRepo:  roleRepo,
		auditRepo: auditRepo,
		log:       log,
	}
}

// -----------------------------------------------------------------------
// List
// -----------------------------------------------------------------------

func (s *adminUserService) List(ctx context.Context, req dto.ListAdminUsersRequest) (*dto.ListAdminUsersResponse, error) {
	filter := repository.AdminUserFilter{
		RoleID:   req.RoleID,
		IsActive: req.IsActive,
		Search:   req.Search,
		Page:     req.Page,
		Limit:    req.Limit,
	}

	admins, total, err := s.adminRepo.ListFiltered(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list admin users: %w", err)
	}

	items := make([]dto.AdminUserResponse, 0, len(admins))
	for _, a := range admins {
		items = append(items, toAdminUserResponse(a))
	}

	page := req.Page
	if page <= 0 {
		page = 1
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}

	return &dto.ListAdminUsersResponse{
		Data:  items,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

// -----------------------------------------------------------------------
// Get
// -----------------------------------------------------------------------

func (s *adminUserService) Get(ctx context.Context, id uuid.UUID) (*dto.AdminUserResponse, error) {
	admin, err := s.adminRepo.FindByID(ctx, id)
	if err != nil {
		return nil, ErrAdminUserNotFound
	}
	resp := toAdminUserResponse(admin)
	return &resp, nil
}

// -----------------------------------------------------------------------
// Create
// -----------------------------------------------------------------------

func (s *adminUserService) Create(ctx context.Context, adminID uuid.UUID, req dto.CreateAdminUserRequest) (*dto.AdminUserResponse, error) {
	if err := validateStrongPassword(req.Password); err != nil {
		return nil, err
	}

	// Ensure the role exists.
	role, err := s.roleRepo.FindByID(ctx, req.RoleID)
	if err != nil {
		return nil, ErrRoleNotFound
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12) // cost 12 per password policy — M6 task 10
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	newAdmin := domain.NewAdminUser(req.Email, string(hash), req.Name, req.RoleID)
	if err := s.adminRepo.Create(ctx, newAdmin); err != nil {
		return nil, fmt.Errorf("create admin user: %w", err)
	}

	// Attach role for the response.
	newAdmin.Role = role

	payload := map[string]any{
		"email":   req.Email,
		"name":    req.Name,
		"role_id": req.RoleID.String(),
	}
	if auditErr := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       "admin_user.create",
		ResourceType: "admin_user",
		ResourceID:   newAdmin.ID.String(),
		Payload:      payload,
	}); auditErr != nil {
		s.log.Warn("failed to write create admin_user audit log",
			zap.String("admin_user_id", newAdmin.ID.String()), zap.Error(auditErr))
	}

	resp := toAdminUserResponse(newAdmin)
	return &resp, nil
}

// -----------------------------------------------------------------------
// Update
// -----------------------------------------------------------------------

func (s *adminUserService) Update(ctx context.Context, adminID uuid.UUID, id uuid.UUID, req dto.UpdateAdminUserRequest) (*dto.AdminUserResponse, error) {
	existing, err := s.adminRepo.FindByID(ctx, id)
	if err != nil {
		return nil, ErrAdminUserNotFound
	}

	patch := map[string]interface{}{}
	if req.Name != nil {
		patch["name"] = *req.Name
	}
	if req.RoleID != nil {
		// Verify role exists before accepting the update.
		if _, err := s.roleRepo.FindByID(ctx, *req.RoleID); err != nil {
			return nil, ErrRoleNotFound
		}
		patch["role_id"] = *req.RoleID
	}

	if len(patch) == 0 {
		// Nothing to do — return the current state.
		resp := toAdminUserResponse(existing)
		return &resp, nil
	}

	if err := s.adminRepo.Update(ctx, id, patch); err != nil {
		return nil, fmt.Errorf("update admin user: %w", err)
	}

	// Re-fetch to get the updated state (including preloaded Role).
	updated, err := s.adminRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("re-fetch admin user after update: %w", err)
	}

	if auditErr := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       "admin_user.update",
		ResourceType: "admin_user",
		ResourceID:   id.String(),
		Payload:      patch,
	}); auditErr != nil {
		s.log.Warn("failed to write update admin_user audit log",
			zap.String("admin_user_id", id.String()), zap.Error(auditErr))
	}

	resp := toAdminUserResponse(updated)
	return &resp, nil
}

// -----------------------------------------------------------------------
// ResetPassword
// -----------------------------------------------------------------------

func (s *adminUserService) ResetPassword(ctx context.Context, adminID uuid.UUID, id uuid.UUID) error {
	if _, err := s.adminRepo.FindByID(ctx, id); err != nil {
		return ErrAdminUserNotFound
	}

	tempPassword, err := generateTempPassword()
	if err != nil {
		return fmt.Errorf("generate temp password: %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(tempPassword), 12) // cost 12 per password policy — M6 task 10
	if err != nil {
		return fmt.Errorf("hash temp password: %w", err)
	}

	if err := s.adminRepo.Update(ctx, id, map[string]interface{}{
		"password_hash": string(hash),
	}); err != nil {
		return fmt.Errorf("update password hash: %w", err)
	}

	// TODO: emit admin.password_reset event via notification-service once RabbitMQ is wired
	s.log.Info("admin password reset",
		zap.String("admin_user_id", id.String()),
		zap.String("reset_by_admin_id", adminID.String()),
	)

	if auditErr := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       "admin_user.reset_password",
		ResourceType: "admin_user",
		ResourceID:   id.String(),
		Payload:      map[string]any{"note": "temporary password set; delivery pending notification-service"},
	}); auditErr != nil {
		s.log.Warn("failed to write reset_password audit log",
			zap.String("admin_user_id", id.String()), zap.Error(auditErr))
	}

	return nil
}

// -----------------------------------------------------------------------
// Deactivate
// -----------------------------------------------------------------------

func (s *adminUserService) Deactivate(ctx context.Context, adminID uuid.UUID, id uuid.UUID) error {
	if _, err := s.adminRepo.FindByID(ctx, id); err != nil {
		return ErrAdminUserNotFound
	}

	if err := s.adminRepo.Update(ctx, id, map[string]interface{}{
		"is_active": false,
	}); err != nil {
		return fmt.Errorf("deactivate admin user: %w", err)
	}

	if auditErr := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       "admin_user.deactivate",
		ResourceType: "admin_user",
		ResourceID:   id.String(),
		Payload:      map[string]any{"is_active": map[string]any{"before": true, "after": false}},
	}); auditErr != nil {
		s.log.Warn("failed to write deactivate audit log",
			zap.String("admin_user_id", id.String()), zap.Error(auditErr))
	}

	return nil
}

// -----------------------------------------------------------------------
// ListAuditLog
// -----------------------------------------------------------------------

func (s *adminUserService) ListAuditLog(ctx context.Context, id uuid.UUID, req dto.ListAuditLogRequest) (*dto.ListAuditLogResponse, error) {
	filter := repository.AuditLogFilter{
		AdminID: id,
		From:    req.From,
		To:      req.To,
		Action:  req.Action,
		Page:    req.Page,
		Limit:   req.Limit,
	}

	logs, total, err := s.auditRepo.ListFiltered(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list audit logs: %w", err)
	}

	entries := make([]dto.AuditLogEntry, 0, len(logs))
	for _, l := range logs {
		entries = append(entries, dto.AuditLogEntry{
			ID:           l.ID,
			AdminID:      l.AdminID,
			Action:       l.Action,
			ResourceType: l.ResourceType,
			ResourceID:   l.ResourceID,
			Payload:      l.Payload,
			IP:           l.IP,
			CreatedAt:    l.CreatedAt,
		})
	}

	page := req.Page
	if page <= 0 {
		page = 1
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}

	return &dto.ListAuditLogResponse{
		Data:  entries,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

// -----------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------

// toAdminUserResponse maps a domain.AdminUser to the flattened DTO.
func toAdminUserResponse(a *domain.AdminUser) dto.AdminUserResponse {
	var roleName string
	if a.Role != nil {
		roleName = a.Role.Name
	}
	return dto.AdminUserResponse{
		ID:          a.ID,
		Email:       a.Email,
		Name:        a.Name,
		IsActive:    a.IsActive,
		RoleID:      a.RoleID,
		RoleName:    roleName,
		LastLoginAt: a.LastLoginAt,
		CreatedAt:   a.CreatedAt,
	}
}

// validateStrongPassword enforces the password policy:
// minimum 12 characters, at least one letter, digit, and symbol.
func validateStrongPassword(s string) error {
	if len(s) < 12 {
		return ErrPasswordTooShort
	}
	var hasLetter, hasDigit, hasSymbol bool
	for _, r := range s {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			hasSymbol = true
		}
	}
	if !hasLetter {
		return ErrPasswordNoLetter
	}
	if !hasDigit {
		return ErrPasswordNoDigit
	}
	if !hasSymbol {
		return ErrPasswordNoSymbol
	}
	return nil
}

// generateTempPassword creates a cryptographically random 16-character password
// that is guaranteed to contain at least one letter, digit, and symbol.
// It satisfies the password policy without the caller needing to retry.
func generateTempPassword() (string, error) {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	const digits = "0123456789"
	const symbols = "!@#$%^&*()-_=+[]{}|;:,.<>?"
	const all = letters + digits + symbols

	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	// Build password from the full charset.
	result := make([]byte, 16)
	for i, b := range buf {
		result[i] = all[int(b)%len(all)]
	}

	// Guarantee at least one of each required class by overwriting fixed positions.
	oneByte := func(charset string) (byte, error) {
		b := make([]byte, 1)
		if _, err := rand.Read(b); err != nil {
			return 0, err
		}
		return charset[int(b[0])%len(charset)], nil
	}

	var err error
	if result[0], err = oneByte(letters); err != nil {
		return "", err
	}
	if result[1], err = oneByte(digits); err != nil {
		return "", err
	}
	if result[2], err = oneByte(symbols); err != nil {
		return "", err
	}

	return string(result), nil
}
