package orderusecase_test

import (
	"context"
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

// The reason this asserts per item is because one order can span sellers, so each line must carry its own seller.
// twoShopCart prepares a checkout of 300000 at shop 77 and 50000 at shop 88.
func twoShopCart(t *testing.T) orderFakes {
	t.Helper()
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
		require.Equal(t, int64(500), order.CheckoutID)
		order.ID = 90 + *order.SellerID%10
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

	return f
}

func TestOrderUsecaseImpl_Create_OneOrderPerShop(t *testing.T) {
	f := twoShopCart(t)
	res, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5})
	require.NoError(t, err)
	assert.Equal(t, int64(500), res.ID)
	assert.Equal(t, int64(374000), res.Total)
	assert.Equal(t, int64(24000), res.ShippingCost)
	require.Len(t, res.Orders, 2)
	for i, want := range []struct{ id, seller, total int64 }{{97, 77, 312000}, {98, 88, 62000}} {
		order := res.Orders[i]
		assert.Equal(t, want.id, order.ID)
		assert.Equal(t, want.total, order.Total)
		require.NotNil(t, order.SellerID)
		assert.Equal(t, want.seller, *order.SellerID)
		require.Len(t, order.Items, 1)
		assert.Equal(t, want.id, order.Items[0].OrderID)
		assert.Equal(t, want.seller, *order.Items[0].SellerID)
		assert.Equal(t, &dto.OrderCheckout{ID: 500, Total: 374000, OrderIDs: []int64{97, 98}}, order.Checkout)
	}
}

func TestOrderUsecaseImpl_Create_OnlyForTheTotalThatTheBuyerSaw(t *testing.T) {
	total := func(seen int64) *int64 { return &seen }
	f := twoShopCart(t)
	res, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5, ExpectedTotal: total(374000)})
	require.NoError(t, err)
	assert.Equal(t, int64(374000), res.Total)

	for _, seen := range []int64{0, 373999, 374001} {
		f := twoShopCart(t)
		f.DB.MatchExpectationsInOrder(false)
		f.DB.ExpectRollback()
		_, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5, ExpectedTotal: total(seen)})
		require.Error(t, err)
		assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
		assert.Equal(t, "price changed during checkout", errkit.GetHTTPError(err).Message)
		assert.Empty(t, f.Order.CreateCalls())
		assert.Empty(t, f.Variant.DecrementStockCalls())
		assert.Empty(t, f.Cart.ClearItemsByCartIDCalls())
	}
}

func TestOrderUsecaseImpl_Create_ShippingPerShop(t *testing.T) {
	f := twoShopCart(t)
	find := f.Product.FindByIDForUpdateFunc
	f.Product.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
		product.WeightGrams = 600
		return find(ctx, db, product, id)
	}
	res, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5, Shipping: []dto.ShippingChoice{{SellerID: 77, Code: "sicepat_halu"}, {SellerID: 5, Code: "jnt_ez"}}})
	require.NoError(t, err)
	assert.Equal(t, []int64{18000, 12000, 30000}, []int64{res.Orders[0].ShippingCost, res.Orders[1].ShippingCost, res.ShippingCost}, "two items of 600 g cost two kilograms")
	assert.Equal(t, []string{"SiCepat", "HALU", "JNE"}, []string{res.Orders[0].ShippingCourier, res.Orders[0].ShippingService, res.Orders[1].ShippingCourier})
}

func TestOrderUsecaseImpl_Create_Fail_Shipping(t *testing.T) {
	for name, tc := range map[string]struct {
		grams   int64
		choices []dto.ShippingChoice
		message string
	}{
		"unknown option": {1000, []dto.ShippingChoice{{SellerID: 88, Code: "pigeon"}}, "unknown shipping option"},
		"too heavy":      {entity.MaxParcelGrams, nil, "order is too heavy"},
	} {
		t.Run(name, func(t *testing.T) {
			f := twoShopCart(t)
			find := f.Product.FindByIDForUpdateFunc
			f.Product.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, product *entity.Product, id int64) error {
				product.WeightGrams = tc.grams
				return find(ctx, db, product, id)
			}
			_, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5, Shipping: tc.choices})
			require.Error(t, err)
			assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
			assert.Equal(t, tc.message, errkit.GetHTTPError(err).Message)
			assert.Empty(t, f.Variant.DecrementStockCalls())
		})
	}
}

func TestOrderUsecaseImpl_Create_Fail_OwnProduct(t *testing.T) {
	f := newOrderUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubAddressFound(t, f)
	stubCheckoutCart(t, f)
	stubVariantLocked(t, f, map[int64]int64{42: 12, 43: 3})
	f.Product.FindByIDForUpdateFunc = func(_ context.Context, _ *gorm.DB, product *entity.Product, id int64) error {
		*product = entity.Product{ID: id, Name: "Phone X", Status: entity.ProductStatusActive}
		if id != 7 {
			product.Name, product.SellerID = "Phone Case", new(int64(1))
		}
		return nil
	}

	_, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
	assert.Equal(t, "you cannot buy your own product: Phone Case", errkit.GetHTTPError(err).Message)
	assert.Empty(t, f.Variant.DecrementStockCalls())
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestOrderUsecaseImpl_Create_SharesTheDiscount(t *testing.T) {
	shop := int64(88)
	for name, tc := range map[string]struct {
		voucher   entity.Voucher
		discounts [2]int64
	}{
		"platform voucher":           {entity.Voucher{DiscountType: "amount", DiscountValue: 100}, [2]int64{85, 15}},
		"platform voucher, all free": {entity.Voucher{DiscountType: "amount", DiscountValue: 9000000}, [2]int64{300000, 50000}},
		"platform voucher, one unit": {entity.Voucher{DiscountType: "amount", DiscountValue: 1}, [2]int64{0, 1}},
		"shop voucher":               {entity.Voucher{SellerID: &shop, DiscountType: "percent", DiscountValue: 10}, [2]int64{0, 5000}},
	} {
		t.Run(name, func(t *testing.T) {
			f := twoShopCart(t)
			f.Voucher.FindByCodeForUpdateFunc = func(_ context.Context, _ *gorm.DB, voucher *entity.Voucher, _ string) error {
				*voucher = tc.voucher
				voucher.ID, voucher.Code, voucher.ExpiresAt = 11, "CODE", time.Now().Add(time.Hour)
				return nil
			}
			f.Voucher.RedeemFunc = func(context.Context, *gorm.DB, *entity.Voucher, time.Time) error { return nil }

			res, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5, VoucherCode: "CODE"})
			require.NoError(t, err)
			require.Len(t, res.Orders, 2)
			require.Len(t, f.Voucher.RedeemCalls(), 1)
			assert.Equal(t, tc.discounts, [2]int64{res.Orders[0].DiscountAmount, res.Orders[1].DiscountAmount})
			assert.Equal(t, res.Orders[0].Total+res.Orders[1].Total, res.Total)
			sellerGets := [2]int64{300000, 50000}
			if tc.voucher.SellerID != nil {
				sellerGets[1] = 45000
			}
			assert.Equal(t, sellerGets, [2]int64{res.Orders[0].SellerAmount, res.Orders[1].SellerAmount}, "the shop pays only its own voucher")
			assert.Equal(t, int64(350000+24000)-tc.discounts[0]-tc.discounts[1], res.Total)
			assert.Equal(t, "CODE", res.VoucherCode)
			assert.Equal(t, tc.voucher.SellerID == nil, res.Orders[0].VoucherID != nil)
			assert.NotNil(t, res.Orders[1].VoucherID)
		})
	}
}

func TestOrderUsecaseImpl_Cancel_CancelsTheWholeCheckout(t *testing.T) {
	f := newOrderUsecase(t)
	stubBeginCommit(f)
	_, _, events := wireCancel(t, f)
	voucherID := int64(11)
	orders := entity.OrderList{
		{ID: 97, CheckoutID: 500, UserID: 1, Status: entity.OrderStatusPendingPayment, VoucherID: &voucherID},
		{ID: 98, CheckoutID: 500, UserID: 1, Status: entity.OrderStatusPendingPayment, VoucherID: &voucherID},
	}
	f.Order.FindByIDFunc = func(_ context.Context, _ *gorm.DB, order *entity.Order, _ int64) error {
		*order = orders[1]
		return nil
	}
	f.Order.FindByCheckoutIDForUpdateFunc = func(_ context.Context, _ *gorm.DB, orderList *entity.OrderList, checkoutID int64) error {
		require.Equal(t, int64(500), checkoutID)
		*orderList = orders
		return nil
	}
	f.Order.FindItemsByOrderIDFunc = func(_ context.Context, _ *gorm.DB, itemList *entity.OrderItemList, orderID int64) error {
		*itemList = entity.OrderItemList{{OrderID: orderID, VariantID: 200 - orderID, Quantity: 1}}
		return nil
	}
	f.Order.UpdateStatusFunc = func(_ context.Context, _ *gorm.DB, order *entity.Order, status string) error {
		order.Status = status
		return nil
	}
	returned := []int64{}
	f.Variant.IncrementStockFunc = func(_ context.Context, _ *gorm.DB, variantID int64, _ int64) error {
		returned = append(returned, variantID)
		return nil
	}
	f.Voucher.ReleaseFunc = func(context.Context, *gorm.DB, int64) error { return nil }

	res, err := f.Usecase.Cancel(context.Background(), dto.CancelOrderRequest{ID: 98, UserID: 1})
	require.NoError(t, err)
	assert.Equal(t, int64(98), res.ID)
	assert.Equal(t, entity.OrderStatusCancelled, res.Status)
	assert.Equal(t, []int64{102, 103}, returned, "stock returns in one id order across the orders")
	assert.Len(t, f.Voucher.ReleaseCalls(), 1, "one checkout used the voucher one time")
	require.Len(t, *events, 2)
	assert.Equal(t, int64(97), (*events)[0].OrderID)
	assert.Equal(t, int64(98), (*events)[1].OrderID)
}

func TestOrderUsecaseImpl_GetByID_Readers(t *testing.T) {
	seller := int64(77)
	for name, tc := range map[string]struct {
		actor             dto.Actor
		status            string
		found             bool
		checkout, address bool
	}{
		"buyer":             {dto.Actor{UserID: 1}, entity.OrderStatusPendingPayment, true, true, true},
		"seller, not paid":  {dto.Actor{UserID: 77}, entity.OrderStatusPendingPayment, true, false, false},
		"seller, paid":      {dto.Actor{UserID: 77}, entity.OrderStatusPaid, true, false, true},
		"seller, cancelled": {dto.Actor{UserID: 77}, entity.OrderStatusCancelled, true, false, false},
		"other seller":      {dto.Actor{UserID: 88}, entity.OrderStatusPaid, false, false, false},
		"admin":             {dto.Actor{UserID: 2, IsAdmin: true}, entity.OrderStatusPaid, true, false, true},
	} {
		t.Run(name, func(t *testing.T) {
			f := newOrderUsecase(t)
			f.Order.FindByIDFunc = func(_ context.Context, _ *gorm.DB, order *entity.Order, id int64) error {
				*order = entity.Order{ID: id, UserID: 1, SellerID: &seller, Status: tc.status, DeliveryAddress: &entity.DeliveryAddress{City: "Bandung"}, Checkout: &entity.Checkout{ID: 500}, Items: []entity.OrderItem{{SellerID: &seller}}}
				return nil
			}
			res, err := f.Usecase.GetByID(context.Background(), dto.GetOrderRequest{Actor: tc.actor, UserID: tc.actor.UserID, ID: 97})
			if !tc.found {
				require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.checkout, res.Checkout != nil)
			assert.Equal(t, tc.address, res.DeliveryAddress != nil)
		})
	}
}
