package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

func EntityWishlistItemToDtoWishlistItemResponse(item entity.WishlistItem, res *dto.WishlistItemResponse) {
	res.ID = item.ID
	res.UserID = item.UserID
	res.ProductID = item.ProductID
	res.CreatedAt = item.CreatedAt
	res.UpdatedAt = item.UpdatedAt
}
