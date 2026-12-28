package productreviewusecase_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/productreviewusecase"
	"github.com/Hidayathamir/storee/pkg/pagination"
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

type productReviewFakes struct {
	Changed *mock.ProductChangedProducerMock
	Usecase *productreviewusecase.ProductReviewUsecaseImpl
	Review  *mock.ProductReviewRepositoryMock
	Product *mock.ProductRepositoryMock
	DB      sqlmock.Sqlmock
}

func newProductReviewUsecase(t *testing.T) productReviewFakes {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
	reviewRepo := &mock.ProductReviewRepositoryMock{}
	productRepo := &mock.ProductRepositoryMock{}

	productRepo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.ID = id
		product.Name = "Phone X"
		product.Status = entity.ProductStatusActive
		return nil
	}
	reviewRepo.CountCompletedPurchaseFunc = func(ctx context.Context, db *gorm.DB, productID int64, userID int64) (int64, error) {
		return 1, nil
	}
	reviewRepo.FindPageByProductIDFunc = func(ctx context.Context, db *gorm.DB, reviewList *entity.ProductReviewList, productID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
		*reviewList = entity.ProductReviewList{
			{ID: 7, ProductID: productID, UserID: 1, Rating: 5, ReviewText: "great"},
		}
		return nil
	}
	reviewRepo.FindStatsByProductIDFunc = func(ctx context.Context, db *gorm.DB, stats *entity.ProductReviewStats, productID int64) error {
		stats.ProductID = productID
		stats.AverageRating = 4.5
		stats.ReviewCount = 2
		return nil
	}

	changed := newChangedMock()
	u := &productreviewusecase.ProductReviewUsecaseImpl{
		ProductChangedProducer:  changed,
		Config:                  config.NewConfig(),
		DB:                      gormDB,
		ProductReviewRepository: reviewRepo,
		ProductRepository:       productRepo,
	}

	return productReviewFakes{Usecase: u, Changed: changed, Review: reviewRepo, Product: productRepo, DB: sqlMockDB}
}

func stubBeginCommit(f productReviewFakes) {
	f.DB.ExpectBegin()
	f.DB.ExpectCommit()
}

func newChangedMock() *mock.ProductChangedProducerMock {
	return &mock.ProductChangedProducerMock{
		SendProductChangedFunc: func(context.Context, *gorm.DB, *dto.ProductChangedEvent) error { return nil },
	}
}
