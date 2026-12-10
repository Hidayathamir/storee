package userusecase

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

func (u *UserUsecaseImpl) Verify(ctx context.Context, req dto.VerifyUserRequest) (dto.UserAuth, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.UserAuth{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Verify")
	}

	userID, tokenVersion, err := u.parseAccessToken(ctx, req.Token)
	if err != nil {
		return dto.UserAuth{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Verify")
	}

	userAuth := dto.UserAuth{}
	cachedUserAuth, err := u.UserCache.Get(ctx, userID)
	if err == nil && cachedUserAuth != nil {
		userAuth = *cachedUserAuth
	} else {
		user := entity.User{}
		err = u.UserRepository.FindByID(ctx, u.DB, &user, userID)
		if err != nil {
			return dto.UserAuth{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Verify")
		}

		converter.EntityUserToDtoUserAuth(user, &userAuth)

		err = u.UserCache.Set(ctx, &userAuth)
		logkit.LogIfErr(err)
	}

	if userAuth.DeletedAt.Valid {
		err := errors.New("user is deleted")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return dto.UserAuth{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Verify")
	}
	if userAuth.TokenVersion != tokenVersion {
		err := errors.New("token has been revoked")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return dto.UserAuth{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Verify")
	}

	return userAuth, nil
}
