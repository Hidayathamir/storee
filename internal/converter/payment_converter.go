package converter

import (
	"fmt"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

func EntityPaymentToDtoPaymentResponse(payment entity.Payment, res *dto.PaymentResponse) {
	res.ID = payment.ID
	res.OrderID = payment.OrderID
	res.UserID = payment.UserID
	res.Method = payment.Method
	res.Status = payment.Status
	res.Amount = payment.Amount
	res.Token = payment.Token
	// The reason PaymentURL is built from the token instead of stored is because the mock gateway has no host of its own, so one derived URL cannot drift from the stored token.
	res.PaymentURL = fmt.Sprintf("/api/payments/%d/confirm?token=%s", payment.ID, payment.Token)
	res.PaidAt = payment.PaidAt
	res.CreatedAt = payment.CreatedAt
	res.UpdatedAt = payment.UpdatedAt
}
