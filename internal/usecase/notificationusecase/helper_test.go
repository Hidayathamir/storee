package notificationusecase_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/notificationusecase"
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

type notificationFakes struct {
	Usecase      *notificationusecase.NotificationUsecaseImpl
	Notification *mock.NotificationRepositoryMock
	Publisher    *mock.NotificationPublisherMock
	DB           sqlmock.Sqlmock
}

func newNotificationUsecase(t *testing.T) notificationFakes {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
	notificationRepo := &mock.NotificationRepositoryMock{}

	notificationRepo.CreateFunc = func(ctx context.Context, db *gorm.DB, notification *entity.Notification) error {
		notification.ID = 11
		notification.CreatedAt = time.Now()
		return nil
	}
	notificationRepo.FindPageByUserIDFunc = func(ctx context.Context, db *gorm.DB, notificationList *entity.NotificationList, userID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
		*notificationList = entity.NotificationList{
			{ID: 21, UserID: userID, OrderID: 99, Type: entity.NotificationTypeOrderPaid, Title: "Payment received", Message: "Your payment for order #99 was received. We are preparing your order."},
		}
		return nil
	}
	notificationRepo.CountUnreadByUserIDFunc = func(ctx context.Context, db *gorm.DB, userID int64) (int64, error) {
		return 2, nil
	}
	notificationRepo.MarkReadFunc = func(ctx context.Context, db *gorm.DB, notification *entity.Notification, userID int64) error {
		now := time.Now()
		notification.UserID = userID
		notification.OrderID = 99
		notification.Type = entity.NotificationTypeOrderPaid
		notification.ReadAt = &now
		return nil
	}
	notificationRepo.MarkAllReadFunc = func(ctx context.Context, db *gorm.DB, userID int64) (int64, error) {
		return 2, nil
	}

	publisher := &mock.NotificationPublisherMock{PublishCreatedFunc: func(context.Context, int64) error { return nil }}
	u := &notificationusecase.NotificationUsecaseImpl{
		Config:                 config.NewConfig(),
		DB:                     gormDB,
		NotificationRepository: notificationRepo,
		NotificationPublisher:  publisher,
	}

	return notificationFakes{Usecase: u, Notification: notificationRepo, Publisher: publisher, DB: sqlMockDB}
}
