package userusecase_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func TestUserUsecaseImpl_Update_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	UserProducer := &mock.UserProducerMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		Config:         config.NewConfig(),
		UserRepository: UserRepository,
		UserProducer:   UserProducer,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	req := &dto.UpdateUserRequest{
		ID:              1,
		Password:        "password1234",
		CurrentPassword: "current-password",
		Name:            "name1",
	}

	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		pw, err := bcrypt.GenerateFromPassword([]byte("current-password"), bcrypt.DefaultCost)
		require.NoError(t, err)
		entityMoqParam.Password = string(pw)
		return nil
	}

	UserRepository.UpdateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User) error {
		return nil
	}

	UserProducer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		return nil
	}

	// ------------------------------------------------------- //

	res, err := u.Update(context.Background(), *req)

	// ------------------------------------------------------- //

	var expected = dto.UserResponse{Name: "name1"}

	require.Equal(t, expected, res)
	require.Nil(t, err)
}

func TestUserUsecaseImpl_Update_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	UserProducer := &mock.UserProducerMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		Config:         config.NewConfig(),
		UserRepository: UserRepository,
		UserProducer:   UserProducer,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	req := &dto.UpdateUserRequest{
		ID: 0,
	}

	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return nil
	}

	UserRepository.UpdateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User) error {
		return nil
	}

	UserProducer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		return nil
	}

	// ------------------------------------------------------- //

	res, err := u.Update(context.Background(), *req)

	// ------------------------------------------------------- //

	var expected dto.UserResponse

	require.Equal(t, expected, res)
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestUserUsecaseImpl_Update_Fail_FindByID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	UserProducer := &mock.UserProducerMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		Config:         config.NewConfig(),
		UserRepository: UserRepository,
		UserProducer:   UserProducer,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	req := &dto.UpdateUserRequest{
		ID: 1,
	}

	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return assert.AnError
	}

	UserRepository.UpdateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User) error {
		return nil
	}

	UserProducer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		return nil
	}

	// ------------------------------------------------------- //

	res, err := u.Update(context.Background(), *req)

	// ------------------------------------------------------- //

	var expected dto.UserResponse

	require.Equal(t, expected, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestUserUsecaseImpl_Update_Fail_Update(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	UserProducer := &mock.UserProducerMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		Config:         config.NewConfig(),
		UserRepository: UserRepository,
		UserProducer:   UserProducer,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	req := &dto.UpdateUserRequest{
		ID: 1,
	}

	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return nil
	}

	UserRepository.UpdateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User) error {
		return assert.AnError
	}

	UserProducer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		return nil
	}

	// ------------------------------------------------------- //

	res, err := u.Update(context.Background(), *req)

	// ------------------------------------------------------- //

	var expected dto.UserResponse

	require.Equal(t, expected, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestUserUsecaseImpl_Update_BumpsTokenVersionOnPasswordChange(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	currentHash, err := bcrypt.GenerateFromPassword([]byte("current-password"), bcrypt.DefaultCost)
	require.NoError(t, err)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.Password = string(currentHash)
		user.TokenVersion = 7
		return nil
	}

	var saved entity.User
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		saved = *user
		return nil
	}

	_, err = u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, Password: "brand-new-password", CurrentPassword: "current-password"})
	require.NoError(t, err)
	assert.Equal(t, int64(8), saved.TokenVersion)
}

func TestUserUsecaseImpl_Update_Fail_MissingCurrentPassword(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.TokenVersion = 7
		return nil
	}

	updateCalled := false
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		updateCalled = true
		return nil
	}

	_, err := u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, Password: "brand-new-password"})
	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
	assert.False(t, updateCalled, "a rejected password change must not touch the row")
}

func TestUserUsecaseImpl_Update_Fail_WrongCurrentPassword(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	currentHash, err := bcrypt.GenerateFromPassword([]byte("current-password"), bcrypt.DefaultCost)
	require.NoError(t, err)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.Password = string(currentHash)
		user.TokenVersion = 7
		return nil
	}

	updateCalled := false
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		updateCalled = true
		return nil
	}

	_, err = u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, Password: "brand-new-password", CurrentPassword: "not-the-current-password"})
	require.Error(t, err)
	assert.Equal(t, http.StatusUnauthorized, errkit.GetHTTPError(err).HTTPCode)
	assert.False(t, updateCalled, "a rejected password change must not touch the row")
}

func TestUserUsecaseImpl_Update_SetsAvatarURL(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.Name = "name1"
		return nil
	}

	var saved entity.User
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		saved = *user
		return nil
	}

	avatar := "https://cdn.example/avatar.png"
	res, err := u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, AvatarURL: &avatar})

	require.NoError(t, err)
	assert.Equal(t, avatar, saved.AvatarURL)
	assert.Equal(t, avatar, res.AvatarURL)
	assert.Equal(t, "name1", saved.Name)
}

func TestUserUsecaseImpl_Update_ClearsAvatarURLWithEmptyString(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.AvatarURL = "https://cdn.example/old.png"
		return nil
	}

	var saved entity.User
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		saved = *user
		return nil
	}

	empty := ""
	res, err := u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, AvatarURL: &empty})

	require.NoError(t, err)
	assert.Empty(t, saved.AvatarURL)
	assert.Empty(t, res.AvatarURL)
}

func TestUserUsecaseImpl_Update_OmittedAvatarURLIsUnchanged(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.AvatarURL = "https://cdn.example/keep.png"
		return nil
	}

	var saved entity.User
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		saved = *user
		return nil
	}

	_, err := u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, Name: "new name"})

	require.NoError(t, err)
	assert.Equal(t, "https://cdn.example/keep.png", saved.AvatarURL)
	assert.Equal(t, "new name", saved.Name)
}

func TestUserUsecaseImpl_Update_Fail_InvalidAvatarURL(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		return nil
	}

	updateCalled := false
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		updateCalled = true
		return nil
	}

	avatar := "javascript:alert(1)"
	_, err := u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, AvatarURL: &avatar})

	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
	assert.False(t, updateCalled, "an invalid avatar URL must not touch the row")
}

func TestUserUsecaseImpl_Update_SetsBio(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		return nil
	}

	var saved entity.User
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		saved = *user
		return nil
	}

	bio := "building things on the internet"
	res, err := u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, Bio: &bio})

	require.NoError(t, err)
	assert.Equal(t, bio, saved.Bio)
	assert.Equal(t, bio, res.Bio)
}

func TestUserUsecaseImpl_Update_ClearsBioWithEmptyString(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.Bio = "old bio"
		return nil
	}

	var saved entity.User
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		saved = *user
		return nil
	}

	empty := ""
	res, err := u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, Bio: &empty})

	require.NoError(t, err)
	assert.Empty(t, saved.Bio)
	assert.Empty(t, res.Bio)
}

func TestUserUsecaseImpl_Update_OmittedBioIsUnchanged(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.Bio = "keep this bio"
		return nil
	}

	var saved entity.User
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		saved = *user
		return nil
	}

	_, err := u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, Name: "new name"})

	require.NoError(t, err)
	assert.Equal(t, "keep this bio", saved.Bio)
}

func TestUserUsecaseImpl_Update_Fail_BioTooLong(t *testing.T) {
	u, repo := newUpdateUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		return nil
	}

	updateCalled := false
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		updateCalled = true
		return nil
	}

	bio := strings.Repeat("a", 151)
	_, err := u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, Bio: &bio})

	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
	assert.False(t, updateCalled, "an over-long bio must not touch the row")
}
