package cartusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func stubLiveAttach(f cartFakes) {
	f.Cart.AttachLiveDataFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList) error {
		for i := range *itemList {
			(*itemList)[i].Variant = &entity.ProductVariant{ID: (*itemList)[i].VariantID, ProductID: 7, SKU: "PHONE-RED-M", Price: 150000, Stock: 12, Product: &entity.Product{ID: 7, Name: "Phone X", Images: []entity.ProductImage{{ProductID: 7, ImageURL: "https://example.com/phone.jpg", Position: 0}}}}
		}
		return nil
	}
}

func stubCartFound(t *testing.T, f cartFakes, cartID int64) {
	t.Helper()
	f.Cart.FindOrCreateByUserIDFunc = func(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error {
		cart.ID = cartID
		cart.UserID = userID
		return nil
	}
}

func stubVariantFound(t *testing.T, f cartFakes, stock int64) {
	t.Helper()
	f.Variant.FindByIDFunc = func(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, id int64) error {
		variant.ID = id
		variant.ProductID = 7
		variant.SKU = "PHONE-RED-M"
		variant.Price = 150000
		variant.Stock = stock
		return nil
	}
	f.Variant.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, id int64) error {
		variant.ID = id
		variant.ProductID = 7
		variant.SKU = "PHONE-RED-M"
		variant.Price = 150000
		variant.Stock = stock
		return nil
	}
}

func TestCartUsecaseImpl_AddItem_Create_Success(t *testing.T) {
	f := newCartUsecase(t)
	stubBeginCommit(f)
	stubCartFound(t, f, 10)
	stubVariantFound(t, f, 12)
	f.Cart.UpsertItemFunc = func(ctx context.Context, db *gorm.DB, item *entity.CartItem) error {
		item.ID = 20
		require.Equal(t, int64(10), item.CartID)
		require.Equal(t, int64(42), item.VariantID)
		require.Equal(t, int64(1), item.Quantity)
		return nil
	}
	cartFindCalls := 0
	f.Cart.FindItemByCartAndVariantFunc = func(ctx context.Context, db *gorm.DB, item *entity.CartItem, cartID int64, variantID int64) error {
		cartFindCalls++
		if cartFindCalls == 1 {
			return gorm.ErrRecordNotFound
		}
		item.ID = 20
		item.CartID = cartID
		item.VariantID = variantID
		item.Quantity = 1
		return nil
	}
	stubLiveAttach(f)

	res, err := f.Usecase.AddItem(context.Background(), dto.AddCartItemRequest{UserID: 1, VariantID: 42})
	require.NoError(t, err)
	require.Equal(t, int64(20), res.ID)
	require.Equal(t, int64(7), res.ProductID)
	require.Equal(t, "Phone X", res.ProductName)
	require.Equal(t, int64(150000), res.Price)
	require.Equal(t, int64(150000), res.Subtotal)
	require.Equal(t, "https://example.com/phone.jpg", res.ImageURL)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestCartUsecaseImpl_AddItem_Merge_Success(t *testing.T) {
	f := newCartUsecase(t)
	stubBeginCommit(f)
	stubCartFound(t, f, 10)
	stubVariantFound(t, f, 12)
	f.Cart.FindItemByCartAndVariantFunc = func(ctx context.Context, db *gorm.DB, item *entity.CartItem, cartID int64, variantID int64) error {
		item.ID = 20
		item.CartID = cartID
		item.VariantID = variantID
		item.Quantity = 2
		return nil
	}
	updated := false
	f.Cart.UpdateItemFunc = func(ctx context.Context, db *gorm.DB, item *entity.CartItem) error {
		updated = true
		require.Equal(t, int64(5), item.Quantity)
		return nil
	}
	stubLiveAttach(f)

	res, err := f.Usecase.AddItem(context.Background(), dto.AddCartItemRequest{UserID: 1, VariantID: 42, Quantity: 3})
	require.NoError(t, err)
	require.True(t, updated)
	require.Equal(t, int64(5), res.Quantity)
	require.Equal(t, int64(750000), res.Subtotal)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestCartUsecaseImpl_AddItem_Fail_OwnProduct(t *testing.T) {
	f := newCartUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubCartFound(t, f, 10)
	stubVariantFound(t, f, 12)
	f.Cart.AttachLiveDataFunc = func(_ context.Context, _ *gorm.DB, itemList *entity.CartItemList) error {
		(*itemList)[0].Variant = &entity.ProductVariant{ID: 42, Product: &entity.Product{SellerID: new(int64(1))}}
		return nil
	}

	_, err := f.Usecase.AddItem(context.Background(), dto.AddCartItemRequest{UserID: 1, VariantID: 42, Quantity: 1})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestCartUsecaseImpl_AddItem_Fail_OutOfStock(t *testing.T) {
	f := newCartUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubCartFound(t, f, 10)
	stubVariantFound(t, f, 0)

	_, err := f.Usecase.AddItem(context.Background(), dto.AddCartItemRequest{UserID: 1, VariantID: 42})
	require.Error(t, err)
	require.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestCartUsecaseImpl_AddItem_Fail_MergedExceedsStock(t *testing.T) {
	f := newCartUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubCartFound(t, f, 10)
	stubVariantFound(t, f, 4)
	f.Cart.FindItemByCartAndVariantFunc = func(ctx context.Context, db *gorm.DB, item *entity.CartItem, cartID int64, variantID int64) error {
		item.ID = 20
		item.CartID = cartID
		item.VariantID = variantID
		item.Quantity = 3
		return nil
	}

	_, err := f.Usecase.AddItem(context.Background(), dto.AddCartItemRequest{UserID: 1, VariantID: 42, Quantity: 2})
	require.Error(t, err)
	require.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestCartUsecaseImpl_AddItem_Fail_VariantNotFound(t *testing.T) {
	f := newCartUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubCartFound(t, f, 10)
	f.Variant.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, id int64) error {
		return errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
	}

	_, err := f.Usecase.AddItem(context.Background(), dto.AddCartItemRequest{UserID: 1, VariantID: 999})
	require.Error(t, err)
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestCartUsecaseImpl_AddItem_Fail_NegativeQuantity(t *testing.T) {
	f := newCartUsecase(t)

	_, err := f.Usecase.AddItem(context.Background(), dto.AddCartItemRequest{UserID: 1, VariantID: 42, Quantity: -1})
	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestCartUsecaseImpl_AddItem_Fail_ZeroVariant(t *testing.T) {
	f := newCartUsecase(t)

	_, err := f.Usecase.AddItem(context.Background(), dto.AddCartItemRequest{UserID: 1})
	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestCartUsecaseImpl_UpdateItem_Success(t *testing.T) {
	f := newCartUsecase(t)
	f.Cart.FindItemByIDFunc = func(ctx context.Context, db *gorm.DB, item *entity.CartItem, id int64, userID int64) error {
		item.ID = id
		item.CartID = 10
		item.VariantID = 42
		item.Quantity = 1
		require.Equal(t, int64(1), userID)
		return nil
	}
	stubVariantFound(t, f, 12)
	f.Cart.UpdateItemFunc = func(ctx context.Context, db *gorm.DB, item *entity.CartItem) error {
		require.Equal(t, int64(7), item.Quantity)
		return nil
	}
	stubLiveAttach(f)

	res, err := f.Usecase.UpdateItem(context.Background(), dto.UpdateCartItemRequest{ID: 20, UserID: 1, Quantity: 7})
	require.NoError(t, err)
	require.Equal(t, int64(7), res.Quantity)
	require.Equal(t, int64(1050000), res.Subtotal)
}

func TestCartUsecaseImpl_UpdateItem_Fail_ExceedsStock(t *testing.T) {
	f := newCartUsecase(t)
	f.Cart.FindItemByIDFunc = func(ctx context.Context, db *gorm.DB, item *entity.CartItem, id int64, userID int64) error {
		item.ID = id
		item.VariantID = 42
		return nil
	}
	stubVariantFound(t, f, 3)

	_, err := f.Usecase.UpdateItem(context.Background(), dto.UpdateCartItemRequest{ID: 20, UserID: 1, Quantity: 9})
	require.Error(t, err)
	require.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}

func TestCartUsecaseImpl_UpdateItem_Fail_NotFound(t *testing.T) {
	f := newCartUsecase(t)
	f.Cart.FindItemByIDFunc = func(ctx context.Context, db *gorm.DB, item *entity.CartItem, id int64, userID int64) error {
		return errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
	}

	_, err := f.Usecase.UpdateItem(context.Background(), dto.UpdateCartItemRequest{ID: 999, UserID: 1, Quantity: 2})
	require.Error(t, err)
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestCartUsecaseImpl_DeleteItem_Success(t *testing.T) {
	f := newCartUsecase(t)
	f.Cart.FindItemByIDFunc = func(ctx context.Context, db *gorm.DB, item *entity.CartItem, id int64, userID int64) error {
		item.ID = id
		item.CartID = 10
		return nil
	}
	f.Cart.DeleteItemFunc = func(ctx context.Context, db *gorm.DB, item *entity.CartItem) error {
		require.Equal(t, int64(20), item.ID)
		return nil
	}

	err := f.Usecase.DeleteItem(context.Background(), dto.DeleteCartItemRequest{ID: 20, UserID: 1})
	require.NoError(t, err)
}

func TestCartUsecaseImpl_GetCart_Success_TotalComputed(t *testing.T) {
	f := newCartUsecase(t)
	f.Cart.FindByUserIDFunc = func(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error {
		cart.ID = 10
		cart.UserID = userID
		return nil
	}
	f.Cart.FindItemsByCartIDFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList, cartID int64) error {
		require.Equal(t, int64(10), cartID)
		*itemList = entity.CartItemList{
			{ID: 20, CartID: 10, VariantID: 42, Quantity: 2},
			{ID: 21, CartID: 10, VariantID: 43, Quantity: 1},
		}
		return nil
	}
	f.Cart.AttachLiveDataFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList) error {
		prices := map[int64]int64{42: 150000, 43: 20000}
		for i := range *itemList {
			(*itemList)[i].Variant = &entity.ProductVariant{ID: (*itemList)[i].VariantID, ProductID: 7, Price: prices[(*itemList)[i].VariantID], Stock: 12, Product: &entity.Product{ID: 7, Name: "Phone X"}}
		}
		return nil
	}

	res, err := f.Usecase.GetCart(context.Background(), dto.GetCartRequest{UserID: 1})
	require.NoError(t, err)
	require.Equal(t, int64(10), res.ID)
	require.Len(t, res.Items, 2)
	require.Equal(t, int64(300000), res.Items[0].Subtotal)
	require.Equal(t, int64(320000), res.Total)
}

func TestCartUsecaseImpl_GetCart_NoCart_Empty(t *testing.T) {
	f := newCartUsecase(t)
	f.Cart.FindByUserIDFunc = func(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error {
		return gorm.ErrRecordNotFound
	}

	res, err := f.Usecase.GetCart(context.Background(), dto.GetCartRequest{UserID: 1})
	require.NoError(t, err)
	require.Empty(t, res.Items)
	require.Equal(t, int64(0), res.Total)
}

func TestCartUsecaseImpl_AddItem_Fail_FirstAddExceedsStock(t *testing.T) {
	f := newCartUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubCartFound(t, f, 10)
	stubVariantFound(t, f, 5)

	_, err := f.Usecase.AddItem(context.Background(), dto.AddCartItemRequest{UserID: 1, VariantID: 42, Quantity: 99})
	require.Error(t, err)
	require.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestCartUsecaseImpl_GetCart_ShowsDeletedVariantAsUnavailable(t *testing.T) {
	f := newCartUsecase(t)
	f.Cart.FindByUserIDFunc = func(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error {
		cart.ID = 10
		cart.UserID = userID
		return nil
	}
	f.Cart.FindItemsByCartIDFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList, cartID int64) error {
		*itemList = entity.CartItemList{
			{ID: 20, CartID: 10, VariantID: 42, Quantity: 2},
			{ID: 21, CartID: 10, VariantID: 43, Quantity: 5},
		}
		return nil
	}
	f.Cart.AttachLiveDataFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList) error {
		(*itemList)[0].Variant = &entity.ProductVariant{ID: 42, ProductID: 7, Price: 150000, Stock: 12, Product: &entity.Product{ID: 7, Name: "Phone X"}}
		return nil
	}

	res, err := f.Usecase.GetCart(context.Background(), dto.GetCartRequest{UserID: 1})
	require.NoError(t, err)
	require.Len(t, res.Items, 2)
	require.False(t, res.Items[0].Unavailable)
	require.True(t, res.Items[1].Unavailable)
	require.Equal(t, int64(21), res.Items[1].ID)
	require.Equal(t, int64(300000), res.Total)
}

func TestCartUsecaseImpl_GetCart_Fail_Repository(t *testing.T) {
	f := newCartUsecase(t)
	f.Cart.FindByUserIDFunc = func(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error {
		return assert.AnError
	}

	_, err := f.Usecase.GetCart(context.Background(), dto.GetCartRequest{UserID: 1})
	require.Error(t, err)
	require.ErrorIs(t, err, assert.AnError)
}

func stubPreviewCart(t *testing.T, f cartFakes) {
	t.Helper()
	f.Cart.FindByUserIDFunc = func(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error {
		cart.ID = 10
		cart.UserID = userID
		return nil
	}
	f.Cart.FindItemsByCartIDFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList, cartID int64) error {
		*itemList = entity.CartItemList{
			{ID: 20, CartID: 10, VariantID: 42, Quantity: 2},
			{ID: 21, CartID: 10, VariantID: 43, Quantity: 1},
		}
		return nil
	}
	f.Cart.AttachLiveDataFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList) error {
		prices := map[int64]int64{42: 150000, 43: 50000}
		for i := range *itemList {
			(*itemList)[i].Variant = &entity.ProductVariant{ID: (*itemList)[i].VariantID, ProductID: 7, Price: prices[(*itemList)[i].VariantID], Stock: 12, Product: &entity.Product{ID: 7, Name: "Phone X"}}
		}
		return nil
	}
}

func TestCartUsecaseImpl_Preview_NoVoucher(t *testing.T) {
	f := newCartUsecase(t)
	stubPreviewCart(t, f)

	res, err := f.Usecase.Preview(context.Background(), dto.CartPreviewRequest{UserID: 1})

	require.NoError(t, err)
	require.Equal(t, int64(350000), res.Subtotal)
	require.Equal(t, int64(0), res.DiscountAmount)
	require.Equal(t, int64(350000), res.Total)
}

func TestCartUsecaseImpl_Preview_OnlyChosenItems(t *testing.T) {
	f := newCartUsecase(t)
	stubPreviewCart(t, f)

	res, err := f.Usecase.Preview(context.Background(), dto.CartPreviewRequest{UserID: 1, ItemIDs: []int64{21}})
	require.NoError(t, err)
	require.Equal(t, int64(50000), res.Total)

	_, err = f.Usecase.Preview(context.Background(), dto.CartPreviewRequest{UserID: 1, ItemIDs: []int64{21, 99}})
	require.ErrorContains(t, err, "cart changed during checkout")
}

func TestCartUsecaseImpl_Preview_WithAmountVoucher(t *testing.T) {
	f := newCartUsecase(t)
	stubPreviewCart(t, f)
	f.Voucher.FindByCodeFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, code string) error {
		*voucher = entity.Voucher{ID: 11, Code: "SAVE10", DiscountType: "amount", DiscountValue: 50000, MinSpend: 100000, UsageLimit: 100, ExpiresAt: time.Now().Add(24 * time.Hour)}
		return nil
	}

	res, err := f.Usecase.Preview(context.Background(), dto.CartPreviewRequest{UserID: 1, VoucherCode: "SAVE10"})

	require.NoError(t, err)
	require.Equal(t, int64(350000), res.Subtotal)
	require.Equal(t, int64(50000), res.DiscountAmount)
	require.Equal(t, int64(300000), res.Total)
}

func TestCartUsecaseImpl_Preview_Fail_VoucherBelowMinSpend(t *testing.T) {
	f := newCartUsecase(t)
	stubPreviewCart(t, f)
	f.Voucher.FindByCodeFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, code string) error {
		*voucher = entity.Voucher{ID: 11, Code: "BIG10", DiscountType: "amount", DiscountValue: 50000, MinSpend: 1000000, ExpiresAt: time.Now().Add(24 * time.Hour)}
		return nil
	}

	_, err := f.Usecase.Preview(context.Background(), dto.CartPreviewRequest{UserID: 1, VoucherCode: "BIG10"})

	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestCartUsecaseImpl_Preview_FlashSale_Split(t *testing.T) {
	f := newCartUsecase(t)
	stubPreviewCart(t, f)
	flashPrice := int64(100000)
	flashAvailable := int64(1)
	linkID := int64(9)
	f.Flash.AttachActiveForVariantsFunc = func(ctx context.Context, db *gorm.DB, variantList *entity.ProductVariantList, now time.Time) error {
		for i := range *variantList {
			if (*variantList)[i].ID == 42 {
				(*variantList)[i].FlashSaleLinkID = &linkID
				(*variantList)[i].FlashSalePriceVal = &flashPrice
				(*variantList)[i].FlashSaleAvailable = &flashAvailable
			}
		}
		return nil
	}

	res, err := f.Usecase.Preview(context.Background(), dto.CartPreviewRequest{UserID: 1})

	require.NoError(t, err)
	require.Equal(t, int64(300000), res.Subtotal)
	require.Equal(t, int64(300000), res.Total)
}

func TestCartUsecaseImpl_Preview_NoCart_Empty(t *testing.T) {
	f := newCartUsecase(t)
	f.Cart.FindByUserIDFunc = func(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error {
		return gorm.ErrRecordNotFound
	}

	res, err := f.Usecase.Preview(context.Background(), dto.CartPreviewRequest{UserID: 1})

	require.NoError(t, err)
	require.Equal(t, dto.CartPreviewResponse{Shipping: []dto.ShippingQuote{}}, res)
}

func TestCartUsecaseImpl_Preview_Fail_VoucherExpired(t *testing.T) {
	f := newCartUsecase(t)
	stubPreviewCart(t, f)
	f.Voucher.FindByCodeFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, code string) error {
		*voucher = entity.Voucher{ID: 11, Code: "OLD10", DiscountType: "amount", DiscountValue: 50000, ExpiresAt: time.Now().Add(-time.Hour)}
		return nil
	}

	_, err := f.Usecase.Preview(context.Background(), dto.CartPreviewRequest{UserID: 1, VoucherCode: "OLD10"})

	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestCartUsecaseImpl_Preview_Fail_VoucherNotFound(t *testing.T) {
	f := newCartUsecase(t)
	stubPreviewCart(t, f)
	f.Voucher.FindByCodeFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, code string) error {
		return errkit.SetCode(errors.New("record not found"), http.StatusNotFound)
	}

	_, err := f.Usecase.Preview(context.Background(), dto.CartPreviewRequest{UserID: 1, VoucherCode: "NOPE"})

	require.Error(t, err)
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestCartUsecaseImpl_Preview_AmountDiscountCappedAtSubtotal(t *testing.T) {
	f := newCartUsecase(t)
	stubPreviewCart(t, f)
	f.Voucher.FindByCodeFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, code string) error {
		*voucher = entity.Voucher{ID: 11, Code: "BIGAMT", DiscountType: "amount", DiscountValue: 999999999, ExpiresAt: time.Now().Add(24 * time.Hour)}
		return nil
	}

	res, err := f.Usecase.Preview(context.Background(), dto.CartPreviewRequest{UserID: 1, VoucherCode: "BIGAMT"})

	require.NoError(t, err)
	require.Equal(t, int64(350000), res.Subtotal)
	require.Equal(t, int64(350000), res.DiscountAmount)
	require.Equal(t, int64(0), res.Total)
}

func TestCartUsecaseImpl_Preview_FlashSubtotalOverflowGuard(t *testing.T) {
	f := newCartUsecase(t)
	stubPreviewCart(t, f)
	f.Cart.AttachLiveDataFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList) error {
		prices := map[int64]int64{42: 9223372036854775807, 43: 9223372036854775807}
		for i := range *itemList {
			(*itemList)[i].Variant = &entity.ProductVariant{ID: (*itemList)[i].VariantID, ProductID: 7, Price: prices[(*itemList)[i].VariantID], Stock: 999999999, Product: &entity.Product{ID: 7, Name: "Phone X"}}
		}
		return nil
	}

	_, err := f.Usecase.Preview(context.Background(), dto.CartPreviewRequest{UserID: 1})

	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestCartUsecaseImpl_Preview_Shipping(t *testing.T) {
	seller := int64(77)
	for name, tc := range map[string]struct {
		addressID int64
		code      string
		grams     int64
		want      []int64
		message   string
	}{
		"no address yet":   {0, "", 600, nil, ""},
		"default courier":  {5, "", 600, []int64{50000, 25000}, ""},
		"chosen courier":   {5, "sicepat_halu", 600, []int64{40000, 25000}, ""},
		"unknown courier":  {5, "pigeon", 600, nil, "unknown shipping option"},
		"parcel too heavy": {5, "", entity.MaxParcelGrams, nil, "order is too heavy"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newCartUsecase(t)
			stubPreviewCart(t, f)
			attach := f.Cart.AttachLiveDataFunc
			f.Cart.AttachLiveDataFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList) error {
				require.NoError(t, attach(ctx, db, itemList))
				(*itemList)[0].Variant.Product = &entity.Product{SellerID: &seller, Seller: &entity.User{Name: "Lamp shop"}, WeightGrams: tc.grams}
				return nil
			}
			f.Address.FindByIDFunc = func(_ context.Context, _ *gorm.DB, address *entity.Address, id int64, userID int64) error {
				require.Equal(t, []int64{5, 1}, []int64{id, userID})
				address.Province = "Lampung"
				return nil
			}
			req := dto.CartPreviewRequest{UserID: 1, AddressID: tc.addressID}
			if tc.code != "" {
				req.Shipping = []dto.ShippingChoice{{SellerID: seller, Code: tc.code}}
			}

			res, err := f.Usecase.Preview(context.Background(), req)
			if tc.message != "" {
				require.Error(t, err)
				require.Equal(t, tc.message, errkit.GetHTTPError(err).Message)
				return
			}
			require.NoError(t, err)
			require.Len(t, res.Shipping, len(tc.want))
			var sum int64
			for i, cost := range tc.want {
				require.Equal(t, cost, res.Shipping[i].Cost)
				require.Len(t, res.Shipping[i].Options, 3)
				sum += cost
			}
			if tc.want != nil {
				require.Equal(t, []any{seller, "Lamp shop", int64(1200)}, []any{res.Shipping[0].SellerID, res.Shipping[0].SellerName, res.Shipping[0].WeightGrams})
				require.Equal(t, int64(0), res.Shipping[1].SellerID, "the platform has its own parcel")
			}
			require.Equal(t, sum, res.ShippingCost)
			require.Equal(t, int64(350000)+sum, res.Total)
		})
	}
}

func TestCartUsecaseImpl_Preview_ShopVoucherAndUserLimit(t *testing.T) {
	for name, tc := range map[string]struct {
		sellerID *int64
		minSpend int64
		used     int64
		discount int64
		status   int
	}{
		"platform voucher covers all":   {nil, 300, 0, 30, http.StatusOK},
		"shop voucher covers own items": {new(int64(7)), 200, 0, 20, http.StatusOK},
		"minimum counts own items only": {new(int64(7)), 201, 0, 0, http.StatusBadRequest},
		"shop without items":            {new(int64(9)), 0, 0, 0, http.StatusBadRequest},
		"already used":                  {nil, 0, 1, 0, http.StatusConflict},
	} {
		t.Run(name, func(t *testing.T) {
			f := newCartUsecase(t)
			stubPreviewCart(t, f)
			f.Cart.AttachLiveDataFunc = func(_ context.Context, _ *gorm.DB, itemList *entity.CartItemList) error {
				for i, sellerID := range []int64{7, 8} {
					(*itemList)[i].Variant = &entity.ProductVariant{ID: (*itemList)[i].VariantID, Price: 100, Stock: 9, Product: &entity.Product{SellerID: &sellerID}}
				}
				return nil
			}
			f.Voucher.FindByCodeFunc = func(_ context.Context, _ *gorm.DB, voucher *entity.Voucher, _ string) error {
				*voucher = entity.Voucher{ID: 3, SellerID: tc.sellerID, DiscountType: "percent", DiscountValue: 10, MinSpend: tc.minSpend, PerUserLimit: 1, ExpiresAt: time.Now().Add(time.Hour)}
				return nil
			}
			f.Voucher.CountUserRedemptionsFunc = func(_ context.Context, _ *gorm.DB, count *int64, _ int64, _ int64) error {
				*count = tc.used
				return nil
			}
			res, err := f.Usecase.Preview(context.Background(), dto.CartPreviewRequest{UserID: 1, VoucherCode: "X"})
			if tc.status != http.StatusOK {
				require.Equal(t, tc.status, errkit.GetHTTPError(err).HTTPCode)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.discount, res.DiscountAmount)
		})
	}
}

func TestCartUsecaseImpl_AddItem_Fail_DraftProduct(t *testing.T) {
	f := newCartUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	f.Cart.FindOrCreateByUserIDFunc = func(context.Context, *gorm.DB, *entity.Cart, int64) error { return nil }
	f.Variant.FindByIDForUpdateFunc = func(_ context.Context, _ *gorm.DB, variant *entity.ProductVariant, id int64) error {
		*variant = entity.ProductVariant{ID: id, Stock: 9}
		return nil
	}
	f.Cart.AttachLiveDataFunc = func(context.Context, *gorm.DB, *entity.CartItemList) error { return nil }

	_, err := f.Usecase.AddItem(context.Background(), dto.AddCartItemRequest{UserID: 1, VariantID: 42, Quantity: 1})
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestCartUsecaseImpl_ListVouchers(t *testing.T) {
	f := newCartUsecase(t)
	stubPreviewCart(t, f)
	later := time.Now().Add(time.Hour)
	f.Voucher.FindUsableFunc = func(_ context.Context, _ *gorm.DB, voucherList *entity.VoucherList, _ []int64, userID int64, _ time.Time, _ int) error {
		require.Equal(t, int64(1), userID)
		*voucherList = entity.VoucherList{
			{ID: 1, Code: "TOOBIG", DiscountType: entity.VoucherDiscountAmount, DiscountValue: 90000, MinSpend: 900000, ExpiresAt: later},
			{ID: 2, Code: "SMALL", DiscountType: entity.VoucherDiscountAmount, DiscountValue: 5000, ExpiresAt: later},
			{ID: 3, Code: "TEN", DiscountType: entity.VoucherDiscountPercent, DiscountValue: 10, ExpiresAt: later},
			{ID: 4, Code: "SHIP", DiscountType: entity.VoucherDiscountShipping, DiscountValue: 9000, ExpiresAt: later},
		}
		return nil
	}

	res, err := f.Usecase.ListVouchers(context.Background(), dto.ListCartVouchersRequest{UserID: 1})

	require.NoError(t, err)
	codes, savings := []string{}, []int64{}
	for _, item := range res.Items {
		codes, savings = append(codes, item.Code), append(savings, item.Saving)
	}
	require.Equal(t, []string{"TEN", "SHIP", "SMALL", "TOOBIG"}, codes)
	require.Equal(t, []int64{35000, 9000, 5000, 0}, savings)
	require.Equal(t, "voucher minimum spend not met", res.Items[3].Reason)
}

func TestCartUsecaseImpl_ListVouchers_Fail(t *testing.T) {
	f := newCartUsecase(t)
	_, err := f.Usecase.ListVouchers(context.Background(), dto.ListCartVouchersRequest{})
	require.Error(t, err)

	stubPreviewCart(t, f)
	f.Voucher.FindUsableFunc = func(context.Context, *gorm.DB, *entity.VoucherList, []int64, int64, time.Time, int) error {
		return errors.New("db down")
	}
	_, err = f.Usecase.ListVouchers(context.Background(), dto.ListCartVouchersRequest{UserID: 1})
	require.Error(t, err)
}
