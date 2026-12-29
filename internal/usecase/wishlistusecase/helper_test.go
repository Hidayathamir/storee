package wishlistusecase_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/wishlistusecase"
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

type wishlistFakes struct {
	Usecase  *wishlistusecase.WishlistUsecaseImpl
	Wishlist *mock.WishlistRepositoryMock
	Product  *mock.ProductRepositoryMock
	DB       sqlmock.Sqlmock
}

func newWishlistUsecase(t *testing.T) wishlistFakes {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
	wishlistRepo := &mock.WishlistRepositoryMock{}
	productRepo := &mock.ProductRepositoryMock{}

	productRepo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.ID = id
		product.Name = "Phone X"
		product.Status = entity.ProductStatusActive
		return nil
	}
	productRepo.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList, ids []int64) error {
		for _, id := range ids {
			*productList = append(*productList, entity.Product{ID: id, Name: "Phone X", Status: entity.ProductStatusActive})
		}
		return nil
	}
	wishlistRepo.FindPageByUserIDFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.WishlistItemList, userID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
		*itemList = entity.WishlistItemList{
			{ID: 7, UserID: userID, ProductID: 5},
		}
		return nil
	}

	flashRepo := &mock.FlashSaleRepositoryMock{}
	flashRepo.AttachActiveForProductsFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList, now time.Time) error {
		return nil
	}

	u := &wishlistusecase.WishlistUsecaseImpl{
		Config:              config.NewConfig(),
		DB:                  gormDB,
		WishlistRepository:  wishlistRepo,
		ProductRepository:   productRepo,
		FlashSaleRepository: flashRepo,
	}

	return wishlistFakes{Usecase: u, Wishlist: wishlistRepo, Product: productRepo, DB: sqlMockDB}
}
