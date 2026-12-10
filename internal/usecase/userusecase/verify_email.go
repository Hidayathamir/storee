package userusecase

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

func (u *UserUsecaseImpl) VerifyEmail(ctx context.Context, req dto.VerifyEmailRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).VerifyEmail")
	}

	user := entity.User{}
	err = u.UserRepository.FindByVerificationToken(ctx, u.DB, &user, req.Token)
	if err != nil {
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).VerifyEmail")
	}

	// Idempotent: a second confirm with the same link is a no-op success, even
	// after the TTL has passed — the account is already verified.
	if user.IsEmailVerified() {
		return nil
	}

	if user.VerificationTokenExpiresAt == nil || user.VerificationTokenExpiresAt.Before(time.Now()) {
		err := errors.New("verification link is expired or invalid")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).VerifyEmail")
	}

	now := time.Now()
	user.EmailVerifiedAt = &now
	err = u.UserRepository.Update(ctx, u.DB, &user)
	if err != nil {
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).VerifyEmail")
	}

	// The cached auth view is now stale (it does not carry email state anyway);
	// drop it so the next request reloads the row.
	err = u.UserCache.Delete(ctx, user.ID)
	logkit.LogIfErr(err)

	return nil
}
