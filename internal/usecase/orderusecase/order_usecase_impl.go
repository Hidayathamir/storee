package orderusecase

import (
	"context"
	"errors"
	"net/http"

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
		var total int64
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
			orderItems = append(orderItems, snapshotOrderItem(item, variant, product))
			subtotal := variant.Price * item.Quantity
			if variant.Price > 0 && subtotal/variant.Price != item.Quantity {
				err := errkit.SetMessage(errkit.SetCode(errors.New("order total overflow"), http.StatusBadRequest), "order total overflow")
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
			total += subtotal
		}

		order.UserID = req.UserID
		order.AddressID = req.AddressID
		order.Status = entity.OrderStatusPendingPayment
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
