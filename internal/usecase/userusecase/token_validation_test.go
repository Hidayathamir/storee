package userusecase_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestVerifyTokenClaims(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetAuthJWTSecret("0123456789abcdef0123456789abcdef")
	cfg.SetAuthJWTIssuer("issuer-under-test")
	u := &userusecase.UserUsecaseImpl{
		Config:         cfg,
		UserRepository: &mock.UserRepositoryMock{},
		UserCache:      &mock.UserCacheMock{},
	}
	cases := []struct {
		name    string
		subject string
		issuer  string
		exp     bool
	}{
		{"wrong issuer", "1", "other-issuer", true},
		{"missing expiry", "1", "issuer-under-test", false},
		{"zero subject", "0", "issuer-under-test", true},
		{"negative subject", "-1", "issuer-under-test", true},
		{"wrong method", "1", "issuer-under-test", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			claims := jwt.RegisteredClaims{
				Subject:  tc.subject,
				Issuer:   tc.issuer,
				IssuedAt: jwt.NewNumericDate(now),
			}
			if tc.exp {
				claims.ExpiresAt = jwt.NewNumericDate(now.Add(time.Minute))
			}
			method := jwt.SigningMethodHS256
			if tc.name == "wrong method" {
				method = jwt.SigningMethodHS512
			}
			token := jwt.NewWithClaims(method, claims)
			signed, err := token.SignedString([]byte(cfg.GetAuthJWTSecret()))
			require.NoError(t, err)
			_, err = u.Verify(context.Background(), dto.VerifyUserRequest{Token: signed})
			require.Error(t, err)
			assert.Equal(t, http.StatusUnauthorized, errkit.GetHTTPError(err).HTTPCode)
		})
	}
}

func TestCreate_RejectsPasswordOverBcryptLimit(t *testing.T) {
	u := &userusecase.UserUsecaseImpl{Config: config.NewConfig()}
	_, err := u.Create(context.Background(), dto.RegisterUserRequest{
		Username: "user1", Name: "User", Email: "user@example.com", Password: strings.Repeat("é", 40),
	})
	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
	require.Equal(t, "password must be at most 72 bytes", errkit.GetHTTPError(err).Message)
}

func TestSendEmailVerification_InvalidEventIsPermanent(t *testing.T) {
	u := &userusecase.UserUsecaseImpl{Config: config.NewConfig()}
	err := u.SendEmailVerification(context.Background(), dto.EmailVerificationEvent{Email: "not-an-email"})
	require.Error(t, err)
	require.True(t, errkit.IsNonRetryable(err))
}

func TestVerify_TokenOfADeletedUserIsUnauthorized(t *testing.T) {
	for name, test := range map[string]struct {
		err  error
		code int
	}{
		"deleted user":  {errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound), http.StatusUnauthorized},
		"database down": {errors.New("connection refused"), http.StatusInternalServerError},
	} {
		t.Run(name, func(t *testing.T) {
			u, users := newVerifyUsecase(t)
			users.FindByIDFunc = func(context.Context, *gorm.DB, *entity.User, int64) error { return test.err }
			_, err := u.Verify(context.Background(), dto.VerifyUserRequest{Token: newSignedTokenWithVersion(t, u.Config, 1, 0)})
			require.Error(t, err)
			require.Equal(t, test.code, errkit.GetHTTPError(err).HTTPCode)
		})
	}
}
