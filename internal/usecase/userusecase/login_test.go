package userusecase_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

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

func newLoginUsecase(t *testing.T) (*userusecase.UserUsecaseImpl, *mock.UserRepositoryMock, *mock.UserProducerMock) {
	t.Helper()

	gormDB, _ := newFakeDB(t)
	repo := &mock.UserRepositoryMock{}
	producer := &mock.UserProducerMock{}

	cfg := config.NewConfig()
	cfg.SetAuthJWTSecret("test-secret")
	cfg.SetAuthJWTIssuer("test-issuer")
	cfg.SetAuthJWTExpireSeconds(60)

	u := &userusecase.UserUsecaseImpl{
		Config:         cfg,
		DB:             gormDB,
		UserRepository: repo,
		UserProducer:   producer,
		UserCache:      newUserCacheMock(t),
	}

	return u, repo, producer
}

func TestUserUsecaseImpl_Login_Success(t *testing.T) {
	u, repo, producer := newLoginUsecase(t)

	req := &dto.LoginUserRequest{
		Username: "user1",
		Password: "password1",
	}

	repo.FindByUsernameFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, username string) error {
		pw, err := bcrypt.GenerateFromPassword([]byte("password1"), bcrypt.DefaultCost)
		require.NoError(t, err)
		entityMoqParam.Password = string(pw)
		entityMoqParam.ID = 123
		entityMoqParam.Username = username
		entityMoqParam.AvatarURL = "https://cdn.example/avatar.png"
		return nil
	}

	producer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		return nil
	}

	res, err := u.Login(context.Background(), *req)
	require.NoError(t, err)
	require.NotNil(t, res)
	require.NotEmpty(t, res.Token)
	require.Equal(t, "https://cdn.example/avatar.png", res.AvatarURL)

	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(res.Token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(u.Config.GetAuthJWTSecret()), nil
	})
	require.NoError(t, err)
	require.True(t, token.Valid)
	require.Equal(t, "123", claims.Subject)
	require.Equal(t, u.Config.GetAuthJWTIssuer(), claims.Issuer)
	require.NotNil(t, claims.ExpiresAt)
	assert.WithinDuration(t, time.Now().Add(time.Minute), claims.ExpiresAt.Time, time.Minute)
}

func TestUserUsecaseImpl_Login_Fail_ValidateStruct(t *testing.T) {
	u, repo, producer := newLoginUsecase(t)

	req := &dto.LoginUserRequest{
		Username: "",
		Password: "password1",
	}

	repo.FindByUsernameFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, username string) error {
		pw, err := bcrypt.GenerateFromPassword([]byte("password1"), bcrypt.DefaultCost)
		require.NoError(t, err)
		entityMoqParam.Password = string(pw)
		entityMoqParam.ID = 123
		entityMoqParam.Username = username
		return nil
	}

	producer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		return nil
	}

	res, err := u.Login(context.Background(), *req)

	require.Equal(t, dto.UserLoginResponse{}, res)
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestUserUsecaseImpl_Login_Fail_FindByUsername(t *testing.T) {
	u, repo, producer := newLoginUsecase(t)

	req := &dto.LoginUserRequest{
		Username: "user1",
		Password: "password1",
	}

	repo.FindByUsernameFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, username string) error {
		return assert.AnError
	}

	producer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		return nil
	}

	res, err := u.Login(context.Background(), *req)

	require.Equal(t, dto.UserLoginResponse{}, res)
	require.NotNil(t, err)
	assert.Equal(t, http.StatusUnauthorized, errkit.GetHTTPError(err).HTTPCode)
}

func TestUserUsecaseImpl_Login_Fail_CompareHashAndPassword(t *testing.T) {
	u, repo, producer := newLoginUsecase(t)

	req := &dto.LoginUserRequest{
		Username: "user1",
		Password: "password1",
	}

	repo.FindByUsernameFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, username string) error {
		pw, err := bcrypt.GenerateFromPassword([]byte("password2"), bcrypt.DefaultCost)
		require.NoError(t, err)
		entityMoqParam.Password = string(pw)
		entityMoqParam.ID = 123
		entityMoqParam.Username = username
		return nil
	}

	producer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		return nil
	}

	res, err := u.Login(context.Background(), *req)

	require.Equal(t, dto.UserLoginResponse{}, res)
	require.NotNil(t, err)
}

func TestUserUsecaseImpl_Login_Fail_SignAccessToken(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repo := &mock.UserRepositoryMock{}
	producer := &mock.UserProducerMock{}

	cfg := config.NewConfig()
	cfg.SetAuthJWTSecret("")
	cfg.SetAuthJWTIssuer("test-issuer")
	cfg.SetAuthJWTExpireSeconds(60)

	u := &userusecase.UserUsecaseImpl{
		Config:         cfg,
		DB:             gormDB,
		UserRepository: repo,
		UserProducer:   producer,
		UserCache:      newUserCacheMock(t),
	}

	req := &dto.LoginUserRequest{
		Username: "user1",
		Password: "password1",
	}

	repo.FindByUsernameFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, username string) error {
		pw, err := bcrypt.GenerateFromPassword([]byte("password1"), bcrypt.DefaultCost)
		require.NoError(t, err)
		entityMoqParam.Password = string(pw)
		entityMoqParam.ID = 123
		entityMoqParam.Username = username
		return nil
	}

	producer.SendUserFollowedFunc = func(ctx context.Context, db *gorm.DB, event *dto.UserFollowedEvent) error {
		return nil
	}

	res, err := u.Login(context.Background(), *req)

	require.Equal(t, dto.UserLoginResponse{}, res)
	require.NotNil(t, err)
}

func TestUserUsecaseImpl_Login_UnknownUserStillRunsBcrypt(t *testing.T) {
	u, repo, _ := newLoginUsecase(t)

	repo.FindByUsernameFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, username string) error {
		return gorm.ErrRecordNotFound
	}

	start := time.Now()
	_, err := u.Login(context.Background(), dto.LoginUserRequest{Username: "ghost", Password: "password1234"})
	elapsed := time.Since(start)

	require.Error(t, err)
	assert.Equal(t, http.StatusUnauthorized, errkit.GetHTTPError(err).HTTPCode)
	assert.GreaterOrEqual(t, elapsed, 10*time.Millisecond)
}

func TestUserUsecaseImpl_Create_RejectsShortPassword(t *testing.T) {
	u, _, _ := newLoginUsecase(t)

	_, err := u.Create(context.Background(), dto.RegisterUserRequest{
		Username: "user1",
		Password: "short",
		Name:     "User One",
		Email:    "user1@example.com",
	})

	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestUserUsecaseImpl_Login_RejectsUnverifiedEmailWhenEnforced(t *testing.T) {
	u, repo, _ := newLoginUsecase(t)
	u.Config.SetAuthEnforceEmailVerification(true)

	repo.FindByUsernameFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, username string) error {
		pw, err := bcrypt.GenerateFromPassword([]byte("password1234"), bcrypt.DefaultCost)
		require.NoError(t, err)
		user.ID = 123
		user.Username = username
		user.Password = string(pw)
		return nil
	}

	res, err := u.Login(context.Background(), dto.LoginUserRequest{Username: "user1", Password: "password1234"})

	require.Equal(t, dto.UserLoginResponse{}, res)
	require.Error(t, err)
	assert.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
}

func TestUserUsecaseImpl_Login_AllowsUnverifiedEmailWhenNotEnforced(t *testing.T) {
	u, repo, _ := newLoginUsecase(t)
	u.Config.SetAuthEnforceEmailVerification(false)

	repo.FindByUsernameFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, username string) error {
		pw, err := bcrypt.GenerateFromPassword([]byte("password1234"), bcrypt.DefaultCost)
		require.NoError(t, err)
		user.ID = 123
		user.Username = username
		user.Password = string(pw)
		return nil
	}

	res, err := u.Login(context.Background(), dto.LoginUserRequest{Username: "user1", Password: "password1234"})

	require.NoError(t, err)
	assert.NotEmpty(t, res.Token)
}
