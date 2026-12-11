package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

func EntityOrderItemToDtoOrderItemResponse(item entity.OrderItem, res *dto.OrderItemResponse) {
	res.ID = item.ID
	res.OrderID = item.OrderID
	res.VariantID = item.VariantID
	res.ProductID = item.ProductID
	res.ProductName = item.ProductName
	res.VariantSKU = item.VariantSKU
	res.UnitPrice = item.UnitPrice
	res.Quantity = item.Quantity
	res.FlashSalePrice = item.FlashSalePrice
	res.RegularQuantity = item.RegularQuantity
	res.FlashQuantity = item.FlashQuantity
	// The reason subtotal recomputes from the split quantities is because an order placed before flash sales carries no split, so the legacy quantity times unit price must still price it.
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
	res.UserID = order.UserID
	res.AddressID = order.AddressID
	res.Status = order.Status
	res.Total = order.Total
	// The reason a zero stored subtotal falls back to the total is because orders placed before vouchers existed carry no subtotal row value, so their subtotal equals their total.
	res.Subtotal = order.Subtotal
	if res.Subtotal == 0 && order.DiscountAmount == 0 {
		res.Subtotal = order.Total
	}
	res.VoucherID = order.VoucherID
	res.VoucherCode = order.VoucherCode
	res.DiscountAmount = order.DiscountAmount
	res.Items = make([]dto.OrderItemResponse, 0, len(order.Items))
	for _, item := range order.Items {
		itemRes := dto.OrderItemResponse{}
		EntityOrderItemToDtoOrderItemResponse(item, &itemRes)
		res.Items = append(res.Items, itemRes)
	}
	res.CreatedAt = order.CreatedAt
	res.UpdatedAt = order.UpdatedAt
}

func orderItemOptions(options []entity.OrderItemOption) []dto.VariantOption {
	out := make([]dto.VariantOption, 0, len(options))
	for _, option := range options {
		out = append(out, dto.VariantOption{Name: option.OptionName, Value: option.OptionValue})
	}
	return out
}
