package productvariantusecase_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/entity"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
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
	Writer  *mock.VariantProductWriterMock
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

	writer := &mock.VariantProductWriterMock{}
	writer.IndexProductFunc = func(ctx context.Context, doc dto.ProductSearchDocument) error {
		return nil
	}
	productRepo.AttachMinPricesFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList) error {
		for i := range *productList {
			if len((*productList)[i].Variants) > 0 {
				price := (*productList)[i].Variants[0].Price
				(*productList)[i].MinPrice = &price
			}
		}
		return nil
	}
	productRepo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.ID = id
		product.Variants = []entity.ProductVariant{{ProductID: id, Price: 150000, Stock: 12}}
		return nil
	}

	u := &productvariantusecase.ProductVariantUsecaseImpl{
		Config:                   config.NewConfig(),
		DB:                       gormDB,
		ProductVariantRepository: variantRepo,
		ProductRepository:        productRepo,
		FlashSaleRepository:      flashRepo,
		VariantProductWriter:     writer,
	}

	return variantFakes{Usecase: u, Variant: variantRepo, Product: productRepo, Flash: flashRepo, Writer: writer, DB: sqlMockDB}
}

func stubBeginCommit(f variantFakes) {
	f.DB.ExpectBegin()
	f.DB.ExpectCommit()
}
