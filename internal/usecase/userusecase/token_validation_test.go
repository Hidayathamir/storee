package userusecase_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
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
