package userusecase

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

func (u *UserUsecaseImpl) Follow(ctx context.Context, req dto.FollowUserRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Follow")
	}

	userAuth := ctxuserauth.Get(ctx)

	// FollowUserRequest carries no validate tags, so the guard against a zero or
	// negative target has to be explicit or it reaches the foreign key as a 500.
	if req.FollowingID <= 0 {
		err := errors.New("following id is required")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Follow")
	}
	if req.FollowingID == userAuth.ID {
		err := errors.New("cannot follow yourself")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Follow")
	}

	// Load the target so an unknown user is a 404 instead of an unmasked 500
	// raised by the foreign key.
	followingUser := entity.User{}
	err = u.UserRepository.FindByID(ctx, u.DB, &followingUser, req.FollowingID)
	if err != nil {
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Follow")
	}

	follow := entity.Follow{}
	converter.DtoFollowUserRequestToEntityFollow(ctx, req, &follow)

	event := dto.UserFollowedEvent{}
	converter.EntityFollowToDtoUserFollowedEvent(follow, &event)

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		err := u.FollowRepository.Create(ctx, tx, &follow)
		if errors.Is(err, repository.ErrAlreadyExists) {
			// Already following: nothing was inserted, so publishing the counter
			// event would inflate the stats a second time for one edge.
			return nil
		}
		if err != nil {
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Follow")
		}

		err = u.UserProducer.SendUserFollowed(ctx, tx, &event)
		if err != nil {
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Follow")
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}
