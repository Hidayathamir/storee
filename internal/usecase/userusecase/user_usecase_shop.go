package userusecase

import (
	"context"
	"net/http"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

// GetShop returns the public page of a shop.
func (u *UserUsecaseImpl) GetShop(ctx context.Context, req dto.GetUserRequest) (dto.ShopResponse, error) {
	if err := validatorkit.Validate.Struct(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ShopResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).GetShop")
	}

	user := entity.User{}
	if err := u.UserRepository.FindByID(ctx, u.DB, &user, req.ID); err != nil {
		return dto.ShopResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).GetShop")
	}
	res := dto.ShopResponse{SellerProfile: dto.SellerProfile{
		ID:       user.ID,
		Username: user.Username,
		Name:     user.Name,
		Banned:   user.BannedAt != nil,
	}}
	if res.Banned {
		return res, nil
	}

	stats := entity.ShopStats{}
	if err := u.UserRepository.FindShopStats(ctx, u.DB, &stats, user.ID); err != nil {
		return dto.ShopResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).GetShop")
	}
	res.AvatarURL = user.AvatarURL
	res.Bio = user.Bio
	res.JoinedAt = &user.CreatedAt
	res.ProductCount = stats.ProductCount
	res.FollowerCount = stats.FollowerCount
	res.ReviewCount = stats.ReviewCount
	res.AverageRating = stats.AverageRating
	return res, nil
}
