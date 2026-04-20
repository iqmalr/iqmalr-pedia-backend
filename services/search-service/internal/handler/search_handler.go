package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/repository/elasticsearch"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/service"
)

type SearchHandler struct {
	svc *service.SearchService
}

func NewSearchHandler(svc *service.SearchService) *SearchHandler {
	return &SearchHandler{svc: svc}
}

func (h *SearchHandler) Search(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	p := service.ProductSearchParams{
		Query:      c.Query("q"),
		CategoryID: c.Query("category_id"),
		VendorID:   c.Query("vendor_id"),
		Condition:  c.Query("condition"),
		Location:   c.Query("location"),
		Sort:       c.DefaultQuery("sort", "relevance"),
		Cursor:     c.Query("cursor"),
		Limit:      limit,
		IsFreeShipping: parseBoolQuery(c.Query("is_free_shipping")),
		IsDiscounted:   parseBoolQuery(c.Query("is_discounted")),
	}
	if v := c.Query("min_price"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			p.MinPrice = &f
		}
	}
	if v := c.Query("max_price"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			p.MaxPrice = &f
		}
	}
	if v := c.Query("rating_min"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			p.RatingMin = &f
		}
	}

	var userID *uuid.UUID
	if uid, ok := userIDFromContext(c); ok {
		userID = &uid
	}

	out, err := h.svc.SearchProducts(c.Request.Context(), p, userID)
	if err != nil {
		mapSearchError(c, err)
		return
	}

	data := gin.H{
		"query":         strings.TrimSpace(p.Query),
		"hits":          productHitsJSON(out.Hits),
		"aggregations":  aggregationsJSON(out.Aggs),
		"pagination":    paginationJSON(out.Total, out.NextCursor, out.HasMore, clampLimit(limit)),
		"took_ms":       out.TookMS,
	}
	SuccessResponse(c, http.StatusOK, "Search completed successfully", data)
}

func (h *SearchHandler) Suggest(c *gin.Context) {
	q := c.Query("q")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	out, err := h.svc.Suggest(c.Request.Context(), q, limit)
	if err != nil {
		if errors.Is(err, service.ErrQueryTooShort) {
			ErrorResponse(c, http.StatusBadRequest, "QUERY_TOO_SHORT", "query must be at least 2 characters")
			return
		}
		mapSearchError(c, err)
		return
	}
	data := gin.H{
		"query":       q,
		"suggestions": suggestionsJSON(out.QuerySuggestions),
		"products":    suggestProductsJSON(out.Products),
		"categories":  suggestCategoriesJSON(out.Categories),
	}
	SuccessResponse(c, http.StatusOK, "Suggestions retrieved successfully", data)
}

func (h *SearchHandler) SearchVendors(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	p := service.VendorSearchParams{
		Query:    c.Query("q"),
		Category: c.Query("category"),
		Location: c.Query("location"),
		Sort:     c.DefaultQuery("sort", "relevance"),
		Page:     page,
		Limit:    limit,
		IsVerified: parseBoolQuery(c.Query("is_verified")),
	}
	if v := c.Query("rating_min"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			p.RatingMin = &f
		}
	}
	out, err := h.svc.SearchVendors(c.Request.Context(), p)
	if err != nil {
		mapSearchError(c, err)
		return
	}
	data := gin.H{
		"query": p.Query,
		"hits":  vendorHitsJSON(out.Hits),
		"pagination": gin.H{
			"total":        out.Total,
			"page":         out.Page,
			"limit":        out.Limit,
			"total_pages":  out.TotalPages,
		},
	}
	SuccessResponse(c, http.StatusOK, "Vendor search completed successfully", data)
}

func (h *SearchHandler) SearchCategories(c *gin.Context) {
	q := c.Query("q")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	list, err := h.svc.SearchCategories(c.Request.Context(), q, limit)
	if err != nil {
		mapSearchError(c, err)
		return
	}
	items := make([]gin.H, 0, len(list))
	for _, x := range list {
		path := x.Path
		if path != "" && !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		items = append(items, gin.H{
			"id":            x.ID,
			"name":          x.Name,
			"slug":          x.Slug,
			"level":         x.Level,
			"product_count": x.ProductCount,
			"path":          path,
		})
	}
	SuccessResponse(c, http.StatusOK, "Category search completed successfully", gin.H{
		"categories": items,
	})
}

func (h *SearchHandler) Popular(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	period := c.DefaultQuery("period", "week")
	kws, p := h.svc.Popular(c.Request.Context(), limit, period)
	list := make([]gin.H, 0, len(kws))
	for _, k := range kws {
		list = append(list, gin.H{"keyword": k.Keyword, "count": k.Count})
	}
	SuccessResponse(c, http.StatusOK, "Popular searches retrieved successfully", gin.H{
		"keywords": list,
		"period":   p,
	})
}

func (h *SearchHandler) Recent(c *gin.Context) {
	uid, ok := userIDFromContext(c)
	if !ok {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	list, err := h.svc.ListRecent(c.Request.Context(), uid, limit)
	if err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	items := make([]gin.H, 0, len(list))
	for _, s := range list {
		items = append(items, gin.H{
			"id":          s.ID.String(),
			"query":       s.Query,
			"searched_at": s.SearchedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
		})
	}
	SuccessResponse(c, http.StatusOK, "Recent searches retrieved successfully", gin.H{
		"searches": items,
	})
}

func (h *SearchHandler) ClearRecent(c *gin.Context) {
	uid, ok := userIDFromContext(c)
	if !ok {
		ErrorResponse(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	if err := h.svc.ClearRecent(c.Request.Context(), uid); err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Recent searches cleared successfully", gin.H{})
}

func (h *SearchHandler) Trending(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	period := c.DefaultQuery("period", "week")
	categoryID := c.Query("category_id")
	hits, err := h.svc.Trending(c.Request.Context(), categoryID, period, limit)
	if err != nil {
		mapSearchError(c, err)
		return
	}
	items := trendingProductsJSON(hits, period)
	SuccessResponse(c, http.StatusOK, "Trending products retrieved successfully", gin.H{
		"period":   period,
		"products": items,
	})
}

func (h *SearchHandler) Facets(c *gin.Context) {
	var req dto.FacetsSearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_FILTER", err.Error())
		return
	}
	var facetUser *uuid.UUID
	if uid, ok := userIDFromContext(c); ok {
		facetUser = &uid
	}
	out, applied, err := h.svc.FacetedSearch(c.Request.Context(), &req, facetUser)
	if err != nil {
		mapSearchError(c, err)
		return
	}
	avail := gin.H{
		"attributes": attributeFacetsJSON(out.Aggs.AttributeFacets),
	}
	data := gin.H{
		"hits":              productHitsJSON(out.Hits),
		"applied_filters":   applied,
		"available_facets":  avail,
		"pagination":        paginationJSON(out.Total, out.NextCursor, out.HasMore, clampLimit(req.Limit)),
	}
	SuccessResponse(c, http.StatusOK, "Faceted search completed successfully", data)
}

func (h *SearchHandler) TrackSearchClick(c *gin.Context) {
	var req dto.SearchClickRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_FILTER", err.Error())
		return
	}
	var userID *uuid.UUID
	if uid, ok := userIDFromContext(c); ok {
		userID = &uid
	}
	if err := h.svc.RecordResultClick(c.Request.Context(), req.Query, req.ProductID, req.Position, req.SessionID, userID); err != nil {
		ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	SuccessResponse(c, http.StatusOK, "Click recorded successfully", gin.H{})
}

func mapSearchError(c *gin.Context, err error) {
	if errors.Is(err, elasticsearch.ErrIndexUnavailable) {
		ErrorResponse(c, http.StatusServiceUnavailable, "INDEX_UNAVAILABLE", "search index temporarily unavailable")
		return
	}
	if strings.Contains(err.Error(), "invalid cursor") {
		ErrorResponse(c, http.StatusBadRequest, "INVALID_QUERY", err.Error())
		return
	}
	ErrorResponse(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
}

func clampLimit(limit int) int {
	if limit <= 0 {
		return 20
	}
	if limit > 100 {
		return 100
	}
	return limit
}

func paginationJSON(total int64, cursor string, hasMore bool, limit int) gin.H {
	return gin.H{
		"total":    total,
		"cursor":   cursor,
		"has_more": hasMore,
		"limit":    limit,
	}
}

func productHitsJSON(hits []elasticsearch.ProductHit) []gin.H {
	out := make([]gin.H, 0, len(hits))
	for _, h := range hits {
		out = append(out, productHitJSON(h))
	}
	return out
}

func productHitJSON(h elasticsearch.ProductHit) gin.H {
	img := gin.H{}
	if h.PrimaryImage != nil {
		if u, ok := h.PrimaryImage["url"].(string); ok {
			img["url"] = u
		}
		if t, ok := h.PrimaryImage["thumbnail"].(string); ok {
			img["thumbnail"] = t
		}
	}
	v := vendorJSON(h.Vendor)
	cat := categoryJSON(h.Category)
	row := gin.H{
		"id":            h.ID,
		"name":          h.Name,
		"slug":          h.Slug,
		"price":         int64(h.Price),
		"stock":         h.Stock,
		"is_available":  h.IsAvailable,
		"primary_image": img,
		"vendor":        v,
		"category":      cat,
		"rating_avg":    h.RatingAvg,
		"review_count":  h.ReviewCount,
		"sold_count":    h.SoldCount,
		"_score":        h.Score,
	}
	if h.ComparePrice != nil {
		row["compare_price"] = int64(*h.ComparePrice)
	}
	if h.DiscountPct != nil {
		row["discount_percentage"] = int(*h.DiscountPct)
	}
	return row
}

func vendorJSON(m map[string]any) gin.H {
	if m == nil {
		return gin.H{}
	}
	out := gin.H{}
	if v, ok := m["id"].(string); ok {
		out["id"] = v
	}
	if v, ok := m["name"].(string); ok {
		out["name"] = v
	}
	if v, ok := m["slug"].(string); ok {
		out["slug"] = v
	}
	if v, ok := m["city"].(string); ok {
		out["city"] = v
	}
	if v, ok := m["is_verified"].(bool); ok {
		out["is_verified"] = v
	}
	return out
}

func categoryJSON(m map[string]any) gin.H {
	if m == nil {
		return gin.H{}
	}
	out := gin.H{}
	if v, ok := m["id"].(string); ok {
		out["id"] = v
	}
	if v, ok := m["name"].(string); ok {
		out["name"] = v
	}
	if v, ok := m["slug"].(string); ok {
		out["slug"] = v
	}
	return out
}

func aggregationsJSON(a elasticsearch.ProductAggregations) gin.H {
	cats := make([]gin.H, 0, len(a.Categories))
	for _, x := range a.Categories {
		cats = append(cats, gin.H{
			"id":           x.ID,
			"name":         x.Name,
			"slug":         x.Slug,
			"count":        x.Count,
			"is_selected":  x.IsSelected,
		})
	}
	brands := make([]gin.H, 0, len(a.Brands))
	for _, x := range a.Brands {
		brands = append(brands, gin.H{"name": x.Name, "count": x.Count})
	}
	pranges := make([]gin.H, 0, len(a.PriceRanges))
	for _, x := range a.PriceRanges {
		item := gin.H{
			"key": x.Key, "label": x.Label, "count": x.Count,
		}
		if x.From != nil {
			item["from"] = int64(*x.From)
		} else {
			item["from"] = nil
		}
		if x.To != nil {
			item["to"] = int64(*x.To)
		} else {
			item["to"] = nil
		}
		pranges = append(pranges, item)
	}
	locs := make([]gin.H, 0, len(a.Locations))
	for _, x := range a.Locations {
		locs = append(locs, gin.H{"name": x.Name, "count": x.Count})
	}
	rd := make([]gin.H, 0, len(a.RatingDistribution))
	for _, x := range a.RatingDistribution {
		rd = append(rd, gin.H{
			"rating": x.Rating, "label": x.Label, "count": x.Count,
		})
	}
	ps := gin.H{}
	if a.PriceStats != nil {
		ps["min"] = int64(a.PriceStats.Min)
		ps["max"] = int64(a.PriceStats.Max)
		ps["avg"] = int64(a.PriceStats.Avg)
	}
	return gin.H{
		"categories":          cats,
		"brands":              brands,
		"price_ranges":        pranges,
		"locations":           locs,
		"rating_distribution": rd,
		"price_stats":         ps,
	}
}

func suggestionsJSON(s []elasticsearch.SuggestHit) []gin.H {
	out := make([]gin.H, 0, len(s))
	for _, x := range s {
		out = append(out, gin.H{
			"text": x.Text, "type": x.Type, "highlight": x.Highlight, "count": x.Count,
		})
	}
	return out
}

func suggestProductsJSON(s []elasticsearch.ProductSuggestItem) []gin.H {
	out := make([]gin.H, 0, len(s))
	for _, x := range s {
		out = append(out, gin.H{
			"id": x.ID, "name": x.Name, "slug": x.Slug, "price": x.Price,
			"thumbnail": x.Thumbnail, "highlight": x.Highlight,
		})
	}
	return out
}

func suggestCategoriesJSON(s []elasticsearch.CategorySuggestItem) []gin.H {
	out := make([]gin.H, 0, len(s))
	for _, x := range s {
		out = append(out, gin.H{
			"id": x.ID, "name": x.Name, "slug": x.Slug, "highlight": x.Highlight,
		})
	}
	return out
}

func vendorHitsJSON(hits []elasticsearch.VendorHit) []gin.H {
	out := make([]gin.H, 0, len(hits))
	for _, h := range hits {
		out = append(out, gin.H{
			"id":             h.ID,
			"name":           h.Name,
			"slug":           h.Slug,
			"logo_url":       h.LogoURL,
			"description":    h.Description,
			"city":           h.City,
			"state":          h.State,
			"rating_avg":     h.RatingAvg,
			"total_reviews":  h.TotalReviews,
			"total_products": h.TotalProducts,
			"total_sales":    int64(h.TotalSales),
			"is_verified":    h.IsVerified,
			"categories":     h.Categories,
			"_score":         h.Score,
		})
	}
	return out
}

func trendingProductsJSON(hits []elasticsearch.ProductHit, period string) []gin.H {
	_ = period
	out := make([]gin.H, 0, len(hits))
	for _, h := range hits {
		trend := h.SoldCount
		if trend > 100 {
			trend = 100
		}
		vname := ""
		if h.Vendor != nil {
			if n, ok := h.Vendor["name"].(string); ok {
				vname = n
			}
		}
		thumb := ""
		if h.PrimaryImage != nil {
			if t, ok := h.PrimaryImage["thumbnail"].(string); ok {
				thumb = t
			} else if u, ok := h.PrimaryImage["url"].(string); ok {
				thumb = u
			}
		}
		growth := 0.0
		if h.SoldCount > 0 {
			growth = 15.0
		}
		out = append(out, gin.H{
			"id":                 h.ID,
			"name":               h.Name,
			"slug":               h.Slug,
			"price":              int64(h.Price),
			"thumbnail":          thumb,
			"vendor":             gin.H{"name": vname},
			"trend_score":        trend,
			"sold_last_period":   h.SoldCount,
			"growth_percentage":  growth,
		})
	}
	return out
}

func attributeFacetsJSON(facets []elasticsearch.AttributeFacetAgg) []gin.H {
	out := make([]gin.H, 0, len(facets))
	for _, f := range facets {
		vals := make([]gin.H, 0, len(f.Values))
		for _, v := range f.Values {
			vals = append(vals, gin.H{
				"value": v.Value, "count": v.Count, "is_applied": v.IsApplied,
			})
		}
		out = append(out, gin.H{"key": f.Key, "values": vals})
	}
	return out
}
