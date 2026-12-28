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
	Flash   *mock.FlashSaleRepositoryMock
	DB      sqlmock.Sqlmock
}

func newOrderUsecase(t *testing.T) orderFakes {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
	orderRepo := &mock.OrderRepositoryMock{}
	cartRepo := &mock.CartRepositoryMock{}
	addressRepo := &mock.AddressRepositoryMock{}
	variantRepo := &mock.ProductVariantRepositoryMock{}
	productRepo := &mock.ProductRepositoryMock{}
	voucherRepo := &mock.VoucherRepositoryMock{}
	flashRepo := &mock.FlashSaleRepositoryMock{}
	flashRepo.AttachActiveForVariantsForUpdateFunc = func(ctx context.Context, db *gorm.DB, variantList *entity.ProductVariantList, now time.Time) error {
		return nil
	}

	changed := newChangedMock()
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
	}

	return orderFakes{Usecase: u, Changed: changed, Order: orderRepo, Cart: cartRepo, Address: addressRepo, Variant: variantRepo, Product: productRepo, Voucher: voucherRepo, Flash: flashRepo, DB: sqlMockDB}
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
