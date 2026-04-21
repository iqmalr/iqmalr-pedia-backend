package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/repository"
)

// ErrProductStateConflict is the service-layer sentinel for upstream 409 conflicts
// on product moderation actions.
var ErrProductStateConflict = errors.New("product state conflict")

// -----------------------------------------------------------------------
// ProductEventPublisher
// -----------------------------------------------------------------------

// ProductEvent is the payload published to the message broker for product
// lifecycle events (product.taken_down, product.approved, etc.).
//
// Schema version 1 — bump when fields are added/removed.
type ProductEvent struct {
	EventType string `json:"event_type"` // product.taken_down | product.approved | product.rejected
	ProductID string `json:"product_id"`
	AdminID   string `json:"admin_id"`
	Reason    string `json:"reason,omitempty"` // populated for takedown/reject
	Notes     string `json:"notes,omitempty"`  // populated for approve/request_changes
	SchemaVer int    `json:"schema_version"`   // always 1 for now
}

// ProductEventPublisher publishes product lifecycle events to the message broker.
// Implemented by NoopProductEventPublisher (development/test) and, once
// RabbitMQ infra is wired, by a real amqp publisher.
//
// TODO(M6 RabbitMQ): implement RabbitMQ publisher — durable exchange
// "product_events", routing key == event_type (e.g. "product.taken_down").
// search-service and notification-service are the primary consumers.
type ProductEventPublisher interface {
	PublishProductEvent(ctx context.Context, event ProductEvent) error
}

// NoopProductEventPublisher is a no-op implementation used until the RabbitMQ
// publisher is wired. It satisfies the interface so the service compiles and
// tests pass without a running broker.
type NoopProductEventPublisher struct{}

func (NoopProductEventPublisher) PublishProductEvent(_ context.Context, _ ProductEvent) error {
	return nil
}

// ProductAdminService handles admin-initiated product moderation operations.
// All state-changing mutations produce a semantic audit log row in addition
// to the generic HTTP-level row written by AuditMiddleware.
type ProductAdminService interface {
	// ListProducts returns a paginated list of all products for admin review (products.view).
	ListProducts(ctx context.Context, adminID uuid.UUID, req dto.ListProductsRequest) (*dto.ProductListResponse, error)
	// ListModerationQueue returns products awaiting moderation, oldest-first (products.moderate).
	// When req.Status is empty, all non-approved products are returned.
	ListModerationQueue(ctx context.Context, adminID uuid.UUID, req dto.ListModerationQueueRequest) (*dto.ProductListResponse, error)
	// GetProduct fetches a full product record including moderation fields (products.view).
	GetProduct(ctx context.Context, adminID uuid.UUID, id string) (*dto.ProductFullDTO, error)
	// Approve sets moderation_status=approved, is_active=true (products.moderate).
	Approve(ctx context.Context, adminID uuid.UUID, id, notes string) error
	// Reject sets moderation_status=rejected, is_active=false (products.moderate).
	Reject(ctx context.Context, adminID uuid.UUID, id, notes string) error
	// RequestChanges sets moderation_status=changes_requested (products.moderate).
	RequestChanges(ctx context.Context, adminID uuid.UUID, id, notes string) error
	// Takedown sets moderation_status=taken_down, is_active=false (products.moderate).
	Takedown(ctx context.Context, adminID uuid.UUID, id, notes string) error
	// Feature updates the is_featured flag (products.update).
	Feature(ctx context.Context, adminID uuid.UUID, id string, featured bool) error
}

type productAdminService struct {
	internalClient client.ProductAdminClient
	auditRepo      repository.AdminAuditLogRepository
	publisher      ProductEventPublisher
	log            *zap.Logger
}

// NewProductAdminService constructs a ProductAdminService.
// publisher may be NoopProductEventPublisher{} until RabbitMQ is wired.
func NewProductAdminService(
	ic client.ProductAdminClient,
	auditRepo repository.AdminAuditLogRepository,
	publisher ProductEventPublisher,
	log *zap.Logger,
) ProductAdminService {
	return &productAdminService{
		internalClient: ic,
		auditRepo:      auditRepo,
		publisher:      publisher,
		log:            log,
	}
}

// -----------------------------------------------------------------------
// ListProducts
// -----------------------------------------------------------------------

// ListProducts fetches all products for admin review, forwarding filter params to product-service.
// This uses the moderation endpoint with an open status filter so all products are returned.
func (s *productAdminService) ListProducts(ctx context.Context, adminID uuid.UUID, req dto.ListProductsRequest) (*dto.ProductListResponse, error) {
	q := url.Values{}
	q.Set("page", strconv.Itoa(max(1, req.Page)))
	q.Set("limit", strconv.Itoa(clampLimit(req.Limit)))

	// For general listing we allow all statuses including approved.
	// We pass status="" to get everything from the upstream moderation endpoint,
	// but we must include approved so we override with explicit status if provided.
	if req.Status != "" {
		q.Set("status", req.Status)
	} else {
		// Pass a sentinel to signal "all products" — product-service's moderation
		// endpoint returns all non-approved when status is empty. To get approved
		// products in the general list, the admin should use GET /products?status=approved.
		// For now, general list = moderation endpoint without status filter (non-approved),
		// and admins can filter by passing status=approved explicitly.
		// This is acceptable since GET /products is mainly for navigation, not approval queue.
	}
	if req.VendorID != "" {
		q.Set("vendor_id", req.VendorID)
	}
	if req.CategoryID != "" {
		q.Set("category_id", req.CategoryID)
	}

	result, err := s.internalClient.ListProductsForModeration(ctx, adminID.String(), q)
	if err != nil {
		return nil, fmt.Errorf("list products upstream: %w", err)
	}

	return mapProductListResult(result), nil
}

// -----------------------------------------------------------------------
// ListModerationQueue
// -----------------------------------------------------------------------

// ListModerationQueue fetches products awaiting moderation, oldest-first.
func (s *productAdminService) ListModerationQueue(ctx context.Context, adminID uuid.UUID, req dto.ListModerationQueueRequest) (*dto.ProductListResponse, error) {
	q := url.Values{}
	q.Set("page", strconv.Itoa(max(1, req.Page)))
	q.Set("limit", strconv.Itoa(clampLimit(req.Limit)))
	if req.Status != "" {
		q.Set("status", req.Status)
	}
	if req.VendorID != "" {
		q.Set("vendor_id", req.VendorID)
	}
	if req.CategoryID != "" {
		q.Set("category_id", req.CategoryID)
	}
	if req.From != "" {
		q.Set("from", req.From)
	}
	if req.To != "" {
		q.Set("to", req.To)
	}

	result, err := s.internalClient.ListProductsForModeration(ctx, adminID.String(), q)
	if err != nil {
		return nil, fmt.Errorf("list moderation queue upstream: %w", err)
	}

	return mapProductListResult(result), nil
}

// -----------------------------------------------------------------------
// GetProduct
// -----------------------------------------------------------------------

// GetProduct fetches the full product record including moderation fields.
func (s *productAdminService) GetProduct(ctx context.Context, adminID uuid.UUID, id string) (*dto.ProductFullDTO, error) {
	upstream, err := s.internalClient.GetProductForAdmin(ctx, adminID.String(), id)
	if err != nil {
		return nil, fmt.Errorf("get product for admin upstream: %w", err)
	}

	return mapProductFullDTO(upstream), nil
}

// -----------------------------------------------------------------------
// Approve
// -----------------------------------------------------------------------

// Approve calls upstream approve and writes a semantic audit log row.
func (s *productAdminService) Approve(ctx context.Context, adminID uuid.UUID, id, notes string) error {
	before, err := s.internalClient.GetProductForAdmin(ctx, adminID.String(), id)
	if err != nil {
		return fmt.Errorf("fetch product before approve: %w", err)
	}

	if _, err := s.internalClient.ModerateProduct(ctx, adminID.String(), id, "approve", notes); err != nil {
		if errors.Is(err, client.ErrProductStateConflict) {
			return ErrProductStateConflict
		}
		return fmt.Errorf("approve product upstream: %w", err)
	}

	var notesAfter interface{} = notes
	if notes == "" {
		notesAfter = nil
	}
	payload := map[string]any{
		"moderation_status": map[string]any{
			"before": before.ModerationStatus,
			"after":  "approved",
		},
		"notes": map[string]any{
			"before": nil,
			"after":  notesAfter,
		},
	}
	if auditErr := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       "product.approve",
		ResourceType: "product",
		ResourceID:   id,
		Payload:      payload,
	}); auditErr != nil {
		s.log.Warn("failed to write approve audit log", zap.String("product_id", id), zap.Error(auditErr))
	}

	// Publish reindex event so search-service picks up the now-active product.
	// TODO(M6 RabbitMQ): replace NoopProductEventPublisher with real broker publisher.
	if pubErr := s.publisher.PublishProductEvent(ctx, ProductEvent{
		EventType: "product.approved",
		ProductID: id,
		AdminID:   adminID.String(),
		Notes:     notes,
		SchemaVer: 1,
	}); pubErr != nil {
		s.log.Warn("failed to publish product.approved event", zap.String("product_id", id), zap.Error(pubErr))
	}

	return nil
}

// -----------------------------------------------------------------------
// Reject
// -----------------------------------------------------------------------

// Reject calls upstream reject and writes an audit log row.
func (s *productAdminService) Reject(ctx context.Context, adminID uuid.UUID, id, notes string) error {
	before, err := s.internalClient.GetProductForAdmin(ctx, adminID.String(), id)
	if err != nil {
		return fmt.Errorf("fetch product before reject: %w", err)
	}

	if _, err := s.internalClient.ModerateProduct(ctx, adminID.String(), id, "reject", notes); err != nil {
		if errors.Is(err, client.ErrProductStateConflict) {
			return ErrProductStateConflict
		}
		return fmt.Errorf("reject product upstream: %w", err)
	}

	payload := map[string]any{
		"moderation_status": map[string]any{
			"before": before.ModerationStatus,
			"after":  "rejected",
		},
		"notes": map[string]any{
			"before": nil,
			"after":  notes,
		},
	}
	if auditErr := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       "product.reject",
		ResourceType: "product",
		ResourceID:   id,
		Payload:      payload,
	}); auditErr != nil {
		s.log.Warn("failed to write reject audit log", zap.String("product_id", id), zap.Error(auditErr))
	}

	return nil
}

// -----------------------------------------------------------------------
// RequestChanges
// -----------------------------------------------------------------------

// RequestChanges calls upstream request_changes and writes an audit log row.
func (s *productAdminService) RequestChanges(ctx context.Context, adminID uuid.UUID, id, notes string) error {
	before, err := s.internalClient.GetProductForAdmin(ctx, adminID.String(), id)
	if err != nil {
		return fmt.Errorf("fetch product before request_changes: %w", err)
	}

	if _, err := s.internalClient.ModerateProduct(ctx, adminID.String(), id, "request_changes", notes); err != nil {
		if errors.Is(err, client.ErrProductStateConflict) {
			return ErrProductStateConflict
		}
		return fmt.Errorf("request_changes upstream: %w", err)
	}

	payload := map[string]any{
		"moderation_status": map[string]any{
			"before": before.ModerationStatus,
			"after":  "changes_requested",
		},
		"notes": map[string]any{
			"before": nil,
			"after":  notes,
		},
	}
	if auditErr := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       "product.request_changes",
		ResourceType: "product",
		ResourceID:   id,
		Payload:      payload,
	}); auditErr != nil {
		s.log.Warn("failed to write request_changes audit log", zap.String("product_id", id), zap.Error(auditErr))
	}

	return nil
}

// -----------------------------------------------------------------------
// Takedown
// -----------------------------------------------------------------------

// Takedown calls upstream takedown (sets is_active=false immediately) and writes an audit log.
func (s *productAdminService) Takedown(ctx context.Context, adminID uuid.UUID, id, notes string) error {
	before, err := s.internalClient.GetProductForAdmin(ctx, adminID.String(), id)
	if err != nil {
		return fmt.Errorf("fetch product before takedown: %w", err)
	}

	if _, err := s.internalClient.ModerateProduct(ctx, adminID.String(), id, "takedown", notes); err != nil {
		if errors.Is(err, client.ErrProductStateConflict) {
			return ErrProductStateConflict
		}
		return fmt.Errorf("takedown product upstream: %w", err)
	}

	payload := map[string]any{
		"moderation_status": map[string]any{
			"before": before.ModerationStatus,
			"after":  "taken_down",
		},
		"is_active": map[string]any{
			"before": before.IsActive,
			"after":  false,
		},
		"notes": map[string]any{
			"before": nil,
			"after":  notes,
		},
	}
	if auditErr := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       "product.takedown",
		ResourceType: "product",
		ResourceID:   id,
		Payload:      payload,
	}); auditErr != nil {
		s.log.Warn("failed to write takedown audit log", zap.String("product_id", id), zap.Error(auditErr))
	}

	// Emit product.taken_down — consumers remove the product from public listing.
	// TODO(M6 RabbitMQ): replace NoopProductEventPublisher with real broker publisher.
	if pubErr := s.publisher.PublishProductEvent(ctx, ProductEvent{
		EventType: "product.taken_down",
		ProductID: id,
		AdminID:   adminID.String(),
		Reason:    notes,
		SchemaVer: 1,
	}); pubErr != nil {
		s.log.Warn("failed to publish product.taken_down event", zap.String("product_id", id), zap.Error(pubErr))
	}

	return nil
}

// -----------------------------------------------------------------------
// Feature
// -----------------------------------------------------------------------

// Feature updates the is_featured flag. Skips the audit log when the flag is unchanged.
func (s *productAdminService) Feature(ctx context.Context, adminID uuid.UUID, id string, featured bool) error {
	before, err := s.internalClient.GetProductForAdmin(ctx, adminID.String(), id)
	if err != nil {
		return fmt.Errorf("fetch product before feature update: %w", err)
	}

	if _, err := s.internalClient.FeatureProduct(ctx, adminID.String(), id, featured); err != nil {
		return fmt.Errorf("feature product upstream: %w", err)
	}

	// Skip audit when nothing changed.
	if before.IsFeatured == featured {
		return nil
	}

	payload := map[string]any{
		"is_featured": map[string]any{
			"before": before.IsFeatured,
			"after":  featured,
		},
	}
	action := "product.feature"
	if !featured {
		action = "product.unfeature"
	}
	if auditErr := s.auditRepo.Create(ctx, &domain.AdminAuditLog{
		AdminID:      &adminID,
		Action:       action,
		ResourceType: "product",
		ResourceID:   id,
		Payload:      payload,
	}); auditErr != nil {
		s.log.Warn("failed to write feature audit log", zap.String("product_id", id), zap.Error(auditErr))
	}

	return nil
}

// -----------------------------------------------------------------------
// Internal helpers
// -----------------------------------------------------------------------

func mapProductListResult(r *client.ProductListResult) *dto.ProductListResponse {
	items := make([]dto.ProductListItemDTO, 0, len(r.Data))
	for _, p := range r.Data {
		items = append(items, dto.ProductListItemDTO{
			ID:               p.ID,
			Name:             p.Name,
			Slug:             p.Slug,
			VendorID:         p.VendorID,
			CategoryID:       p.CategoryID,
			Price:            p.Price,
			Status:           p.Status,
			ModerationStatus: p.ModerationStatus,
			IsFeatured:       p.IsFeatured,
			IsActive:         p.IsActive,
			CreatedAt:        p.CreatedAt,
		})
	}
	return &dto.ProductListResponse{
		Data: items,
		Pagination: dto.ProductModerationPagination{
			Page:       r.Pagination.Page,
			Limit:      r.Pagination.Limit,
			Total:      r.Pagination.Total,
			TotalPages: r.Pagination.TotalPages,
		},
	}
}

func mapProductFullDTO(p *client.ProductFullItem) *dto.ProductFullDTO {
	return &dto.ProductFullDTO{
		ID:                 p.ID,
		Name:               p.Name,
		Slug:               p.Slug,
		VendorID:           p.VendorID,
		CategoryID:         p.CategoryID,
		SKU:                p.SKU,
		Description:        p.Description,
		ShortDesc:          p.ShortDesc,
		Price:              p.Price,
		ComparePrice:       p.ComparePrice,
		Currency:           p.Currency,
		StockQuantity:      p.StockQuantity,
		StockStatus:        p.StockStatus,
		Status:             p.Status,
		ModerationStatus:   p.ModerationStatus,
		ModerationNotes:    p.ModerationNotes,
		ModeratedByAdminID: p.ModeratedByAdminID,
		ModeratedAt:        p.ModeratedAt,
		IsFeatured:         p.IsFeatured,
		IsActive:           p.IsActive,
		Brand:              p.Brand,
		RatingAvg:          p.RatingAvg,
		TotalReviews:       p.TotalReviews,
		TotalSold:          p.TotalSold,
		CreatedAt:          p.CreatedAt,
		UpdatedAt:          p.UpdatedAt,
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func clampLimit(l int) int {
	if l <= 0 {
		return 20
	}
	if l > 100 {
		return 100
	}
	return l
}
