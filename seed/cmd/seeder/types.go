package main

import "encoding/json"

// JSON fixture types matching seed/fixtures/*.json

type User struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

type Vendor struct {
	OwnerEmail  string      `json:"owner_email"`
	StoreName   string      `json:"store_name"`
	Slug        string      `json:"slug"`
	Description string      `json:"description"`
	City        string      `json:"city"`
	Province    string      `json:"province"`
	BankAccount BankAccount `json:"bank_account"`
}

type BankAccount struct {
	BankName      string `json:"bank_name"`
	AccountNumber string `json:"account_number"`
	AccountHolder string `json:"account_holder"`
}

type Product struct {
	VendorSlug       string      `json:"vendor_slug"`
	CategorySlug     string      `json:"category_slug"`
	AdditionalCats   []string    `json:"additional_categories"`
	Name             string      `json:"name"`
	Slug             string      `json:"slug"`
	Price            float64     `json:"price"`
	Weight           json.Number `json:"weight"`
	Description      string      `json:"description"`
	ShortDescription string      `json:"short_description"`
	Condition        string      `json:"condition"`
	SKU              string      `json:"sku"`
}

type Variant struct {
	ProductSlug     string                 `json:"product_slug"`
	Name            string                 `json:"name"`
	SKU             string                 `json:"sku"`
	Options         map[string]interface{} `json:"options"`
	PriceAdjustment float64                `json:"price_adjustment"`
	StockQuantity   int                    `json:"stock_quantity"`
}

type Category struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	ParentSlug  string `json:"parent_slug"`
	Level       int    `json:"level"`
	SortOrder   int    `json:"sort_order"`
}

type Review struct {
	ProductSlug   string `json:"product_slug"`
	ReviewerEmail string `json:"reviewer_email"`
	Rating        int    `json:"rating"`
	Title         string `json:"title"`
	Comment       string `json:"comment"`
}

type PromotionsFixture struct {
	Coupons []Coupon `json:"coupons"`
	Banners []Banner `json:"banners"`
}

type Coupon struct {
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	Type         string  `json:"type"`
	Value        float64 `json:"value"`
	MaxDiscount  float64 `json:"max_discount"`
	MinPurchase  float64 `json:"min_purchase"`
	UsageLimit   int     `json:"usage_limit"`
	UsagePerUser int     `json:"usage_per_user"`
	StartDate    string  `json:"start_date"`
	EndDate      string  `json:"end_date"`
	IsActive     bool    `json:"is_active"`
}

type Banner struct {
	Title     string `json:"title"`
	ImageURL  string `json:"image_url"`
	LinkURL   string `json:"link_url"`
	Position  string `json:"position"`
	IsActive  bool   `json:"is_active"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

type VendorVoucher struct {
	VendorSlug    string   `json:"vendor_slug"`
	Code          string   `json:"code"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	Type          string   `json:"type"`
	Value         float64  `json:"value"`
	MaxDiscount   *float64 `json:"max_discount"`
	MinOrderValue float64  `json:"min_order_value"`
	ApplicableTo  string   `json:"applicable_to"`
	ProductSlugs  []string `json:"product_slugs"`
	UsageLimit    int      `json:"usage_limit"`
	UsagePerUser  int      `json:"usage_per_user"`
	StartDate     string   `json:"start_date"`
	EndDate       string   `json:"end_date"`
	IsPublic      bool     `json:"is_public"`
}

type Transaction struct {
	CustomerEmail   string          `json:"customer_email"`
	Items           []TransactionItem `json:"items"`
	ShippingAddress ShippingAddress  `json:"shipping_address"`
	PaymentMethod   string          `json:"payment_method"`
	Notes           string          `json:"notes"`
}

type TransactionItem struct {
	ProductSlug string  `json:"product_slug"`
	VariantName string  `json:"variant_name"`
	Quantity    int     `json:"quantity"`
	Price       float64 `json:"price"`
}

type ShippingAddress struct {
	RecipientName string `json:"recipient_name"`
	Phone         string `json:"phone"`
	AddressLine1  string `json:"address_line1"`
	City          string `json:"city"`
	Province      string `json:"province"`
	PostalCode    string `json:"postal_code"`
}
