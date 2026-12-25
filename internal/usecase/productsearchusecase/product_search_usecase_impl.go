package productsearchusecase

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

const (
	defaultSearchLimit = 20
	maxSearchLimit     = 100
)

func (u *ProductSearchUsecaseImpl) Search(ctx context.Context, req dto.SearchProductsRequest) (dto.SearchProductsResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.SearchProductsResponse{}, errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).Search")
	}
	if req.MinPrice != nil && req.MaxPrice != nil && *req.MinPrice > *req.MaxPrice {
		err := errkit.SetMessage(errkit.SetCode(errors.New("min_price must not exceed max_price"), http.StatusBadRequest), "min_price must not exceed max_price")
		return dto.SearchProductsResponse{}, errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).Search")
	}

	limit := req.Limit
	if limit <= 0 {
		limit = defaultSearchLimit
	}
	if limit > maxSearchLimit {
		limit = maxSearchLimit
	}
	offset := req.Offset
	if offset < 0 {
		offset = 0
	}
	req.Limit = limit
	req.Offset = offset
	if req.Sort == "" {
		req.Sort = dto.SearchProductsSortRelevance
	}

	result, err := u.ProductSearcher.SearchProducts(ctx, req)
	if err != nil {
		return dto.SearchProductsResponse{}, errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).Search")
	}
	ids := result.IDs

	items := make([]dto.ProductResponse, 0, len(ids))
	if len(ids) > 0 {
		productList := entity.ProductList{}
		if err := u.ProductRepository.FindByIDs(ctx, u.DB, &productList, ids); err != nil {
			return dto.SearchProductsResponse{}, errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).Search")
		}

		byID := make(map[int64]entity.Product, len(productList))
		for _, product := range productList {
			if !req.IsOwner && product.Status != entity.ProductStatusActive {
				continue
			}
			byID[product.ID] = product
		}

		ordered := make(entity.ProductList, 0, len(ids))
		for _, id := range ids {
			if product, ok := byID[id]; ok {
				ordered = append(ordered, product)
			}
		}

		if len(ordered) > 0 {
			if err := u.ProductReviewRepository.AttachReviewStats(ctx, u.DB, &ordered); err != nil {
				return dto.SearchProductsResponse{}, errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).Search")
			}
			if err := u.ProductRepository.AttachSellers(ctx, u.DB, &ordered); err != nil {
				return dto.SearchProductsResponse{}, errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).Search")
			}
		}

		for _, product := range ordered {
			res := dto.ProductResponse{}
			converter.EntityProductToDtoProductResponse(product, &res)
			items = append(items, res)
		}
	}

	adjustedTotal := result.Total - int64(len(ids)-len(items))
	if adjustedTotal < int64(len(items)) {
		adjustedTotal = int64(len(items))
	}
	facets := result.Facets
	if facets.Categories == nil {
		facets.Categories = []dto.CategoryFacet{}
	}
	if facets.PriceRanges == nil {
		facets.PriceRanges = []dto.PriceRangeFacet{}
	}
	facets.MinRating = req.MinRating
	return dto.SearchProductsResponse{Items: items, Total: adjustedTotal, Limit: limit, Offset: offset, Facets: facets}, nil
}

func (u *ProductSearchUsecaseImpl) Reindex(ctx context.Context) (dto.ReindexProductsResponse, error) {
	if u.ProductSearcher == nil {
		return dto.ReindexProductsResponse{}, nil
	}
	var indexed int64
	cursor := pagination.Cursor{}
	hasCursor := false
	for {
		productList := entity.ProductList{}
		if err := u.ProductRepository.FindPage(ctx, u.DB, &productList, nil, nil, "", cursor, hasCursor, 100); err != nil {
			return dto.ReindexProductsResponse{}, errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).Reindex")
		}
		if len(productList) == 0 {
			break
		}
		if err := u.ProductReviewRepository.AttachReviewStats(ctx, u.DB, &productList); err != nil {
			return dto.ReindexProductsResponse{}, errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).Reindex")
		}
		for _, product := range productList {
			doc := converter.EntityProductToDtoProductSearchDocument(product)
			if err := u.ProductSearcher.IndexProduct(ctx, doc); err != nil {
				logkit.Logger.WithContext(ctx).WithError(err).Warn("product search reindex failed")
				continue
			}
			indexed++
		}
		last := productList[len(productList)-1]
		cursor = pagination.Cursor{CreatedAt: last.CreatedAt, ID: last.ID}
		hasCursor = true
		if len(productList) < 100 {
			break
		}
	}
	return dto.ReindexProductsResponse{Indexed: indexed}, nil
}
