package middleware

import (
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/gofiber/fiber/v2"
)

func unauthorizedError() error {
	err := errkit.SetMessage(errkit.SetCode(errors.New("unauthorized"), http.StatusUnauthorized), "unauthorized")
	return errkit.AddFuncName(err, "middleware.unauthorizedError")
}

// NewAuth accepts either "Authorization: Bearer <jwt>" or the httpOnly access_token cookie.
func NewAuth(userUserCase userusecase.UserUsecase) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		token, ok := AccessToken(ctx)
		if !ok {
			return unauthorizedError()
		}

		req := dto.VerifyUserRequest{Token: token}
		userAuth, err := userUserCase.Verify(ctx.UserContext(), req)
		if err != nil {
			return errkit.AddFuncName(err, "middleware.NewAuth")
		}

		ctx.SetUserContext(ctxuserauth.Set(ctx.UserContext(), &userAuth))

		return ctx.Next()
	}
}
