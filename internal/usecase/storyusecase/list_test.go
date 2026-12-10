package storyusecase_test

import (
	"context"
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

func TestStoryUsecaseImpl_List_Success_GroupedByUser(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyViewRepository := &mock.StoryViewRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}

	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository:     storyRepository,
		StoryViewRepository: storyViewRepository,
		UserRepository:      userRepository,
	}

	now := time.Now()
	storyRepository.FindActiveFeedByFollowerIDFunc = func(ctx context.Context, db *gorm.DB, storyList *entity.StoryList, followerID int64, nowArg time.Time) error {
		require.Equal(t, int64(7), followerID)
		require.WithinDuration(t, now, nowArg, time.Minute)
		*storyList = entity.StoryList{
			{ID: 3, UserID: 2, ImageURL: "url-3", ExpiresAt: now.Add(time.Hour)},
			{ID: 2, UserID: 2, ImageURL: "url-2", ExpiresAt: now.Add(time.Hour)},
			{ID: 1, UserID: 9, ImageURL: "url-1", ExpiresAt: now.Add(time.Hour)},
		}
		return nil
	}
	storyViewRepository.FindSeenStoryIDsByViewerIDFunc = func(ctx context.Context, db *gorm.DB, storyIDs []int64, viewerID int64) ([]int64, error) {
		require.Equal(t, int64(7), viewerID)
		require.ElementsMatch(t, []int64{3, 2, 1}, storyIDs)
		return []int64{3}, nil
	}

	var requestedIDs []int64
	userRepository.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
		requestedIDs = ids
		*userList = entity.UserList{
			{ID: 2, Username: "two"},
			{ID: 9, Username: "nine"},
		}
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})

	res, err := u.List(ctx)

	require.Nil(t, err)
	require.Equal(t, []int64{2, 9}, requestedIDs)
	require.Len(t, res.Groups, 2)

	require.Equal(t, int64(2), res.Groups[0].UserID)
	require.Equal(t, "two", res.Groups[0].Username)
	require.Len(t, res.Groups[0].Stories, 2)
	require.Equal(t, int64(3), res.Groups[0].Stories[0].ID)
	require.Equal(t, int64(2), res.Groups[0].Stories[1].ID)

	require.Equal(t, int64(9), res.Groups[1].UserID)
	require.Equal(t, "nine", res.Groups[1].Username)
	require.Len(t, res.Groups[1].Stories, 1)

	require.True(t, res.Groups[0].Stories[0].Seen)
	require.False(t, res.Groups[0].Stories[1].Seen)
	require.False(t, res.Groups[1].Stories[0].Seen)
}

func TestStoryUsecaseImpl_List_Success_NoStories(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyRepository.FindActiveFeedByFollowerIDFunc = func(ctx context.Context, db *gorm.DB, storyList *entity.StoryList, followerID int64, now time.Time) error {
		return nil
	}

	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository: storyRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})

	res, err := u.List(ctx)

	require.Nil(t, err)
	require.NotNil(t, res.Groups)
	require.Empty(t, res.Groups)
}

func TestStoryUsecaseImpl_List_Fail_Repository(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyRepository.FindActiveFeedByFollowerIDFunc = func(ctx context.Context, db *gorm.DB, storyList *entity.StoryList, followerID int64, now time.Time) error {
		return errDB
	}

	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository: storyRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})

	_, err := u.List(ctx)

	require.NotNil(t, err)
}
