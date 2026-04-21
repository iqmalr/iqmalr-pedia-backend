package elasticsearch

import (
	"context"
	"strings"
)

type VendorSearchInput struct {
	Query      string
	Category   string
	Location   string
	RatingMin  *float64
	IsVerified *bool
	Sort       string
	Page       int
	Limit      int
}

type VendorHit struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Slug          string   `json:"slug"`
	LogoURL       string   `json:"logo_url"`
	Description   string   `json:"description"`
	City          string   `json:"city"`
	State         string   `json:"state"`
	RatingAvg     float64  `json:"rating_avg"`
	TotalReviews  int      `json:"total_reviews"`
	TotalProducts int      `json:"total_products"`
	TotalSales    float64  `json:"total_sales"`
	IsVerified    bool     `json:"is_verified"`
	Categories    []string `json:"categories"`
	Score         float64  `json:"_score"`
}

type VendorSearchOutput struct {
	Hits       []VendorHit
	Total      int64
	Page       int
	Limit      int
	TotalPages int
}

func (c *Client) SearchVendors(ctx context.Context, in VendorSearchInput) (*VendorSearchOutput, error) {
	page := in.Page
	if page <= 0 {
		page = 1
	}
	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	from := (page - 1) * limit

	filters := []any{}
	if cat := strings.TrimSpace(in.Category); cat != "" {
		filters = append(filters, map[string]interface{}{
			"term": map[string]interface{}{"categories": cat},
		})
	}
	if loc := strings.TrimSpace(in.Location); loc != "" {
		filters = append(filters, map[string]interface{}{
			"bool": map[string]interface{}{
				"should": []any{
					map[string]interface{}{"term": map[string]interface{}{"address.city": loc}},
					map[string]interface{}{"term": map[string]interface{}{"address.state": loc}},
				},
				"minimum_should_match": 1,
			},
		})
	}
	if in.RatingMin != nil {
		filters = append(filters, map[string]interface{}{
			"range": map[string]interface{}{"rating_avg": map[string]interface{}{"gte": *in.RatingMin}},
		})
	}
	if in.IsVerified != nil && *in.IsVerified {
		filters = append(filters, map[string]interface{}{
			"term": map[string]interface{}{"is_verified": true},
		})
	}

	must := []any{}
	if q := strings.TrimSpace(in.Query); q != "" {
		must = append(must, map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  q,
				"fields": []string{"name^2", "description", "slug"},
				"type":   "best_fields",
			},
		})
	}

	boolQ := map[string]interface{}{}
	if len(filters) > 0 {
		boolQ["filter"] = filters
	}
	if len(must) > 0 {
		boolQ["must"] = must
	}
	q := any(map[string]interface{}{"bool": boolQ})
	if len(boolQ) == 0 {
		q = map[string]interface{}{"match_all": map[string]interface{}{}}
	}

	sort := vendorSort(in.Sort, len(must) > 0)

	body := map[string]interface{}{
		"query":              q,
		"from":               from,
		"size":               limit,
		"sort":               sort,
		"track_total_hits":   true,
	}
	raw, err := c.search(ctx, c.indices.Vendors, body)
	if err != nil {
		return nil, err
	}
	out := &VendorSearchOutput{Page: page, Limit: limit}
	hitsWrap, _ := raw["hits"].(map[string]interface{})
	if hitsWrap != nil {
		if total, ok := hitsWrap["total"].(map[string]interface{}); ok {
			if v, ok := total["value"].(float64); ok {
				out.Total = int64(v)
			}
		}
		hitsArr, _ := hitsWrap["hits"].([]any)
		for _, h := range hitsArr {
			hm, _ := h.(map[string]interface{})
			if hm == nil {
				continue
			}
			out.Hits = append(out.Hits, parseVendorHit(hm))
		}
	}
	if limit > 0 {
		out.TotalPages = int((out.Total + int64(limit) - 1) / int64(limit))
	}
	return out, nil
}

func vendorSort(sort string, hasQuery bool) []any {
	switch strings.TrimSpace(strings.ToLower(sort)) {
	case "rating":
		return []any{
			map[string]interface{}{"rating_avg": map[string]interface{}{"order": "desc"}},
			map[string]interface{}{"id": map[string]interface{}{"order": "desc"}},
		}
	case "total_sales", "sales":
		return []any{
			map[string]interface{}{"total_sales": map[string]interface{}{"order": "desc"}},
			map[string]interface{}{"id": map[string]interface{}{"order": "desc"}},
		}
	case "newest":
		return []any{
			map[string]interface{}{"created_at": map[string]interface{}{"order": "desc"}},
			map[string]interface{}{"id": map[string]interface{}{"order": "desc"}},
		}
	default:
		if hasQuery {
			return []any{
				map[string]interface{}{"_score": map[string]interface{}{"order": "desc"}},
				map[string]interface{}{"rating_avg": map[string]interface{}{"order": "desc"}},
				map[string]interface{}{"id": map[string]interface{}{"order": "desc"}},
			}
		}
		return []any{
			map[string]interface{}{"rating_avg": map[string]interface{}{"order": "desc"}},
			map[string]interface{}{"id": map[string]interface{}{"order": "desc"}},
		}
	}
}

func parseVendorHit(hm map[string]interface{}) VendorHit {
	var v VendorHit
	if id, ok := hm["_id"].(string); ok {
		v.ID = id
	}
	if sc, ok := hm["_score"].(float64); ok {
		v.Score = sc
	}
	src, _ := hm["_source"].(map[string]interface{})
	if src == nil {
		return v
	}
	if s, ok := src["id"].(string); ok && v.ID == "" {
		v.ID = s
	}
	v.Name, _ = src["name"].(string)
	v.Slug, _ = src["slug"].(string)
	v.LogoURL, _ = src["logo_url"].(string)
	v.Description, _ = src["description"].(string)
	if addr, ok := src["address"].(map[string]interface{}); ok {
		v.City, _ = addr["city"].(string)
		v.State, _ = addr["state"].(string)
	}
	v.RatingAvg = numToFloat(src["rating_avg"])
	v.TotalReviews = int(numToFloat(src["total_reviews"]))
	v.TotalProducts = int(numToFloat(src["total_products"]))
	v.TotalSales = numToFloat(src["total_sales"])
	if b, ok := src["is_verified"].(bool); ok {
		v.IsVerified = b
	}
	if cats, ok := src["categories"].([]any); ok {
		for _, c := range cats {
			if s, ok := c.(string); ok {
				v.Categories = append(v.Categories, s)
			}
		}
	}
	return v
}
