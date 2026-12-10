package userusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestUserUsecaseImpl_Current_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: UserRepository,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	req := &dto.GetUserRequest{
		ID: 1,
	}

	u.UserCache = &mock.UserCacheMock{
		GetFunc: func(ctx context.Context, id int64) (*dto.UserAuth, error) {
			return nil, nil
		},
		SetFunc: func(ctx context.Context, userAuth *dto.UserAuth) error {
			return nil
		},
	}

	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return nil
	}

	// ------------------------------------------------------- //

	res, err := u.Current(context.Background(), *req)

	// ------------------------------------------------------- //

	var expected = dto.UserResponse{}

	require.Equal(t, expected, res)
	require.Nil(t, err)
}

func TestUserUsecaseImpl_Current_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: UserRepository,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	req := &dto.GetUserRequest{
		ID: 0,
	}

	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return nil
	}

	// ------------------------------------------------------- //

	res, err := u.Current(context.Background(), *req)

	// ------------------------------------------------------- //

	var expected dto.UserResponse

	require.Equal(t, expected, res)
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestUserUsecaseImpl_Current_Fail_FindByID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: UserRepository,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	req := &dto.GetUserRequest{
		ID: 1,
	}

	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return assert.AnError
	}

	// ------------------------------------------------------- //

	res, err := u.Current(context.Background(), *req)

	// ------------------------------------------------------- //

	var expected dto.UserResponse

	require.Equal(t, expected, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestUserUsecaseImpl_Current_Success_BioFromCache(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: UserRepository,
		UserCache: &mock.UserCacheMock{
			GetFunc: func(ctx context.Context, id int64) (*dto.UserAuth, error) {
				return &dto.UserAuth{ID: id, Username: "user1", Bio: "cached bio"}, nil
			},
		},
	}

	req := &dto.GetUserRequest{ID: 1}

	findCalled := false
	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		findCalled = true
		return nil
	}

	res, err := u.Current(context.Background(), *req)

	require.NoError(t, err)
	require.Equal(t, "cached bio", res.Bio)
	require.False(t, findCalled, "a cache hit must not hit the database")
}

func TestUserUsecaseImpl_Current_Success_AvatarFromCache(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: UserRepository,
		UserCache: &mock.UserCacheMock{
			GetFunc: func(ctx context.Context, id int64) (*dto.UserAuth, error) {
				return &dto.UserAuth{ID: id, Username: "user1", AvatarURL: "https://cdn.example/avatar.png"}, nil
			},
		},
	}

	// ------------------------------------------------------- //

	req := &dto.GetUserRequest{
		ID: 1,
	}

	findCalled := false
	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		findCalled = true
		return nil
	}

	// ------------------------------------------------------- //

	res, err := u.Current(context.Background(), *req)

	// ------------------------------------------------------- //

	require.NoError(t, err)
	require.Equal(t, "https://cdn.example/avatar.png", res.AvatarURL)
	require.False(t, findCalled, "a cache hit must not hit the database")
}
