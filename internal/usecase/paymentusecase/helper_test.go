package paymentusecase_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/paymentusecase"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func newFakeDB(t *testing.T) (gormDB *gorm.DB, sqlMockDB sqlmock.Sqlmock) {
	t.Helper()

	var sqlDB *sql.DB
	var err error

	sqlDB, sqlMockDB, err = sqlmock.New()
	require.NoError(t, err)

	gormDB, err = gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, PreferSimpleProtocol: true}), &gorm.Config{})
	require.NoError(t, err)

	return gormDB, sqlMockDB
}

type paymentFakes struct {
	Usecase     *paymentusecase.PaymentUsecaseImpl
	Payment     *mock.PaymentRepositoryMock
	Order       *mock.OrderRepositoryMock
	Idempotency *mock.IdempotencyRepositoryMock
	DB          sqlmock.Sqlmock
	Events      *[]dto.OrderStatusEvent
	Refunds     *[]entity.Refund
}

func newPaymentUsecase(t *testing.T) paymentFakes {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
	paymentRepo := &mock.PaymentRepositoryMock{}
	orderRepo := &mock.OrderRepositoryMock{}
	// The reason these two read through FindByIDForUpdateFunc is because most tests need one order alone in its checkout.
	orderRepo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error {
		err := orderRepo.FindByIDForUpdateFunc(ctx, db, order, id)
		order.CheckoutID = id
		return err
	}
	orderRepo.FindByCheckoutIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, orderList *entity.OrderList, checkoutID int64) error {
		order := entity.Order{}
		err := orderRepo.FindByIDForUpdateFunc(ctx, db, &order, checkoutID)
		order.CheckoutID = checkoutID
		*orderList = entity.OrderList{order}
		return err
	}
	idempotencyRepo := &mock.IdempotencyRepositoryMock{}

	f := paymentFakes{Payment: paymentRepo, Order: orderRepo, Idempotency: idempotencyRepo, DB: sqlMockDB, Events: &[]dto.OrderStatusEvent{}, Refunds: &[]entity.Refund{}}
	orderRepo.CreateRefundFunc = func(_ context.Context, _ *gorm.DB, refund *entity.Refund) error {
		*f.Refunds = append(*f.Refunds, *refund)
		return nil
	}
	producer := &mock.OrderStatusProducerMock{}
	producer.SendOrderStatusFunc = func(ctx context.Context, db *gorm.DB, event *dto.OrderStatusEvent) error {
		*f.Events = append(*f.Events, *event)
		return nil
	}

	u := &paymentusecase.PaymentUsecaseImpl{
		Config:                config.NewConfig(),
		DB:                    gormDB,
		PaymentRepository:     paymentRepo,
		OrderRepository:       orderRepo,
		IdempotencyRepository: idempotencyRepo,
		OrderStatusProducer:   producer,
	}
	f.Usecase = u

	return f
}

func stubBeginCommit(f paymentFakes) {
	f.DB.ExpectBegin()
	f.DB.ExpectCommit()
}
