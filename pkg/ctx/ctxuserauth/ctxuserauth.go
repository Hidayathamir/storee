package ctxuserauth

import (
	"context"

	"github.com/Hidayathamir/storee/internal/dto"
)

type userAuthContextKey struct{}

var userAuthKey = userAuthContextKey{}

func Set(ctx context.Context, userAuth *dto.UserAuth) context.Context {
	return context.WithValue(ctx, userAuthKey, userAuth)
}

func Get(ctx context.Context) *dto.UserAuth {
	if val, ok := ctx.Value(userAuthKey).(*dto.UserAuth); ok {
		return val
	}
	return nil
}

// Actor returns who sends the request; a guest is the zero Actor.
func Actor(ctx context.Context) dto.Actor {
	userAuth := Get(ctx)
	if userAuth == nil {
		return dto.Actor{}
	}
	return dto.Actor{UserID: userAuth.ID, IsAdmin: userAuth.IsAdmin}
}
