package repostusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/usecase/repostusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestRepostUsecaseImpl_Repost_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}
	imageRepository := &mock.ImageRepositoryMock{}

	u := &repostusecase.RepostUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
		ImageRepository:  imageRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 3})

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		require.Equal(t, int64(100), id)
		*image = entity.Image{ID: 100}
		return nil
	}

	var got *entity.Repost
	repostRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, repost *entity.Repost) error {
		got = repost
		return nil
	}

	err := u.Repost(ctx, dto.RepostImageRequest{ImageID: 100})

	require.Nil(t, err)
	require.NotNil(t, got)
	require.Equal(t, int64(3), got.UserID)
	require.Equal(t, int64(100), got.ImageID)
}

func TestRepostUsecaseImpl_Repost_Success_AlreadyExists(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}
	imageRepository := &mock.ImageRepositoryMock{}

	u := &repostusecase.RepostUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
		ImageRepository:  imageRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 3})

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return nil
	}
	repostRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, repost *entity.Repost) error {
		return errkit.AddFuncName(repository.ErrAlreadyExists, "repostusecase_test.TestRepostUsecaseImpl_Repost_Success_AlreadyExists")
	}

	err := u.Repost(ctx, dto.RepostImageRequest{ImageID: 100})

	require.Nil(t, err)
}

func TestRepostUsecaseImpl_Repost_Fail_InvalidRequest(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &repostusecase.RepostUsecaseImpl{DB: gormDB}

	err := u.Repost(context.Background(), dto.RepostImageRequest{})

	require.Error(t, err)
}

func TestRepostUsecaseImpl_Repost_Fail_ImageNotFound(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	imageRepository := &mock.ImageRepositoryMock{}

	u := &repostusecase.RepostUsecaseImpl{
		DB:              gormDB,
		ImageRepository: imageRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 3})

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return assert.AnError
	}

	err := u.Repost(ctx, dto.RepostImageRequest{ImageID: 100})

	require.ErrorIs(t, err, assert.AnError)
}

func TestRepostUsecaseImpl_Repost_Fail_Create(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}
	imageRepository := &mock.ImageRepositoryMock{}

	u := &repostusecase.RepostUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
		ImageRepository:  imageRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 3})

	imageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return nil
	}
	repostRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, repost *entity.Repost) error {
		return assert.AnError
	}

	err := u.Repost(ctx, dto.RepostImageRequest{ImageID: 100})

	require.ErrorIs(t, err, assert.AnError)
}
