package userusecase_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestUserUsecaseImpl_VerifyEmail_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: userRepository,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	var updated *entity.User
	userRepository.FindByVerificationTokenFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, token string) error {
		require.Equal(t, "token-123", token)
		user.ID = 7
		user.VerificationToken = "token-123"
		future := time.Now().Add(time.Hour)
		user.VerificationTokenExpiresAt = &future
		return nil
	}
	userRepository.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		updated = user
		return nil
	}

	// ------------------------------------------------------- //

	err := u.VerifyEmail(context.Background(), dto.VerifyEmailRequest{Token: "token-123"})

	// ------------------------------------------------------- //

	require.Nil(t, err)
	require.NotNil(t, updated)
	require.NotNil(t, updated.EmailVerifiedAt)
}

func TestUserUsecaseImpl_VerifyEmail_Success_AlreadyVerified(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: userRepository,
		UserCache:      newUserCacheMock(t),
	}

	// ------------------------------------------------------- //

	now := time.Now()
	updateCalled := false
	userRepository.FindByVerificationTokenFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, token string) error {
		user.ID = 7
		user.EmailVerifiedAt = &now
		future := now.Add(time.Hour)
		user.VerificationTokenExpiresAt = &future
		return nil
	}
	userRepository.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		updateCalled = true
		return nil
	}

	// ------------------------------------------------------- //

	err := u.VerifyEmail(context.Background(), dto.VerifyEmailRequest{Token: "token-123"})

	// ------------------------------------------------------- //

	require.Nil(t, err)
	require.False(t, updateCalled)
}

func TestUserUsecaseImpl_VerifyEmail_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: &mock.UserRepositoryMock{},
		UserCache:      newUserCacheMock(t),
	}

	err := u.VerifyEmail(context.Background(), dto.VerifyEmailRequest{Token: ""})

	require.NotNil(t, err)
}

func TestUserUsecaseImpl_VerifyEmail_Fail_NotFound(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: userRepository,
		UserCache:      newUserCacheMock(t),
	}

	userRepository.FindByVerificationTokenFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, token string) error {
		return gorm.ErrRecordNotFound
	}

	err := u.VerifyEmail(context.Background(), dto.VerifyEmailRequest{Token: "missing"})

	require.NotNil(t, err)
}

func TestUserUsecaseImpl_VerifyEmail_RejectsExpiredToken(t *testing.T) {
	u, repo := newVerifyEmailUsecase(t)

	repo.FindByVerificationTokenFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, token string) error {
		user.ID = 1
		user.VerificationToken = token
		past := time.Now().Add(-time.Minute)
		user.VerificationTokenExpiresAt = &past
		return nil
	}

	err := u.VerifyEmail(context.Background(), dto.VerifyEmailRequest{Token: "abc"})
	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestUserUsecaseImpl_VerifyEmail_KeepsTokenOnSuccess(t *testing.T) {
	u, repo := newVerifyEmailUsecase(t)

	future := time.Now().Add(time.Hour)
	repo.FindByVerificationTokenFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, token string) error {
		user.ID = 1
		user.VerificationToken = token
		user.VerificationTokenExpiresAt = &future
		return nil
	}

	var saved entity.User
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		saved = *user
		return nil
	}

	err := u.VerifyEmail(context.Background(), dto.VerifyEmailRequest{Token: "abc"})
	require.NoError(t, err)
	assert.Equal(t, "abc", saved.VerificationToken)
	assert.Equal(t, &future, saved.VerificationTokenExpiresAt)
	assert.NotNil(t, saved.EmailVerifiedAt)
}

func TestUserUsecaseImpl_VerifyEmail_AlreadyVerifiedWithExpiredTokenSucceeds(t *testing.T) {
	u, repo := newVerifyEmailUsecase(t)

	now := time.Now()
	updateCalled := false
	repo.FindByVerificationTokenFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, token string) error {
		user.ID = 1
		user.VerificationToken = token
		past := now.Add(-time.Hour)
		user.VerificationTokenExpiresAt = &past
		user.EmailVerifiedAt = &now
		return nil
	}
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, user *entity.User) error {
		updateCalled = true
		return nil
	}

	err := u.VerifyEmail(context.Background(), dto.VerifyEmailRequest{Token: "abc"})
	require.NoError(t, err)
	assert.False(t, updateCalled)
}
