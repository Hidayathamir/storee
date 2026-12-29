package orderusecase_test

import (
	"context"
	"errors"
	"fmt"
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

func stubAddressFound(t *testing.T, f orderFakes) {
	t.Helper()
	f.Address.FindByIDFunc = func(ctx context.Context, db *gorm.DB, address *entity.Address, id int64, userID int64) error {
		require.Equal(t, int64(5), id)
		require.Equal(t, int64(1), userID)
		address.ID = id
		address.UserID = userID
		address.Province = "DKI Jakarta"
		return nil
	}
}

func stubCheckoutCart(t *testing.T, f orderFakes) {
	t.Helper()
	f.Cart.FindByUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error {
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
	f.Product.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.Status = entity.ProductStatusActive
		product.ID = id
		if id == 7 {
			product.Name = "Phone X"
			product.Images = []entity.ProductImage{{ProductID: 7, ImageURL: "https://example.com/phone.jpg", Position: 0}}
		} else {
			product.Name = "Phone Case"
		}
		return nil
	}
}

func stubVariantLocked(t *testing.T, f orderFakes, stockByVariant map[int64]int64) {
	t.Helper()
	f.Variant.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, id int64) error {
		variant.ID = id
		variant.Stock = stockByVariant[id]
		if id == 42 {
			variant.ProductID = 7
			variant.SKU = "PHONE-RED-M"
			variant.Price = 150000
			variant.Options = []entity.ProductVariantOption{{VariantID: 42, OptionName: "color", OptionValue: "red"}}
		} else {
			variant.ProductID = 8
			variant.SKU = "CASE-BLUE"
			variant.Price = 50000
			variant.Options = []entity.ProductVariantOption{{VariantID: 43, OptionName: "color", OptionValue: "blue"}}
		}
		return nil
	}
}

func TestOrderUsecaseImpl_Create_Success_SnapshotsAndDecrements(t *testing.T) {
	f := newOrderUsecase(t)
	stubBeginCommit(f)
	stubAddressFound(t, f)
	stubCheckoutCart(t, f)
	stubVariantLocked(t, f, map[int64]int64{42: 12, 43: 3})

	f.Order.CreateFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order) error {
		order.ID = 99
		require.Equal(t, int64(1), order.UserID)
		require.Equal(t, int64(5), order.AddressID)
		require.Equal(t, entity.OrderStatusPendingPayment, order.Status)
		require.Equal(t, int64(362000), order.Total)
		require.Equal(t, []any{int64(12000), "JNE", "REG", int64(350000)}, []any{order.ShippingCost, order.ShippingCourier, order.ShippingService, order.SellerAmount})
		return nil
	}
	f.Order.CreateItemsFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.OrderItemList) error {
		require.Len(t, *itemList, 2)
		require.Equal(t, int64(99), (*itemList)[0].OrderID)
		require.Equal(t, "Phone X", (*itemList)[0].ProductName)
		require.Equal(t, "https://example.com/phone.jpg", (*itemList)[0].ImageURL)
		require.Equal(t, "", (*itemList)[1].ImageURL)
		require.Equal(t, "PHONE-RED-M", (*itemList)[0].VariantSKU)
		require.Equal(t, int64(150000), (*itemList)[0].UnitPrice)
		(*itemList)[0].ID = 100
		(*itemList)[1].ID = 101
		return nil
	}
	f.Order.CreateItemOptionsFunc = func(ctx context.Context, db *gorm.DB, optionList *entity.OrderItemOptionList) error {
		require.Len(t, *optionList, 2)
		require.Equal(t, int64(100), (*optionList)[0].OrderItemID)
		require.Equal(t, "color", (*optionList)[0].OptionName)
		require.Equal(t, int64(101), (*optionList)[1].OrderItemID)
		require.Equal(t, "blue", (*optionList)[1].OptionValue)
		return nil
	}
	decremented := map[int64]int64{}
	f.Variant.DecrementStockFunc = func(ctx context.Context, db *gorm.DB, variantID int64, quantity int64) error {
		decremented[variantID] = quantity
		return nil
	}
	cleared := false
	f.Cart.ClearItemsByCartIDFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList) error {
		cleared = true
		require.Len(t, *itemList, 2)
		return nil
	}

	placed, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5})
	require.NoError(t, err)
	require.Len(t, placed.Orders, 1)
	res := placed.Orders[0]
	require.Equal(t, int64(99), res.ID)
	require.Equal(t, entity.OrderStatusPendingPayment, res.Status)
	require.Equal(t, int64(362000), res.Total)
	require.Len(t, res.Items, 2)
	require.Equal(t, "Phone X", res.Items[0].ProductName)
	require.Equal(t, "https://example.com/phone.jpg", res.Items[0].ImageURL)
	require.Equal(t, int64(150000), res.Items[0].UnitPrice)
	require.Equal(t, int64(300000), res.Items[0].Subtotal)
	require.Equal(t, []dto.VariantOption{{Name: "color", Value: "red"}}, res.Items[0].Options)
	require.Equal(t, []dto.VariantOption{{Name: "color", Value: "blue"}}, res.Items[1].Options)
	require.Equal(t, int64(2), decremented[42])
	require.Equal(t, int64(1), decremented[43])
	require.True(t, cleared)
	require.NoError(t, f.DB.ExpectationsWereMet())
	changed := f.Changed.SendProductChangedCalls()
	require.Len(t, changed, 2, "a sale changes the stock that search shows")
	require.Equal(t, []int64{7, 8}, []int64{changed[0].Event.ProductID, changed[1].Event.ProductID})
}

func TestOrderUsecaseImpl_Create_Fail_EmptyCartNoRow(t *testing.T) {
	f := newOrderUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubAddressFound(t, f)
	f.Cart.FindByUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error {
		return gorm.ErrRecordNotFound
	}

	_, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5})
	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestOrderUsecaseImpl_Create_Fail_EmptyCartNoItems(t *testing.T) {
	f := newOrderUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubAddressFound(t, f)
	f.Cart.FindByUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error {
		cart.ID = 10
		cart.UserID = userID
		return nil
	}
	f.Cart.FindItemsByCartIDFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList, cartID int64) error {
		*itemList = entity.CartItemList{}
		return nil
	}

	_, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5})
	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestOrderUsecaseImpl_Create_Fail_SoftDeletedVariant(t *testing.T) {
	f := newOrderUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubAddressFound(t, f)
	stubCheckoutCart(t, f)
	f.Variant.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, id int64) error {
		err := errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		return errkit.AddFuncName(err, "orderusecase_test.TestOrderUsecaseImpl_Create_Fail_SoftDeletedVariant")
	}

	_, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

// TestOrderUsecaseImpl_Create_LocksProductsInIDOrder uses variants 1..4 of products 9, 8, 8 and 9. Locking products in variant
// order would take 9 before 8 here, and 8 before 9 for a cart with only 2 and 4.
func TestOrderUsecaseImpl_Create_LocksProductsInIDOrder(t *testing.T) {
	f := newOrderUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubAddressFound(t, f)
	stubCheckoutCart(t, f)
	f.Cart.FindItemsByCartIDFunc = func(_ context.Context, _ *gorm.DB, itemList *entity.CartItemList, _ int64) error {
		for _, id := range []int64{3, 1, 4, 2} {
			*itemList = append(*itemList, entity.CartItem{ID: id, CartID: 10, VariantID: id, Quantity: 1})
		}
		return nil
	}
	var locks []string
	f.Variant.FindByIDForUpdateFunc = func(_ context.Context, _ *gorm.DB, variant *entity.ProductVariant, id int64) error {
		locks = append(locks, fmt.Sprintf("variant %d", id))
		*variant = entity.ProductVariant{ID: id, ProductID: map[int64]int64{1: 9, 2: 8, 3: 8, 4: 9}[id], Stock: 5}
		return nil
	}
	f.Product.FindByIDForUpdateFunc = func(_ context.Context, _ *gorm.DB, product *entity.Product, id int64) error {
		product.Status = entity.ProductStatusActive
		locks = append(locks, fmt.Sprintf("product %d", id))
		if id == 9 {
			return assert.AnError
		}
		return nil
	}

	_, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5})
	require.ErrorIs(t, err, assert.AnError)
	require.Equal(t, []string{"variant 1", "variant 2", "variant 3", "variant 4", "product 8", "product 9"}, locks)
}

func TestOrderUsecaseImpl_Create_Fail_InsufficientStock(t *testing.T) {
	f := newOrderUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubAddressFound(t, f)
	stubCheckoutCart(t, f)
	stubVariantLocked(t, f, map[int64]int64{42: 12, 43: 0})
	f.Order.CreateFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order) error {
		t.Fatal("order must not be created when a later item lacks stock")
		return nil
	}

	_, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestOrderUsecaseImpl_Create_Fail_DecrementStockRace(t *testing.T) {
	f := newOrderUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubAddressFound(t, f)
	stubCheckoutCart(t, f)
	stubVariantLocked(t, f, map[int64]int64{42: 12, 43: 3})
	f.Order.CreateFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order) error {
		order.ID = 99
		return nil
	}
	f.Order.CreateItemsFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.OrderItemList) error {
		(*itemList)[0].ID = 100
		(*itemList)[1].ID = 101
		return nil
	}
	f.Order.CreateItemOptionsFunc = func(ctx context.Context, db *gorm.DB, optionList *entity.OrderItemOptionList) error {
		return nil
	}
	f.Variant.DecrementStockFunc = func(ctx context.Context, db *gorm.DB, variantID int64, quantity int64) error {
		err := errkit.SetMessage(errkit.SetCode(errors.New("insufficient stock"), http.StatusConflict), "insufficient stock")
		return errkit.AddFuncName(err, "orderusecase_test.TestOrderUsecaseImpl_Create_Fail_DecrementStockRace")
	}

	_, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestOrderUsecaseImpl_Create_Fail_AddressNotOwned(t *testing.T) {
	f := newOrderUsecase(t)
	f.Address.FindByIDFunc = func(ctx context.Context, db *gorm.DB, address *entity.Address, id int64, userID int64) error {
		err := errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		return errkit.AddFuncName(err, "orderusecase_test.TestOrderUsecaseImpl_Create_Fail_AddressNotOwned")
	}
	f.Cart.FindByUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, cart *entity.Cart, userID int64) error {
		t.Fatal("checkout must not touch the cart when the address is not owned")
		return nil
	}

	_, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestOrderUsecaseImpl_Create_Fail_InvalidRequest(t *testing.T) {
	f := newOrderUsecase(t)

	_, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1})
	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestOrderUsecaseImpl_GetByID_Success(t *testing.T) {
	f := newOrderUsecase(t)
	f.Order.FindByIDFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error {
		order.ID = id
		order.UserID = 1
		order.AddressID = 5
		order.Status = entity.OrderStatusPendingPayment
		order.Total = 300000
		order.Items = []entity.OrderItem{{
			ID: 100, OrderID: id, VariantID: 42, ProductID: 7,
			ProductName: "Phone X", ImageURL: "https://example.com/phone.jpg", VariantSKU: "PHONE-RED-M", UnitPrice: 150000, Quantity: 2,
			Options: []entity.OrderItemOption{{OrderItemID: 100, OptionName: "color", OptionValue: "red"}},
		}}
		return nil
	}

	res, err := f.Usecase.GetByID(context.Background(), dto.GetOrderRequest{ID: 99, UserID: 1})
	require.NoError(t, err)
	require.Equal(t, int64(99), res.ID)
	require.Equal(t, int64(300000), res.Total)
	require.Len(t, res.Items, 1)
	require.Equal(t, "https://example.com/phone.jpg", res.Items[0].ImageURL)
	require.Equal(t, []dto.VariantOption{{Name: "color", Value: "red"}}, res.Items[0].Options)
}

func TestOrderUsecaseImpl_GetByID_Fail_NotFound(t *testing.T) {
	f := newOrderUsecase(t)
	f.Order.FindByIDFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error {
		err := errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		return errkit.AddFuncName(err, "orderusecase_test.TestOrderUsecaseImpl_GetByID_Fail_NotFound")
	}

	_, err := f.Usecase.GetByID(context.Background(), dto.GetOrderRequest{ID: 99, UserID: 1})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestOrderUsecaseImpl_List_Paginates(t *testing.T) {
	f := newOrderUsecase(t)
	now := time.Now()
	f.Order.FindPageFunc = func(ctx context.Context, db *gorm.DB, orderList *entity.OrderList, scope string, userID int64, status string, cursor pagination.Cursor, hasCursor bool, limit int) error {
		require.Equal(t, int64(1), userID)
		require.Equal(t, dto.ListOrdersScopeBuyer, scope)
		require.Equal(t, 3, limit)
		*orderList = entity.OrderList{
			{ID: 3, UserID: 1, Status: entity.OrderStatusPendingPayment, Total: 10, CreatedAt: now},
			{ID: 2, UserID: 1, Status: entity.OrderStatusPendingPayment, Total: 20, CreatedAt: now},
			{ID: 1, UserID: 1, Status: entity.OrderStatusPendingPayment, Total: 30, CreatedAt: now},
		}
		return nil
	}

	res, err := f.Usecase.List(context.Background(), dto.ListOrdersRequest{UserID: 1, Scope: dto.ListOrdersScopeBuyer, Limit: 2})
	require.NoError(t, err)
	require.Len(t, res.Items, 2)
	require.True(t, res.HasMore)
	require.NotEmpty(t, res.NextCursor)
	require.Equal(t, int64(3), res.Items[0].ID)
}

func TestOrderUsecaseImpl_List_InvalidCursor(t *testing.T) {
	f := newOrderUsecase(t)

	_, err := f.Usecase.List(context.Background(), dto.ListOrdersRequest{UserID: 1, Scope: dto.ListOrdersScopeBuyer, Cursor: "not-a-cursor"})
	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func stubCheckoutSuccess(t *testing.T, f orderFakes) {
	t.Helper()
	stubAddressFound(t, f)
	stubCheckoutCart(t, f)
	stubVariantLocked(t, f, map[int64]int64{42: 12, 43: 3})
	f.Order.CreateFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order) error {
		order.ID = 99
		return nil
	}
	f.Order.CreateItemsFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.OrderItemList) error {
		for i := range *itemList {
			(*itemList)[i].ID = int64(100 + i)
		}
		return nil
	}
	f.Order.CreateItemOptionsFunc = func(ctx context.Context, db *gorm.DB, optionList *entity.OrderItemOptionList) error {
		return nil
	}
	f.Variant.DecrementStockFunc = func(ctx context.Context, db *gorm.DB, variantID int64, quantity int64) error {
		return nil
	}
	f.Cart.ClearItemsByCartIDFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList) error {
		return nil
	}
}

func TestOrderUsecaseImpl_Create_WithVoucher_Success(t *testing.T) {
	f := newOrderUsecase(t)
	stubBeginCommit(f)
	stubCheckoutSuccess(t, f)

	f.Voucher.FindByCodeForUpdateFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, code string) error {
		require.Equal(t, "SAVE10", code)
		*voucher = entity.Voucher{ID: 11, Code: "SAVE10", DiscountType: "amount", DiscountValue: 50000, MinSpend: 100000, UsageLimit: 100, UsedCount: 0, ExpiresAt: time.Now().Add(24 * time.Hour)}
		return nil
	}
	redeemed := false
	f.Voucher.RedeemFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, now time.Time) error {
		redeemed = true
		require.Equal(t, int64(11), voucher.ID)
		return nil
	}

	placed, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5, VoucherCode: "SAVE10"})

	require.NoError(t, err)
	require.Len(t, placed.Orders, 1)
	res := placed.Orders[0]
	require.True(t, redeemed)
	require.Equal(t, int64(350000), res.Subtotal)
	require.Equal(t, int64(50000), res.DiscountAmount)
	require.Equal(t, int64(312000), res.Total)
	require.NotNil(t, res.VoucherID)
	require.Equal(t, int64(11), *res.VoucherID)
	require.Equal(t, "SAVE10", res.VoucherCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestOrderUsecaseImpl_Create_WithPercentVoucher_Success(t *testing.T) {
	f := newOrderUsecase(t)
	stubBeginCommit(f)
	stubCheckoutSuccess(t, f)

	f.Voucher.FindByCodeForUpdateFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, code string) error {
		*voucher = entity.Voucher{ID: 12, Code: "PCT10", DiscountType: "percent", DiscountValue: 10, MinSpend: 0, UsageLimit: 0, ExpiresAt: time.Now().Add(24 * time.Hour)}
		return nil
	}
	f.Voucher.RedeemFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, now time.Time) error {
		return nil
	}

	placed, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5, VoucherCode: "PCT10"})

	require.NoError(t, err)
	require.Len(t, placed.Orders, 1)
	res := placed.Orders[0]
	require.Equal(t, int64(350000), res.Subtotal)
	require.Equal(t, int64(35000), res.DiscountAmount)
	require.Equal(t, int64(327000), res.Total)
}

func TestOrderUsecaseImpl_Create_Fail_VoucherExpired(t *testing.T) {
	f := newOrderUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubCheckoutSuccess(t, f)

	f.Voucher.FindByCodeForUpdateFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, code string) error {
		*voucher = entity.Voucher{ID: 11, Code: "OLD10", DiscountType: "amount", DiscountValue: 50000, MinSpend: 0, UsageLimit: 0, ExpiresAt: time.Now().Add(-time.Hour)}
		return nil
	}

	_, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5, VoucherCode: "OLD10"})

	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestOrderUsecaseImpl_Create_Fail_VoucherNotFound(t *testing.T) {
	f := newOrderUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubCheckoutSuccess(t, f)

	f.Voucher.FindByCodeForUpdateFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, code string) error {
		return errkit.SetCode(errors.New("record not found"), http.StatusNotFound)
	}

	_, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5, VoucherCode: "NOPE"})

	require.Error(t, err)
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestOrderUsecaseImpl_Create_Fail_VoucherBelowMinSpend(t *testing.T) {
	f := newOrderUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubCheckoutSuccess(t, f)

	f.Voucher.FindByCodeForUpdateFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, code string) error {
		*voucher = entity.Voucher{ID: 11, Code: "BIG10", DiscountType: "amount", DiscountValue: 50000, MinSpend: 1000000, UsageLimit: 0, ExpiresAt: time.Now().Add(24 * time.Hour)}
		return nil
	}

	_, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5, VoucherCode: "BIG10"})

	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestOrderUsecaseImpl_Create_Fail_VoucherExhausted(t *testing.T) {
	f := newOrderUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubCheckoutSuccess(t, f)

	f.Voucher.FindByCodeForUpdateFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, code string) error {
		*voucher = entity.Voucher{ID: 11, Code: "FULL10", DiscountType: "amount", DiscountValue: 50000, MinSpend: 0, UsageLimit: 5, UsedCount: 5, ExpiresAt: time.Now().Add(24 * time.Hour)}
		return nil
	}

	_, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5, VoucherCode: "FULL10"})

	require.Error(t, err)
	require.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}

func TestOrderUsecaseImpl_Create_WithFlashSale_Success(t *testing.T) {
	f := newOrderUsecase(t)
	stubBeginCommit(f)
	stubCheckoutSuccess(t, f)

	flashPrice := int64(100000)
	flashAvailable := int64(1)
	linkID := int64(9)
	f.Flash.AttachActiveForVariantsForUpdateFunc = func(ctx context.Context, db *gorm.DB, variantList *entity.ProductVariantList, now time.Time) error {
		if len(*variantList) > 0 && (*variantList)[0].ID == 42 {
			(*variantList)[0].FlashSaleLinkID = &linkID
			(*variantList)[0].FlashSalePriceVal = &flashPrice
			(*variantList)[0].FlashSaleAvailable = &flashAvailable
		}
		return nil
	}
	redeemedQty := int64(0)
	f.Flash.RedeemFlashFunc = func(ctx context.Context, db *gorm.DB, id int64, quantity int64) error {
		require.Equal(t, int64(9), id)
		redeemedQty = quantity
		return nil
	}

	placed, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5})

	require.NoError(t, err)
	require.Len(t, placed.Orders, 1)
	res := placed.Orders[0]
	require.Equal(t, int64(1), redeemedQty)
	require.Len(t, res.Items, 2)
	item0 := res.Items[0]
	require.NotNil(t, item0.FlashSalePrice)
	require.Equal(t, int64(100000), *item0.FlashSalePrice)
	require.Equal(t, int64(1), item0.RegularQuantity)
	require.Equal(t, int64(1), item0.FlashQuantity)
	require.Equal(t, int64(250000), item0.Subtotal)
	require.Equal(t, int64(300000), res.Subtotal)
	require.Equal(t, int64(312000), res.Total)
	require.Equal(t, int64(0), res.DiscountAmount)
}

func TestOrderUsecaseImpl_Create_AmountDiscountCappedAtSubtotal(t *testing.T) {
	f := newOrderUsecase(t)
	stubBeginCommit(f)
	stubCheckoutSuccess(t, f)

	f.Voucher.FindByCodeForUpdateFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, code string) error {
		*voucher = entity.Voucher{ID: 13, Code: "BIGAMT", DiscountType: "amount", DiscountValue: 999999999, MinSpend: 0, UsageLimit: 0, ExpiresAt: time.Now().Add(24 * time.Hour)}
		return nil
	}
	f.Voucher.RedeemFunc = func(ctx context.Context, db *gorm.DB, voucher *entity.Voucher, now time.Time) error {
		return nil
	}

	placed, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5, VoucherCode: "BIGAMT"})

	require.NoError(t, err)
	require.Len(t, placed.Orders, 1)
	res := placed.Orders[0]
	require.Equal(t, int64(350000), res.Subtotal)
	require.Equal(t, int64(350000), res.DiscountAmount)
	require.Equal(t, int64(12000), res.Total, "a voucher does not pay the shipping")
}

func TestOrderUsecaseImpl_Create_Fail_FlashRedeemConflict(t *testing.T) {
	f := newOrderUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubCheckoutSuccess(t, f)

	flashPrice := int64(100000)
	flashAvailable := int64(1)
	linkID := int64(9)
	f.Flash.AttachActiveForVariantsForUpdateFunc = func(ctx context.Context, db *gorm.DB, variantList *entity.ProductVariantList, now time.Time) error {
		if len(*variantList) > 0 && (*variantList)[0].ID == 42 {
			(*variantList)[0].FlashSaleLinkID = &linkID
			(*variantList)[0].FlashSalePriceVal = &flashPrice
			(*variantList)[0].FlashSaleAvailable = &flashAvailable
		}
		return nil
	}
	f.Flash.RedeemFlashFunc = func(ctx context.Context, db *gorm.DB, id int64, quantity int64) error {
		return errkit.SetCode(errors.New("flash sale stock changed"), http.StatusConflict)
	}

	_, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5})

	require.Error(t, err)
	require.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}

func TestOrderUsecaseImpl_List_SellerScopePassesSellerAndStatus(t *testing.T) {
	f := newOrderUsecase(t)
	now := time.Now()
	sellerID := int64(77)
	f.Order.FindPageFunc = func(ctx context.Context, db *gorm.DB, orderList *entity.OrderList, scope string, userID int64, status string, cursor pagination.Cursor, hasCursor bool, limit int) error {
		require.Equal(t, int64(77), userID)
		require.Equal(t, dto.ListOrdersScopeSeller, scope)
		require.Equal(t, int64(77), userID)
		require.Equal(t, entity.OrderStatusPaid, status)
		*orderList = entity.OrderList{
			{ID: 68, UserID: 1, Status: entity.OrderStatusPaid, Total: 10, CreatedAt: now},
		}
		return nil
	}

	res, err := f.Usecase.List(context.Background(), dto.ListOrdersRequest{
		UserID: 77, SellerID: &sellerID, Scope: dto.ListOrdersScopeSeller, Status: entity.OrderStatusPaid, Limit: 20,
	})

	require.NoError(t, err)
	require.Len(t, res.Items, 1)
	require.Equal(t, int64(68), res.Items[0].ID)
}

func TestOrderUsecaseImpl_List_SellerScopeMismatchFails(t *testing.T) {
	f := newOrderUsecase(t)
	sellerID := int64(88)
	f.Order.FindPageFunc = func(ctx context.Context, db *gorm.DB, orderList *entity.OrderList, scope string, userID int64, status string, cursor pagination.Cursor, hasCursor bool, limit int) error {
		t.Fatal("must not query another seller scope")
		return nil
	}

	_, err := f.Usecase.List(context.Background(), dto.ListOrdersRequest{
		UserID: 77, SellerID: &sellerID, Scope: dto.ListOrdersScopeSeller,
	})

	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestOrderUsecaseImpl_List_BuyerScopePassesNilSeller(t *testing.T) {
	f := newOrderUsecase(t)
	now := time.Now()
	f.Order.FindPageFunc = func(ctx context.Context, db *gorm.DB, orderList *entity.OrderList, scope string, userID int64, status string, cursor pagination.Cursor, hasCursor bool, limit int) error {
		require.Equal(t, dto.ListOrdersScopeBuyer, scope)
		require.Equal(t, "", status)
		*orderList = entity.OrderList{
			{ID: 1, UserID: userID, Status: entity.OrderStatusPaid, Total: 5, CreatedAt: now},
		}
		return nil
	}

	res, err := f.Usecase.List(context.Background(), dto.ListOrdersRequest{
		UserID: 1, Scope: dto.ListOrdersScopeBuyer, Limit: 20,
	})

	require.NoError(t, err)
	require.Len(t, res.Items, 1)
}
