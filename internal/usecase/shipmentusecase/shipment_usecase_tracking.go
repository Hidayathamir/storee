package shipmentusecase

import (
	"context"
	"slices"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/sweepkit"
	"gorm.io/gorm"
)

// MoveParcels simulates the courier: each due parcel moves one step. The buyer hears when
// it is delivered, and the order still waits for the buyer to confirm the receipt.
func (u *ShipmentUsecaseImpl) MoveParcels(ctx context.Context, now time.Time, limit int, excludeIDs []int64) (int, int, []int64, error) {
	caller := "shipmentusecase.(*ShipmentUsecaseImpl).MoveParcels"
	var ids []int64
	if err := u.ShipmentRepository.FindMovingIDs(ctx, u.DB, &ids, now, limit, excludeIDs); err != nil {
		return 0, 0, nil, errkit.AddFuncName(err, caller)
	}
	done, failedIDs := sweepkit.Each(ctx, "move parcels", ids, func(id int64) (bool, error) {
		moved := false
		err := u.DB.Transaction(func(tx *gorm.DB) error {
			var err error
			moved, err = u.moveParcel(ctx, tx, id, now)
			return err
		})
		return moved && err == nil, err
	})
	return len(ids), done, failedIDs, nil
}

func (u *ShipmentUsecaseImpl) moveParcel(ctx context.Context, tx *gorm.DB, id int64, now time.Time) (bool, error) {
	caller := "shipmentusecase.(*ShipmentUsecaseImpl).moveParcel"
	shipment := entity.Shipment{}
	if err := u.ShipmentRepository.FindByIDForUpdate(ctx, tx, &shipment, id); err != nil {
		return false, errkit.AddFuncName(err, caller)
	}
	if shipment.NextStepAt == nil || now.Before(*shipment.NextStepAt) {
		return false, nil
	}
	// The reason the order is not locked is because a completion locks the order first and then waits for this shipment.
	order := entity.Order{}
	if err := u.OrderRepository.FindByID(ctx, tx, &order, shipment.OrderID); err != nil {
		return false, errkit.AddFuncName(err, caller)
	}
	events := entity.ShipmentEventList{}
	if err := u.ShipmentRepository.FindEvents(ctx, tx, &events, shipment.ID); err != nil {
		return false, errkit.AddFuncName(err, caller)
	}
	event, ok := events.NextEvent(order.DeliveryAddress)
	moving := []string{entity.OrderStatusShipped, entity.OrderStatusReturnRequested, entity.OrderStatusReturnDisputed}
	if !ok || !slices.Contains(moving, order.Status) {
		if err := u.ShipmentRepository.SetNextStepAt(ctx, tx, shipment.ID, nil); err != nil {
			return false, errkit.AddFuncName(err, caller)
		}
		return false, nil
	}
	event.ShipmentID = shipment.ID
	if err := u.ShipmentRepository.AddEvent(ctx, tx, &event); err != nil {
		return false, errkit.AddFuncName(err, caller)
	}
	var next *time.Time
	if event.Status != entity.ShipmentEventDelivered {
		next = new(now.Add(u.Config.GetOrderCourierStep()))
	}
	if err := u.ShipmentRepository.SetNextStepAt(ctx, tx, shipment.ID, next); err != nil {
		return false, errkit.AddFuncName(err, caller)
	}
	// The reason a buyer with a return request hears nothing is because the message asks to confirm the receipt.
	if next == nil && order.Status == entity.OrderStatusShipped {
		if err := u.send(ctx, tx, order, dto.OrderEventDelivered, ""); err != nil {
			return false, errkit.AddFuncName(err, caller)
		}
	}
	return true, nil
}
