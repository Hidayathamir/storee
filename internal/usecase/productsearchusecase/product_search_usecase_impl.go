package productsearchusecase

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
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

	items, err := u.loadProducts(ctx, ids, req.IsOwner)
	if err != nil {
		return dto.SearchProductsResponse{}, errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).Search")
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

// loadProducts keeps the order of the ids. It leaves out products that a visitor cannot see.
func (u *ProductSearchUsecaseImpl) loadProducts(ctx context.Context, ids []int64, isOwner bool) ([]dto.ProductResponse, error) {
	items := make([]dto.ProductResponse, 0, len(ids))
	if len(ids) > 0 {
		productList := entity.ProductList{}
		if err := u.ProductRepository.FindByIDs(ctx, u.DB, &productList, ids); err != nil {
			return nil, errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).loadProducts")
		}

		byID := make(map[int64]entity.Product, len(productList))
		for _, product := range productList {
			if !isOwner && product.Status != entity.ProductStatusActive {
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
				return nil, errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).loadProducts")
			}
			if err := u.FlashSaleRepository.AttachActiveForProducts(ctx, u.DB, &ordered, time.Now()); err != nil {
				return nil, errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).loadProducts")
			}
			if err := u.ProductRepository.AttachSellers(ctx, u.DB, &ordered); err != nil {
				return nil, errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).loadProducts")
			}
		}

		for _, product := range ordered {
			res := dto.ProductResponse{}
			converter.EntityProductToDtoProductResponse(product, &res)
			items = append(items, res)
		}
	}
	return items, nil
}

func (u *ProductSearchUsecaseImpl) Reindex(ctx context.Context) (dto.ReindexProductsResponse, error) {
	if u.ProductSearcher == nil {
		return dto.ReindexProductsResponse{}, nil
	}
	var indexed int64
	live := map[int64]bool{}
	cursor := pagination.Cursor{}
	hasCursor := false
	for {
		version := time.Now().UnixMicro()
		productList := entity.ProductList{}
		if err := u.ProductRepository.FindPage(ctx, u.DB, &productList, nil, nil, "", false, cursor, hasCursor, 100); err != nil {
			return dto.ReindexProductsResponse{}, errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).Reindex")
		}
		if len(productList) == 0 {
			break
		}
		if err := u.ProductReviewRepository.AttachReviewStats(ctx, u.DB, &productList); err != nil {
			return dto.ReindexProductsResponse{}, errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).Reindex")
		}
		for _, product := range productList {
			live[product.ID] = true
			doc := converter.EntityProductToDtoProductSearchDocument(product)
			doc.Version = version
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

	stale, err := u.findStaleIDs(ctx, live)
	if err != nil {
		logkit.Logger.WithContext(ctx).WithError(err).Warn("product search stale scan failed; skipping stale cleanup")
	}
	for _, id := range stale {
		// The reason each candidate is synced and not deleted is because a product created after the pages above were read is not in live, but it exists.
		if err := u.SyncProduct(ctx, dto.ProductChangedEvent{ProductID: id}); err != nil {
			logkit.Logger.WithContext(ctx).WithError(err).WithField("product_id", id).Warn("product search stale sync failed")
		}
	}
	return dto.ReindexProductsResponse{Indexed: indexed}, nil
}

// findStaleIDs lists indexed products that are not in live. It reads every page
// before the caller changes the index, because a delete would shift the offsets.
func (u *ProductSearchUsecaseImpl) findStaleIDs(ctx context.Context, live map[int64]bool) ([]int64, error) {
	var stale []int64
	for offset := 0; offset <= dto.MaxSearchOffset; offset += maxSearchLimit {
		page, err := u.ProductSearcher.SearchProducts(ctx, dto.SearchProductsRequest{Limit: maxSearchLimit, Offset: offset, IsOwner: true})
		if err != nil {
			return nil, errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).findStaleIDs")
		}
		for _, id := range page.IDs {
			if !live[id] {
				stale = append(stale, id)
			}
		}
		if len(page.IDs) < maxSearchLimit {
			break
		}
	}
	return stale, nil
}

// SyncProduct rebuilds one search entry from the current database state, and
// removes the entry when the product is gone.
func (u *ProductSearchUsecaseImpl) SyncProduct(ctx context.Context, event dto.ProductChangedEvent) error {
	if err := validatorkit.Validate.Struct(&event); err != nil {
		err = errkit.WrapNonRetryable(errkit.SetCode(err, http.StatusBadRequest))
		return errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).SyncProduct")
	}
	if u.ProductSearcher == nil {
		return nil
	}

	// The reason the version is taken before the read is because search then refuses an entry that is older than the one it has.
	version := time.Now().UnixMicro()
	product := entity.Product{}
	err := u.ProductRepository.FindByID(ctx, u.DB, &product, event.ProductID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err := u.ProductSearcher.DeleteProduct(ctx, event.ProductID, version); err != nil {
			return errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).SyncProduct")
		}
		return nil
	}
	if err != nil {
		return errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).SyncProduct")
	}

	productList := entity.ProductList{product}
	if err := u.ProductRepository.AttachMinPrices(ctx, u.DB, &productList); err != nil {
		return errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).SyncProduct")
	}
	if err := u.ProductReviewRepository.AttachReviewStats(ctx, u.DB, &productList); err != nil {
		return errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).SyncProduct")
	}
	doc := converter.EntityProductToDtoProductSearchDocument(productList[0])
	doc.Version = version
	if err := u.ProductSearcher.IndexProduct(ctx, doc); err != nil {
		return errkit.AddFuncName(err, "productsearchusecase.(*ProductSearchUsecaseImpl).SyncProduct")
	}
	return nil
}
