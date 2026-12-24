package productsearchusecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestProductSearchUsecaseImpl_Search_GuestHidesDraftsAndPreservesOrder(t *testing.T) {
	f := newProductSearchUsecase(t)
	f.Indexer.SearchProductsFunc = func(ctx context.Context, req dto.SearchProductsRequest) ([]int64, int64, error) {
		require.False(t, req.IsOwner)
		return []int64{2, 1, 3}, 3, nil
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
	f.Indexer.SearchProductsFunc = func(ctx context.Context, req dto.SearchProductsRequest) ([]int64, int64, error) {
		require.True(t, req.IsOwner)
		return []int64{3}, 1, nil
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
	f.Indexer.SearchProductsFunc = func(ctx context.Context, req dto.SearchProductsRequest) ([]int64, int64, error) {
		require.Equal(t, 100, req.Limit)
		return []int64{}, 0, nil
	}

	res, err := f.Usecase.Search(context.Background(), dto.SearchProductsRequest{Query: "phone", Limit: 999})

	require.NoError(t, err)
	require.Equal(t, 100, res.Limit)
	require.Empty(t, res.Items)
}

func TestProductSearchUsecaseImpl_Search_IndexerError(t *testing.T) {
	f := newProductSearchUsecase(t)
	f.Indexer.SearchProductsFunc = func(ctx context.Context, req dto.SearchProductsRequest) ([]int64, int64, error) {
		return nil, 0, errors.New("es down")
	}

	_, err := f.Usecase.Search(context.Background(), dto.SearchProductsRequest{Query: "phone"})

	require.Error(t, err)
}

func TestProductSearchUsecaseImpl_Reindex_PagesAllProducts(t *testing.T) {
	f := newProductSearchUsecase(t)
	calls := 0
	f.Product.FindPageFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList, categoryID *int64, sellerID *int64, status string, cursor pagination.Cursor, hasCursor bool, limit int) error {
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

func TestProductSearchUsecaseImpl_Reindex_SwallowsIndexerError(t *testing.T) {
	f := newProductSearchUsecase(t)
	f.Product.FindPageFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList, categoryID *int64, sellerID *int64, status string, cursor pagination.Cursor, hasCursor bool, limit int) error {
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
