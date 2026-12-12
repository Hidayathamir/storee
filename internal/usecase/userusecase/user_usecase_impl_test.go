package userusecase_test

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/outbound/cache"
	"github.com/Hidayathamir/storee/internal/outbound/email"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func TestUserUsecaseImpl_Create_Success(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	EmailProducer := &mock.EmailProducerMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: UserRepository,
		EmailProducer:  EmailProducer,
		UserCache:      newUserCacheMock(t),
	}

	// The reason ------------------------------------------------------- //

	req := &dto.RegisterUserRequest{
		Username: "user1",
		Password: "password1234",
		Name:     "name1",
		Email:    "user1@example.com",
	}

	UserRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User) error {
		entityMoqParam.ID = 7
		return nil
	}

	var sentEvent *dto.EmailVerificationEvent
	EmailProducer.SendVerificationEmailFunc = func(ctx context.Context, db *gorm.DB, event *dto.EmailVerificationEvent) error {
		sentEvent = event
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	// The reason ------------------------------------------------------- //

	res, err := u.Create(context.Background(), *req)

	// The reason ------------------------------------------------------- //

	expected := dto.UserResponse{
		ID:        7,
		Username:  "user1",
		Name:      "name1",
		Email:     "user1@example.com",
		CreatedAt: time.Time{},
		UpdatedAt: time.Time{},
	}

	require.Nil(t, err)
	require.Equal(t, expected, res)

	require.NotNil(t, sentEvent)
	require.Equal(t, int64(7), sentEvent.UserID)
	require.Equal(t, "user1@example.com", sentEvent.Email)
	require.NotEmpty(t, sentEvent.Token)
}

func TestUserUsecaseImpl_Create_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	EmailProducer := &mock.EmailProducerMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: UserRepository,
		EmailProducer:  EmailProducer,
		UserCache:      newUserCacheMock(t),
	}

	// The reason ------------------------------------------------------- //

	req := &dto.RegisterUserRequest{
		Username: "",
		Password: "password1234",
		Name:     "name1",
		Email:    "not-an-email",
	}

	// The reason ------------------------------------------------------- //

	res, err := u.Create(context.Background(), *req)

	// The reason ------------------------------------------------------- //

	var expected dto.UserResponse

	require.Equal(t, expected, res)
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestUserUsecaseImpl_Create_Fail_Create(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	EmailProducer := &mock.EmailProducerMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: UserRepository,
		EmailProducer:  EmailProducer,
		UserCache:      newUserCacheMock(t),
	}

	// The reason ------------------------------------------------------- //

	req := &dto.RegisterUserRequest{
		Username: "user1",
		Password: "password1234",
		Name:     "name1",
		Email:    "user1@example.com",
	}

	UserRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User) error {
		return assert.AnError
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	// The reason ------------------------------------------------------- //

	res, err := u.Create(context.Background(), *req)

	// The reason ------------------------------------------------------- //

	var expected dto.UserResponse

	require.Equal(t, expected, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

// The reason A taken username and a taken email must produce byte-identical responses: is because
// any difference is a free account-existence oracle for unauthenticated
// callers, and the raw driver text also leaks schema names.
func TestUserUsecaseImpl_Create_Fail_DuplicateKeyIsGenericConflict(t *testing.T) {
	driverMessages := map[string]string{
		"username": `duplicated key not allowed: ERROR: duplicate key value violates unique constraint "idx_users_username_active" (SQLSTATE 23505)`,
		"email":    `duplicated key not allowed: ERROR: duplicate key value violates unique constraint "idx_users_email" (SQLSTATE 23505)`,
	}

	var bodies []string

	for name, driverMessage := range driverMessages {
		t.Run(name, func(t *testing.T) {
			gormDB, sqlMockDB := newFakeDB(t)
			userRepository := &mock.UserRepositoryMock{}
			u := &userusecase.UserUsecaseImpl{
				DB:             gormDB,
				UserRepository: userRepository,
				EmailProducer:  &mock.EmailProducerMock{},
				UserCache:      newUserCacheMock(t),
			}

			req := &dto.RegisterUserRequest{
				Username: "user1",
				Password: "password1234",
				Name:     "name1",
				Email:    "user1@example.com",
			}

			// The reason What the repository returns when a unique index rejects the row.
			userRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User) error {
				err := errkit.Wrap(gorm.ErrDuplicatedKey, driverMessage)
				err = errkit.SetCode(err, http.StatusConflict)
				return errkit.AddFuncName(err, "userusecase_test.TestUserUsecaseImpl_Create_Fail_DuplicateKeyIsGenericConflict")
			}

			sqlMockDB.ExpectBegin()
			sqlMockDB.ExpectRollback()

			res, err := u.Create(context.Background(), *req)

			require.Equal(t, dto.UserResponse{}, res)
			require.NotNil(t, err)

			httpErr := errkit.GetHTTPError(err)
			require.Equal(t, http.StatusConflict, httpErr.HTTPCode)
			require.NotContains(t, err.Error(), "idx_users")
			require.NotContains(t, err.Error(), "duplicate key")
			require.NotContains(t, err.Error(), "23505")

			bodies = append(bodies, httpErr.Error())
		})
	}

	require.Len(t, bodies, 2)
	require.Equal(t, bodies[0], bodies[1])
}

func TestUserUsecaseImpl_Create_Fail_SendVerificationEmail(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	EmailProducer := &mock.EmailProducerMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: UserRepository,
		EmailProducer:  EmailProducer,
		UserCache:      newUserCacheMock(t),
	}

	// The reason ------------------------------------------------------- //

	req := &dto.RegisterUserRequest{
		Username: "user1",
		Password: "password1234",
		Name:     "name1",
		Email:    "user1@example.com",
	}

	UserRepository.CreateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User) error {
		return nil
	}

	EmailProducer.SendVerificationEmailFunc = func(ctx context.Context, db *gorm.DB, event *dto.EmailVerificationEvent) error {
		return assert.AnError
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	// The reason ------------------------------------------------------- //

	res, err := u.Create(context.Background(), *req)

	// The reason ------------------------------------------------------- //

	var expected dto.UserResponse

	require.Equal(t, expected, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestUserUsecaseImpl_Current_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: UserRepository,
		UserCache:      newUserCacheMock(t),
	}

	// The reason ------------------------------------------------------- //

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

	// The reason ------------------------------------------------------- //

	res, err := u.Current(context.Background(), *req)

	// The reason ------------------------------------------------------- //

	expected := dto.UserResponse{}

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

	// The reason ------------------------------------------------------- //

	req := &dto.GetUserRequest{
		ID: 0,
	}

	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return nil
	}

	// The reason ------------------------------------------------------- //

	res, err := u.Current(context.Background(), *req)

	// The reason ------------------------------------------------------- //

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

	// The reason ------------------------------------------------------- //

	req := &dto.GetUserRequest{
		ID: 1,
	}

	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return assert.AnError
	}

	// The reason ------------------------------------------------------- //

	res, err := u.Current(context.Background(), *req)

	// The reason ------------------------------------------------------- //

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

	// The reason ------------------------------------------------------- //

	req := &dto.GetUserRequest{
		ID: 1,
	}

	findCalled := false
	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		findCalled = true
		return nil
	}

	// The reason ------------------------------------------------------- //

	res, err := u.Current(context.Background(), *req)

	// The reason ------------------------------------------------------- //

	require.NoError(t, err)
	require.Equal(t, "https://cdn.example/avatar.png", res.AvatarURL)
	require.False(t, findCalled, "a cache hit must not hit the database")
}

func newLoginUsecase(t *testing.T) (*userusecase.UserUsecaseImpl, *mock.UserRepositoryMock) {
	t.Helper()

	gormDB, _ := newFakeDB(t)
	repo := &mock.UserRepositoryMock{}

	cfg := config.NewConfig()
	cfg.SetAuthJWTSecret("test-secret")
	cfg.SetAuthJWTIssuer("test-issuer")
	cfg.SetAuthJWTExpireSeconds(60)

	u := &userusecase.UserUsecaseImpl{
		Config:         cfg,
		DB:             gormDB,
		UserRepository: repo,
		UserCache:      newUserCacheMock(t),
	}

	return u, repo
}

func TestUserUsecaseImpl_Login_Success(t *testing.T) {
	u, repo := newLoginUsecase(t)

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
	u, repo := newLoginUsecase(t)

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

	res, err := u.Login(context.Background(), *req)

	require.Equal(t, dto.UserLoginResponse{}, res)
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestUserUsecaseImpl_Login_Fail_FindByUsername(t *testing.T) {
	u, repo := newLoginUsecase(t)

	req := &dto.LoginUserRequest{
		Username: "user1",
		Password: "password1",
	}

	repo.FindByUsernameFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, username string) error {
		return assert.AnError
	}

	res, err := u.Login(context.Background(), *req)

	require.Equal(t, dto.UserLoginResponse{}, res)
	require.NotNil(t, err)
	assert.Equal(t, http.StatusUnauthorized, errkit.GetHTTPError(err).HTTPCode)
}

func TestUserUsecaseImpl_Login_Fail_CompareHashAndPassword(t *testing.T) {
	u, repo := newLoginUsecase(t)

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

	res, err := u.Login(context.Background(), *req)

	require.Equal(t, dto.UserLoginResponse{}, res)
	require.NotNil(t, err)
}

func TestUserUsecaseImpl_Login_Fail_SignAccessToken(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repo := &mock.UserRepositoryMock{}

	cfg := config.NewConfig()
	cfg.SetAuthJWTSecret("")
	cfg.SetAuthJWTIssuer("test-issuer")
	cfg.SetAuthJWTExpireSeconds(60)

	u := &userusecase.UserUsecaseImpl{
		Config:         cfg,
		DB:             gormDB,
		UserRepository: repo,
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

	res, err := u.Login(context.Background(), *req)

	require.Equal(t, dto.UserLoginResponse{}, res)
	require.NotNil(t, err)
}

func TestUserUsecaseImpl_Login_UnknownUserStillRunsBcrypt(t *testing.T) {
	u, repo := newLoginUsecase(t)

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
	u, _ := newLoginUsecase(t)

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
	u, repo := newLoginUsecase(t)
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
	u, repo := newLoginUsecase(t)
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

func TestUserUsecaseImpl_SendEmailVerification_Success(t *testing.T) {
	emailSender := &mock.SenderMock{}
	u := &userusecase.UserUsecaseImpl{
		EmailSender: emailSender,
	}

	// The reason ------------------------------------------------------- //

	var sent dto.SendVerificationEmailRequest
	emailSender.SendVerificationEmailFunc = func(ctx context.Context, req dto.SendVerificationEmailRequest) error {
		sent = req
		return nil
	}

	// The reason ------------------------------------------------------- //

	err := u.SendEmailVerification(context.Background(), dto.EmailVerificationEvent{
		UserID: 7,
		Email:  "user1@example.com",
		Name:   "name1",
		Token:  "token-123",
	})

	// The reason ------------------------------------------------------- //

	require.Nil(t, err)
	require.Equal(t, "user1@example.com", sent.To)
	require.Equal(t, "name1", sent.Name)
	require.Equal(t, "token-123", sent.Token)
}

func TestUserUsecaseImpl_SendEmailVerification_Fail_ValidateStruct(t *testing.T) {
	u := &userusecase.UserUsecaseImpl{
		EmailSender: &mock.SenderMock{},
	}

	err := u.SendEmailVerification(context.Background(), dto.EmailVerificationEvent{})

	require.NotNil(t, err)
}

func TestUserUsecaseImpl_SendEmailVerification_Fail_Sender(t *testing.T) {
	emailSender := &mock.SenderMock{}
	u := &userusecase.UserUsecaseImpl{
		EmailSender: emailSender,
	}

	emailSender.SendVerificationEmailFunc = func(ctx context.Context, req dto.SendVerificationEmailRequest) error {
		return assert.AnError
	}

	err := u.SendEmailVerification(context.Background(), dto.EmailVerificationEvent{
		UserID: 7,
		Email:  "user1@example.com",
		Token:  "token-123",
	})

	require.NotNil(t, err)
}

func TestUserUsecaseImpl_Update_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		Config:         config.NewConfig(),
		UserRepository: UserRepository,
		UserCache:      newUserCacheMock(t),
	}

	// The reason ------------------------------------------------------- //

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

	// The reason ------------------------------------------------------- //

	res, err := u.Update(context.Background(), *req)

	// The reason ------------------------------------------------------- //

	expected := dto.UserResponse{Name: "name1"}

	require.Equal(t, expected, res)
	require.Nil(t, err)
}

func TestUserUsecaseImpl_Update_Fail_ValidateStruct(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		Config:         config.NewConfig(),
		UserRepository: UserRepository,
		UserCache:      newUserCacheMock(t),
	}

	// The reason ------------------------------------------------------- //

	req := &dto.UpdateUserRequest{
		ID: 0,
	}

	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return nil
	}

	UserRepository.UpdateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User) error {
		return nil
	}

	// The reason ------------------------------------------------------- //

	res, err := u.Update(context.Background(), *req)

	// The reason ------------------------------------------------------- //

	var expected dto.UserResponse

	require.Equal(t, expected, res)
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestUserUsecaseImpl_Update_Fail_FindByID(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		Config:         config.NewConfig(),
		UserRepository: UserRepository,
		UserCache:      newUserCacheMock(t),
	}

	// The reason ------------------------------------------------------- //

	req := &dto.UpdateUserRequest{
		ID: 1,
	}

	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return assert.AnError
	}

	UserRepository.UpdateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User) error {
		return nil
	}

	// The reason ------------------------------------------------------- //

	res, err := u.Update(context.Background(), *req)

	// The reason ------------------------------------------------------- //

	var expected dto.UserResponse

	require.Equal(t, expected, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestUserUsecaseImpl_Update_Fail_Update(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	UserRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		Config:         config.NewConfig(),
		UserRepository: UserRepository,
		UserCache:      newUserCacheMock(t),
	}

	// The reason ------------------------------------------------------- //

	req := &dto.UpdateUserRequest{
		ID: 1,
	}

	UserRepository.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return nil
	}

	UserRepository.UpdateFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User) error {
		return assert.AnError
	}

	// The reason ------------------------------------------------------- //

	res, err := u.Update(context.Background(), *req)

	// The reason ------------------------------------------------------- //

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

func newVerifyUsecase(t *testing.T) (*userusecase.UserUsecaseImpl, *mock.UserRepositoryMock) {
	t.Helper()

	gormDB, _ := newFakeDB(t)
	repo := &mock.UserRepositoryMock{}

	cfg := config.NewConfig()
	cfg.SetAuthJWTSecret("test-secret")
	cfg.SetAuthJWTIssuer("test-issuer")
	cfg.SetAuthJWTExpireSeconds(60)

	u := &userusecase.UserUsecaseImpl{
		Config:         cfg,
		DB:             gormDB,
		UserRepository: repo,
		UserCache:      newUserCacheMock(t),
	}

	return u, repo
}

func newSignedToken(t *testing.T, cfg *config.Config, userID int64) string {
	t.Helper()

	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userID, 10),
		Issuer:    cfg.GetAuthJWTIssuer(),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(cfg.GetAuthJWTSecret()))
	require.NoError(t, err)
	return tokenString
}

func newSignedTokenWithVersion(t *testing.T, cfg *config.Config, userID int64, ver int64) string {
	t.Helper()

	now := time.Now()
	claims := jwt.MapClaims{
		"sub": strconv.FormatInt(userID, 10),
		"iss": cfg.GetAuthJWTIssuer(),
		"iat": now.Unix(),
		"exp": now.Add(time.Minute).Unix(),
		"ver": ver,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(cfg.GetAuthJWTSecret()))
	require.NoError(t, err)
	return signed
}

func TestUserUsecaseImpl_Verify_Success(t *testing.T) {
	u, repo := newVerifyUsecase(t)

	tokenString := newSignedToken(t, u.Config, 1)

	req := &dto.VerifyUserRequest{
		Token: tokenString,
	}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		entityMoqParam.ID = id
		return nil
	}

	res, err := u.Verify(context.Background(), *req)

	require.NoError(t, err)
	require.Equal(t, dto.UserAuth{ID: 1}, res)
}

func TestUserUsecaseImpl_Verify_CachesAuthViewWithoutPassword(t *testing.T) {
	u, repo := newVerifyUsecase(t)

	var cached *dto.UserAuth
	u.UserCache = &mock.UserCacheMock{
		GetFunc: func(ctx context.Context, id int64) (*dto.UserAuth, error) { return nil, nil },
		SetFunc: func(ctx context.Context, userAuth *dto.UserAuth) error {
			cached = userAuth
			return nil
		},
		DeleteFunc: func(ctx context.Context, id int64) error { return nil },
	}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.Username = "user1"
		user.Password = "$2a$10$hash"
		user.TokenVersion = 3
		return nil
	}

	_, err := u.Verify(context.Background(), dto.VerifyUserRequest{Token: newSignedTokenWithVersion(t, u.Config, 1, 3)})
	require.NoError(t, err)
	require.NotNil(t, cached)
	assert.Equal(t, int64(3), cached.TokenVersion)
	assert.Equal(t, "user1", cached.Username)
}

func TestUserUsecaseImpl_Verify_ValidateStruct(t *testing.T) {
	u, repo := newVerifyUsecase(t)

	req := &dto.VerifyUserRequest{
		Token: "",
	}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return nil
	}

	res, err := u.Verify(context.Background(), *req)

	require.Equal(t, dto.UserAuth{}, res)
	require.NotNil(t, err)
	var verrs validator.ValidationErrors
	require.ErrorAs(t, err, &verrs)
}

func TestUserUsecaseImpl_Verify_ParseAccessToken(t *testing.T) {
	u, repo := newVerifyUsecase(t)

	req := &dto.VerifyUserRequest{
		Token: "invalid-token",
	}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return nil
	}

	res, err := u.Verify(context.Background(), *req)

	require.Equal(t, dto.UserAuth{}, res)
	require.NotNil(t, err)
}

func TestUserUsecaseImpl_Verify_FindByID(t *testing.T) {
	u, repo := newVerifyUsecase(t)

	tokenString := newSignedToken(t, u.Config, 1)

	req := &dto.VerifyUserRequest{
		Token: tokenString,
	}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, entityMoqParam *entity.User, id int64) error {
		return assert.AnError
	}

	res, err := u.Verify(context.Background(), *req)

	require.Equal(t, dto.UserAuth{}, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func TestUserUsecaseImpl_Verify_RejectsStaleTokenVersion(t *testing.T) {
	u, repo := newVerifyUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.TokenVersion = 2 // The reason token was signed with version 1
		return nil
	}

	_, err := u.Verify(context.Background(), dto.VerifyUserRequest{Token: newSignedTokenWithVersion(t, u.Config, 1, 1)})
	require.Error(t, err)
	assert.Equal(t, http.StatusUnauthorized, errkit.GetHTTPError(err).HTTPCode)
}

func TestUserUsecaseImpl_Verify_RejectsSoftDeletedUser(t *testing.T) {
	u, repo := newVerifyUsecase(t)

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
		user.ID = id
		user.DeletedAt = gorm.DeletedAt{Time: time.Now(), Valid: true}
		return nil
	}

	_, err := u.Verify(context.Background(), dto.VerifyUserRequest{Token: newSignedTokenWithVersion(t, u.Config, 1, 0)})
	require.Error(t, err)
	assert.Equal(t, http.StatusUnauthorized, errkit.GetHTTPError(err).HTTPCode)
}

func TestUserUsecaseImpl_VerifyEmail_Success(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	userRepository := &mock.UserRepositoryMock{}
	u := &userusecase.UserUsecaseImpl{
		DB:             gormDB,
		UserRepository: userRepository,
		UserCache:      newUserCacheMock(t),
	}

	// The reason ------------------------------------------------------- //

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

	// The reason ------------------------------------------------------- //

	err := u.VerifyEmail(context.Background(), dto.VerifyEmailRequest{Token: "token-123"})

	// The reason ------------------------------------------------------- //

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

	// The reason ------------------------------------------------------- //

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

	// The reason ------------------------------------------------------- //

	err := u.VerifyEmail(context.Background(), dto.VerifyEmailRequest{Token: "token-123"})

	// The reason ------------------------------------------------------- //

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

func TestNewUserUsecase(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	DB := gormDB
	Config := config.NewConfig()

	var UserRepository repository.UserRepository = &mock.UserRepositoryMock{}

	var EmailProducer messaging.EmailProducer = &mock.EmailProducerMock{}

	var EmailSender email.Sender = &mock.SenderMock{}
	var UserCache cache.UserCache = &mock.UserCacheMock{}

	u := userusecase.NewUserUsecase(Config, DB, UserRepository, EmailProducer, EmailSender, UserCache)

	require.NotEmpty(t, u)
}
