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
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestStoryUsecaseImpl_MarkSeen_Success(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyViewRepository := &mock.StoryViewRepositoryMock{}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository:     storyRepository,
		StoryViewRepository: storyViewRepository,
	}

	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		require.Equal(t, int64(5), id)
		*story = entity.Story{ID: 5, UserID: 3, ExpiresAt: time.Now().Add(time.Hour)}
		return nil
	}
	var created entity.StoryView
	storyViewRepository.CreateIfAbsentFunc = func(ctx context.Context, db *gorm.DB, storyView *entity.StoryView) (bool, error) {
		created = *storyView
		return true, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	err := u.MarkSeen(ctx, dto.MarkStorySeenRequest{ID: 5})
	require.Nil(t, err)
	require.Equal(t, int64(5), created.StoryID)
	require.Equal(t, int64(7), created.ViewerUserID)
}

func TestStoryUsecaseImpl_MarkSeen_Success_Idempotent(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyViewRepository := &mock.StoryViewRepositoryMock{}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository:     storyRepository,
		StoryViewRepository: storyViewRepository,
	}

	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		*story = entity.Story{ID: 5, UserID: 3, ExpiresAt: time.Now().Add(time.Hour)}
		return nil
	}
	// A duplicate view inserts nothing but is not an error.
	storyViewRepository.CreateIfAbsentFunc = func(ctx context.Context, db *gorm.DB, storyView *entity.StoryView) (bool, error) {
		return false, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	require.Nil(t, u.MarkSeen(ctx, dto.MarkStorySeenRequest{ID: 5}))
}

func TestStoryUsecaseImpl_MarkSeen_Success_AuthorNoOp(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyViewRepository := &mock.StoryViewRepositoryMock{}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository:     storyRepository,
		StoryViewRepository: storyViewRepository,
	}

	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		*story = entity.Story{ID: 5, UserID: 7, ExpiresAt: time.Now().Add(time.Hour)}
		return nil
	}
	storyViewRepository.CreateIfAbsentFunc = func(ctx context.Context, db *gorm.DB, storyView *entity.StoryView) (bool, error) {
		t.Fatal("the author must not be recorded as a viewer")
		return false, nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	require.Nil(t, u.MarkSeen(ctx, dto.MarkStorySeenRequest{ID: 5}))
}

func TestStoryUsecaseImpl_MarkSeen_Fail_ValidateStruct(t *testing.T) {
	u := &storyusecase.StoryUsecaseImpl{}
	err := u.MarkSeen(context.Background(), dto.MarkStorySeenRequest{})
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestStoryUsecaseImpl_MarkSeen_Fail_Unauthenticated(t *testing.T) {
	u := &storyusecase.StoryUsecaseImpl{}
	err := u.MarkSeen(context.Background(), dto.MarkStorySeenRequest{ID: 5})
	require.NotNil(t, err)
	require.Equal(t, http.StatusUnauthorized, errkit.GetHTTPError(err).HTTPCode)
}

func TestStoryUsecaseImpl_MarkSeen_Fail_StoryNotFound(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		return errkit.SetCode(errors.New("not found"), http.StatusNotFound)
	}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository: storyRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	err := u.MarkSeen(ctx, dto.MarkStorySeenRequest{ID: 5})
	require.NotNil(t, err)
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestStoryUsecaseImpl_MarkSeen_Fail_ExpiredStory(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		*story = entity.Story{ID: 5, UserID: 3, ExpiresAt: time.Now().Add(-time.Minute)}
		return nil
	}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository: storyRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	err := u.MarkSeen(ctx, dto.MarkStorySeenRequest{ID: 5})
	require.NotNil(t, err)
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestStoryUsecaseImpl_MarkSeen_Fail_Repository(t *testing.T) {
	storyRepository := &mock.StoryRepositoryMock{}
	storyViewRepository := &mock.StoryViewRepositoryMock{}
	u := &storyusecase.StoryUsecaseImpl{
		StoryRepository:     storyRepository,
		StoryViewRepository: storyViewRepository,
	}

	storyRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, story *entity.Story, id int64) error {
		*story = entity.Story{ID: 5, UserID: 3, ExpiresAt: time.Now().Add(time.Hour)}
		return nil
	}
	storyViewRepository.CreateIfAbsentFunc = func(ctx context.Context, db *gorm.DB, storyView *entity.StoryView) (bool, error) {
		return false, errDB
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 7, Username: "user7"})
	require.NotNil(t, u.MarkSeen(ctx, dto.MarkStorySeenRequest{ID: 5}))
}
