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

func newNotificationRepoDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mockDB, err := sqlmock.New()
	require.NoError(t, err)

	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, PreferSimpleProtocol: true}), &gorm.Config{DisableAutomaticPing: true})
	require.NoError(t, err)

	return gormDB, mockDB
}

func TestNotificationRepository_Create_ConflictReloadsExisting(t *testing.T) {
	db, mockDB := newNotificationRepoDB(t)
	repo := repository.NewNotificationRepository(config.NewConfig())

	createdAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	mockDB.ExpectBegin()
	mockDB.ExpectQuery(`INSERT INTO "notifications" \("user_id","order_id","type","title","message","read_at","created_at","updated_at"\) VALUES \(\$1,\$2,\$3,\$4,\$5,\$6,\$7,\$8\) ON CONFLICT DO NOTHING RETURNING "id"`).
		WithArgs(int64(7), int64(99), entity.NotificationTypeOrderPaid, "Payment received", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mockDB.ExpectCommit()
	rows := sqlmock.NewRows([]string{"id", "user_id", "order_id", "type", "title", "message", "read_at", "created_at", "updated_at"}).
		AddRow(int64(42), int64(7), int64(99), entity.NotificationTypeOrderPaid, "Payment received", "msg", nil, createdAt, createdAt)
	mockDB.ExpectQuery(`SELECT \* FROM "notifications" WHERE user_id = \$1 AND order_id = \$2 AND type = \$3 LIMIT \$4`).
		WithArgs(int64(7), int64(99), entity.NotificationTypeOrderPaid, 1).
		WillReturnRows(rows)

	notification := entity.Notification{UserID: 7, OrderID: 99, Type: entity.NotificationTypeOrderPaid, Title: "Payment received", Message: "msg"}
	err := repo.Create(context.Background(), db, &notification)

	require.NoError(t, err)
	require.Equal(t, int64(42), notification.ID)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestNotificationRepository_CountUnreadByUserID(t *testing.T) {
	db, mockDB := newNotificationRepoDB(t)
	repo := repository.NewNotificationRepository(config.NewConfig())

	rows := sqlmock.NewRows([]string{"count"}).AddRow(int64(3))
	mockDB.ExpectQuery(`SELECT count\(\*\) FROM "notifications" WHERE user_id = \$1 AND read_at IS NULL`).
		WithArgs(int64(7)).
		WillReturnRows(rows)

	count, err := repo.CountUnreadByUserID(context.Background(), db, 7)

	require.NoError(t, err)
	require.Equal(t, int64(3), count)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestNotificationRepository_MarkRead_ForeignRowIsNotFound(t *testing.T) {
	db, mockDB := newNotificationRepoDB(t)
	repo := repository.NewNotificationRepository(config.NewConfig())

	mockDB.ExpectBegin()
	mockDB.ExpectExec(`UPDATE "notifications" SET "read_at"=\$1,"updated_at"=\$2 WHERE id = \$3 AND user_id = \$4 AND read_at IS NULL`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), int64(21), int64(7)).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mockDB.ExpectCommit()
	mockDB.ExpectQuery(`SELECT \* FROM "notifications" WHERE id = \$1 AND user_id = \$2 LIMIT \$3`).
		WithArgs(int64(21), int64(7), 1).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	notification := entity.Notification{ID: 21}
	err := repo.MarkRead(context.Background(), db, &notification, 7)

	require.Error(t, err)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestNotificationRepository_MarkRead_OwnRowFlipsReadAt(t *testing.T) {
	db, mockDB := newNotificationRepoDB(t)
	repo := repository.NewNotificationRepository(config.NewConfig())

	mockDB.ExpectBegin()
	mockDB.ExpectExec(`UPDATE "notifications" SET "read_at"=\$1,"updated_at"=\$2 WHERE id = \$3 AND user_id = \$4 AND read_at IS NULL`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), int64(21), int64(7)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mockDB.ExpectCommit()
	mockDB.ExpectQuery(`SELECT \* FROM "notifications"`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "order_id", "read_at"}).AddRow(21, 55, time.Now()))

	notification := entity.Notification{ID: 21}
	err := repo.MarkRead(context.Background(), db, &notification, 7)

	require.NoError(t, err)
	require.NotNil(t, notification.ReadAt)
	require.Equal(t, int64(55), notification.OrderID)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestNotificationRepository_MarkAllRead(t *testing.T) {
	db, mockDB := newNotificationRepoDB(t)
	repo := repository.NewNotificationRepository(config.NewConfig())

	mockDB.ExpectBegin()
	mockDB.ExpectExec(`UPDATE "notifications" SET "read_at"=now\(\),"updated_at"=\$1 WHERE user_id = \$2 AND read_at IS NULL`).
		WithArgs(sqlmock.AnyArg(), int64(7)).
		WillReturnResult(sqlmock.NewResult(0, 3))
	mockDB.ExpectCommit()

	updated, err := repo.MarkAllRead(context.Background(), db, 7)

	require.NoError(t, err)
	require.Equal(t, int64(3), updated)
	require.NoError(t, mockDB.ExpectationsWereMet())
}

func TestNotificationRepository_FindPageByUserID(t *testing.T) {
	db, mockDB := newNotificationRepoDB(t)
	repo := repository.NewNotificationRepository(config.NewConfig())

	createdAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	rows := sqlmock.NewRows([]string{"id", "user_id", "order_id", "type", "title", "message", "read_at", "created_at", "updated_at"}).
		AddRow(int64(21), int64(7), int64(99), entity.NotificationTypeOrderPaid, "Payment received", "msg", nil, createdAt, createdAt)
	mockDB.ExpectQuery(`SELECT \* FROM "notifications" WHERE user_id = \$1 ORDER BY created_at DESC,id DESC LIMIT \$2`).
		WithArgs(int64(7), 21).
		WillReturnRows(rows)

	list := entity.NotificationList{}
	err := repo.FindPageByUserID(context.Background(), db, &list, 7, pagination.Cursor{}, false, 21)

	require.NoError(t, err)
	require.Len(t, list, 1)
	require.NoError(t, mockDB.ExpectationsWereMet())
}
