package paymentusecase_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func stubOrderLockedExpired(t *testing.T, f paymentFakes, status string, expiresAt time.Time) {
	t.Helper()
	f.Order.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error {
		order.ID = id
		order.UserID = 1
		order.Status = status
		order.Total = 350000
		order.ExpiresAt = expiresAt
		return nil
	}
}

func TestPaymentUsecaseImpl_Pay_Fail_ExpiredOrder(t *testing.T) {
	f := newPaymentUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubOrderLockedExpired(t, f, entity.OrderStatusPendingPayment, time.Now().Add(-time.Minute))
	_, err := f.Usecase.Pay(context.Background(), dto.CreatePaymentRequest{OrderID: 99, UserID: 1})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestPaymentUsecaseImpl_Pay_Success_NotYetExpired(t *testing.T) {
	f := newPaymentUsecase(t)
	stubBeginCommit(f)
	stubOrderLockedExpired(t, f, entity.OrderStatusPendingPayment, time.Now().Add(time.Hour))
	f.Payment.FindPendingByCheckoutIDFunc = func(ctx context.Context, db *gorm.DB, payment *entity.Payment, checkoutID int64) error {
		payment.ID = 77
		payment.CheckoutID = checkoutID
		payment.UserID = 1
		payment.Method = "mock_card"
		payment.Status = entity.PaymentStatusPending
		payment.Amount = 350000
		payment.Token = "tok-1"
		return nil
	}
	res, err := f.Usecase.Pay(context.Background(), dto.CreatePaymentRequest{OrderID: 99, UserID: 1})
	require.NoError(t, err)
	require.Equal(t, int64(77), res.ID)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestPaymentUsecaseImpl_Confirm_ExpiredOrderIsRefunded(t *testing.T) {
	f := newPaymentUsecase(t)
	stubBeginCommit(f)
	stubPaymentLocked(t, f, entity.PaymentStatusPending)
	stubOrderLockedExpired(t, f, entity.OrderStatusPendingPayment, time.Now().Add(-time.Minute))
	f.Idempotency.InsertIfNotExistsFunc = func(ctx context.Context, db *gorm.DB, key, consumerGroup, topic string, partition int32, offset int64) (bool, error) {
		return true, nil
	}
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
		t.Fatal("expired order must never flip to paid")
		return nil
	}
	f.Payment.MarkPaidFunc = func(ctx context.Context, db *gorm.DB, payment *entity.Payment) error {
		t.Fatal("expired payment must never be marked paid")
		return nil
	}
	refunded := false
	f.Payment.MarkRefundedFunc = func(ctx context.Context, db *gorm.DB, payment *entity.Payment) error {
		refunded = true
		payment.Status = entity.PaymentStatusRefunded
		return nil
	}
	res, err := f.Usecase.Confirm(context.Background(), dto.ConfirmPaymentRequest{ID: 77, Token: "tok-1"})
	require.NoError(t, err, "the money came, so the answer is a refund")
	require.True(t, refunded)
	require.Equal(t, entity.PaymentStatusRefunded, res.Status)
	require.Len(t, *f.Refunds, 1)
	require.Equal(t, int64(350000), (*f.Refunds)[0].Amount)
	require.Equal(t, entity.RefundReasonLatePayment, (*f.Refunds)[0].Reason)
	require.Equal(t, dto.OrderEventLatePayment, (*f.Events)[0].Status)
	require.NoError(t, f.DB.ExpectationsWereMet())
}
