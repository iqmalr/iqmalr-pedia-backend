package elasticsearch

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// FieldBoost carries a field name and its multiplier for multi_match queries.
type FieldBoost struct {
	FieldKey string
	Weight   float64
}

type ProductSearchInput struct {
	Query           string
	CategoryID      string
	VendorID        string
	MinPrice        *float64
	MaxPrice        *float64
	RatingMin       *float64
	IsFreeShipping  *bool
	IsDiscounted    *bool
	Condition       string
	Location        string
	Sort            string
	Cursor          string
	Limit           int
	SearchAfter     []any
	ExtraFilters           []any
	ExtraMust              []any
	SkipAggregations       bool
	IncludeAttributeFacets bool
	// FieldBoosts overrides the default multi_match field weights when non-empty.
	FieldBoosts []FieldBoost
}

type ProductHit struct {
	ID                  string
	Name                string
	Slug                string
	Price               float64
	ComparePrice        *float64
	DiscountPct         *float64
	Stock               int
	IsAvailable         bool
	PrimaryImage        map[string]any
	Vendor              map[string]any
	Category            map[string]any
	RatingAvg           float64
	ReviewCount         int
	SoldCount           int
	Score               float64
	Sort                []any
	RawSource           map[string]any
}

type CategoryAggBucket struct {
	ID          string
	Name        string
	Slug        string
	Count       int64
	IsSelected  bool
}

type BrandBucket struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type PriceRangeBucket struct {
	Key   string   `json:"key"`
	Label string   `json:"label"`
	From  *float64 `json:"from"`
	To    *float64 `json:"to"`
	Count int64    `json:"count"`
}

type LocationBucket struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type RatingDistBucket struct {
	Rating float64 `json:"rating"`
	Label  string  `json:"label"`
	Count  int64   `json:"count"`
}

type PriceStats struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
	Avg float64 `json:"avg"`
}

type ProductAggregations struct {
	Categories         []CategoryAggBucket
	Brands             []BrandBucket
	PriceRanges        []PriceRangeBucket
	Locations          []LocationBucket
	RatingDistribution []RatingDistBucket
	PriceStats         *PriceStats
	AttributeFacets    []AttributeFacetAgg
}

// AttributeFacetAgg is a key with value buckets (for POST /search/facets).
type AttributeFacetAgg struct {
	Key    string
	Values []AttributeFacetValue
}

type AttributeFacetValue struct {
	Value      string
	Count      int64
	IsApplied  bool
}

type ProductSearchOutput struct {
	Hits          []ProductHit
	Total         int64
	Aggs          ProductAggregations
	TookMS        int
	NextCursor    string
	HasMore       bool
}

type cursorPayload struct {
	SearchAfter []any `json:"search_after"`
}

func (c *Client) SearchProducts(ctx context.Context, in ProductSearchInput) (*ProductSearchOutput, error) {
	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	searchAfter, err := decodeCursor(in.Cursor)
	if err != nil {
		return nil, fmt.Errorf("invalid cursor")
	}
	if len(searchAfter) == 0 && len(in.SearchAfter) > 0 {
		searchAfter = in.SearchAfter
	}

	body := c.buildProductSearchBody(in, limit, searchAfter)
	raw, err := c.search(ctx, c.indices.Products, body)
	if err != nil {
		return nil, err
	}
	return parseProductSearchResponse(raw, in)
}

func decodeCursor(cursor string) ([]any, error) {
	cursor = strings.TrimSpace(cursor)
	if cursor == "" {
		return nil, nil
	}
	b, err := base64.StdEncoding.DecodeString(cursor)
	if err != nil {
		return nil, err
	}
	var p cursorPayload
	if err := json.Unmarshal(b, &p); err != nil {
		return nil, err
	}
	return p.SearchAfter, nil
}

func encodeCursor(sort []any) string {
	if len(sort) == 0 {
		return ""
	}
	b, err := json.Marshal(cursorPayload{SearchAfter: sort})
	if err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(b)
}

func (c *Client) buildProductSearchBody(in ProductSearchInput, limit int, searchAfter []any) map[string]interface{} {
	filters := []any{
		map[string]interface{}{"term": map[string]interface{}{"is_published": true}},
	}
	if in.CategoryID != "" {
		filters = append(filters, map[string]interface{}{
			"bool": map[string]interface{}{
				"should": []any{
					map[string]interface{}{"term": map[string]interface{}{"category_id": in.CategoryID}},
					map[string]interface{}{"term": map[string]interface{}{"category.id": in.CategoryID}},
				},
				"minimum_should_match": 1,
			},
		})
	}
	if in.VendorID != "" {
		filters = append(filters, map[string]interface{}{"term": map[string]interface{}{"vendor_id": in.VendorID}})
	}
	if in.MinPrice != nil || in.MaxPrice != nil {
		rng := map[string]interface{}{}
		if in.MinPrice != nil {
			rng["gte"] = *in.MinPrice
		}
		if in.MaxPrice != nil {
			rng["lte"] = *in.MaxPrice
		}
		filters = append(filters, map[string]interface{}{"range": map[string]interface{}{"price": rng}})
	}
	if in.RatingMin != nil {
		filters = append(filters, map[string]interface{}{
			"range": map[string]interface{}{"rating_avg": map[string]interface{}{"gte": *in.RatingMin}},
		})
	}
	if in.IsFreeShipping != nil && *in.IsFreeShipping {
		filters = append(filters, map[string]interface{}{"term": map[string]interface{}{"is_free_shipping": true}})
	}
	if in.IsDiscounted != nil && *in.IsDiscounted {
		filters = append(filters, map[string]interface{}{
			"range": map[string]interface{}{"discount_percentage": map[string]interface{}{"gt": 0}},
		})
	}
	if cond := strings.TrimSpace(in.Condition); cond != "" {
		filters = append(filters, map[string]interface{}{"term": map[string]interface{}{"condition": strings.ToLower(cond)}})
	}
	if loc := strings.TrimSpace(in.Location); loc != "" {
		filters = append(filters, map[string]interface{}{
			"bool": map[string]interface{}{
				"should": []any{
					map[string]interface{}{"term": map[string]interface{}{"vendor.city": loc}},
					map[string]interface{}{"match": map[string]interface{}{"vendor.city": map[string]interface{}{"query": loc, "operator": "and"}}},
				},
				"minimum_should_match": 1,
			},
		})
	}
	for _, f := range in.ExtraFilters {
		filters = append(filters, f)
	}

	must := []any{}
	if q := strings.TrimSpace(in.Query); q != "" {
		must = append(must, map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":     q,
				"fields":    buildBoostFields(in.FieldBoosts),
				"type":      "best_fields",
				"fuzziness": "AUTO",
			},
		})
	}
	for _, m := range in.ExtraMust {
		must = append(must, m)
	}

	boolQ := map[string]interface{}{"filter": filters}
	if len(must) > 0 {
		boolQ["must"] = must
	}

	sort := productSortClause(in.Sort)

	body := map[string]interface{}{
		"query": map[string]interface{}{"bool": boolQ},
		"size":  limit,
		"sort":  sort,
		"track_total_hits": true,
	}
	if len(searchAfter) > 0 {
		body["search_after"] = searchAfter
	}
	if !in.SkipAggregations {
		aggs := productAggregations()
		if in.IncludeAttributeFacets {
			aggs["attribute_facets"] = map[string]interface{}{
				"nested": map[string]interface{}{"path": "attributes"},
				"aggs": map[string]interface{}{
					"by_key": map[string]interface{}{
						"terms": map[string]interface{}{"field": "attributes.key", "size": 40},
						"aggs": map[string]interface{}{
							"by_value": map[string]interface{}{
								"terms": map[string]interface{}{"field": "attributes.value.keyword", "size": 40},
							},
						},
					},
				},
			}
		}
		body["aggs"] = aggs
	}
	return body
}

func productSortClause(sort string) []any {
	switch strings.TrimSpace(strings.ToLower(sort)) {
	case "newest", "published_at":
		return []any{
			map[string]interface{}{"published_at": map[string]interface{}{"order": "desc"}},
			map[string]interface{}{"id": map[string]interface{}{"order": "desc"}},
		}
	case "price_asc":
		return []any{
			map[string]interface{}{"price": map[string]interface{}{"order": "asc"}},
			map[string]interface{}{"id": map[string]interface{}{"order": "asc"}},
		}
	case "price_desc":
		return []any{
			map[string]interface{}{"price": map[string]interface{}{"order": "desc"}},
			map[string]interface{}{"id": map[string]interface{}{"order": "desc"}},
		}
	case "best_selling", "sold":
		return []any{
			map[string]interface{}{"sold_count": map[string]interface{}{"order": "desc"}},
			map[string]interface{}{"id": map[string]interface{}{"order": "desc"}},
		}
	case "rating":
		return []any{
			map[string]interface{}{"rating_avg": map[string]interface{}{"order": "desc"}},
			map[string]interface{}{"review_count": map[string]interface{}{"order": "desc"}},
			map[string]interface{}{"id": map[string]interface{}{"order": "desc"}},
		}
	default:
		return []any{
			map[string]interface{}{"_score": map[string]interface{}{"order": "desc"}},
			map[string]interface{}{"id": map[string]interface{}{"order": "desc"}},
		}
	}
}

func productAggregations() map[string]interface{} {
	return map[string]interface{}{
		"categories": map[string]interface{}{
			"terms": map[string]interface{}{"field": "category.id", "size": 100},
			"aggs": map[string]interface{}{
				"sample": map[string]interface{}{
					"top_hits": map[string]interface{}{
						"size": 1,
						"_source": map[string]interface{}{
							"includes": []string{"category"},
						},
					},
				},
			},
		},
		"brands": map[string]interface{}{
			"nested": map[string]interface{}{"path": "attributes"},
			"aggs": map[string]interface{}{
				"brand_attrs": map[string]interface{}{
					"filter": map[string]interface{}{
						"terms": map[string]interface{}{"attributes.key": []string{"brand", "Brand", "merek", "Merek", "MERK", "merk"}},
					},
					"aggs": map[string]interface{}{
						"names": map[string]interface{}{
							"terms": map[string]interface{}{"field": "attributes.value.keyword", "size": 50},
						},
					},
				},
			},
		},
		"price_ranges": map[string]interface{}{
			"range": map[string]interface{}{
				"field": "price",
				"ranges": []map[string]interface{}{
					{"key": "under_10m", "to": 10000000},
					{"key": "10m_20m", "from": 10000000, "to": 20000000},
					{"key": "above_20m", "from": 20000000},
				},
			},
		},
		"locations": map[string]interface{}{
			"terms": map[string]interface{}{"field": "vendor.city", "size": 50},
		},
		"rating_dist": map[string]interface{}{
			"range": map[string]interface{}{
				"field": "rating_avg",
				"ranges": []map[string]interface{}{
					{"key": "4plus", "from": 4.0},
					{"key": "3plus", "from": 3.0},
				},
			},
		},
		"price_stats": map[string]interface{}{
			"stats": map[string]interface{}{"field": "price"},
		},
	}
}

func parseProductSearchResponse(raw map[string]interface{}, in ProductSearchInput) (*ProductSearchOutput, error) {
	out := &ProductSearchOutput{}
	if took, ok := raw["took"].(float64); ok {
		out.TookMS = int(took)
	}
	hitsWrap, _ := raw["hits"].(map[string]interface{})
	if hitsWrap != nil {
		if total, ok := hitsWrap["total"].(map[string]interface{}); ok {
			if v, ok := total["value"].(float64); ok {
				out.Total = int64(v)
			}
		} else if tv, ok := hitsWrap["total"].(float64); ok {
			out.Total = int64(tv)
		}
		hitsArr, _ := hitsWrap["hits"].([]any)
		for _, h := range hitsArr {
			hm, _ := h.(map[string]interface{})
			if hm == nil {
				continue
			}
			ph := parseProductHit(hm)
			out.Hits = append(out.Hits, ph)
		}
	}
	if !in.SkipAggregations {
		if aggs, ok := raw["aggregations"].(map[string]interface{}); ok {
			out.Aggs = parseProductAggs(aggs, in)
		}
	}
	if last := len(out.Hits) - 1; last >= 0 && len(out.Hits[last].Sort) > 0 {
		out.NextCursor = encodeCursor(out.Hits[last].Sort)
	}
	out.HasMore = out.NextCursor != ""
	return out, nil
}

func parseProductHit(hm map[string]interface{}) ProductHit {
	var ph ProductHit
	if id, ok := hm["_id"].(string); ok {
		ph.ID = id
	}
	if sc, ok := hm["_score"].(float64); ok && !math.IsNaN(sc) {
		ph.Score = sc
	}
	if s, ok := hm["sort"].([]any); ok {
		ph.Sort = s
	}
	src, _ := hm["_source"].(map[string]interface{})
	if src == nil {
		return ph
	}
	ph.RawSource = src
	if v, ok := src["id"].(string); ok && ph.ID == "" {
		ph.ID = v
	}
	if v, ok := src["name"].(string); ok {
		ph.Name = v
	}
	if v, ok := src["slug"].(string); ok {
		ph.Slug = v
	}
	ph.Price = numToFloat(src["price"])
	if cp := numPtr(src["compare_price"]); cp != nil {
		ph.ComparePrice = cp
	}
	if dp := numPtr(src["discount_percentage"]); dp != nil {
		ph.DiscountPct = dp
	}
	ph.Stock = int(numToFloat(src["stock"]))
	if b, ok := src["is_available"].(bool); ok {
		ph.IsAvailable = b
	}
	ph.RatingAvg = numToFloat(src["rating_avg"])
	ph.ReviewCount = int(numToFloat(src["review_count"]))
	ph.SoldCount = int(numToFloat(src["sold_count"]))
	if pi, ok := src["primary_image"].(map[string]interface{}); ok {
		ph.PrimaryImage = pi
	}
	if v, ok := src["vendor"].(map[string]interface{}); ok {
		ph.Vendor = v
	}
	if cat, ok := src["category"].(map[string]interface{}); ok {
		ph.Category = cat
	}
	return ph
}

func numToFloat(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case json.Number:
		f, _ := x.Float64()
		return f
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case string:
		f, _ := strconv.ParseFloat(x, 64)
		return f
	default:
		return 0
	}
}

func numPtr(v any) *float64 {
	if v == nil {
		return nil
	}
	f := numToFloat(v)
	return &f
}

func parseProductAggs(aggs map[string]interface{}, in ProductSearchInput) ProductAggregations {
	var pa ProductAggregations
	selCat := strings.TrimSpace(in.CategoryID)

	if cat, ok := aggs["categories"].(map[string]interface{}); ok {
		if buckets, ok := cat["buckets"].([]any); ok {
			for _, b := range buckets {
				bm, _ := b.(map[string]interface{})
				if bm == nil {
					continue
				}
				id := strKey(bm, "key")
				cnt := int64(numToFloat(bm["doc_count"]))
				name, slug := "", ""
				if sample, ok := bm["sample"].(map[string]interface{}); ok {
					if hits, ok := sample["hits"].(map[string]interface{}); ok {
						if hlist, ok := hits["hits"].([]any); ok && len(hlist) > 0 {
							if first, ok := hlist[0].(map[string]interface{}); ok {
								if src, ok := first["_source"].(map[string]interface{}); ok {
									if c, ok := src["category"].(map[string]interface{}); ok {
										name, _ = c["name"].(string)
										slug, _ = c["slug"].(string)
									}
								}
							}
						}
					}
				}
				pa.Categories = append(pa.Categories, CategoryAggBucket{
					ID: id, Name: name, Slug: slug, Count: cnt,
					IsSelected: selCat != "" && id == selCat,
				})
			}
		}
	}

	if brands, ok := aggs["brands"].(map[string]interface{}); ok {
		if ba, ok := brands["brand_attrs"].(map[string]interface{}); ok {
			if names, ok := ba["names"].(map[string]interface{}); ok {
				if buckets, ok := names["buckets"].([]any); ok {
					for _, b := range buckets {
						bm, _ := b.(map[string]interface{})
						if bm == nil {
							continue
						}
						pa.Brands = append(pa.Brands, BrandBucket{
							Name:  strKey(bm, "key"),
							Count: int64(numToFloat(bm["doc_count"])),
						})
					}
				}
			}
		}
	}

	priceLabels := map[string]string{
		"under_10m":  "Di bawah Rp10.000.000",
		"10m_20m":    "Rp10.000.000 - Rp20.000.000",
		"above_20m":  "Di atas Rp20.000.000",
		"*":          "",
	}
	if pr, ok := aggs["price_ranges"].(map[string]interface{}); ok {
		if buckets, ok := pr["buckets"].([]any); ok {
			for _, b := range buckets {
				bm, _ := b.(map[string]interface{})
				if bm == nil {
					continue
				}
				key := strKey(bm, "key")
				var from, to *float64
				if v, ok := bm["from"].(float64); ok {
					from = &v
				}
				if v, ok := bm["to"].(float64); ok {
					to = &v
				}
				label := priceLabels[key]
				if label == "" {
					label = key
				}
				pa.PriceRanges = append(pa.PriceRanges, PriceRangeBucket{
					Key: key, Label: label, From: from, To: to,
					Count: int64(numToFloat(bm["doc_count"])),
				})
			}
		}
	}

	if loc, ok := aggs["locations"].(map[string]interface{}); ok {
		if buckets, ok := loc["buckets"].([]any); ok {
			for _, b := range buckets {
				bm, _ := b.(map[string]interface{})
				if bm == nil {
					continue
				}
				pa.Locations = append(pa.Locations, LocationBucket{
					Name:  strKey(bm, "key"),
					Count: int64(numToFloat(bm["doc_count"])),
				})
			}
		}
	}

	if rd, ok := aggs["rating_dist"].(map[string]interface{}); ok {
		if buckets, ok := rd["buckets"].([]any); ok {
			for _, b := range buckets {
				bm, _ := b.(map[string]interface{})
				if bm == nil {
					continue
				}
				key := strKey(bm, "key")
				var rating float64
				var label string
				switch key {
				case "4plus":
					rating, label = 4, "4★ & above"
				case "3plus":
					rating, label = 3, "3★ & above"
				default:
					label = key
				}
				pa.RatingDistribution = append(pa.RatingDistribution, RatingDistBucket{
					Rating: rating, Label: label, Count: int64(numToFloat(bm["doc_count"])),
				})
			}
		}
	}

	if ps, ok := aggs["price_stats"].(map[string]interface{}); ok {
		pa.PriceStats = &PriceStats{
			Min: numToFloat(ps["min"]),
			Max: numToFloat(ps["max"]),
			Avg: numToFloat(ps["avg"]),
		}
	}

	if af, ok := aggs["attribute_facets"].(map[string]interface{}); ok {
		if bk, ok := af["by_key"].(map[string]interface{}); ok {
			if buckets, ok := bk["buckets"].([]any); ok {
				for _, b := range buckets {
					bm, _ := b.(map[string]interface{})
					if bm == nil {
						continue
					}
					key := strKey(bm, "key")
					facet := AttributeFacetAgg{Key: key}
					if bv, ok := bm["by_value"].(map[string]interface{}); ok {
						if vbuckets, ok := bv["buckets"].([]any); ok {
							for _, vb := range vbuckets {
								vbm, _ := vb.(map[string]interface{})
								if vbm == nil {
									continue
								}
								facet.Values = append(facet.Values, AttributeFacetValue{
									Value: strKey(vbm, "key"),
									Count: int64(numToFloat(vbm["doc_count"])),
								})
							}
						}
					}
					pa.AttributeFacets = append(pa.AttributeFacets, facet)
				}
			}
		}
	}

	return pa
}

// defaultBoostFields are the multi_match fields used when no DB boost config is loaded.
var defaultBoostFields = []string{"name^3", "name.ngram", "description", "short_description", "sku"}

// buildBoostFields returns ES field specifiers ("field^weight") from the provided boosts.
// When boosts is empty the default weights are used.
// Only the fields present in the boost config replace their defaults; any boost
// weight <= 0 is treated as 1.0 (neutral).
func buildBoostFields(boosts []FieldBoost) []string {
	if len(boosts) == 0 {
		return defaultBoostFields
	}
	// Build a lookup of field -> weight from the DB config.
	bmap := make(map[string]float64, len(boosts))
	for _, b := range boosts {
		bmap[b.FieldKey] = b.Weight
	}

	// Start from the canonical set of searchable fields and apply overrides.
	// Fields not present in the DB config keep their default boost (or 1.0).
	canonical := []struct {
		field        string
		defaultBoost float64
	}{
		{"name", 3},
		{"name.ngram", 1},
		{"description", 1},
		{"short_description", 1},
		{"sku", 1},
	}

	out := make([]string, 0, len(canonical))
	for _, c := range canonical {
		w := c.defaultBoost
		if dbw, ok := bmap[c.field]; ok && dbw > 0 {
			w = dbw
		}
		if w == 1 {
			out = append(out, c.field)
		} else {
			out = append(out, fmt.Sprintf("%s^%g", c.field, w))
		}
	}
	return out
}

func strKey(m map[string]interface{}, k string) string {
	v, ok := m[k]
	if !ok {
		return ""
	}
	switch x := v.(type) {
	case string:
		return x
	case float64:
		return strconv.FormatInt(int64(x), 10)
	default:
		return fmt.Sprint(x)
	}
}
