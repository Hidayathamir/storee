package shipmentusecase

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

func (u *ShipmentUsecaseImpl) Create(ctx context.Context, req dto.CreateShipmentRequest) (dto.ShipmentResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ShipmentResponse{}, errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
	}

	shipment := entity.Shipment{}
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		order := entity.Order{}
		if err := u.OrderRepository.FindByIDForUpdate(ctx, tx, &order, req.OrderID); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
		}
		if err := u.authorizeShipment(ctx, tx, req.Actor, order.ID); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
		}

		existing := entity.Shipment{}
		if err := u.ShipmentRepository.FindByOrderID(ctx, tx, &existing, order.ID); err == nil {
			if order.Status == entity.OrderStatusCancelled {
				err := errkit.SetMessage(errkit.SetCode(errors.New("order cannot be shipped"), http.StatusConflict), "order cannot be shipped")
				return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
			}
			if existing.Status == entity.ShipmentStatusPreparing {
				shipment = existing
				return nil
			}
			err := errkit.SetMessage(errkit.SetCode(errors.New("order already shipped"), http.StatusConflict), "order already shipped")
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
		}

		if order.Status != entity.OrderStatusPaid {
			err := errkit.SetMessage(errkit.SetCode(errors.New("order cannot be shipped"), http.StatusConflict), "order cannot be shipped")
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
		}

		now := time.Now()
		shipment = entity.Shipment{
			OrderID:        order.ID,
			Courier:        req.Courier,
			Service:        req.Service,
			TrackingNumber: req.TrackingNumber,
			Status:         entity.ShipmentStatusShipped,
			ShippedAt:      &now,
		}
		if err := u.ShipmentRepository.Create(ctx, tx, &shipment); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
		}
		if err := u.OrderRepository.UpdateStatus(ctx, tx, &order, entity.OrderStatusShipped); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
		}
		event := dto.OrderStatusEvent{UserID: order.UserID, OrderID: order.ID, Status: entity.OrderStatusShipped, TrackingNumber: shipment.TrackingNumber}
		if err := u.OrderStatusProducer.SendOrderStatus(ctx, tx, &event); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
		}
		return nil
	})
	if err != nil {
		return dto.ShipmentResponse{}, errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Create")
	}

	res := dto.ShipmentResponse{}
	converter.EntityShipmentToDtoShipmentResponse(shipment, &res)
	return res, nil
}

func (u *ShipmentUsecaseImpl) Complete(ctx context.Context, req dto.CompleteShipmentRequest) (dto.ShipmentResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ShipmentResponse{}, errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
	}

	shipment := entity.Shipment{}
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		order := entity.Order{}
		if err := u.OrderRepository.FindByIDForUpdate(ctx, tx, &order, req.OrderID); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
		}
		if order.UserID != req.UserID {
			err := errkit.SetMessage(errkit.SetCode(errors.New("order not found"), http.StatusNotFound), "order not found")
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
		}

		if err := u.ShipmentRepository.FindByOrderIDForUpdate(ctx, tx, &shipment, order.ID); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
		}

		if shipment.Status == entity.ShipmentStatusDelivered && order.Status == entity.OrderStatusCompleted {
			return nil
		}
		if shipment.Status == entity.ShipmentStatusDelivered && order.Status == entity.OrderStatusShipped {
			if err := u.OrderRepository.UpdateStatus(ctx, tx, &order, entity.OrderStatusCompleted); err != nil {
				return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
			}
			event := dto.OrderStatusEvent{UserID: order.UserID, OrderID: order.ID, Status: entity.OrderStatusCompleted}
			if err := u.OrderStatusProducer.SendOrderStatus(ctx, tx, &event); err != nil {
				return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
			}
			return nil
		}
		if order.Status != entity.OrderStatusShipped || shipment.Status != entity.ShipmentStatusShipped {
			err := errkit.SetMessage(errkit.SetCode(errors.New("order cannot be completed"), http.StatusConflict), "order cannot be completed")
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
		}

		if err := u.ShipmentRepository.MarkDelivered(ctx, tx, &shipment); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
		}
		if err := u.OrderRepository.UpdateStatus(ctx, tx, &order, entity.OrderStatusCompleted); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
		}
		event := dto.OrderStatusEvent{UserID: order.UserID, OrderID: order.ID, Status: entity.OrderStatusCompleted}
		if err := u.OrderStatusProducer.SendOrderStatus(ctx, tx, &event); err != nil {
			return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
		}
		return nil
	})
	if err != nil {
		return dto.ShipmentResponse{}, errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).Complete")
	}

	res := dto.ShipmentResponse{}
	converter.EntityShipmentToDtoShipmentResponse(shipment, &res)
	return res, nil
}

func (u *ShipmentUsecaseImpl) GetByOrderID(ctx context.Context, req dto.GetShipmentRequest) (dto.ShipmentResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ShipmentResponse{}, errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).GetByOrderID")
	}

	order := entity.Order{}
	if err := u.OrderRepository.FindByID(ctx, u.DB, &order, req.OrderID); err != nil {
		return dto.ShipmentResponse{}, errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).GetByOrderID")
	}
	if order.UserID != req.UserID && !req.Actor.ManagesAny(order.SellerIDs()) {
		err := errkit.SetMessage(errkit.SetCode(errors.New("order not found"), http.StatusNotFound), "order not found")
		return dto.ShipmentResponse{}, errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).GetByOrderID")
	}

	shipment := entity.Shipment{}
	if err := u.ShipmentRepository.FindByOrderID(ctx, u.DB, &shipment, order.ID); err != nil {
		// The reason a missing shipment returns an empty response is because a paid order legitimately has no shipment yet and the order-detail page polls this lookup.
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return dto.ShipmentResponse{OrderID: order.ID}, nil
		}
		return dto.ShipmentResponse{}, errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).GetByOrderID")
	}

	res := dto.ShipmentResponse{}
	converter.EntityShipmentToDtoShipmentResponse(shipment, &res)
	return res, nil
}

// authorizeShipment lets an admin or a seller of at least one item ship the order.
func (u *ShipmentUsecaseImpl) authorizeShipment(ctx context.Context, tx *gorm.DB, actor dto.Actor, orderID int64) error {
	itemList := entity.OrderItemList{}
	if err := u.OrderRepository.FindItemsByOrderID(ctx, tx, &itemList, orderID); err != nil {
		return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).authorizeShipment")
	}
	for _, item := range itemList {
		if actor.Manages(item.SellerID) {
			return nil
		}
	}
	if err := actor.Authorize(nil); err != nil {
		return errkit.AddFuncName(err, "shipmentusecase.(*ShipmentUsecaseImpl).authorizeShipment")
	}
	return nil
}
