package orderusecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// stubUnshipped prepares a paid checkout: order 1 of seller 77 is due, and order 2
// of seller 88 has siblingStatus. Both share voucher 9.
func stubUnshipped(t *testing.T, deadline time.Time, siblingStatus string, change ...func(entity.OrderList)) (f orderFakes, refunds *[]entity.Refund, released *int, events *[]string) {
	t.Helper()
	f = newOrderUsecase(t)
	refunds, released, events = &[]entity.Refund{}, new(int), &[]string{}
	voucher := int64(9)
	orders := entity.OrderList{
		{ID: 1, CheckoutID: 5, UserID: 3, SellerID: new(int64(77)), Status: entity.OrderStatusPaid, Total: 900, SellerAmount: 1000, VoucherID: &voucher, ExpiresAt: deadline},
		{ID: 2, CheckoutID: 5, UserID: 3, SellerID: new(int64(88)), Status: siblingStatus, Total: 400, VoucherID: &voucher, ExpiresAt: deadline},
	}
	for _, fn := range change {
		fn(orders)
	}
	f.Order.FindDueIDsFunc = func(_ context.Context, _ *gorm.DB, ids *[]int64, status string, _ time.Time, _ int, _ []int64) error {
		require.Equal(t, entity.OrderStatusPaid, status)
		*ids = []int64{1}
		return nil
	}
	f.Order.FindByIDFunc = func(_ context.Context, _ *gorm.DB, order *entity.Order, _ int64) error {
		*order = orders[0]
		return nil
	}
	f.Order.FindByCheckoutIDForUpdateFunc = func(_ context.Context, _ *gorm.DB, orderList *entity.OrderList, _ int64) error {
		*orderList = append(entity.OrderList{}, orders...)
		return nil
	}
	f.Order.FindItemsByOrderIDFunc = func(_ context.Context, _ *gorm.DB, itemList *entity.OrderItemList, orderID int64) error {
		require.Equal(t, int64(1), orderID, "only the due order gives its stock back")
		*itemList = entity.OrderItemList{{OrderID: 1, ProductID: 7, VariantID: 42, Quantity: 2}}
		return nil
	}
	f.Order.UpdateStatusFunc = func(_ context.Context, _ *gorm.DB, order *entity.Order, status string) error {
		order.Status = status
		return nil
	}
	f.Order.CreateRefundFunc = func(_ context.Context, _ *gorm.DB, refund *entity.Refund) error {
		*refunds = append(*refunds, *refund)
		return nil
	}
	f.Variant.IncrementStockFunc = func(_ context.Context, _ *gorm.DB, id int64, quantity int64) error {
		require.Equal(t, []int64{42, 2}, []int64{id, quantity})
		return nil
	}
	f.Voucher.ReleaseFunc = func(context.Context, *gorm.DB, int64) error {
		*released++
		return nil
	}
	f.Status.SendOrderStatusFunc = func(_ context.Context, _ *gorm.DB, event *dto.OrderStatusEvent) error {
		*events = append(*events, event.Status)
		return nil
	}
	return f, refunds, released, events
}

func TestOrderUsecaseImpl_CancelUnshipped(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		name     string
		sibling  string
		released int
	}{
		{"the other shop still sells", entity.OrderStatusShipped, 0},
		{"the last order gives the voucher back", entity.OrderStatusCancelled, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, refunds, released, events := stubUnshipped(t, now.Add(-time.Minute), tc.sibling)
			stubBeginCommit(f)
			scanned, done, failed, err := f.Usecase.CancelUnshipped(context.Background(), now, 10, nil)
			require.NoError(t, err)
			require.Equal(t, []int{1, 1}, []int{scanned, done})
			require.Empty(t, failed)
			require.Equal(t, []entity.Refund{{OrderID: 1, UserID: 3, Amount: 900, Reason: entity.RefundReasonNotShipped}}, *refunds)
			require.Equal(t, tc.released, *released)
			require.Equal(t, []string{dto.OrderEventNotShipped, dto.OrderEventSellerNotShipped}, *events)
		})
	}
}

func TestOrderUsecaseImpl_Cancel_PaidOrderIsRefunded(t *testing.T) {
	f, refunds, released, events := stubUnshipped(t, time.Now().Add(time.Hour), entity.OrderStatusPaid)
	stubBeginCommit(f)
	res, err := f.Usecase.Cancel(context.Background(), dto.CancelOrderRequest{ID: 1, UserID: 3})
	require.NoError(t, err)
	require.Equal(t, entity.OrderStatusCancelled, res.Status)
	require.Equal(t, []entity.Refund{{OrderID: 1, UserID: 3, Amount: 900, Reason: entity.RefundReasonBuyerCancelled}}, *refunds)
	require.Zero(t, *released, "the other order still uses the voucher")
	require.Equal(t, []string{dto.OrderEventCancelledRefunded, dto.OrderEventSellerCancelled}, *events)
}

func TestOrderUsecaseImpl_Cancel_PaidOrderOfAnotherBuyer(t *testing.T) {
	f, refunds, _, _ := stubUnshipped(t, time.Now().Add(time.Hour), entity.OrderStatusPaid)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	_, err := f.Usecase.Cancel(context.Background(), dto.CancelOrderRequest{ID: 1, UserID: 4})
	require.Error(t, err)
	require.Empty(t, *refunds)
}

func TestOrderUsecaseImpl_CancelUnshipped_SkipsAMovedDeadline(t *testing.T) {
	now := time.Now()
	f, refunds, _, _ := stubUnshipped(t, now.Add(time.Hour), entity.OrderStatusPaid)
	stubBeginCommit(f)
	_, done, failed, err := f.Usecase.CancelUnshipped(context.Background(), now, 10, nil)
	require.NoError(t, err)
	require.Zero(t, done)
	require.Empty(t, failed)
	require.Empty(t, *refunds)
}

func TestOrderUsecaseImpl_CancelOfBannedSellers(t *testing.T) {
	now := time.Now()
	for _, banned := range []bool{true, false} {
		f, refunds, _, events := stubUnshipped(t, now.Add(time.Hour), entity.OrderStatusPaid)
		f.Order.FindIDsOfBannedSellersFunc = func(_ context.Context, _ *gorm.DB, ids *[]int64, status string, _ int, _ []int64) error {
			require.Equal(t, entity.OrderStatusPaid, status)
			*ids = []int64{1}
			return nil
		}
		f.Product.LockSellerFunc = func(_ context.Context, _ *gorm.DB, got *bool, sellerID int64) error {
			require.Equal(t, int64(77), sellerID)
			*got = banned
			return nil
		}
		stubBeginCommit(f)
		scanned, done, failed, err := f.Usecase.CancelOfBannedSellers(context.Background(), now, 10, nil)
		require.NoError(t, err)
		require.Empty(t, failed)
		require.Equal(t, 1, scanned)
		if !banned {
			require.Zero(t, done, "the ban ended after the scan")
			require.Empty(t, *refunds)
			continue
		}
		require.Equal(t, 1, done, "before the deadline to ship")
		require.Equal(t, []entity.Refund{{OrderID: 1, UserID: 3, Amount: 900, Reason: entity.RefundReasonShopClosed}}, *refunds)
		require.Equal(t, []string{dto.OrderEventShopClosed}, *events)
	}
}

func TestOrderUsecaseImpl_CancelUnshipped_GivesEachVoucherBack(t *testing.T) {
	now := time.Now()
	shop, free := int64(9), int64(4)
	for _, tc := range []struct {
		name    string
		sibling string
		first   [2]*int64
		second  [2]*int64
		want    []int64
	}{
		{"only free shipping", entity.OrderStatusCancelled, [2]*int64{nil, &free}, [2]*int64{nil, &free}, []int64{4}},
		{"the other shop keeps the free shipping", entity.OrderStatusShipped, [2]*int64{&shop, &free}, [2]*int64{nil, &free}, []int64{9}},
		{"the first cancellation gave the shop voucher back", entity.OrderStatusCancelled, [2]*int64{nil, &free}, [2]*int64{&shop, &free}, []int64{4}},
		{"both, in the order of the checkout", entity.OrderStatusCancelled, [2]*int64{&shop, &free}, [2]*int64{&shop, &free}, []int64{9, 4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, _, _, _ := stubUnshipped(t, now.Add(-time.Minute), tc.sibling, func(orders entity.OrderList) {
				orders[0].VoucherID, orders[0].ShippingVoucherID = tc.first[0], tc.first[1]
				orders[1].VoucherID, orders[1].ShippingVoucherID = tc.second[0], tc.second[1]
			})
			released := []int64{}
			f.Voucher.ReleaseFunc = func(_ context.Context, _ *gorm.DB, id int64) error {
				released = append(released, id)
				return nil
			}
			stubBeginCommit(f)
			_, done, failed, err := f.Usecase.CancelUnshipped(context.Background(), now, 10, nil)
			require.NoError(t, err)
			require.Empty(t, failed)
			require.Equal(t, 1, done)
			require.Equal(t, tc.want, released)
		})
	}
}
