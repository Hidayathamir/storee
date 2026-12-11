package cartusecase

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

func (u *CartUsecaseImpl) AddItem(ctx context.Context, req dto.AddCartItemRequest) (dto.CartItemResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.CartItemResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).AddItem")
	}

	quantity := req.Quantity
	if quantity == 0 {
		quantity = 1
	}

	item := entity.CartItem{}
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		cart := entity.Cart{}
		if err := u.CartRepository.FindOrCreateByUserID(ctx, tx, &cart, req.UserID); err != nil {
			return errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).AddItem")
		}

		variant := entity.ProductVariant{}
		if err := u.ProductVariantRepository.FindByIDForUpdate(ctx, tx, &variant, req.VariantID); err != nil {
			return errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).AddItem")
		}
		// The reason the stock check reads the locked live variant row is
		// because a cart must never hold more units than the seller can
		// fulfil, so an out-of-stock variant is rejected instead of
		// queued silently on both the create and merge paths.
		if quantity > variant.Stock {
			err := errkit.SetMessage(errkit.SetCode(errors.New("insufficient stock"), http.StatusConflict), "insufficient stock")
			return errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).AddItem")
		}

		existing := entity.CartItem{}
		err := u.CartRepository.FindItemByCartAndVariant(ctx, tx, &existing, cart.ID, req.VariantID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				converter.DtoAddCartItemRequestToEntityCartItem(req, quantity, cart.ID, &item)
				if err := u.CartRepository.UpsertItem(ctx, tx, &item); err != nil {
					return errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).AddItem")
				}
				if err := u.CartRepository.FindItemByCartAndVariant(ctx, tx, &item, cart.ID, req.VariantID); err != nil {
					return errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).AddItem")
				}
				if item.Quantity > variant.Stock {
					err := errkit.SetMessage(errkit.SetCode(errors.New("insufficient stock"), http.StatusConflict), "insufficient stock")
					return errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).AddItem")
				}
				return nil
			}
			return errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).AddItem")
		}

		if existing.Quantity+quantity > variant.Stock {
			err := errkit.SetMessage(errkit.SetCode(errors.New("insufficient stock"), http.StatusConflict), "insufficient stock")
			return errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).AddItem")
		}

		existing.Quantity += quantity
		if err := u.CartRepository.UpdateItem(ctx, tx, &existing); err != nil {
			return errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).AddItem")
		}
		item = existing
		return nil
	})
	if err != nil {
		return dto.CartItemResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).AddItem")
	}

	itemList := entity.CartItemList{item}
	if err := u.CartRepository.AttachLiveData(ctx, u.DB, &itemList); err != nil {
		return dto.CartItemResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).AddItem")
	}

	res := dto.CartItemResponse{}
	converter.EntityCartItemToDtoCartItemResponse(itemList[0], &res)
	return res, nil
}

func (u *CartUsecaseImpl) UpdateItem(ctx context.Context, req dto.UpdateCartItemRequest) (dto.CartItemResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.CartItemResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).UpdateItem")
	}

	item := entity.CartItem{}
	err = u.CartRepository.FindItemByID(ctx, u.DB, &item, req.ID, req.UserID)
	if err != nil {
		return dto.CartItemResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).UpdateItem")
	}

	variant := entity.ProductVariant{}
	if err := u.ProductVariantRepository.FindByID(ctx, u.DB, &variant, item.VariantID); err != nil {
		return dto.CartItemResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).UpdateItem")
	}
	if req.Quantity > variant.Stock {
		err := errkit.SetMessage(errkit.SetCode(errors.New("insufficient stock"), http.StatusConflict), "insufficient stock")
		return dto.CartItemResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).UpdateItem")
	}

	item.Quantity = req.Quantity
	if err := u.CartRepository.UpdateItem(ctx, u.DB, &item); err != nil {
		return dto.CartItemResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).UpdateItem")
	}

	itemList := entity.CartItemList{item}
	if err := u.CartRepository.AttachLiveData(ctx, u.DB, &itemList); err != nil {
		return dto.CartItemResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).UpdateItem")
	}

	res := dto.CartItemResponse{}
	converter.EntityCartItemToDtoCartItemResponse(itemList[0], &res)
	return res, nil
}

func (u *CartUsecaseImpl) DeleteItem(ctx context.Context, req dto.DeleteCartItemRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).DeleteItem")
	}

	item := entity.CartItem{}
	err = u.CartRepository.FindItemByID(ctx, u.DB, &item, req.ID, req.UserID)
	if err != nil {
		return errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).DeleteItem")
	}

	if err := u.CartRepository.DeleteItem(ctx, u.DB, &item); err != nil {
		return errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).DeleteItem")
	}
	return nil
}

func (u *CartUsecaseImpl) GetCart(ctx context.Context, req dto.GetCartRequest) (dto.CartResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.CartResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).GetCart")
	}

	cart := entity.Cart{}
	err = u.CartRepository.FindByUserID(ctx, u.DB, &cart, req.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return dto.CartResponse{UserID: req.UserID, Items: []dto.CartItemResponse{}}, nil
		}
		return dto.CartResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).GetCart")
	}

	itemList := entity.CartItemList{}
	if err := u.CartRepository.FindItemsByCartID(ctx, u.DB, &itemList, cart.ID); err != nil {
		return dto.CartResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).GetCart")
	}
	if err := u.CartRepository.AttachLiveData(ctx, u.DB, &itemList); err != nil {
		return dto.CartResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).GetCart")
	}

	res := dto.CartResponse{}
	converter.EntityCartToDtoCartResponse(cart, itemList, &res)
	return res, nil
}
