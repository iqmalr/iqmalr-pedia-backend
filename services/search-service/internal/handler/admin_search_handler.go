package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/service"
)

type AdminSearchHandler struct {
	svc *service.SearchService
}

func NewAdminSearchHandler(svc *service.SearchService) *AdminSearchHandler {
	return &AdminSearchHandler{svc: svc}
}

func (h *AdminSearchHandler) ListSynonyms(c *gin.Context) {
	list, err := h.svc.ListSynonyms(c.Request.Context())
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	if list == nil {
		list = []repository.SynonymRow{}
	}
	SuccessResponse(c, http.StatusOK, "Synonyms retrieved successfully", gin.H{"synonyms": list})
}

func (h *AdminSearchHandler) AddSynonyms(c *gin.Context) {
	var req dto.SynonymsAddRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_FILTER", err.Error())
		return
	}
	if len(req.Terms) < 2 {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_FILTER", "at least two terms required")
		return
	}
	row, err := h.svc.AddSynonyms(c.Request.Context(), req.Terms)
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_FILTER", err.Error())
		return
	}
	SuccessResponse(c, http.StatusCreated, "Synonyms added successfully", gin.H{"synonym": row})
}

func (h *AdminSearchHandler) DeleteSynonym(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_FILTER", "invalid id")
		return
	}
	if err := h.svc.DeleteSynonym(c.Request.Context(), id); err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Synonym set removed successfully", gin.H{})
}

func (h *AdminSearchHandler) ListStopWords(c *gin.Context) {
	list, err := h.svc.ListStopWords(c.Request.Context())
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	if list == nil {
		list = []repository.StopWordRow{}
	}
	SuccessResponse(c, http.StatusOK, "Stop words retrieved successfully", gin.H{"stop_words": list})
}

func (h *AdminSearchHandler) AddStopWords(c *gin.Context) {
	var req dto.StopWordsAddRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_FILTER", err.Error())
		return
	}
	n, err := h.svc.AddStopWords(c.Request.Context(), req.Words)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusCreated, "Stop words added successfully", gin.H{"inserted": n})
}

func (h *AdminSearchHandler) DeleteStopWord(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_FILTER", "invalid id")
		return
	}
	if err := h.svc.DeleteStopWord(c.Request.Context(), id); err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Stop word removed successfully", gin.H{})
}

func (h *AdminSearchHandler) ListBoost(c *gin.Context) {
	list, err := h.svc.ListFieldBoosts(c.Request.Context())
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Ranking boost configuration retrieved successfully", gin.H{
		"fields": list,
		"note":   "Nilai dipakai oleh pipeline query search setelah di-wire ke builder; simpanan di PostgreSQL (M3).",
	})
}

func (h *AdminSearchHandler) UpdateBoost(c *gin.Context) {
	var req dto.FieldBoostUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_FILTER", err.Error())
		return
	}
	if err := h.svc.UpsertFieldBoosts(c.Request.Context(), req.Fields); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_FILTER", err.Error())
		return
	}
	list, _ := h.svc.ListFieldBoosts(c.Request.Context())
	SuccessResponse(c, http.StatusOK, "Ranking boost updated successfully", gin.H{"fields": list})
}

func (h *AdminSearchHandler) Analytics(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))
	summary, err := h.svc.AdminAnalytics(c.Request.Context(), days)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Search analytics retrieved successfully", summary)
}
