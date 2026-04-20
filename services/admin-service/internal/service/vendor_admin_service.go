package service

import (
	"context"
	"crypto/sha1"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/cache"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/repository"
)

const vendorListCacheTTL = 300 * time.Second

// ErrStateConflict is the service-layer sentinel for upstream 409 conflicts.
// Handlers translate this to HTTP 409 with code VENDOR_STATE_CONFLICT.
var ErrStateConflict = errors.New("vendor state conflict")

// -----------------------------------------------------------------------
// EventPublisher
// -----------------------------------------------------------------------

// VendorEvent is the payload published to the message broker for vendor
// lifecycle events (vendor.approved, vendor.rejected, vendor.suspended, etc.).
//
// Schema version 1 — bump when fields are added/removed.
type VendorEvent struct {
	EventType string `json:"event_type"` // vendor.approved | vendor.rejected | vendor.suspended | vendor.activated
	VendorID  string `json:"vendor_id"`
	AdminID   string `json:"admin_id"`
	Reason    string `json:"reason,omitempty"` // populated for reject/suspend
	Notes     string `json:"notes,omitempty"`  // populated for approve
	SchemaVer int    `json:"schema_version"`   // always 1 for now
}

// VendorEventPublisher publishes vendor lifecycle events to the message broker.
// Implemented by NoopVendorEventPublisher (development/test) and, once
// RabbitMQ infra is wired, by a real amqp publisher.
//
// TODO(M6 RabbitMQ): implement RabbitMQ publisher — durable exchange
// "vendor_events", routing key == event_type (e.g. "vendor.approved").
// notification-service is the primary consumer.
type VendorEventPublisher interface {
	PublishVendorEvent(ctx context.Context, event VendorEvent) error
}

// NoopVendorEventPublisher is a no-op implementation used until the RabbitMQ
// publisher is wired. It satisfies the interface so the service compiles and
// tests pass without a running broker.
type NoopVendorEventPublisher struct{}

func (NoopVendorEventPublisher) PublishVendorEvent(_ context.Context, _ VendorEvent) error {
	return nil
}

// VendorAdminService handles admin-initiated vendor management operations.
// All state-changing mutations produce a semantic audit log row in addition
// to the generic HTTP-level row written by AuditMiddleware.
type VendorAdminService interface {
	ListVendors(ctx context.Context, req dto.ListVendorsRequest) (*dto.VendorListResponse, error)
	ListPendingVendors(ctx context.Context, req dto.ListVendorsRequest) (*dto.VendorListResponse, error)
	GetVendor(ctx context.Context, id string) (*dto.VendorFullDTO, error)
	ApproveVendor(ctx context.Context, adminID uuid.UUID, id, notes string) error
	RejectVendor(ctx context.Context, adminID uuid.UUID, id, reason string) error
	SuspendVendor(ctx context.Context, adminID uuid.UUID, id, reason string) error
	ActivateVendor(ctx context.Context, adminID uuid.UUID, id string) error
	UpdateCommission(ctx context.Context, adminID uuid.UUID, id string, rate float64) error
}

type vendorAdminService struct {
	internalClient client.VendorAdminClient
	auditRepo      repository.AdminAuditLogRepository
	cache          cache.Cache
	publisher      VendorEventPublisher
	log            *zap.Logger
}

// NewVendorAdminService constructs a VendorAdminService.
// publisher may be NoopVendorEventPublisher{} until RabbitMQ is wired.
func NewVendorAdminService(
	ic client.VendorAdminClient,
	auditRepo repository.AdminAuditLogRepository,
	c cache.Cache,
	publisher VendorEventPublisher,
	log *zap.Logger,
) VendorAdminService {
	return &vendorAdminService{
		internalClient: ic,
		auditRepo:      auditRepo,
		cache:          c,
		publisher:      publisher,
		log:            log,
	}
}

// -----------------------------------------------------------------------
// ListVendors
// -----------------------------------------------------------------------

// vendorListCacheKey returns a deterministic cache key for the given request
// using SHA-1 of the JSON-serialised request struct.
func vendorListCacheKey(req dto.ListVendorsRequest) string {
	b, _ := json.Marshal(req)
	h := sha1.Sum(b)
	return fmt.Sprintf("admin:vendor:list:%x", h)
}

// invalidateVendorListCache removes all vendor list cache entries.
// Failures are logged as warnings; the mutation is NOT rolled back.
func (s *vendorAdminService) invalidateVendorListCache(ctx context.Context, op string) {
	if err := s.cache.DeleteByPrefix(ctx, "admin:vendor:list:*"); err != nil {
		s.log.Warn("vendor list cache invalidation failed",
			zap.String("op", op), zap.Error(err))
	}
}

// ListVendors fetches a paginated vendor list from vendor-service and enriches
// each row with product_count (product-service) and total_sales
// (transaction-service) via parallel batch calls.
// If either batch call fails, the list is still returned with those fields at
// their zero values — degraded but not 500.
// Results are cached for vendorListCacheTTL to reduce upstream fan-out load.
func (s *vendorAdminService) ListVendors(ctx context.Context, req dto.ListVendorsRequest) (*dto.VendorListResponse, error) {
	cacheKey := vendorListCacheKey(req)
	var cached dto.VendorListResponse
	if hit, _ := s.cache.Get(ctx, cacheKey, &cached); hit {
		s.log.Debug("vendor list cache hit", zap.String("key", cacheKey))
		return &cached, nil
	}

	p := client.ListVendorsParams{
		Page:               req.Page,
		Limit:              req.Limit,
		Search:             req.Search,
		VerificationStatus: req.VerificationStatus,
		Status:             req.Status,
		Sort:               req.Sort,
		Order:              req.Order,
	}

	result, err := s.internalClient.ListVendors(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("list vendors upstream: %w", err)
	}

	// Collect vendor IDs for enrichment batch calls.
	ids := make([]string, 0, len(result.Data))
	for _, v := range result.Data {
		ids = append(ids, v.ID)
	}

	productCounts := map[string]int64{}
	salesMap := map[string]client.VendorSalesDTO{}

	if len(ids) > 0 {
		g, gCtx := errgroup.WithContext(ctx)

		g.Go(func() error {
			counts, batchErr := s.internalClient.GetProductCountByVendor(gCtx, ids)
			if batchErr != nil {
				s.log.Warn("GetProductCountByVendor failed — list will have product_count=0",
					zap.Error(batchErr))
				return nil // non-fatal
			}
			productCounts = counts
			return nil
		})

		g.Go(func() error {
			sales, batchErr := s.internalClient.GetSalesByVendor(gCtx, ids, nil, nil)
			if batchErr != nil {
				s.log.Warn("GetSalesByVendor failed — list will have total_sales=0",
					zap.Error(batchErr))
				return nil // non-fatal
			}
			salesMap = sales
			return nil
		})

		// errgroup will only return a non-nil error if one of the goroutines
		// returned one — but both goroutines are non-fatal and always return nil.
		_ = g.Wait()
	}

	items := make([]dto.VendorListItemDTO, 0, len(result.Data))
	for _, v := range result.Data {
		totalSales := "0"
		if s, ok := salesMap[v.ID]; ok {
			totalSales = s.TotalSales
		}
		items = append(items, dto.VendorListItemDTO{
			ID:                 v.ID,
			Name:               v.Name,
			Slug:               v.Slug,
			OwnerEmail:         v.OwnerEmail,
			VerificationStatus: v.VerificationStatus,
			Status:             v.Status,
			Rating:             v.Rating,
			ReviewCount:        v.ReviewCount,
			ProductCount:       productCounts[v.ID],
			TotalSales:         totalSales,
			CommissionRate:     v.CommissionRate,
			CreatedAt:          v.CreatedAt,
			VerifiedAt:         v.VerifiedAt,
		})
	}

	resp := &dto.VendorListResponse{
		Data: items,
		Pagination: dto.PaginationDTO{
			Page:       result.Pagination.Page,
			Limit:      result.Pagination.Limit,
			Total:      result.Pagination.Total,
			TotalPages: result.Pagination.TotalPages,
		},
	}

	if err := s.cache.Set(ctx, cacheKey, resp, vendorListCacheTTL); err != nil {
		s.log.Warn("vendor list cache set failed", zap.String("key", cacheKey), zap.Error(err))
	}

	return resp, nil
}

// -----------------------------------------------------------------------
// ListPendingVendors
// -----------------------------------------------------------------------

// ListPendingVendors is a thin wrapper over ListVendors that forces
// verification_status="pending". Used by GET /api/v1/admin/vendors/pending.
func (s *vendorAdminService) ListPendingVendors(ctx context.Context, req dto.ListVendorsRequest) (*dto.VendorListResponse, error) {
	req.VerificationStatus = "pending"
	return s.ListVendors(ctx, req)
}

// -----------------------------------------------------------------------
// GetVendor
// -----------------------------------------------------------------------

// GetVendor fetches the full vendor profile from vendor-service and enriches
// it with product_count and total_sales via single-element batch calls.
// Enrichment failures are non-fatal: the profile is returned with zero values.
func (s *vendorAdminService) GetVendor(ctx context.Context, id string) (*dto.VendorFullDTO, error) {
	upstream, err := s.internalClient.GetVendorFull(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get vendor full upstream: %w", err)
	}

	ids := []string{id}
	productCounts := map[string]int64{}
	salesMap := map[string]client.VendorSalesDTO{}

	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		counts, batchErr := s.internalClient.GetProductCountByVendor(gCtx, ids)
		if batchErr != nil {
			s.log.Warn("GetProductCountByVendor failed for single vendor — product_count=0",
				zap.String("vendor_id", id), zap.Error(batchErr))
			return nil
		}
		productCounts = counts
		return nil
	})

	g.Go(func() error {
		sales, batchErr := s.internalClient.GetSalesByVendor(gCtx, ids, nil, nil)
		if batchErr != nil {
			s.log.Warn("GetSalesByVendor failed for single vendor — total_sales=0",
				zap.String("vendor_id", id), zap.Error(batchErr))
			return nil
		}
		salesMap = sales
		return nil
	})

	_ = g.Wait()

	totalSales := "0"
	if s, ok := salesMap[id]; ok {
		totalSales = s.TotalSales
	}

	return &dto.VendorFullDTO{
		ID:                 upstream.ID,
		Name:               upstream.Name,
		Slug:               upstream.Slug,
		OwnerEmail:         upstream.OwnerEmail,
		Description:        upstream.Description,
		VerificationStatus: upstream.VerificationStatus,
		Status:             upstream.Status,
		Rating:             upstream.Rating,
		ReviewCount:        upstream.ReviewCount,
		ProductCount:       productCounts[id],
		TotalSales:         totalSales,
		CommissionRate:     upstream.CommissionRate,
		VerificationNotes:  upstream.VerificationNotes,
		VerifiedAt:         upstream.VerifiedAt,
		VerifiedByAdminID:  upstream.VerifiedByAdminID,
		Documents:          upstream.Documents,
		CreatedAt:          upstream.CreatedAt,
		UpdatedAt:          upstream.UpdatedAt,
	}, nil
}

// -----------------------------------------------------------------------
// ApproveVendor
// -----------------------------------------------------------------------

// ApproveVendor calls upstream approve and writes a semantic audit log row
// with a before/after diff on verification_status and notes.
// Returns ErrStateConflict when the vendor is not in 'pending' state.
func (s *vendorAdminService) ApproveVendor(ctx context.Context, adminID uuid.UUID, id, notes string) error {
	// Capture before-state.
	before, err := s.internalClient.GetVendorFull(ctx, id)
	if err != nil {
		return fmt.Errorf("fetch vendor before approve: %w", err)
	}

	if err := s.internalClient.ApproveVendor(ctx, adminID.String(), id, notes); err != nil {
		if errors.Is(err, client.ErrVendorStateConflict) {
			return ErrStateConflict
		}
		return fmt.Errorf("approve vendor upstream: %w", err)
	}

	var notesAfter interface{} = notes
	if notes == "" {
		notesAfter = nil
	}
	payload := map[string]any{
		"verification_status": map[string]any{
			"before": before.VerificationStatus,
			"after":  "approved",
		},
		"notes": map[string]any{
			"before": nil,
			"after":  notesAfter,
		},
	}
	if auditErr := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       "vendor.approve",
		ResourceType: "vendor",
		ResourceID:   id,
		Payload:      payload,
	}); auditErr != nil {
		s.log.Warn("failed to write approve audit log", zap.String("vendor_id", id), zap.Error(auditErr))
	}

	// Publish vendor.approved event for notification-service.
	// Non-fatal: log warning if the broker is unavailable.
	if pubErr := s.publisher.PublishVendorEvent(ctx, VendorEvent{
		EventType: "vendor.approved",
		VendorID:  id,
		AdminID:   adminID.String(),
		Notes:     notes,
		SchemaVer: 1,
	}); pubErr != nil {
		s.log.Warn("failed to publish vendor.approved event",
			zap.String("vendor_id", id), zap.Error(pubErr))
	}

	s.invalidateVendorListCache(ctx, "approve")
	return nil
}

// -----------------------------------------------------------------------
// RejectVendor
// -----------------------------------------------------------------------

// RejectVendor calls upstream reject and writes an audit log row.
// Returns ErrStateConflict when the vendor is not in 'pending' state.
func (s *vendorAdminService) RejectVendor(ctx context.Context, adminID uuid.UUID, id, reason string) error {
	before, err := s.internalClient.GetVendorFull(ctx, id)
	if err != nil {
		return fmt.Errorf("fetch vendor before reject: %w", err)
	}

	if err := s.internalClient.RejectVendor(ctx, adminID.String(), id, reason); err != nil {
		if errors.Is(err, client.ErrVendorStateConflict) {
			return ErrStateConflict
		}
		return fmt.Errorf("reject vendor upstream: %w", err)
	}

	payload := map[string]any{
		"verification_status": map[string]any{
			"before": before.VerificationStatus,
			"after":  "rejected",
		},
		"reason": map[string]any{
			"before": nil,
			"after":  reason,
		},
	}
	if auditErr := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       "vendor.reject",
		ResourceType: "vendor",
		ResourceID:   id,
		Payload:      payload,
	}); auditErr != nil {
		s.log.Warn("failed to write reject audit log", zap.String("vendor_id", id), zap.Error(auditErr))
	}

	// Publish vendor.rejected event for notification-service.
	if pubErr := s.publisher.PublishVendorEvent(ctx, VendorEvent{
		EventType: "vendor.rejected",
		VendorID:  id,
		AdminID:   adminID.String(),
		Reason:    reason,
		SchemaVer: 1,
	}); pubErr != nil {
		s.log.Warn("failed to publish vendor.rejected event",
			zap.String("vendor_id", id), zap.Error(pubErr))
	}

	s.invalidateVendorListCache(ctx, "reject")
	return nil
}

// -----------------------------------------------------------------------
// SuspendVendor
// -----------------------------------------------------------------------

// SuspendVendor calls upstream suspend and writes an audit log row.
// Returns ErrStateConflict when the vendor is not in 'approved' state.
func (s *vendorAdminService) SuspendVendor(ctx context.Context, adminID uuid.UUID, id, reason string) error {
	before, err := s.internalClient.GetVendorFull(ctx, id)
	if err != nil {
		return fmt.Errorf("fetch vendor before suspend: %w", err)
	}

	if err := s.internalClient.SuspendVendor(ctx, adminID.String(), id, reason); err != nil {
		if errors.Is(err, client.ErrVendorStateConflict) {
			return ErrStateConflict
		}
		return fmt.Errorf("suspend vendor upstream: %w", err)
	}

	payload := map[string]any{
		"verification_status": map[string]any{
			"before": before.VerificationStatus,
			"after":  "suspended",
		},
		"reason": map[string]any{
			"before": nil,
			"after":  reason,
		},
	}
	if auditErr := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       "vendor.suspend",
		ResourceType: "vendor",
		ResourceID:   id,
		Payload:      payload,
	}); auditErr != nil {
		s.log.Warn("failed to write suspend audit log", zap.String("vendor_id", id), zap.Error(auditErr))
	}

	// Publish vendor.suspended event for notification-service.
	if pubErr := s.publisher.PublishVendorEvent(ctx, VendorEvent{
		EventType: "vendor.suspended",
		VendorID:  id,
		AdminID:   adminID.String(),
		Reason:    reason,
		SchemaVer: 1,
	}); pubErr != nil {
		s.log.Warn("failed to publish vendor.suspended event",
			zap.String("vendor_id", id), zap.Error(pubErr))
	}

	s.invalidateVendorListCache(ctx, "suspend")
	return nil
}

// -----------------------------------------------------------------------
// ActivateVendor
// -----------------------------------------------------------------------

// ActivateVendor calls upstream activate and writes an audit log row.
// Returns ErrStateConflict when the vendor is not in 'suspended' state.
func (s *vendorAdminService) ActivateVendor(ctx context.Context, adminID uuid.UUID, id string) error {
	before, err := s.internalClient.GetVendorFull(ctx, id)
	if err != nil {
		return fmt.Errorf("fetch vendor before activate: %w", err)
	}

	if err := s.internalClient.ActivateVendor(ctx, adminID.String(), id); err != nil {
		if errors.Is(err, client.ErrVendorStateConflict) {
			return ErrStateConflict
		}
		return fmt.Errorf("activate vendor upstream: %w", err)
	}

	payload := map[string]any{
		"verification_status": map[string]any{
			"before": before.VerificationStatus,
			"after":  "approved",
		},
	}
	if auditErr := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       "vendor.activate",
		ResourceType: "vendor",
		ResourceID:   id,
		Payload:      payload,
	}); auditErr != nil {
		s.log.Warn("failed to write activate audit log", zap.String("vendor_id", id), zap.Error(auditErr))
	}

	s.invalidateVendorListCache(ctx, "activate")
	return nil
}

// -----------------------------------------------------------------------
// UpdateCommission
// -----------------------------------------------------------------------

// UpdateCommission fetches the current commission rate, calls upstream update,
// then writes an audit log row only when the rate actually changed.
func (s *vendorAdminService) UpdateCommission(ctx context.Context, adminID uuid.UUID, id string, rate float64) error {
	before, err := s.internalClient.GetVendorFull(ctx, id)
	if err != nil {
		return fmt.Errorf("fetch vendor before commission update: %w", err)
	}

	if err := s.internalClient.UpdateVendorCommission(ctx, adminID.String(), id, rate); err != nil {
		if errors.Is(err, client.ErrVendorStateConflict) {
			return ErrStateConflict
		}
		return fmt.Errorf("update commission upstream: %w", err)
	}

	// Skip audit when rate is unchanged.
	if before.CommissionRate == rate {
		return nil
	}

	payload := map[string]any{
		"commission_rate": map[string]any{
			"before": before.CommissionRate,
			"after":  rate,
		},
	}
	if auditErr := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       "vendor.update_commission",
		ResourceType: "vendor",
		ResourceID:   id,
		Payload:      payload,
	}); auditErr != nil {
		s.log.Warn("failed to write commission audit log", zap.String("vendor_id", id), zap.Error(auditErr))
	}

	s.invalidateVendorListCache(ctx, "update_commission")
	return nil
}
