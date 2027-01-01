package productreviewusecase

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxtx"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

// Create stores the review and tells the seller. A later change of the review is no news.
func (u *ProductReviewUsecaseImpl) Create(ctx context.Context, req dto.CreateProductReviewRequest) (dto.ProductReviewResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ProductReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Create")
	}

	product := entity.Product{}
	if err := u.ProductRepository.FindByID(ctx, u.DB, &product, req.ProductID); err != nil {
		return dto.ProductReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Create")
	}

	review := entity.ProductReview{
		ProductID:  req.ProductID,
		UserID:     req.UserID,
		Rating:     req.Rating,
		ReviewText: req.ReviewText,
	}

	txCtx := ctx
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		txCtx = ctxtx.WithTx(ctx, tx)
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
		if product.SellerID == nil {
			return nil
		}
		event := dto.ReviewReceivedEvent{UserID: *product.SellerID, ProductID: product.ID, ProductName: product.Name, Rating: review.Rating}
		if err := u.NotificationUsecase.RecordReviewReceived(txCtx, event); err != nil {
			return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Create")
		}
		return nil
	})
	if err != nil {
		return dto.ProductReviewResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Create")
	}
	ctxtx.RunAfterCommitHooks(txCtx)

	return u.response(ctx, review, "productreviewusecase.(*ProductReviewUsecaseImpl).Create")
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

	return u.response(ctx, review, "productreviewusecase.(*ProductReviewUsecaseImpl).Update")
}

func (u *ProductReviewUsecaseImpl) Delete(ctx context.Context, req dto.DeleteProductReviewRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Delete")
	}

	review := entity.ProductReview{}
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		if err := u.findReview(ctx, tx, &review, req.ID, req.ProductID); err != nil {
			return errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).Delete")
		}
		if review.UserID != req.Actor.UserID && !req.Actor.IsAdmin {
			return errkit.AddFuncName(errReviewNotFound(), "productreviewusecase.(*ProductReviewUsecaseImpl).Delete")
		}
		if err := u.ProductReviewRepository.DeleteByIDAndUserID(ctx, tx, review.ID, review.UserID); err != nil {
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
	for _, photo := range review.Photos {
		u.deleteFile(ctx, photo.PhotoKey)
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

	filter := entity.ProductReviewFilter{Rating: req.Rating, WithPhotos: req.WithPhotos}
	return u.listPage(ctx, req.Cursor, req.Limit, "productreviewusecase.(*ProductReviewUsecaseImpl).ListByProduct", func(list *entity.ProductReviewList, cursor pagination.Cursor, hasCursor bool, limit int) error {
		return u.ProductReviewRepository.FindPageByProductID(ctx, u.DB, list, req.ProductID, filter, cursor, hasCursor, limit)
	})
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

	counts := []entity.ProductReviewRatingCount{}
	if err := u.ProductReviewRepository.CountByRating(ctx, u.DB, &counts, req.ProductID); err != nil {
		return dto.ProductReviewSummaryResponse{}, errkit.AddFuncName(err, "productreviewusecase.(*ProductReviewUsecaseImpl).GetSummary")
	}

	res := dto.ProductReviewSummaryResponse{
		ProductID:     stats.ProductID,
		AverageRating: stats.AverageRating,
		ReviewCount:   stats.ReviewCount,
		RatingCounts:  map[int]int64{1: 0, 2: 0, 3: 0, 4: 0, 5: 0},
	}
	for _, count := range counts {
		res.RatingCounts[count.Rating] = count.ReviewCount
		res.PhotoReviewCount += count.PhotoReviewCount
	}
	return res, nil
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
