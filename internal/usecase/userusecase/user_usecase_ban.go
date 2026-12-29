package userusecase

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

const (
	defaultBannedLimit = 30
	maxBannedLimit     = 100
)

// Ban signs the user out, refuses the next login and hides the products of the user.
// The order expiry worker then ends the open orders of the shop.
func (u *UserUsecaseImpl) Ban(ctx context.Context, req dto.BanUserRequest) error {
	req.Reason = strings.TrimSpace(req.Reason)
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Ban")
	}

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		user := entity.User{}
		if err := u.UserRepository.FindByIDForUpdate(ctx, tx, &user, req.UserID); err != nil {
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Ban")
		}
		if user.IsAdmin {
			err := errkit.SetMessage(errkit.SetCode(errors.New("user is an admin"), http.StatusForbidden), "you cannot ban an admin")
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Ban")
		}
		if user.BannedAt != nil {
			err := errkit.SetMessage(errkit.SetCode(errors.New("user is already banned"), http.StatusConflict), "this user is already banned")
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Ban")
		}
		user.BannedAt = new(time.Now())
		user.BanReason = req.Reason
		user.BannedBy = &req.AdminID
		// The reason the token version changes is because Verify then refuses all tokens of the user.
		user.TokenVersion++
		user.UpdateFields = []string{column.BannedAt.Str(), column.BanReason.Str(), column.BannedBy.Str(), column.TokenVersion.Str()}
		if err := u.UserRepository.Update(ctx, tx, &user); err != nil {
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Ban")
		}
		if err := u.moveProducts(ctx, tx, user.ID, entity.ProductStatusActive, entity.ProductStatusBanned); err != nil {
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Ban")
		}
		return nil
	})
	if err != nil {
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Ban")
	}

	logkit.LogIfErr(u.UserCache.Delete(ctx, req.UserID))
	return nil
}

// Unban lets the user log in again and shows the hidden products. It changes nothing
// when the user is not banned.
func (u *UserUsecaseImpl) Unban(ctx context.Context, req dto.UnbanUserRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Unban")
	}

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		user := entity.User{}
		if err := u.UserRepository.FindByIDForUpdate(ctx, tx, &user, req.UserID); err != nil {
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Unban")
		}
		if user.BannedAt == nil {
			return nil
		}
		user.BannedAt, user.BanReason, user.BannedBy = nil, "", nil
		user.UpdateFields = []string{column.BannedAt.Str(), column.BanReason.Str(), column.BannedBy.Str()}
		if err := u.UserRepository.Update(ctx, tx, &user); err != nil {
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Unban")
		}
		if err := u.moveProducts(ctx, tx, user.ID, entity.ProductStatusBanned, entity.ProductStatusActive); err != nil {
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Unban")
		}
		return nil
	})
	if err != nil {
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Unban")
	}
	return nil
}

func (u *UserUsecaseImpl) ListBanned(ctx context.Context, req dto.ListBannedUsersRequest) (dto.ListBannedUsersResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ListBannedUsersResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).ListBanned")
	}

	limit := req.Limit
	if limit == 0 {
		limit = defaultBannedLimit
	}
	limit = min(limit, maxBannedLimit)
	users := entity.UserList{}
	err = u.UserRepository.FindBanned(ctx, u.DB, &users, req.BeforeID, limit+1)
	if err != nil {
		return dto.ListBannedUsersResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).ListBanned")
	}
	res := dto.ListBannedUsersResponse{HasMore: len(users) > limit}
	if res.HasMore {
		users = users[:limit]
	}
	res.Items = make([]dto.BannedUserResponse, len(users))
	for i, user := range users {
		converter.EntityUserToDtoBannedUserResponse(user, &res.Items[i])
	}
	return res, nil
}

func (u *UserUsecaseImpl) moveProducts(ctx context.Context, tx *gorm.DB, sellerID int64, from string, to string) error {
	var ids []int64
	if err := u.ProductRepository.ChangeStatusOfSeller(ctx, tx, &ids, sellerID, from, to); err != nil {
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).moveProducts")
	}
	for _, id := range ids {
		if err := u.ProductChangedProducer.SendProductChanged(ctx, tx, &dto.ProductChangedEvent{ProductID: id}); err != nil {
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).moveProducts")
		}
	}
	return nil
}
