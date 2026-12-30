package dto

import "time"

// SellerBalanceResponse is the money of a shop. Held waits for the end of the orders,
// Released is everything from completed orders, and Available is what is left of it
// after the payouts.
type SellerBalanceResponse struct {
	Held      int64 `json:"held"`
	Released  int64 `json:"released"`
	PaidOut   int64 `json:"paid_out"`
	Available int64 `json:"available"`
}

// CreatePayoutRequest asks for at least 10,000 rupiah. RequestID comes from the client,
// and the same ID never makes a second payout.
// FromPayoutID takes the bank account of an earlier payout, because the seller never sees
// the full account number again.
type CreatePayoutRequest struct {
	SellerID      int64  `json:"-"              validate:"required"`
	RequestID     string `json:"request_id"     validate:"required,uuid"`
	Amount        int64  `json:"amount"         validate:"min=10000"`
	FromPayoutID  int64  `json:"from_payout_id" validate:"min=0"`
	BankName      string `json:"bank_name"      validate:"required_without=FromPayoutID,max=100"`
	AccountNumber string `json:"account_number" validate:"required_without=FromPayoutID,omitempty,number,min=5,max=20"`
	AccountName   string `json:"account_name"   validate:"required_without=FromPayoutID,max=100"`
}

type ListPayoutsRequest struct {
	SellerID int64  `json:"-"      validate:"required"`
	Cursor   string `json:"cursor"`
	Limit    int    `json:"limit"  validate:"min=0"`
}

// PayoutResponse shows only the last digits of the account.
type PayoutResponse struct {
	ID            int64     `json:"id"`
	Amount        int64     `json:"amount"`
	BankName      string    `json:"bank_name"`
	AccountEnding string    `json:"account_ending"`
	AccountName   string    `json:"account_name"`
	CreatedAt     time.Time `json:"created_at"`
}

type ListPayoutsResponse struct {
	Items      []PayoutResponse `json:"items"`
	NextCursor string           `json:"next_cursor"`
	HasMore    bool             `json:"has_more"`
}
