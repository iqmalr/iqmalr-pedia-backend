package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia/admin-service/internal/service"
)

// SeedHandler handles seed management endpoints.
type SeedHandler struct {
	resetSvc *service.SeedResetService
}

func NewSeedHandler(resetSvc *service.SeedResetService) *SeedHandler {
	return &SeedHandler{resetSvc: resetSvc}
}

// ResetSeed handles POST /api/v1/admin/seed/reset
// Truncates all seed data across every service database.
func (h *SeedHandler) ResetSeed(c *gin.Context) {
	results, err := h.resetSvc.ResetAll(c.Request.Context())

	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "SEED_RESET_ERROR", "some databases failed to reset", nil)
		c.Set("seed_results", results)
		return
	}

	SuccessResponse(c, http.StatusOK, "all seed data cleared", gin.H{
		"results": results,
	})
}
