package middleware

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/gofiber/fiber/v2"
)

// NewOptionalAuth treats a missing or invalid credential as guest, cookie included.
// The reason an invalid cookie stays guest here is because public reads must not break for expired sessions.
func NewOptionalAuth(userUserCase userusecase.UserUsecase) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		headerAuth := ctx.Get("Authorization")

		var token string
		if hasAuthorizationHeader(headerAuth) {
			extracted, ok := extractBearerToken(headerAuth)
			if !ok {
				return ctx.Next()
			}
			token = extracted
		} else if cookieToken := ctx.Cookies(AccessTokenCookieName); cookieToken != "" {
			token = cookieToken
		} else {
			return ctx.Next()
		}

		userAuth, err := userUserCase.Verify(ctx.UserContext(), dto.VerifyUserRequest{Token: token})
		if err != nil {
			return ctx.Next()
		}

		ctx.SetUserContext(ctxuserauth.Set(ctx.UserContext(), &userAuth))
		return ctx.Next()
	}
}
