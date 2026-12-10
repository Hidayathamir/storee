package savedusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/usecase/savedusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestSavedUsecaseImpl_Save_Success(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}
	ImageRepository := &mock.ImageRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
		ImageRepository: ImageRepository,
	}

	ImageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return nil
	}

	var got *entity.SavedPost
	SavedRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, savedPost *entity.SavedPost) error {
		got = savedPost
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	err := u.Save(ctx, dto.SaveImageRequest{ImageID: 100})

	require.Nil(t, err)
	require.NotNil(t, got)
	assert.Equal(t, int64(7), got.UserID)
	assert.Equal(t, int64(100), got.ImageID)
}

func TestSavedUsecaseImpl_Save_Success_AlreadyExists(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}
	ImageRepository := &mock.ImageRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
		ImageRepository: ImageRepository,
	}

	ImageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return nil
	}

	SavedRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, savedPost *entity.SavedPost) error {
		return errkit.AddFuncName(repository.ErrAlreadyExists, "savedusecase_test.TestSavedUsecaseImpl_Save_Success_AlreadyExists")
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	err := u.Save(ctx, dto.SaveImageRequest{ImageID: 100})

	require.Nil(t, err)
}

func TestSavedUsecaseImpl_Save_Fail_ValidateStruct(t *testing.T) {
	u := &savedusecase.SavedUsecaseImpl{}

	err := u.Save(context.Background(), dto.SaveImageRequest{})

	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestSavedUsecaseImpl_Save_Fail_ImageNotFound(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}
	ImageRepository := &mock.ImageRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
		ImageRepository: ImageRepository,
	}

	ImageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return assert.AnError
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	err := u.Save(ctx, dto.SaveImageRequest{ImageID: 100})

	require.ErrorIs(t, err, assert.AnError)
}

func TestSavedUsecaseImpl_Save_Fail_Create(t *testing.T) {
	SavedRepository := &mock.SavedRepositoryMock{}
	ImageRepository := &mock.ImageRepositoryMock{}

	u := &savedusecase.SavedUsecaseImpl{
		SavedRepository: SavedRepository,
		ImageRepository: ImageRepository,
	}

	ImageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, image *entity.Image, id int64) error {
		return nil
	}

	SavedRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, savedPost *entity.SavedPost) error {
		return assert.AnError
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	err := u.Save(ctx, dto.SaveImageRequest{ImageID: 100})

	require.ErrorIs(t, err, assert.AnError)
}
