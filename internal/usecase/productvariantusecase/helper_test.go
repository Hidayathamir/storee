package productvariantusecase_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/entity"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/productvariantusecase"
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

type variantFakes struct {
	Usecase *productvariantusecase.ProductVariantUsecaseImpl
	Variant *mock.ProductVariantRepositoryMock
	Product *mock.ProductRepositoryMock
	Flash   *mock.FlashSaleRepositoryMock
	DB      sqlmock.Sqlmock
}

func newVariantUsecase(t *testing.T) variantFakes {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
	variantRepo := &mock.ProductVariantRepositoryMock{}
	productRepo := &mock.ProductRepositoryMock{}
	flashRepo := &mock.FlashSaleRepositoryMock{}
	flashRepo.AttachActiveForVariantsFunc = func(ctx context.Context, db *gorm.DB, variantList *entity.ProductVariantList, now time.Time) error {
		return nil
	}

	u := &productvariantusecase.ProductVariantUsecaseImpl{
		Config:                   config.NewConfig(),
		DB:                       gormDB,
		ProductVariantRepository: variantRepo,
		ProductRepository:        productRepo,
		FlashSaleRepository:      flashRepo,
	}

	return variantFakes{Usecase: u, Variant: variantRepo, Product: productRepo, Flash: flashRepo, DB: sqlMockDB}
}

func stubBeginCommit(f variantFakes) {
	f.DB.ExpectBegin()
	f.DB.ExpectCommit()
}
