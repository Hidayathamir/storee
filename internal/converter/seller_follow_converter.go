package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

func EntitySellerFollowToDtoSellerFollowResponse(follow entity.SellerFollow, res *dto.SellerFollowResponse) {
	res.ID = follow.ID
	res.FollowerID = follow.FollowerID
	res.FollowingID = follow.FollowingID
	res.CreatedAt = follow.CreatedAt
	res.UpdatedAt = follow.UpdatedAt
}

func EntityUserToDtoSellerPublicUserResponse(user entity.User, res *dto.SellerPublicUserResponse) {
	res.ID = user.ID
	res.Username = user.Username
	res.Name = user.Name
	res.AvatarURL = user.AvatarURL
	res.Bio = user.Bio
	res.CreatedAt = user.CreatedAt
	res.UpdatedAt = user.UpdatedAt
}
