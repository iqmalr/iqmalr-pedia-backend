package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/repository"
)

// ErrDisputeConflict is the service-layer sentinel for upstream 409 dispute conflicts.
var ErrDisputeConflict = errors.New("dispute already resolved")

// DisputeAdminService handles admin-initiated dispute management operations.
type DisputeAdminService interface {
	// ListDisputes returns a paginated list of disputes for admin review (disputes.view).
	ListDisputes(ctx context.Context, adminID uuid.UUID, req dto.ListDisputesRequest) (*client.AdminDisputeListResult, error)
	// GetDispute fetches a single dispute by ID (disputes.view).
	GetDispute(ctx context.Context, adminID uuid.UUID, id string) (interface{}, error)
	// Resolve closes a dispute and optionally triggers a refund (disputes.resolve).
	Resolve(ctx context.Context, adminID uuid.UUID, id, resolutionNotes string, refund *dto.DisputeRefundInput) (map[string]interface{}, error)
}

type disputeAdminService struct {
	internalClient client.DisputeAdminClient
	auditRepo      repository.AdminAuditLogRepository
	log            *zap.Logger
}

// NewDisputeAdminService constructs a DisputeAdminService.
func NewDisputeAdminService(
	ic client.DisputeAdminClient,
	auditRepo repository.AdminAuditLogRepository,
	log *zap.Logger,
) DisputeAdminService {
	return &disputeAdminService{
		internalClient: ic,
		auditRepo:      auditRepo,
		log:            log,
	}
}

// ListDisputes forwards the dispute list request to transaction-service.
func (s *disputeAdminService) ListDisputes(ctx context.Context, adminID uuid.UUID, req dto.ListDisputesRequest) (*client.AdminDisputeListResult, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	limit := req.Limit
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	result, err := s.internalClient.AdminListDisputes(ctx, client.AdminDisputeListParams{
		Page:    page,
		Limit:   limit,
		OrderID: req.OrderID,
		UserID:  req.UserID,
		Status:  req.Status,
		From:    req.From,
		To:      req.To,
	})
	if err != nil {
		return nil, fmt.Errorf("list disputes upstream: %w", err)
	}
	return result, nil
}

// GetDispute fetches a single dispute from transaction-service.
func (s *disputeAdminService) GetDispute(ctx context.Context, adminID uuid.UUID, id string) (interface{}, error) {
	dispute, err := s.internalClient.AdminGetDispute(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get dispute upstream: %w", err)
	}
	return dispute, nil
}

// Resolve resolves a dispute (and optionally refunds) with an audit log entry.
func (s *disputeAdminService) Resolve(ctx context.Context, adminID uuid.UUID, id, resolutionNotes string, refund *dto.DisputeRefundInput) (map[string]interface{}, error) {
	// Fetch before-state for audit diff.
	before, err := s.internalClient.AdminGetDispute(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("fetch dispute before resolve: %w", err)
	}

	var clientRefund *client.AdminDisputeRefundInput
	if refund != nil {
		clientRefund = &client.AdminDisputeRefundInput{
			Amount: refund.Amount,
			Reason: refund.Reason,
		}
	}

	result, err := s.internalClient.AdminResolveDispute(ctx, adminID.String(), id, resolutionNotes, clientRefund)
	if err != nil {
		if errors.Is(err, client.ErrDisputeAlreadyResolved) {
			return nil, ErrDisputeConflict
		}
		return nil, fmt.Errorf("resolve dispute upstream: %w", err)
	}

	payload := map[string]any{
		"status": map[string]any{
			"before": extractField(before, "status"),
			"after":  "resolved",
		},
		"resolution_notes": resolutionNotes,
	}
	if refund != nil {
		payload["refund"] = map[string]any{
			"amount": refund.Amount,
			"reason": refund.Reason,
		}
	}

	if auditErr := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       "dispute.resolve",
		ResourceType: "dispute",
		ResourceID:   id,
		Payload:      payload,
	}); auditErr != nil {
		s.log.Warn("failed to write dispute resolve audit log",
			zap.String("dispute_id", id), zap.Error(auditErr))
	}

	return result, nil
}
