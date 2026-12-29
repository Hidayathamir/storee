package productusecase_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/productusecase"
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

type productFakes struct {
	Changed  *mock.ProductChangedProducerMock
	Usecase  *productusecase.ProductUsecaseImpl
	Product  *mock.ProductRepositoryMock
	Category *mock.CategoryRepositoryMock
	Variant  *mock.ProductVariantRepositoryMock
	Review   *mock.ProductReviewRepositoryMock
	Flash    *mock.FlashSaleRepositoryMock
	S3       *mock.ProductStorageMock
	DB       sqlmock.Sqlmock
}

func newProductUsecase(t *testing.T) productFakes {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
	productRepo := &mock.ProductRepositoryMock{}
	categoryRepo := &mock.CategoryRepositoryMock{}
	variantRepo := &mock.ProductVariantRepositoryMock{}
	reviewRepo := &mock.ProductReviewRepositoryMock{}
	reviewRepo.FindStatsByProductIDFunc = func(ctx context.Context, db *gorm.DB, stats *entity.ProductReviewStats, productID int64) error {
		stats.ProductID = productID
		return nil
	}
	reviewRepo.AttachReviewStatsFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList) error {
		return nil
	}
	flashRepo := &mock.FlashSaleRepositoryMock{}
	flashRepo.AttachActiveForVariantsFunc = func(ctx context.Context, db *gorm.DB, variantList *entity.ProductVariantList, now time.Time) error {
		return nil
	}
	flashRepo.AttachActiveForProductsFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList, now time.Time) error {
		return nil
	}
	productRepo.AttachSellersFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList) error {
		return nil
	}
	productRepo.LockSellerFunc = func(ctx context.Context, db *gorm.DB, banned *bool, sellerID int64) error {
		return nil
	}
	s3Client := &mock.ProductStorageMock{}

	changed := newChangedMock()
	u := &productusecase.ProductUsecaseImpl{
		ProductChangedProducer:   changed,
		Config:                   config.NewConfig(),
		DB:                       gormDB,
		ProductRepository:        productRepo,
		CategoryRepository:       categoryRepo,
		ProductVariantRepository: variantRepo,
		ProductReviewRepository:  reviewRepo,
		FlashSaleRepository:      flashRepo,
		ProductStorage:           s3Client,
	}

	return productFakes{Usecase: u, Changed: changed, Product: productRepo, Category: categoryRepo, Variant: variantRepo, Review: reviewRepo, Flash: flashRepo, S3: s3Client, DB: sqlMockDB}
}

func stubCategoryFound(f productFakes) {
	f.Category.FindByIDFunc = func(ctx context.Context, db *gorm.DB, category *entity.Category, id int64) error {
		category.ID = id
		category.Name = "Phones"
		return nil
	}
}

func stubBeginCommit(f productFakes) {
	f.DB.ExpectBegin()
	f.DB.ExpectCommit()
}

func bodyReader(body string) *strings.Reader {
	return strings.NewReader(body)
}

func newChangedMock() *mock.ProductChangedProducerMock {
	return &mock.ProductChangedProducerMock{
		SendProductChangedFunc: func(context.Context, *gorm.DB, *dto.ProductChangedEvent) error { return nil },
	}
}
