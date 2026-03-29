package elasticsearch

import (
	"context"
	"fmt"
	"strings"
)

type SuggestHit struct {
	Text      string `json:"text"`
	Type      string `json:"type"`
	Highlight string `json:"highlight"`
	Count     int64  `json:"count,omitempty"`
}

type ProductSuggestItem struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	Price     int64  `json:"price"`
	Thumbnail string `json:"thumbnail"`
	Highlight string `json:"highlight"`
}

type CategorySuggestItem struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	Highlight string `json:"highlight"`
}

type SuggestOutput struct {
	QuerySuggestions []SuggestHit
	Products         []ProductSuggestItem
	Categories       []CategorySuggestItem
}

func (c *Client) Suggest(ctx context.Context, q string, limit int) (*SuggestOutput, error) {
	q = strings.TrimSpace(q)
	if len(q) < 2 {
		return nil, fmt.Errorf("query too short")
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 30 {
		limit = 30
	}

	body := map[string]interface{}{
		"suggest": map[string]interface{}{
			"keywords": map[string]interface{}{
				"prefix": q,
				"completion": map[string]interface{}{
					"field":            "name.completion",
					"size":             limit,
					"skip_duplicates":  true,
					"fuzzy":            map[string]interface{}{"fuzziness": 1},
				},
			},
		},
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []any{
					map[string]interface{}{"term": map[string]interface{}{"is_published": true}},
					map[string]interface{}{
						"match": map[string]interface{}{
							"name.ngram": map[string]interface{}{
								"query":    q,
								"operator": "and",
							},
						},
					},
				},
			},
		},
		"size": min(5, limit),
		"_source": []string{
			"id", "name", "slug", "price", "primary_image",
		},
		"highlight": map[string]interface{}{
			"fields": map[string]interface{}{
				"name": map[string]interface{}{},
			},
			"pre_tags":  []string{"<b>"},
			"post_tags": []string{"</b>"},
		},
	}

	raw, err := c.search(ctx, c.indices.Products, body)
	if err != nil {
		return nil, err
	}

	out := &SuggestOutput{}
	if sug, ok := raw["suggest"].(map[string]interface{}); ok {
		if kw, ok := sug["keywords"].([]any); ok && len(kw) > 0 {
			if first, ok := kw[0].(map[string]interface{}); ok {
				if opts, ok := first["options"].([]any); ok {
					for _, o := range opts {
						om, _ := o.(map[string]interface{})
						if om == nil {
							continue
						}
						text, _ := om["text"].(string)
						if text == "" {
							continue
						}
						hl := highlightPrefix(text, q)
						out.QuerySuggestions = append(out.QuerySuggestions, SuggestHit{
							Text: text, Type: "query", Highlight: hl, Count: 0,
						})
					}
				}
			}
		}
	}

	if hitsWrap, ok := raw["hits"].(map[string]interface{}); ok {
		if hitsArr, ok := hitsWrap["hits"].([]any); ok {
			for _, h := range hitsArr {
				hm, _ := h.(map[string]interface{})
				if hm == nil {
					continue
				}
				src, _ := hm["_source"].(map[string]interface{})
				if src == nil {
					continue
				}
				id, _ := src["id"].(string)
				if id == "" {
					id, _ = hm["_id"].(string)
				}
				name, _ := src["name"].(string)
				slug, _ := src["slug"].(string)
				price := int64(numToFloat(src["price"]))
				thumb := ""
				if pi, ok := src["primary_image"].(map[string]interface{}); ok {
					if t, ok := pi["thumbnail"].(string); ok {
						thumb = t
					} else if u, ok := pi["url"].(string); ok {
						thumb = u
					}
				}
				highlight := highlightPrefix(name, q)
				if hmhl, ok := hm["highlight"].(map[string]interface{}); ok {
					if na, ok := hmhl["name"].([]any); ok && len(na) > 0 {
						if s, ok := na[0].(string); ok {
							highlight = s
						}
					}
				}
				out.Products = append(out.Products, ProductSuggestItem{
					ID: id, Name: name, Slug: slug, Price: price,
					Thumbnail: thumb, Highlight: highlight,
				})
			}
		}
	}

	catBody := map[string]interface{}{
		"query": map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  q,
				"fields": []string{"name^2", "name.keyword"},
				"type":   "best_fields",
			},
		},
		"size": min(limit, 10),
		"_source": []string{
			"id", "name", "slug", "level", "path",
		},
	}
	catRaw, err := c.search(ctx, c.indices.Categories, catBody)
	if err == nil && catRaw != nil {
		if hitsWrap, ok := catRaw["hits"].(map[string]interface{}); ok {
			if hitsArr, ok := hitsWrap["hits"].([]any); ok {
				for _, h := range hitsArr {
					hm, _ := h.(map[string]interface{})
					src, _ := hm["_source"].(map[string]interface{})
					if src == nil {
						continue
					}
					id, _ := src["id"].(string)
					if id == "" {
						id, _ = hm["_id"].(string)
					}
					name, _ := src["name"].(string)
					slug, _ := src["slug"].(string)
					out.Categories = append(out.Categories, CategorySuggestItem{
						ID: id, Name: name, Slug: slug,
						Highlight: highlightPrefix(name, q),
					})
				}
			}
		}
	}

	return out, nil
}

func highlightPrefix(text, prefix string) string {
	if text == "" || prefix == "" {
		return text
	}
	lower := strings.ToLower(text)
	p := strings.ToLower(prefix)
	idx := strings.Index(lower, p)
	if idx < 0 {
		return text
	}
	end := idx + len(prefix)
	if end > len(text) {
		end = len(text)
	}
	return text[:idx] + "<b>" + text[idx:end] + "</b>" + text[end:]
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// TrendingProducts returns top products by sold_count (week/day/month not distinguished in index).
func (c *Client) TrendingProducts(ctx context.Context, categoryID, period string, limit int) ([]ProductHit, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	filters := []any{
		map[string]interface{}{"term": map[string]interface{}{"is_published": true}},
	}
	if strings.TrimSpace(categoryID) != "" {
		filters = append(filters, map[string]interface{}{
			"bool": map[string]interface{}{
				"should": []any{
					map[string]interface{}{"term": map[string]interface{}{"category_id": categoryID}},
					map[string]interface{}{"term": map[string]interface{}{"category.id": categoryID}},
				},
				"minimum_should_match": 1,
			},
		})
	}
	body := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{"filter": filters},
		},
		"sort": []any{
			map[string]interface{}{"sold_count": map[string]interface{}{"order": "desc"}},
			map[string]interface{}{"rating_avg": map[string]interface{}{"order": "desc"}},
			map[string]interface{}{"id": map[string]interface{}{"order": "desc"}},
		},
		"size": limit,
		"_source": true,
	}
	raw, err := c.search(ctx, c.indices.Products, body)
	if err != nil {
		return nil, err
	}
	_ = period
	var hits []ProductHit
	if hitsWrap, ok := raw["hits"].(map[string]interface{}); ok {
		if hitsArr, ok := hitsWrap["hits"].([]any); ok {
			for _, h := range hitsArr {
				hm, _ := h.(map[string]interface{})
				if hm != nil {
					hits = append(hits, parseProductHit(hm))
				}
			}
		}
	}
	return hits, nil
}

// RawSearch executes a custom search body against an index (facets POST).
func (c *Client) RawSearch(ctx context.Context, index string, body map[string]interface{}) (map[string]interface{}, error) {
	return c.search(ctx, index, body)
}
