package orderusecase

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

// The reason Create locks the cart and every variant row before writing
// anything is because a checkout must either place one order with all
// stock checks passing or write nothing, so a shortage on any item
// rolls the cart, stock, and order writes back together.
func (u *OrderUsecaseImpl) Create(ctx context.Context, req dto.CreateOrderRequest) (dto.OrderResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.OrderResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
	}

	address := entity.Address{}
	if err := u.AddressRepository.FindByID(ctx, u.DB, &address, req.AddressID, req.UserID); err != nil {
		return dto.OrderResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
	}

	order := entity.Order{}
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		cart := entity.Cart{}
		if err := u.CartRepository.FindByUserIDForUpdate(ctx, tx, &cart, req.UserID); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				err = errkit.SetMessage(errkit.SetCode(errors.New("cart is empty"), http.StatusBadRequest), "cart is empty")
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
		}

		itemList := entity.CartItemList{}
		if err := u.CartRepository.FindItemsByCartID(ctx, tx, &itemList, cart.ID); err != nil {
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
		}
		if len(itemList) == 0 {
			err := errkit.SetMessage(errkit.SetCode(errors.New("cart is empty"), http.StatusBadRequest), "cart is empty")
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
		}

		orderItems := make(entity.OrderItemList, 0, len(itemList))
		var subtotal int64
		flashRedeems := make([]flashRedeem, 0, len(itemList))
		for _, item := range itemList {
			variant := entity.ProductVariant{}
			if err := u.ProductVariantRepository.FindByIDForUpdate(ctx, tx, &variant, item.VariantID); err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					err := errkit.SetMessage(errkit.SetCode(errors.New("cart item unavailable"), http.StatusConflict), "cart item unavailable")
					return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
				}
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
			if item.Quantity > variant.Stock {
				err := errkit.SetMessage(errkit.SetCode(errors.New("insufficient stock"), http.StatusConflict), "insufficient stock")
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
			product := entity.Product{}
			if err := u.ProductRepository.FindByIDForUpdate(ctx, tx, &product, variant.ProductID); err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					err := errkit.SetMessage(errkit.SetCode(errors.New("cart item unavailable"), http.StatusConflict), "cart item unavailable")
					return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
				}
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
			// The reason the promo link is attached inside the checkout transaction is because the
			// regular and flash split must be priced from the locked variant row, never from a
			// stale unlocked read taken before the locks.
			locked := entity.ProductVariantList{variant}
			if err := u.FlashSaleRepository.AttachActiveForVariantsForUpdate(ctx, tx, &locked, time.Now()); err != nil {
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
			variant = locked[0]
			oi, rowSubtotal, redeem, rerr := splitOrderItem(item, variant, product, "orderusecase.(*OrderUsecaseImpl).Create")
			if rerr != nil {
				return rerr
			}
			orderItems = append(orderItems, oi)
			if redeem.linkID > 0 {
				flashRedeems = append(flashRedeems, redeem)
			}
			if rowSubtotal > 0 && subtotal > 0 && (subtotal+rowSubtotal) < subtotal {
				err := errkit.SetMessage(errkit.SetCode(errors.New("order total overflow"), http.StatusBadRequest), "order total overflow")
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
			subtotal += rowSubtotal
		}

		discount := int64(0)
		voucherCode := strings.TrimSpace(req.VoucherCode)
		if voucherCode != "" {
			voucher := entity.Voucher{}
			if err := u.VoucherRepository.FindByCodeForUpdate(ctx, tx, &voucher, voucherCode); err != nil {
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
			now := time.Now()
			if !voucher.ExpiresAt.After(now) {
				err := errkit.SetMessage(errkit.SetCode(errors.New("voucher expired"), http.StatusBadRequest), "voucher expired")
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
			if voucher.UsageLimit > 0 && voucher.UsedCount >= voucher.UsageLimit {
				err := errkit.SetMessage(errkit.SetCode(errors.New("voucher exhausted"), http.StatusConflict), "voucher exhausted")
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
			if subtotal < voucher.MinSpend {
				err := errkit.SetMessage(errkit.SetCode(errors.New("voucher minimum spend not met"), http.StatusBadRequest), "voucher minimum spend not met")
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
			discount = voucherDiscount(voucher.DiscountType, voucher.DiscountValue, subtotal)
			if err := u.VoucherRepository.Redeem(ctx, tx, &voucher, now); err != nil {
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
			voucherID := voucher.ID
			order.VoucherID = &voucherID
			order.VoucherCode = voucher.Code
			order.DiscountAmount = discount
		}
		total := subtotal - discount

		order.UserID = req.UserID
		order.AddressID = req.AddressID
		order.Status = entity.OrderStatusPendingPayment
		order.Subtotal = subtotal
		order.Total = total
		if err := u.OrderRepository.Create(ctx, tx, &order); err != nil {
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
		}

		for i := range orderItems {
			orderItems[i].OrderID = order.ID
		}
		if err := u.OrderRepository.CreateItems(ctx, tx, &orderItems); err != nil {
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
		}

		optionList := entity.OrderItemOptionList{}
		for _, item := range orderItems {
			for _, option := range item.Options {
				option.OrderItemID = item.ID
				optionList = append(optionList, option)
			}
		}
		if err := u.OrderRepository.CreateItemOptions(ctx, tx, &optionList); err != nil {
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
		}

		for _, item := range itemList {
			if err := u.ProductVariantRepository.DecrementStock(ctx, tx, item.VariantID, item.Quantity); err != nil {
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
		}

		for _, redeem := range flashRedeems {
			if err := u.FlashSaleRepository.RedeemFlash(ctx, tx, redeem.linkID, redeem.quantity); err != nil {
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
		}

		if err := u.CartRepository.ClearItemsByCartID(ctx, tx, &itemList); err != nil {
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
		}

		order.Items = orderItems
		return nil
	})
	if err != nil {
		return dto.OrderResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
	}

	res := dto.OrderResponse{}
	converter.EntityOrderToDtoOrderResponse(order, &res)
	return res, nil
}

func (u *OrderUsecaseImpl) GetByID(ctx context.Context, req dto.GetOrderRequest) (dto.OrderResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.OrderResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).GetByID")
	}

	order := entity.Order{}
	if err := u.OrderRepository.FindByID(ctx, u.DB, &order, req.ID, req.UserID); err != nil {
		return dto.OrderResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).GetByID")
	}

	res := dto.OrderResponse{}
	converter.EntityOrderToDtoOrderResponse(order, &res)
	return res, nil
}

func (u *OrderUsecaseImpl) List(ctx context.Context, req dto.ListOrdersRequest) (dto.ListOrdersResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ListOrdersResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).List")
	}

	cursor, hasCursor, derr := pagination.Decode(req.Cursor)
	if derr != nil {
		derr = errkit.SetCode(derr, http.StatusBadRequest)
		return dto.ListOrdersResponse{}, errkit.AddFuncName(derr, "orderusecase.(*OrderUsecaseImpl).List")
	}

	limit := req.Limit
	if limit <= 0 {
		limit = defaultListLimit
	}
	if limit > maxListLimit {
		limit = maxListLimit
	}

	orderList := entity.OrderList{}
	err = u.OrderRepository.FindPageByUserID(ctx, u.DB, &orderList, req.UserID, cursor, hasCursor, limit+1)
	if err != nil {
		return dto.ListOrdersResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).List")
	}

	hasMore := len(orderList) > limit
	if hasMore {
		orderList = orderList[:limit]
	}

	items := make([]dto.OrderResponse, 0, len(orderList))
	for _, order := range orderList {
		res := dto.OrderResponse{}
		converter.EntityOrderToDtoOrderResponse(order, &res)
		items = append(items, res)
	}

	nextCursor := ""
	if hasMore && len(orderList) > 0 {
		last := orderList[len(orderList)-1]
		nextCursor = pagination.Encode(pagination.Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}

	return dto.ListOrdersResponse{Items: items, NextCursor: nextCursor, HasMore: hasMore}, nil
}

// The reason snapshotOrderItem copies only the locked variant and
// product rows is because a past order must keep the name, options,
// and price the buyer saw at checkout, so an unlocked read could mix
// a new price with stale options when an edit lands mid-checkout.
func snapshotOrderItem(item entity.CartItem, variant entity.ProductVariant, product entity.Product) entity.OrderItem {
	options := make([]entity.OrderItemOption, 0, len(variant.Options))
	for _, option := range variant.Options {
		options = append(options, entity.OrderItemOption{OptionName: option.OptionName, OptionValue: option.OptionValue})
	}
	return entity.OrderItem{
		VariantID:   variant.ID,
		ProductID:   product.ID,
		ProductName: product.Name,
		VariantSKU:  variant.SKU,
		UnitPrice:   variant.Price,
		Quantity:    item.Quantity,
		Options:     options,
	}
}

// The reason splitOrderItem prices flash units first and spills the rest to
// regular price is because the promo pool is shared capped stock, so a buyer
// gets at most the remaining promo units at promo price and the remainder at
// the regular variant price.
func splitOrderItem(item entity.CartItem, variant entity.ProductVariant, product entity.Product, caller string) (entity.OrderItem, int64, flashRedeem, error) {
	flashQty := int64(0)
	if variant.FlashSaleLinkID != nil && variant.FlashSaleAvailable != nil && variant.FlashSalePriceVal != nil {
		flashQty = item.Quantity
		if *variant.FlashSaleAvailable < flashQty {
			flashQty = *variant.FlashSaleAvailable
		}
		if flashQty < 0 {
			flashQty = 0
		}
	}
	regularQty := item.Quantity - flashQty
	rowSubtotal := variant.Price * regularQty
	if variant.FlashSalePriceVal != nil {
		rowSubtotal += *variant.FlashSalePriceVal * flashQty
	}
	if variant.Price > 0 && variant.Price*regularQty/variant.Price != regularQty {
		err := errkit.SetMessage(errkit.SetCode(errors.New("order total overflow"), http.StatusBadRequest), "order total overflow")
		return entity.OrderItem{}, 0, flashRedeem{}, errkit.AddFuncName(err, caller)
	}
	if variant.FlashSalePriceVal != nil && multipliedOverflows(*variant.FlashSalePriceVal, flashQty) {
		err := errkit.SetMessage(errkit.SetCode(errors.New("order total overflow"), http.StatusBadRequest), "order total overflow")
		return entity.OrderItem{}, 0, flashRedeem{}, errkit.AddFuncName(err, caller)
	}
	if rowSubtotal < 0 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("order total overflow"), http.StatusBadRequest), "order total overflow")
		return entity.OrderItem{}, 0, flashRedeem{}, errkit.AddFuncName(err, caller)
	}
	oi := snapshotOrderItem(item, variant, product)
	oi.RegularQuantity = regularQty
	oi.FlashQuantity = flashQty
	if variant.FlashSalePriceVal != nil {
		oi.FlashSalePrice = variant.FlashSalePriceVal
	}
	redeem := flashRedeem{}
	if flashQty > 0 && variant.FlashSaleLinkID != nil {
		redeem = flashRedeem{linkID: *variant.FlashSaleLinkID, quantity: flashQty}
	}
	return oi, rowSubtotal, redeem, nil
}

type flashRedeem struct {
	linkID   int64
	quantity int64
}

// The reason the percent discount truncates toward zero is because money is stored in integer minor
// units, so a fractional remainder must never round the discount up past the subtotal.
func voucherDiscount(discountType string, discountValue int64, subtotal int64) int64 {
	var discount int64
	if discountType == entity.VoucherDiscountPercent {
		discount = subtotal * discountValue / 100
	} else {
		discount = discountValue
	}
	if discount > subtotal {
		discount = subtotal
	}
	if discount < 0 {
		discount = 0
	}
	return discount
}

// The reason overflow is checked by division after the fact is because Go has no checked multiply, and a wrapped product must fail loudly instead of pricing an order near zero.
func multipliedOverflows(a int64, b int64) bool {
	if a == 0 || b == 0 {
		return false
	}
	return a*b/a != b
}
