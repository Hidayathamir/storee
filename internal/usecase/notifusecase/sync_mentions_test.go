package notifusecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/notifusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestNotifUsecaseImpl_SyncMentions_AddsAndRemoves(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	notificationRepository := &mock.NotificationRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}
	publisher := &mock.NotificationPublisherMock{}

	u := &notifusecase.NotifUsecaseImpl{
		DB:                     gormDB,
		NotificationRepository: notificationRepository,
		UserRepository:         userRepository,
		NotificationPublisher:  publisher,
	}

	notificationRepository.FindMentionedUserIDsBySourceFunc = func(ctx context.Context, db *gorm.DB, sourceType string, sourceID int64) ([]int64, error) {
		require.Equal(t, entity.NotificationSourceComment, sourceType)
		require.Equal(t, int64(20), sourceID)
		return []int64{3}, nil
	}

	var keptUserIDs []int64
	notificationRepository.DeleteMentionsExceptUsersFunc = func(ctx context.Context, db *gorm.DB, sourceType string, sourceID int64, keepUserIDs []int64) error {
		keptUserIDs = keepUserIDs
		return nil
	}

	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		require.Equal(t, int64(7), id)
		*user = entity.User{ID: 7, Name: "Actor"}
		return nil
	}

	createdAt := time.Now()
	var created *entity.Notification
	notificationRepository.CreateMentionIfAbsentFunc = func(ctx context.Context, db *gorm.DB, notification *entity.Notification) (bool, error) {
		created = notification
		notification.ID = 99
		notification.CreatedAt = createdAt
		return true, nil
	}

	var publishedUserID int64
	var published dto.NotificationResponse
	publisher.PublishFunc = func(ctx context.Context, userID int64, notification dto.NotificationResponse) error {
		publishedUserID = userID
		published = notification
		return nil
	}

	err := u.SyncMentions(context.Background(), dto.SyncNotificationMentionsRequest{
		SourceType: entity.NotificationSourceComment,
		SourceID:   20,
		ActorID:    7,
		ImageID:    9,
		UserIDs:    []int64{2, 2, 2},
	})

	require.Nil(t, err)
	require.Equal(t, []int64{2}, keptUserIDs)
	require.NotNil(t, created)
	require.Equal(t, entity.Notification{
		ID:         99,
		UserID:     2,
		ActorID:    7,
		Type:       entity.NotificationTypeMention,
		ImageID:    9,
		SourceType: entity.NotificationSourceComment,
		SourceID:   20,
		CreatedAt:  createdAt,
	}, *created)
	require.Equal(t, int64(2), publishedUserID)
	require.Equal(t, int64(99), published.ID)
	require.Equal(t, "Actor", published.ActorName)
	require.Equal(t, entity.NotificationTypeMention, published.Type)
	require.Equal(t, int64(9), published.ImageID)
	require.Len(t, notificationRepository.CreateMentionIfAbsentCalls(), 1)
	require.Len(t, publisher.PublishCalls(), 1)
}

func TestNotifUsecaseImpl_SyncMentions_RemovesOnly(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	notificationRepository := &mock.NotificationRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}
	publisher := &mock.NotificationPublisherMock{}

	u := &notifusecase.NotifUsecaseImpl{
		DB:                     gormDB,
		NotificationRepository: notificationRepository,
		UserRepository:         userRepository,
		NotificationPublisher:  publisher,
	}

	notificationRepository.FindMentionedUserIDsBySourceFunc = func(ctx context.Context, db *gorm.DB, sourceType string, sourceID int64) ([]int64, error) {
		return []int64{2, 3}, nil
	}

	var keptUserIDs []int64
	var deleteCalled bool
	notificationRepository.DeleteMentionsExceptUsersFunc = func(ctx context.Context, db *gorm.DB, sourceType string, sourceID int64, keepUserIDs []int64) error {
		deleteCalled = true
		keptUserIDs = keepUserIDs
		return nil
	}

	err := u.SyncMentions(context.Background(), dto.SyncNotificationMentionsRequest{
		SourceType: entity.NotificationSourceImage,
		SourceID:   10,
		ActorID:    7,
	})

	require.Nil(t, err)
	require.True(t, deleteCalled)
	require.Empty(t, keptUserIDs)
	require.Empty(t, notificationRepository.CreateMentionIfAbsentCalls())
	require.Empty(t, publisher.PublishCalls())
	require.Empty(t, userRepository.FindByIDCalls())
}

func TestNotifUsecaseImpl_SyncMentions_IgnoresSelf(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	notificationRepository := &mock.NotificationRepositoryMock{}

	u := &notifusecase.NotifUsecaseImpl{
		DB:                     gormDB,
		NotificationRepository: notificationRepository,
	}

	notificationRepository.FindMentionedUserIDsBySourceFunc = func(ctx context.Context, db *gorm.DB, sourceType string, sourceID int64) ([]int64, error) {
		return nil, nil
	}

	var keptUserIDs []int64
	notificationRepository.DeleteMentionsExceptUsersFunc = func(ctx context.Context, db *gorm.DB, sourceType string, sourceID int64, keepUserIDs []int64) error {
		keptUserIDs = keepUserIDs
		return nil
	}

	err := u.SyncMentions(context.Background(), dto.SyncNotificationMentionsRequest{
		SourceType: entity.NotificationSourceImage,
		SourceID:   10,
		ActorID:    7,
		UserIDs:    []int64{7, 7},
	})

	require.Nil(t, err)
	require.Empty(t, keptUserIDs)
	require.Empty(t, notificationRepository.CreateMentionIfAbsentCalls())
}

func TestNotifUsecaseImpl_SyncMentions_UnknownSourceType(t *testing.T) {
	u := &notifusecase.NotifUsecaseImpl{DB: &gorm.DB{}}

	err := u.SyncMentions(context.Background(), dto.SyncNotificationMentionsRequest{SourceType: "video", SourceID: 1})

	require.NotNil(t, err)
	require.Equal(t, 400, errkit.GetHTTPError(err).HTTPCode)
}
