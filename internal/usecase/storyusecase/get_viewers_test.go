package storyusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/storyusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestStoryUsecaseImpl_GetViewers_Success(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyViewRepository := &mock.StoryViewRepositoryMock{}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository:     storyRepository,
		StoryViewRepository: storyViewRepository,
	}

	now := time.Now()
	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		require.Equal(t, int64(5), id)
		*story = entity.Story{ID: 5, UserID: 7}
		return nil
	}
	storyViewRepository.FindViewersByStoryIDFunc = func(ctx context.Context, db *gorm.DB, storyViewerList *entity.StoryViewerList, storyID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		require.Equal(t, int64(5), storyID)
		require.Equal(t, 3, limit)
		require.Zero(t, cursorID)
		*storyViewerList = entity.StoryViewerList{
			{UserID: 2, Username: "two", Name: "Two", AvatarURL: "a-2", StoryViewID: 102, SeenAt: now},
			{UserID: 3, Username: "three", Name: "Three", AvatarURL: "a-3", StoryViewID: 101, SeenAt: now.Add(-time.Minute)},
			{UserID: 4, Username: "four", Name: "Four", AvatarURL: "a-4", StoryViewID: 100, SeenAt: now.Add(-2 * time.Minute)},
		}
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	res, err := u.GetViewers(ctx, dto.StoryViewersRequest{
		StoryID: 5,
		Page:    dto.PageRequest{Limit: 2},
	})
	require.Nil(t, err)
	require.Len(t, res.Data, 2)
	require.Equal(t, int64(2), res.Data[0].UserID)
	require.Equal(t, "two", res.Data[0].Username)
	require.Equal(t, "Two", res.Data[0].Name)
	require.Equal(t, "a-2", res.Data[0].AvatarURL)
	require.Equal(t, now, res.Data[0].SeenAt)
	require.NotEmpty(t, res.NextCursor)
	require.Equal(t, int64(101), decodeCursorID(t, res.NextCursor))
}

func TestStoryUsecaseImpl_GetViewers_Success_LastPage(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyViewRepository := &mock.StoryViewRepositoryMock{}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository:     storyRepository,
		StoryViewRepository: storyViewRepository,
	}

	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		*story = entity.Story{ID: 5, UserID: 7}
		return nil
	}
	storyViewRepository.FindViewersByStoryIDFunc = func(ctx context.Context, db *gorm.DB, storyViewerList *entity.StoryViewerList, storyID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		*storyViewerList = entity.StoryViewerList{
			{UserID: 2, Username: "two", StoryViewID: 100, SeenAt: time.Now()},
		}
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	res, err := u.GetViewers(ctx, dto.StoryViewersRequest{StoryID: 5})
	require.Nil(t, err)
	require.Len(t, res.Data, 1)
	require.Empty(t, res.NextCursor)
}

func TestStoryUsecaseImpl_GetViewers_Success_PassesCursor(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyViewRepository := &mock.StoryViewRepositoryMock{}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository:     storyRepository,
		StoryViewRepository: storyViewRepository,
	}

	cursorCreatedAt := time.Now().Add(-time.Hour).UTC().Truncate(time.Microsecond)
	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		*story = entity.Story{ID: 5, UserID: 7}
		return nil
	}
	storyViewRepository.FindViewersByStoryIDFunc = func(ctx context.Context, db *gorm.DB, storyViewerList *entity.StoryViewerList, storyID int64, gotCreatedAt time.Time, gotID int64, limit int) error {
		require.True(t, cursorCreatedAt.Equal(gotCreatedAt))
		require.Equal(t, int64(9), gotID)
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	cursor := pagination.Encode(pagination.Cursor{CreatedAt: cursorCreatedAt, ID: 9})
	_, err := u.GetViewers(ctx, dto.StoryViewersRequest{
		StoryID: 5,
		Page:    dto.PageRequest{Cursor: cursor},
	})
	require.Nil(t, err)
}

func TestStoryUsecaseImpl_GetViewers_Fail_ForbiddenNotAuthor(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		*story = entity.Story{ID: 5, UserID: 3}
		return nil
	}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository: storyRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	_, err := u.GetViewers(ctx, dto.StoryViewersRequest{StoryID: 5})
	require.NotNil(t, err)
	require.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
}

func TestStoryUsecaseImpl_GetViewers_Fail_ValidateStruct(t *testing.T) {
	u := &storyusecase.StoryUsecaseImpl{}
	_, err := u.GetViewers(context.Background(), dto.StoryViewersRequest{})
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestStoryUsecaseImpl_GetViewers_Fail_Unauthenticated(t *testing.T) {
	u := &storyusecase.StoryUsecaseImpl{}
	_, err := u.GetViewers(context.Background(), dto.StoryViewersRequest{StoryID: 5})
	require.NotNil(t, err)
	require.Equal(t, http.StatusUnauthorized, errkit.GetHTTPError(err).HTTPCode)
}

func TestStoryUsecaseImpl_GetViewers_Fail_InvalidCursor(t *testing.T) {
	u := &storyusecase.StoryUsecaseImpl{}
	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	_, err := u.GetViewers(ctx, dto.StoryViewersRequest{
		StoryID: 5,
		Page:    dto.PageRequest{Cursor: "not-a-cursor"},
	})
	require.NotNil(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestStoryUsecaseImpl_GetViewers_Fail_StoryNotFound(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		return errkit.SetCode(errors.New("not found"), http.StatusNotFound)
	}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository: storyRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	_, err := u.GetViewers(ctx, dto.StoryViewersRequest{StoryID: 5})
	require.NotNil(t, err)
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestStoryUsecaseImpl_GetViewers_Fail_Repository(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyViewRepository := &mock.StoryViewRepositoryMock{}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository:     storyRepository,
		StoryViewRepository: storyViewRepository,
	}

	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		*story = entity.Story{ID: 5, UserID: 7}
		return nil
	}
	storyViewRepository.FindViewersByStoryIDFunc = func(ctx context.Context, db *gorm.DB, storyViewerList *entity.StoryViewerList, storyID int64, cursorCreatedAt time.Time, cursorID int64, limit int) error {
		return errDB
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	_, err := u.GetViewers(ctx, dto.StoryViewersRequest{StoryID: 5})
	require.NotNil(t, err)
}

func decodeCursorID(t *testing.T, cursor string) int64 {
	t.Helper()

	decoded, ok, err := pagination.Decode(cursor)
	require.Nil(t, err)
	require.True(t, ok)
	return decoded.ID
}
