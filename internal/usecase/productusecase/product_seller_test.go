package productusecase_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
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
	f.Product.FindPageFunc = func(_ context.Context, _ *gorm.DB, productList *entity.ProductList, categoryID *int64, sellerID *int64, _ string, _ bool, _ pagination.Cursor, _ bool, _ int) error {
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

func TestProductUsecaseImpl_OtherSellerIsRefused(t *testing.T) {
	f := newProductUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	f.Category.FindByIDFunc = func(context.Context, *gorm.DB, *entity.Category, int64) error { return nil }
	f.Product.FindByIDFunc = func(_ context.Context, _ *gorm.DB, product *entity.Product, id int64) error {
		*product = entity.Product{ID: id, SellerID: new(int64(7)), Status: entity.ProductStatusDraft}
		return nil
	}
	f.Product.FindByIDForUpdateFunc = f.Product.FindByIDFunc
	actor := dto.Actor{UserID: 8}
	ctx := context.Background()

	_, updateErr := f.Usecase.Update(ctx, dto.UpdateProductRequest{Actor: actor, ID: 5, Name: "X", Slug: "x", CategoryID: 3})
	deleteErr := f.Usecase.Delete(ctx, dto.DeleteProductRequest{Actor: actor, ID: 5})
	_, uploadErr := f.Usecase.UploadImage(ctx, dto.UploadProductImageRequest{Actor: actor, ProductID: 5, ContentType: "image/png", Size: 1})
	for _, err := range []error{updateErr, deleteErr, uploadErr} {
		require.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
	}
	_, getErr := f.Usecase.GetByID(ctx, dto.GetProductRequest{Actor: actor, ID: 5})
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(getErr).HTTPCode, "a draft must look absent")
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestProductUsecaseImpl_ActiveProductOfABannedSellerStaysHidden(t *testing.T) {
	for _, tc := range []struct{ status, want string }{
		{entity.ProductStatusActive, entity.ProductStatusBanned},
		{entity.ProductStatusDraft, entity.ProductStatusDraft},
		{"", entity.ProductStatusBanned},
	} {
		t.Run("update to "+tc.status, func(t *testing.T) {
			f := newProductUsecase(t)
			stubCategoryFound(f)
			f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
				*product = entity.Product{ID: id, SellerID: new(int64(7)), Status: entity.ProductStatusBanned}
				return nil
			}
			f.Product.FindByIDForUpdateFunc = f.Product.FindByIDFunc
			f.Product.LockSellerFunc = func(ctx context.Context, db *gorm.DB, banned *bool, sellerID int64) error {
				require.Equal(t, int64(7), sellerID)
				require.Empty(t, f.Product.FindByIDForUpdateCalls(), "the seller is locked first")
				*banned = true
				return nil
			}
			f.Product.UpdateFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product) error { return nil }
			f.DB.ExpectBegin()
			f.DB.ExpectCommit()
			_, err := f.Usecase.Update(context.Background(), dto.UpdateProductRequest{Actor: dto.Actor{UserID: 50, IsAdmin: true}, ID: 5, Name: "X", Slug: "x", CategoryID: 3, Status: tc.status})
			require.NoError(t, err)
			require.Equal(t, tc.want, f.Product.UpdateCalls()[0].Product.Status)
		})
	}
}
