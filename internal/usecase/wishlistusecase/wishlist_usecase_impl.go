package wishlistusecase

import (
	"context"
	"net/http"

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

// The reason Add loads the product before inserting is because a wishlisted product must exist, so an unknown id returns 404 instead of a foreign-key 500.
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

	item := entity.WishlistItem{UserID: req.UserID, ProductID: req.ProductID}
	if err := u.WishlistRepository.Create(ctx, u.DB, &item); err != nil {
		return dto.WishlistItemResponse{}, errkit.AddFuncName(err, "wishlistusecase.(*WishlistUsecaseImpl).Add")
	}

	res := dto.WishlistItemResponse{}
	converter.EntityWishlistItemToDtoWishlistItemResponse(item, &res)
	return res, nil
}

// The reason Remove treats a missing row as success is because the desired end state is already reached, so a repeated remove must not fail.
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

	// The reason List hydrates products by id after paging the wishlist rows is because cursor order must follow wishlist time, while product display data is live.
	products := entity.ProductList{}
	if len(itemList) > 0 {
		ids := make([]int64, 0, len(itemList))
		for _, item := range itemList {
			ids = append(ids, item.ProductID)
		}
		if err := u.ProductRepository.FindByIDs(ctx, u.DB, &products, ids); err != nil {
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
		if product, ok := byID[item.ProductID]; ok {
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

// The reason GetStatus validates the product exists is because a status probe for a deleted product must not report wishlisted for a row that can no longer be shown.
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

	// The reason a missing wishlist row reads as wishlisted=false instead of 404 is because the probe answers membership, so absence is a valid answer.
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
