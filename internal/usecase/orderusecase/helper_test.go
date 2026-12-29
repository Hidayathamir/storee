package orderusecase_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/orderusecase"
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

type orderFakes struct {
	Changed *mock.ProductChangedProducerMock
	Usecase *orderusecase.OrderUsecaseImpl
	Order   *mock.OrderRepositoryMock
	Cart    *mock.CartRepositoryMock
	Address *mock.AddressRepositoryMock
	Variant *mock.ProductVariantRepositoryMock
	Product *mock.ProductRepositoryMock
	Voucher *mock.VoucherRepositoryMock
	Bundle  *mock.BundleDealRepositoryMock
	Flash   *mock.FlashSaleRepositoryMock
	Status  *mock.OrderStatusProducerMock
	DB      sqlmock.Sqlmock
}

func newOrderUsecase(t *testing.T) orderFakes {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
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
	orderRepo.CreateCheckoutFunc = func(_ context.Context, _ *gorm.DB, checkout *entity.Checkout) error {
		checkout.ID = 500
		return nil
	}
	cartRepo := &mock.CartRepositoryMock{}
	addressRepo := &mock.AddressRepositoryMock{}
	variantRepo := &mock.ProductVariantRepositoryMock{}
	productRepo := &mock.ProductRepositoryMock{}
	voucherRepo := &mock.VoucherRepositoryMock{}
	flashRepo := &mock.FlashSaleRepositoryMock{}
	bundleRepo := &mock.BundleDealRepositoryMock{FindActiveFunc: func(context.Context, *gorm.DB, *entity.BundleDealList, []int64, time.Time) error { return nil }}
	flashRepo.AttachActiveForVariantsForUpdateFunc = func(ctx context.Context, db *gorm.DB, variantList *entity.ProductVariantList, now time.Time) error {
		return nil
	}

	changed := newChangedMock()
	producer := &mock.OrderStatusProducerMock{}
	u := &orderusecase.OrderUsecaseImpl{
		ProductChangedProducer:   changed,
		Config:                   config.NewConfig(),
		DB:                       gormDB,
		OrderRepository:          orderRepo,
		CartRepository:           cartRepo,
		AddressRepository:        addressRepo,
		ProductVariantRepository: variantRepo,
		ProductRepository:        productRepo,
		VoucherRepository:        voucherRepo,
		FlashSaleRepository:      flashRepo,
		BundleDealRepository:     bundleRepo,
		OrderStatusProducer:      producer,
	}

	return orderFakes{Usecase: u, Changed: changed, Order: orderRepo, Cart: cartRepo, Address: addressRepo, Variant: variantRepo, Product: productRepo, Bundle: bundleRepo, Voucher: voucherRepo, Flash: flashRepo, Status: producer, DB: sqlMockDB}
}

func stubBeginCommit(f orderFakes) {
	f.DB.ExpectBegin()
	f.DB.ExpectCommit()
}

func newChangedMock() *mock.ProductChangedProducerMock {
	return &mock.ProductChangedProducerMock{
		SendProductChangedFunc: func(context.Context, *gorm.DB, *dto.ProductChangedEvent) error { return nil },
	}
}
