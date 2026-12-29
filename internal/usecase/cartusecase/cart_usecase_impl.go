package cartusecase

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
		live := entity.CartItemList{{VariantID: variant.ID}}
		if err := u.CartRepository.AttachLiveData(ctx, tx, &live); err != nil {
			return errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).AddItem")
		}
		if live[0].Variant == nil {
			err := errkit.SetMessage(errkit.SetCode(errors.New("product not found"), http.StatusNotFound), "product not found")
			return errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).AddItem")
		}
		if product := live[0].Variant.Product; product != nil && product.SellerID != nil && *product.SellerID == req.UserID {
			// The reason sellers cannot buy from themselves is because a platform voucher would then pay them its discount.
			err := errkit.SetMessage(errkit.SetCode(errors.New("you cannot buy your own product"), http.StatusConflict), "you cannot buy your own product")
			return errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).AddItem")
		}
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
	if err := u.attachFlash(ctx, &itemList); err != nil {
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
	live := entity.CartItemList{{VariantID: variant.ID}}
	if err := u.CartRepository.AttachLiveData(ctx, u.DB, &live); err != nil {
		return dto.CartItemResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).UpdateItem")
	}
	if live[0].Variant == nil {
		err := errkit.SetMessage(errkit.SetCode(errors.New("product not found"), http.StatusNotFound), "product not found")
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
	if err := u.attachFlash(ctx, &itemList); err != nil {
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
	if err := u.attachFlash(ctx, &itemList); err != nil {
		return dto.CartResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).GetCart")
	}

	res := dto.CartResponse{}
	converter.EntityCartToDtoCartResponse(cart, itemList, &res)
	return res, nil
}

func (u *CartUsecaseImpl) attachFlash(ctx context.Context, itemList *entity.CartItemList) error {
	if len(*itemList) == 0 {
		return nil
	}
	variants := make(entity.ProductVariantList, 0, len(*itemList))
	seen := make(map[int64]struct{}, len(*itemList))
	for _, item := range *itemList {
		if _, ok := seen[item.VariantID]; ok {
			continue
		}
		seen[item.VariantID] = struct{}{}
		variants = append(variants, entity.ProductVariant{ID: item.VariantID})
	}
	if err := u.FlashSaleRepository.AttachActiveForVariants(ctx, u.DB, &variants, time.Now()); err != nil {
		return errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).attachFlash")
	}
	byID := make(map[int64]*entity.ProductVariant, len(variants))
	for i := range variants {
		byID[variants[i].ID] = &variants[i]
	}
	for i := range *itemList {
		if (*itemList)[i].Variant == nil {
			continue
		}
		if promo, ok := byID[(*itemList)[i].VariantID]; ok {
			(*itemList)[i].Variant.FlashSaleLinkID = promo.FlashSaleLinkID
			(*itemList)[i].Variant.FlashSalePriceVal = promo.FlashSalePriceVal
			(*itemList)[i].Variant.FlashSaleAvailable = promo.FlashSaleAvailable
		}
	}
	return nil
}

func (u *CartUsecaseImpl) Preview(ctx context.Context, req dto.CartPreviewRequest) (dto.CartPreviewResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.CartPreviewResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).Preview")
	}

	code := strings.TrimSpace(req.VoucherCode)
	var items entity.CartItemList
	cart := entity.Cart{}
	err = u.CartRepository.FindByUserID(ctx, u.DB, &cart, req.UserID)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return dto.CartPreviewResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).Preview")
		}
	} else {
		if err := u.CartRepository.FindItemsByCartID(ctx, u.DB, &items, cart.ID); err != nil {
			return dto.CartPreviewResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).Preview")
		}
		if err := u.CartRepository.AttachLiveData(ctx, u.DB, &items); err != nil {
			return dto.CartPreviewResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).Preview")
		}
		if err := u.attachFlash(ctx, &items); err != nil {
			return dto.CartPreviewResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).Preview")
		}
	}

	var subtotal int64
	sellerSubtotals := map[int64]int64{}
	for _, item := range items {
		if item.Variant == nil {
			err := errkit.SetMessage(errkit.SetCode(errors.New("cart item unavailable"), http.StatusConflict), "cart item unavailable")
			return dto.CartPreviewResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).Preview")
		}
		if item.Quantity > item.Variant.Stock {
			err := errkit.SetMessage(errkit.SetCode(errors.New("insufficient stock"), http.StatusConflict), "insufficient stock")
			return dto.CartPreviewResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).Preview")
		}
		rowSubtotal, rerr := flashSubtotal(item.Variant.Price, item.Variant.FlashSalePriceVal, item.Variant.FlashSaleAvailable, item.Quantity, "cartusecase.(*CartUsecaseImpl).Preview")
		if rerr != nil {
			return dto.CartPreviewResponse{}, rerr
		}
		if rowSubtotal > 0 && subtotal > 0 && (subtotal+rowSubtotal) < subtotal {
			err := errkit.SetMessage(errkit.SetCode(errors.New("order total overflow"), http.StatusBadRequest), "order total overflow")
			return dto.CartPreviewResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).Preview")
		}
		subtotal += rowSubtotal
		if product := item.Variant.Product; product != nil && product.SellerID != nil {
			sellerSubtotals[*product.SellerID] += rowSubtotal
		}
	}

	discount := int64(0)
	if code != "" {
		voucher := entity.Voucher{}
		if err := u.VoucherRepository.FindByCode(ctx, u.DB, &voucher, code); err != nil {
			return dto.CartPreviewResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).Preview")
		}
		now := time.Now()
		if !voucher.ExpiresAt.After(now) {
			err := errkit.SetMessage(errkit.SetCode(errors.New("voucher expired"), http.StatusBadRequest), "voucher expired")
			return dto.CartPreviewResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).Preview")
		}
		if voucher.UsageLimit > 0 && voucher.UsedCount >= voucher.UsageLimit {
			err := errkit.SetMessage(errkit.SetCode(errors.New("voucher exhausted"), http.StatusConflict), "voucher exhausted")
			return dto.CartPreviewResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).Preview")
		}
		if voucher.PerUserLimit > 0 {
			var used int64
			if err := u.VoucherRepository.CountUserRedemptions(ctx, u.DB, &used, voucher.ID, req.UserID); err != nil {
				return dto.CartPreviewResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).Preview")
			}
			if used >= voucher.PerUserLimit {
				err := errkit.SetMessage(errkit.SetCode(errors.New("voucher already used"), http.StatusConflict), "voucher already used")
				return dto.CartPreviewResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).Preview")
			}
		}
		eligible, ok := voucher.EligibleSubtotal(subtotal, sellerSubtotals)
		if !ok {
			err := errkit.SetMessage(errkit.SetCode(errors.New("voucher is for another shop"), http.StatusBadRequest), "voucher is for another shop")
			return dto.CartPreviewResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).Preview")
		}
		if eligible < voucher.MinSpend {
			err := errkit.SetMessage(errkit.SetCode(errors.New("voucher minimum spend not met"), http.StatusBadRequest), "voucher minimum spend not met")
			return dto.CartPreviewResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).Preview")
		}
		discount = voucherDiscount(voucher.DiscountType, voucher.DiscountValue, eligible)
	}

	quotes, shippingCost, err := u.quoteShipping(ctx, req, items)
	if err != nil {
		return dto.CartPreviewResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).Preview")
	}
	total := subtotal - discount + shippingCost
	if total < 0 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("order total overflow"), http.StatusBadRequest), "order total overflow")
		return dto.CartPreviewResponse{}, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).Preview")
	}

	return dto.CartPreviewResponse{
		Subtotal:       subtotal,
		DiscountAmount: discount,
		ShippingCost:   shippingCost,
		Shipping:       quotes,
		Total:          total,
	}, nil
}

// quoteShipping returns one quote per shop, in the order in which the shops first
// appear, and the sum of their costs.
func (u *CartUsecaseImpl) quoteShipping(ctx context.Context, req dto.CartPreviewRequest, items entity.CartItemList) ([]dto.ShippingQuote, int64, error) {
	quotes := []dto.ShippingQuote{}
	if req.AddressID == 0 {
		return quotes, 0, nil
	}
	address := entity.Address{}
	if err := u.AddressRepository.FindByID(ctx, u.DB, &address, req.AddressID, req.UserID); err != nil {
		return nil, 0, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).quoteShipping")
	}

	quoteOf := map[int64]int{}
	for _, item := range items {
		product := item.Variant.Product
		if product == nil {
			continue
		}
		quote := dto.ShippingQuote{}
		if product.SellerID != nil {
			quote.SellerID = *product.SellerID
		}
		if product.Seller != nil {
			quote.SellerName = product.Seller.Name
		}
		pos, ok := quoteOf[quote.SellerID]
		if !ok {
			pos = len(quotes)
			quoteOf[quote.SellerID] = pos
			quotes = append(quotes, quote)
		}
		quotes[pos].WeightGrams, ok = entity.AddWeight(quotes[pos].WeightGrams, product.WeightGrams, item.Quantity)
		if !ok {
			err := errkit.SetMessage(errkit.SetCode(errors.New("order is too heavy"), http.StatusBadRequest), "order is too heavy")
			return nil, 0, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).quoteShipping")
		}
	}

	var cost int64
	codes := converter.DtoShippingChoicesToCodes(req.Shipping)
	for i := range quotes {
		options := entity.ShippingOptions(address.Province, quotes[i].WeightGrams)
		option, ok := entity.PickShipping(options, codes[quotes[i].SellerID])
		if !ok {
			err := errkit.SetMessage(errkit.SetCode(errors.New("unknown shipping option"), http.StatusBadRequest), "unknown shipping option")
			return nil, 0, errkit.AddFuncName(err, "cartusecase.(*CartUsecaseImpl).quoteShipping")
		}
		quotes[i].Code, quotes[i].Cost = option.Code, option.Cost
		quotes[i].Options = converter.EntityShippingOptionsToDtoShippingOptions(options)
		cost += option.Cost
	}
	return quotes, cost, nil
}

func flashSubtotal(regularPrice int64, flashPrice *int64, flashAvailable *int64, quantity int64, caller string) (int64, error) {
	flashQty := int64(0)
	if flashPrice != nil && flashAvailable != nil {
		flashQty = quantity
		if *flashAvailable < flashQty {
			flashQty = *flashAvailable
		}
		if flashQty < 0 {
			flashQty = 0
		}
	}
	regularQty := quantity - flashQty
	if regularPrice > 0 && regularPrice*regularQty/regularPrice != regularQty {
		err := errkit.SetMessage(errkit.SetCode(errors.New("order total overflow"), http.StatusBadRequest), "order total overflow")
		return 0, errkit.AddFuncName(err, caller)
	}
	row := regularPrice * regularQty
	if flashPrice != nil {
		if multipliedOverflows(*flashPrice, flashQty) {
			err := errkit.SetMessage(errkit.SetCode(errors.New("order total overflow"), http.StatusBadRequest), "order total overflow")
			return 0, errkit.AddFuncName(err, caller)
		}
		row += *flashPrice * flashQty
	}
	if row < 0 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("order total overflow"), http.StatusBadRequest), "order total overflow")
		return 0, errkit.AddFuncName(err, caller)
	}
	return row, nil
}

func voucherDiscount(discountType string, discountValue int64, subtotal int64) int64 {
	var discount int64
	if discountType == entity.VoucherDiscountPercent {
		// The reason the division comes first is because subtotal * discountValue can exceed int64.
		discount = subtotal/100*discountValue + subtotal%100*discountValue/100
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

func multipliedOverflows(a int64, b int64) bool {
	if a == 0 || b == 0 {
		return false
	}
	return a*b/a != b
}
