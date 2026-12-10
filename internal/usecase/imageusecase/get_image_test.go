package imageusecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/imageusecase"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestImageUsecaseImpl_GetImage_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	ImageRepository := &mock.ImageRepositoryMock{}
	ImageTagRepository := &mock.ImageTagRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:                 gormDB,
		ImageRepository:    ImageRepository,
		ImageTagRepository: ImageTagRepository,
	}

	req := &dto.GetImageRequest{
		ID: 100,
	}

	ImageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Image, id int64) error {
		entityMoqParam.ID = 100
		entityMoqParam.UserID = 1
		entityMoqParam.URL = "url"
		return nil
	}
	ImageTagRepository.FindByImageIDFunc = func(ctx context.Context, db *gorm.DB, tagList *entity.ImageTagList, imageID int64) error {
		return nil
	}

	res, err := u.GetImage(context.Background(), *req)

	expected := dto.ImageResponse{
		ID:          100,
		UserID:      1,
		URL:         "url",
		TaggedUsers: dto.TaggedUserResponseList{},
		CreatedAt:   time.Time{},
		UpdatedAt:   time.Time{},
	}

	require.Equal(t, expected, res)
	require.Nil(t, err)
}

func TestImageUsecaseImpl_GetImage_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{
		DB: gormDB,
	}

	req := &dto.GetImageRequest{}

	res, err := u.GetImage(context.Background(), *req)

	require.Equal(t, dto.ImageResponse{}, res)
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestImageUsecaseImpl_GetImage_Fail_FindByID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	ImageRepository := &mock.ImageRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:              gormDB,
		ImageRepository: ImageRepository,
	}

	req := &dto.GetImageRequest{
		ID: 100,
	}

	ImageRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.Image, id int64) error {
		return assert.AnError
	}

	res, err := u.GetImage(context.Background(), *req)

	require.Equal(t, dto.ImageResponse{}, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}
