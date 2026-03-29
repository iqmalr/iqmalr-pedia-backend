package dto

// SearchClickRequest — US-013 POST /search/analytics/click
type SearchClickRequest struct {
	Query     string `json:"query" binding:"required"`
	ProductID string `json:"product_id" binding:"required"`
	Position  int    `json:"position"`
	SessionID string `json:"session_id"`
}

// SynonymsAddRequest — POST /admin/search/synonyms (minimal dua istilah).
type SynonymsAddRequest struct {
	Terms []string `json:"terms" binding:"required"`
}

// StopWordsAddRequest — POST /admin/search/stop-words
type StopWordsAddRequest struct {
	Words []string `json:"words" binding:"required,min=1"`
}

// FieldBoostUpdateRequest — PUT /admin/search/boost
type FieldBoostUpdateRequest struct {
	Fields map[string]float64 `json:"fields" binding:"required"`
}
