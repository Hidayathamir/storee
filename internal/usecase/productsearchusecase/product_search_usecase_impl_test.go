package productsearchusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestProductSearchUsecaseImpl_Search_GuestHidesDraftsAndPreservesOrder(t *testing.T) {
	f := newProductSearchUsecase(t)
	f.Indexer.SearchProductsFunc = func(ctx context.Context, req dto.SearchProductsRequest) (dto.SearchProductsResult, error) {
		require.False(t, req.IsOwner)
		return dto.SearchProductsResult{IDs: []int64{2, 1, 3}, Total: 3}, nil
	}
	f.Product.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList, ids []int64) error {
		require.Equal(t, []int64{2, 1, 3}, ids)
		*productList = entity.ProductList{
			{ID: 1, Name: "Phone", Status: entity.ProductStatusActive},
			{ID: 2, Name: "Phone X", Status: entity.ProductStatusActive},
			{ID: 3, Name: "Draft Phone", Status: entity.ProductStatusDraft},
		}
		return nil
	}

	res, err := f.Usecase.Search(context.Background(), dto.SearchProductsRequest{Query: "phone"})

	require.NoError(t, err)
	require.Equal(t, int64(2), res.Total)
	require.Len(t, res.Items, 2)
	require.Equal(t, int64(2), res.Items[0].ID)
	require.Equal(t, int64(1), res.Items[1].ID)
	require.Equal(t, 20, res.Limit)
	require.Equal(t, 0, res.Offset)
}

func TestProductSearchUsecaseImpl_Search_OwnerSeesDrafts(t *testing.T) {
	f := newProductSearchUsecase(t)
	f.Indexer.SearchProductsFunc = func(ctx context.Context, req dto.SearchProductsRequest) (dto.SearchProductsResult, error) {
		require.True(t, req.IsOwner)
		return dto.SearchProductsResult{IDs: []int64{3}, Total: 1}, nil
	}
	f.Product.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList, ids []int64) error {
		*productList = entity.ProductList{
			{ID: 3, Name: "Draft Phone", Status: entity.ProductStatusDraft},
		}
		return nil
	}

	res, err := f.Usecase.Search(context.Background(), dto.SearchProductsRequest{Query: "phone", IsOwner: true})

	require.NoError(t, err)
	require.Len(t, res.Items, 1)
	require.Equal(t, entity.ProductStatusDraft, res.Items[0].Status)
}

func TestProductSearchUsecaseImpl_Search_ClampsLimit(t *testing.T) {
	f := newProductSearchUsecase(t)
	f.Indexer.SearchProductsFunc = func(ctx context.Context, req dto.SearchProductsRequest) (dto.SearchProductsResult, error) {
		require.Equal(t, 100, req.Limit)
		return dto.SearchProductsResult{IDs: []int64{}}, nil
	}

	res, err := f.Usecase.Search(context.Background(), dto.SearchProductsRequest{Query: "phone", Limit: 999})

	require.NoError(t, err)
	require.Equal(t, 100, res.Limit)
	require.Empty(t, res.Items)
}

func TestProductSearchUsecaseImpl_Search_IndexerError(t *testing.T) {
	f := newProductSearchUsecase(t)
	f.Indexer.SearchProductsFunc = func(ctx context.Context, req dto.SearchProductsRequest) (dto.SearchProductsResult, error) {
		return dto.SearchProductsResult{}, errors.New("es down")
	}

	_, err := f.Usecase.Search(context.Background(), dto.SearchProductsRequest{Query: "phone"})

	require.Error(t, err)
}

func TestProductSearchUsecaseImpl_Reindex_PagesAllProducts(t *testing.T) {
	f := newProductSearchUsecase(t)
	calls := 0
	f.Product.FindPageFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList, categoryID *int64, sellerID *int64, status string, onSale bool, cursor pagination.Cursor, hasCursor bool, limit int) error {
		calls++
		if calls == 1 {
			*productList = entity.ProductList{{ID: 1, Name: "Phone", Status: entity.ProductStatusActive, CategoryID: 3}}
			return nil
		}
		*productList = entity.ProductList{}
		return nil
	}
	var indexed []int64
	f.Indexer.IndexProductFunc = func(ctx context.Context, doc dto.ProductSearchDocument) error {
		indexed = append(indexed, doc.ID)
		return nil
	}

	res, err := f.Usecase.Reindex(context.Background())

	require.NoError(t, err)
	require.Equal(t, int64(1), res.Indexed)
	require.Equal(t, []int64{1}, indexed)
}

func TestProductSearchUsecaseImpl_Reindex_DeletesStaleDocs(t *testing.T) {
	f := newProductSearchUsecase(t)
	f.Product.FindPageFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList, categoryID *int64, sellerID *int64, status string, onSale bool, cursor pagination.Cursor, hasCursor bool, limit int) error {
		if !hasCursor {
			*productList = entity.ProductList{{ID: 1, Name: "Phone", Status: entity.ProductStatusActive}}
			return nil
		}
		*productList = entity.ProductList{}
		return nil
	}
	f.Product.FindByIDFunc = func(_ context.Context, _ *gorm.DB, product *entity.Product, id int64) error {
		if id == 99 {
			return errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		}
		product.ID = id
		return nil
	}
	f.Product.AttachMinPricesFunc = func(context.Context, *gorm.DB, *entity.ProductList) error { return nil }
	var indexed []int64
	f.Indexer.IndexProductFunc = func(ctx context.Context, doc dto.ProductSearchDocument) error {
		indexed = append(indexed, doc.ID)
		return nil
	}
	f.Indexer.SearchProductsFunc = func(ctx context.Context, req dto.SearchProductsRequest) (dto.SearchProductsResult, error) {
		require.True(t, req.IsOwner, "drafts must be scanned too")
		return dto.SearchProductsResult{IDs: []int64{1, 50, 99}, Total: 3}, nil
	}
	var deleted []int64
	f.Indexer.DeleteProductFunc = func(ctx context.Context, id int64, version int64) error {
		require.Positive(t, version)
		deleted = append(deleted, id)
		return nil
	}

	res, err := f.Usecase.Reindex(context.Background())

	require.NoError(t, err)
	require.Equal(t, int64(1), res.Indexed)
	require.Equal(t, []int64{1, 50}, indexed, "a product created during the reindex must stay")
	require.Equal(t, []int64{99}, deleted, "only ids absent from the database must be deleted")
}

func TestProductSearchUsecaseImpl_SyncProduct(t *testing.T) {
	price := int64(500)
	f := newProductSearchUsecase(t)
	f.Product.FindByIDFunc = func(_ context.Context, _ *gorm.DB, product *entity.Product, id int64) error {
		*product = entity.Product{ID: id, Variants: []entity.ProductVariant{{Stock: 0}}}
		return nil
	}
	f.Product.AttachMinPricesFunc = func(_ context.Context, _ *gorm.DB, list *entity.ProductList) error {
		(*list)[0].MinPrice = &price
		return nil
	}
	f.Review.AttachReviewStatsFunc = func(_ context.Context, _ *gorm.DB, list *entity.ProductList) error {
		(*list)[0].ReviewStats = &entity.ProductReviewStats{AverageRating: 4.5, ReviewCount: 2}
		return nil
	}
	var doc dto.ProductSearchDocument
	f.Indexer.IndexProductFunc = func(_ context.Context, got dto.ProductSearchDocument) error {
		doc = got
		return nil
	}

	require.NoError(t, f.Usecase.SyncProduct(context.Background(), dto.ProductChangedEvent{ProductID: 7}))
	require.Equal(t, int64(7), doc.ID)
	require.Equal(t, price, *doc.Price)
	require.InDelta(t, 4.5, doc.AverageRating, 0)
	require.False(t, doc.InStock)
	require.Positive(t, doc.Version)

	f.Indexer.IndexProductFunc = func(context.Context, dto.ProductSearchDocument) error { return errors.New("es down") }
	err := f.Usecase.SyncProduct(context.Background(), dto.ProductChangedEvent{ProductID: 7})
	require.Error(t, err)
	require.False(t, errkit.IsNonRetryable(err), "a search outage must be retried")
	require.True(t, errkit.IsNonRetryable(f.Usecase.SyncProduct(context.Background(), dto.ProductChangedEvent{})))
}

func TestProductSearchUsecaseImpl_Reindex_SwallowsIndexerError(t *testing.T) {
	f := newProductSearchUsecase(t)
	f.Product.FindPageFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList, categoryID *int64, sellerID *int64, status string, onSale bool, cursor pagination.Cursor, hasCursor bool, limit int) error {
		*productList = entity.ProductList{{ID: 1, Name: "Phone", Status: entity.ProductStatusActive}}
		return nil
	}
	f.Indexer.IndexProductFunc = func(ctx context.Context, doc dto.ProductSearchDocument) error {
		return errors.New("es down")
	}

	res, err := f.Usecase.Reindex(context.Background())

	require.NoError(t, err)
	require.Equal(t, int64(0), res.Indexed)
}

func TestProductSearchUsecaseImpl_Search_RejectsInvertedPriceRange(t *testing.T) {
	f := newProductSearchUsecase(t)
	minPrice, maxPrice := int64(500), int64(100)
	_, err := f.Usecase.Search(context.Background(), dto.SearchProductsRequest{Query: "phone", MinPrice: &minPrice, MaxPrice: &maxPrice})
	require.Error(t, err)
}

func TestProductSearchUsecaseImpl_Search_RejectsInvalidSort(t *testing.T) {
	f := newProductSearchUsecase(t)
	_, err := f.Usecase.Search(context.Background(), dto.SearchProductsRequest{Query: "phone", Sort: "cheapest_first"})
	require.Error(t, err)
}

func TestProductSearchUsecaseImpl_Search_PassesFacetsAndFilters(t *testing.T) {
	f := newProductSearchUsecase(t)
	minRating := 4.5
	f.Indexer.SearchProductsFunc = func(ctx context.Context, req dto.SearchProductsRequest) (dto.SearchProductsResult, error) {
		require.Equal(t, dto.SearchProductsSortPriceAsc, req.Sort)
		require.True(t, req.InStock)
		require.Equal(t, &minRating, req.MinRating)
		return dto.SearchProductsResult{
			IDs:   []int64{1},
			Total: 1,
			Facets: dto.SearchFacets{
				Categories:  []dto.CategoryFacet{{CategoryID: 7, Count: 3}},
				PriceRanges: []dto.PriceRangeFacet{{To: new(int64), Count: 2}},
			},
		}, nil
	}
	f.Product.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList, ids []int64) error {
		*productList = entity.ProductList{{ID: 1, Name: "Phone", Status: entity.ProductStatusActive}}
		return nil
	}
	res, err := f.Usecase.Search(context.Background(), dto.SearchProductsRequest{Query: "phone", Sort: "price_asc", InStock: true, MinRating: &minRating})
	require.NoError(t, err)
	require.Len(t, res.Facets.Categories, 1)
	require.Equal(t, int64(7), res.Facets.Categories[0].CategoryID)
	require.Equal(t, &minRating, res.Facets.MinRating)
}
