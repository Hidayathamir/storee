package storyusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/storyusecase"
	"github.com/Hidayathamir/storee/pkg/constant/s3key"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestStoryUsecaseImpl_Delete_Success(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	storyRepository := &mock.StoryRepositoryMock{}
	s3Client := &mock.S3ClientMock{}
	cfg := config.NewConfig()

	u := &storyusecase.StoryUsecaseImpl{
		Cfg:             cfg,
		DB:              gormDB,
		StoryRepository: storyRepository,
		S3Client:        s3Client,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	imageURL := "http://localhost:9100/image/user/123_file.jpg"
	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		require.Equal(t, int64(5), id)
		*story = entity.Story{ID: 5, UserID: 7, ImageURL: imageURL}
		return nil
	}

	var deletedID int64
	storyRepository.DeleteByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story) error {
		deletedID = story.ID
		return nil
	}

	var deletedKey string
	s3Client.DeleteObjectFunc = func(ctx context.Context, req dto.S3DeleteObjectRequest) (dto.S3DeleteObjectResponse, error) {
		deletedKey = req.Key
		return dto.S3DeleteObjectResponse{Deleted: true}, nil
	}

	mockDB.ExpectBegin()
	mockDB.ExpectCommit()

	err := u.Delete(ctx, dto.DeleteStoryRequest{ID: 5})

	require.Nil(t, err)
	require.Equal(t, int64(5), deletedID)
	require.Equal(t, s3key.KeyFromImageURL(cfg.GetAWSBaseEndpoint(), imageURL), deletedKey)
}

func TestStoryUsecaseImpl_Delete_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &storyusecase.StoryUsecaseImpl{
		DB:              gormDB,
		StoryRepository: &mock.StoryRepositoryMock{},
	}

	err := u.Delete(context.Background(), dto.DeleteStoryRequest{ID: 0})

	require.NotNil(t, err)
}

func TestStoryUsecaseImpl_Delete_Fail_NotOwner(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	storyRepository := &mock.StoryRepositoryMock{}
	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		*story = entity.Story{ID: id, UserID: 99}
		return nil
	}

	u := &storyusecase.StoryUsecaseImpl{
		DB:              gormDB,
		StoryRepository: storyRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	err := u.Delete(ctx, dto.DeleteStoryRequest{ID: 5})

	require.NotNil(t, err)
	require.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
	require.Empty(t, storyRepository.DeleteByIDCalls())
}

func TestStoryUsecaseImpl_Delete_Fail_DeleteObject(t *testing.T) {
	gormDB, mockDB := newFakeDB(t)
	storyRepository := &mock.StoryRepositoryMock{}
	s3Client := &mock.S3ClientMock{}

	u := &storyusecase.StoryUsecaseImpl{
		Cfg:             config.NewConfig(),
		DB:              gormDB,
		StoryRepository: storyRepository,
		S3Client:        s3Client,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		*story = entity.Story{ID: id, UserID: 7, ImageURL: "http://localhost:9100/image/user/123_file.jpg"}
		return nil
	}
	storyRepository.DeleteByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story) error {
		return nil
	}
	s3Client.DeleteObjectFunc = func(ctx context.Context, req dto.S3DeleteObjectRequest) (dto.S3DeleteObjectResponse, error) {
		return dto.S3DeleteObjectResponse{}, errors.New("s3 delete failed")
	}

	mockDB.ExpectBegin()
	mockDB.ExpectRollback()

	err := u.Delete(ctx, dto.DeleteStoryRequest{ID: 5})

	require.NotNil(t, err)
}
