package paymentusecase_test

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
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
}

func newPaymentUsecase(t *testing.T) paymentFakes {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
	paymentRepo := &mock.PaymentRepositoryMock{}
	orderRepo := &mock.OrderRepositoryMock{}
	idempotencyRepo := &mock.IdempotencyRepositoryMock{}

	u := &paymentusecase.PaymentUsecaseImpl{
		Config:                config.NewConfig(),
		DB:                    gormDB,
		PaymentRepository:     paymentRepo,
		OrderRepository:       orderRepo,
		IdempotencyRepository: idempotencyRepo,
	}

	return paymentFakes{Usecase: u, Payment: paymentRepo, Order: orderRepo, Idempotency: idempotencyRepo, DB: sqlMockDB}
}

func stubBeginCommit(f paymentFakes) {
	f.DB.ExpectBegin()
	f.DB.ExpectCommit()
}
