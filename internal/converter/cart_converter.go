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
	// The reason reads join the live variant and product rows is because a
	// cart must show current price, stock, and image instead of a stale
	// snapshot taken when the item was added.
	if item.Variant != nil {
		res.VariantSKU = item.Variant.SKU
		res.Price = item.Variant.Price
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
	res.Subtotal = res.Price * item.Quantity
	res.CreatedAt = item.CreatedAt
	res.UpdatedAt = item.UpdatedAt
}

func EntityCartToDtoCartResponse(cart entity.Cart, itemList entity.CartItemList, res *dto.CartResponse) {
	res.ID = cart.ID
	res.UserID = cart.UserID
	res.Items = make([]dto.CartItemResponse, 0, len(itemList))
	res.Total = 0
	for _, item := range itemList {
		// The reason items without a live variant are skipped is because a
		// soft-deleted variant has no price or stock to sell, so listing
		// it at zero would silently understate the cart total.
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
