package orderusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func int64Ptr(v int64) *int64 { return &v }

// wireCancel wires the extra mocks Cancel/ExpirePending need.
func wireCancel(t *testing.T, f orderFakes) (payment *mock.PaymentRepositoryMock, producer *mock.OrderStatusProducerMock, events *[]dto.OrderStatusEvent) {
	t.Helper()
	payment = &mock.PaymentRepositoryMock{}
	producer = &mock.OrderStatusProducerMock{}
	ev := []dto.OrderStatusEvent{}
	events = &ev
	producer.SendOrderStatusFunc = func(ctx context.Context, db *gorm.DB, event *dto.OrderStatusEvent) error {
		ev = append(ev, *event)
		*events = ev
		return nil
	}
	f.Usecase.PaymentRepository = payment
	f.Usecase.OrderStatusProducer = producer
	return payment, producer, events
}

func stubLockedOrder(t *testing.T, f orderFakes, order entity.Order, items entity.OrderItemList) {
	t.Helper()
	f.Order.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, o *entity.Order, id int64) error {
		*o = order
		o.Items = items
		return nil
	}
	f.Order.FindItemsByOrderIDFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.OrderItemList, orderID int64) error {
		*itemList = items
		return nil
	}
}

func TestOrderUsecaseImpl_Cancel_Success_RestoresStockFlashVoucher(t *testing.T) {
	f := newOrderUsecase(t)
	stubBeginCommit(f)
	_, _, events := wireCancel(t, f)
	voucherID := int64(11)
	linkID := int64(9)
	items := entity.OrderItemList{
		{ID: 100, OrderID: 99, VariantID: 43, Quantity: 1, FlashQuantity: 0},
		{ID: 101, OrderID: 99, VariantID: 42, Quantity: 2, FlashQuantity: 1, FlashSaleVariantID: &linkID},
	}
	stubLockedOrder(t, f, entity.Order{
		ID: 99, UserID: 1, Status: entity.OrderStatusPendingPayment, Total: 200000,
		VoucherID: &voucherID, ExpiresAt: time.Now().Add(time.Hour),
	}, items)

	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, o *entity.Order, status string) error {
		require.Equal(t, entity.OrderStatusPendingPayment, o.Status)
		require.Equal(t, entity.OrderStatusCancelled, status)
		o.Status = status
		return nil
	}
	var increments []int64
	f.Variant.IncrementStockFunc = func(ctx context.Context, db *gorm.DB, variantID int64, quantity int64) error {
		increments = append(increments, variantID*1000+quantity)
		return nil
	}
	var flashReleases []int64
	f.Flash.ReleaseFlashFunc = func(ctx context.Context, db *gorm.DB, id int64, quantity int64) error {
		flashReleases = append(flashReleases, id*1000+quantity)
		return nil
	}
	voucherReleased := int64(0)
	f.Voucher.ReleaseFunc = func(ctx context.Context, db *gorm.DB, id int64) error {
		voucherReleased = id
		return nil
	}

	res, err := f.Usecase.Cancel(context.Background(), dto.CancelOrderRequest{ID: 99, UserID: 1})
	require.NoError(t, err)
	require.Equal(t, entity.OrderStatusCancelled, res.Status)
	// The reason the increments are asserted in this order is because the
	// stock updates run variant-ascending: 42 takes qty 2 first, then 43
	// takes qty 1.
	require.Equal(t, []int64{42002, 43001}, increments)
	require.Equal(t, []int64{9001}, flashReleases)
	require.Equal(t, int64(11), voucherReleased)
	require.Len(t, *events, 1)
	require.Equal(t, entity.OrderStatusCancelled, (*events)[0].Status)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestOrderUsecaseImpl_Cancel_AlreadyCancelled_ConflictNoRelease(t *testing.T) {
	f := newOrderUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	_, _, events := wireCancel(t, f)
	stubLockedOrder(t, f, entity.Order{
		ID: 99, UserID: 1, Status: entity.OrderStatusCancelled, Total: 200000,
		ExpiresAt: time.Now().Add(time.Hour),
	}, entity.OrderItemList{{ID: 100, VariantID: 42, Quantity: 2}})

	releaseCalled := false
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, o *entity.Order, status string) error {
		releaseCalled = true
		return nil
	}
	f.Variant.IncrementStockFunc = func(ctx context.Context, db *gorm.DB, variantID int64, quantity int64) error {
		releaseCalled = true
		return nil
	}

	_, err := f.Usecase.Cancel(context.Background(), dto.CancelOrderRequest{ID: 99, UserID: 1})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
	require.False(t, releaseCalled, "repeat cancel must not release again")
	require.Empty(t, *events)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestOrderUsecaseImpl_Cancel_NonPendingStatuses_Conflict(t *testing.T) {
	for _, status := range []string{entity.OrderStatusPaid, entity.OrderStatusShipped, entity.OrderStatusCompleted} {
		t.Run(status, func(t *testing.T) {
			f := newOrderUsecase(t)
			f.DB.ExpectBegin()
			f.DB.ExpectRollback()
			wireCancel(t, f)
			stubLockedOrder(t, f, entity.Order{
				ID: 99, UserID: 1, Status: status, Total: 200000,
				ExpiresAt: time.Now().Add(time.Hour),
			}, entity.OrderItemList{{ID: 100, VariantID: 42, Quantity: 2}})
			f.Variant.IncrementStockFunc = func(ctx context.Context, db *gorm.DB, variantID int64, quantity int64) error {
				t.Fatal("paid order must never restock via cancel")
				return nil
			}
			_, err := f.Usecase.Cancel(context.Background(), dto.CancelOrderRequest{ID: 99, UserID: 1})
			require.Error(t, err)
			assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
			require.NoError(t, f.DB.ExpectationsWereMet())
		})
	}
}

func TestOrderUsecaseImpl_Cancel_NotOwner_NotFound(t *testing.T) {
	f := newOrderUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	wireCancel(t, f)
	stubLockedOrder(t, f, entity.Order{
		ID: 99, UserID: 2, Status: entity.OrderStatusPendingPayment, Total: 200000,
		ExpiresAt: time.Now().Add(time.Hour),
	}, entity.OrderItemList{{ID: 100, VariantID: 42, Quantity: 2}})
	_, err := f.Usecase.Cancel(context.Background(), dto.CancelOrderRequest{ID: 99, UserID: 1})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestOrderUsecaseImpl_Cancel_ReleaseErrorRollsBack(t *testing.T) {
	f := newOrderUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	wireCancel(t, f)
	stubLockedOrder(t, f, entity.Order{
		ID: 99, UserID: 1, Status: entity.OrderStatusPendingPayment, Total: 200000,
		ExpiresAt: time.Now().Add(time.Hour),
	}, entity.OrderItemList{{ID: 100, VariantID: 42, Quantity: 2}})
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, o *entity.Order, status string) error {
		o.Status = status
		return nil
	}
	f.Variant.IncrementStockFunc = func(ctx context.Context, db *gorm.DB, variantID int64, quantity int64) error {
		return errkit.AddFuncName(errkit.SetCode(errors.New("db down"), http.StatusInternalServerError), "orderusecase_test.TestOrderUsecaseImpl_Cancel_ReleaseErrorRollsBack")
	}
	_, err := f.Usecase.Cancel(context.Background(), dto.CancelOrderRequest{ID: 99, UserID: 1})
	require.Error(t, err)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestOrderUsecaseImpl_Cancel_LegacyFlashItemWithoutLink_SkipsFlashRelease(t *testing.T) {
	f := newOrderUsecase(t)
	stubBeginCommit(f)
	wireCancel(t, f)
	stubLockedOrder(t, f, entity.Order{
		ID: 99, UserID: 1, Status: entity.OrderStatusPendingPayment, Total: 200000,
		ExpiresAt: time.Now().Add(time.Hour),
	}, entity.OrderItemList{{ID: 100, VariantID: 42, Quantity: 2, FlashQuantity: 2, FlashSaleVariantID: nil}})
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, o *entity.Order, status string) error {
		o.Status = status
		return nil
	}
	f.Variant.IncrementStockFunc = func(ctx context.Context, db *gorm.DB, variantID int64, quantity int64) error {
		return nil
	}
	f.Flash.ReleaseFlashFunc = func(ctx context.Context, db *gorm.DB, id int64, quantity int64) error {
		t.Fatal("legacy item has no link id; flash release must be skipped")
		return nil
	}

	res, err := f.Usecase.Cancel(context.Background(), dto.CancelOrderRequest{ID: 99, UserID: 1})
	require.NoError(t, err)
	require.Equal(t, entity.OrderStatusCancelled, res.Status)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestOrderUsecaseImpl_ExpirePending_CancelsDueAndContinuesPastFailure(t *testing.T) {
	f := newOrderUsecase(t)
	// The reason two orders are due here is because the first tx must roll
	// back on a release error while the second still commits.
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	f.DB.ExpectBegin()
	f.DB.ExpectCommit()
	_, _, events := wireCancel(t, f)

	now := time.Now()
	orders := map[int64]entity.Order{
		501: {ID: 501, UserID: 1, Status: entity.OrderStatusPendingPayment, ExpiresAt: now.Add(-time.Hour)},
		502: {ID: 502, UserID: 1, Status: entity.OrderStatusPendingPayment, ExpiresAt: now.Add(-time.Hour)},
	}
	f.Order.FindExpiredPendingIDsFunc = func(ctx context.Context, db *gorm.DB, ids *[]int64, due time.Time, limit int, excludeIDs []int64) error {
		*ids = []int64{501, 502}
		return nil
	}
	f.Order.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, o *entity.Order, id int64) error {
		*o = orders[id]
		return nil
	}
	f.Order.FindItemsByOrderIDFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.OrderItemList, orderID int64) error {
		*itemList = entity.OrderItemList{{ID: orderID * 10, OrderID: orderID, VariantID: 42, Quantity: 1}}
		return nil
	}
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, o *entity.Order, status string) error {
		o.Status = status
		return nil
	}
	calls := 0
	f.Variant.IncrementStockFunc = func(ctx context.Context, db *gorm.DB, variantID int64, quantity int64) error {
		calls++
		if calls == 1 {
			return errkit.AddFuncName(errkit.SetCode(errors.New("db down"), http.StatusInternalServerError), "orderusecase_test.TestOrderUsecaseImpl_ExpirePending_CancelsDueAndContinuesPastFailure")
		}
		return nil
	}

	scanned, cancelled, failedIDs, err := f.Usecase.ExpirePending(context.Background(), now, 100, nil)
	require.NoError(t, err)
	require.Equal(t, 2, scanned)
	require.Equal(t, 1, cancelled, "only the second order commits; first failure must not block the sweep")
	require.Equal(t, []int64{501}, failedIDs, "poison id must be returned for next-batch exclusion")
	require.Len(t, *events, 1)
	require.Equal(t, int64(502), (*events)[0].OrderID)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestOrderUsecaseImpl_ExpirePending_NoneDue(t *testing.T) {
	f := newOrderUsecase(t)
	wireCancel(t, f)
	f.Order.FindExpiredPendingIDsFunc = func(ctx context.Context, db *gorm.DB, ids *[]int64, due time.Time, limit int, excludeIDs []int64) error {
		*ids = nil
		return nil
	}
	scanned, cancelled, failedIDs, err := f.Usecase.ExpirePending(context.Background(), time.Now(), 100, nil)
	require.NoError(t, err)
	require.Equal(t, 0, scanned)
	require.Equal(t, 0, cancelled)
	require.Empty(t, failedIDs)
}

func TestOrderUsecaseImpl_Create_SetsExpiresAtAndPersistsFlashLink(t *testing.T) {
	f := newOrderUsecase(t)
	stubBeginCommit(f)
	stubAddressFound(t, f)
	stubCheckoutCart(t, f)
	stubVariantLocked(t, f, map[int64]int64{42: 12, 43: 3})
	// The reason variant 42 gets an active flash link is because
	// splitOrderItem must record it.
	f.Variant.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, variant *entity.ProductVariant, id int64) error {
		variant.ID = id
		variant.Stock = 12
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
	f.Flash.AttachActiveForVariantsForUpdateFunc = func(ctx context.Context, db *gorm.DB, variantList *entity.ProductVariantList, now time.Time) error {
		for i := range *variantList {
			if (*variantList)[i].ID == 42 {
				(*variantList)[i].FlashSaleLinkID = int64Ptr(9)
				avail := int64(1)
				price := int64(100000)
				(*variantList)[i].FlashSaleAvailable = &avail
				(*variantList)[i].FlashSalePriceVal = &price
			}
		}
		return nil
	}
	before := time.Now()
	f.Order.CreateFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order) error {
		order.ID = 99
		require.WithinDuration(t, before.Add(30*time.Minute), order.ExpiresAt, 5*time.Second,
			"default TTL is 1800s when no order config is set")
		return nil
	}
	f.Order.CreateItemsFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.OrderItemList) error {
		require.Len(t, *itemList, 2)
		require.NotNil(t, (*itemList)[0].FlashSaleVariantID, "flash link id must be persisted for later release")
		require.Equal(t, int64(9), *(*itemList)[0].FlashSaleVariantID)
		require.Equal(t, int64(1), (*itemList)[0].FlashQuantity)
		(*itemList)[0].ID = 100
		(*itemList)[1].ID = 101
		return nil
	}
	f.Order.CreateItemOptionsFunc = func(ctx context.Context, db *gorm.DB, optionList *entity.OrderItemOptionList) error {
		return nil
	}
	f.Variant.DecrementStockFunc = func(ctx context.Context, db *gorm.DB, variantID int64, quantity int64) error {
		return nil
	}
	f.Flash.RedeemFlashFunc = func(ctx context.Context, db *gorm.DB, linkID int64, quantity int64) error {
		require.Equal(t, int64(9), linkID)
		return nil
	}
	f.Cart.ClearItemsByCartIDFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.CartItemList) error {
		return nil
	}

	placed, err := f.Usecase.Create(context.Background(), dto.CreateOrderRequest{UserID: 1, AddressID: 5})
	require.NoError(t, err)
	require.Len(t, placed.Orders, 1)
	res := placed.Orders[0]
	require.False(t, res.ExpiresAt.IsZero(), "response must carry the payment deadline")
	require.NoError(t, f.DB.ExpectationsWereMet())
}

// TestOrderUsecaseImpl_ExpirePending_ExclusionSkipsPoisonHead proves the
// batch-to-batch progress guarantee: with a full batch of poisons at the
// head, the next call excluding their ids reaches later due orders instead
// of re-scanning the same head forever.
func TestOrderUsecaseImpl_ExpirePending_ExclusionSkipsPoisonHead(t *testing.T) {
	f := newOrderUsecase(t)
	// The reason the work is split into batches is because the two poisons
	// must roll back in batch 1 and the remaining order must commit in
	// batch 2, which excludes them.
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	f.DB.ExpectBegin()
	f.DB.ExpectCommit()
	wireCancel(t, f)

	now := time.Now()
	orders := map[int64]entity.Order{
		601: {ID: 601, UserID: 1, Status: entity.OrderStatusPendingPayment, ExpiresAt: now.Add(-2 * time.Hour)},
		602: {ID: 602, UserID: 1, Status: entity.OrderStatusPendingPayment, ExpiresAt: now.Add(-time.Hour)},
		603: {ID: 603, UserID: 1, Status: entity.OrderStatusPendingPayment, ExpiresAt: now.Add(-time.Minute)},
	}
	var seenExclude []int64
	calls := 0
	f.Order.FindExpiredPendingIDsFunc = func(ctx context.Context, db *gorm.DB, ids *[]int64, due time.Time, limit int, excludeIDs []int64) error {
		calls++
		seenExclude = append([]int64{}, excludeIDs...)
		switch calls {
		case 1:
			*ids = []int64{601, 602}
		case 2:
			require.Equal(t, []int64{601, 602}, excludeIDs, "worker must exclude batch-1 poisons")
			*ids = []int64{603}
		default:
			*ids = nil
		}
		return nil
	}
	f.Order.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, o *entity.Order, id int64) error {
		*o = orders[id]
		return nil
	}
	f.Order.FindItemsByOrderIDFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.OrderItemList, orderID int64) error {
		*itemList = entity.OrderItemList{{ID: orderID * 10, OrderID: orderID, VariantID: 42, Quantity: 1}}
		return nil
	}
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, o *entity.Order, status string) error {
		o.Status = status
		return nil
	}
	f.Variant.IncrementStockFunc = func(ctx context.Context, db *gorm.DB, variantID int64, quantity int64) error {
		// The reason only 601/602 are poisoned is because 603 must succeed
		// and prove the per-tick exclusion let it through.
		return nil
	}
	// The reason the first two cancel transactions are failed via the flash
	// release guard is because that simulates poison orders; the third has
	// no flash item and commits.
	flashCalls := 0
	f.Flash.ReleaseFlashFunc = func(ctx context.Context, db *gorm.DB, id int64, quantity int64) error {
		flashCalls++
		return errkit.AddFuncName(errkit.SetCode(errors.New("flash sale stock changed"), http.StatusConflict), "orderusecase_test.TestOrderUsecaseImpl_ExpirePending_ExclusionSkipsPoisonHead")
	}
	// The reason items are re-stubbed per order is because 601/602 must
	// carry flash links and 603 must not.
	f.Order.FindItemsByOrderIDFunc = func(ctx context.Context, db *gorm.DB, itemList *entity.OrderItemList, orderID int64) error {
		linkID := int64(9)
		if orderID == 603 {
			*itemList = entity.OrderItemList{{ID: orderID * 10, OrderID: orderID, VariantID: 42, Quantity: 1}}
		} else {
			*itemList = entity.OrderItemList{{ID: orderID * 10, OrderID: orderID, VariantID: 42, Quantity: 1, FlashQuantity: 1, FlashSaleVariantID: &linkID}}
		}
		return nil
	}

	scanned, cancelled, failed, err := f.Usecase.ExpirePending(context.Background(), now, 2, nil)
	require.NoError(t, err)
	require.Equal(t, 2, scanned)
	require.Equal(t, 0, cancelled)
	require.Equal(t, []int64{601, 602}, failed)

	scanned, cancelled, failed, err = f.Usecase.ExpirePending(context.Background(), now, 2, failed)
	require.NoError(t, err)
	require.Equal(t, []int64{601, 602}, seenExclude)
	require.Equal(t, 1, scanned)
	require.Equal(t, 1, cancelled, "order past the poison head must be reached in batch 2")
	require.Empty(t, failed)
	require.Equal(t, 2, flashCalls)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestOrderUsecaseImpl_ExpirePending_StopsBetweenOrders(t *testing.T) {
	f := newOrderUsecase(t)
	ctx, stop := context.WithCancel(context.Background())
	f.Order.FindExpiredPendingIDsFunc = func(_ context.Context, _ *gorm.DB, ids *[]int64, _ time.Time, _ int, _ []int64) error {
		*ids = []int64{1, 2, 3}
		stop()
		return nil
	}
	_, cancelled, failed, err := f.Usecase.ExpirePending(ctx, time.Now(), 10, nil)
	require.NoError(t, err)
	require.Zero(t, cancelled)
	require.Empty(t, failed, "orders left for the next start are not failures")
}
