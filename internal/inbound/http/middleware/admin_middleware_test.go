package middleware_test

import (
	"net/http/httptest"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/middleware"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
)

func TestAdminMiddleware(t *testing.T) {
	for name, tc := range map[string]struct {
		user *dto.UserAuth
		want int
	}{
		"guest":  {nil, fiber.StatusForbidden},
		"seller": {&dto.UserAuth{ID: 1}, fiber.StatusForbidden},
		"admin":  {&dto.UserAuth{ID: 1, IsAdmin: true}, fiber.StatusOK},
	} {
		t.Run(name, func(t *testing.T) {
			app := fiber.New(fiber.Config{ErrorHandler: func(ctx *fiber.Ctx, err error) error {
				return ctx.SendStatus(errkit.GetHTTPError(err).HTTPCode)
			}})
			app.Get("/", func(ctx *fiber.Ctx) error {
				if tc.user != nil {
					ctx.SetUserContext(ctxuserauth.Set(ctx.UserContext(), tc.user))
				}
				return ctx.Next()
			}, middleware.NewAdmin(), func(ctx *fiber.Ctx) error { return ctx.SendStatus(fiber.StatusOK) })
			res, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/", nil))
			require.NoError(t, err)
			require.NoError(t, res.Body.Close())
			require.Equal(t, tc.want, res.StatusCode)
		})
	}
}
