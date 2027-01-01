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
	Storage *mock.ReviewStorageMock
	Notices *mock.NotificationUsecaseMock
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
	reviewRepo.FindPageByProductIDFunc = func(ctx context.Context, db *gorm.DB, reviewList *entity.ProductReviewList, productID int64, filter entity.ProductReviewFilter, cursor pagination.Cursor, hasCursor bool, limit int) error {
		*reviewList = entity.ProductReviewList{
			{ID: 7, ProductID: productID, UserID: 1, Rating: 5, ReviewText: "great"},
		}
		return nil
	}
	reviewRepo.CountByRatingFunc = func(_ context.Context, _ *gorm.DB, counts *[]entity.ProductReviewRatingCount, _ int64) error {
		*counts = []entity.ProductReviewRatingCount{{Rating: 5, ReviewCount: 1, PhotoReviewCount: 1}, {Rating: 4, ReviewCount: 1}}
		return nil
	}
	reviewRepo.FindStatsByProductIDFunc = func(ctx context.Context, db *gorm.DB, stats *entity.ProductReviewStats, productID int64) error {
		stats.ProductID = productID
		stats.AverageRating = 4.5
		stats.ReviewCount = 2
		return nil
	}

	userRepo := &mock.UserRepositoryMock{
		FindByIDsFunc: func(_ context.Context, _ *gorm.DB, users *entity.UserList, ids []int64) error {
			for _, id := range ids {
				*users = append(*users, entity.User{ID: id, Name: "Buyer", AvatarURL: "https://cdn.example/b.png", Email: "buyer@example.com"})
			}
			return nil
		},
	}
	storage := &mock.ReviewStorageMock{
		UploadPhotoFunc: func(context.Context, string, []byte) error { return nil },
		DeletePhotoFunc: func(context.Context, string) error { return nil },
	}
	changed := newChangedMock()
	notices := &mock.NotificationUsecaseMock{
		RecordReviewReceivedFunc: func(context.Context, dto.ReviewReceivedEvent) error { return nil },
		RecordReviewReplyFunc:    func(context.Context, dto.ReviewRepliedEvent) error { return nil },
	}
	u := &productreviewusecase.ProductReviewUsecaseImpl{
		ProductChangedProducer:  changed,
		Config:                  config.NewConfig(),
		DB:                      gormDB,
		ProductReviewRepository: reviewRepo,
		ProductRepository:       productRepo,
		UserRepository:          userRepo,
		ReviewStorage:           storage,
		NotificationUsecase:     notices,
	}

	return productReviewFakes{Usecase: u, Changed: changed, Review: reviewRepo, Product: productRepo, Storage: storage, Notices: notices, DB: sqlMockDB}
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
