package storyusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/storyusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestStoryUsecaseImpl_Create_Success(t *testing.T) {
	cfg := config.NewConfig()
	storyRepository := &mock.StoryRepositoryMock{}
	s3Client := &mock.S3ClientMock{}

	u := &storyusecase.StoryUsecaseImpl{
		Cfg:             cfg,
		StoryRepository: storyRepository,
		S3Client:        s3Client,
	}

	var existsReq dto.S3ObjectExistsRequest
	s3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		existsReq = req
		return dto.S3ObjectExistsResponse{Exists: true, Size: 1024}, nil
	}

	var created entity.Story
	storyRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story) error {
		story.ID = 11
		story.CreatedAt = time.Now()
		created = *story
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})

	res, err := u.Create(ctx, dto.CreateStoryRequest{Key: "user7/123-file.png"})

	require.Nil(t, err)
	require.Equal(t, "user7/123-file.png", existsReq.Key)
	require.Equal(t, int64(7), created.UserID)
	require.Contains(t, created.ImageURL, "user7/123-file.png")
	require.WithinDuration(t, time.Now().Add(24*time.Hour), created.ExpiresAt, time.Minute)
	require.Equal(t, int64(11), res.ID)
	require.Equal(t, int64(7), res.UserID)
	require.Equal(t, created.ImageURL, res.ImageURL)
}

func TestStoryUsecaseImpl_Create_Fail_ValidateStruct(t *testing.T) {
	u := &storyusecase.StoryUsecaseImpl{}

	res, err := u.Create(context.Background(), dto.CreateStoryRequest{})

	require.Equal(t, dto.StoryResponse{}, res)
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestStoryUsecaseImpl_Create_Fail_KeyNotOwnedByCaller(t *testing.T) {
	u := &storyusecase.StoryUsecaseImpl{}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "victim"})

	_, err := u.Create(ctx, dto.CreateStoryRequest{Key: "victim2/123-file.png"})

	require.NotNil(t, err)
	require.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
}

func TestStoryUsecaseImpl_Create_Fail_ObjectMissingInStorage(t *testing.T) {
	s3Client := &mock.S3ClientMock{}
	s3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: false}, nil
	}

	u := &storyusecase.StoryUsecaseImpl{
		Cfg:      config.NewConfig(),
		S3Client: s3Client,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})

	_, err := u.Create(ctx, dto.CreateStoryRequest{Key: "user7/123-file.png"})

	require.NotNil(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestStoryUsecaseImpl_Create_Fail_Repository(t *testing.T) {
	s3Client := &mock.S3ClientMock{}
	s3Client.ObjectExistsFunc = func(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
		return dto.S3ObjectExistsResponse{Exists: true, Size: 10}, nil
	}
	storyRepository := &mock.StoryRepositoryMock{}
	storyRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story) error {
		return errors.New("insert failed")
	}

	u := &storyusecase.StoryUsecaseImpl{
		Cfg:             config.NewConfig(),
		StoryRepository: storyRepository,
		S3Client:        s3Client,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})

	_, err := u.Create(ctx, dto.CreateStoryRequest{Key: "user7/123-file.png"})

	require.NotNil(t, err)
}
