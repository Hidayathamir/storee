package wishlistusecase

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

func (u *WishlistUsecaseImpl) Add(ctx context.Context, req dto.AddWishlistItemRequest) (dto.WishlistItemResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.WishlistItemResponse{}, errkit.AddFuncName(err, "wishlistusecase.(*WishlistUsecaseImpl).Add")
	}

	product := entity.Product{}
	if err := u.ProductRepository.FindByID(ctx, u.DB, &product, req.ProductID); err != nil {
		return dto.WishlistItemResponse{}, errkit.AddFuncName(err, "wishlistusecase.(*WishlistUsecaseImpl).Add")
	}
	if !visible(product, req.Actor) {
		err := errkit.SetMessage(errkit.SetCode(errors.New("product not found"), http.StatusNotFound), "product not found")
		return dto.WishlistItemResponse{}, errkit.AddFuncName(err, "wishlistusecase.(*WishlistUsecaseImpl).Add")
	}

	item := entity.WishlistItem{UserID: req.UserID, ProductID: req.ProductID}
	if err := u.WishlistRepository.Create(ctx, u.DB, &item); err != nil {
		return dto.WishlistItemResponse{}, errkit.AddFuncName(err, "wishlistusecase.(*WishlistUsecaseImpl).Add")
	}

	res := dto.WishlistItemResponse{}
	converter.EntityWishlistItemToDtoWishlistItemResponse(item, &res)
	return res, nil
}

func (u *WishlistUsecaseImpl) Remove(ctx context.Context, req dto.RemoveWishlistItemRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "wishlistusecase.(*WishlistUsecaseImpl).Remove")
	}

	if _, err := u.WishlistRepository.DeleteByUserIDAndProductID(ctx, u.DB, req.UserID, req.ProductID); err != nil {
		return errkit.AddFuncName(err, "wishlistusecase.(*WishlistUsecaseImpl).Remove")
	}
	return nil
}

func (u *WishlistUsecaseImpl) List(ctx context.Context, req dto.ListWishlistRequest) (dto.ListWishlistResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ListWishlistResponse{}, errkit.AddFuncName(err, "wishlistusecase.(*WishlistUsecaseImpl).List")
	}

	cursor, hasCursor, derr := pagination.Decode(req.Cursor)
	if derr != nil {
		derr = errkit.SetCode(derr, http.StatusBadRequest)
		return dto.ListWishlistResponse{}, errkit.AddFuncName(derr, "wishlistusecase.(*WishlistUsecaseImpl).List")
	}

	limit := req.Limit
	if limit <= 0 {
		limit = defaultListLimit
	}
	if limit > maxListLimit {
		limit = maxListLimit
	}

	itemList := entity.WishlistItemList{}
	if err := u.WishlistRepository.FindPageByUserID(ctx, u.DB, &itemList, req.UserID, cursor, hasCursor, limit+1); err != nil {
		return dto.ListWishlistResponse{}, errkit.AddFuncName(err, "wishlistusecase.(*WishlistUsecaseImpl).List")
	}

	hasMore := len(itemList) > limit
	if hasMore {
		itemList = itemList[:limit]
	}

	products := entity.ProductList{}
	if len(itemList) > 0 {
		ids := make([]int64, 0, len(itemList))
		for _, item := range itemList {
			ids = append(ids, item.ProductID)
		}
		if err := u.ProductRepository.FindByIDs(ctx, u.DB, &products, ids); err != nil {
			return dto.ListWishlistResponse{}, errkit.AddFuncName(err, "wishlistusecase.(*WishlistUsecaseImpl).List")
		}
		if err := u.FlashSaleRepository.AttachActiveForProducts(ctx, u.DB, &products, time.Now()); err != nil {
			return dto.ListWishlistResponse{}, errkit.AddFuncName(err, "wishlistusecase.(*WishlistUsecaseImpl).List")
		}
	}
	byID := make(map[int64]entity.Product, len(products))
	for _, p := range products {
		byID[p.ID] = p
	}

	items := make([]dto.WishlistItemResponse, 0, len(itemList))
	for _, item := range itemList {
		res := dto.WishlistItemResponse{}
		converter.EntityWishlistItemToDtoWishlistItemResponse(item, &res)
		if product, ok := byID[item.ProductID]; ok && visible(product, req.Actor) {
			productRes := dto.ProductResponse{}
			converter.EntityProductToDtoProductResponse(product, &productRes)
			res.Product = &productRes
		}
		items = append(items, res)
	}

	nextCursor := ""
	if hasMore && len(itemList) > 0 {
		last := itemList[len(itemList)-1]
		nextCursor = pagination.Encode(pagination.Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}

	return dto.ListWishlistResponse{Items: items, NextCursor: nextCursor, HasMore: hasMore}, nil
}

func (u *WishlistUsecaseImpl) GetStatus(ctx context.Context, req dto.GetWishlistStatusRequest) (dto.WishlistStatusResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.WishlistStatusResponse{}, errkit.AddFuncName(err, "wishlistusecase.(*WishlistUsecaseImpl).GetStatus")
	}

	product := entity.Product{}
	if err := u.ProductRepository.FindByID(ctx, u.DB, &product, req.ProductID); err != nil {
		return dto.WishlistStatusResponse{}, errkit.AddFuncName(err, "wishlistusecase.(*WishlistUsecaseImpl).GetStatus")
	}
	if !visible(product, req.Actor) {
		err := errkit.SetMessage(errkit.SetCode(errors.New("product not found"), http.StatusNotFound), "product not found")
		return dto.WishlistStatusResponse{}, errkit.AddFuncName(err, "wishlistusecase.(*WishlistUsecaseImpl).GetStatus")
	}

	item := entity.WishlistItem{}
	err = u.WishlistRepository.FindByUserIDAndProductID(ctx, u.DB, &item, req.UserID, req.ProductID)
	if err != nil {
		if errkit.GetHTTPError(err).HTTPCode == http.StatusNotFound {
			return dto.WishlistStatusResponse{Wishlisted: false, ProductID: req.ProductID}, nil
		}
		return dto.WishlistStatusResponse{}, errkit.AddFuncName(err, "wishlistusecase.(*WishlistUsecaseImpl).GetStatus")
	}
	return dto.WishlistStatusResponse{Wishlisted: true, ProductID: req.ProductID}, nil
}

// visible reports whether the actor may see the product: a draft is only for
// its seller and admins.
func visible(product entity.Product, actor dto.Actor) bool {
	return product.Status == entity.ProductStatusActive || actor.Manages(product.SellerID)
}
