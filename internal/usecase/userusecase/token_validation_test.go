package userusecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVerifyTokenClaims(t *testing.T) {
	cfg := config.NewConfig()
	cfg.SetAuthJWTSecret("0123456789abcdef0123456789abcdef")
	cfg.SetAuthJWTIssuer("issuer-under-test")
	u := &userusecase.UserUsecaseImpl{
		Config:         cfg,
		UserRepository: &mock.UserRepositoryMock{},
		UserCache: &mock.UserCacheMock{
			GetFunc:    func(context.Context, int64) (*dto.UserAuth, error) { return nil, errors.New("unused") },
			SetFunc:    func(context.Context, *dto.UserAuth) error { return nil },
			DeleteFunc: func(context.Context, int64) error { return nil },
		},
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
			token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
			signed, err := token.SignedString([]byte(cfg.GetAuthJWTSecret()))
			require.NoError(t, err)
			_, err = u.Verify(context.Background(), dto.VerifyUserRequest{Token: signed})
			require.Error(t, err)
			assert.NotErrorIs(t, err, errors.New("unused"))
		})
	}
}
