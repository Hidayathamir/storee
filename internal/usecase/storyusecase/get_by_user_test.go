package storyusecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/storyusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

var errDB = errors.New("db failed")

func TestStoryUsecaseImpl_GetByUserID_Success(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}

	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository: storyRepository,
	}

	now := time.Now()
	storyRepository.FindActiveByUserIDFunc = func(ctx context.Context, db *gorm.DB, storyList *entity.StoryList, userID int64, nowArg time.Time) error {
		require.Equal(t, int64(3), userID)
		require.WithinDuration(t, now, nowArg, time.Minute)
		*storyList = entity.StoryList{
			{ID: 2, UserID: 3, ImageURL: "url-2", ExpiresAt: now.Add(time.Hour)},
			{ID: 1, UserID: 3, ImageURL: "url-1", ExpiresAt: now.Add(time.Hour)},
		}
		return nil
	}

	res, err := u.GetByUserID(context.Background(), dto.GetUserStoriesRequest{UserID: 3})

	require.Nil(t, err)
	require.Len(t, res.Stories, 2)
	require.Equal(t, int64(2), res.Stories[0].ID)
	require.Equal(t, "url-1", res.Stories[1].ImageURL)
}

func TestStoryUsecaseImpl_GetByUserID_Fail_ValidateStruct(t *testing.T) {
	u := &storyusecase.StoryUsecaseImpl{}

	_, err := u.GetByUserID(context.Background(), dto.GetUserStoriesRequest{})

	require.NotNil(t, err)
}

func TestStoryUsecaseImpl_GetByUserID_Fail_Repository(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyRepository.FindActiveByUserIDFunc = func(ctx context.Context, db *gorm.DB, storyList *entity.StoryList, userID int64, now time.Time) error {
		return errDB
	}

	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository: storyRepository,
	}

	_, err := u.GetByUserID(context.Background(), dto.GetUserStoriesRequest{UserID: 3})

	require.NotNil(t, err)
}

func TestStoryUsecaseImpl_GetByUserID_Success_SeenFlag(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyViewRepository := &mock.StoryViewRepositoryMock{}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository:     storyRepository,
		StoryViewRepository: storyViewRepository,
	}

	now := time.Now()
	storyRepository.FindActiveByUserIDFunc = func(ctx context.Context, db *gorm.DB, storyList *entity.StoryList, userID int64, nowArg time.Time) error {
		*storyList = entity.StoryList{
			{ID: 2, UserID: 3, ImageURL: "url-2", ExpiresAt: now.Add(time.Hour)},
			{ID: 1, UserID: 3, ImageURL: "url-1", ExpiresAt: now.Add(time.Hour)},
		}
		return nil
	}
	storyViewRepository.FindSeenStoryIDsByViewerIDFunc = func(ctx context.Context, db *gorm.DB, storyIDs []int64, viewerID int64) ([]int64, error) {
		require.Equal(t, int64(7), viewerID)
		return []int64{1}, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	res, err := u.GetByUserID(ctx, dto.GetUserStoriesRequest{UserID: 3})
	require.Nil(t, err)
	require.Len(t, res.Stories, 2)
	require.False(t, res.Stories[0].Seen)
	require.True(t, res.Stories[1].Seen)
}
