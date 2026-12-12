package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

func DtoAddCartItemRequestToEntityCartItem(req dto.AddCartItemRequest, quantity int64, cartID int64, item *entity.CartItem) {
	item.CartID = cartID
	item.VariantID = req.VariantID
	item.Quantity = quantity
}

func EntityCartItemToDtoCartItemResponse(item entity.CartItem, res *dto.CartItemResponse) {
	res.ID = item.ID
	res.CartID = item.CartID
	res.VariantID = item.VariantID
	res.Quantity = item.Quantity
	res.Options = []dto.VariantOption{}
	if item.Variant != nil {
		res.VariantSKU = item.Variant.SKU
		res.Price = item.Variant.Price
		res.FlashSalePrice = item.Variant.FlashSalePriceVal
		if item.Variant.FlashSaleAvailable != nil {
			res.FlashAvailable = *item.Variant.FlashSaleAvailable
		}
		res.Stock = item.Variant.Stock
		res.Options = variantOptions(item.Variant.Options)
		if item.Variant.Product != nil {
			res.ProductID = item.Variant.Product.ID
			res.ProductName = item.Variant.Product.Name
			if len(item.Variant.Product.Images) > 0 {
				res.ImageURL = item.Variant.Product.Images[0].ImageURL
			}
		}
	}
	res.Subtotal = CartItemSubtotal(item)
	res.CreatedAt = item.CreatedAt
	res.UpdatedAt = item.UpdatedAt
}

func CartItemSubtotal(item entity.CartItem) int64 {
	if item.Variant == nil {
		return 0
	}
	flashQty := int64(0)
	if item.Variant.FlashSalePriceVal != nil && item.Variant.FlashSaleAvailable != nil {
		flashQty = item.Quantity
		if *item.Variant.FlashSaleAvailable < flashQty {
			flashQty = *item.Variant.FlashSaleAvailable
		}
		if flashQty < 0 {
			flashQty = 0
		}
	}
	regularQty := item.Quantity - flashQty
	row := item.Variant.Price * regularQty
	if item.Variant.FlashSalePriceVal != nil {
		row += *item.Variant.FlashSalePriceVal * flashQty
	}
	return row
}

func EntityCartToDtoCartResponse(cart entity.Cart, itemList entity.CartItemList, res *dto.CartResponse) {
	res.ID = cart.ID
	res.UserID = cart.UserID
	res.Items = make([]dto.CartItemResponse, 0, len(itemList))
	res.Total = 0
	for _, item := range itemList {
		if item.Variant == nil {
			continue
		}
		itemRes := dto.CartItemResponse{}
		EntityCartItemToDtoCartItemResponse(item, &itemRes)
		res.Total += itemRes.Subtotal
		res.Items = append(res.Items, itemRes)
	}
	res.CreatedAt = cart.CreatedAt
	res.UpdatedAt = cart.UpdatedAt
}
