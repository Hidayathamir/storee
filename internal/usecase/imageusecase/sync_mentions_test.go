package imageusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/imageusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestImageUsecaseImpl_SyncMentions_ImageCaption(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}
	notifUsecase := &mock.NotifUsecaseMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		UserRepository:  userRepository,
		NotifUsecase:    notifUsecase,
	}

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		require.Equal(t, int64(10), id)
		*image = entity.Image{ID: 10, UserID: 7, Caption: "thanks @Alice and @bob, not @ghost"}
		return nil
	}

	var gotUsernames []string
	userRepository.FindByUsernamesFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, usernames []string) error {
		gotUsernames = usernames
		*userList = entity.UserList{{ID: 2}, {ID: 3}}
		return nil
	}

	var gotReq dto.SyncNotificationMentionsRequest
	notifUsecase.SyncMentionsFunc = func(ctx context.Context, req dto.SyncNotificationMentionsRequest) error {
		gotReq = req
		return nil
	}

	err := u.SyncMentions(context.Background(), dto.SyncMentionsRequest{
		SourceType: entity.NotificationSourceImage,
		SourceID:   10,
	})

	require.Nil(t, err)
	require.Equal(t, []string{"alice", "bob", "ghost"}, gotUsernames)
	require.Equal(t, dto.SyncNotificationMentionsRequest{
		SourceType: entity.NotificationSourceImage,
		SourceID:   10,
		ActorID:    7,
		ImageID:    10,
		UserIDs:    []int64{2, 3},
	}, gotReq)
}

func TestImageUsecaseImpl_SyncMentions_Comment(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	commentRepository := &mock.CommentRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}
	notifUsecase := &mock.NotifUsecaseMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: commentRepository,
		UserRepository:    userRepository,
		NotifUsecase:      notifUsecase,
	}

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		require.Equal(t, int64(20), id)
		*comment = entity.Comment{ID: 20, UserID: 4, ImageID: 9, Comment: "hi @carol"}
		return nil
	}
	userRepository.FindByUsernamesFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, usernames []string) error {
		*userList = entity.UserList{{ID: 5}}
		return nil
	}

	var gotReq dto.SyncNotificationMentionsRequest
	notifUsecase.SyncMentionsFunc = func(ctx context.Context, req dto.SyncNotificationMentionsRequest) error {
		gotReq = req
		return nil
	}

	err := u.SyncMentions(context.Background(), dto.SyncMentionsRequest{
		SourceType: entity.NotificationSourceComment,
		SourceID:   20,
	})

	require.Nil(t, err)
	require.Equal(t, dto.SyncNotificationMentionsRequest{
		SourceType: entity.NotificationSourceComment,
		SourceID:   20,
		ActorID:    4,
		ImageID:    9,
		UserIDs:    []int64{5},
	}, gotReq)
}

func TestImageUsecaseImpl_SyncMentions_DeletedSourceClearsMentions(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	commentRepository := &mock.CommentRepositoryMock{}
	notifUsecase := &mock.NotifUsecaseMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                gormDB,
		CommentRepository: commentRepository,
		NotifUsecase:      notifUsecase,
	}

	commentRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, comment *entity.Comment, id int64) error {
		return gorm.ErrRecordNotFound
	}

	var gotReq dto.SyncNotificationMentionsRequest
	notifUsecase.SyncMentionsFunc = func(ctx context.Context, req dto.SyncNotificationMentionsRequest) error {
		gotReq = req
		return nil
	}

	err := u.SyncMentions(context.Background(), dto.SyncMentionsRequest{
		SourceType: entity.NotificationSourceComment,
		SourceID:   20,
	})

	require.Nil(t, err)
	require.Equal(t, dto.SyncNotificationMentionsRequest{
		SourceType: entity.NotificationSourceComment,
		SourceID:   20,
	}, gotReq)
}

func TestImageUsecaseImpl_SyncMentions_UnknownSourceType(t *testing.T) {
	u := &imageusecase.ImageUsecaseImpl{DB: &gorm.DB{}}

	err := u.SyncMentions(context.Background(), dto.SyncMentionsRequest{SourceType: "video", SourceID: 1})

	require.NotNil(t, err)
	require.Equal(t, 400, errkit.GetHTTPError(err).HTTPCode)
}
