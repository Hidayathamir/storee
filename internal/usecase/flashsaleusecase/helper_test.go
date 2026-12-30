package flashsaleusecase_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/flashsaleusecase"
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

type flashFakes struct {
	Usecase *flashsaleusecase.FlashSaleUsecaseImpl
	Flash   *mock.FlashSaleRepositoryMock
	Variant *mock.ProductVariantRepositoryMock
	Product *mock.ProductRepositoryMock
	DB      sqlmock.Sqlmock
}

func newFlashUsecase(t *testing.T) flashFakes {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
	flashRepo := &mock.FlashSaleRepositoryMock{}
	variantRepo := &mock.ProductVariantRepositoryMock{}

	flashRepo.FindOverlappingFunc = func(context.Context, *gorm.DB, *[]int64, entity.FlashSale) error { return nil }
	variantRepo.FindByIDForUpdateFunc = func(context.Context, *gorm.DB, *entity.ProductVariant, int64) error { return nil }

	productRepo := &mock.ProductRepositoryMock{}
	productRepo.FindByIDFunc = func(_ context.Context, _ *gorm.DB, product *entity.Product, id int64) error {
		*product = entity.Product{ID: id, SellerID: new(int64(7))}
		return nil
	}

	u := &flashsaleusecase.FlashSaleUsecaseImpl{
		Config:                   config.NewConfig(),
		DB:                       gormDB,
		FlashSaleRepository:      flashRepo,
		ProductVariantRepository: variantRepo,
		ProductRepository:        productRepo,
	}

	return flashFakes{Usecase: u, Flash: flashRepo, Variant: variantRepo, Product: productRepo, DB: sqlMockDB}
}

func stubBeginCommit(f flashFakes) {
	f.DB.ExpectBegin()
	f.DB.ExpectCommit()
}
