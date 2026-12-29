package wishlistusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestWishlistUsecaseImpl_Add_Success(t *testing.T) {
	f := newWishlistUsecase(t)
	f.Wishlist.CreateFunc = func(ctx context.Context, db *gorm.DB, item *entity.WishlistItem) error {
		item.ID = 42
		require.Equal(t, int64(1), item.UserID)
		require.Equal(t, int64(5), item.ProductID)
		return nil
	}

	res, err := f.Usecase.Add(context.Background(), dto.AddWishlistItemRequest{UserID: 1, ProductID: 5})
	require.NoError(t, err)
	require.Equal(t, int64(42), res.ID)
	require.Equal(t, int64(5), res.ProductID)
}

func TestWishlistUsecaseImpl_Add_Fail_UnknownProduct(t *testing.T) {
	f := newWishlistUsecase(t)
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		err := errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		return errkit.AddFuncName(err, "wishlistusecase_test.TestWishlistUsecaseImpl_Add_Fail_UnknownProduct")
	}
	f.Wishlist.CreateFunc = func(ctx context.Context, db *gorm.DB, item *entity.WishlistItem) error {
		t.Fatal("must not insert for unknown product")
		return nil
	}

	_, err := f.Usecase.Add(context.Background(), dto.AddWishlistItemRequest{UserID: 1, ProductID: 999})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestWishlistUsecaseImpl_Add_Fail_Validation(t *testing.T) {
	f := newWishlistUsecase(t)

	_, err := f.Usecase.Add(context.Background(), dto.AddWishlistItemRequest{UserID: 1, ProductID: 0})
	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestWishlistUsecaseImpl_Remove_Idempotent(t *testing.T) {
	f := newWishlistUsecase(t)
	f.Wishlist.DeleteByUserIDAndProductIDFunc = func(ctx context.Context, db *gorm.DB, userID int64, productID int64) (int64, error) {
		require.Equal(t, int64(1), userID)
		require.Equal(t, int64(5), productID)
		return 0, nil
	}

	err := f.Usecase.Remove(context.Background(), dto.RemoveWishlistItemRequest{UserID: 1, ProductID: 5})
	require.NoError(t, err)
}

func TestWishlistUsecaseImpl_List_Success_PaginationAndHydration(t *testing.T) {
	f := newWishlistUsecase(t)
	now := time.Now()
	f.Wishlist.FindPageByUserIDFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.WishlistItemList, userID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
		require.Equal(t, 3, limit)
		*itemList = entity.WishlistItemList{
			{ID: 3, UserID: userID, ProductID: 30, CreatedAt: now},
			{ID: 2, UserID: userID, ProductID: 20, CreatedAt: now},
			{ID: 1, UserID: userID, ProductID: 10, CreatedAt: now},
		}
		return nil
	}
	f.Product.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList, ids []int64) error {
		require.Equal(t, []int64{30, 20}, ids)
		*productList = entity.ProductList{
			{ID: 20, Name: "Twenty", Status: entity.ProductStatusActive},
			{ID: 30, Name: "Thirty", Status: entity.ProductStatusActive},
		}
		return nil
	}

	res, err := f.Usecase.List(context.Background(), dto.ListWishlistRequest{UserID: 1, Limit: 2})
	require.NoError(t, err)
	require.Len(t, res.Items, 2)
	require.True(t, res.HasMore)
	require.NotEmpty(t, res.NextCursor)
	require.Equal(t, int64(30), res.Items[0].ProductID)
	require.NotNil(t, res.Items[0].Product)
	require.Equal(t, "Thirty", res.Items[0].Product.Name)
	require.NotNil(t, res.Items[1].Product)
	decoded, ok, derr := pagination.Decode(res.NextCursor)
	require.NoError(t, derr)
	require.True(t, ok)
	require.Equal(t, int64(2), decoded.ID)
}

func TestWishlistUsecaseImpl_List_MissingProductHydratesNil(t *testing.T) {
	f := newWishlistUsecase(t)
	f.Product.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList, ids []int64) error {
		return nil
	}

	res, err := f.Usecase.List(context.Background(), dto.ListWishlistRequest{UserID: 1})
	require.NoError(t, err)
	require.Len(t, res.Items, 1)
	require.Nil(t, res.Items[0].Product)
}

func TestWishlistUsecaseImpl_GetStatus_TrueAndFalse(t *testing.T) {
	f := newWishlistUsecase(t)
	f.Wishlist.FindByUserIDAndProductIDFunc = func(ctx context.Context, db *gorm.DB, item *entity.WishlistItem, userID int64, productID int64) error {
		item.ID = 7
		item.UserID = userID
		item.ProductID = productID
		return nil
	}

	res, err := f.Usecase.GetStatus(context.Background(), dto.GetWishlistStatusRequest{UserID: 1, ProductID: 5})
	require.NoError(t, err)
	require.True(t, res.Wishlisted)
	require.Equal(t, int64(5), res.ProductID)

	f.Wishlist.FindByUserIDAndProductIDFunc = func(ctx context.Context, db *gorm.DB, item *entity.WishlistItem, userID int64, productID int64) error {
		err := errkit.SetCode(errors.New("wishlist item not found"), http.StatusNotFound)
		return errkit.AddFuncName(err, "wishlistusecase_test.TestWishlistUsecaseImpl_GetStatus_TrueAndFalse")
	}

	res, err = f.Usecase.GetStatus(context.Background(), dto.GetWishlistStatusRequest{UserID: 1, ProductID: 5})
	require.NoError(t, err)
	require.False(t, res.Wishlisted)
}

func TestWishlistUsecaseImpl_GetStatus_Fail_UnknownProduct(t *testing.T) {
	f := newWishlistUsecase(t)
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		err := errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		return errkit.AddFuncName(err, "wishlistusecase_test.TestWishlistUsecaseImpl_GetStatus_Fail_UnknownProduct")
	}

	_, err := f.Usecase.GetStatus(context.Background(), dto.GetWishlistStatusRequest{UserID: 1, ProductID: 999})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestWishlistUsecaseImpl_HidesDrafts(t *testing.T) {
	seller := int64(7)
	f := newWishlistUsecase(t)
	f.Product.FindByIDFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		*product = entity.Product{ID: id, SellerID: &seller, Status: entity.ProductStatusDraft}
		return nil
	}
	f.Product.FindByIDsFunc = func(ctx context.Context, db *gorm.DB, productList *entity.ProductList, ids []int64) error {
		*productList = entity.ProductList{{ID: 5, SellerID: &seller, Status: entity.ProductStatusDraft}}
		return nil
	}
	f.Wishlist.CreateFunc = func(ctx context.Context, db *gorm.DB, item *entity.WishlistItem) error { return nil }
	f.Wishlist.FindByUserIDAndProductIDFunc = func(ctx context.Context, db *gorm.DB, item *entity.WishlistItem, userID int64, productID int64) error {
		return nil
	}
	f.Wishlist.FindPageByUserIDFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.WishlistItemList, userID int64, cursor pagination.Cursor, hasCursor bool, limit int) error {
		*itemList = entity.WishlistItemList{{ID: 1, UserID: userID, ProductID: 5}}
		return nil
	}

	for name, tc := range map[string]struct {
		actor   dto.Actor
		visible bool
	}{
		"buyer":  {dto.Actor{UserID: 1}, false},
		"seller": {dto.Actor{UserID: seller}, true},
		"admin":  {dto.Actor{UserID: 2, IsAdmin: true}, true},
	} {
		t.Run(name, func(t *testing.T) {
			_, addErr := f.Usecase.Add(context.Background(), dto.AddWishlistItemRequest{Actor: tc.actor, UserID: tc.actor.UserID, ProductID: 5})
			_, statusErr := f.Usecase.GetStatus(context.Background(), dto.GetWishlistStatusRequest{Actor: tc.actor, UserID: tc.actor.UserID, ProductID: 5})
			list, err := f.Usecase.List(context.Background(), dto.ListWishlistRequest{Actor: tc.actor, UserID: tc.actor.UserID})
			require.NoError(t, err)
			require.Len(t, list.Items, 1)
			require.Equal(t, tc.visible, list.Items[0].Product != nil)
			if tc.visible {
				require.NoError(t, addErr)
				require.NoError(t, statusErr)
				return
			}
			require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(addErr).HTTPCode)
			require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(statusErr).HTTPCode)
		})
	}
}
