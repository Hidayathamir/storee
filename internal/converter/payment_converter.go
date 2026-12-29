package converter

import (
	"fmt"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

func EntityPaymentToDtoPaymentResponse(payment entity.Payment, res *dto.PaymentResponse) {
	res.ID = payment.ID
	res.CheckoutID = payment.CheckoutID
	res.UserID = payment.UserID
	res.Method = payment.Method
	res.Status = payment.Status
	res.Amount = payment.Amount
	res.Token = payment.Token
	res.PaymentURL = fmt.Sprintf("/api/payments/%d/confirm?token=%s", payment.ID, payment.Token)
	res.PaidAt = payment.PaidAt
	res.CreatedAt = payment.CreatedAt
	res.UpdatedAt = payment.UpdatedAt
}
