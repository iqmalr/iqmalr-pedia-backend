package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/repository"
)

// UserAdminService handles admin-initiated user management operations.
// All mutations produce an explicit semantic audit log row in addition to the
// generic HTTP-level row written by AuditMiddleware.
type UserAdminService interface {
	ListUsers(ctx context.Context, req dto.ListUsersRequest) (*dto.UserListResponse, error)
	GetUser(ctx context.Context, id string) (*dto.UserFullDTO, error)
	BanUser(ctx context.Context, adminID uuid.UUID, id, reason string) error
	UnbanUser(ctx context.Context, adminID uuid.UUID, id string) error
	UpdateUser(ctx context.Context, adminID uuid.UUID, id string, req dto.UpdateUserRequest) error
}

type userAdminService struct {
	internalClient client.UserAdminClient
	auditRepo      repository.AdminAuditLogRepository
	log            *zap.Logger
}

// NewUserAdminService constructs a UserAdminService.
// ic accepts any value satisfying client.UserAdminClient — in production this
// is *client.InternalClient; in tests it is a hand-written mock.
func NewUserAdminService(
	ic client.UserAdminClient,
	auditRepo repository.AdminAuditLogRepository,
	log *zap.Logger,
) UserAdminService {
	return &userAdminService{
		internalClient: ic,
		auditRepo:      auditRepo,
		log:            log,
	}
}

// -----------------------------------------------------------------------
// ListUsers
// -----------------------------------------------------------------------

// ListUsers fetches a paginated user list from user-service and enriches each
// row with the per-user order count from transaction-service.
// If the order-count batch call fails, the list is still returned with
// order_count: 0 for all rows (degraded but not 500).
func (s *userAdminService) ListUsers(ctx context.Context, req dto.ListUsersRequest) (*dto.UserListResponse, error) {
	p := client.UserListParams{
		Page:   req.Page,
		Limit:  req.Limit,
		Search: req.Search,
		Role:   req.Role,
		Status: req.Status,
		Sort:   req.Sort,
		Order:  req.Order,
	}

	result, err := s.internalClient.ListUsers(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("list users upstream: %w", err)
	}

	// Collect IDs for the order-count batch call.
	ids := make([]string, 0, len(result.Data))
	for _, u := range result.Data {
		ids = append(ids, u.ID)
	}

	counts := map[string]int64{}
	if len(ids) > 0 {
		c, err := s.internalClient.GetOrderCountsByUser(ctx, ids)
		if err != nil {
			// Non-fatal: log warn and continue with zero counts.
			s.log.Warn("GetOrderCountsByUser failed — returning list with order_count=0",
				zap.Error(err))
		} else {
			counts = c
		}
	}

	// Build enriched list items.
	items := make([]dto.UserListItemDTO, 0, len(result.Data))
	for _, u := range result.Data {
		items = append(items, dto.UserListItemDTO{
			ID:           u.ID,
			Name:         u.Name,
			Email:        u.Email,
			Role:         u.Role,
			Status:       u.Status,
			RegisteredAt: u.RegisteredAt,
			LastActiveAt: u.LastActiveAt,
			OrderCount:   counts[u.ID],
		})
	}

	return &dto.UserListResponse{
		Data: items,
		Pagination: dto.PaginationDTO{
			Page:       result.Pagination.Page,
			Limit:      result.Pagination.Limit,
			Total:      result.Pagination.Total,
			TotalPages: result.Pagination.TotalPages,
		},
	}, nil
}

// -----------------------------------------------------------------------
// GetUser
// -----------------------------------------------------------------------

// GetUser is a passthrough to user-service GET /internal/users/:id/full.
func (s *userAdminService) GetUser(ctx context.Context, id string) (*dto.UserFullDTO, error) {
	upstream, err := s.internalClient.GetUserFull(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get user full upstream: %w", err)
	}
	// The client.UserFullDTO and dto.UserFullDTO have identical shapes; copy field-by-field
	// to keep the client package decoupled from the dto package.
	return &dto.UserFullDTO{
		ID:           upstream.ID,
		Name:         upstream.Name,
		Email:        upstream.Email,
		Phone:        upstream.Phone,
		Role:         upstream.Role,
		Status:       upstream.Status,
		BannedAt:     upstream.BannedAt,
		BannedReason: upstream.BannedReason,
		RegisteredAt: upstream.RegisteredAt,
		LastActiveAt: upstream.LastActiveAt,
		Addresses:    upstream.Addresses,
		ActivityLog:  upstream.ActivityLog,
	}, nil
}

// -----------------------------------------------------------------------
// BanUser
// -----------------------------------------------------------------------

// BanUser fetches the current user state, calls upstream ban, then writes a
// semantic audit log row with the before/after diff.
func (s *userAdminService) BanUser(ctx context.Context, adminID uuid.UUID, id, reason string) error {
	// Capture before-state.
	before, err := s.internalClient.GetUserFull(ctx, id)
	if err != nil {
		return fmt.Errorf("fetch user before ban: %w", err)
	}

	if err := s.internalClient.BanUser(ctx, id, reason); err != nil {
		return fmt.Errorf("ban user upstream: %w", err)
	}

	// Semantic audit log — action name allows filtering via `action LIKE 'user.%'`.
	payload := map[string]any{
		"reason": map[string]any{
			"before": nil,
			"after":  reason,
		},
		"status": map[string]any{
			"before": before.Status,
			"after":  "banned",
		},
	}
	if auditErr := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       "user.ban",
		ResourceType: "user",
		ResourceID:   id,
		Payload:      payload,
	}); auditErr != nil {
		// Non-fatal: log the failure but do not roll back the ban.
		s.log.Warn("failed to write ban audit log", zap.String("user_id", id), zap.Error(auditErr))
	}

	return nil
}

// -----------------------------------------------------------------------
// UnbanUser
// -----------------------------------------------------------------------

// UnbanUser mirrors BanUser, using action "user.unban".
func (s *userAdminService) UnbanUser(ctx context.Context, adminID uuid.UUID, id string) error {
	if err := s.internalClient.UnbanUser(ctx, id); err != nil {
		return fmt.Errorf("unban user upstream: %w", err)
	}

	payload := map[string]any{
		"status": map[string]any{
			"before": "banned",
			"after":  "active",
		},
	}
	if auditErr := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       "user.unban",
		ResourceType: "user",
		ResourceID:   id,
		Payload:      payload,
	}); auditErr != nil {
		s.log.Warn("failed to write unban audit log", zap.String("user_id", id), zap.Error(auditErr))
	}

	return nil
}

// -----------------------------------------------------------------------
// UpdateUser
// -----------------------------------------------------------------------

// UpdateUser fetches before-state, calls upstream update, then writes a
// semantic audit log row containing only the fields that actually changed.
// If the diff is empty (no effective change), upstream is still called but no
// audit row is written.
func (s *userAdminService) UpdateUser(ctx context.Context, adminID uuid.UUID, id string, req dto.UpdateUserRequest) error {
	before, err := s.internalClient.GetUserFull(ctx, id)
	if err != nil {
		return fmt.Errorf("fetch user before update: %w", err)
	}

	// Build the upstream field map from the request.
	fields := map[string]any{}
	if req.Name != nil {
		fields["name"] = *req.Name
	}
	if req.Phone != nil {
		fields["phone"] = *req.Phone
	}
	if req.Role != nil {
		fields["role"] = *req.Role
	}

	if err := s.internalClient.UpdateUser(ctx, id, fields); err != nil {
		return fmt.Errorf("update user upstream: %w", err)
	}

	// Compute partial diff: only include fields that were present in the request
	// AND whose value differs from before-state.
	diff := map[string]any{}

	if req.Name != nil {
		beforeName := ptrStr(before.Name)
		if beforeName != *req.Name {
			diff["name"] = map[string]any{"before": beforeName, "after": *req.Name}
		}
	}
	if req.Phone != nil {
		beforePhone := ptrStr(before.Phone)
		if beforePhone != *req.Phone {
			diff["phone"] = map[string]any{"before": beforePhone, "after": *req.Phone}
		}
	}
	if req.Role != nil && before.Role != *req.Role {
		diff["role"] = map[string]any{"before": before.Role, "after": *req.Role}
	}

	if len(diff) == 0 {
		// No effective change — skip the semantic audit row.
		return nil
	}

	if auditErr := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       "user.update",
		ResourceType: "user",
		ResourceID:   id,
		Payload:      diff,
	}); auditErr != nil {
		s.log.Warn("failed to write update audit log", zap.String("user_id", id), zap.Error(auditErr))
	}

	return nil
}

// -----------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------

// ptrStr safely dereferences a *string, returning "" for nil.
func ptrStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
