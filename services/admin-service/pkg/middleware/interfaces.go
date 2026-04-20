package middleware

import (
	"context"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/domain"
)

// AdminUserRepoForMiddleware is the minimal interface needed by RequireAdmin.
type AdminUserRepoForMiddleware interface {
	FindByID(ctx context.Context, id uuid.UUID) (*domain.AdminUser, error)
}

// AuditLogRepo is the minimal interface needed by AuditMiddleware.
type AuditLogRepo interface {
	Create(ctx context.Context, log *domain.AdminAuditLog) error
}
