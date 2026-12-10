package userusecase

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"golang.org/x/crypto/bcrypt"
)

// dummyPasswordHash is compared against when the username does not exist, so a
// miss costs the same as a wrong password. Without it, response time reveals
// which usernames are registered.
var dummyPasswordHash = func() []byte {
	hash, err := bcrypt.GenerateFromPassword([]byte("timing-equalizer-not-a-real-password"), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	return hash
}()

func (u *UserUsecaseImpl) Login(ctx context.Context, req dto.LoginUserRequest) (dto.UserLoginResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.UserLoginResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Login")
	}

	user := entity.User{}
	err = u.UserRepository.FindByUsername(ctx, u.DB, &user, req.Username)
	if err != nil {
		_ = bcrypt.CompareHashAndPassword(dummyPasswordHash, []byte(req.Password))

		err = errkit.SetMessage(errkit.SetCode(errors.New("invalid credentials"), http.StatusUnauthorized), "invalid credentials")
		return dto.UserLoginResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Login")
	}

	err = user.ValidatePassword(req.Password)
	if err != nil {
		err = errkit.SetMessage(errkit.SetCode(errors.New("invalid credentials"), http.StatusUnauthorized), "invalid credentials")
		return dto.UserLoginResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Login")
	}

	// Off by default so the template works out of the box; when enabled, the
	// verification email stops being decorative.
	if u.Config.GetAuthEnforceEmailVerification() && !user.IsEmailVerified() {
		err := errors.New("email is not verified")
		err = errkit.SetMessage(errkit.SetCode(err, http.StatusForbidden), "email is not verified")
		return dto.UserLoginResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Login")
	}

	token, err := u.signAccessToken(ctx, user)
	if err != nil {
		return dto.UserLoginResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Login")
	}

	res := dto.UserLoginResponse{}
	converter.EntityUserToDtoUserLoginResponse(user, &res)
	res.Token = token

	return res, nil
}
