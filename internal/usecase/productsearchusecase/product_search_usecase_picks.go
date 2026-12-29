package productsearchusecase

import (
	"context"
	"net/http"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

const defaultPicks = 12

// RecordView remembers that a user opened a product.
func (u *ProductSearchUsecaseImpl) RecordView(ctx context.Context, req dto.ViewProductRequest) error {
	const site = "productsearchusecase.(*ProductSearchUsecaseImpl).RecordView"
	if err := validatorkit.Validate.Struct(&req); err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	err := u.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return u.ProductViewRepository.Save(ctx, tx, req.UserID, req.ProductID)
	})
	if err != nil {
		return errkit.AddFuncName(err, site)
	}
	return nil
}

// ListViewed returns the products that a user opened, newest first.
func (u *ProductSearchUsecaseImpl) ListViewed(ctx context.Context, req dto.ListViewedProductsRequest) (dto.ProductPicksResponse, error) {
	const site = "productsearchusecase.(*ProductSearchUsecaseImpl).ListViewed"
	if err := validatorkit.Validate.Struct(&req); err != nil {
		return dto.ProductPicksResponse{}, errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	ids := []int64{}
	if err := u.ProductViewRepository.FindViewedIDs(ctx, u.DB, &ids, req.UserID, picksLimit(req.Limit)); err != nil {
		return dto.ProductPicksResponse{}, errkit.AddFuncName(err, site)
	}
	items, err := u.loadProducts(ctx, ids, false)
	if err != nil {
		return dto.ProductPicksResponse{}, errkit.AddFuncName(err, site)
	}
	return dto.ProductPicksResponse{Items: items}, nil
}

// Recommend returns products like one product, or products for one user. A guest gets
// the best sellers of all categories.
func (u *ProductSearchUsecaseImpl) Recommend(ctx context.Context, req dto.RecommendProductsRequest) (dto.ProductPicksResponse, error) {
	const site = "productsearchusecase.(*ProductSearchUsecaseImpl).Recommend"
	if err := validatorkit.Validate.Struct(&req); err != nil {
		return dto.ProductPicksResponse{}, errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	ids := []int64{}
	var err error
	if req.ProductID != nil {
		err = u.ProductViewRepository.FindSimilarIDs(ctx, u.DB, &ids, *req.ProductID, picksLimit(req.Limit))
	} else {
		err = u.ProductViewRepository.FindSuggestedIDs(ctx, u.DB, &ids, req.UserID, picksLimit(req.Limit))
	}
	if err != nil {
		return dto.ProductPicksResponse{}, errkit.AddFuncName(err, site)
	}
	items, err := u.loadProducts(ctx, ids, false)
	if err != nil {
		return dto.ProductPicksResponse{}, errkit.AddFuncName(err, site)
	}
	return dto.ProductPicksResponse{Items: items}, nil
}

func picksLimit(limit int) int {
	if limit == 0 {
		return defaultPicks
	}
	return limit
}
