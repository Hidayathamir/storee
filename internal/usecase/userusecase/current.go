package userusecase

import (
	"context"
	"net/http"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

func (u *UserUsecaseImpl) Current(ctx context.Context, req dto.GetUserRequest) (dto.UserResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Current")
	}

	cachedUserAuth, err := u.UserCache.Get(ctx, req.ID)
	if err == nil && cachedUserAuth != nil {
		res := dto.UserResponse{}
		converter.DtoUserAuthToDtoUserResponse(*cachedUserAuth, &res)
		return res, nil
	}

	user := entity.User{}
	err = u.UserRepository.FindByID(ctx, u.DB, &user, req.ID)
	if err != nil {
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Current")
	}

	userAuth := dto.UserAuth{}
	converter.EntityUserToDtoUserAuth(user, &userAuth)

	err = u.UserCache.Set(ctx, &userAuth)
	logkit.LogIfErr(err)

	res := dto.UserResponse{}
	converter.EntityUserToDtoUserResponse(user, &res)

	return res, nil
}
