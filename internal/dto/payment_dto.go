package dto

import "time"

type PaymentResponse struct {
	ID         int64      `json:"id"`
	CheckoutID int64      `json:"checkout_id"`
	UserID     int64      `json:"user_id"`
	Method     string     `json:"method"`
	Status     string     `json:"status"`
	Amount     int64      `json:"amount"`
	Token      string     `json:"token"`
	PaymentURL string     `json:"payment_url"`
	PaidAt     *time.Time `json:"paid_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type CreatePaymentRequest struct {
	OrderID int64  `json:"-"      validate:"required"`
	UserID  int64  `json:"-"      validate:"required"`
	Method  string `json:"method" validate:"omitempty,oneof=mock_card mock_bank"`
}

type ConfirmPaymentRequest struct {
	ID    int64  `json:"-"     validate:"required"`
	Token string `json:"token"`
}
