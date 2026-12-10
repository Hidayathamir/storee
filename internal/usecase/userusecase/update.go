package userusecase

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"golang.org/x/crypto/bcrypt"
)

func (u *UserUsecaseImpl) Update(ctx context.Context, req dto.UpdateUserRequest) (dto.UserResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Update")
	}

	// An empty string clears the photo; a non-empty one must be an absolute
	// http(s) URL, which is what the presigned upload flow hands back.
	if req.AvatarURL != nil && *req.AvatarURL != "" {
		parsed, parseErr := url.Parse(*req.AvatarURL)
		if parseErr != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			err := errors.New("avatar_url must be an absolute http(s) URL")
			err = errkit.SetMessage(errkit.SetCode(err, http.StatusBadRequest), "avatar_url must be an absolute http(s) URL")
			return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Update")
		}
	}

	user := entity.User{}
	err = u.UserRepository.FindByID(ctx, u.DB, &user, req.ID)
	if err != nil {
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Update")
	}

	var password string
	if req.Password != "" {
		if req.CurrentPassword == "" {
			err := errors.New("current password is required to change password")
			err = errkit.SetMessage(errkit.SetCode(err, http.StatusBadRequest), "current password is required")
			return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Update")
		}

		if err := user.ValidatePassword(req.CurrentPassword); err != nil {
			err = errkit.SetMessage(errkit.SetCode(errors.New("invalid current password"), http.StatusUnauthorized), "invalid current password")
			return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Update")
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Update")
		}
		password = string(hashedPassword)
		user.TokenVersion++
	}

	converter.DtoUpdateUserRequestToEntityUser(req, &user, password)

	err = u.UserRepository.Update(ctx, u.DB, &user)
	if err != nil {
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Update")
	}

	err = u.UserCache.Delete(ctx, req.ID)
	logkit.LogIfErr(err)

	res := dto.UserResponse{}
	converter.EntityUserToDtoUserResponse(user, &res)

	return res, nil
}
