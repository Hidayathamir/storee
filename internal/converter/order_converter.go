package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

func EntityOrderItemToDtoOrderItemResponse(item entity.OrderItem, res *dto.OrderItemResponse) {
	res.ID = item.ID
	res.SellerID = item.SellerID
	res.OrderID = item.OrderID
	res.VariantID = item.VariantID
	res.ProductID = item.ProductID
	res.ProductName = item.ProductName
	res.ImageURL = item.ImageURL
	res.VariantSKU = item.VariantSKU
	res.UnitPrice = item.UnitPrice
	res.Quantity = item.Quantity
	res.FlashSalePrice = item.FlashSalePrice
	res.RegularQuantity = item.RegularQuantity
	res.FlashQuantity = item.FlashQuantity
	res.Subtotal = item.UnitPrice * item.Quantity
	if item.FlashSalePrice != nil {
		res.Subtotal = item.UnitPrice*item.RegularQuantity + *item.FlashSalePrice*item.FlashQuantity
	}
	res.Options = orderItemOptions(item.Options)
	res.CreatedAt = item.CreatedAt
	res.UpdatedAt = item.UpdatedAt
}

func EntityOrderToDtoOrderResponse(order entity.Order, res *dto.OrderResponse) {
	res.ID = order.ID
	res.SellerID = order.SellerID
	if order.Seller != nil {
		res.Seller = &dto.SellerProfile{ID: order.Seller.ID, Username: order.Seller.Username, Name: order.Seller.Name, AvatarURL: order.Seller.AvatarURL}
	}
	if order.Checkout != nil {
		res.Checkout = orderCheckout(*order.Checkout)
	}
	if order.DeliveryAddress != nil {
		address := dto.DeliveryAddress(*order.DeliveryAddress)
		res.DeliveryAddress = &address
	}
	res.SellerAmount = order.SellerAmount
	res.ShippingCost = order.ShippingCost
	res.ShippingCourier = order.ShippingCourier
	res.ShippingService = order.ShippingService
	if order.Refund != nil {
		res.Refund = &dto.RefundResponse{Amount: order.Refund.Amount, Reason: order.Refund.Reason, CreatedAt: order.Refund.CreatedAt}
	}
	if order.Return != nil {
		res.Return = &dto.ReturnResponse{}
		EntityOrderReturnToDtoReturnResponse(*order.Return, res.Return)
	}
	res.UserID = order.UserID
	res.AddressID = order.AddressID
	res.Status = order.Status
	res.Total = order.Total
	res.Subtotal = order.Subtotal
	if res.Subtotal == 0 && order.DiscountAmount == 0 {
		res.Subtotal = order.Total - order.ShippingCost
	}
	res.VoucherID = order.VoucherID
	res.VoucherCode = order.VoucherCode
	res.BundleDiscount = order.BundleDiscount
	res.DiscountAmount = order.DiscountAmount
	res.ShippingVoucherCode = order.ShippingVoucherCode
	res.ShippingDiscount = order.ShippingDiscount
	res.ExpiresAt = order.ExpiresAt
	res.Items = make([]dto.OrderItemResponse, 0, len(order.Items))
	for _, item := range order.Items {
		itemRes := dto.OrderItemResponse{}
		EntityOrderItemToDtoOrderItemResponse(item, &itemRes)
		res.Items = append(res.Items, itemRes)
	}
	res.CreatedAt = order.CreatedAt
	res.UpdatedAt = order.UpdatedAt
}

func EntityOrderReturnToDtoReturnResponse(ret entity.OrderReturn, res *dto.ReturnResponse) {
	res.OrderID = ret.OrderID
	res.Reason = ret.Reason
	res.Detail = ret.Detail
	res.SellerNote = ret.SellerNote
	res.AdminNote = ret.AdminNote
	res.Decision = ret.Decision
	res.PhotoIDs = make([]int64, 0, len(ret.Photos))
	for _, photo := range ret.Photos {
		res.PhotoIDs = append(res.PhotoIDs, photo.ID)
	}
	res.CreatedAt = ret.CreatedAt
}

func orderCheckout(checkout entity.Checkout) *dto.OrderCheckout {
	ids := make([]int64, 0, len(checkout.Orders))
	for _, order := range checkout.Orders {
		ids = append(ids, order.ID)
	}
	return &dto.OrderCheckout{ID: checkout.ID, Total: checkout.Total, OrderIDs: ids}
}

func EntityCheckoutToDtoCheckoutResponse(checkout entity.Checkout, res *dto.CheckoutResponse) {
	res.ID = checkout.ID
	res.Total = checkout.Total
	res.Orders = make([]dto.OrderResponse, 0, len(checkout.Orders))
	for _, order := range checkout.Orders {
		orderRes := dto.OrderResponse{}
		EntityOrderToDtoOrderResponse(order, &orderRes)
		orderRes.Checkout = orderCheckout(checkout)
		res.Orders = append(res.Orders, orderRes)
		res.Subtotal += order.Subtotal
		res.BundleDiscount += order.BundleDiscount
		res.DiscountAmount += order.DiscountAmount
		res.ShippingCost += order.ShippingCost
		res.ShippingDiscount += order.ShippingDiscount
		res.ExpiresAt = order.ExpiresAt
		if order.VoucherCode != "" {
			res.VoucherCode = order.VoucherCode
		}
		if order.ShippingVoucherCode != "" {
			res.ShippingVoucherCode = order.ShippingVoucherCode
		}
	}
}

func orderItemOptions(options []entity.OrderItemOption) []dto.VariantOption {
	out := make([]dto.VariantOption, 0, len(options))
	for _, option := range options {
		out = append(out, dto.VariantOption{Name: option.OptionName, Value: option.OptionValue})
	}
	return out
}
