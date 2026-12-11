package middleware

import (
	"strings"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/gofiber/fiber/v2"
)

func NewOptionalAuth(userUserCase userusecase.UserUsecase) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		headerAuth := strings.TrimSpace(ctx.Get("Authorization"))
		if headerAuth == "" {
			return ctx.Next()
		}

		var token string
		parts := strings.Fields(headerAuth)
		switch {
		case len(parts) == 1:
			token = parts[0]
		case len(parts) == 2 && strings.EqualFold(parts[0], "Bearer"):
			token = parts[1]
		default:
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
