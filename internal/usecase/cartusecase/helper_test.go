package cartusecase_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/entity"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/cartusecase"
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

type cartFakes struct {
	Usecase *cartusecase.CartUsecaseImpl
	Cart    *mock.CartRepositoryMock
	Variant *mock.ProductVariantRepositoryMock
	Flash   *mock.FlashSaleRepositoryMock
	Voucher *mock.VoucherRepositoryMock
	Bundle  *mock.BundleDealRepositoryMock
	Address *mock.AddressRepositoryMock
	DB      sqlmock.Sqlmock
}

func newCartUsecase(t *testing.T) cartFakes {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
	cartRepo := &mock.CartRepositoryMock{}
	cartRepo.AttachLiveDataFunc = func(_ context.Context, _ *gorm.DB, itemList *entity.CartItemList) error {
		for i := range *itemList {
			(*itemList)[i].Variant = &entity.ProductVariant{ID: (*itemList)[i].VariantID}
		}
		return nil
	}
	variantRepo := &mock.ProductVariantRepositoryMock{}
	flashRepo := &mock.FlashSaleRepositoryMock{}
	bundleRepo := &mock.BundleDealRepositoryMock{FindActiveFunc: func(context.Context, *gorm.DB, *entity.BundleDealList, []int64, time.Time) error { return nil }}
	voucherRepo := &mock.VoucherRepositoryMock{}
	addressRepo := &mock.AddressRepositoryMock{}
	flashRepo.AttachActiveForVariantsFunc = func(ctx context.Context, db *gorm.DB, variantList *entity.ProductVariantList, now time.Time) error {
		return nil
	}

	u := &cartusecase.CartUsecaseImpl{
		Config:                   config.NewConfig(),
		DB:                       gormDB,
		CartRepository:           cartRepo,
		ProductVariantRepository: variantRepo,
		FlashSaleRepository:      flashRepo,
		BundleDealRepository:     bundleRepo,
		VoucherRepository:        voucherRepo,
		AddressRepository:        addressRepo,
	}

	return cartFakes{Usecase: u, Cart: cartRepo, Variant: variantRepo, Flash: flashRepo, Bundle: bundleRepo, Voucher: voucherRepo, Address: addressRepo, DB: sqlMockDB}
}

func stubBeginCommit(f cartFakes) {
	f.DB.ExpectBegin()
	f.DB.ExpectCommit()
}
