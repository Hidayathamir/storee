package productreviewusecase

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

func (u *ProductReviewUsecaseImpl) Create(ctx context.Context, req dto.CreateProductReviewRequest) (dto.ProductReviewResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ProductReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Create")
	}

	if err := u.ensureProductExists(ctx, req.ProductID, "productreviewusecase.(*ProductReviewUsecaseImpl).Create"); err != nil {
		return dto.ProductReviewResponse{}, err
	}

	review := entity.ProductReview{
		ProductID:  req.ProductID,
		UserID:     req.UserID,
		Rating:     req.Rating,
		ReviewText: req.ReviewText,
	}

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		count, cerr := u.ProductReviewRepository.CountCompletedPurchase(ctx, tx, req.ProductID, req.UserID)
		if cerr != nil {
			return errkit.AddFuncName(cerr, "productreviewusecase.(*ProductReviewUsecaseImpl).Create")
		}
		if count == 0 {
			err := errkit.SetMessage(errkit.SetCode(errors.New("only buyers with a completed order may review this product"), http.StatusForbidden), "only buyers with a completed order may review this product")
			return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Create")
		}
		if err := u.ProductReviewRepository.Create(ctx, tx, &review); err != nil {
			return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Create")
		}
		if err := u.ProductChangedProducer.SendProductChanged(ctx, tx, &dto.ProductChangedEvent{ProductID: req.ProductID}); err != nil {
			return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Create")
		}
		return nil
	})
	if err != nil {
		return dto.ProductReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Create")
	}

	res := dto.ProductReviewResponse{}
	converter.EntityProductReviewToDtoProductReviewResponse(review, &res)
	return res, nil
}

func (u *ProductReviewUsecaseImpl) Update(ctx context.Context, req dto.UpdateProductReviewRequest) (dto.ProductReviewResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ProductReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Update")
	}

	review := entity.ProductReview{}
	if err := u.ProductReviewRepository.FindByIDAndUserID(ctx, u.DB, &review, req.ID, req.UserID); err != nil {
		return dto.ProductReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Update")
	}
	if review.ProductID != req.ProductID {
		err := errkit.SetMessage(errkit.SetCode(errors.New("product review not found"), http.StatusNotFound), "product review not found")
		return dto.ProductReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Update")
	}

	review.Rating = req.Rating
	review.ReviewText = req.ReviewText
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		if err := u.ProductReviewRepository.Update(ctx, tx, &review); err != nil {
			return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Update")
		}
		if err := u.ProductChangedProducer.SendProductChanged(ctx, tx, &dto.ProductChangedEvent{ProductID: req.ProductID}); err != nil {
			return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Update")
		}
		return nil
	})
	if err != nil {
		return dto.ProductReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Update")
	}

	res := dto.ProductReviewResponse{}
	converter.EntityProductReviewToDtoProductReviewResponse(review, &res)
	return res, nil
}

func (u *ProductReviewUsecaseImpl) Delete(ctx context.Context, req dto.DeleteProductReviewRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Delete")
	}

	review := entity.ProductReview{}
	if err := u.ProductReviewRepository.FindByIDAndUserID(ctx, u.DB, &review, req.ID, req.UserID); err != nil {
		return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Delete")
	}
	if review.ProductID != req.ProductID {
		err := errkit.SetMessage(errkit.SetCode(errors.New("product review not found"), http.StatusNotFound), "product review not found")
		return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Delete")
	}

	err = u.DB.Transaction(func(tx *gorm.DB) error {
		if err := u.ProductReviewRepository.DeleteByIDAndUserID(ctx, tx, req.ID, req.UserID); err != nil {
			return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Delete")
		}
		if err := u.ProductChangedProducer.SendProductChanged(ctx, tx, &dto.ProductChangedEvent{ProductID: req.ProductID}); err != nil {
			return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Delete")
		}
		return nil
	})
	if err != nil {
		return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Delete")
	}
	return nil
}

func (u *ProductReviewUsecaseImpl) ListByProduct(ctx context.Context, req dto.ListProductReviewsRequest) (dto.ListProductReviewsResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ListProductReviewsResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).ListByProduct")
	}

	if err := u.ensureProductVisible(ctx, req.ProductID, req.Actor, "productreviewusecase.(*ProductReviewUsecaseImpl).ListByProduct"); err != nil {
		return dto.ListProductReviewsResponse{}, err
	}

	cursor, hasCursor, derr := pagination.Decode(req.Cursor)
	if derr != nil {
		derr = errkit.SetCode(derr, http.StatusBadRequest)
		return dto.ListProductReviewsResponse{}, errkit.AddFuncName(derr, "productreviewusecase.(*ProductReviewUsecaseImpl).ListByProduct")
	}

	limit := req.Limit
	if limit <= 0 {
		limit = defaultListLimit
	}
	if limit > maxListLimit {
		limit = maxListLimit
	}

	reviewList := entity.ProductReviewList{}
	err = u.ProductReviewRepository.FindPageByProductID(ctx, u.DB, &reviewList, req.ProductID, cursor, hasCursor, limit+1)
	if err != nil {
		return dto.ListProductReviewsResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).ListByProduct")
	}

	hasMore := len(reviewList) > limit
	if hasMore {
		reviewList = reviewList[:limit]
	}

	items := make([]dto.ProductReviewResponse, 0, len(reviewList))
	for _, review := range reviewList {
		res := dto.ProductReviewResponse{}
		converter.EntityProductReviewToDtoProductReviewResponse(review, &res)
		items = append(items, res)
	}

	nextCursor := ""
	if hasMore && len(reviewList) > 0 {
		last := reviewList[len(reviewList)-1]
		nextCursor = pagination.Encode(pagination.Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}

	return dto.ListProductReviewsResponse{Items: items, NextCursor: nextCursor, HasMore: hasMore}, nil
}

func (u *ProductReviewUsecaseImpl) GetSummary(ctx context.Context, req dto.GetProductReviewSummaryRequest) (dto.ProductReviewSummaryResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ProductReviewSummaryResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).GetSummary")
	}

	if err := u.ensureProductVisible(ctx, req.ProductID, req.Actor, "productreviewusecase.(*ProductReviewUsecaseImpl).GetSummary"); err != nil {
		return dto.ProductReviewSummaryResponse{}, err
	}

	stats := entity.ProductReviewStats{}
	if err := u.ProductReviewRepository.FindStatsByProductID(ctx, u.DB, &stats, req.ProductID); err != nil {
		return dto.ProductReviewSummaryResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).GetSummary")
	}

	return dto.ProductReviewSummaryResponse{
		ProductID:     stats.ProductID,
		AverageRating: stats.AverageRating,
		ReviewCount:   stats.ReviewCount,
	}, nil
}

func (u *ProductReviewUsecaseImpl) ensureProductVisible(ctx context.Context, productID int64, actor dto.Actor, caller string) error {
	product := entity.Product{}
	err := u.ProductRepository.FindByID(ctx, u.DB, &product, productID)
	if err != nil {
		return errkit.AddFuncName(err, caller)
	}
	if product.Status != entity.ProductStatusActive && !actor.Manages(product.SellerID) {
		err := errkit.SetMessage(errkit.SetCode(errors.New("product not found"), http.StatusNotFound), "product not found")
		return errkit.AddFuncName(err, caller)
	}
	return nil
}

func (u *ProductReviewUsecaseImpl) ensureProductExists(ctx context.Context, productID int64, caller string) error {
	product := entity.Product{}
	err := u.ProductRepository.FindByID(ctx, u.DB, &product, productID)
	if err != nil {
		return errkit.AddFuncName(err, caller)
	}
	return nil
}
