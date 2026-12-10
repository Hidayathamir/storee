package imageusecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/imageusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestImageUsecaseImpl_GetImage_ReturnsTaggedUsers(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	imageTagRepository := &mock.ImageTagRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                 gormDB,
		ImageRepository:    imageRepository,
		ImageTagRepository: imageTagRepository,
		UserRepository:     userRepository,
	}

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		*image = entity.Image{ID: 10, UserID: 1, URL: "u"}
		return nil
	}

	x, y := 0.25, 0.75
	imageTagRepository.FindByImageIDFunc = func(ctx context.Context, db *gorm.DB, tagList *entity.ImageTagList, imageID int64) error {
		*tagList = entity.ImageTagList{
			{ImageID: 10, TaggedUserID: 2, X: &x, Y: &y},
			{ImageID: 10, TaggedUserID: 3},
		}
		return nil
	}
	userRepository.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
		require.ElementsMatch(t, []int64{2, 3}, ids)
		*userList = entity.UserList{
			{ID: 3, Username: "three", Name: "Three"},
			{ID: 2, Username: "two", Name: "Two", AvatarURL: "avatar"},
		}
		return nil
	}

	res, err := u.GetImage(context.Background(), dto.GetImageRequest{ID: 10})

	require.Nil(t, err)
	require.Len(t, res.TaggedUsers, 2)
	require.Equal(t, int64(2), res.TaggedUsers[0].UserID)
	require.Equal(t, "two", res.TaggedUsers[0].Username)
	require.Equal(t, "avatar", res.TaggedUsers[0].AvatarURL)
	require.Equal(t, &x, res.TaggedUsers[0].X)
	require.Equal(t, &y, res.TaggedUsers[0].Y)
	require.Equal(t, int64(3), res.TaggedUsers[1].UserID)
}

func TestImageUsecaseImpl_GetTaggedImages_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}
	imageTagRepository := &mock.ImageTagRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                 gormDB,
		UserRepository:     userRepository,
		ImageTagRepository: imageTagRepository,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		*user = entity.User{ID: 5}
		return nil
	}
	imageTagRepository.FindImagesByTaggedUserIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageList, taggedUserID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(5), taggedUserID)
		require.Equal(t, 2, limit)
		*imageList = entity.ImageList{
			{ID: 30, UserID: 1, CreatedAt: base.Add(2 * time.Hour)},
			{ID: 20, UserID: 1, CreatedAt: base.Add(time.Hour)},
		}
		return nil
	}

	res, err := u.GetTaggedImages(context.Background(), dto.TaggedImagesRequest{UserID: 5, Page: dto.PageRequest{Limit: 1}})

	require.Nil(t, err)
	require.Len(t, res.Data, 1)
	require.Equal(t, int64(30), res.Data[0].ID)
	require.NotEmpty(t, res.NextCursor)
}

func TestImageUsecaseImpl_GetTaggedImages_Fail_UserNotFound(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:             gormDB,
		UserRepository: userRepository,
	}

	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		return errkit.SetCode(assert.AnError, 404)
	}

	res, err := u.GetTaggedImages(context.Background(), dto.TaggedImagesRequest{UserID: 5})

	require.Equal(t, dto.TaggedImagesResponse{}, res)
	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_UpdateImage_ResyncsTags(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	imageTagRepository := &mock.ImageTagRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}
	imageProducer := &mock.ImageProducerMock{}
	notifUsecase := &mock.NotifUsecaseMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                 gormDB,
		ImageRepository:    imageRepository,
		ImageTagRepository: imageTagRepository,
		UserRepository:     userRepository,
		ImageProducer:      imageProducer,
		NotifUsecase:       notifUsecase,
		HashtagUsecase: &mock.HashtagUsecaseMock{
			SyncImageHashtagsFunc: func(ctx context.Context, db *gorm.DB, req dto.SyncImageHashtagsRequest) error {
				return nil
			},
		},
	}
	imageProducer.SendMentionSyncFunc = func(ctx context.Context, db *gorm.DB, event *dto.MentionSyncEvent) error {
		return nil
	}

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		*image = entity.Image{ID: 5, UserID: 7}
		return nil
	}
	imageRepository.UpdateCaptionByIDFunc = func(ctx context.Context, db *gorm.DB, id int64, caption string) error {
		return nil
	}
	userRepository.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
		require.ElementsMatch(t, []int64{1, 2, 99, 3}, ids)
		*userList = entity.UserList{{ID: 1}, {ID: 2}, {ID: 3}}
		return nil
	}

	var stored entity.ImageTagList
	imageTagRepository.ReplaceImageTagsFunc = func(ctx context.Context, db *gorm.DB, imageID int64, tagList entity.ImageTagList) error {
		require.Equal(t, int64(5), imageID)
		stored = tagList
		return nil
	}

	var synced []int64
	notifUsecase.SyncTagsFunc = func(ctx context.Context, req dto.SyncNotificationTagsRequest) error {
		require.Equal(t, int64(5), req.ImageID)
		require.Equal(t, int64(7), req.ActorID)
		synced = req.UserIDs
		return nil
	}

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	x := 0.5
	err := u.UpdateImage(ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7}), dto.UpdateImageRequest{
		ID:      5,
		Caption: "caption",
		Tags: dto.ImageTagInputList{
			{UserID: 1, X: &x},
			{UserID: 2},
			{UserID: 99},
		},
		TaggedUserIDs: []int64{3, 1},
	})

	require.Nil(t, err)
	require.Len(t, stored, 3)
	require.Equal(t, int64(1), stored[0].TaggedUserID)
	require.Equal(t, &x, stored[0].X)
	require.Equal(t, int64(3), stored[2].TaggedUserID)
	require.Equal(t, []int64{1, 2, 3}, synced)
}

func TestImageUsecaseImpl_ConfirmUpload_StoresAndNotifiesTags(t *testing.T) {
	cfg := config.NewConfig()
	gormDB, mockDB := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	imageTagRepository := &mock.ImageTagRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}
	imageProducer := &mock.ImageProducerMock{}
	s3Client := &mock.S3ClientMock{}
	notifUsecase := &mock.NotifUsecaseMock{}

	u := &imageusecase.ImageUsecaseImpl{
		Cfg:                cfg,
		DB:                 gormDB,
		ImageRepository:    imageRepository,
		ImageTagRepository: imageTagRepository,
		UserRepository:     userRepository,
		ImageProducer:      imageProducer,
		S3Client:           s3Client,
		NotifUsecase:       notifUsecase,
		HashtagUsecase: &mock.HashtagUsecaseMock{
			SyncImageHashtagsFunc: func(ctx context.Context, db *gorm.DB, req dto.SyncImageHashtagsRequest) error {
				return nil
			},
		},
	}

	s3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: true}, nil
	}
	imageRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image) error {
		image.ID = 11
		return nil
	}
	userRepository.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
		require.ElementsMatch(t, []int64{2, 3}, ids)
		*userList = entity.UserList{{ID: 2}, {ID: 3}}
		return nil
	}
	var stored entity.ImageTagList
	imageTagRepository.ReplaceImageTagsFunc = func(ctx context.Context, db *gorm.DB, imageID int64, tagList entity.ImageTagList) error {
		require.Equal(t, int64(11), imageID)
		stored = tagList
		return nil
	}
	imageProducer.SendImageUploadedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageUploadedEvent) error {
		return nil
	}
	imageProducer.SendMentionSyncFunc = func(ctx context.Context, db *gorm.DB, event *dto.MentionSyncEvent) error {
		return nil
	}
	var synced []int64
	notifUsecase.SyncTagsFunc = func(ctx context.Context, req dto.SyncNotificationTagsRequest) error {
		require.Equal(t, int64(11), req.ImageID)
		synced = req.UserIDs
		return nil
	}

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	_, err := u.ConfirmUpload(ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "owner"}), dto.ConfirmUploadImageRequest{
		Key:           "owner/file.png",
		Caption:       "caption",
		Tags:          dto.ImageTagInputList{{UserID: 2}},
		TaggedUserIDs: []int64{3, 2},
	})

	require.Nil(t, err)
	require.Len(t, stored, 2)
	require.Equal(t, []int64{2, 3}, synced)
}
