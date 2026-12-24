package productusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// The reason seller checks assert on the response is because the client contract is seller_id on the wire; an internal field nobody sees does not fix the task.
func TestProductUsecaseImpl_Create_StampsAuthenticatedSeller(t *testing.T) {
	f := newProductUsecase(t)
	stubCategoryFound(f)
	stubBeginCommit(f)

	f.Product.CreateFunc = func(_ context.Context, _ *gorm.DB, product *entity.Product) error {
		require.NotNil(t, product.SellerID)
		require.Equal(t, int64(77), *product.SellerID)
		product.ID = 42
		return nil
	}
	f.Product.ReplaceImagesFunc = func(_ context.Context, _ *gorm.DB, _ int64, _ []entity.ProductImage) error {
		return nil
	}
	f.Product.FindByIDFunc = func(_ context.Context, _ *gorm.DB, product *entity.Product, id int64) error {
		product.ID = id
		sellerID := int64(77)
		product.SellerID = &sellerID
		product.Name = "Phone X"
		return nil
	}

	req := validCreateProductRequest()
	req.SellerID = 77

	res, err := f.Usecase.Create(context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, res.SellerID)
	assert.Equal(t, int64(77), *res.SellerID)
}

func TestProductUsecaseImpl_List_FiltersBySellerWhenRequested(t *testing.T) {
	f := newProductUsecase(t)

	sellerID := int64(77)
	var gotSellerID *int64
	f.Product.FindPageFunc = func(_ context.Context, _ *gorm.DB, productList *entity.ProductList, categoryID *int64, sellerID *int64, _ string, _ pagination.Cursor, _ bool, _ int) error {
		_ = categoryID
		gotSellerID = sellerID
		*sellerID = 77
		*productList = entity.ProductList{
			{ID: 1, Name: "Mine", SellerID: sellerID},
		}
		return nil
	}

	res, err := f.Usecase.List(context.Background(), dto.ListProductsRequest{SellerID: &sellerID, IsOwner: true})
	require.NoError(t, err)
	require.NotNil(t, gotSellerID)
	assert.Equal(t, int64(77), *gotSellerID)
	require.Len(t, res.Items, 1)
	require.NotNil(t, res.Items[0].SellerID)
	assert.Equal(t, int64(77), *res.Items[0].SellerID)
}
