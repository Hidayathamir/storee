package imageusecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/imageusecase"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestImageUsecaseImpl_GetUserImages_Success_FirstPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	repostRepository.FindImagesByUserIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(5), userID)
		require.Equal(t, int64(0), cursorID)
		require.Equal(t, dto.DefaultPageLimit+1, limit)
		*imageList = entity.ImageActivityList{
			{Image: entity.Image{ID: 30, UserID: 5, URL: "u30"}, ActivityCreatedAt: base.Add(2 * time.Hour), ActivityID: 30},
			{Image: entity.Image{ID: 20, UserID: 5, URL: "u20"}, ActivityCreatedAt: base.Add(1 * time.Hour), ActivityID: 20},
		}
		return nil
	}

	res, err := u.GetUserImages(context.Background(), dto.UserImagesRequest{UserID: 5})

	require.Nil(t, err)
	require.Len(t, res.Data, 2)
	require.Empty(t, res.NextCursor)
	require.Equal(t, int64(30), res.Data[0].ID)
	require.Nil(t, res.Data[0].RepostedBy)
}

func TestImageUsecaseImpl_GetUserImages_Success_NextPage(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cursor := pagination.Encode(pagination.Cursor{CreatedAt: base, ID: 100})

	repostRepository.FindImagesByUserIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(100), cursorID)
		require.True(t, base.Equal(cursorCreatedAt))
		require.Equal(t, 3, limit)
		*imageList = entity.ImageActivityList{
			{Image: entity.Image{ID: 3, UserID: 5}, ActivityCreatedAt: base.Add(-time.Hour), ActivityID: 3},
			{Image: entity.Image{ID: 2, UserID: 5}, ActivityCreatedAt: base.Add(-2 * time.Hour), ActivityID: 2},
			{Image: entity.Image{ID: 1, UserID: 5}, ActivityCreatedAt: base.Add(-3 * time.Hour), ActivityID: 1},
		}
		return nil
	}

	req := dto.UserImagesRequest{UserID: 5, Page: dto.PageRequest{Limit: 2, Cursor: cursor}}
	res, err := u.GetUserImages(context.Background(), req)

	require.Nil(t, err)
	require.Len(t, res.Data, 2)

	next, ok, err := pagination.Decode(res.NextCursor)
	require.Nil(t, err)
	require.True(t, ok)
	require.Equal(t, int64(2), next.ID)
}

func TestImageUsecaseImpl_GetUserImages_Success_IncludesRepostedBy(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}
	userRepository := &mock.UserRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
		UserRepository:   userRepository,
	}

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	repostRepository.FindImagesByUserIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		*imageList = entity.ImageActivityList{
			{Image: entity.Image{ID: 30, UserID: 5}, ActivityCreatedAt: base, ActivityID: -9, RepostID: 9, RepostedByUserID: 5},
		}
		return nil
	}
	userRepository.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
		require.Equal(t, []int64{5}, ids)
		*userList = entity.UserList{{ID: 5, Username: "reposter"}}
		return nil
	}

	res, err := u.GetUserImages(context.Background(), dto.UserImagesRequest{UserID: 5})

	require.Nil(t, err)
	require.Len(t, res.Data, 1)
	require.NotNil(t, res.Data[0].RepostedBy)
	require.Equal(t, "reposter", res.Data[0].RepostedBy.Username)
}

func TestImageUsecaseImpl_GetUserImages_Fail_InvalidCursor(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &imageusecase.ImageUsecaseImpl{DB: gormDB}

	req := dto.UserImagesRequest{UserID: 5, Page: dto.PageRequest{Cursor: "not-a-valid-cursor"}}
	res, err := u.GetUserImages(context.Background(), req)

	require.Equal(t, dto.UserImagesResponse{}, res)
	require.NotNil(t, err)
}

func TestImageUsecaseImpl_GetUserImages_Fail_Repository(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repostRepository := &mock.RepostRepositoryMock{}

	u := &imageusecase.ImageUsecaseImpl{
		DB:               gormDB,
		RepostRepository: repostRepository,
	}

	repostRepository.FindImagesByUserIDFunc = func(ctx context.Context, db *gorm.DB, imageList *entity.ImageActivityList, userID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		return assert.AnError
	}

	res, err := u.GetUserImages(context.Background(), dto.UserImagesRequest{UserID: 5})

	require.Equal(t, dto.UserImagesResponse{}, res)
	require.ErrorIs(t, err, assert.AnError)
}
