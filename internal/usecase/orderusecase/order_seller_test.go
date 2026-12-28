package orderusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// The reason this asserts per item is because one order can span sellers, so each line must carry its own seller.
func TestOrderUsecaseImpl_Create_StampsSellerPerItem(t *testing.T) {
	f := newOrderUsecase(t)
	stubBeginCommit(f)
	stubAddressFound(t, f)
	stubCheckoutCart(t, f)
	stubVariantLocked(t, f, map[int64]int64{42: 12, 43: 3})

	f.Product.FindByIDForUpdateFunc = func(_ context.Context, _ *gorm.DB, product *entity.Product, id int64) error {
		product.Status = entity.ProductStatusActive
		product.ID = id
		if id == 7 {
			product.Name = "Phone X"
			sellerID := int64(77)
			product.SellerID = &sellerID
		} else {
			product.Name = "Phone Case"
			sellerID := int64(88)
			product.SellerID = &sellerID
		}
		return nil
	}
	f.Order.CreateFunc = func(_ context.Context, _ *gorm.DB, order *entity.Order) error {
		order.ID = 99
		return nil
	}
	f.Order.CreateItemsFunc = func(_ context.Context, _ *gorm.DB, itemList *entity.OrderItemList) error {
		require.Len(t, *itemList, 2)
		require.NotNil(t, (*itemList)[0].SellerID)
		require.NotNil(t, (*itemList)[1].SellerID)
		assert.Equal(t, int64(77), *(*itemList)[0].SellerID)
		assert.Equal(t, int64(88), *(*itemList)[1].SellerID)
		(*itemList)[0].ID = 100
		(*itemList)[1].ID = 101
		return nil
	}
	f.Order.CreateItemOptionsFunc = func(_ context.Context, _ *gorm.DB, _ *entity.OrderItemOptionList) error {
		return nil
	}
	f.Variant.DecrementStockFunc = func(_ context.Context, _ *gorm.DB, _ int64, _ int64) error {
		return nil
	}
	f.Cart.ClearItemsByCartIDFunc = func(_ context.Context, _ *gorm.DB, _ *entity.CartItemList) error {
		return nil
	}

	res, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5})
	require.NoError(t, err)
	require.Len(t, res.Items, 2)
	require.NotNil(t, res.Items[0].SellerID)
	require.NotNil(t, res.Items[1].SellerID)
	assert.Equal(t, int64(77), *res.Items[0].SellerID)
	assert.Equal(t, int64(88), *res.Items[1].SellerID)
}
