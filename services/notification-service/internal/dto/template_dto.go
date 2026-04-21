package dto

import "time"

// ListTemplatesRequest holds query parameters for GET /templates.
type ListTemplatesRequest struct {
	Channel string `form:"channel" binding:"omitempty"`
	Type    string `form:"type"    binding:"omitempty"`
	Page    int    `form:"page"    binding:"omitempty,min=1"`
	Limit   int    `form:"limit"   binding:"omitempty,min=1,max=100"`
}

// TemplateItem is a single entry in the list response.
type TemplateItem struct {
	TemplateID string    `json:"templateId"`
	Name       string    `json:"name"`
	Type       string    `json:"type"`
	Channel    string    `json:"channel"`
	Subject    *string   `json:"subject,omitempty"`
	Body       *string   `json:"body,omitempty"`
	Variables  []string  `json:"variables"`
	IsActive   bool      `json:"isActive"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// ListTemplatesResponse is returned by GET /templates.
type ListTemplatesResponse struct {
	Templates  []TemplateItem `json:"templates"`
	Pagination Pagination     `json:"pagination"`
}

// UpsertTemplateRequest is the body for POST /templates (create or update).
type UpsertTemplateRequest struct {
	Name      string   `json:"name"      binding:"required"`
	Type      string   `json:"type"      binding:"required"`
	Channel   string   `json:"channel"   binding:"required"`
	Subject   *string  `json:"subject"   binding:"omitempty"`
	Body      string   `json:"body"      binding:"required"`
	Variables []string `json:"variables" binding:"omitempty"`
	IsActive  *bool    `json:"isActive"  binding:"omitempty"`
}

// UpsertTemplateResponse is returned by POST /templates.
type UpsertTemplateResponse struct {
	TemplateID string    `json:"templateId"`
	Name       string    `json:"name"`
	Type       string    `json:"type"`
	Channel    string    `json:"channel"`
	Subject    *string   `json:"subject,omitempty"`
	IsActive   bool      `json:"isActive"`
	CreatedAt  time.Time `json:"createdAt"`
}
