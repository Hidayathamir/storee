package paymentusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func stubOrderLocked(t *testing.T, f paymentFakes, status string) {
	t.Helper()
	f.Order.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error {
		order.ID = id
		order.UserID = 1
		order.Status = status
		order.Total = 350000
		return nil
	}
}

func TestPaymentUsecaseImpl_Pay_Success_CreatesPending(t *testing.T) {
	f := newPaymentUsecase(t)
	stubBeginCommit(f)
	stubOrderLocked(t, f, entity.OrderStatusPendingPayment)
	f.Payment.FindPendingByCheckoutIDFunc = func(ctx context.Context, db *gorm.DB, payment *entity.Payment, checkoutID int64) error {
		err := errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		return errkit.AddFuncName(err, "paymentusecase_test.TestPaymentUsecaseImpl_Pay_Success_CreatesPending")
	}
	f.Payment.CreateFunc = func(ctx context.Context, db *gorm.DB, payment *entity.Payment) error {
		payment.ID = 77
		require.Equal(t, int64(99), payment.CheckoutID)
		require.Equal(t, int64(1), payment.UserID)
		require.Equal(t, int64(350000), payment.Amount)
		require.Equal(t, entity.PaymentStatusPending, payment.Status)
		require.Equal(t, "mock_card", payment.Method)
		require.NotEmpty(t, payment.Token)
		return nil
	}

	res, err := f.Usecase.Pay(context.Background(), dto.CreatePaymentRequest{OrderID: 99, UserID: 1})
	require.NoError(t, err)
	require.Equal(t, int64(77), res.ID)
	require.Equal(t, int64(99), res.CheckoutID)
	require.Equal(t, entity.PaymentStatusPending, res.Status)
	require.NotEmpty(t, res.Token)
	require.Contains(t, res.PaymentURL, "/api/payments/77/confirm?token=")
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestPaymentUsecaseImpl_Pay_Success_ReturnsExistingPending(t *testing.T) {
	f := newPaymentUsecase(t)
	stubBeginCommit(f)
	stubOrderLocked(t, f, entity.OrderStatusPendingPayment)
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
	f.Payment.CreateFunc = func(ctx context.Context, db *gorm.DB, payment *entity.Payment) error {
		t.Fatal("second pay must reuse the pending payment")
		return nil
	}

	res, err := f.Usecase.Pay(context.Background(), dto.CreatePaymentRequest{OrderID: 99, UserID: 1})
	require.NoError(t, err)
	require.Equal(t, int64(77), res.ID)
	require.Equal(t, "tok-1", res.Token)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestPaymentUsecaseImpl_Pay_Fail_NonPendingOrder(t *testing.T) {
	f := newPaymentUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubOrderLocked(t, f, entity.OrderStatusPaid)

	_, err := f.Usecase.Pay(context.Background(), dto.CreatePaymentRequest{OrderID: 99, UserID: 1})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestPaymentUsecaseImpl_Pay_Fail_NotOwner(t *testing.T) {
	f := newPaymentUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	f.Order.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error {
		order.ID = id
		order.UserID = 2
		order.Status = entity.OrderStatusPendingPayment
		order.Total = 350000
		return nil
	}

	_, err := f.Usecase.Pay(context.Background(), dto.CreatePaymentRequest{OrderID: 99, UserID: 1})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestPaymentUsecaseImpl_Pay_Fail_OrderNotFound(t *testing.T) {
	f := newPaymentUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	f.Order.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error {
		err := errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		return errkit.AddFuncName(err, "paymentusecase_test.TestPaymentUsecaseImpl_Pay_Fail_OrderNotFound")
	}

	_, err := f.Usecase.Pay(context.Background(), dto.CreatePaymentRequest{OrderID: 99, UserID: 1})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func stubPaymentLocked(t *testing.T, f paymentFakes, status string) {
	t.Helper()
	f.Payment.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, payment *entity.Payment, id int64) error {
		payment.ID = id
		payment.CheckoutID = 99
		payment.UserID = 1
		payment.Method = "mock_card"
		payment.Status = status
		payment.Amount = 350000
		payment.Token = "tok-1"
		return nil
	}
}

func TestPaymentUsecaseImpl_Confirm_Success_PaysOrder(t *testing.T) {
	f := newPaymentUsecase(t)
	stubBeginCommit(f)
	stubPaymentLocked(t, f, entity.PaymentStatusPending)
	stubOrderLocked(t, f, entity.OrderStatusPendingPayment)
	f.Idempotency.InsertIfNotExistsFunc = func(ctx context.Context, db *gorm.DB, key, consumerGroup, topic string, partition int32, offset int64) (bool, error) {
		require.Equal(t, "tok-1", key)
		require.Equal(t, "payment.confirm", consumerGroup)
		return true, nil
	}
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
		require.Equal(t, int64(99), order.ID)
		require.Equal(t, entity.OrderStatusPaid, status)
		order.Status = status
		return nil
	}
	f.Payment.MarkPaidFunc = func(ctx context.Context, db *gorm.DB, payment *entity.Payment) error {
		require.Equal(t, int64(77), payment.ID)
		payment.Status = entity.PaymentStatusPaid
		return nil
	}

	res, err := f.Usecase.Confirm(context.Background(), dto.ConfirmPaymentRequest{ID: 77, Token: "tok-1"})
	require.NoError(t, err)
	require.Equal(t, entity.PaymentStatusPaid, res.Status)
	require.Empty(t, res.Token, "confirm must not echo the payment token back")
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestPaymentUsecaseImpl_Confirm_Success_OrderAlreadyPaidReconciles(t *testing.T) {
	f := newPaymentUsecase(t)
	stubBeginCommit(f)
	stubPaymentLocked(t, f, entity.PaymentStatusPending)
	stubOrderLocked(t, f, entity.OrderStatusPaid)
	f.Idempotency.InsertIfNotExistsFunc = func(ctx context.Context, db *gorm.DB, key, consumerGroup, topic string, partition int32, offset int64) (bool, error) {
		return true, nil
	}
	f.Payment.MarkPaidFunc = func(ctx context.Context, db *gorm.DB, payment *entity.Payment) error {
		payment.Status = entity.PaymentStatusPaid
		return nil
	}
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
		t.Fatal("already-paid order must not be updated again")
		return nil
	}

	res, err := f.Usecase.Confirm(context.Background(), dto.ConfirmPaymentRequest{ID: 77, Token: "tok-1"})
	require.NoError(t, err)
	require.Equal(t, entity.PaymentStatusPaid, res.Status)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestPaymentUsecaseImpl_Confirm_IdempotentOnMarkPaidConflict(t *testing.T) {
	f := newPaymentUsecase(t)
	stubBeginCommit(f)
	stubPaymentLocked(t, f, entity.PaymentStatusPending)
	stubOrderLocked(t, f, entity.OrderStatusPendingPayment)
	f.Idempotency.InsertIfNotExistsFunc = func(ctx context.Context, db *gorm.DB, key, consumerGroup, topic string, partition int32, offset int64) (bool, error) {
		return true, nil
	}
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
		order.Status = status
		return nil
	}
	f.Payment.MarkPaidFunc = func(ctx context.Context, db *gorm.DB, payment *entity.Payment) error {
		err := errkit.SetMessage(errkit.SetCode(errors.New("payment changed"), http.StatusConflict), "payment changed")
		return errkit.AddFuncName(err, "paymentusecase_test.TestPaymentUsecaseImpl_Confirm_IdempotentOnMarkPaidConflict")
	}

	_, err := f.Usecase.Confirm(context.Background(), dto.ConfirmPaymentRequest{ID: 77, Token: "tok-1"})
	require.NoError(t, err)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestPaymentUsecaseImpl_Confirm_Fail_WrongToken(t *testing.T) {
	f := newPaymentUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubPaymentLocked(t, f, entity.PaymentStatusPending)
	f.Idempotency.InsertIfNotExistsFunc = func(ctx context.Context, db *gorm.DB, key, consumerGroup, topic string, partition int32, offset int64) (bool, error) {
		t.Fatal("wrong token must fail before the idempotency insert")
		return false, nil
	}

	_, err := f.Usecase.Confirm(context.Background(), dto.ConfirmPaymentRequest{ID: 77, Token: "wrong"})
	require.Error(t, err)
	assert.Equal(t, http.StatusUnauthorized, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestPaymentUsecaseImpl_Confirm_Success_ReplayIsNoop(t *testing.T) {
	f := newPaymentUsecase(t)
	stubBeginCommit(f)
	stubPaymentLocked(t, f, entity.PaymentStatusPaid)
	f.Idempotency.InsertIfNotExistsFunc = func(ctx context.Context, db *gorm.DB, key, consumerGroup, topic string, partition int32, offset int64) (bool, error) {
		return false, nil
	}
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
		t.Fatal("replay must not touch the order")
		return nil
	}
	f.Payment.MarkPaidFunc = func(ctx context.Context, db *gorm.DB, payment *entity.Payment) error {
		t.Fatal("replay must not pay again")
		return nil
	}

	res, err := f.Usecase.Confirm(context.Background(), dto.ConfirmPaymentRequest{ID: 77})
	require.NoError(t, err)
	require.Equal(t, entity.PaymentStatusPaid, res.Status)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestPaymentUsecaseImpl_Confirm_Success_CancelledIsRefunded(t *testing.T) {
	f := newPaymentUsecase(t)
	stubBeginCommit(f)
	stubPaymentLocked(t, f, entity.PaymentStatusPending)
	stubOrderLocked(t, f, entity.OrderStatusCancelled)
	f.Idempotency.InsertIfNotExistsFunc = func(ctx context.Context, db *gorm.DB, key, consumerGroup, topic string, partition int32, offset int64) (bool, error) {
		return true, nil
	}
	f.Payment.MarkRefundedFunc = func(ctx context.Context, db *gorm.DB, payment *entity.Payment) error {
		payment.Status = entity.PaymentStatusRefunded
		return nil
	}
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
		t.Fatal("cancelled order must stay cancelled")
		return nil
	}

	res, err := f.Usecase.Confirm(context.Background(), dto.ConfirmPaymentRequest{ID: 77, Token: "tok-1"})
	require.NoError(t, err)
	require.Equal(t, entity.PaymentStatusRefunded, res.Status)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestPaymentUsecaseImpl_Confirm_Fail_NotFound(t *testing.T) {
	f := newPaymentUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	f.Payment.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, payment *entity.Payment, id int64) error {
		err := errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		return errkit.AddFuncName(err, "paymentusecase_test.TestPaymentUsecaseImpl_Confirm_Fail_NotFound")
	}

	_, err := f.Usecase.Confirm(context.Background(), dto.ConfirmPaymentRequest{ID: 77, Token: "tok-1"})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestPaymentUsecaseImpl_Confirm_Success_EmitsPaidEvent(t *testing.T) {
	f := newPaymentUsecase(t)
	stubBeginCommit(f)
	stubPaymentLocked(t, f, entity.PaymentStatusPending)
	stubOrderLocked(t, f, entity.OrderStatusPendingPayment)
	f.Idempotency.InsertIfNotExistsFunc = func(ctx context.Context, db *gorm.DB, key, consumerGroup, topic string, partition int32, offset int64) (bool, error) {
		return true, nil
	}
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
		order.Status = status
		return nil
	}
	f.Payment.MarkPaidFunc = func(ctx context.Context, db *gorm.DB, payment *entity.Payment) error {
		payment.Status = entity.PaymentStatusPaid
		return nil
	}

	_, err := f.Usecase.Confirm(context.Background(), dto.ConfirmPaymentRequest{ID: 77, Token: "tok-1"})
	require.NoError(t, err)
	require.Len(t, *f.Events, 1)
	require.Equal(t, int64(1), (*f.Events)[0].UserID)
	require.Equal(t, int64(99), (*f.Events)[0].OrderID)
	require.Equal(t, entity.OrderStatusPaid, (*f.Events)[0].Status)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestPaymentUsecaseImpl_Confirm_ReconcilePaidOrder_EmitsPaidEvent(t *testing.T) {
	f := newPaymentUsecase(t)
	stubBeginCommit(f)
	stubPaymentLocked(t, f, entity.PaymentStatusPending)
	stubOrderLocked(t, f, entity.OrderStatusPaid)
	f.Idempotency.InsertIfNotExistsFunc = func(ctx context.Context, db *gorm.DB, key, consumerGroup, topic string, partition int32, offset int64) (bool, error) {
		return true, nil
	}
	f.Payment.MarkPaidFunc = func(ctx context.Context, db *gorm.DB, payment *entity.Payment) error {
		payment.Status = entity.PaymentStatusPaid
		return nil
	}

	_, err := f.Usecase.Confirm(context.Background(), dto.ConfirmPaymentRequest{ID: 77, Token: "tok-1"})
	require.NoError(t, err)
	require.Len(t, *f.Events, 1)
	require.Equal(t, entity.OrderStatusPaid, (*f.Events)[0].Status)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestPaymentUsecaseImpl_Confirm_Fail_ProducerErrorRollsBack(t *testing.T) {
	f := newPaymentUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubPaymentLocked(t, f, entity.PaymentStatusPending)
	stubOrderLocked(t, f, entity.OrderStatusPendingPayment)
	f.Idempotency.InsertIfNotExistsFunc = func(ctx context.Context, db *gorm.DB, key, consumerGroup, topic string, partition int32, offset int64) (bool, error) {
		return true, nil
	}
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
		order.Status = status
		return nil
	}
	f.Payment.MarkPaidFunc = func(ctx context.Context, db *gorm.DB, payment *entity.Payment) error {
		payment.Status = entity.PaymentStatusPaid
		return nil
	}
	f.Usecase.OrderStatusProducer = &mock.OrderStatusProducerMock{
		SendOrderStatusFunc: func(ctx context.Context, db *gorm.DB, event *dto.OrderStatusEvent) error {
			err := errkit.SetCode(errors.New("outbox insert failed"), http.StatusInternalServerError)
			return errkit.AddFuncName(err, "paymentusecase_test.TestPaymentUsecaseImpl_Confirm_Fail_ProducerErrorRollsBack")
		},
	}

	_, err := f.Usecase.Confirm(context.Background(), dto.ConfirmPaymentRequest{ID: 77, Token: "tok-1"})
	require.Error(t, err)
	assert.Equal(t, http.StatusInternalServerError, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func stubTwoOrders(f paymentFakes) entity.OrderList {
	orders := entity.OrderList{
		{ID: 97, CheckoutID: 500, UserID: 1, Status: entity.OrderStatusPendingPayment, Total: 300000},
		{ID: 98, CheckoutID: 500, UserID: 1, Status: entity.OrderStatusPendingPayment, Total: 50000},
	}
	f.Order.FindByIDFunc = func(_ context.Context, _ *gorm.DB, order *entity.Order, _ int64) error {
		*order = orders[1]
		return nil
	}
	f.Order.FindByCheckoutIDForUpdateFunc = func(_ context.Context, _ *gorm.DB, orderList *entity.OrderList, _ int64) error {
		*orderList = orders
		return nil
	}
	return orders
}

func TestPaymentUsecaseImpl_Pay_CoversTheWholeCheckout(t *testing.T) {
	f := newPaymentUsecase(t)
	stubBeginCommit(f)
	stubTwoOrders(f)
	f.Payment.FindPendingByCheckoutIDFunc = func(context.Context, *gorm.DB, *entity.Payment, int64) error {
		return errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
	}
	f.Payment.CreateFunc = func(context.Context, *gorm.DB, *entity.Payment) error { return nil }

	res, err := f.Usecase.Pay(context.Background(), dto.CreatePaymentRequest{OrderID: 98, UserID: 1})
	require.NoError(t, err)
	require.Equal(t, int64(500), res.CheckoutID)
	require.Equal(t, int64(350000), res.Amount)
}

func TestPaymentUsecaseImpl_Confirm_PaysEveryOrder(t *testing.T) {
	f := newPaymentUsecase(t)
	stubBeginCommit(f)
	stubPaymentLocked(t, f, entity.PaymentStatusPending)
	orders := stubTwoOrders(f)
	f.Idempotency.InsertIfNotExistsFunc = func(context.Context, *gorm.DB, string, string, string, int32, int64) (bool, error) {
		return true, nil
	}
	f.Order.UpdateStatusFunc = func(_ context.Context, _ *gorm.DB, order *entity.Order, status string) error {
		order.Status = status
		return nil
	}
	f.Payment.MarkPaidFunc = func(context.Context, *gorm.DB, *entity.Payment) error { return nil }

	_, err := f.Usecase.Confirm(context.Background(), dto.ConfirmPaymentRequest{ID: 77, Token: "tok-1"})
	require.NoError(t, err)
	require.Len(t, *f.Events, 2)
	for i, order := range orders {
		require.Equal(t, entity.OrderStatusPaid, order.Status)
		require.Equal(t, order.ID, (*f.Events)[i].OrderID)
	}
}
