package elasticsearch

import (
	"context"
	"strings"
)

type CategoryListHit struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Slug         string `json:"slug"`
	Level        int    `json:"level"`
	ProductCount int    `json:"product_count"`
	Path         string `json:"path"`
}

func (c *Client) SearchCategoriesList(ctx context.Context, q string, limit int) ([]CategoryListHit, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	boolQ := map[string]interface{}{
		"filter": []any{
			map[string]interface{}{"term": map[string]interface{}{"is_active": true}},
		},
	}
	if sq := strings.TrimSpace(q); sq != "" {
		boolQ["must"] = []any{
			map[string]interface{}{
				"multi_match": map[string]interface{}{
					"query":  sq,
					"fields": []string{"name^2", "slug", "path"},
					"type":   "best_fields",
				},
			},
		}
	}
	body := map[string]interface{}{
		"query": map[string]interface{}{"bool": boolQ},
		"size":  limit,
		"sort": []any{
			map[string]interface{}{"level": map[string]interface{}{"order": "asc"}},
			map[string]interface{}{"sort_order": map[string]interface{}{"order": "asc"}},
		},
	}
	raw, err := c.search(ctx, c.indices.Categories, body)
	if err != nil {
		return nil, err
	}
	var out []CategoryListHit
	hitsWrap, _ := raw["hits"].(map[string]interface{})
	if hitsWrap == nil {
		return out, nil
	}
	hitsArr, _ := hitsWrap["hits"].([]any)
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
		path, _ := src["path"].(string)
		out = append(out, CategoryListHit{
			ID:           id,
			Name:         name,
			Slug:         slug,
			Level:        int(numToFloat(src["level"])),
			ProductCount: int(numToFloat(src["product_count"])),
			Path:         path,
		})
	}
	return out, nil
}
