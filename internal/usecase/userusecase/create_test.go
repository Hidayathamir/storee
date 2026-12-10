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
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

	// ------------------------------------------------------- //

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

	// ------------------------------------------------------- //

	res, err := u.Create(context.Background(), *req)

	// ------------------------------------------------------- //

	var expected = dto.UserResponse{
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

	// ------------------------------------------------------- //

	req := &dto.RegisterUserRequest{
		Username: "",
		Password: "password1234",
		Name:     "name1",
		Email:    "not-an-email",
	}

	// ------------------------------------------------------- //

	res, err := u.Create(context.Background(), *req)

	// ------------------------------------------------------- //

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

	// ------------------------------------------------------- //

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

	// ------------------------------------------------------- //

	res, err := u.Create(context.Background(), *req)

	// ------------------------------------------------------- //

	var expected dto.UserResponse

	require.Equal(t, expected, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

// A taken username and a taken email must produce byte-identical responses:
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

			// What the repository returns when a unique index rejects the row.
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

	// ------------------------------------------------------- //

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

	// ------------------------------------------------------- //

	res, err := u.Create(context.Background(), *req)

	// ------------------------------------------------------- //

	var expected dto.UserResponse

	require.Equal(t, expected, res)
	require.NotNil(t, err)
	require.ErrorIs(t, err, assert.AnError)
}
