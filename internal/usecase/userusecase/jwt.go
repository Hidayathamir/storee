package userusecase

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
)

type accessTokenClaims struct {
	Ver int64 `json:"ver"`
	jwt.RegisteredClaims
}

func (u *UserUsecaseImpl) signAccessToken(_ context.Context, user entity.User) (string, error) {
	secret := u.Config.GetAuthJWTSecret()
	if secret == "" {
		err := fmt.Errorf("jwt secret is not configured")
		err = errkit.SetCode(err, http.StatusInternalServerError)
		return "", errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).signAccessToken")
	}

	expireSeconds := u.Config.GetAuthJWTExpireSeconds()
	if expireSeconds <= 0 {
		err := fmt.Errorf("jwt expire seconds must be greater than zero")
		err = errkit.SetCode(err, http.StatusInternalServerError)
		return "", errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).signAccessToken")
	}

	issuer := u.Config.GetAuthJWTIssuer()
	now := time.Now()
	claims := accessTokenClaims{
		Ver: user.TokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(user.ID, 10),
			Issuer:    issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(expireSeconds) * time.Second)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		err = errkit.SetCode(err, http.StatusInternalServerError)
		return "", errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).signAccessToken")
	}

	return tokenString, nil
}

func (u *UserUsecaseImpl) parseAccessToken(_ context.Context, tokenString string) (int64, int64, error) {
	if tokenString == "" {
		err := fmt.Errorf("token is empty")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return 0, 0, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).parseAccessToken")
	}

	secret := u.Config.GetAuthJWTSecret()
	if secret == "" {
		err := fmt.Errorf("jwt secret is not configured")
		err = errkit.SetCode(err, http.StatusInternalServerError)
		return 0, 0, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).parseAccessToken")
	}

	claims := &accessTokenClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return 0, 0, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).parseAccessToken")
	}

	if !token.Valid {
		err := fmt.Errorf("token is invalid")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return 0, 0, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).parseAccessToken")
	}

	if claims.Subject == "" {
		err := fmt.Errorf("token subject is empty")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return 0, 0, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).parseAccessToken")
	}

	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return 0, 0, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).parseAccessToken")
	}

	return userID, claims.Ver, nil
}
