package sellerfollowusecase_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/sellerfollowusecase"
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

type sellerFollowFakes struct {
	Usecase *sellerfollowusecase.SellerFollowUsecaseImpl
	Follow  *mock.SellerFollowRepositoryMock
	User    *mock.UserRepositoryMock
	DB      sqlmock.Sqlmock
}

func newSellerFollowUsecase(t *testing.T) sellerFollowFakes {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
	followRepo := &mock.SellerFollowRepositoryMock{}
	userRepo := &mock.UserRepositoryMock{}

	userRepo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.Username = "seller"
		user.Name = "Seller One"
		return nil
	}
	userRepo.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
		for _, id := range ids {
			*userList = append(*userList, entity.User{ID: id, Username: "seller", Name: "Seller One"})
		}
		return nil
	}
	followRepo.FindPageFollowersFunc = func(ctx context.Context, db *gorm.DB, followList *entity.SellerFollowList, followingID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
		*followList = entity.SellerFollowList{
			{ID: 7, FollowerID: 1, FollowingID: followingID},
		}
		return nil
	}
	followRepo.FindPageFollowingFunc = func(ctx context.Context, db *gorm.DB, followList *entity.SellerFollowList, followerID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
		*followList = entity.SellerFollowList{
			{ID: 7, FollowerID: followerID, FollowingID: 9},
		}
		return nil
	}

	u := &sellerfollowusecase.SellerFollowUsecaseImpl{
		Config:                 config.NewConfig(),
		DB:                     gormDB,
		SellerFollowRepository: followRepo,
		UserRepository:         userRepo,
	}

	return sellerFollowFakes{Usecase: u, Follow: followRepo, User: userRepo, DB: sqlMockDB}
}
