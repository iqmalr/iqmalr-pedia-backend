package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/vendor-service/internal/repository"
)

// vendorManagementRepo is the full interface the internal handler needs from VendorRepository.
type vendorManagementRepo interface {
	// stats (task 02)
	GetStats(ctx context.Context, from, to time.Time) (repository.VendorStatsResult, error)
	GetPendingCount(ctx context.Context) (int64, error)

	// vendor management (task 04)
	CheckActive(ctx context.Context, id uuid.UUID) (verificationStatus string, isActive bool, found bool, err error)
	ListWithFilters(ctx context.Context, f repository.ListVendorsFilter) ([]domain.VendorStore, int64, error)
	GetFull(ctx context.Context, id uuid.UUID) (*domain.VendorStore, error)
	Approve(ctx context.Context, id, adminID uuid.UUID, notes string) error
	Reject(ctx context.Context, id, adminID uuid.UUID, reason string) error
	Suspend(ctx context.Context, id, adminID uuid.UUID, reason string) error
	Activate(ctx context.Context, id, adminID uuid.UUID) error
	UpdateCommission(ctx context.Context, id uuid.UUID, rate float64) error

	// performance report (task 08)
	GetPerformance(ctx context.Context, f repository.VendorPerformanceFilter) ([]repository.VendorPerformanceRow, int64, error)
}

// VendorInternalHandler exposes aggregate stats and management endpoints for admin-service consumption.
type VendorInternalHandler struct {
	vendorRepo vendorManagementRepo
}

// NewVendorInternalHandler constructs a VendorInternalHandler.
func NewVendorInternalHandler(vendorRepo vendorManagementRepo) *VendorInternalHandler {
	return &VendorInternalHandler{vendorRepo: vendorRepo}
}

// parseVendorTimeParam parses a query parameter as RFC3339; aborts with 400 on failure.
func parseVendorTimeParam(c *gin.Context, param string) (time.Time, bool) {
	raw := strings.TrimSpace(c.Query(param))
	if raw == "" {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_PARAM", "query param '"+param+"' is required (RFC3339)")
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_PARAM", "query param '"+param+"' must be RFC3339 (e.g. 2024-01-01T00:00:00Z)")
		return time.Time{}, false
	}
	return t, true
}

// requireAdminID reads and validates X-Admin-Id header; returns uuid.Nil + false and writes 400 on failure.
func requireAdminID(c *gin.Context) (uuid.UUID, bool) {
	raw := strings.TrimSpace(c.GetHeader("X-Admin-Id"))
	if raw == "" {
		ErrorResponse(c, http.StatusBadRequest, "MISSING_ADMIN_ID", "X-Admin-Id header is required")
		return uuid.Nil, false
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_ADMIN_ID", "X-Admin-Id must be a valid UUID")
		return uuid.Nil, false
	}
	return id, true
}

// parseVendorID parses :id path param; writes 400 on failure.
func parseVendorID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_ID", "vendor id must be a valid UUID")
		return uuid.Nil, false
	}
	return id, true
}

// --------------------------------------------------------------------------
// Task 02 endpoints (stats)
// --------------------------------------------------------------------------

// GetVendorStats godoc
// GET /internal/vendors/stats?from=RFC3339&to=RFC3339
func (h *VendorInternalHandler) GetVendorStats(c *gin.Context) {
	from, ok := parseVendorTimeParam(c, "from")
	if !ok {
		return
	}
	to, ok := parseVendorTimeParam(c, "to")
	if !ok {
		return
	}

	stats, err := h.vendorRepo.GetStats(c.Request.Context(), from, to)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch vendor stats")
		return
	}

	SuccessResponse(c, http.StatusOK, "ok", gin.H{
		"total_vendors":    stats.TotalVendors,
		"new_vendors":      stats.NewVendors,
		"approved_vendors": stats.ApprovedVendors,
	})
}

// GetVendorPendingCount godoc
// GET /internal/vendors/pending-count
func (h *VendorInternalHandler) GetVendorPendingCount(c *gin.Context) {
	count, err := h.vendorRepo.GetPendingCount(c.Request.Context())
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch pending vendor count")
		return
	}

	SuccessResponse(c, http.StatusOK, "ok", gin.H{"count": count})
}

// --------------------------------------------------------------------------
// Task 04 endpoints (vendor management)
// --------------------------------------------------------------------------

// CheckVendorActive godoc
// GET /internal/vendors/:id/check-active
func (h *VendorInternalHandler) CheckVendorActive(c *gin.Context) {
	id, ok := parseVendorID(c)
	if !ok {
		return
	}

	verificationStatus, isActive, found, err := h.vendorRepo.CheckActive(c.Request.Context(), id)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to check vendor status")
		return
	}
	if !found {
		ErrorResponse(c, http.StatusNotFound, "VENDOR_NOT_FOUND", "vendor not found")
		return
	}

	SuccessResponse(c, http.StatusOK, "ok", gin.H{
		"vendor_id":           id.String(),
		"is_active":           isActive,
		"verification_status": verificationStatus,
	})
}

// internalVendorListItem is the response shape for the admin vendor list.
type internalVendorListItem struct {
	ID                 uuid.UUID  `json:"id"`
	Name               string     `json:"name"`
	Slug               string     `json:"slug"`
	OwnerEmail         string     `json:"owner_email"`
	VerificationStatus string     `json:"verification_status"`
	Status             string     `json:"status"`
	Rating             float64    `json:"rating"`
	ReviewCount        int        `json:"review_count"`
	CommissionRate     float64    `json:"commission_rate"`
	CreatedAt          time.Time  `json:"created_at"`
	VerifiedAt         *time.Time `json:"verified_at"`
}

// ListVendors godoc
// GET /internal/vendors?page=1&limit=20&search=...&verification_status=...&status=...&sort=...&order=...
func (h *VendorInternalHandler) ListVendors(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	f := repository.ListVendorsFilter{
		Search:             strings.TrimSpace(c.Query("search")),
		VerificationStatus: strings.TrimSpace(c.Query("verification_status")),
		Status:             strings.TrimSpace(c.Query("status")),
		Sort:               strings.TrimSpace(c.Query("sort")),
		Order:              strings.TrimSpace(c.Query("order")),
		Offset:             offset,
		Limit:              limit,
	}

	vendors, total, err := h.vendorRepo.ListWithFilters(c.Request.Context(), f)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list vendors")
		return
	}

	items := make([]internalVendorListItem, 0, len(vendors))
	for _, v := range vendors {
		items = append(items, internalVendorListItem{
			ID:                 v.ID,
			Name:               v.Name,
			Slug:               v.Slug,
			OwnerEmail:         v.ContactEmail,
			VerificationStatus: v.VerificationStatus,
			Status:             v.Status,
			Rating:             v.RatingAvg,
			ReviewCount:        v.TotalReviews,
			CommissionRate:     v.CommissionRate,
			CreatedAt:          v.CreatedAt,
			VerifiedAt:         v.VerifiedAt,
		})
	}

	totalPages := int(total) / limit
	if int(total)%limit != 0 {
		totalPages++
	}

	SuccessResponse(c, http.StatusOK, "ok", gin.H{
		"data": items,
		"pagination": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": totalPages,
		},
	})
}

// internalVendorFull is the complete vendor detail response for the admin.
type internalVendorFull struct {
	ID                  uuid.UUID  `json:"id"`
	Name                string     `json:"name"`
	Slug                string     `json:"slug"`
	OwnerEmail          string     `json:"owner_email"`
	Description         string     `json:"description"`
	VerificationStatus  string     `json:"verification_status"`
	Status              string     `json:"status"`
	Rating              float64    `json:"rating"`
	ReviewCount         int        `json:"review_count"`
	CommissionRate      float64    `json:"commission_rate"`
	VerificationNotes   *string    `json:"verification_notes"`
	VerifiedAt          *time.Time `json:"verified_at"`
	VerifiedByAdminID   *uuid.UUID `json:"verified_by_admin_id"`
	Documents           []struct{} `json:"documents"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

// GetVendorFull godoc
// GET /internal/vendors/:id/full
func (h *VendorInternalHandler) GetVendorFull(c *gin.Context) {
	id, ok := parseVendorID(c)
	if !ok {
		return
	}

	v, err := h.vendorRepo.GetFull(c.Request.Context(), id)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch vendor")
		return
	}
	if v == nil {
		ErrorResponse(c, http.StatusNotFound, "VENDOR_NOT_FOUND", "vendor not found")
		return
	}

	// TODO(M6): vendor document storage not yet implemented — documents always returns empty array.
	resp := internalVendorFull{
		ID:                 v.ID,
		Name:               v.Name,
		Slug:               v.Slug,
		OwnerEmail:         v.ContactEmail,
		Description:        v.Description,
		VerificationStatus: v.VerificationStatus,
		Status:             v.Status,
		Rating:             v.RatingAvg,
		ReviewCount:        v.TotalReviews,
		CommissionRate:     v.CommissionRate,
		VerificationNotes:  v.VerificationNotes,
		VerifiedAt:         v.VerifiedAt,
		VerifiedByAdminID:  v.VerifiedByAdminID,
		Documents:          []struct{}{},
		CreatedAt:          v.CreatedAt,
		UpdatedAt:          v.UpdatedAt,
	}

	SuccessResponse(c, http.StatusOK, "ok", resp)
}

// GetVendorDocuments godoc
// GET /internal/vendors/:id/documents
func (h *VendorInternalHandler) GetVendorDocuments(c *gin.Context) {
	_, ok := parseVendorID(c)
	if !ok {
		return
	}
	// TODO(M6): vendor document storage not yet implemented — returns empty array.
	SuccessResponse(c, http.StatusOK, "ok", gin.H{"documents": []struct{}{}})
}

// approveBody is the request body for POST /internal/vendors/:id/approve.
type approveBody struct {
	Notes string `json:"notes"`
}

// ApproveVendor godoc
// POST /internal/vendors/:id/approve
func (h *VendorInternalHandler) ApproveVendor(c *gin.Context) {
	id, ok := parseVendorID(c)
	if !ok {
		return
	}
	adminID, ok := requireAdminID(c)
	if !ok {
		return
	}

	var body approveBody
	if err := c.ShouldBindJSON(&body); err != nil {
		// notes is optional; tolerate missing body
		body = approveBody{}
	}

	err := h.vendorRepo.Approve(c.Request.Context(), id, adminID, body.Notes)
	if err != nil {
		if errors.Is(err, repository.ErrVendorStateConflict) {
			ErrorResponse(c, http.StatusConflict, "STATE_CONFLICT", "vendor must be in 'pending' state to approve")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to approve vendor")
		return
	}

	// TODO(M6 RabbitMQ): publish vendor.approved event for notification-service

	SuccessResponse(c, http.StatusOK, "approved", gin.H{"vendor_id": id.String()})
}

// rejectBody is the request body for POST /internal/vendors/:id/reject.
type rejectBody struct {
	Reason string `json:"reason"`
}

// RejectVendor godoc
// POST /internal/vendors/:id/reject
func (h *VendorInternalHandler) RejectVendor(c *gin.Context) {
	id, ok := parseVendorID(c)
	if !ok {
		return
	}
	adminID, ok := requireAdminID(c)
	if !ok {
		return
	}

	var body rejectBody
	if err := c.ShouldBindJSON(&body); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_BODY", "request body must be valid JSON with 'reason' field")
		return
	}
	if strings.TrimSpace(body.Reason) == "" {
		ErrorResponse(c, http.StatusBadRequest, "MISSING_REASON", "'reason' is required for rejection")
		return
	}

	err := h.vendorRepo.Reject(c.Request.Context(), id, adminID, body.Reason)
	if err != nil {
		if errors.Is(err, repository.ErrVendorStateConflict) {
			ErrorResponse(c, http.StatusConflict, "STATE_CONFLICT", "vendor must be in 'pending' state to reject")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to reject vendor")
		return
	}

	// TODO(M6 RabbitMQ): publish vendor.rejected event for notification-service

	SuccessResponse(c, http.StatusOK, "rejected", gin.H{"vendor_id": id.String()})
}

// suspendBody is the request body for POST /internal/vendors/:id/suspend.
type suspendBody struct {
	Reason string `json:"reason"`
}

// SuspendVendor godoc
// POST /internal/vendors/:id/suspend
func (h *VendorInternalHandler) SuspendVendor(c *gin.Context) {
	id, ok := parseVendorID(c)
	if !ok {
		return
	}
	adminID, ok := requireAdminID(c)
	if !ok {
		return
	}

	var body suspendBody
	if err := c.ShouldBindJSON(&body); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_BODY", "request body must be valid JSON with 'reason' field")
		return
	}
	if strings.TrimSpace(body.Reason) == "" {
		ErrorResponse(c, http.StatusBadRequest, "MISSING_REASON", "'reason' is required for suspension")
		return
	}

	err := h.vendorRepo.Suspend(c.Request.Context(), id, adminID, body.Reason)
	if err != nil {
		if errors.Is(err, repository.ErrVendorStateConflict) {
			ErrorResponse(c, http.StatusConflict, "STATE_CONFLICT", "vendor must be in 'approved' state to suspend")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to suspend vendor")
		return
	}

	// TODO(M6 RabbitMQ): publish vendor.suspended event for notification-service

	SuccessResponse(c, http.StatusOK, "suspended", gin.H{"vendor_id": id.String()})
}

// ActivateVendor godoc
// POST /internal/vendors/:id/activate
func (h *VendorInternalHandler) ActivateVendor(c *gin.Context) {
	id, ok := parseVendorID(c)
	if !ok {
		return
	}
	adminID, ok := requireAdminID(c)
	if !ok {
		return
	}

	err := h.vendorRepo.Activate(c.Request.Context(), id, adminID)
	if err != nil {
		if errors.Is(err, repository.ErrVendorStateConflict) {
			ErrorResponse(c, http.StatusConflict, "STATE_CONFLICT", "vendor must be in 'suspended' state to activate")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to activate vendor")
		return
	}

	SuccessResponse(c, http.StatusOK, "activated", gin.H{"vendor_id": id.String()})
}

// commissionBody is the request body for PUT /internal/vendors/:id/commission.
type commissionBody struct {
	Rate *float64 `json:"rate"`
}

// UpdateCommission godoc
// PUT /internal/vendors/:id/commission
func (h *VendorInternalHandler) UpdateCommission(c *gin.Context) {
	id, ok := parseVendorID(c)
	if !ok {
		return
	}

	var body commissionBody
	if err := c.ShouldBindJSON(&body); err != nil || body.Rate == nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_BODY", "request body must contain 'rate' (number)")
		return
	}
	rate := *body.Rate
	if rate < 0 || rate > 100 {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_RATE", "commission rate must be between 0 and 100")
		return
	}

	err := h.vendorRepo.UpdateCommission(c.Request.Context(), id, rate)
	if err != nil {
		if errors.Is(err, repository.ErrVendorNotFound) {
			ErrorResponse(c, http.StatusNotFound, "VENDOR_NOT_FOUND", "vendor not found")
			return
		}
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update commission rate")
		return
	}

	SuccessResponse(c, http.StatusOK, "commission updated", gin.H{
		"vendor_id":       id.String(),
		"commission_rate": rate,
	})
}

// --------------------------------------------------------------------------
// Task 08 endpoints (vendor performance report)
// --------------------------------------------------------------------------

// GetVendorPerformance godoc
// GET /internal/vendors/performance?from=RFC3339&to=RFC3339&page=1&limit=50&sort=name&order=asc
//
// avg_response_time_hours is always 0.0 — no backing column exists yet (TODO M6).
func (h *VendorInternalHandler) GetVendorPerformance(c *gin.Context) {
	from, ok := parseVendorTimeParam(c, "from")
	if !ok {
		return
	}
	to, ok := parseVendorTimeParam(c, "to")
	if !ok {
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 50
	}

	f := repository.VendorPerformanceFilter{
		From:  from,
		To:    to,
		Page:  page,
		Limit: limit,
		Sort:  strings.TrimSpace(c.Query("sort")),
		Order: strings.TrimSpace(c.Query("order")),
	}

	rows, total, err := h.vendorRepo.GetPerformance(c.Request.Context(), f)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch vendor performance")
		return
	}

	totalPages := int(total) / limit
	if int(total)%limit != 0 {
		totalPages++
	}

	SuccessResponse(c, http.StatusOK, "ok", gin.H{
		"data": rows,
		"pagination": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": totalPages,
		},
	})
}
