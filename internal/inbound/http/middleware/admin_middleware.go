package middleware

import (
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/gofiber/fiber/v2"
)

// NewAdmin lets only platform admins pass. It must run after NewAuth.
func NewAdmin() fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		if !ctxuserauth.Actor(ctx.UserContext()).IsAdmin {
			err := errkit.SetMessage(errkit.SetCode(errors.New("admin access required"), http.StatusForbidden), "admin access required")
			return errkit.AddFuncName(err, "middleware.NewAdmin")
		}
		return ctx.Next()
	}
}
