package userusecase_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func resetUsecase(t *testing.T, stored *entity.User) (*userusecase.UserUsecaseImpl, func(expiresAt time.Time) string) {
	t.Helper()
	u, repo := newUpdateUsecase(t)
	repo.FindByIDFunc = func(_ context.Context, _ *gorm.DB, user *entity.User, id int64) error {
		if id != stored.ID {
			return errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		}
		*user = *stored
		return nil
	}
	repo.UpdateFunc = func(_ context.Context, _ *gorm.DB, user *entity.User) error {
		require.Equal(t, stored.TokenVersion, *user.ExpectedTokenVersion)
		*stored = *user
		return nil
	}
	return u, func(expiresAt time.Time) string {
		token := ""
		u.EmailSender = &mock.UserEmailSenderMock{SendPasswordResetEmailFunc: func(_ context.Context, req dto.SendPasswordResetEmailRequest) error {
			token = req.Token
			require.Equal(t, stored.Email, req.To)
			require.Equal(t, stored.Username, req.Username)
			return nil
		}}
		require.NoError(t, u.SendPasswordReset(context.Background(), dto.PasswordResetEvent{UserID: stored.ID, ExpiresAt: expiresAt.Unix()}))
		return token
	}
}

func TestUserUsecaseImpl_ResetPassword(t *testing.T) {
	user := entity.User{ID: 7, Username: "budi", Email: "budi@example.com", Password: "old-hash", TokenVersion: 3}
	u, tokenUntil := resetUsecase(t, &user)
	reset := func(token string) error {
		return u.ResetPassword(context.Background(), dto.ResetPasswordRequest{Token: token, Password: "a-new-password"})
	}
	inOneHour := time.Now().Add(time.Hour)
	good := tokenUntil(inOneHour)
	second := tokenUntil(inOneHour.Add(time.Minute))
	_, signature, _ := strings.Cut(strings.TrimPrefix(good, "7."), ".")

	for name, token := range map[string]string{
		"no token":       "x",
		"expired":        tokenUntil(time.Now().Add(-time.Second)),
		"longer life":    "7.99999999999." + signature,
		"other user":     "8" + strings.TrimPrefix(good, "7"),
		"no signature":   strings.TrimSuffix(good, signature),
		"more after end": good + ".x",
	} {
		err := reset(token)
		require.Error(t, err, name)
		require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode, name)
	}
	require.Equal(t, "old-hash", user.Password)

	require.NoError(t, reset(good))
	require.NoError(t, bcrypt.CompareHashAndPassword([]byte(user.Password), []byte("a-new-password")))
	require.Equal(t, int64(4), user.TokenVersion, "every session ends")
	require.Error(t, reset(good), "a link works one time")
	require.Error(t, reset(second), "an older link ends too")

	moved := tokenUntil(inOneHour)
	user.Email = "new@example.com"
	require.Error(t, reset(moved), "a new email ends the link that went to the old one")
}

func TestUserUsecaseImpl_ForgotPassword_UnknownEmailLooksTheSame(t *testing.T) {
	u, repo := newUpdateUsecase(t)
	u.Config.Set("kafka.producer.enabled", true)
	gormDB, sqlMock := newFakeDB(t)
	u.DB = gormDB
	sqlMock.ExpectBegin()
	sqlMock.ExpectCommit()
	repo.FindByEmailForUpdateFunc = func(context.Context, *gorm.DB, *entity.User, string) error {
		return errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
	}
	require.NoError(t, u.ForgotPassword(context.Background(), dto.ForgotPasswordRequest{Email: "nobody@example.com"}))
	require.NoError(t, sqlMock.ExpectationsWereMet())
}
