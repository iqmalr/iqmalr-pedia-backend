package dto

// ListTransactionsQuery binds GET /vendors/:id/transactions.
type ListTransactionsQuery struct {
	Page      int    `form:"page"`
	Limit     int    `form:"limit"`
	Type      string `form:"type"`
	Status    string `form:"status"`
	StartDate string `form:"start_date"`
	EndDate   string `form:"end_date"`
}

// OrderItemBrief is nested in transaction list items.
type OrderItemBrief struct {
	OrderID     string `json:"order_id"`
	OrderNumber string `json:"order_number"`
	ProductName string `json:"product_name"`
}

// TransactionItemResponse is one row in GET /vendors/:id/transactions.
type TransactionItemResponse struct {
	ID               string          `json:"id"`
	VendorID         string          `json:"vendor_id"`
	OrderItem        *OrderItemBrief `json:"order_item,omitempty"`
	Type             string          `json:"type"`
	Amount           float64         `json:"amount"`
	CommissionRate   float64         `json:"commission_rate,omitempty"`
	CommissionAmount float64         `json:"commission_amount,omitempty"`
	NetAmount        float64         `json:"net_amount"`
	Status           string          `json:"status"`
	Description      string          `json:"description"`
	CreatedAt        string          `json:"created_at"`
}

// TransactionListResponse is the list envelope.
type TransactionListResponse struct {
	Transactions []TransactionItemResponse `json:"transactions"`
	Pagination   PaginationMeta            `json:"pagination"`
}

// TransactionSummaryResponse is GET /vendors/:id/transactions/summary.
type TransactionSummaryResponse struct {
	TotalSales         float64 `json:"total_sales"`
	TotalRefunds       float64 `json:"total_refunds"`
	TotalCommissions   float64 `json:"total_commissions"`
	TotalWithdrawals   float64 `json:"total_withdrawals"`
	NetEarnings        float64 `json:"net_earnings"`
	PendingAmount      float64 `json:"pending_amount"`
	AvailableBalance   float64 `json:"available_balance"`
}
