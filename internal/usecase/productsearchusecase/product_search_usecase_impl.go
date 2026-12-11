package productsearchusecase

import (
	"context"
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

	ids, total, err := u.ProductIndexer.SearchProducts(ctx, req)
	if err != nil {
		return dto.SearchProductsResponse{}, errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).Search")
	}

	items := make([]dto.ProductResponse, 0, len(ids))
	if len(ids) > 0 {
		productList := entity.ProductList{}
		if err := u.ProductRepository.FindByIDs(ctx, u.DB, &productList, ids); err != nil {
			return dto.SearchProductsResponse{}, errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).Search")
		}

		// The reason hydration filters drafts for guests after the search is because the index may lag a status flip, so the database remains the visibility authority.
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

		// The reason review stats attach before conversion is because search results must carry the same rating fields as product list and detail.
		if len(ordered) > 0 {
			if err := u.ProductReviewRepository.AttachReviewStats(ctx, u.DB, &ordered); err != nil {
				return dto.SearchProductsResponse{}, errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).Search")
			}
		}

		for _, product := range ordered {
			res := dto.ProductResponse{}
			converter.EntityProductToDtoProductResponse(product, &res)
			items = append(items, res)
		}
	}

	// The reason total is reduced by hydration filtering is because the Elasticsearch count still includes drafts and deleted rows the database rejected.
	adjustedTotal := total - int64(len(ids)-len(items))
	if adjustedTotal < int64(len(items)) {
		adjustedTotal = int64(len(items))
	}
	return dto.SearchProductsResponse{Items: items, Total: adjustedTotal, Limit: limit, Offset: offset}, nil
}

// The reason Reindex pages through every product is because products that
// existed before search shipped would otherwise never enter the index.
func (u *ProductSearchUsecaseImpl) Reindex(ctx context.Context) (dto.ReindexProductsResponse, error) {
	if u.ProductIndexer == nil {
		return dto.ReindexProductsResponse{}, nil
	}
	var indexed int64
	cursor := pagination.Cursor{}
	hasCursor := false
	for {
		productList := entity.ProductList{}
		if err := u.ProductRepository.FindPage(ctx, u.DB, &productList, nil, "", cursor, hasCursor, 100); err != nil {
			return dto.ReindexProductsResponse{}, errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).Reindex")
		}
		if len(productList) == 0 {
			break
		}
		for _, product := range productList {
			doc := dto.ProductSearchDocument{
				ID:          product.ID,
				Name:        product.Name,
				Slug:        product.Slug,
				Description: product.Description,
				CategoryID:  product.CategoryID,
				Status:      product.Status,
				Images:      converter.ProductImageURLs(product.Images),
			}
			if err := u.ProductIndexer.IndexProduct(ctx, doc); err != nil {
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
