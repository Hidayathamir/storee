package imageusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/usecase/imageusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestImageUsecaseImpl_Like_Success(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	LikeRepository := &mock.LikeRepositoryMock{}
	ImageProducer := &mock.ImageProducerMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:             gormDB,
		LikeRepository: LikeRepository,
		ImageProducer:  ImageProducer,
	}

	req := &dto.LikeImageRequest{
		ImageID: 100,
	}

	LikeRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Like) error {
		return nil
	}

	ImageProducer.SendImageLikedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageLikedEvent) error {
		return nil
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	err := u.Like(ctx, *req)

	require.Nil(t, err)
}

func TestImageUsecaseImpl_Like_Success_AlreadyExists(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	LikeRepository := &mock.LikeRepositoryMock{}
	// ImageProducer is left without funcs on purpose: a duplicate like must not
	// publish a counter event, so any call would panic and fail the test.
	ImageProducer := &mock.ImageProducerMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:             gormDB,
		LikeRepository: LikeRepository,
		ImageProducer:  ImageProducer,
	}

	LikeRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Like) error {
		// Mirrors the repository, which wraps the sentinel with its call site.
		return errkit.AddFuncName(repository.ErrAlreadyExists, "imageusecase_test.TestImageUsecaseImpl_Like_Success_AlreadyExists")
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	err := u.Like(ctx, dto.LikeImageRequest{ImageID: 100})

	require.Nil(t, err)
}

func TestImageUsecaseImpl_Like_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{
		DB: gormDB,
	}

	req := &dto.LikeImageRequest{}

	err := u.Like(context.Background(), *req)

	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestImageUsecaseImpl_Like_Fail_Create(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	LikeRepository := &mock.LikeRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:             gormDB,
		LikeRepository: LikeRepository,
	}

	req := &dto.LikeImageRequest{
		ImageID: 100,
	}

	LikeRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Like) error {
		return assert.AnError
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	err := u.Like(ctx, *req)

	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestImageUsecaseImpl_Like_Fail_Send(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	LikeRepository := &mock.LikeRepositoryMock{}
	ImageProducer := &mock.ImageProducerMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:             gormDB,
		LikeRepository: LikeRepository,
		ImageProducer:  ImageProducer,
	}

	req := &dto.LikeImageRequest{
		ImageID: 100,
	}

	LikeRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Like) error {
		return nil
	}

	ImageProducer.SendImageLikedFunc = func(ctx context.Context, db *gorm.DB, event *dto.ImageLikedEvent) error {
		return assert.AnError
	}

	ctx := context.Background()
	ctx = ctxuserauth.Set(ctx, &dto.UserAuth{ID: 1})

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	err := u.Like(ctx, *req)

	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}
