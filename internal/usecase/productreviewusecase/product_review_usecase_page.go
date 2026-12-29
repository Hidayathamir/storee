package productreviewusecase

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

// ListBySeller returns the reviews of all products of one seller, newest first.
func (u *ProductReviewUsecaseImpl) ListBySeller(ctx context.Context, req dto.ListSellerReviewsRequest) (dto.ListProductReviewsResponse, error) {
	if err := validatorkit.Validate.Struct(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ListProductReviewsResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).ListBySeller")
	}
	page, err := u.listPage(ctx, req.Cursor, req.Limit, "productreviewusecase.(*ProductReviewUsecaseImpl).ListBySeller", func(list *entity.ProductReviewList, cursor pagination.Cursor, hasCursor bool, limit int) error {
		return u.ProductReviewRepository.FindPageBySellerID(ctx, u.DB, list, req.SellerID, req.Unanswered, cursor, hasCursor, limit)
	})
	if err != nil {
		return dto.ListProductReviewsResponse{}, err
	}

	ids := make([]int64, 0, len(page.Items))
	for _, item := range page.Items {
		ids = append(ids, item.ProductID)
	}
	products := entity.ProductList{}
	if len(ids) > 0 {
		if err := u.ProductRepository.FindByIDs(ctx, u.DB, &products, ids); err != nil {
			return dto.ListProductReviewsResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).ListBySeller")
		}
	}
	names := make(map[int64]string, len(products))
	for _, product := range products {
		names[product.ID] = product.Name
	}
	for i := range page.Items {
		page.Items[i].ProductName = names[page.Items[i].ProductID]
	}
	return page, nil
}

type findPage func(list *entity.ProductReviewList, cursor pagination.Cursor, hasCursor bool, limit int) error

func (u *ProductReviewUsecaseImpl) listPage(ctx context.Context, rawCursor string, limit int, caller string, find findPage) (dto.ListProductReviewsResponse, error) {
	cursor, hasCursor, err := pagination.Decode(rawCursor)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ListProductReviewsResponse{}, errkit.AddFuncName(err, caller)
	}
	if limit <= 0 {
		limit = defaultListLimit
	}
	limit = min(limit, maxListLimit)

	list := entity.ProductReviewList{}
	if err := find(&list, cursor, hasCursor, limit+1); err != nil {
		return dto.ListProductReviewsResponse{}, errkit.AddFuncName(err, caller)
	}
	res := dto.ListProductReviewsResponse{HasMore: len(list) > limit}
	if res.HasMore {
		list = list[:limit]
		last := list[limit-1]
		res.NextCursor = pagination.Encode(pagination.Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	res.Items, err = u.responses(ctx, list, caller)
	if err != nil {
		return dto.ListProductReviewsResponse{}, err
	}
	return res, nil
}

func (u *ProductReviewUsecaseImpl) response(ctx context.Context, review entity.ProductReview, caller string) (dto.ProductReviewResponse, error) {
	items, err := u.responses(ctx, entity.ProductReviewList{review}, caller)
	if err != nil {
		return dto.ProductReviewResponse{}, err
	}
	return items[0], nil
}

// responses adds the names of the authors and the addresses of the photos.
func (u *ProductReviewUsecaseImpl) responses(ctx context.Context, list entity.ProductReviewList, caller string) ([]dto.ProductReviewResponse, error) {
	items := make([]dto.ProductReviewResponse, len(list))
	if len(list) == 0 {
		return items, nil
	}
	ids := make([]int64, 0, len(list))
	for _, review := range list {
		ids = append(ids, review.UserID)
	}
	users := entity.UserList{}
	if err := u.UserRepository.FindByIDs(ctx, u.DB, &users, ids); err != nil {
		return nil, errkit.AddFuncName(err, caller)
	}
	authors := make(map[int64]entity.User, len(users))
	for _, user := range users {
		authors[user.ID] = user
	}
	for i, review := range list {
		converter.EntityProductReviewToDtoProductReviewResponse(review, authors[review.UserID], u.Config.GetAWSBrowserEndpoint(), &items[i])
	}
	return items, nil
}

// GetMine returns the caller's own review of a product, and tells if the caller can
// write one.
func (u *ProductReviewUsecaseImpl) GetMine(ctx context.Context, req dto.GetMyReviewRequest) (dto.MyReviewResponse, error) {
	if err := validatorkit.Validate.Struct(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.MyReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).GetMine")
	}
	review := entity.ProductReview{}
	if err := u.ProductReviewRepository.FindByProductIDAndUserID(ctx, u.DB, &review, req.ProductID, req.UserID); err != nil {
		return dto.MyReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).GetMine")
	}
	if review.ID != 0 {
		res, err := u.response(ctx, review, "productreviewusecase.(*ProductReviewUsecaseImpl).GetMine")
		if err != nil {
			return dto.MyReviewResponse{}, err
		}
		return dto.MyReviewResponse{Review: &res}, nil
	}
	count, err := u.ProductReviewRepository.CountCompletedPurchase(ctx, u.DB, req.ProductID, req.UserID)
	if err != nil {
		return dto.MyReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).GetMine")
	}
	return dto.MyReviewResponse{CanReview: count > 0}, nil
}
