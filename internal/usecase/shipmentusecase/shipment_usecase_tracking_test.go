package shipmentusecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestShipmentUsecaseImpl_MoveParcels(t *testing.T) {
	now := time.Now()
	for _, test := range []struct {
		name, last, orderStatus string
		due                     time.Time
		wantEvent, wantPlace    string
		wantStop                bool
		wantNews                []dto.OrderStatusEvent
	}{
		{"to the city", entity.ShipmentEventPickedUp, entity.OrderStatusShipped, now, entity.ShipmentEventInTransit, "Bandung", false, nil},
		{"to the district", entity.ShipmentEventInTransit, entity.OrderStatusShipped, now, entity.ShipmentEventOutForDelivery, "Coblong", false, nil},
		{"to the buyer", entity.ShipmentEventOutForDelivery, entity.OrderStatusShipped, now, entity.ShipmentEventDelivered, "", true, []dto.OrderStatusEvent{{UserID: 1, OrderID: 99, Status: dto.OrderEventDelivered}}},
		{"during a return", entity.ShipmentEventOutForDelivery, entity.OrderStatusReturnRequested, now, entity.ShipmentEventDelivered, "", true, nil},
		{"the order ended", entity.ShipmentEventPickedUp, entity.OrderStatusRefunded, now, "", "", true, nil},
		{"not due any more", entity.ShipmentEventPickedUp, entity.OrderStatusShipped, now.Add(time.Second), "", "", false, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newShipmentUsecase(t)
			stubBeginCommit(f)
			f.Shipment.FindMovingIDsFunc = func(_ context.Context, _ *gorm.DB, ids *[]int64, _ time.Time, _ int, _ []int64) error {
				*ids = []int64{5}
				return nil
			}
			f.Shipment.FindByIDForUpdateFunc = func(_ context.Context, _ *gorm.DB, shipment *entity.Shipment, id int64) error {
				*shipment = entity.Shipment{ID: id, OrderID: 99, NextStepAt: &test.due}
				return nil
			}
			f.Order.FindByIDFunc = func(_ context.Context, _ *gorm.DB, order *entity.Order, id int64) error {
				*order = entity.Order{ID: id, UserID: 1, Status: test.orderStatus, DeliveryAddress: &entity.DeliveryAddress{City: "Bandung", District: "Coblong"}}
				return nil
			}
			f.Shipment.FindEventsFunc = func(_ context.Context, _ *gorm.DB, events *entity.ShipmentEventList, _ int64) error {
				*events = entity.ShipmentEventList{{Status: test.last}}
				return nil
			}
			event := entity.ShipmentEvent{}
			f.Shipment.AddEventFunc = func(_ context.Context, _ *gorm.DB, e *entity.ShipmentEvent) error {
				event = *e
				return nil
			}
			stopped, planned := false, false
			f.Shipment.SetNextStepAtFunc = func(_ context.Context, _ *gorm.DB, _ int64, at *time.Time) error {
				stopped, planned = at == nil, at != nil && at.After(now)
				return nil
			}

			scanned, done, failed, err := f.Usecase.MoveParcels(context.Background(), now, 10, nil)
			require.NoError(t, err)
			require.Empty(t, failed)
			require.Equal(t, 1, scanned)
			require.Equal(t, test.wantEvent != "", done == 1)
			require.Equal(t, []string{test.wantEvent, test.wantPlace}, []string{event.Status, event.Place})
			require.Equal(t, test.wantStop, stopped)
			require.Equal(t, test.wantEvent != "" && !test.wantStop, planned)
			require.ElementsMatch(t, test.wantNews, *f.Events)
		})
	}
}
