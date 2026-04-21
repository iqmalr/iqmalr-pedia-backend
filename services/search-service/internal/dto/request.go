package dto

type FacetsSearchRequest struct {
	Query    string                 `json:"query"`
	Filters  FacetsFilters          `json:"filters"`
	Sort     *FacetsSort            `json:"sort"`
	Cursor   *string                `json:"cursor"`
	Limit    int                    `json:"limit"`
}

type FacetsFilters struct {
	Categories []string          `json:"categories"`
	Brands     []string          `json:"brands"`
	PriceRange *PriceRangeFilter `json:"price_range"`
	RatingMin  *float64          `json:"rating_min"`
	Locations  []string          `json:"locations"`
	Attributes []AttributeFilter `json:"attributes"`
}

type PriceRangeFilter struct {
	Min *float64 `json:"min"`
	Max *float64 `json:"max"`
}

type AttributeFilter struct {
	Key    string   `json:"key"`
	Values []string `json:"values"`
}

type FacetsSort struct {
	Field string `json:"field"`
	Order string `json:"order"`
}
