package userusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestUserUsecaseImpl_Follow_Success(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}
	followRepository := &mock.FollowRepositoryMock{}
	userProducer := &mock.UserProducerMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:               gormDB,
		UserRepository:   userRepository,
		FollowRepository: followRepository,
		UserProducer:     userProducer,
	}

	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		require.Equal(t, int64(9), id)
		user.ID = id
		return nil
	}

	followRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, follow *entity.Follow) error {
		require.Equal(t, int64(1), follow.FollowerID)
		require.Equal(t, int64(9), follow.FollowingID)
		follow.ID = 77
		return nil
	}

	var sentEvent *dto.UserFollowedEvent
	userProducer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		sentEvent = event
		return nil
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	err := u.Follow(ctx, dto.FollowUserRequest{FollowingID: 9})

	require.Nil(t, err)
	require.NotNil(t, sentEvent)
	require.Equal(t, int64(1), sentEvent.FollowerID)
	require.Equal(t, int64(9), sentEvent.FollowingID)
	require.Equal(t, 1, sentEvent.Count)
}

func TestUserUsecaseImpl_Follow_Success_AlreadyFollowing(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}
	followRepository := &mock.FollowRepositoryMock{}
	// UserProducer is left without funcs on purpose: a duplicate follow must not
	// publish a stats event, so any call would panic and fail the test.
	userProducer := &mock.UserProducerMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:               gormDB,
		UserRepository:   userRepository,
		FollowRepository: followRepository,
		UserProducer:     userProducer,
	}

	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		return nil
	}

	followRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, follow *entity.Follow) error {
		// Mirrors the repository, which wraps the sentinel with its call site.
		return errkit.AddFuncName(repository.ErrAlreadyExists, "userusecase_test.TestUserUsecaseImpl_Follow_Success_AlreadyFollowing")
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	err := u.Follow(ctx, dto.FollowUserRequest{FollowingID: 9})

	require.Nil(t, err)
}

func TestUserUsecaseImpl_Follow_Fail_SelfFollow(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: userRepository,
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 5})

	err := u.Follow(ctx, dto.FollowUserRequest{FollowingID: 5})

	require.NotNil(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestUserUsecaseImpl_Follow_Fail_InvalidFollowingID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &userusecase.UserUsecaseImpl{DB: gormDB}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 5})

	for _, followingID := range []int64{0, -3} {
		err := u.Follow(ctx, dto.FollowUserRequest{FollowingID: followingID})

		require.NotNil(t, err)
		require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
	}
}

func TestUserUsecaseImpl_Follow_Fail_TargetNotFound(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: userRepository,
	}

	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		err := errors.New("user not found")
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusNotFound), "userusecase_test.TestUserUsecaseImpl_Follow_Fail_TargetNotFound")
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	err := u.Follow(ctx, dto.FollowUserRequest{FollowingID: 9})

	require.NotNil(t, err)
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestUserUsecaseImpl_Follow_Fail_Create(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}
	followRepository := &mock.FollowRepositoryMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:               gormDB,
		UserRepository:   userRepository,
		FollowRepository: followRepository,
		UserProducer:     &mock.UserProducerMock{},
	}

	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		return nil
	}

	followRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, follow *entity.Follow) error {
		return assert.AnError
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	err := u.Follow(ctx, dto.FollowUserRequest{FollowingID: 9})

	require.ErrorIs(t, err, assert.AnError)
}

func TestUserUsecaseImpl_Follow_Fail_Send(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}
	followRepository := &mock.FollowRepositoryMock{}
	userProducer := &mock.UserProducerMock{}

	u := &userusecase.UserUsecaseImpl{
		DB:               gormDB,
		UserRepository:   userRepository,
		FollowRepository: followRepository,
		UserProducer:     userProducer,
	}

	userRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		return nil
	}

	followRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, follow *entity.Follow) error {
		return nil
	}

	userProducer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		return assert.AnError
	}

	ctx := ctxuserauth.Set(context.Background(), &dto.UserAuth{ID: 1})

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	err := u.Follow(ctx, dto.FollowUserRequest{FollowingID: 9})

	require.ErrorIs(t, err, assert.AnError)
}
