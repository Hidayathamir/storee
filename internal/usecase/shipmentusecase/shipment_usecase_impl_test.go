package shipmentusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func stubOrderLocked(t *testing.T, f shipmentFakes, status string, userID int64) {
	t.Helper()
	f.Order.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error {
		order.ID = id
		order.UserID = userID
		order.Status = status
		order.Total = 300000
		return nil
	}
}

func stubNoShipment(t *testing.T, f shipmentFakes) {
	t.Helper()
	f.Shipment.FindByOrderIDFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, orderID int64) error {
		err := errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		return errkit.AddFuncName(err, "shipmentusecase_test.stubNoShipment")
	}
}

func TestShipmentUsecaseImpl_Create_Success_ShipsPaidOrder(t *testing.T) {
	f := newShipmentUsecase(t)
	stubBeginCommit(f)
	stubOrderLocked(t, f, entity.OrderStatusPaid, 1)
	stubNoShipment(t, f)
	f.Shipment.CreateFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment) error {
		shipment.ID = 55
		require.Equal(t, int64(99), shipment.OrderID)
		require.Equal(t, "jne", shipment.Courier)
		require.Equal(t, "REG", shipment.Service)
		require.Equal(t, "TRK-1", shipment.TrackingNumber)
		require.Equal(t, entity.ShipmentStatusShipped, shipment.Status)
		require.NotNil(t, shipment.ShippedAt)
		require.Nil(t, shipment.DeliveredAt)
		return nil
	}
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
		require.Equal(t, int64(99), order.ID)
		require.Equal(t, entity.OrderStatusShipped, status)
		order.Status = status
		return nil
	}

	res, err := f.Usecase.Create(context.Background(), dto.CreateShipmentRequest{Actor: dto.Actor{UserID: 1, IsAdmin: true}, OrderID: 99, Courier: "jne", Service: "REG", TrackingNumber: "TRK-1"})
	require.NoError(t, err)
	require.Equal(t, int64(55), res.ID)
	require.Equal(t, int64(99), res.OrderID)
	require.Equal(t, entity.ShipmentStatusShipped, res.Status)
	require.NotNil(t, res.ShippedAt)
	require.Nil(t, res.DeliveredAt)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_Create_Success_ReturnsPreparingExisting(t *testing.T) {
	f := newShipmentUsecase(t)
	stubBeginCommit(f)
	stubOrderLocked(t, f, entity.OrderStatusPaid, 1)
	f.Shipment.FindByOrderIDFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, orderID int64) error {
		shipment.ID = 55
		shipment.OrderID = orderID
		shipment.Courier = "sicepat"
		shipment.TrackingNumber = "TRK-0"
		shipment.Status = entity.ShipmentStatusPreparing
		return nil
	}
	f.Shipment.CreateFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment) error {
		t.Fatal("preparing shipment must be reused, not duplicated")
		return nil
	}
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
		t.Fatal("reused preparing shipment must not flip the order again")
		return nil
	}

	res, err := f.Usecase.Create(context.Background(), dto.CreateShipmentRequest{Actor: dto.Actor{UserID: 1, IsAdmin: true}, OrderID: 99, Courier: "jne", TrackingNumber: "TRK-1"})
	require.NoError(t, err)
	require.Equal(t, int64(55), res.ID)
	require.Equal(t, entity.ShipmentStatusPreparing, res.Status)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_Create_Fail_AlreadyShipped(t *testing.T) {
	f := newShipmentUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubOrderLocked(t, f, entity.OrderStatusShipped, 1)
	f.Shipment.FindByOrderIDFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, orderID int64) error {
		shipment.ID = 55
		shipment.OrderID = orderID
		shipment.Status = entity.ShipmentStatusShipped
		return nil
	}

	_, err := f.Usecase.Create(context.Background(), dto.CreateShipmentRequest{Actor: dto.Actor{UserID: 1, IsAdmin: true}, OrderID: 99, Courier: "jne", TrackingNumber: "TRK-1"})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_Create_Fail_AlreadyDelivered(t *testing.T) {
	f := newShipmentUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubOrderLocked(t, f, entity.OrderStatusCompleted, 1)
	f.Shipment.FindByOrderIDFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, orderID int64) error {
		shipment.ID = 55
		shipment.OrderID = orderID
		shipment.Status = entity.ShipmentStatusDelivered
		return nil
	}

	_, err := f.Usecase.Create(context.Background(), dto.CreateShipmentRequest{Actor: dto.Actor{UserID: 1, IsAdmin: true}, OrderID: 99, Courier: "jne", TrackingNumber: "TRK-1"})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_Create_Fail_NonPaidOrder(t *testing.T) {
	for _, status := range []string{entity.OrderStatusPendingPayment, entity.OrderStatusCancelled} {
		t.Run(status, func(t *testing.T) {
			f := newShipmentUsecase(t)
			f.DB.ExpectBegin()
			f.DB.ExpectRollback()
			stubOrderLocked(t, f, status, 1)
			stubNoShipment(t, f)
			f.Shipment.CreateFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment) error {
				t.Fatal("non-paid order must not gain a shipment")
				return nil
			}

			_, err := f.Usecase.Create(context.Background(), dto.CreateShipmentRequest{Actor: dto.Actor{UserID: 1, IsAdmin: true}, OrderID: 99, Courier: "jne", TrackingNumber: "TRK-1"})
			require.Error(t, err)
			assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
			require.NoError(t, f.DB.ExpectationsWereMet())
		})
	}
}

func TestShipmentUsecaseImpl_Create_Fail_OrderNotFound(t *testing.T) {
	f := newShipmentUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	f.Order.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error {
		err := errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		return errkit.AddFuncName(err, "shipmentusecase_test.TestShipmentUsecaseImpl_Create_Fail_OrderNotFound")
	}

	_, err := f.Usecase.Create(context.Background(), dto.CreateShipmentRequest{Actor: dto.Actor{UserID: 1, IsAdmin: true}, OrderID: 99, Courier: "jne", TrackingNumber: "TRK-1"})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_Create_Fail_Validation(t *testing.T) {
	f := newShipmentUsecase(t)

	_, err := f.Usecase.Create(context.Background(), dto.CreateShipmentRequest{Actor: dto.Actor{UserID: 1, IsAdmin: true}, OrderID: 99, Courier: "jne"})
	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_Create_Courier(t *testing.T) {
	for name, tc := range map[string]struct {
		chosen, courier, service string
		want                     []string
	}{
		"the buyer's choice":               {"J&T", "", "", []string{"J&T", "EZ"}},
		"the same courier":                 {"J&T", "j&t", "ez", []string{"J&T", "EZ"}},
		"another courier":                  {"J&T", "JNE", "", nil},
		"another service":                  {"J&T", "J&T", "ECO", nil},
		"an old order names its courier":   {"", "JNE", "", []string{"JNE", ""}},
		"an old order without any courier": {"", "", "", nil},
	} {
		t.Run(name, func(t *testing.T) {
			f := newShipmentUsecase(t)
			f.DB.ExpectBegin()
			if tc.want == nil {
				f.DB.ExpectRollback()
			} else {
				f.DB.ExpectCommit()
			}
			stubOrderLocked(t, f, entity.OrderStatusPaid, 1)
			find := f.Order.FindByIDForUpdateFunc
			f.Order.FindByIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error {
				if tc.chosen != "" {
					order.ShippingCourier, order.ShippingService = tc.chosen, "EZ"
				}
				return find(ctx, db, order, id)
			}
			stubNoShipment(t, f)
			f.Shipment.CreateFunc = func(context.Context, *gorm.DB, *entity.Shipment) error { return nil }
			f.Order.UpdateStatusFunc = func(context.Context, *gorm.DB, *entity.Order, string) error { return nil }

			res, err := f.Usecase.Create(context.Background(), dto.CreateShipmentRequest{Actor: dto.Actor{UserID: 1, IsAdmin: true}, OrderID: 99, Courier: tc.courier, Service: tc.service, TrackingNumber: "T1"})
			require.NoError(t, f.DB.ExpectationsWereMet())
			if tc.want == nil {
				require.Error(t, err)
				require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, []string{res.Courier, res.Service})
		})
	}
}

func stubShipmentLocked(t *testing.T, f shipmentFakes, orderStatus, shipmentStatus string, userID int64) {
	t.Helper()
	stubOrderLocked(t, f, orderStatus, userID)
	f.Shipment.FindByOrderIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, orderID int64) error {
		shipment.ID = 55
		shipment.OrderID = orderID
		shipment.Courier = "jne"
		shipment.TrackingNumber = "TRK-1"
		shipment.Status = shipmentStatus
		return nil
	}
}

func TestShipmentUsecaseImpl_Complete_Success_CompletesShippedOrder(t *testing.T) {
	f := newShipmentUsecase(t)
	stubBeginCommit(f)
	stubShipmentLocked(t, f, entity.OrderStatusShipped, entity.ShipmentStatusShipped, 1)
	f.Shipment.MarkDeliveredFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment) error {
		require.Equal(t, int64(55), shipment.ID)
		shipment.Status = entity.ShipmentStatusDelivered
		return nil
	}
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
		require.Equal(t, entity.OrderStatusCompleted, status)
		order.Status = status
		return nil
	}

	res, err := f.Usecase.Complete(context.Background(), dto.CompleteShipmentRequest{OrderID: 99, UserID: 1})
	require.NoError(t, err)
	require.Equal(t, entity.ShipmentStatusDelivered, res.Status)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_Complete_Success_ReplayIsNoop(t *testing.T) {
	f := newShipmentUsecase(t)
	stubBeginCommit(f)
	stubShipmentLocked(t, f, entity.OrderStatusCompleted, entity.ShipmentStatusDelivered, 1)
	f.Shipment.MarkDeliveredFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment) error {
		t.Fatal("replay must not deliver again")
		return nil
	}
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
		t.Fatal("replay must not touch the order")
		return nil
	}

	res, err := f.Usecase.Complete(context.Background(), dto.CompleteShipmentRequest{OrderID: 99, UserID: 1})
	require.NoError(t, err)
	require.Equal(t, entity.ShipmentStatusDelivered, res.Status)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_Complete_Fail_OnMarkDeliveredConflict(t *testing.T) {
	f := newShipmentUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubShipmentLocked(t, f, entity.OrderStatusShipped, entity.ShipmentStatusShipped, 1)
	f.Shipment.MarkDeliveredFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment) error {
		err := errkit.SetMessage(errkit.SetCode(errors.New("shipment changed"), http.StatusConflict), "shipment changed")
		return errkit.AddFuncName(err, "shipmentusecase_test.TestShipmentUsecaseImpl_Complete_Fail_OnMarkDeliveredConflict")
	}
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
		t.Fatal("conflict on delivery must not complete the order")
		return nil
	}

	_, err := f.Usecase.Complete(context.Background(), dto.CompleteShipmentRequest{OrderID: 99, UserID: 1})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_Complete_Success_HealsDeliveredOnShippedOrder(t *testing.T) {
	f := newShipmentUsecase(t)
	stubBeginCommit(f)
	stubShipmentLocked(t, f, entity.OrderStatusShipped, entity.ShipmentStatusDelivered, 1)
	f.Shipment.MarkDeliveredFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment) error {
		t.Fatal("already-delivered shipment must not be delivered again")
		return nil
	}
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
		require.Equal(t, entity.OrderStatusCompleted, status)
		order.Status = status
		return nil
	}

	res, err := f.Usecase.Complete(context.Background(), dto.CompleteShipmentRequest{OrderID: 99, UserID: 1})
	require.NoError(t, err)
	require.Equal(t, entity.ShipmentStatusDelivered, res.Status)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_Complete_Fail_ShippedOrderPreparingShipment(t *testing.T) {
	f := newShipmentUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubShipmentLocked(t, f, entity.OrderStatusShipped, entity.ShipmentStatusPreparing, 1)

	_, err := f.Usecase.Complete(context.Background(), dto.CompleteShipmentRequest{OrderID: 99, UserID: 1})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_Complete_Fail_NotOwner(t *testing.T) {
	f := newShipmentUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubShipmentLocked(t, f, entity.OrderStatusShipped, entity.ShipmentStatusShipped, 2)
	f.Shipment.FindByOrderIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, orderID int64) error {
		t.Fatal("non-owner must fail before the shipment lock")
		return nil
	}

	_, err := f.Usecase.Complete(context.Background(), dto.CompleteShipmentRequest{OrderID: 99, UserID: 1})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_Complete_Fail_PaidOrder(t *testing.T) {
	f := newShipmentUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubShipmentLocked(t, f, entity.OrderStatusPaid, entity.ShipmentStatusPreparing, 1)

	_, err := f.Usecase.Complete(context.Background(), dto.CompleteShipmentRequest{OrderID: 99, UserID: 1})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_Complete_Fail_ShipmentNotFound(t *testing.T) {
	f := newShipmentUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubOrderLocked(t, f, entity.OrderStatusShipped, 1)
	f.Shipment.FindByOrderIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, orderID int64) error {
		err := errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		return errkit.AddFuncName(err, "shipmentusecase_test.TestShipmentUsecaseImpl_Complete_Fail_ShipmentNotFound")
	}

	_, err := f.Usecase.Complete(context.Background(), dto.CompleteShipmentRequest{OrderID: 99, UserID: 1})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_GetByOrderID_Success(t *testing.T) {
	f := newShipmentUsecase(t)
	f.Order.FindByIDFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error {
		order.ID = id
		order.UserID = 1
		order.Status = entity.OrderStatusShipped
		return nil
	}
	f.Shipment.FindByOrderIDFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, orderID int64) error {
		shipment.ID = 55
		shipment.OrderID = orderID
		shipment.Courier = "jne"
		shipment.TrackingNumber = "TRK-1"
		shipment.Status = entity.ShipmentStatusShipped
		return nil
	}

	res, err := f.Usecase.GetByOrderID(context.Background(), dto.GetShipmentRequest{OrderID: 99, UserID: 1})
	require.NoError(t, err)
	require.Equal(t, int64(55), res.ID)
	require.Equal(t, "TRK-1", res.TrackingNumber)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_GetByOrderID_Fail_ForeignOrder(t *testing.T) {
	f := newShipmentUsecase(t)
	f.Order.FindByIDFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error {
		err := errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		return errkit.AddFuncName(err, "shipmentusecase_test.TestShipmentUsecaseImpl_GetByOrderID_Fail_ForeignOrder")
	}
	f.Shipment.FindByOrderIDFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, orderID int64) error {
		t.Fatal("foreign order must fail before the shipment read")
		return nil
	}

	_, err := f.Usecase.GetByOrderID(context.Background(), dto.GetShipmentRequest{OrderID: 99, UserID: 1})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

// The reason this test exists is because a paid order has no shipment yet and that state must not surface as a 5xx.
func TestShipmentUsecaseImpl_GetByOrderID_PaidOrderNoShipment_ReturnsEmpty(t *testing.T) {
	f := newShipmentUsecase(t)
	f.Order.FindByIDFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error {
		order.ID = id
		order.UserID = 1
		order.Status = entity.OrderStatusPaid
		return nil
	}
	f.Shipment.FindByOrderIDFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, orderID int64) error {
		err := errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
		return errkit.AddFuncName(err, "shipmentusecase_test.TestShipmentUsecaseImpl_GetByOrderID_PaidOrderNoShipment_ReturnsEmpty")
	}

	res, err := f.Usecase.GetByOrderID(context.Background(), dto.GetShipmentRequest{OrderID: 99, UserID: 1})
	require.NoError(t, err)
	assert.Equal(t, int64(99), res.OrderID)
	assert.Zero(t, res.ID)
	assert.Empty(t, res.Status)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_GetByOrderID_Fail_NoShipmentRepoError(t *testing.T) {
	f := newShipmentUsecase(t)
	f.Order.FindByIDFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, id int64) error {
		order.ID = id
		order.UserID = 1
		order.Status = entity.OrderStatusPaid
		return nil
	}
	f.Shipment.FindByOrderIDFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment, orderID int64) error {
		err := errkit.SetCode(errors.New("db down"), http.StatusInternalServerError)
		return errkit.AddFuncName(err, "shipmentusecase_test.TestShipmentUsecaseImpl_GetByOrderID_Fail_NoShipmentRepoError")
	}

	_, err := f.Usecase.GetByOrderID(context.Background(), dto.GetShipmentRequest{OrderID: 99, UserID: 1})
	require.Error(t, err)
	assert.Equal(t, http.StatusInternalServerError, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_Create_Success_EmitsShippedEvent(t *testing.T) {
	f := newShipmentUsecase(t)
	stubBeginCommit(f)
	stubOrderLocked(t, f, entity.OrderStatusPaid, 1)
	stubNoShipment(t, f)
	f.Shipment.CreateFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment) error {
		shipment.ID = 55
		shipment.TrackingNumber = "TRK-1"
		shipment.Status = entity.ShipmentStatusShipped
		return nil
	}
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
		order.Status = status
		return nil
	}

	_, err := f.Usecase.Create(context.Background(), dto.CreateShipmentRequest{Actor: dto.Actor{UserID: 1, IsAdmin: true}, OrderID: 99, Courier: "jne", TrackingNumber: "TRK-1"})
	require.NoError(t, err)
	require.Len(t, *f.Events, 1)
	require.Equal(t, int64(1), (*f.Events)[0].UserID)
	require.Equal(t, int64(99), (*f.Events)[0].OrderID)
	require.Equal(t, entity.OrderStatusShipped, (*f.Events)[0].Status)
	require.Equal(t, "TRK-1", (*f.Events)[0].TrackingNumber)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_Complete_Success_EmitsCompletedEvent(t *testing.T) {
	f := newShipmentUsecase(t)
	stubBeginCommit(f)
	stubShipmentLocked(t, f, entity.OrderStatusShipped, entity.ShipmentStatusShipped, 1)
	f.Shipment.MarkDeliveredFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment) error {
		shipment.Status = entity.ShipmentStatusDelivered
		return nil
	}
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
		order.Status = status
		return nil
	}

	_, err := f.Usecase.Complete(context.Background(), dto.CompleteShipmentRequest{OrderID: 99, UserID: 1})
	require.NoError(t, err)
	require.Len(t, *f.Events, 1)
	require.Equal(t, entity.OrderStatusCompleted, (*f.Events)[0].Status)
	require.Equal(t, [][2]int64{{4, 1}, {5, 5}}, *f.Sold, "each product counts once, in a fixed order")
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_Complete_HealsDivergence_EmitsCompletedEvent(t *testing.T) {
	f := newShipmentUsecase(t)
	stubBeginCommit(f)
	stubShipmentLocked(t, f, entity.OrderStatusShipped, entity.ShipmentStatusDelivered, 1)
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
		order.Status = status
		return nil
	}

	_, err := f.Usecase.Complete(context.Background(), dto.CompleteShipmentRequest{OrderID: 99, UserID: 1})
	require.NoError(t, err)
	require.Len(t, *f.Events, 1)
	require.Equal(t, entity.OrderStatusCompleted, (*f.Events)[0].Status)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_Create_Fail_ProducerErrorRollsBack(t *testing.T) {
	f := newShipmentUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubOrderLocked(t, f, entity.OrderStatusPaid, 1)
	stubNoShipment(t, f)
	f.Shipment.CreateFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment) error {
		shipment.ID = 55
		shipment.TrackingNumber = "TRK-1"
		shipment.Status = entity.ShipmentStatusShipped
		return nil
	}
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
		order.Status = status
		return nil
	}
	f.Usecase.OrderStatusProducer = &mock.OrderStatusProducerMock{
		SendOrderStatusFunc: func(ctx context.Context, db *gorm.DB, event *dto.OrderStatusEvent) error {
			err := errkit.SetCode(errors.New("outbox insert failed"), http.StatusInternalServerError)
			return errkit.AddFuncName(err, "shipmentusecase_test.TestShipmentUsecaseImpl_Create_Fail_ProducerErrorRollsBack")
		},
	}

	_, err := f.Usecase.Create(context.Background(), dto.CreateShipmentRequest{Actor: dto.Actor{UserID: 1, IsAdmin: true}, OrderID: 99, Courier: "jne", TrackingNumber: "TRK-1"})
	require.Error(t, err)
	assert.Equal(t, http.StatusInternalServerError, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_Complete_Fail_ProducerErrorRollsBack(t *testing.T) {
	f := newShipmentUsecase(t)
	f.DB.ExpectBegin()
	f.DB.ExpectRollback()
	stubShipmentLocked(t, f, entity.OrderStatusShipped, entity.ShipmentStatusShipped, 1)
	f.Shipment.MarkDeliveredFunc = func(ctx context.Context, db *gorm.DB, shipment *entity.Shipment) error {
		shipment.Status = entity.ShipmentStatusDelivered
		return nil
	}
	f.Order.UpdateStatusFunc = func(ctx context.Context, db *gorm.DB, order *entity.Order, status string) error {
		order.Status = status
		return nil
	}
	f.Usecase.OrderStatusProducer = &mock.OrderStatusProducerMock{
		SendOrderStatusFunc: func(ctx context.Context, db *gorm.DB, event *dto.OrderStatusEvent) error {
			err := errkit.SetCode(errors.New("outbox insert failed"), http.StatusInternalServerError)
			return errkit.AddFuncName(err, "shipmentusecase_test.TestShipmentUsecaseImpl_Complete_Fail_ProducerErrorRollsBack")
		},
	}

	_, err := f.Usecase.Complete(context.Background(), dto.CompleteShipmentRequest{OrderID: 99, UserID: 1})
	require.Error(t, err)
	assert.Equal(t, http.StatusInternalServerError, errkit.GetHTTPError(err).HTTPCode)
	require.NoError(t, f.DB.ExpectationsWereMet())
}

func TestShipmentUsecaseImpl_Create_OnlySellerOfAnItemMayShip(t *testing.T) {
	for userID, want := range map[int64]int{7: http.StatusOK, 8: http.StatusForbidden} {
		f := newShipmentUsecase(t)
		f.DB.ExpectBegin()
		if want == http.StatusOK {
			f.DB.ExpectCommit()
		} else {
			f.DB.ExpectRollback()
		}
		stubOrderLocked(t, f, entity.OrderStatusPaid, 1)
		stubNoShipment(t, f)
		f.Shipment.CreateFunc = func(context.Context, *gorm.DB, *entity.Shipment) error { return nil }
		f.Order.UpdateStatusFunc = func(context.Context, *gorm.DB, *entity.Order, string) error { return nil }

		_, err := f.Usecase.Create(context.Background(), dto.CreateShipmentRequest{Actor: dto.Actor{UserID: userID}, OrderID: 99, Courier: "jne", TrackingNumber: "T"})
		if want == http.StatusOK {
			require.NoError(t, err)
		} else {
			require.Equal(t, want, errkit.GetHTTPError(err).HTTPCode)
			require.Empty(t, f.Shipment.CreateCalls())
		}
		require.NoError(t, f.DB.ExpectationsWereMet())
	}
}

func TestShipmentUsecaseImpl_GetByOrderID_Seller(t *testing.T) {
	seller := int64(77)
	f := newShipmentUsecase(t)
	f.Order.FindByIDFunc = func(_ context.Context, _ *gorm.DB, order *entity.Order, id int64) error {
		*order = entity.Order{ID: id, UserID: 1, Items: []entity.OrderItem{{SellerID: &seller}}}
		return nil
	}
	f.Shipment.FindByOrderIDFunc = func(_ context.Context, _ *gorm.DB, shipment *entity.Shipment, _ int64) error {
		shipment.ID = 55
		return nil
	}
	res, err := f.Usecase.GetByOrderID(context.Background(), dto.GetShipmentRequest{Actor: dto.Actor{UserID: 77}, OrderID: 99, UserID: 77})
	require.NoError(t, err)
	require.Equal(t, int64(55), res.ID)

	_, err = f.Usecase.GetByOrderID(context.Background(), dto.GetShipmentRequest{Actor: dto.Actor{UserID: 88}, OrderID: 99, UserID: 88})
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}
