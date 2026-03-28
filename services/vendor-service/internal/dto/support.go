package dto

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// --- Bank accounts ---

type CreateBankAccountRequest struct {
	BankName                   string `json:"bank_name" binding:"required,max=100"`
	BankCode                   string `json:"bank_code" binding:"omitempty,max=10"`
	PayoutToken                string `json:"payout_token" binding:"required,max=512"`
	Last4Digits                string `json:"last_4_digits" binding:"required,len=4"`
	AccountHolderName          string `json:"account_holder_name" binding:"required,max=255"`
	StripeConnectedAccountID   string `json:"stripe_connected_account_id,omitempty" binding:"omitempty,max=255"`
	IsPrimary                  bool   `json:"is_primary"`
}

type UpdateBankAccountRequest struct {
	AccountHolderName string `json:"account_holder_name" binding:"required,max=255"`
}

type BankAccountListItem struct {
	ID               uuid.UUID `json:"id"`
	BankName         string    `json:"bank_name"`
	BankCode         string    `json:"bank_code,omitempty"`
	MaskedAccount    string    `json:"masked_account"`
	AccountHolderName string    `json:"account_holder_name"`
	IsPrimary        bool      `json:"is_primary"`
	IsVerified       bool      `json:"is_verified"`
	CreatedAt        time.Time `json:"created_at"`
}

type ListBankAccountsData struct {
	Accounts []BankAccountListItem `json:"accounts"`
	Total    int                   `json:"total"`
}

type BankAccountCreatedData struct {
	ID             uuid.UUID `json:"id"`
	BankName       string    `json:"bank_name"`
	MaskedAccount  string    `json:"masked_account"`
	IsVerified     bool      `json:"is_verified"`
	CreatedAt      time.Time `json:"created_at"`
}

// --- Settings ---

type UpdateVendorSettingRequest struct {
	SettingValue json.RawMessage `json:"setting_value" swaggertype:"object"`
}

type VendorSettingItem struct {
	ID           uuid.UUID       `json:"id"`
	SettingKey   string          `json:"setting_key"`
	SettingValue json.RawMessage `json:"setting_value" swaggertype:"object"`
	Description  string          `json:"description,omitempty"`
}

type ListVendorSettingsData struct {
	Settings []VendorSettingItem `json:"settings"`
}

type VendorSettingUpdatedData struct {
	SettingKey   string          `json:"setting_key"`
	SettingValue json.RawMessage `json:"setting_value" swaggertype:"object"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

// --- Dashboard (placeholder + data toko) ---

type DashboardPeriod struct {
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

type DashboardProducts struct {
	Total       int `json:"total"`
	Active      int `json:"active"`
	OutOfStock  int `json:"out_of_stock"`
	Draft       int `json:"draft"`
}

type DashboardOrders struct {
	Total         int     `json:"total"`
	Pending       int     `json:"pending"`
	Processing    int     `json:"processing"`
	Shipped       int     `json:"shipped"`
	Delivered     int     `json:"delivered"`
	Cancelled     int     `json:"cancelled"`
	TotalRevenue  float64 `json:"total_revenue"`
}

type DashboardTransactions struct {
	TotalSales          float64 `json:"total_sales"`
	TotalCommissions    float64 `json:"total_commissions"`
	NetEarnings         float64 `json:"net_earnings"`
	PendingWithdrawal   float64 `json:"pending_withdrawal"`
	AvailableBalance    float64 `json:"available_balance"`
}

type DashboardReviews struct {
	Total              int            `json:"total"`
	PendingResponse    int            `json:"pending_response"`
	AverageRating      float64        `json:"average_rating"`
	RatingDistribution map[string]int `json:"rating_distribution"`
}

type DashboardTopProduct struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	SoldCount int     `json:"sold_count"`
	Revenue   float64 `json:"revenue"`
}

type VendorDashboardData struct {
	Period       DashboardPeriod       `json:"period"`
	Products     DashboardProducts     `json:"products"`
	Orders       DashboardOrders       `json:"orders"`
	Transactions DashboardTransactions `json:"transactions"`
	Reviews      DashboardReviews      `json:"reviews"`
	TopProducts  []DashboardTopProduct `json:"top_products"`
}
