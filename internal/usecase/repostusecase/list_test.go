package repostusecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/repostusecase"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestRepostUsecaseImpl_List_Success_FirstPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}

	u := &repostusecase.RepostUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
		UserRepository:   userRepository,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		require.Equal(t, int64(5), id)
		*user = entity.User{ID: 5, Username: "reposter"}
		return nil
	}
	repostRepository.FindRepostedImagesByUserIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(5), userID)
		require.Equal(t, int64(0), cursorID)
		require.Equal(t, dto.DefaultPageLimit+1, limit)
		*imageList = entity.ImageActivityList{
			{Image: entity.Image{ID: 30, URL: "u30"}, RepostID: 9, RepostedByUserID: 5, ActivityCreatedAt: base, ActivityID: 9},
			{Image: entity.Image{ID: 20, URL: "u20"}, RepostID: 8, RepostedByUserID: 5, ActivityCreatedAt: base.Add(-time.Hour), ActivityID: 8},
		}
		return nil
	}

	res, err := u.List(context.Background(), dto.RepostsRequest{UserID: 5})

	require.Nil(t, err)
	require.Len(t, res.Data, 2)
	require.Empty(t, res.NextCursor)
	require.Equal(t, int64(30), res.Data[0].ID)
	require.NotNil(t, res.Data[0].RepostedBy)
	require.Equal(t, "reposter", res.Data[0].RepostedBy.Username)
}

func TestRepostUsecaseImpl_List_Success_NextPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}

	u := &repostusecase.RepostUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
		UserRepository:   userRepository,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cursor := pagination.Encode(pagination.Cursor{CreatedAt: base, ID: 100})

	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		*user = entity.User{ID: 5, Username: "reposter"}
		return nil
	}
	repostRepository.FindRepostedImagesByUserIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(100), cursorID)
		require.True(t, base.Equal(cursorCreatedAt))
		require.Equal(t, 3, limit)
		*imageList = entity.ImageActivityList{
			{Image: entity.Image{ID: 3}, RepostID: 3, RepostedByUserID: 5, ActivityCreatedAt: base.Add(-time.Hour), ActivityID: 3},
			{Image: entity.Image{ID: 2}, RepostID: 2, RepostedByUserID: 5, ActivityCreatedAt: base.Add(-2 * time.Hour), ActivityID: 2},
			{Image: entity.Image{ID: 1}, RepostID: 1, RepostedByUserID: 5, ActivityCreatedAt: base.Add(-3 * time.Hour), ActivityID: 1},
		}
		return nil
	}

	req := dto.RepostsRequest{UserID: 5, Page: dto.PageRequest{Limit: 2, Cursor: cursor}}
	res, err := u.List(context.Background(), req)

	require.Nil(t, err)
	require.Len(t, res.Data, 2)

	next, ok, err := pagination.Decode(res.NextCursor)
	require.Nil(t, err)
	require.True(t, ok)
	require.Equal(t, int64(2), next.ID)
}

func TestRepostUsecaseImpl_List_Fail_InvalidCursor(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &repostusecase.RepostUsecaseImpl{DB: gormDB}

	req := dto.RepostsRequest{UserID: 5, Page: dto.PageRequest{Cursor: "not-a-valid-cursor"}}
	res, err := u.List(context.Background(), req)

	require.Equal(t, dto.RepostsResponse{}, res)
	require.NotNil(t, err)
}

func TestRepostUsecaseImpl_List_Fail_UserNotFound(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}

	u := &repostusecase.RepostUsecaseImpl{
		DB:             gormDB,
		UserRepository: userRepository,
	}

	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		return assert.AnError
	}

	res, err := u.List(context.Background(), dto.RepostsRequest{UserID: 5})

	require.Equal(t, dto.RepostsResponse{}, res)
	require.ErrorIs(t, err, assert.AnError)
}

func TestRepostUsecaseImpl_List_Fail_Repository(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}

	u := &repostusecase.RepostUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
		UserRepository:   userRepository,
	}

	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		*user = entity.User{ID: 5, Username: "reposter"}
		return nil
	}
	repostRepository.FindRepostedImagesByUserIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		return assert.AnError
	}

	res, err := u.List(context.Background(), dto.RepostsRequest{UserID: 5})

	require.Equal(t, dto.RepostsResponse{}, res)
	require.ErrorIs(t, err, assert.AnError)
}
