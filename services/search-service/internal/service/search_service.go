package service

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/dto"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/domain"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/repository/elasticsearch"
	"github.com/iqmalr/iqmalr-pedia/search-service/internal/repository/memory"
)

type SearchService struct {
	es        *elasticsearch.Client
	recent    *repository.RecentSearchRepository
	popular   *memory.PopularTracker
	analytics *repository.AnalyticsRepository
	config    *repository.SearchConfigRepository
}

func NewSearchService(
	client *elasticsearch.Client,
	recent *repository.RecentSearchRepository,
	pop *memory.PopularTracker,
	analytics *repository.AnalyticsRepository,
	config *repository.SearchConfigRepository,
) *SearchService {
	return &SearchService{
		es: client, recent: recent, popular: pop, analytics: analytics, config: config,
	}
}

type ProductSearchParams struct {
	Query          string
	CategoryID     string
	VendorID       string
	MinPrice       *float64
	MaxPrice       *float64
	RatingMin      *float64
	IsFreeShipping *bool
	IsDiscounted   *bool
	Condition      string
	Location       string
	Sort           string
	Cursor         string
	Limit          int
}

func (s *SearchService) SearchProducts(ctx context.Context, p ProductSearchParams, userID *uuid.UUID) (*elasticsearch.ProductSearchOutput, error) {
	in := elasticsearch.ProductSearchInput{
		Query:          p.Query,
		CategoryID:     p.CategoryID,
		VendorID:       p.VendorID,
		MinPrice:       p.MinPrice,
		MaxPrice:       p.MaxPrice,
		RatingMin:      p.RatingMin,
		IsFreeShipping: p.IsFreeShipping,
		IsDiscounted:   p.IsDiscounted,
		Condition:      p.Condition,
		Location:       p.Location,
		Sort:           p.Sort,
		Cursor:         p.Cursor,
		Limit:          p.Limit,
	}
	out, err := s.es.SearchProducts(ctx, in)
	if err != nil {
		return nil, err
	}
	q := strings.TrimSpace(p.Query)
	if q != "" && s.popular != nil {
		s.popular.Record(q)
	}
	if userID != nil && q != "" && s.recent != nil {
		_ = s.recent.Add(ctx, *userID, q)
	}
	if s.analytics != nil && q != "" {
		rc := int(out.Total)
		if rc < 0 {
			rc = 0
		}
		_ = s.analytics.RecordQuery(ctx, q, rc, userID)
	}
	return out, nil
}

func (s *SearchService) Suggest(ctx context.Context, q string, limit int) (*elasticsearch.SuggestOutput, error) {
	if len(strings.TrimSpace(q)) < 2 {
		return nil, ErrQueryTooShort
	}
	return s.es.Suggest(ctx, q, limit)
}

var ErrQueryTooShort = errors.New("query too short")

type VendorSearchParams struct {
	Query      string
	Category   string
	Location   string
	RatingMin  *float64
	IsVerified *bool
	Sort       string
	Page       int
	Limit      int
}

func (s *SearchService) SearchVendors(ctx context.Context, p VendorSearchParams) (*elasticsearch.VendorSearchOutput, error) {
	return s.es.SearchVendors(ctx, elasticsearch.VendorSearchInput{
		Query: p.Query, Category: p.Category, Location: p.Location,
		RatingMin: p.RatingMin, IsVerified: p.IsVerified,
		Sort: p.Sort, Page: p.Page, Limit: p.Limit,
	})
}

func (s *SearchService) SearchCategories(ctx context.Context, q string, limit int) ([]elasticsearch.CategoryListHit, error) {
	return s.es.SearchCategoriesList(ctx, q, limit)
}

func (s *SearchService) Popular(ctx context.Context, limit int, period string) ([]memory.KeywordCount, string) {
	_ = ctx
	if s.popular == nil {
		return nil, period
	}
	if period == "" {
		period = "week"
	}
	return s.popular.Top(limit), period
}

func (s *SearchService) ListRecent(ctx context.Context, userID uuid.UUID, limit int) ([]domain.RecentSearch, error) {
	if s.recent == nil {
		return nil, nil
	}
	return s.recent.List(ctx, userID, limit)
}

func (s *SearchService) ClearRecent(ctx context.Context, userID uuid.UUID) error {
	if s.recent == nil {
		return nil
	}
	return s.recent.Clear(ctx, userID)
}

func (s *SearchService) Trending(ctx context.Context, categoryID, period string, limit int) ([]elasticsearch.ProductHit, error) {
	return s.es.TrendingProducts(ctx, categoryID, period, limit)
}

// FacetedSearch runs product search with body filters and attribute facet aggregations.
func (s *SearchService) FacetedSearch(ctx context.Context, req *dto.FacetsSearchRequest, userID *uuid.UUID) (*elasticsearch.ProductSearchOutput, map[string]any, error) {
	if req == nil {
		req = &dto.FacetsSearchRequest{}
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}
	cursor := ""
	if req.Cursor != nil {
		cursor = *req.Cursor
	}
	sort := "relevance"
	if req.Sort != nil && req.Sort.Field != "" {
		switch strings.ToLower(req.Sort.Field) {
		case "price":
			if strings.ToLower(req.Sort.Order) == "desc" {
				sort = "price_desc"
			} else {
				sort = "price_asc"
			}
		case "newest", "published_at":
			sort = "newest"
		case "sold", "best_selling":
			sort = "best_selling"
		case "rating":
			sort = "rating"
		default:
			sort = "relevance"
		}
	}

	extraFilters, extraMust := facetFiltersToES(req.Filters)

	in := elasticsearch.ProductSearchInput{
		Query:                  strings.TrimSpace(req.Query),
		Sort:                   sort,
		Cursor:                 cursor,
		Limit:                  limit,
		ExtraFilters:           extraFilters,
		ExtraMust:              extraMust,
		IncludeAttributeFacets: true,
	}
	out, err := s.es.SearchProducts(ctx, in)
	if err != nil {
		return nil, nil, err
	}
	q := strings.TrimSpace(req.Query)
	if s.analytics != nil && q != "" {
		rc := int(out.Total)
		if rc < 0 {
			rc = 0
		}
		_ = s.analytics.RecordQuery(ctx, q, rc, userID)
	}
	MarkAppliedAttributeFacets(&out.Aggs, req.Filters.Attributes)
	applied := map[string]any{
		"categories": req.Filters.Categories,
		"brands":     req.Filters.Brands,
	}
	if req.Filters.PriceRange != nil {
		pr := map[string]any{}
		if req.Filters.PriceRange.Min != nil {
			pr["min"] = *req.Filters.PriceRange.Min
		}
		if req.Filters.PriceRange.Max != nil {
			pr["max"] = *req.Filters.PriceRange.Max
		}
		if len(pr) > 0 {
			applied["price_range"] = pr
		}
	}
	return out, applied, nil
}

func facetFiltersToES(f dto.FacetsFilters) ([]any, []any) {
	var filters []any
	var must []any

	for _, slug := range f.Categories {
		slug = strings.TrimSpace(slug)
		if slug == "" {
			continue
		}
		filters = append(filters, map[string]interface{}{
			"bool": map[string]interface{}{
				"should": []any{
					map[string]interface{}{"term": map[string]interface{}{"category.slug": slug}},
					map[string]interface{}{"term": map[string]interface{}{"category_id": slug}},
				},
				"minimum_should_match": 1,
			},
		})
	}

	for _, brand := range f.Brands {
		b := strings.TrimSpace(brand)
		if b == "" {
			continue
		}
		must = append(must, map[string]interface{}{
			"nested": map[string]interface{}{
				"path": "attributes",
				"query": map[string]interface{}{
					"bool": map[string]interface{}{
						"must": []any{
							map[string]interface{}{
								"terms": map[string]interface{}{
									"attributes.key": []string{"brand", "Brand", "merek", "Merek", "MERK", "merk"},
								},
							},
							map[string]interface{}{
								"term": map[string]interface{}{"attributes.value.keyword": b},
							},
						},
					},
				},
			},
		})
	}

	if f.PriceRange != nil {
		rng := map[string]interface{}{}
		if f.PriceRange.Min != nil {
			rng["gte"] = *f.PriceRange.Min
		}
		if f.PriceRange.Max != nil {
			rng["lte"] = *f.PriceRange.Max
		}
		if len(rng) > 0 {
			filters = append(filters, map[string]interface{}{
				"range": map[string]interface{}{"price": rng},
			})
		}
	}

	if f.RatingMin != nil {
		filters = append(filters, map[string]interface{}{
			"range": map[string]interface{}{"rating_avg": map[string]interface{}{"gte": *f.RatingMin}},
		})
	}

	for _, loc := range f.Locations {
		loc = strings.TrimSpace(loc)
		if loc == "" {
			continue
		}
		filters = append(filters, map[string]interface{}{
			"term": map[string]interface{}{"vendor.city": loc},
		})
	}

	for _, attr := range f.Attributes {
		key := strings.TrimSpace(attr.Key)
		if key == "" || len(attr.Values) == 0 {
			continue
		}
		var should []any
		for _, val := range attr.Values {
			val = strings.TrimSpace(val)
			if val == "" {
				continue
			}
			should = append(should, map[string]interface{}{
				"bool": map[string]interface{}{
					"must": []any{
						map[string]interface{}{"term": map[string]interface{}{"attributes.key": key}},
						map[string]interface{}{"term": map[string]interface{}{"attributes.value.keyword": val}},
					},
				},
			})
		}
		if len(should) == 0 {
			continue
		}
		must = append(must, map[string]interface{}{
			"nested": map[string]interface{}{
				"path": "attributes",
				"query": map[string]interface{}{
					"bool": map[string]interface{}{
						"should":               should,
						"minimum_should_match": 1,
					},
				},
			},
		})
	}

	return filters, must
}

func MarkAppliedAttributeFacets(aggs *elasticsearch.ProductAggregations, applied []dto.AttributeFilter) {
	if aggs == nil {
		return
	}
	appliedMap := make(map[string]map[string]bool)
	for _, a := range applied {
		m := make(map[string]bool)
		for _, v := range a.Values {
			m[strings.TrimSpace(v)] = true
		}
		appliedMap[strings.TrimSpace(a.Key)] = m
	}
	for i := range aggs.AttributeFacets {
		key := aggs.AttributeFacets[i].Key
		for j := range aggs.AttributeFacets[i].Values {
			val := aggs.AttributeFacets[i].Values[j].Value
			if vals, ok := appliedMap[key]; ok && vals[val] {
				aggs.AttributeFacets[i].Values[j].IsApplied = true
			}
		}
	}
}
