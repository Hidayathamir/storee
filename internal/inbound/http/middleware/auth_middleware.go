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
// The reason Bearer wins over the cookie is because existing clients send a fresher explicit token during the migration window.
func NewAuth(userUserCase userusecase.UserUsecase) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		headerAuth := ctx.Get("Authorization")

		var token string
		if hasAuthorizationHeader(headerAuth) {
			extracted, ok := extractBearerToken(headerAuth)
			if !ok {
				return unauthorizedError()
			}
			token = extracted
		} else if cookieToken := ctx.Cookies(AccessTokenCookieName); cookieToken != "" {
			token = cookieToken
		} else {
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
