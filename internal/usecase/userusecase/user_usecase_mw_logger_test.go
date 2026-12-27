package userusecase_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewUserUsecaseMwLogger(t *testing.T) {
	u := userusecase.NewUserUsecaseMwLogger(&mock.UserUsecaseMock{})
	require.NotEmpty(t, u)
}

func TestUserUsecaseMwLogger_Create(t *testing.T) {
	logkit.SetLogger(logrus.New())
	Next := &mock.UserUsecaseMock{}
	u := &userusecase.UserUsecaseMwLogger{
		Next: Next,
	}
	Next.CreateFunc = func(ctx context.Context, req dto.RegisterUserRequest) (dto.UserResponse, error) {
		return dto.UserResponse{ID: 1, Username: "user1"}, nil
	}
	res, err := u.Create(context.Background(), dto.RegisterUserRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestUserUsecaseMwLogger_Current(t *testing.T) {
	logkit.SetLogger(logrus.New())
	Next := &mock.UserUsecaseMock{}
	u := &userusecase.UserUsecaseMwLogger{
		Next: Next,
	}
	Next.CurrentFunc = func(ctx context.Context, req dto.GetUserRequest) (dto.UserResponse, error) {
		return dto.UserResponse{ID: 1, Username: "user1"}, nil
	}
	res, err := u.Current(context.Background(), dto.GetUserRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestUserUsecaseMwLogger_Login(t *testing.T) {
	logkit.SetLogger(logrus.New())
	Next := &mock.UserUsecaseMock{}
	u := &userusecase.UserUsecaseMwLogger{
		Next: Next,
	}
	Next.LoginFunc = func(ctx context.Context, req dto.LoginUserRequest) (dto.UserLoginResponse, error) {
		return dto.UserLoginResponse{ID: 1, Username: "user1"}, nil
	}
	res, err := u.Login(context.Background(), dto.LoginUserRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestUserUsecaseMwLogger_Update(t *testing.T) {
	logkit.SetLogger(logrus.New())
	Next := &mock.UserUsecaseMock{}
	u := &userusecase.UserUsecaseMwLogger{
		Next: Next,
	}
	Next.UpdateFunc = func(ctx context.Context, req dto.UpdateUserRequest) (dto.UserResponse, error) {
		return dto.UserResponse{ID: 1, Username: "user1"}, nil
	}
	res, err := u.Update(context.Background(), dto.UpdateUserRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

func TestUserUsecaseMwLogger_Verify(t *testing.T) {
	logkit.SetLogger(logrus.New())
	Next := &mock.UserUsecaseMock{}
	u := &userusecase.UserUsecaseMwLogger{
		Next: Next,
	}
	Next.VerifyFunc = func(ctx context.Context, req dto.VerifyUserRequest) (dto.UserAuth, error) {
		return dto.UserAuth{ID: 1, Username: "user1"}, nil
	}
	res, err := u.Verify(context.Background(), dto.VerifyUserRequest{})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}

// captureLogs routes the shared logger into a buffer so a test can assert on
// what actually reached the log sink (files and OTLP), not on the arguments.
func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()

	buf := &bytes.Buffer{}
	logger := logrus.New()
	logger.SetOutput(buf)
	logger.SetLevel(logrus.TraceLevel)
	logger.SetFormatter(&logrus.JSONFormatter{})
	logkit.SetLogger(logger)

	return buf
}

func TestUserUsecaseMwLogger_Create_DoesNotLogPassword(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := logrus.New()
	logger.SetOutput(buf)
	logger.SetLevel(logrus.TraceLevel)
	logger.SetFormatter(&logrus.JSONFormatter{})
	logkit.SetLogger(logger)

	Next := &mock.UserUsecaseMock{}
	u := &userusecase.UserUsecaseMwLogger{Next: Next}
	Next.CreateFunc = func(ctx context.Context, req dto.RegisterUserRequest) (dto.UserResponse, error) {
		return dto.UserResponse{ID: 1, Username: req.Username}, nil
	}

	_, err := u.Create(context.Background(), dto.RegisterUserRequest{
		Username: "user1",
		Password: "register-secret-password",
		Name:     "name1",
		Email:    "user1@example.com",
	})
	require.NoError(t, err)

	logged := buf.String()
	require.NotEmpty(t, logged)
	assert.NotContains(t, logged, "register-secret-password")
	assert.NotContains(t, logged, "user1")
}

func TestUserUsecaseMwLogger_Login_DoesNotLogCredentials(t *testing.T) {
	buf := captureLogs(t)

	Next := &mock.UserUsecaseMock{}
	u := &userusecase.UserUsecaseMwLogger{Next: Next}
	Next.LoginFunc = func(ctx context.Context, req dto.LoginUserRequest) (dto.UserLoginResponse, error) {
		return dto.UserLoginResponse{ID: 1, Username: req.Username, Token: "issued-bearer-token"}, nil
	}

	_, err := u.Login(context.Background(), dto.LoginUserRequest{Username: "user1", Password: "super-secret-password"})
	require.NoError(t, err)

	logged := buf.String()
	require.NotEmpty(t, logged)
	assert.NotContains(t, logged, "super-secret-password")
	assert.NotContains(t, logged, "issued-bearer-token")
	assert.NotContains(t, logged, "user1")
}

func TestUserUsecaseMwLogger_Login_DoesNotLogPasswordOnFailure(t *testing.T) {
	buf := captureLogs(t)

	Next := &mock.UserUsecaseMock{}
	u := &userusecase.UserUsecaseMwLogger{Next: Next}
	Next.LoginFunc = func(ctx context.Context, req dto.LoginUserRequest) (dto.UserLoginResponse, error) {
		return dto.UserLoginResponse{}, assert.AnError
	}

	_, err := u.Login(context.Background(), dto.LoginUserRequest{Username: "user1", Password: "wrong-but-still-secret"})
	require.Error(t, err)

	assert.NotContains(t, buf.String(), "wrong-but-still-secret")
}

func TestUserUsecaseMwLogger_VerifyEmail_DoesNotLogToken(t *testing.T) {
	buf := captureLogs(t)

	Next := &mock.UserUsecaseMock{}
	u := &userusecase.UserUsecaseMwLogger{Next: Next}
	Next.VerifyEmailFunc = func(ctx context.Context, req dto.VerifyEmailRequest) error {
		return nil
	}

	err := u.VerifyEmail(context.Background(), dto.VerifyEmailRequest{Token: "live-verification-token"})
	require.NoError(t, err)

	logged := buf.String()
	require.NotEmpty(t, logged)
	assert.NotContains(t, logged, "live-verification-token")
}

func TestUserUsecaseMwLogger_Update_DoesNotLogPasswords(t *testing.T) {
	buf := captureLogs(t)

	Next := &mock.UserUsecaseMock{}
	u := &userusecase.UserUsecaseMwLogger{Next: Next}
	Next.UpdateFunc = func(ctx context.Context, req dto.UpdateUserRequest) (dto.UserResponse, error) {
		return dto.UserResponse{ID: 1, Username: "user1"}, nil
	}

	_, err := u.Update(context.Background(), dto.UpdateUserRequest{ID: 1, Password: "the-new-password", CurrentPassword: "the-current-password"})
	require.NoError(t, err)

	logged := buf.String()
	require.NotEmpty(t, logged)
	assert.NotContains(t, logged, "the-new-password")
	assert.NotContains(t, logged, "the-current-password")
}

func TestUserUsecaseMwLogger_Verify_DoesNotLogBearerToken(t *testing.T) {
	buf := captureLogs(t)

	Next := &mock.UserUsecaseMock{}
	u := &userusecase.UserUsecaseMwLogger{Next: Next}
	Next.VerifyFunc = func(ctx context.Context, req dto.VerifyUserRequest) (dto.UserAuth, error) {
		return dto.UserAuth{ID: 1, Username: "user1"}, nil
	}

	_, err := u.Verify(context.Background(), dto.VerifyUserRequest{Token: "live-bearer-token"})
	require.NoError(t, err)

	assert.NotContains(t, buf.String(), "live-bearer-token")
}

func TestUserUsecaseMwLogger_UploadAvatar(t *testing.T) {
	logkit.SetLogger(logrus.New())
	Next := &mock.UserUsecaseMock{}
	u := &userusecase.UserUsecaseMwLogger{
		Next: Next,
	}
	Next.UploadAvatarFunc = func(ctx context.Context, req dto.UploadAvatarRequest) (dto.UserResponse, error) {
		return dto.UserResponse{ID: 1, AvatarURL: "https://cdn/a.jpg"}, nil
	}
	res, err := u.UploadAvatar(context.Background(), dto.UploadAvatarRequest{UserID: 1})
	require.NotEmpty(t, res)
	require.Nil(t, err)
}
