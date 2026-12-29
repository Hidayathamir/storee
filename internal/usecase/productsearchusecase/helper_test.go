package productsearchusecase_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/productsearchusecase"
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

type productSearchFakes struct {
	Usecase *productsearchusecase.ProductSearchUsecaseImpl
	Product *mock.ProductRepositoryMock
	Review  *mock.ProductReviewRepositoryMock
	Indexer *mock.ProductSearcherMock
	DB      sqlmock.Sqlmock
}

func newProductSearchUsecase(t *testing.T) productSearchFakes {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
	productRepo := &mock.ProductRepositoryMock{}
	reviewRepo := &mock.ProductReviewRepositoryMock{}
	reviewRepo.AttachReviewStatsFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList) error {
		return nil
	}
	productRepo.AttachSellersFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList) error {
		return nil
	}
	indexer := &mock.ProductSearcherMock{}
	indexer.SearchProductsFunc = func(ctx context.Context, req dto.SearchProductsRequest) (dto.SearchProductsResult, error) {
		return dto.SearchProductsResult{}, nil
	}
	indexer.DeleteProductFunc = func(ctx context.Context, id int64, version int64) error {
		return nil
	}

	flashRepo := &mock.FlashSaleRepositoryMock{}
	flashRepo.AttachActiveForProductsFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList, now time.Time) error {
		return nil
	}

	u := &productsearchusecase.ProductSearchUsecaseImpl{
		Config:                  config.NewConfig(),
		DB:                      gormDB,
		ProductRepository:       productRepo,
		ProductReviewRepository: reviewRepo,
		FlashSaleRepository:     flashRepo,
		ProductSearcher:         indexer,
	}

	return productSearchFakes{Usecase: u, Product: productRepo, Review: reviewRepo, Indexer: indexer, DB: sqlMockDB}
}
