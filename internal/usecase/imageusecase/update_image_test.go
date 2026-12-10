package imageusecase_test

import (
	"context"
	"testing"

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

func TestImageUsecaseImpl_UpdateImage_Success(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}
	imageProducer := &mock.ImageProducerMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
		ImageProducer:   imageProducer,
		HashtagUsecase:  &mock.HashtagUsecaseMock{},
	}
	imageProducer.SendMentionSyncFunc = func(ctx context.Context, db *gorm.DB, event *dto.MentionSyncEvent) error {
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		require.Equal(t, int64(5), id)
		*image = entity.Image{ID: 5, UserID: 7}
		return nil
	}
	var gotCaption string
	imageRepository.UpdateCaptionByIDFunc = func(ctx context.Context, db *gorm.DB, id int64, caption string) error {
		require.Equal(t, int64(5), id)
		gotCaption = caption
		return nil
	}

	var synced dto.SyncImageHashtagsRequest
	hashtagUsecase := &mock.HashtagUsecaseMock{
		SyncImageHashtagsFunc: func(ctx context.Context, db *gorm.DB, req dto.SyncImageHashtagsRequest) error {
			require.NotNil(t, db)
			synced = req
			return nil
		},
	}
	u.HashtagUsecase = hashtagUsecase

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	err := u.UpdateImage(ctx, dto.UpdateImageRequest{ID: 5, Caption: "new caption #sunset"})

	require.Nil(t, err)
	require.Equal(t, "new caption #sunset", gotCaption)
	require.Equal(t, dto.SyncImageHashtagsRequest{ImageID: 5, Caption: "new caption #sunset"}, synced)
}

func TestImageUsecaseImpl_UpdateImage_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: &mock.ImageRepositoryMock{},
	}

	err := u.UpdateImage(context.Background(), dto.UpdateImageRequest{ID: 5, Caption: ""})

	require.NotNil(t, err)
}

func TestImageUsecaseImpl_UpdateImage_Fail_NotOwner(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		*image = entity.Image{ID: 5, UserID: 99}
		return nil
	}

	err := u.UpdateImage(ctx, dto.UpdateImageRequest{ID: 5, Caption: "x"})

	require.NotNil(t, err)
	require.Equal(t, 403, errkit.GetHTTPError(err).HTTPCode)
}

func TestImageUsecaseImpl_UpdateImage_Fail_FindByID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return assert.AnError
	}

	err := u.UpdateImage(ctx, dto.UpdateImageRequest{ID: 5, Caption: "x"})

	require.ErrorIs(t, err, assert.AnError)
}
