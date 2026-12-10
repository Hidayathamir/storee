package imageusecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/imageusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestImageUsecaseImpl_GetFeed_Success_FirstPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	repostRepository.FindImagesByFollowerIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, followerID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(7), followerID)
		require.Equal(t, int64(0), cursorID)
		require.Equal(t, dto.DefaultPageLimit+1, limit)
		*imageList = entity.ImageActivityList{
			{Image: entity.Image{ID: 30, UserID: 1, URL: "u30"}, ActivityCreatedAt: base.Add(2 * time.Hour), ActivityID: 30},
			{Image: entity.Image{ID: 20, UserID: 2, URL: "u20"}, ActivityCreatedAt: base.Add(1 * time.Hour), ActivityID: 20},
		}
		return nil
	}

	res, err := u.GetFeed(ctx, dto.FeedRequest{})

	require.Nil(t, err)
	require.Len(t, res.Data, 2)
	require.Empty(t, res.NextCursor)
	require.Equal(t, int64(30), res.Data[0].ID)
}

func TestImageUsecaseImpl_GetFeed_Success_NextPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cursor := pagination.Encode(pagination.Cursor{CreatedAt: base, ID: 100})

	repostRepository.FindImagesByFollowerIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, followerID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(100), cursorID)
		require.True(t, base.Equal(cursorCreatedAt))
		require.Equal(t, 3, limit)
		*imageList = entity.ImageActivityList{
			{Image: entity.Image{ID: 3, UserID: 1}, ActivityCreatedAt: base.Add(-time.Hour), ActivityID: 3},
			{Image: entity.Image{ID: 2, UserID: 1}, ActivityCreatedAt: base.Add(-2 * time.Hour), ActivityID: 2},
			{Image: entity.Image{ID: 1, UserID: 1}, ActivityCreatedAt: base.Add(-3 * time.Hour), ActivityID: 1},
		}
		return nil
	}

	req := dto.FeedRequest{Page: dto.PageRequest{Limit: 2, Cursor: cursor}}
	res, err := u.GetFeed(ctx, req)

	require.Nil(t, err)
	require.Len(t, res.Data, 2)

	next, ok, err := pagination.Decode(res.NextCursor)
	require.Nil(t, err)
	require.True(t, ok)
	require.Equal(t, int64(2), next.ID)
}

func TestImageUsecaseImpl_GetFeed_Success_IncludesRepostedBy(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
		UserRepository:   userRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	repostRepository.FindImagesByFollowerIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, followerID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		*imageList = entity.ImageActivityList{
			{Image: entity.Image{ID: 30, UserID: 1}, ActivityCreatedAt: base, ActivityID: -4, RepostID: 4, RepostedByUserID: 2},
			{Image: entity.Image{ID: 20, UserID: 1}, ActivityCreatedAt: base.Add(-time.Hour), ActivityID: 20},
		}
		return nil
	}
	userRepository.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
		require.Equal(t, []int64{2}, ids)
		*userList = entity.UserList{{ID: 2, Username: "reposter"}}
		return nil
	}

	res, err := u.GetFeed(ctx, dto.FeedRequest{})

	require.Nil(t, err)
	require.Len(t, res.Data, 2)
	require.NotNil(t, res.Data[0].RepostedBy)
	require.Equal(t, "reposter", res.Data[0].RepostedBy.Username)
	require.Nil(t, res.Data[1].RepostedBy)
}

func TestImageUsecaseImpl_GetFeed_Fail_InvalidCursor(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{DB: gormDB}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	req := dto.FeedRequest{Page: dto.PageRequest{Cursor: "not-a-valid-cursor"}}
	res, err := u.GetFeed(ctx, req)

	require.Equal(t, dto.FeedResponse{}, res)
	require.NotNil(t, err)
}

func TestImageUsecaseImpl_GetFeed_Fail_Repository(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7})

	repostRepository.FindImagesByFollowerIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, followerID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		return assert.AnError
	}

	res, err := u.GetFeed(ctx, dto.FeedRequest{})

	require.Equal(t, dto.FeedResponse{}, res)
	require.ErrorIs(t, err, assert.AnError)
}
