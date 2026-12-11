package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func newWishlistFollowRepoDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mockDB, err := sqlmock.New()
	require.NoError(t, err)

	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, PreferSimpleProtocol: true}), &gorm.Config{DisableAutomaticPing: true})
	require.NoError(t, err)

	return gormDB, mockDB
}

func TestWishlistRepository_Create_ConflictReloadsExisting(t *testing.T) {
	db, mockDB := newWishlistFollowRepoDB(t)
	repo := repository.NewWishlistRepository(config.NewConfig())

	createdAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	mockDB.ExpectBegin()
	mockDB.ExpectQuery(`INSERT INTO "wishlist_items" \("user_id","product_id","created_at","updated_at"\) VALUES \(\$1,\$2,\$3,\$4\) ON CONFLICT DO NOTHING RETURNING "id"`).
		WithArgs(int64(7), int64(5), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mockDB.ExpectCommit()
	rows := sqlmock.NewRows([]string{"id", "user_id", "product_id", "created_at", "updated_at"}).
		AddRow(int64(42), int64(7), int64(5), createdAt, createdAt)
	mockDB.ExpectQuery(`SELECT \* FROM "wishlist_items" WHERE user_id = \$1 AND product_id = \$2 LIMIT \$3`).
		WithArgs(int64(7), int64(5), 1).
		WillReturnRows(rows)

	item := entity.WishlistItem{UserID: 7, ProductID: 5}
	err := repo.Create(context.Background(), db, &item)

	require.NoError(t, err)
	require.Equal(t, int64(42), item.ID)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestWishlistRepository_DeleteByUserIDAndProductID(t *testing.T) {
	db, mockDB := newWishlistFollowRepoDB(t)
	repo := repository.NewWishlistRepository(config.NewConfig())

	mockDB.ExpectBegin()
	mockDB.ExpectExec(`DELETE FROM "wishlist_items" WHERE user_id = \$1 AND product_id = \$2`).
		WithArgs(int64(7), int64(5)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mockDB.ExpectCommit()

	deleted, err := repo.DeleteByUserIDAndProductID(context.Background(), db, 7, 5)

	require.NoError(t, err)
	require.Equal(t, int64(1), deleted)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestWishlistRepository_FindPageByUserID_Cursor(t *testing.T) {
	db, mockDB := newWishlistFollowRepoDB(t)
	repo := repository.NewWishlistRepository(config.NewConfig())

	cursorAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	rows := sqlmock.NewRows([]string{"id", "user_id", "product_id", "created_at", "updated_at"}).
		AddRow(int64(1), int64(7), int64(5), cursorAt, cursorAt)
	mockDB.ExpectQuery(`SELECT \* FROM "wishlist_items" WHERE user_id = \$1 AND \(created_at, id\) < \(\$2, \$3\) ORDER BY created_at DESC,id DESC LIMIT \$4`).
		WithArgs(int64(7), cursorAt, int64(9), 3).
		WillReturnRows(rows)

	itemList := entity.WishlistItemList{}
	err := repo.FindPageByUserID(context.Background(), db, &itemList, 7, cursorForTest(cursorAt, 9), true, 3)

	require.NoError(t, err)
	require.Len(t, itemList, 1)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestSellerFollowRepository_Create_ConflictReloadsExisting(t *testing.T) {
	db, mockDB := newWishlistFollowRepoDB(t)
	repo := repository.NewSellerFollowRepository(config.NewConfig())

	createdAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	mockDB.ExpectBegin()
	mockDB.ExpectQuery(`INSERT INTO "seller_follows" \("follower_id","following_id","created_at","updated_at"\) VALUES \(\$1,\$2,\$3,\$4\) ON CONFLICT DO NOTHING RETURNING "id"`).
		WithArgs(int64(7), int64(9), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mockDB.ExpectCommit()
	rows := sqlmock.NewRows([]string{"id", "follower_id", "following_id", "created_at", "updated_at"}).
		AddRow(int64(42), int64(7), int64(9), createdAt, createdAt)
	mockDB.ExpectQuery(`SELECT \* FROM "seller_follows" WHERE follower_id = \$1 AND following_id = \$2 LIMIT \$3`).
		WithArgs(int64(7), int64(9), 1).
		WillReturnRows(rows)

	follow := entity.SellerFollow{FollowerID: 7, FollowingID: 9}
	err := repo.Create(context.Background(), db, &follow)

	require.NoError(t, err)
	require.Equal(t, int64(42), follow.ID)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestSellerFollowRepository_FindPageFollowers_CursorWithLimit(t *testing.T) {
	db, mockDB := newWishlistFollowRepoDB(t)
	repo := repository.NewSellerFollowRepository(config.NewConfig())

	cursorAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	rows := sqlmock.NewRows([]string{"id", "follower_id", "following_id", "created_at", "updated_at"}).
		AddRow(int64(1), int64(7), int64(9), cursorAt, cursorAt)
	mockDB.ExpectQuery(`SELECT \* FROM "seller_follows" WHERE following_id = \$1 AND \(created_at, id\) < \(\$2, \$3\) ORDER BY created_at DESC,id DESC LIMIT \$4`).
		WithArgs(int64(9), cursorAt, int64(9), 3).
		WillReturnRows(rows)

	followList := entity.SellerFollowList{}
	err := repo.FindPageFollowers(context.Background(), db, &followList, 9, cursorForTest(cursorAt, 9), true, 3)

	require.NoError(t, err)
	require.Len(t, followList, 1)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func cursorForTest(at time.Time, id int64) pagination.Cursor {
	return pagination.Cursor{CreatedAt: at, ID: id}
}
