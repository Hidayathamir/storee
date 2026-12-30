package shipmentusecase_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// stubReturn prepares an order of buyer 1 at seller 7 with an open return request.
func stubReturn(t *testing.T, status string) (f shipmentFakes, order *entity.Order, ret *entity.OrderReturn, refunds *[]entity.Refund) {
	t.Helper()
	f = newShipmentUsecase(t)
	order = &entity.Order{ID: 9, UserID: 1, SellerID: new(int64(7)), Status: status, Total: 500}
	ret = &entity.OrderReturn{ID: 3, OrderID: 9, Reason: "damaged"}
	refunds = &[]entity.Refund{}
	f.Order.FindByIDForUpdateFunc = func(_ context.Context, _ *gorm.DB, got *entity.Order, _ int64) error {
		*got = *order
		return nil
	}
	f.Order.UpdateStatusFunc = func(_ context.Context, _ *gorm.DB, got *entity.Order, status string) error {
		got.Status, order.Status = status, status
		return nil
	}
	f.Order.FindReturnByOrderIDFunc = func(_ context.Context, _ *gorm.DB, got *entity.OrderReturn, _ int64) error {
		*got = *ret
		return nil
	}
	f.Order.UpdateReturnFunc = func(_ context.Context, _ *gorm.DB, got *entity.OrderReturn) error {
		*ret = *got
		return nil
	}
	f.Order.CreateRefundFunc = func(_ context.Context, _ *gorm.DB, refund *entity.Refund) error {
		*refunds = append(*refunds, *refund)
		return nil
	}
	f.Shipment.FindByOrderIDForUpdateFunc = func(_ context.Context, _ *gorm.DB, shipment *entity.Shipment, _ int64) error {
		shipment.Status = entity.ShipmentStatusShipped
		return nil
	}
	f.Shipment.MarkDeliveredFunc = func(context.Context, *gorm.DB, *entity.Shipment) error { return nil }
	return f, order, ret, refunds
}

func TestShipmentUsecaseImpl_ReturnDecision(t *testing.T) {
	seller, admin := dto.Actor{UserID: 7}, dto.Actor{UserID: 50, IsAdmin: true}
	for _, tc := range []struct {
		name     string
		actor    dto.Actor
		status   string
		approve  bool
		code     int
		want     string
		decision string
		events   []string
	}{
		{"seller approves", seller, entity.OrderStatusReturnRequested, true, 0, entity.OrderStatusRefunded, "approved", []string{dto.OrderEventRefunded, dto.OrderEventSellerRefunded}},
		{"admin approves a dispute", admin, entity.OrderStatusReturnDisputed, true, 0, entity.OrderStatusRefunded, "approved", []string{dto.OrderEventRefunded, dto.OrderEventSellerRefunded}},
		{"admin rejects a dispute", admin, entity.OrderStatusReturnDisputed, false, 0, entity.OrderStatusCompleted, "rejected", []string{dto.OrderEventReturnRejected, dto.OrderEventSellerPaidOut}},
		{"admin waits for the seller", admin, entity.OrderStatusReturnRequested, false, http.StatusConflict, entity.OrderStatusReturnRequested, "", nil},
		{"admin is the buyer", dto.Actor{UserID: 1, IsAdmin: true}, entity.OrderStatusReturnDisputed, true, http.StatusForbidden, entity.OrderStatusReturnDisputed, "", nil},
		{"admin is the seller", dto.Actor{UserID: 7, IsAdmin: true}, entity.OrderStatusReturnDisputed, false, http.StatusForbidden, entity.OrderStatusReturnDisputed, "", nil},
		{"another user", dto.Actor{UserID: 8}, entity.OrderStatusReturnRequested, true, http.StatusForbidden, entity.OrderStatusReturnRequested, "", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, order, ret, refunds := stubReturn(t, tc.status)
			f.DB.ExpectBegin()
			if tc.code == 0 {
				f.DB.ExpectCommit()
			} else {
				f.DB.ExpectRollback()
			}
			decide := f.Usecase.RejectReturn
			if tc.approve {
				decide = f.Usecase.ApproveReturn
			}
			res, err := decide(context.Background(), dto.DecideReturnRequest{Actor: tc.actor, OrderID: 9, Note: " The photo shows it "})
			if tc.code == 0 {
				require.NoError(t, err)
				require.Equal(t, tc.decision, res.Decision)
				require.Equal(t, tc.actor.IsAdmin, res.AdminNote == "The photo shows it")
			} else {
				require.Error(t, err)
				require.Equal(t, tc.code, errkit.GetHTTPError(err).HTTPCode)
			}
			require.Equal(t, tc.want, order.Status)
			require.Equal(t, tc.decision, ret.Decision)
			require.Equal(t, tc.want == entity.OrderStatusRefunded, len(*refunds) == 1)
			var events []string
			for _, event := range *f.Events {
				events = append(events, event.Status)
			}
			require.Equal(t, tc.events, events)
			require.NoError(t, f.DB.ExpectationsWereMet())
		})
	}
}

func TestShipmentUsecaseImpl_AdminMustGiveAReason(t *testing.T) {
	for _, approve := range []bool{true, false} {
		f, order, _, refunds := stubReturn(t, entity.OrderStatusReturnDisputed)
		f.DB.ExpectBegin()
		f.DB.ExpectRollback()
		decide := f.Usecase.RejectReturn
		if approve {
			decide = f.Usecase.ApproveReturn
		}
		_, err := decide(context.Background(), dto.DecideReturnRequest{Actor: dto.Actor{UserID: 50, IsAdmin: true}, OrderID: 9, Note: "  "})
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
		require.Equal(t, entity.OrderStatusReturnDisputed, order.Status)
		require.Empty(t, *refunds)
		require.Empty(t, *f.Events)
	}
}

func TestShipmentUsecaseImpl_DisputeOfBannedSellers(t *testing.T) {
	for _, tc := range []struct {
		name, status, want string
		banned             bool
	}{
		{"open request", entity.OrderStatusReturnRequested, entity.OrderStatusReturnDisputed, true},
		{"answered before", entity.OrderStatusRefunded, entity.OrderStatusRefunded, true},
		{"the ban ended after the scan", entity.OrderStatusReturnRequested, entity.OrderStatusReturnRequested, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, order, _, refunds := stubReturn(t, tc.status)
			f.Order.FindIDsOfBannedSellersFunc = func(_ context.Context, _ *gorm.DB, ids *[]int64, got string, _ int, _ []int64) error {
				require.Equal(t, entity.OrderStatusReturnRequested, got)
				*ids = []int64{9}
				return nil
			}
			f.Usecase.ProductRepository = &mock.ProductRepositoryMock{
				LockSellerFunc: func(_ context.Context, _ *gorm.DB, banned *bool, sellerID int64) error {
					require.Equal(t, int64(7), sellerID)
					*banned = tc.banned
					return nil
				},
			}
			stubBeginCommit(f)
			_, done, failed, err := f.Usecase.DisputeOfBannedSellers(context.Background(), time.Now(), 10, nil)
			require.NoError(t, err)
			require.Empty(t, failed)
			require.Equal(t, tc.want, order.Status)
			require.Empty(t, *refunds)
			if tc.status == tc.want {
				require.Zero(t, done)
				require.Empty(t, *f.Events)
				return
			}
			require.Equal(t, 1, done)
			require.Equal(t, []dto.OrderStatusEvent{{UserID: 1, OrderID: 9, Status: dto.OrderEventReturnEscalated}}, *f.Events)
		})
	}
}
