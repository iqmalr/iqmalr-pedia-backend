package dto

// CreateWithdrawalRequest binds POST /vendors/:id/withdrawals.
type CreateWithdrawalRequest struct {
	BankAccountID string   `json:"bank_account_id" binding:"required,uuid"`
	Amount        float64  `json:"amount" binding:"required,gt=0"`
	Notes         *string  `json:"notes"`
}

// ListWithdrawalsQuery binds GET /vendors/:id/withdrawals.
type ListWithdrawalsQuery struct {
	Page  int `form:"page"`
	Limit int `form:"limit"`
}

// ProcessWithdrawalRequest binds PUT /withdrawals/:id/process.
type ProcessWithdrawalRequest struct {
	Status                string  `json:"status" binding:"required,oneof=completed failed rejected"`
	TransactionReference  *string `json:"transaction_reference"`
	Notes                 *string `json:"notes"`
}

// BankAccountBrief is embedded in withdrawal responses.
type BankAccountBrief struct {
	BankName      string `json:"bank_name"`
	AccountNumber string `json:"account_number"`
	AccountHolder string `json:"account_holder"`
}

// WithdrawalResponse is a single withdrawal record.
type WithdrawalResponse struct {
	ID           string            `json:"id"`
	VendorID     string            `json:"vendor_id"`
	BankAccount  *BankAccountBrief `json:"bank_account"`
	Amount       float64           `json:"amount"`
	AdminFee     float64           `json:"admin_fee"`
	NetAmount    float64           `json:"net_amount"`
	Status       string            `json:"status"`
	CreatedAt    string            `json:"created_at"`
}

// WithdrawalListResponse lists withdrawals.
type WithdrawalListResponse struct {
	Withdrawals []WithdrawalResponse `json:"withdrawals"`
	Pagination  PaginationMeta       `json:"pagination"`
}
